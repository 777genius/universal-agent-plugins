//go:build windows

package fs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// This fixture must receive a disposable, non-administrative local account.
// A distinct token performs real NTFS access checks; no same-user proxy is
// substituted. Ordinary local test runs need not provision a Windows account.
func staleAuthorityTestToken(t *testing.T) (windows.Token, string) {
	t.Helper()
	if os.Getenv("UAP_WINDOWS_A2_QUALIFY") != "1" {
		t.Skip("requires the disposable two-principal NTFS qualification fixture")
	}
	username, password := os.Getenv("UAP_WINDOWS_A2_USER"), os.Getenv("UAP_WINDOWS_A2_PASSWORD")
	if username == "" || password == "" {
		t.Fatal("qualification account credentials are missing")
	}
	user, err := windows.UTF16PtrFromString(username)
	if err != nil {
		t.Fatal("invalid qualification username")
	}
	secret, err := windows.UTF16FromString(password)
	if err != nil {
		t.Fatal("invalid qualification password")
	}
	defer clear(secret)
	local, err := windows.UTF16PtrFromString(".")
	if err != nil {
		t.Fatal(err)
	}
	var token windows.Token
	// LOGON32_LOGON_INTERACTIVE, LOGON32_PROVIDER_DEFAULT.
	ok, _, callErr := windows.NewLazySystemDLL("advapi32.dll").NewProc("LogonUserW").Call(
		uintptr(unsafe.Pointer(user)), uintptr(unsafe.Pointer(local)),
		uintptr(unsafe.Pointer(&secret[0])), 2, 0, uintptr(unsafe.Pointer(&token)))
	runtime.KeepAlive(user)
	runtime.KeepAlive(local)
	runtime.KeepAlive(secret)
	if ok == 0 {
		t.Fatalf("log on qualification account: %v", callErr)
	}
	t.Cleanup(func() {
		if err := token.Close(); err != nil {
			t.Error(err)
		}
	})
	identity, err := token.GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	sid := identity.User.Sid.String()
	if sid == windowsTestUserSID(t) || token.IsElevated() {
		t.Fatal("qualification account is not a distinct non-elevated user")
	}
	admin, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		t.Fatal(err)
	}
	groups, err := token.GetTokenGroups()
	if err != nil {
		t.Fatal(err)
	}
	for _, group := range groups.AllGroups() {
		if group.Sid.Equals(admin) {
			t.Fatal("qualification token belongs to Administrators, including deny-only membership")
		}
	}
	trusted, err := windowsReplacementTrustedSIDs()
	if err != nil || windowsReplacementSIDTrusted(identity.User.Sid, trusted) {
		t.Fatalf("qualification principal must be outside the trusted SID set: %v", err)
	}
	return token, sid
}

func withStaleAuthorityPrincipal(token windows.Token, sid string, action func() error) (err error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ok, _, callErr := windows.NewLazySystemDLL("advapi32.dll").NewProc("ImpersonateLoggedOnUser").Call(uintptr(token))
	if ok == 0 {
		return fmt.Errorf("impersonate qualification principal: %w", callErr)
	}
	defer func() {
		if revertErr := windows.RevertToSelf(); revertErr != nil {
			// Never return a still-impersonating thread to the Go scheduler.
			// RevertToSelf documents that the process should terminate on failure.
			fmt.Fprintln(os.Stderr, "qualification identity restoration failed:", revertErr)
			os.Exit(1)
		}
	}()
	actual, err := windows.GetCurrentThreadToken().GetTokenUser()
	if err != nil {
		return err
	}
	if actual.User.Sid.String() != sid {
		return errors.New("qualification thread is not the intended principal")
	}
	return action()
}

func openStaleAuthorityHandle(token windows.Token, sid, path string, rights uint32) (windows.Handle, error) {
	// CreateFileW may request auxiliary access (including SYNCHRONIZE)
	// beyond dwDesiredAccess. Use the native open so the narrowly granted
	// authority is the actual requested access mask, without a synchronous
	// open or backup intent. The access check still runs under the foreign
	// thread token, against an absolute pathname on the local NTFS volume.
	absolute, err := filepath.Abs(path)
	if err != nil {
		return 0, err
	}
	volume := filepath.VolumeName(absolute)
	if len(volume) != 2 || volume[1] != ':' {
		return 0, errors.New("qualification requires a local drive pathname")
	}
	name, err := windows.NewNTUnicodeString(`\??\` + absolute)
	if err != nil {
		return 0, err
	}
	attributes := windows.OBJECT_ATTRIBUTES{
		Length:     uint32(unsafe.Sizeof(windows.OBJECT_ATTRIBUTES{})),
		ObjectName: name,
		Attributes: windows.OBJ_CASE_INSENSITIVE,
	}
	var handle windows.Handle
	var status windows.IO_STATUS_BLOCK
	err = withStaleAuthorityPrincipal(token, sid, func() error {
		return windows.NtCreateFile(&handle, rights, &attributes, &status, nil, 0,
			windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
			windows.FILE_OPEN, windows.FILE_OPEN_REPARSE_POINT, 0, 0)
	})
	runtime.KeepAlive(name)
	if err != nil {
		if handle != 0 && handle != windows.InvalidHandle {
			return 0, errors.Join(err, windows.CloseHandle(handle))
		}
		return 0, err
	}
	return handle, nil
}

// Query only our own fixture handle, not the system handle table. A granted
// mask is evidence of the fixture's retained rights, not a production guard.
func requireRetainedAuthority(t *testing.T, handle windows.Handle, rights uint32) {
	t.Helper()
	// PUBLIC_OBJECT_BASIC_INFORMATION: 14 ULONGs on both native ABIs.
	var info [14]uint32
	var returned uint32
	status, _, _ := windows.NewLazySystemDLL("ntdll.dll").NewProc("NtQueryObject").Call(
		uintptr(handle), 0, uintptr(unsafe.Pointer(&info[0])),
		unsafe.Sizeof(info), uintptr(unsafe.Pointer(&returned)))
	if uint32(status) != 0 || returned != uint32(unsafe.Sizeof(info)) {
		t.Fatalf("query retained handle access: NTSTATUS=0x%08x size=%d", uint32(status), returned)
	}
	if info[1]&rights != rights {
		t.Fatalf("retained access mask 0x%08x lacks requested rights 0x%08x", info[1], rights)
	}
	t.Logf("retained access mask: 0x%08x", info[1])
}

// Observe the destination without relaxing the production sharing probe.
func readStaleAuthorityDestination(path string) ([]byte, error) {
	name, err := publicationPathUTF16(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(handle), path)
	body, readErr := io.ReadAll(file)
	return body, errors.Join(readErr, file.Close())
}

func requireStaleAuthorityNTFS(t *testing.T, path string) {
	t.Helper()
	handle, err := openWindowsPublicationParent(path)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(handle)
	var fsName [32]uint16
	if err := windows.GetVolumeInformationByHandle(handle, nil, 0, nil, nil, nil, &fsName[0], uint32(len(fsName))); err != nil {
		t.Fatal(err)
	}
	if windows.UTF16ToString(fsName[:]) != "NTFS" {
		t.Fatal("qualification must execute on native NTFS")
	}
}

// A current safe DACL is not proof that earlier granted handles are gone.
// This is a security acceptance test: it must remain red if publication
// succeeds with stale untrusted authority. A trusted control after closing
// the foreign handle guards against accepting arbitrary publication errors.
func TestWindowsA2RevokedPrincipalAuthority(t *testing.T) {
	token, foreignSID := staleAuthorityTestToken(t)
	const deleteChild = uint32(0x40)
	for _, tc := range []struct {
		name, object string
		rights       uint32
	}{
		{"target-write-dacl", "target", uint32(windows.WRITE_DAC)},
		{"target-write-owner", "target", uint32(windows.WRITE_OWNER)},
		{"parent-write-dacl", "parent", uint32(windows.WRITE_DAC)},
		{"parent-write-owner", "parent", uint32(windows.WRITE_OWNER)},
		{"parent-retained-delete-child-mask", "parent", deleteChild},
		{"parent-derived-target-delete", "parent", deleteChild},
		{"ancestor-write-dacl", "ancestor", uint32(windows.WRITE_DAC)},
		{"ancestor-write-owner", "ancestor", uint32(windows.WRITE_OWNER)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ancestor := t.TempDir()
			requireStaleAuthorityNTFS(t, ancestor)
			protectWindowsPublicationDirectory(t, ancestor)
			dir := filepath.Join(ancestor, "child")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(dir, "plugin.exe")
			if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
				t.Fatal(err)
			}
			path, directory := target, false
			switch tc.object {
			case "parent":
				path, directory = dir, true
			case "ancestor":
				path, directory = ancestor, true
			}
			inherit := ""
			if directory {
				inherit = "OICI"
			}
			owner := windowsTestUserSID(t)
			safe := "D:P(A;" + inherit + ";FA;;;" + owner + ")(A;" + inherit + ";FA;;;SY)(A;" + inherit + ";FA;;;BA)"
			grant := safe + fmt.Sprintf("(A;;0x%08x;;;%s)", tc.rights, foreignSID)
			setWindowsTestDACL(t, path, grant)
			handlePath, handleRights := path, tc.rights
			derivedDelete := tc.name == "parent-derived-target-delete"
			if derivedDelete {
				// DELETE on the child is granted at open via the parent's
				// FILE_DELETE_CHILD ACE, which does not inherit to the child.
				handlePath, handleRights = target, uint32(windows.DELETE)
			}
			stale, err := openStaleAuthorityHandle(token, foreignSID, handlePath, handleRights)
			if err != nil {
				t.Fatalf("foreign principal could not acquire the explicitly granted authority: %v", err)
			}
			defer func() {
				if stale != 0 {
					if err := windows.CloseHandle(stale); err != nil {
						t.Error(err)
					}
				}
			}()
			setWindowsTestDACL(t, path, safe)
			fresh, err := openStaleAuthorityHandle(token, foreignSID, handlePath, handleRights)
			if fresh != 0 && fresh != windows.InvalidHandle {
				_ = windows.CloseHandle(fresh)
			}
			if !errors.Is(err, windows.STATUS_ACCESS_DENIED) {
				t.Fatalf("fixture must revoke new opens for the foreign principal: %v", err)
			}
			requireRetainedAuthority(t, stale, handleRights)
			if tc.object == "ancestor" {
				descriptor, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
				if err != nil {
					t.Fatal(err)
				}
				control, _, err := descriptor.Control()
				if err != nil || control&windows.SE_DACL_PROTECTED != 0 {
					t.Fatalf("fixture must retain inheritance from the ancestor: %v", err)
				}
			}
			if tc.rights == uint32(windows.WRITE_DAC) {
				// Prove that the revoked handle can still execute SET_SECURITY
				// under the foreign identity without changing the safe DACL.
				descriptor, err := windows.SecurityDescriptorFromString(safe)
				if err != nil {
					t.Fatal(err)
				}
				// Exercise the granted WRITE_DAC directly; SetSecurityInfo
				// may perform extra access checks for ACL propagation.
				err = withStaleAuthorityPrincipal(token, foreignSID, func() error {
					status, _, _ := windows.NewLazySystemDLL("ntdll.dll").NewProc("NtSetSecurityObject").Call(
						uintptr(stale), uintptr(windows.DACL_SECURITY_INFORMATION), uintptr(unsafe.Pointer(descriptor)))
					if uint32(status) != 0 {
						return windows.NTStatus(uint32(status))
					}
					return nil
				})
				runtime.KeepAlive(descriptor)
				if err != nil {
					t.Fatalf("could not prove retained SET_SECURITY authority: %v", err)
				}
			}
			publish := func() error {
				return (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true)
			}
			publishErr := publish()
			// The retained child DELETE handle requires the observing open
			// to share DELETE too. os.ReadFile omits that share flag on
			// Windows, which would make the byte assertion inconclusive.
			body, readErr := readStaleAuthorityDestination(target)
			if publishErr == nil || readErr != nil || string(body) != "old" {
				t.Errorf("stale foreign %s was not refused with original bytes intact: publication=%v read=%v bytes=%q", tc.name, publishErr, readErr, body)
			} else if derivedDelete {
				if !errors.Is(publishErr, windows.STATUS_SHARING_VIOLATION) {
					t.Errorf("derived child DELETE must be refused by the native sharing check: %v", publishErr)
				}
			} else {
				// No production stale-authority refusal exists yet. Do not
				// qualify any incidental error as a successful security check.
				// Replace this deliberately inconclusive gate with a typed
				// refusal assertion when the real mechanism is implemented.
				t.Errorf("unclassified publication refusal; stale authority not qualified: %v", publishErr)
			}
			if err := windows.CloseHandle(stale); err != nil {
				t.Fatal(err)
			}
			stale = 0
			if err := publish(); err != nil {
				t.Fatalf("trusted control failed after closing foreign authority: %v", err)
			}
			body, readErr = os.ReadFile(target)
			if readErr != nil || string(body) != "new" {
				t.Fatalf("trusted control did not publish: %q %v", body, readErr)
			}
		})
	}
}
