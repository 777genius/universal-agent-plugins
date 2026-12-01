//go:build windows

package fs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

func windowsTestUserSID(t *testing.T) string {
	t.Helper()
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	return user.User.Sid.String()
}

func setWindowsTestDACL(t *testing.T, path, sddl string) {
	t.Helper()
	descriptor, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		t.Fatal(err)
	}
	acl, _, err := descriptor.DACL()
	if err != nil || acl == nil {
		t.Fatalf("test DACL unavailable: %v", err)
	}
	control, _, err := descriptor.Control()
	if err != nil {
		t.Fatal(err)
	}
	flags := windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION)
	if control&windows.SE_DACL_PROTECTED != 0 {
		flags |= windows.PROTECTED_DACL_SECURITY_INFORMATION
	} else {
		flags |= windows.UNPROTECTED_DACL_SECURITY_INFORMATION
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, flags, nil, nil, acl, nil); err != nil {
		t.Fatal(err)
	}
}

func protectWindowsPublicationDirectory(t *testing.T, path string) {
	t.Helper()
	sid := windowsTestUserSID(t)
	setWindowsTestDACL(t, path, "D:P(A;OICI;FA;;;"+sid+")(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
}

func openWindowsPublicationParent(dir string) (windows.Handle, error) {
	name, err := publicationPathUTF16(dir)
	if err != nil {
		return 0, err
	}
	const access = windows.FILE_LIST_DIRECTORY | windows.FILE_TRAVERSE | windows.FILE_READ_ATTRIBUTES | windows.READ_CONTROL | windows.SYNCHRONIZE
	return windows.CreateFile(name, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
}

func openWindowsDeleteParent(dir string) (windows.Handle, error) {
	name, err := publicationPathUTF16(dir)
	if err != nil {
		return 0, err
	}
	const deleteAccess = windows.DELETE | windows.FILE_READ_ATTRIBUTES | windows.SYNCHRONIZE
	return windows.CreateFile(name, deleteAccess,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
}

func TestPublishFileAtomicWindowsParentHandleRejectsIncompatibleDirectoryOpens(t *testing.T) {
	dir := t.TempDir()
	// A DELETE-capable open conflicts with retained parent rename custody.
	// Directory writes must stay shared for the publisher's native rename.
	writer, err := openWindowsDeleteParent(dir)
	if err != nil {
		t.Fatal(err)
	}
	if stage, err := createStagedFile(dir); err == nil {
		_ = stage.close(false)
		_ = windows.CloseHandle(writer)
		t.Fatal("publisher acquired a parent while a DELETE-capable handle held it")
	} else if !strings.Contains(err.Error(), "open install directory:") {
		_ = windows.CloseHandle(writer)
		t.Fatalf("publisher did not fail at the held parent open: %v", err)
	}
	if err := windows.CloseHandle(writer); err != nil {
		t.Fatal(err)
	}

	stage, err := createStagedFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	writer, err = openWindowsDeleteParent(dir)
	if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		if err == nil {
			_ = windows.CloseHandle(writer)
		}
		_ = stage.close(false)
		t.Fatalf("an incompatible directory-object open bypassed parent sharing: %v", err)
	}
	if err := os.Rename(dir, dir+".moved"); err == nil {
		_ = stage.close(false)
		t.Fatal("held publication parent could be renamed")
	}
	if err := writeStagedFile(stage.file, strings.NewReader("new"), 3, 0o755); err != nil {
		_ = stage.close(false)
		t.Fatal(err)
	}
	if err := stage.publish("plugin.exe", false); err != nil {
		_ = stage.close(stage.committed)
		t.Fatal(err)
	}
	if err := stage.close(true); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "plugin.exe"))
	if err != nil || string(body) != "new" {
		t.Fatalf("published bytes while parent handle was held: %q %v", body, err)
	}
	if err := os.Rename(dir, dir+".moved"); err != nil {
		t.Fatalf("parent rename custody leaked after publication release: %v", err)
	}
	if err := os.Rename(dir+".moved", dir); err != nil {
		t.Fatal(err)
	}
	writer, err = openWindowsDeleteParent(dir)
	if err != nil {
		t.Fatalf("parent remained locked after publication release: %v", err)
	}
	if err := windows.CloseHandle(writer); err != nil {
		t.Fatal(err)
	}
}

func TestPublishFileAtomicWindowsSharingFailureKeepsOld(t *testing.T) {
	dir := t.TempDir()
	protectWindowsPublicationDirectory(t, dir)
	target := filepath.Join(dir, "plugin.exe")
	if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ,
		nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true)
	if closeErr := syscall.CloseHandle(reader); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err == nil || !strings.Contains(err.Error(), "publish staged file:") ||
		(!errors.Is(err, windows.STATUS_SHARING_VIOLATION) && !errors.Is(err, windows.STATUS_ACCESS_DENIED) && !errors.Is(err, windows.STATUS_CANNOT_DELETE)) {
		t.Fatalf("expected native rename failure due to denied delete sharing, got %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "old" {
		t.Fatalf("old executable changed: %q %v", got, err)
	}
	if err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true); err != nil {
		t.Fatalf("replacement after handle release: %v", err)
	}
	got, err = os.ReadFile(target)
	if err != nil || string(got) != "new" {
		t.Fatalf("replacement after handle release: %q %v", got, err)
	}
}

func TestPublishFileAtomicWindowsStageHandleRetainsCustody(t *testing.T) {
	dir := t.TempDir()
	reader := publishReader{func(p []byte) (int, error) {
		candidates, err := filepath.Glob(filepath.Join(dir, ".plugin-kit-ai-install-*"))
		if err != nil {
			return 0, err
		}
		if len(candidates) != 1 {
			t.Fatalf("staged file count %d", len(candidates))
		}
		if err := os.Rename(candidates[0], candidates[0]+".moved"); err == nil {
			t.Fatal("another process renamed an open staged file")
		}
		if err := os.WriteFile(candidates[0], []byte("foreign"), 0o600); err == nil {
			t.Fatal("another process modified an open staged file")
		}
		return copy(p, "new"), io.EOF
	}}
	if err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin", reader, 3, 0o755, false); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "plugin"))
	if err != nil || string(body) != "new" {
		t.Fatalf("published bytes: %q %v", body, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected staging residue: %v %v", entries, err)
	}
}

func TestPublishFileAtomicWindowsSingleCharacterDestination(t *testing.T) {
	dir := t.TempDir()
	protectWindowsPublicationDirectory(t, dir)
	for _, tc := range []struct {
		body    string
		replace bool
	}{{"old", false}, {"new", true}} {
		if err := (OS{}).PublishFileAtomic(context.Background(), dir, "x", strings.NewReader(tc.body), 3, 0o755, tc.replace); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dir, "x"))
		if err != nil || string(got) != tc.body {
			t.Fatalf("published bytes: %q %v", got, err)
		}
	}
}

func TestPublishFileAtomicWindowsCancelledReadOnlyStageIsRemoved(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader := publishReader{func(p []byte) (int, error) {
		cancel()
		return copy(p, "new"), io.EOF
	}}
	err := (OS{}).PublishFileAtomic(ctx, dir, "plugin.exe", reader, 3, 0o555, false)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("cancelled read-only stage was retained: %v %v", entries, err)
	}
}

func TestPublishFileAtomicWindowsPublishedFileNotTemporary(t *testing.T) {
	dir := t.TempDir()
	if err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, false); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(filepath.Join(dir, "plugin.exe"))
	if err != nil {
		t.Fatal(err)
	}
	attributes, err := windows.GetFileAttributes(name)
	if err != nil {
		t.Fatal(err)
	}
	if attributes&windows.FILE_ATTRIBUTE_TEMPORARY != 0 {
		t.Fatal("published executable retains temporary file attribute")
	}
}

func TestPublishFileAtomicWindowsCommittedDestinationUsesHeldParent(t *testing.T) {
	dir := t.TempDir()
	canonicalDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	stage, err := createStagedFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeStagedFile(stage.file, strings.NewReader("new"), 3, 0o755); err != nil {
		_ = stage.close(false)
		t.Fatal(err)
	}
	if err := stage.publish("plugin.exe", false); err != nil {
		_ = stage.close(stage.committed)
		t.Fatal(err)
	}
	if !stage.committed {
		_ = stage.close(false)
		t.Fatal("successful native rename was not recorded as committed")
	}
	want := filepath.Join(canonicalDir, "plugin.exe")
	if got := stage.committedDestination("plugin.exe"); got != want {
		_ = stage.close(true)
		t.Fatalf("committed destination = %q, want %q", got, want)
	}
	if err := stage.close(true); err != nil {
		t.Fatal(err)
	}
}

func TestPublishFileAtomicWindowsForceAbsentUsesExclusivePublication(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "plugin.exe")
	stage, err := createStagedFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := stage.close(stage.committed); err != nil {
			t.Error(err)
		}
	}()
	parent, err := openWindowsPublicationParent(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(parent)
	replace, replacementTarget, ancestors, err := windowsReplacementMode(parent, dir, "plugin.exe", true)
	if err != nil || replace || replacementTarget != 0 || len(ancestors) != 0 {
		t.Fatalf("absent force destination must select exclusive publication: replace=%v target=%v err=%v", replace, replacementTarget, err)
	}
	// Model a newcomer after the absent decision and before the native commit.
	if err := os.WriteFile(target, []byte("newcomer"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeStagedFile(stage.file, strings.NewReader("payload"), 7, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := renameStagedHandle(stage.file, parent, "plugin.exe", replace); !errors.Is(err, windows.STATUS_OBJECT_NAME_COLLISION) {
		t.Fatalf("exclusive publication must refuse the newcomer: %v", err)
	}
	if stage.committed {
		t.Fatal("refused publication marked committed")
	}
	body, err := os.ReadFile(target)
	if err != nil || string(body) != "newcomer" {
		t.Fatalf("newcomer changed: %q %v", body, err)
	}
}

func TestPublishFileAtomicWindowsForceReplacementRejectsUntrustedParentGrant(t *testing.T) {
	dir := t.TempDir()
	sid := windowsTestUserSID(t)
	setWindowsTestDACL(t, dir, "D:P(A;OICI;FA;;;"+sid+")(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x00000046;;;WD)")
	target := filepath.Join(dir, "plugin.exe")
	if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true)
	if err == nil || !strings.Contains(err.Error(), "untrusted namespace or file mutation right") {
		t.Fatalf("untrusted parent namespace grant was accepted: %v", err)
	}
	body, err := os.ReadFile(target)
	if err != nil || string(body) != "old" {
		t.Fatalf("untrusted parent refusal changed old bytes: %q %v", body, err)
	}
}

func TestPublishFileAtomicWindowsForceReplacementInheritedAuthority(t *testing.T) {
	for _, tc := range []struct {
		name, ancestorGrant string
		refuse              bool
	}{
		{name: "trusted-inheritance"},
		{name: "ancestor-create-sibling", ancestorGrant: "0x00000002"},
		{name: "ancestor-write-dacl", ancestorGrant: "0x00040000", refuse: true},
		{name: "ancestor-write-owner", ancestorGrant: "0x00080000", refuse: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ancestor := t.TempDir()
			sid := windowsTestUserSID(t)
			sddl := "D:P(A;OICI;FA;;;" + sid + ")(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"
			if tc.ancestorGrant != "" {
				// Non-inheritable: the leaf remains closed, while this authority
				// can later introduce new inheritable grants on the ancestor.
				sddl += "(A;;" + tc.ancestorGrant + ";;;WD)"
			}
			setWindowsTestDACL(t, ancestor, sddl)
			dir := filepath.Join(ancestor, "ordinary-inherited-child")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(dir, "plugin.exe")
			if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
				t.Fatal(err)
			}
			descriptor := func(path string) *windows.SECURITY_DESCRIPTOR {
				t.Helper()
				d, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
				if err != nil {
					t.Fatal(err)
				}
				return d
			}
			before := descriptor(dir)
			control, _, err := before.Control()
			if err != nil || control&windows.SE_DACL_PROTECTED != 0 {
				t.Fatalf("fixture must inherit: %v", err)
			}
			ancestorBefore := descriptor(ancestor).String()
			targetBefore := descriptor(target).String()
			err = (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true)
			want := "new"
			if tc.refuse {
				want = "old"
				if err == nil || !strings.Contains(err.Error(), "untrusted namespace or file mutation right") {
					t.Fatalf("unsafe inheritance authority accepted: %v", err)
				}
			} else if err != nil {
				t.Fatalf("safe inherited replacement: %v", err)
			}
			body, readErr := os.ReadFile(target)
			if readErr != nil || string(body) != want {
				t.Fatalf("replacement bytes: %q %v", body, readErr)
			}
			if descriptor(dir).String() != before.String() || descriptor(ancestor).String() != ancestorBefore {
				t.Fatal("publication changed directory DACL/protection")
			}
			if tc.refuse && descriptor(target).String() != targetBefore {
				t.Fatal("refusal changed target DACL")
			}
		})
	}
}

func TestPublishFileAtomicWindowsForceReplacementRejectsDisconnectedAncestry(t *testing.T) {
	ancestor := t.TempDir()
	protectWindowsPublicationDirectory(t, ancestor)
	left, right := filepath.Join(ancestor, "left"), filepath.Join(ancestor, "right")
	for _, path := range []string{left, right} {
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	held, err := openWindowsPublicationParent(left)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := windows.CloseHandle(held); err != nil {
			t.Error(err)
		}
	}()
	trusted, err := windowsReplacementTrustedSIDs()
	if err != nil {
		t.Fatal(err)
	}
	retained, err := retainWindowsReplacementAncestry(held, right, trusted)
	if err == nil || len(retained) != 0 {
		t.Fatalf("disconnected ancestry accepted: handles=%v err=%v", retained, err)
	}
}

func TestPublishFileAtomicWindowsForceReplacementRejectsUntrustedTargetGrant(t *testing.T) {
	dir := t.TempDir()
	protectWindowsPublicationDirectory(t, dir)
	target := filepath.Join(dir, "plugin.exe")
	if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	sid := windowsTestUserSID(t)
	setWindowsTestDACL(t, target, "D:P(A;;FA;;;"+sid+")(A;;FA;;;SY)(A;;FA;;;BA)(A;;0x00010002;;;WD)")
	err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true)
	if err == nil || !strings.Contains(err.Error(), "untrusted namespace or file mutation right") {
		t.Fatalf("untrusted target grant was accepted: %v", err)
	}
	body, err := os.ReadFile(target)
	if err != nil || string(body) != "old" {
		t.Fatalf("untrusted target refusal changed old bytes: %q %v", body, err)
	}
}

func TestPublishFileAtomicWindowsForceReplacementPreexistingParentAuthorityBoundary(t *testing.T) {
	dir := t.TempDir()
	protectWindowsPublicationDirectory(t, dir)
	target := filepath.Join(dir, "plugin.exe")
	if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	name, err := publicationPathUTF16(dir)
	if err != nil {
		t.Fatal(err)
	}
	const fileDeleteChild = 0x00000040
	for _, tc := range []struct {
		name   string
		access uint32
	}{
		{name: "add-file", access: 0x00000002},
		{name: "delete-child", access: fileDeleteChild},
		{name: "write-DACL", access: uint32(windows.WRITE_DAC)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writer, err := windows.CreateFile(name, tc.access|windows.FILE_READ_ATTRIBUTES,
				windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
				nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
			if err != nil {
				t.Fatal(err)
			}
			err = (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true)
			if closeErr := windows.CloseHandle(writer); closeErr != nil {
				t.Fatal(closeErr)
			}
			want := "new"
			if tc.name == "add-file" {
				want = "old"
				if !errors.Is(err, windows.ERROR_SHARING_VIOLATION) && !errors.Is(err, windows.STATUS_SHARING_VIOLATION) {
					t.Fatalf("pre-existing data writer was not refused: %v", err)
				}
			} else if err != nil {
				// WRITE_DAC and DELETE_CHILD are not data/share categories;
				// current trusted-user authority is outside same-user isolation.
				t.Fatalf("trusted metadata-only parent handle blocked publication: %v", err)
			}
			body, err := os.ReadFile(target)
			if err != nil || string(body) != want {
				t.Fatalf("parent handle boundary bytes: %q %v", body, err)
			}
		})
	}
}

func TestPublishFileAtomicWindowsForceReplacementAllowsTrustedPreexistingTargetACLHandle(t *testing.T) {
	dir := t.TempDir()
	protectWindowsPublicationDirectory(t, dir)
	target := filepath.Join(dir, "plugin.exe")
	if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		t.Fatal(err)
	}
	writer, err := windows.CreateFile(name, uint32(windows.WRITE_DAC|windows.FILE_READ_ATTRIBUTES),
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true)
	if closeErr := windows.CloseHandle(writer); closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil {
		t.Fatalf("trusted metadata-only target handle blocked publication: %v", err)
	}
	body, err := os.ReadFile(target)
	if err != nil || string(body) != "new" {
		t.Fatalf("trusted target ACL handle compatibility bytes: %q %v", body, err)
	}
}

func TestPublishFileAtomicWindowsForceReplacementRejectsReparseTarget(t *testing.T) {
	dir := t.TempDir()
	protectWindowsPublicationDirectory(t, dir)
	foreign := filepath.Join(dir, "foreign.bin")
	target := filepath.Join(dir, "plugin.exe")
	if err := os.WriteFile(foreign, []byte("foreign"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(foreign, target); err != nil {
		t.Skipf("file symlink creation is unavailable: %v", err)
	}
	err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true)
	if err == nil {
		t.Fatal("force replacement accepted a reparse-point destination")
	}
	info, err := os.Lstat(target)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("reparse destination was changed: info=%v err=%v", info, err)
	}
	body, err := os.ReadFile(foreign)
	if err != nil || string(body) != "foreign" {
		t.Fatalf("reparse target changed foreign bytes: %q %v", body, err)
	}
}

func TestPublishFileAtomicWindowsForceReplacementRejectsPreexistingDeleteHandle(t *testing.T) {
	dir := t.TempDir()
	protectWindowsPublicationDirectory(t, dir)
	target := filepath.Join(dir, "plugin.exe")
	if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		t.Fatal(err)
	}
	writer, err := windows.CreateFile(name, uint32(windows.DELETE|windows.FILE_READ_ATTRIBUTES),
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true)
	if closeErr := windows.CloseHandle(writer); closeErr != nil {
		t.Fatal(closeErr)
	}
	if !errors.Is(err, windows.STATUS_SHARING_VIOLATION) {
		t.Fatalf("pre-existing DELETE-capable handle was not refused: %v", err)
	}
	body, err := os.ReadFile(target)
	if err != nil || string(body) != "old" {
		t.Fatalf("pre-existing DELETE handle refusal changed old bytes: %q %v", body, err)
	}
}

func TestPublishFileAtomicWindowsForceReplacementRejectsPreexistingDataWriter(t *testing.T) {
	for _, access := range []uint32{windows.FILE_WRITE_DATA} {
		t.Run(fmt.Sprintf("access-%x", access), func(t *testing.T) {
			dir := t.TempDir()
			protectWindowsPublicationDirectory(t, dir)
			target := filepath.Join(dir, "plugin.exe")
			if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
				t.Fatal(err)
			}
			name, err := syscall.UTF16PtrFromString(target)
			if err != nil {
				t.Fatal(err)
			}
			writer, err := windows.CreateFile(name, access|windows.FILE_READ_ATTRIBUTES,
				windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
				nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
			if err != nil {
				t.Fatal(err)
			}
			err = (OS{}).PublishFileAtomic(context.Background(), dir, "plugin.exe", strings.NewReader("new"), 3, 0o755, true)
			if closeErr := windows.CloseHandle(writer); closeErr != nil {
				t.Fatal(closeErr)
			}
			if !errors.Is(err, windows.STATUS_SHARING_VIOLATION) {
				t.Fatalf("pre-existing DELETE-capable handle was not refused: %v", err)
			}
			body, err := os.ReadFile(target)
			if err != nil || string(body) != "old" {
				t.Fatalf("pre-existing DELETE handle refusal changed old bytes: %q %v", body, err)
			}
		})
	}
}

func TestPublishFileAtomicWindowsLocalVolumeBoundary(t *testing.T) {
	subdir, err := openWindowsPublicationParent(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := windows.CloseHandle(subdir); err != nil {
			t.Error(err)
		}
	}()
	if windowsReplacementLocalVolumeRoot(subdir) {
		t.Fatal("subdirectory classified as volume root")
	}
	buffer := make([]uint16, 1024)
	length, err := windows.GetFinalPathNameByHandle(subdir, &buffer[0], uint32(len(buffer)), 1)
	if err != nil {
		t.Skipf("local volume GUID unavailable: %v", err)
	}
	if length == 0 || length >= uint32(len(buffer)) {
		t.Fatal("invalid final path length")
	}
	name := windows.UTF16ToString(buffer[:length])
	end := strings.Index(name, `}\`)
	if !strings.HasPrefix(name, `\\?\Volume{`) || end < 0 {
		t.Fatalf("not a local volume path: %q", name)
	}
	// Open the actual volume GUID root, never change its ACL or contents.
	root, err := openWindowsPublicationParent(name[:end+2])
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := windows.CloseHandle(root); err != nil {
			t.Error(err)
		}
	}()
	if !windowsReplacementLocalVolumeRoot(root) {
		t.Fatal("actual local volume root was not recognized")
	}
}

func TestPublishFileAtomicWindowsForceReplacementPreservesOpenReader(t *testing.T) {
	dir := t.TempDir()
	protectWindowsPublicationDirectory(t, dir)
	const leaf = "plugin-水.exe"
	target := filepath.Join(dir, leaf)
	if err := os.WriteFile(target, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	old := os.NewFile(uintptr(handle), target)
	defer func() {
		if err := old.Close(); err != nil {
			t.Error(err)
		}
	}()
	before, err := old.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if err := (OS{}).PublishFileAtomic(context.Background(), dir, leaf, strings.NewReader("new"), 3, 0o755, true); err != nil {
		t.Fatal(err)
	}
	previous, err := io.ReadAll(old)
	if err != nil || string(previous) != "old" {
		t.Fatalf("held reader no longer sees old bytes: %q %v", previous, err)
	}
	current, err := os.ReadFile(target)
	if err != nil || string(current) != "new" {
		t.Fatalf("published path does not see new bytes: %q %v", current, err)
	}
	after, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(before, after) {
		t.Fatal("replacement reused the old file object")
	}
}
