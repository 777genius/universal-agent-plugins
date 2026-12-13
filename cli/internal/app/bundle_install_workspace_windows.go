//go:build windows

package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// createBundleStageDirectory installs a protected DACL at creation time.
// Child files/directories inherit the current-user, SYSTEM and Administrators
// ACEs; an untrusted user of a shared destination parent cannot rewrite the
// staged tree between its digest check and handle-bound publication.
// The display path is not used for creation: resolve the leaf against the
// retained root, even if an ancestor has moved.
func createBundleStageDirectory(root *os.Root, name, path string) (*os.File, error) {
	return createBundleDirectory(root, name, path, windows.FILE_GENERIC_READ)
}

func createBundleDirectory(root *os.Root, name, path string, access uint32) (*os.File, error) {
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name || strings.ContainsAny(name, "/\\:") {
		return nil, fmt.Errorf("bundle staging name must be a single path component")
	}
	descriptor, err := privateBundleStageDescriptor()
	if err != nil {
		return nil, err
	}
	parent, err := root.Open(".")
	if err != nil {
		return nil, fmt.Errorf("open held bundle staging parent: %w", err)
	}
	handle, createErr := createPrivateBundleDirectory(windows.Handle(parent.Fd()), name, descriptor, access)
	closeErr := parent.Close()
	if createErr != nil {
		return nil, errors.Join(createErr, closeErr)
	}
	if closeErr != nil {
		return nil, errors.Join(closeErr, windows.CloseHandle(handle))
	}
	return os.NewFile(uintptr(handle), path), nil
}

func privateBundleStageDescriptor() (*windows.SECURITY_DESCRIPTOR, error) {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return nil, fmt.Errorf("open current process token for bundle staging ACL: %w", err)
	}
	user, tokenErr := token.GetTokenUser()
	closeErr := token.Close()
	if tokenErr != nil || closeErr != nil {
		return nil, fmt.Errorf("read current user SID for bundle staging ACL: %w", errors.Join(tokenErr, closeErr))
	}
	sid := user.User.Sid.String()
	if sid == "" {
		return nil, fmt.Errorf("current user SID unavailable for bundle staging ACL")
	}
	sddl := "O:" + sid + "D:P(A;OICI;FA;;;" + sid + ")(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"
	descriptor, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return nil, fmt.Errorf("build private bundle staging ACL: %w", err)
	}
	return descriptor, nil
}

func createPrivateBundleDirectory(parent windows.Handle, name string, descriptor *windows.SECURITY_DESCRIPTOR, access uint32) (windows.Handle, error) {
	leaf, err := windows.NewNTUnicodeString(name)
	if err != nil {
		return 0, err
	}
	attributes := windows.OBJECT_ATTRIBUTES{
		Length:             uint32(unsafe.Sizeof(windows.OBJECT_ATTRIBUTES{})),
		RootDirectory:      parent,
		ObjectName:         leaf,
		Attributes:         windows.OBJ_CASE_INSENSITIVE,
		SecurityDescriptor: descriptor,
	}
	var handle windows.Handle
	var status windows.IO_STATUS_BLOCK
	// Deny delete sharing from creation. Request directory data access
	// (FILE_LIST_DIRECTORY in FILE_GENERIC_READ): an attributes-only open
	// does not participate in the ordinary read/write/delete share checks.
	err = windows.NtCreateFile(&handle, access, &attributes, &status, nil,
		windows.FILE_ATTRIBUTE_NORMAL, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		windows.FILE_CREATE, windows.FILE_DIRECTORY_FILE|windows.FILE_OPEN_REPARSE_POINT|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	if err != nil {
		return 0, fmt.Errorf("create private bundle staging directory: %w", err)
	}
	return handle, nil
}

// Create the journal with the same protected DACL as staging, and hold DELETE
// authority on that exact directory from creation through cleanup. The held
// handle denies delete sharing; parent-object sharing alone cannot protect a
// child name. Never release custody and then remove a name.
func createBundleJournal(root *os.Root, name, path string) (os.FileInfo, func(bool) error, error) {
	file, err := createBundleDirectory(root, name, path, windows.FILE_GENERIC_READ|windows.DELETE)
	if errors.Is(err, windows.STATUS_OBJECT_NAME_COLLISION) {
		return nil, nil, errors.Join(os.ErrExist, err)
	}
	if err != nil {
		return nil, nil, err
	}
	identity, err := file.Stat()
	if err != nil {
		return nil, nil, errors.Join(err, closeBundleJournalHandle(file, true))
	}
	return identity, func(retain bool) error {
		return closeBundleJournalHandle(file, retain)
	}, nil
}

func closeBundleJournalHandle(file *os.File, retain bool) error {
	var dispositionErr error
	if !retain {
		// FileDispositionInfo removes the original directory only if empty.
		// A nonempty journal is evidence and must be retained.
		var remove byte = 1
		dispositionErr = windows.SetFileInformationByHandle(windows.Handle(file.Fd()), windows.FileDispositionInfo, &remove, 1)
	}
	return errors.Join(dispositionErr, file.Close())
}
