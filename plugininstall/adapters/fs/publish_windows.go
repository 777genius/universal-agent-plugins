//go:build windows

package fs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
	"golang.org/x/sys/windows"
)

type fileRenameInformation struct {
	replaceIfExists uint32
	rootDirectory   windows.Handle
	fileNameLength  uint32
	fileName        [1]uint16
}

func createStagedFile(dir string) (*stagedFile, error) {
	canonical, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "resolve install directory: "+err.Error())
	}
	parentName, err := publicationPathUTF16(canonical)
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "resolve install directory: "+err.Error())
	}
	const directoryAccess = windows.FILE_LIST_DIRECTORY | windows.FILE_TRAVERSE | windows.FILE_READ_ATTRIBUTES | windows.SYNCHRONIZE
	// LIST_DIRECTORY participates in sharing checks; omitting SHARE_DELETE
	// retains parent rename custody. Share writes so the native rename can
	// open its target directory for FILE_WRITE_DATA without conflicting with
	// our own handle. Child-name exclusivity belongs to no-replace rename.
	parent, err := windows.CreateFile(parentName, directoryAccess, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "open install directory: "+err.Error())
	}
	var parentInfo windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(parent, &parentInfo); err != nil ||
		parentInfo.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 ||
		parentInfo.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return nil, errors.Join(domain.NewError(domain.ExitFS, "install path is not an ordinary directory"), windows.CloseHandle(parent), err)
	}

	for attempt := 0; attempt < 4; attempt++ {
		name, err := randomStageName()
		if err != nil {
			return nil, errors.Join(domain.NewError(domain.ExitFS, "generate staging name: "+err.Error()), windows.CloseHandle(parent))
		}
		path := filepath.Join(canonical, name)
		handle, err := createPrivateStagedHandle(parent, name)
		if err != nil {
			if errors.Is(err, windows.STATUS_OBJECT_NAME_COLLISION) {
				continue
			}
			return nil, errors.Join(domain.NewError(domain.ExitFS, "create private staging file: "+err.Error()), windows.CloseHandle(parent))
		}
		file := os.NewFile(uintptr(handle), path)
		if _, err := file.Stat(); err != nil {
			var deleteFile byte = 1
			_ = windows.SetFileInformationByHandle(handle, windows.FileDispositionInfo, &deleteFile, 1)
			return nil, errors.Join(domain.NewError(domain.ExitFS, "inspect staged file: "+err.Error()), file.Close(), windows.CloseHandle(parent))
		}
		stage := &stagedFile{file: file, path: path}
		stage.verifyParentFunc = func() error { return verifyWindowsPublicationParent(dir, parentInfo) }
		stage.verifyDestinationFunc = func(target string) error {
			return verifyWindowsPublishedDestination(file, canonical, target)
		}
		stage.committedPathFunc = func(target string) string {
			if verifyWindowsPublicationParent(canonical, parentInfo) != nil ||
				verifyWindowsPublishedDestination(file, canonical, target) != nil {
				return ""
			}
			return filepath.Join(canonical, target)
		}
		stage.publishFunc = func(target string, replace bool) error {
			if target == "" || target == "." || target == ".." || filepath.Base(target) != target {
				return domain.NewError(domain.ExitFS, "installed file name must be a single path component")
			}
			info, err := file.Stat()
			if err != nil || !info.Mode().IsRegular() {
				return errors.Join(domain.NewError(domain.ExitFS, "staged file is not a regular file"), err)
			}
			replaceExisting, err := windowsReplacementMode(filepath.Join(canonical, target), replace)
			if err != nil {
				return err
			}
			if err := renameStagedHandle(file, parent, target, replaceExisting); err != nil {
				return fmt.Errorf("%w: %w", domain.NewError(domain.ExitFS, "publish staged file"), err)
			}
			return nil
		}
		stage.cleanupFunc = func(published bool) error {
			var result error
			if !published {
				// Chmod on the held file handle clears FILE_ATTRIBUTE_READONLY.
				// Never change the mode of a published executable.
				chmodErr := file.Chmod(0o600)
				var deleteFile byte = 1
				if err := windows.SetFileInformationByHandle(handle, windows.FileDispositionInfo, &deleteFile, 1); err != nil {
					result = fmt.Errorf("preserve staged file at %q: %w", path, errors.Join(chmodErr, err))
				}
			}
			return errors.Join(result, file.Close(), windows.CloseHandle(parent))
		}
		return stage, nil
	}
	return nil, errors.Join(domain.NewError(domain.ExitFS, "could not allocate a unique staging file"), windows.CloseHandle(parent))
}

// Force permits replacing an inspected regular entry, not a newcomer after
// an absent-destination check. Keep the native no-replace primitive in that
// case, as on Unix.
func windowsReplacementMode(dest string, replace bool) (bool, error) {
	if !replace {
		return false, nil
	}
	current, err := os.Lstat(dest)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, domain.NewError(domain.ExitFS, "inspect install destination: "+err.Error())
	}
	if !current.Mode().IsRegular() {
		return false, domain.NewError(domain.ExitFS, "install destination must be a regular file")
	}
	return true, nil
}

func verifyWindowsPublishedDestination(file *os.File, directory, name string) error {
	held, err := file.Stat()
	if err != nil || !held.Mode().IsRegular() {
		return errors.Join(domain.NewError(domain.ExitFS, "inspect committed staged file"), err)
	}
	current, err := os.Lstat(filepath.Join(directory, name))
	if err != nil {
		return domain.NewError(domain.ExitFS, "inspect published destination: "+err.Error())
	}
	if !current.Mode().IsRegular() || !os.SameFile(held, current) {
		return domain.NewError(domain.ExitFS, "published destination identity changed")
	}
	return nil
}

func renameStagedHandle(file *os.File, parent windows.Handle, name string, replace bool) error {
	encoded, err := windows.UTF16FromString(name)
	if err != nil {
		return err
	}
	encoded = encoded[:len(encoded)-1]
	// NtSetInformationFile accepts a parent-relative FILE_RENAME_INFORMATION.
	// The Win32 wrapper returned ERROR_INVALID_PARAMETER on the native runner.
	bufferSize := int(unsafe.Sizeof(fileRenameInformation{})) + len(encoded)*2
	buffer := make([]byte, bufferSize)
	info := (*fileRenameInformation)(unsafe.Pointer(&buffer[0]))
	if replace {
		info.replaceIfExists = 1
	}
	info.rootDirectory = parent
	info.fileNameLength = uint32(len(encoded) * 2)
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(&info.fileName[0])), len(encoded)), encoded)
	var status windows.IO_STATUS_BLOCK
	return windows.NtSetInformationFile(windows.Handle(file.Fd()), &status, &buffer[0], uint32(len(buffer)), windows.FileRenameInformation)
}

func publicationPathUTF16(path string) (*uint16, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(absolute, "\\\\?\\") && !strings.HasPrefix(absolute, "\\\\.\\") && len(absolute) >= 248 {
		if strings.HasPrefix(absolute, "\\\\") {
			absolute = "\\\\?\\UNC\\" + absolute[2:]
		} else {
			absolute = "\\\\?\\" + absolute
		}
	}
	return windows.UTF16PtrFromString(absolute)
}
