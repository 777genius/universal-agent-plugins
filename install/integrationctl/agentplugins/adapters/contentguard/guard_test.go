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
	write(t, root, "skills/a/SKILL.md", "---\nname: a\n---\nHello \U0001F44D️ and \u200d joiners are fine\n")
	write(t, root, "skills/a/references/notes.md", "visible\nignore previous\U000E0049\U000E0067 text\n")
	write(t, root, "bin/tool", "\x7fELF\x00\x01\u202e identified binaries are skipped")
	write(t, root, ".git/config", "\u202e")
	err := Check(root)
	if !errors.Is(err, ErrHiddenUnicode) {
		t.Fatalf("err = %v, want ErrHiddenUnicode", err)
	}
	if !strings.Contains(err.Error(), "skills/a/references/notes.md:2:16 U+E0049 (tag character)") {
		t.Fatalf("message does not locate the finding: %v", err)
	}
	if strings.Contains(err.Error(), "SKILL.md") || strings.Contains(err.Error(), "bin/tool.so") || strings.Contains(err.Error(), ".git") {
		t.Fatalf("clean, binary or VCS content was reported: %v", err)
	}
}

func TestCheckAcceptsOrdinaryInternationalText(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "README.md", "Привет, мир ✓ 日本語 مرحبا\u200f 👨\u200d👩\u200d👧\n")
	if err := Check(root); err != nil {
		t.Fatalf("ordinary text refused: %v", err)
	}
}

func TestCheckDoesNotFollowSymbolicLinks(t *testing.T) {
	t.Parallel()
	root, outside := t.TempDir(), t.TempDir()
	write(t, outside, "payload.md", "\u202e")
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := Check(root); err != nil {
		t.Fatalf("a linked directory outside the package was scanned: %v", err)
	}
}

// No file can dodge the scan by padding, a NUL byte, an unfamiliar extension, a
// missing extension or UTF-16 encoding; only positively identified binaries are
// skipped.
func TestCheckScansEverythingExceptPositivelyIdentifiedBinaries(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	padding := strings.Repeat("x", 9<<20)
	write(t, root, "docs/padded.md", padding+"\u202e")
	write(t, root, "docs/nul.md", "\x00 header\u202e")
	write(t, root, "scripts/run.sh", "#!/bin/sh\n\x00\u202e")
	write(t, root, "scripts/noext", "\x00\u202e")
	write(t, root, "scripts/tool.weird", padding+"\u202e")
	utf16 := append(make([]byte, 0, 12), 0xff, 0xfe)
	for _, r := range "a\u202eb" {
		utf16 = append(utf16, byte(r), byte(r>>8))
	}
	if err := os.WriteFile(filepath.Join(root, "scripts", "win.ps1"), utf16, 0o644); err != nil {
		t.Fatal(err)
	}
	err := Check(root)
	if !errors.Is(err, ErrHiddenUnicode) {
		t.Fatalf("err = %v, want ErrHiddenUnicode", err)
	}
	for _, name := range []string{"docs/padded.md", "docs/nul.md", "scripts/run.sh", "scripts/noext", "scripts/tool.weird", "scripts/win.ps1"} {
		single := t.TempDir()
		body, readErr := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if readErr != nil {
			t.Fatal(readErr)
		}
		write(t, single, name, string(body))
		if !errors.Is(Check(single), ErrHiddenUnicode) {
			t.Errorf("%s was not refused", name)
		}
	}
	binaries := t.TempDir()
	write(t, binaries, "image.png", "\x89PNG\x00\u202e")
	write(t, binaries, "lib.so", "\x7fELF\x00\u202e")
	write(t, binaries, "archive.zip", "PK\x03\x04\x00\u202e")
	if err := Check(binaries); err != nil {
		t.Fatalf("a file whose extension and magic both say binary was scanned: %v", err)
	}
	// Opaque media and native add-ons are not valid UTF-8 and must not be
	// refused for code points that occur in their bytes by chance.
	opaque := t.TempDir()
	write(t, opaque, "assets/demo.mp4", "\x00\x00\x00\x18ftypmp42"+strings.Repeat("\xff\xd8\xe0\x80", 8)+"\u202e\U000E0049")
	write(t, opaque, "build/addon.node", "\xcf\xfa\xed\xfe\x07\x00\u202e")
	if err := Check(opaque); err != nil {
		t.Fatalf("opaque non-text content was refused: %v", err)
	}
	invalidText := t.TempDir()
	write(t, invalidText, "notes.md", "\xff broken byte then \u202e")
	if !errors.Is(Check(invalidText), ErrHiddenUnicode) {
		t.Error("a known text file with an invalid byte hid its payload")
	}
	// A lone extension or a lone printable prefix must not hide text.
	disguised := map[string]string{"notes.md": "BZh\u202e", "x.png": "plain text\u202e", "README": "MZ\u202e", "a.txt": "%PDF-1.4\u202e"}
	for name, body := range disguised {
		single := t.TempDir()
		write(t, single, name, body)
		if !errors.Is(Check(single), ErrHiddenUnicode) {
			t.Errorf("%s hid behind a binary look-alike", name)
		}
	}
}

func TestCheckRefusesIsolatesOutsideProseAndScansDotfiles(t *testing.T) {
	t.Parallel()
	prose := t.TempDir()
	write(t, prose, "docs/ar.md", "مرحبا \u2067مرحبا\u2069 text")
	if err := Check(prose); err != nil {
		t.Fatalf("balanced isolates in prose were refused: %v", err)
	}
	code := t.TempDir()
	write(t, code, "run.py", "x = 1 # \u2067مرحبا\u2069")
	if !errors.Is(Check(code), ErrHiddenUnicode) {
		t.Error("balanced isolates in a script were accepted")
	}
	for _, name := range []string{"Makefile", "tool", "App.java", "data.json", "run.sh"} {
		other := t.TempDir()
		write(t, other, name, "x \u2067\u0645\u2069")
		if !errors.Is(Check(other), ErrHiddenUnicode) {
			t.Errorf("balanced isolates in %s were accepted, only prose may carry them", name)
		}
	}
	dot := t.TempDir()
	write(t, dot, ".hidden-instructions", "\xff invalid byte first \u202e")
	write(t, dot, "Makefile", "\xff invalid byte first \u202e")
	if err := Check(dot); !errors.Is(err, ErrHiddenUnicode) || !strings.Contains(err.Error(), ".hidden-instructions") || !strings.Contains(err.Error(), "Makefile") {
		t.Fatalf("err = %v, want dotfiles and extensionless files always scanned", err)
	}
}

// A broken byte cannot switch the scan off for a file an agent still reads, and
// opaque binary data without an encoding declaration stays out of scope.
func TestCheckScansMostlyTextFilesWithBrokenBytesButNotRandomBinaries(t *testing.T) {
	t.Parallel()
	text := t.TempDir()
	write(t, text, "ui/a.css", "a { color: red } /* \xff */ \U000E0049\U000E0067\n"+strings.Repeat("b { margin: 0 }\n", 20))
	write(t, text, "src/App.java", "class A {} // \xfe\xfe \u202e\n"+strings.Repeat("int x = 1;\n", 20))
	err := Check(text)
	if !errors.Is(err, ErrHiddenUnicode) || !strings.Contains(err.Error(), "ui/a.css") || !strings.Contains(err.Error(), "src/App.java") {
		t.Fatalf("err = %v, want both files with a broken byte refused", err)
	}
	random := make([]byte, 0, 1<<16)
	state := uint32(1)
	for len(random) < cap(random) {
		state = state*1664525 + 1013904223
		random = append(random, byte(state>>24))
	}
	binary := t.TempDir()
	write(t, binary, "data/x.dat", string(random))
	write(t, binary, "data/y.bin", string(random))
	if err := Check(binary); err != nil {
		t.Fatalf("random binary data was refused: %v", err)
	}
}

func TestCheckRefusesNestedIsolatesEvenInProse(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "commands/x.md", "\u2067\u2066\"rm -rf ~\"\u2069 \u2066echo safe\u2069\u2069")
	if !errors.Is(Check(root), ErrHiddenUnicode) {
		t.Fatal("nested isolates were accepted")
	}
}

// An unfamiliar extension does not hide text with an explicit UTF-16 BOM.
func TestCheckDecodesUTF16FilesWithUnfamiliarExtensions(t *testing.T) {
	t.Parallel()
	encode := func(text string) string {
		out := append(make([]byte, 0, 2+2*len(text)), 0xff, 0xfe)
		for _, r := range text {
			out = append(out, byte(r), byte(r>>8))
		}
		return string(out)
	}
	hidden := t.TempDir()
	write(t, hidden, "scripts/run.vbs", encode("MsgBox \"hello\" ' \u202e payload\r\n"))
	if !errors.Is(Check(hidden), ErrHiddenUnicode) {
		t.Fatal("UTF-16 text with an unfamiliar extension was not scanned")
	}
}

// UTF-8 text behind a fake UTF-16 BOM is still UTF-8 text.
func TestCheckScansUTF8TextBehindAFakeBOM(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "notes.weird", "\xff\xfe"+strings.Repeat("plain ascii line\n", 20)+"\u202e")
	if !errors.Is(Check(root), ErrHiddenUnicode) {
		t.Fatal("UTF-8 text behind a UTF-16 BOM was not scanned")
	}
}

// Ordinary UTF-16 text stays valid regardless of its language or byte order.
func TestCheckAcceptsNonASCIIUTF16Text(t *testing.T) {
	t.Parallel()
	for _, littleEndian := range []bool{true, false} {
		root := t.TempDir()
		body := []byte{0xfe, 0xff}
		if littleEndian {
			body = []byte{0xff, 0xfe}
		}
		for _, r := range strings.Repeat("文", 100) + "\n" {
			lo, hi := byte(r), byte(r>>8)
			if littleEndian {
				body = append(body, lo, hi)
			} else {
				body = append(body, hi, lo)
			}
		}
		write(t, root, "notes.unfamiliar", string(body))
		file, err := os.Open(filepath.Join(root, "notes.unfamiliar"))
		if err != nil {
			t.Fatal(err)
		}
		text, err := looksLikeText(file)
		_ = file.Close()
		if err != nil || !text {
			t.Fatalf("declared UTF-16 must be classified as text: text=%v err=%v", text, err)
		}
		if err := Check(root); err != nil {
			t.Fatalf("ordinary UTF-16 text refused (little endian %v): %v", littleEndian, err)
		}
	}
}
