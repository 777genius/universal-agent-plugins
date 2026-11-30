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
func createBundleStageDirectory(root *os.Root, name, _ string) error {
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name || strings.ContainsAny(name, "/\\:") {
		return fmt.Errorf("bundle staging name must be a single path component")
	}
	descriptor, err := privateBundleStageDescriptor()
	if err != nil {
		return err
	}
	parent, err := root.Open(".")
	if err != nil {
		return fmt.Errorf("open held bundle staging parent: %w", err)
	}
	createErr := createPrivateBundleDirectory(windows.Handle(parent.Fd()), name, descriptor)
	return errors.Join(createErr, parent.Close())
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

func createPrivateBundleDirectory(parent windows.Handle, name string, descriptor *windows.SECURITY_DESCRIPTOR) error {
	leaf, err := windows.NewNTUnicodeString(name)
	if err != nil {
		return err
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
	err = windows.NtCreateFile(&handle, windows.FILE_GENERIC_READ, &attributes, &status, nil,
		windows.FILE_ATTRIBUTE_NORMAL, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		windows.FILE_CREATE, windows.FILE_DIRECTORY_FILE|windows.FILE_OPEN_REPARSE_POINT, 0, 0)
	if err != nil {
		return fmt.Errorf("create private bundle staging directory: %w", err)
	}
	return windows.CloseHandle(handle)
}
