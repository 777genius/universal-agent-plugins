//go:build windows

package fs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
	"golang.org/x/sys/windows"
)

// This is the native WDK FILE_RENAME_INFORMATION_EX layout passed to
// NtSetInformationFile. RootDirectory is a pointer-sized HANDLE; 64-bit
// alignment inserts padding before it, while 32-bit Windows does not.
type fileRenameInformation struct {
	flags          uint32
	rootDirectory  windows.Handle
	fileNameLength uint32
	fileName       [1]uint16
}

const (
	fileRenameRootDirectoryOffset  = (unsafe.Sizeof(uint32(0)) + unsafe.Alignof(windows.Handle(0)) - 1) &^ (unsafe.Alignof(windows.Handle(0)) - 1)
	fileRenameFileNameLengthOffset = fileRenameRootDirectoryOffset + unsafe.Sizeof(windows.Handle(0))
	fileRenameFileNameOffset       = fileRenameFileNameLengthOffset + unsafe.Sizeof(uint32(0))
	fileRenameInformationSize      = (fileRenameFileNameOffset + unsafe.Sizeof(uint16(0)) +
		unsafe.Alignof(fileRenameInformation{}) - 1) &^ (unsafe.Alignof(fileRenameInformation{}) - 1)
)

// Compile-time assertions protect both native HANDLE layouts. The Windows/386
// cross-build evaluates the 32-bit offsets; native Windows builds evaluate 64-bit.
var (
	_ [unsafe.Offsetof(fileRenameInformation{}.rootDirectory) - fileRenameRootDirectoryOffset]byte
	_ [fileRenameRootDirectoryOffset - unsafe.Offsetof(fileRenameInformation{}.rootDirectory)]byte
	_ [unsafe.Offsetof(fileRenameInformation{}.fileNameLength) - fileRenameFileNameLengthOffset]byte
	_ [fileRenameFileNameLengthOffset - unsafe.Offsetof(fileRenameInformation{}.fileNameLength)]byte
	_ [unsafe.Offsetof(fileRenameInformation{}.fileName) - fileRenameFileNameOffset]byte
	_ [fileRenameFileNameOffset - unsafe.Offsetof(fileRenameInformation{}.fileName)]byte
	_ [unsafe.Sizeof(fileRenameInformation{}) - fileRenameInformationSize]byte
	_ [fileRenameInformationSize - unsafe.Sizeof(fileRenameInformation{})]byte
)

func createStagedFile(dir string) (*stagedFile, error) {
	canonical, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "resolve install directory: "+err.Error())
	}
	parentName, err := publicationPathUTF16(canonical)
	if err != nil {
		return nil, domain.NewError(domain.ExitFS, "resolve install directory: "+err.Error())
	}
	const directoryAccess = windows.FILE_LIST_DIRECTORY | windows.FILE_TRAVERSE | windows.FILE_READ_ATTRIBUTES | windows.READ_CONTROL | windows.SYNCHRONIZE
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
		var replacementTarget windows.Handle
		var replacementAncestors []windows.Handle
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
			replaceExisting, targetHandle, ancestors, err := windowsReplacementMode(parent, canonical, target, replace)
			if err != nil {
				return fmt.Errorf("%w: %w", domain.NewError(domain.ExitFS, "publish staged file"), err)
			}
			replacementTarget = targetHandle
			replacementAncestors = ancestors
			if err := renameStagedHandle(file, parent, target, replaceExisting); err != nil {
				return fmt.Errorf("%w: %w", domain.NewError(domain.ExitFS, "publish staged file"), err)
			}
			return nil
		}
		stage.cleanupFunc = func(published bool) error {
			var result error
			if replacementTarget != 0 {
				result = errors.Join(result, windows.CloseHandle(replacementTarget))
				replacementTarget = 0
			}
			for _, ancestor := range replacementAncestors {
				result = errors.Join(result, windows.CloseHandle(ancestor))
			}
			replacementAncestors = nil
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

// Force replaces an existing regular file only when the held directory and
// target have a stable, trusted cross-principal security boundary. An absent
// target always uses the native no-replace rename, which preserves newcomers.
func windowsReplacementMode(parent windows.Handle, directory, name string, replace bool) (bool, windows.Handle, []windows.Handle, error) {
	if !replace {
		return false, 0, nil, nil
	}
	// Request DELETE in the restrictive probe as well as read-data access.
	// This explicitly checks whether an existing reader permits delete sharing;
	// POSIX rename's open-handle semantics are not a substitute for that check.
	probe, probeInfo, err := openWindowsReplacementTarget(parent, name, windows.DELETE, windows.FILE_SHARE_READ)
	if errors.Is(err, windows.STATUS_OBJECT_NAME_NOT_FOUND) {
		return false, 0, nil, nil
	}
	if err != nil {
		return false, 0, nil, errors.Join(domain.NewError(domain.ExitFS, "inspect install destination: "+err.Error()), err)
	}
	var ancestors []windows.Handle
	closeProbe := func(primary error) error {
		for _, ancestor := range ancestors {
			primary = errors.Join(primary, windows.CloseHandle(ancestor))
		}
		return errors.Join(primary, windows.CloseHandle(probe))
	}
	trusted, err := windowsReplacementTrustedSIDs()
	if err != nil {
		return false, 0, nil, closeProbe(domain.NewError(domain.ExitFS, "inspect trusted publication identity: "+err.Error()))
	}
	if err := verifyWindowsReplacementParent(parent, directory, trusted); err != nil {
		return false, 0, nil, closeProbe(err)
	}
	ancestors, err = retainWindowsReplacementAncestry(parent, directory, trusted)
	if err != nil {
		return false, 0, nil, closeProbe(err)
	}
	if err := validateWindowsReplacementDACL(probe, false, trusted); err != nil {
		return false, 0, nil, closeProbe(err)
	}
	// The first open deliberately omits FILE_SHARE_WRITE and FILE_SHARE_DELETE.
	// It refuses pre-existing handles that can mutate or delete the target.
	// The second handle permits the atomic rename; the validated DACLs prevent
	// an untrusted principal from acquiring those rights after the probe.
	target, targetInfo, err := openWindowsReplacementTarget(parent, name, 0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE)
	if err != nil {
		return false, 0, nil, closeProbe(errors.Join(domain.NewError(domain.ExitFS, "reopen install destination: "+err.Error()), err))
	}
	if !sameWindowsReplacementIdentity(probeInfo, targetInfo) {
		return false, 0, nil, errors.Join(domain.NewError(domain.ExitFS, "install destination identity changed during inspection"),
			windows.CloseHandle(target), closeProbe(nil))
	}
	if err := validateWindowsReplacementDACL(target, false, trusted); err != nil {
		return false, 0, nil, errors.Join(err, windows.CloseHandle(target), closeProbe(nil))
	}
	if err := windows.CloseHandle(probe); err != nil {
		return false, 0, nil, errors.Join(domain.NewError(domain.ExitFS, "close install destination probe"), err, windows.CloseHandle(target), closeWindowsReplacementAncestors(ancestors))
	}
	return true, target, ancestors, nil
}

func openWindowsReplacementTarget(parent windows.Handle, name string, extraAccess, share uint32) (windows.Handle, windows.ByHandleFileInformation, error) {
	var empty windows.ByHandleFileInformation
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name ||
		strings.ContainsAny(name, "/\\:") || strings.IndexByte(name, 0) >= 0 {
		return 0, empty, domain.NewError(domain.ExitFS, "installed file name must be a single path component")
	}
	leaf, err := windows.NewNTUnicodeString(name)
	if err != nil {
		return 0, empty, err
	}
	attributes := windows.OBJECT_ATTRIBUTES{
		Length:        uint32(unsafe.Sizeof(windows.OBJECT_ATTRIBUTES{})),
		RootDirectory: parent,
		ObjectName:    leaf,
		Attributes:    windows.OBJ_CASE_INSENSITIVE,
	}
	var handle windows.Handle
	var status windows.IO_STATUS_BLOCK
	err = windows.NtCreateFile(&handle,
		uint32(windows.FILE_READ_DATA|windows.FILE_READ_ATTRIBUTES|windows.READ_CONTROL|windows.SYNCHRONIZE)|extraAccess,
		&attributes, &status, nil, 0, share, windows.FILE_OPEN,
		windows.FILE_NON_DIRECTORY_FILE|windows.FILE_OPEN_REPARSE_POINT|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	if err != nil {
		return 0, empty, err
	}
	fileType, err := windows.GetFileType(handle)
	if err != nil || fileType != windows.FILE_TYPE_DISK {
		return 0, empty, errors.Join(domain.NewError(domain.ExitFS, "install destination is not a disk file"),
			err, windows.CloseHandle(handle))
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return 0, empty, errors.Join(domain.NewError(domain.ExitFS, "inspect install destination handle"),
			err, windows.CloseHandle(handle))
	}
	if info.FileAttributes&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT) != 0 ||
		info.NumberOfLinks != 1 {
		return 0, empty, errors.Join(domain.NewError(domain.ExitFS, "install destination must be an unaliased regular file"),
			windows.CloseHandle(handle))
	}
	return handle, info, nil
}

func sameWindowsReplacementIdentity(left, right windows.ByHandleFileInformation) bool {
	return left.VolumeSerialNumber == right.VolumeSerialNumber &&
		left.FileIndexHigh == right.FileIndexHigh && left.FileIndexLow == right.FileIndexLow
}

// The trust boundary is the current user, SYSTEM, and Administrators.
// This is cross-principal protection, not isolation from same-user or elevated
// administrator processes; those principals retain their existing authority.
func windowsReplacementTrustedSIDs() ([]*windows.SID, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	trusted := []*windows.SID{user.User.Sid}
	for _, value := range []string{"S-1-5-18", "S-1-5-32-544", "S-1-3-0", "S-1-3-4"} {
		sid, err := windows.StringToSid(value)
		if err != nil {
			return nil, err
		}
		trusted = append(trusted, sid)
	}
	return trusted, nil
}

func windowsReplacementSIDTrusted(sid *windows.SID, trusted []*windows.SID) bool {
	if sid == nil || !sid.IsValid() {
		return false
	}
	for _, candidate := range trusted {
		if candidate != nil && sid.Equals(candidate) {
			return true
		}
	}
	return false
}

func verifyWindowsReplacementParent(parent windows.Handle, directory string, trusted []*windows.SID) error {
	name, err := publicationPathUTF16(directory)
	if err != nil {
		return err
	}
	// This read-only probe conflicts with pre-existing namespace writers and
	// DELETE-capable handles. The held parent itself is read-only and shares
	// read access, so it remains compatible with this probe.
	probe, err := windows.CreateFile(name,
		windows.FILE_LIST_DIRECTORY|windows.FILE_READ_ATTRIBUTES|windows.READ_CONTROL, windows.FILE_SHARE_READ,
		nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return errors.Join(domain.NewError(domain.ExitFS, "install directory has an incompatible open handle: "+err.Error()), err)
	}
	closeProbe := func(primary error) error {
		if closeErr := windows.CloseHandle(probe); closeErr != nil {
			return errors.Join(primary, domain.NewError(domain.ExitFS, "close install directory probe"), closeErr)
		}
		return primary
	}
	var current, held windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(probe, &current); err != nil {
		return closeProbe(errors.Join(domain.NewError(domain.ExitFS, "inspect install directory probe: "+err.Error()), err))
	}
	if err := windows.GetFileInformationByHandle(parent, &held); err != nil {
		return closeProbe(errors.Join(domain.NewError(domain.ExitFS, "inspect held install directory: "+err.Error()), err))
	}
	if current.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 ||
		current.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
		!sameWindowsReplacementIdentity(current, held) {
		return closeProbe(domain.NewError(domain.ExitFS, "install directory identity changed during replacement preflight"))
	}
	return closeProbe(validateWindowsReplacementDACL(parent, true, trusted))
}

// VOLUME_NAME_GUID resolves SUBST aliases to their real object, and excludes
// UNC/share roots. Only a bare local volume root ends inheritance naturally.
func windowsReplacementLocalVolumeRoot(handle windows.Handle) bool {
	const bufferSize = 1024
	buffer := make([]uint16, bufferSize)
	length, err := windows.GetFinalPathNameByHandle(handle, &buffer[0], bufferSize, 1) // VOLUME_NAME_GUID
	if err != nil || length == 0 || length >= bufferSize {
		return false
	}
	name := windows.UTF16ToString(buffer[:length])
	const prefix = `\\?\Volume{`
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, `}\`) {
		return false
	}
	guid := strings.TrimSuffix(strings.TrimPrefix(name, prefix), `}\`)
	_, err = windows.GUIDFromString("{" + guid + "}")
	return err == nil
}

func closeWindowsReplacementAncestors(handles []windows.Handle) error {
	var result error
	for _, handle := range handles {
		result = errors.Join(result, windows.CloseHandle(handle))
	}
	return result
}

// An unprotected DACL can receive new grants from any inheritance ancestor.
// Pin ordinary ancestors until a protected boundary and check their authority
// to change ACLs, not their unrelated permission to create sibling files.
func retainWindowsReplacementAncestry(parent windows.Handle, directory string, trusted []*windows.SID) (retained []windows.Handle, result error) {
	protected, err := windowsReplacementDACL(parent, true, false, trusted)
	if err != nil || protected || windowsReplacementLocalVolumeRoot(parent) {
		return nil, err
	}
	defer func() {
		if result != nil {
			result = errors.Join(result, closeWindowsReplacementAncestors(retained))
			retained = nil
		}
	}()
	paths := []string{directory}
	handles := []windows.Handle{parent}
	for range 64 {
		ancestor := filepath.Dir(paths[len(paths)-1])
		if ancestor == paths[len(paths)-1] {
			return retained, domain.NewError(domain.ExitFS, "install replacement inheritance has no protected boundary")
		}
		name, err := publicationPathUTF16(ancestor)
		if err != nil {
			return retained, err
		}
		handle, err := windows.CreateFile(name,
			windows.FILE_LIST_DIRECTORY|windows.FILE_READ_ATTRIBUTES|windows.READ_CONTROL|windows.SYNCHRONIZE,
			windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING,
			windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
		if err != nil {
			return retained, domain.NewError(domain.ExitFS, "open install inheritance ancestor: "+err.Error())
		}
		retained = append(retained, handle)
		paths, handles = append(paths, ancestor), append(handles, handle)
		var info windows.ByHandleFileInformation
		if err := windows.GetFileInformationByHandle(handle, &info); err != nil ||
			info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return retained, errors.Join(domain.NewError(domain.ExitFS, "install inheritance ancestor is not an ordinary directory"), err)
		}
		protected, err = windowsReplacementDACL(handle, true, true, trusted)
		if err != nil {
			return retained, err
		}
		if !protected && !windowsReplacementLocalVolumeRoot(handle) {
			continue
		}
		return retained, verifyWindowsReplacementChain(paths, handles)
	}
	return retained, domain.NewError(domain.ExitFS, "install replacement inheritance exceeds depth limit")
}

// Absolute acquisition alone cannot establish ancestry: a pathname may
// have moved before its ancestor was pinned. Reopen each child relative
// to the next retained parent and match the actual held identities.
func verifyWindowsReplacementChain(paths []string, handles []windows.Handle) error {
	for child := len(handles) - 2; child >= 0; child-- {
		leaf, err := windows.NewNTUnicodeString(filepath.Base(paths[child]))
		if err != nil {
			return err
		}
		attributes := windows.OBJECT_ATTRIBUTES{RootDirectory: handles[child+1], ObjectName: leaf, Attributes: windows.OBJ_CASE_INSENSITIVE}
		attributes.Length = uint32(unsafe.Sizeof(attributes))
		var probe windows.Handle
		var status windows.IO_STATUS_BLOCK
		err = windows.NtCreateFile(&probe, windows.FILE_LIST_DIRECTORY|windows.FILE_READ_ATTRIBUTES|windows.SYNCHRONIZE,
			&attributes, &status, nil, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, windows.FILE_OPEN,
			windows.FILE_DIRECTORY_FILE|windows.FILE_OPEN_REPARSE_POINT|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
		runtime.KeepAlive(leaf)
		if err != nil {
			return domain.NewError(domain.ExitFS, "bind install inheritance child: "+err.Error())
		}
		var actual, held windows.ByHandleFileInformation
		actualErr := windows.GetFileInformationByHandle(probe, &actual)
		heldErr := windows.GetFileInformationByHandle(handles[child], &held)
		closeErr := windows.CloseHandle(probe)
		if actualErr != nil || heldErr != nil || closeErr != nil || !sameWindowsReplacementIdentity(actual, held) ||
			actual.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return errors.Join(domain.NewError(domain.ExitFS, "install inheritance ancestry changed"), actualErr, heldErr, closeErr)
		}
	}
	return nil
}

func validateWindowsReplacementDACL(handle windows.Handle, directory bool, trusted []*windows.SID) error {
	_, err := windowsReplacementDACL(handle, directory, false, trusted)
	return err
}

func windowsReplacementDACL(handle windows.Handle, directory, authorityOnly bool, trusted []*windows.SID) (bool, error) {
	descriptor, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil || descriptor == nil || !descriptor.IsValid() {
		return false, errors.Join(domain.NewError(domain.ExitFS, "install replacement security descriptor is unavailable"), err)
	}
	owner, _, err := descriptor.Owner()
	if err != nil || !windowsReplacementSIDTrusted(owner, trusted) {
		return false, errors.Join(domain.NewError(domain.ExitFS, "install replacement owner is not trusted"), err)
	}
	control, _, err := descriptor.Control()
	if err != nil {
		return false, err
	}
	acl, _, err := descriptor.DACL()
	if err != nil || acl == nil || acl.AceCount == 0 {
		return false, errors.Join(domain.NewError(domain.ExitFS, "install replacement DACL is absent or permissive"), err)
	}
	const (
		fileDeleteChild     windows.ACCESS_MASK = 0x00000040
		fileAddFile         windows.ACCESS_MASK = 0x00000002
		fileAddSubdirectory windows.ACCESS_MASK = 0x00000004
	)
	unsafeRights := windows.ACCESS_MASK(windows.FILE_WRITE_DATA | windows.FILE_APPEND_DATA | windows.FILE_WRITE_EA |
		windows.FILE_WRITE_ATTRIBUTES | windows.DELETE | windows.WRITE_DAC | windows.WRITE_OWNER |
		windows.GENERIC_WRITE | windows.GENERIC_ALL | windows.MAXIMUM_ALLOWED | windows.ACCESS_SYSTEM_SECURITY)
	if directory {
		unsafeRights |= fileDeleteChild | fileAddFile | fileAddSubdirectory
	}
	if authorityOnly {
		unsafeRights = windows.WRITE_DAC | windows.WRITE_OWNER | windows.GENERIC_ALL | windows.MAXIMUM_ALLOWED
	}
	err = validateWindowsReplacementACEs(acl, unsafeRights, trusted)
	runtime.KeepAlive(descriptor)
	return control&windows.SE_DACL_PROTECTED != 0, err
}

func validateWindowsReplacementACEs(acl *windows.ACL, unsafeRights windows.ACCESS_MASK, trusted []*windows.SID) error {
	for index := uint32(0); index < uint32(acl.AceCount); index++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(acl, index, &ace); err != nil || ace == nil {
			return errors.Join(domain.NewError(domain.ExitFS, "install replacement DACL contains an unreadable ACE"), err)
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE &&
			ace.Header.AceType != windows.ACCESS_DENIED_ACE_TYPE {
			return domain.NewError(domain.ExitFS, "install replacement DACL contains an unsupported ACE")
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		if !sid.IsValid() {
			return domain.NewError(domain.ExitFS, "install replacement DACL contains an invalid trustee")
		}
		if ace.Header.AceType == windows.ACCESS_ALLOWED_ACE_TYPE &&
			!windowsReplacementSIDTrusted(sid, trusted) && ace.Mask&unsafeRights != 0 {
			return domain.NewError(domain.ExitFS, "install replacement DACL grants an untrusted namespace or file mutation right")
		}
	}
	return nil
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
	// Windows extended paths contain at most 32,767 UTF-16 code units.
	// Bound before multiplication so native lengths fit on 32-bit hosts too.
	nameUnits := len(encoded)
	if nameUnits > 32767 {
		return domain.NewError(domain.ExitFS, "installed file name exceeds the Windows UTF-16 limit")
	}
	nameBytes := uint32(nameUnits) * 2
	// Use the native parent-relative FILE_RENAME_INFORMATION with the Ex class.
	// The legacy class rejects a target with open handles; POSIX replacement
	// preserves those handles on the old object while new opens see the new file.
	// The Win32 wrapper returned ERROR_INVALID_PARAMETER on the native runner.
	bufferSize := uint32(unsafe.Sizeof(fileRenameInformation{})) + nameBytes
	buffer := make([]byte, bufferSize)
	info := (*fileRenameInformation)(unsafe.Pointer(&buffer[0]))
	if replace {
		info.flags = windows.FILE_RENAME_REPLACE_IF_EXISTS | windows.FILE_RENAME_POSIX_SEMANTICS
	}
	info.rootDirectory = parent
	info.fileNameLength = nameBytes
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(&info.fileName[0])), len(encoded)), encoded)
	var status windows.IO_STATUS_BLOCK
	// FILE_INFORMATION_CLASS::FileRenameInformationEx (Windows 10 1709+).
	// Do not fall back to a weaker operation if the filesystem refuses it.
	const fileRenameInformationEx uint32 = 65
	return windows.NtSetInformationFile(windows.Handle(file.Fd()), &status, &buffer[0], bufferSize, fileRenameInformationEx)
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
