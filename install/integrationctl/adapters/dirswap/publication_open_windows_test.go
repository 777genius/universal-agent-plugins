//go:build windows

package dirswap

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestPublicationProofWindowsFresh(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "skill.md"), []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	identity, digest, err := publicationProof(root)
	if err != nil {
		t.Fatal(err)
	}
	again, repeatedDigest, err := publicationProof(root)
	if err != nil || identity == "" || len(digest) != 64 || again != identity || repeatedDigest != digest {
		t.Fatalf("unchanged publication proof: %q %q %v", again, repeatedDigest, err)
	}
}

func TestPublicationProofWindowsLazyFileInfo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "skill.md")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Do not prime Lstat's lazy identity with SameFile. The production
	// operation must acquire its own real metadata witness before the reader.
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	file, observed, err := openPublicationFile(path, before)
	if err != nil {
		t.Fatal(err)
	}
	defer closePublicationTestFile(t, file)
	opened, err := file.Stat()
	if err != nil || !os.SameFile(observed, opened) {
		t.Fatalf("stable witness did not join opened reader: %v", err)
	}
	body, err := io.ReadAll(file)
	if err != nil || string(body) != "original" {
		t.Fatalf("read bytes: %q %v", body, err)
	}
}

func closePublicationTestFile(t *testing.T, file *os.File) {
	t.Helper()
	if err := file.Close(); err != nil {
		t.Error(err)
	}
}

func TestPublicationProofWindowsRejectsReplacedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "skill.md")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	witness, err := openPublicationWitness(path)
	if err != nil {
		t.Fatal(err)
	}
	defer closePublicationTestFile(t, witness)
	before, err := witness.Stat()
	if err != nil {
		t.Fatal(err)
	}
	replacement := path + ".replacement"
	if err := os.WriteFile(replacement, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(replacement, before.ModTime(), before.ModTime()); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(replacement, path); err != nil {
		t.Fatal(err)
	}
	newWitness, err := openPublicationWitness(path)
	if err != nil {
		t.Fatal(err)
	}
	defer closePublicationTestFile(t, newWitness)
	after, err := newWitness.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if before.Mode() != after.Mode() || before.Size() != after.Size() ||
		!before.ModTime().Equal(after.ModTime()) || !samePublicationMetadata(before, after) {
		t.Fatal("replacement fixture must preserve every compared metadata field")
	}
	if publicationTestNativeID(t, witness) == publicationTestNativeID(t, newWitness) {
		t.Fatal("replacement fixture must have a distinct native volume/file identity")
	}
	file, _, err := openPublicationFile(path, before)
	if file != nil {
		closePublicationTestFile(t, file)
	}
	if err == nil {
		t.Fatal("accepted a different file object with identical bytes")
	}
	body, readErr := os.ReadFile(path)
	if readErr != nil || string(body) != "original" {
		t.Fatalf("replacement was modified: %q %v", body, readErr)
	}
}

func publicationTestNativeID(t *testing.T, file *os.File) [3]uint32 {
	t.Helper()
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(file.Fd()), &info); err != nil {
		t.Fatal(err)
	}
	if info.VolumeSerialNumber == 0 || info.FileIndexHigh == 0 && info.FileIndexLow == 0 {
		t.Fatal("native volume/file identity unavailable")
	}
	return [3]uint32{info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow}
}

func TestPublicationProofWindowsRejectsChangedMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "skill.md")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(path, 0o600); err != nil {
			t.Error(err)
		}
	})
	file, _, err := openPublicationFile(path, before)
	if file != nil {
		closePublicationTestFile(t, file)
	}
	if err == nil {
		t.Fatal("accepted changed file mode/attributes")
	}
}

func TestPublicationProofWindowsRejectsSymlinkWitness(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "skill.md")
	link := filepath.Join(dir, "link")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, link); err != nil {
		if errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) {
			t.Skip("Windows runner lacks symlink privilege")
		}
		t.Fatal(err)
	}
	before, err := os.Stat(link)
	if err != nil {
		t.Fatal(err)
	}
	file, _, err := openPublicationFile(link, before)
	if file != nil {
		closePublicationTestFile(t, file)
	}
	if err == nil {
		t.Fatal("accepted a symlink as the original regular file")
	}
}

func TestPublicationProofWindowsRootIdentity(t *testing.T) {
	root := filepath.Join(t.TempDir(), "publication")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(root)
	if err != nil {
		t.Fatal(err)
	}
	identity, err := directoryIdentity(root, before)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := os.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.Lstat(root)
	if err != nil {
		closePublicationTestFile(t, reader)
		t.Fatal(err)
	}
	verifyErr := verifyPublicationRoot(root, before, after, identity)
	closePublicationTestFile(t, reader)
	if verifyErr != nil {
		t.Fatalf("unchanged root with a held reader: %v", verifyErr)
	}
	if err := os.Rename(root, root+".original"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	after, err = os.Lstat(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyPublicationRoot(root, before, after, identity); err == nil {
		t.Fatal("accepted a substituted root")
	}
}

func TestPublicationProofWindowsLongPath(t *testing.T) {
	root := t.TempDir()
	if len(root) >= 248 {
		t.Fatal("long-member fixture requires a short publication root")
	}
	path := filepath.Join(root, strings.Repeat("nested-", 18), strings.Repeat("nested-", 18), "skill.md")
	if len(path) <= 260 {
		t.Fatal("fixture did not exceed the legacy Win32 path limit")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("original long-path bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	file, observed, err := openPublicationFile(path, before)
	if err != nil {
		t.Fatal(err)
	}
	opened, statErr := file.Stat()
	body, readErr := io.ReadAll(file)
	closePublicationTestFile(t, file)
	if statErr != nil || !os.SameFile(observed, opened) ||
		readErr != nil || string(body) != "original long-path bytes" {
		t.Fatalf("long-path witness/reader: stat=%v body=%q read=%v", statErr, body, readErr)
	}
	if _, _, err := publicationProof(root); err != nil {
		t.Fatalf("publication root with a long nested member: %v", err)
	}
}
