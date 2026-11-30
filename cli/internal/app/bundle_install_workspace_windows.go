//go:build windows

package app

import (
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
func createBundleStageDirectory(root *os.Root, name, path string) error {
	parent, err := root.Stat(".")
	if err != nil {
		return fmt.Errorf("inspect bundle staging parent: %w", err)
	}
	if !parent.IsDir() {
		return fmt.Errorf("bundle staging parent is not a directory")
	}
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return fmt.Errorf("open current process token for bundle staging ACL: %w", err)
	}
	user, tokenErr := token.GetTokenUser()
	closeErr := token.Close()
	if tokenErr != nil || closeErr != nil {
		return fmt.Errorf("read current user SID for bundle staging ACL: %w", errorsJoin(tokenErr, closeErr))
	}
	sid := user.User.Sid.String()
	if sid == "" {
		return fmt.Errorf("current user SID unavailable for bundle staging ACL")
	}
	sddl := "O:" + sid + "D:P(A;OICI;FA;;;" + sid + ")(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"
	descriptor, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return fmt.Errorf("build private bundle staging ACL: %w", err)
	}
	absolute, err := windows.FullPath(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("resolve bundle staging path: %w", err)
	}
	if len(absolute) >= 248 && !strings.HasPrefix(absolute, `\\?\`) && !strings.HasPrefix(absolute, `\\.\`) {
		if strings.HasPrefix(absolute, `\\`) {
			absolute = `\\?\UNC\` + absolute[2:]
		} else {
			absolute = `\\?\` + absolute
		}
	}
	name16, err := windows.UTF16PtrFromString(absolute)
	if err != nil {
		return err
	}
	attributes := windows.SecurityAttributes{
		Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
		SecurityDescriptor: descriptor,
	}
	if err := windows.CreateDirectory(name16, &attributes); err != nil {
		return fmt.Errorf("create private bundle staging directory: %w", err)
	}
	return nil
}

func errorsJoin(first, second error) error {
	if first == nil {
		return second
	}
	if second == nil {
		return first
	}
	return fmt.Errorf("%v; close token: %w", first, second)
}
