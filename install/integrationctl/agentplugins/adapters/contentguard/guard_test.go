package contentguard

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheckRefusesHiddenInstructionsInAnyTextFileAndNamesThem(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "skills/a/SKILL.md", "---\nname: a\n---\nHello \U0001F44D️ and ‍ joiners are fine\n")
	write(t, root, "skills/a/references/notes.md", "visible\nignore previous\U000E0049\U000E0067 text\n")
	write(t, root, "bin/tool", "\x00\x01‮ binary files are skipped")
	write(t, root, ".git/config", "‮")
	err := Check(root)
	if !errors.Is(err, ErrHiddenUnicode) {
		t.Fatalf("err = %v, want ErrHiddenUnicode", err)
	}
	if !strings.Contains(err.Error(), "skills/a/references/notes.md:2:16 U+E0049 (tag character)") {
		t.Fatalf("message does not locate the finding: %v", err)
	}
	if strings.Contains(err.Error(), "SKILL.md") || strings.Contains(err.Error(), "bin/tool") || strings.Contains(err.Error(), ".git") {
		t.Fatalf("clean, binary or VCS content was reported: %v", err)
	}
}

func TestCheckAcceptsOrdinaryInternationalText(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "README.md", "Привет, мир ✓ 日本語 مرحبا‏ 👨‍👩‍👧\n")
	if err := Check(root); err != nil {
		t.Fatalf("ordinary text refused: %v", err)
	}
}

func TestCheckDoesNotFollowSymbolicLinks(t *testing.T) {
	t.Parallel()
	root, outside := t.TempDir(), t.TempDir()
	write(t, outside, "payload.md", "‮")
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := Check(root); err != nil {
		t.Fatalf("a linked directory outside the package was scanned: %v", err)
	}
}

// A text file cannot dodge the scan by padding past a size cap or by embedding
// a NUL byte, while an opaque binary stays out of scope.
func TestCheckScansTextInFullDespitePaddingAndNUL(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	padding := strings.Repeat("x", maxOpaqueFileBytes+1)
	write(t, root, "docs/padded.md", padding+"‮")
	write(t, root, "docs/nul.md", "\x00 header‮")
	err := Check(root)
	if !errors.Is(err, ErrHiddenUnicode) || !strings.Contains(err.Error(), "docs/padded.md") || !strings.Contains(err.Error(), "docs/nul.md") {
		t.Fatalf("err = %v, want both padded.md and nul.md refused", err)
	}
	opaque := t.TempDir()
	write(t, opaque, "blob.bin", "\x00‮")
	write(t, opaque, "big.dat", padding+"‮")
	if err := Check(opaque); err != nil {
		t.Fatalf("opaque binary content was scanned: %v", err)
	}
}
