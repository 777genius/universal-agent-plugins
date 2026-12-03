// Package contentguard refuses package content that hides instructions from the
// person who reviews it. It reads an immutable package snapshot and works
// without the network or an external scanner, so it applies to every source and
// to every assessment path (signed index, cache or local scan).
package contentguard

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// maxReportedHits bounds the findings named in the refusal.
const maxReportedHits = 5

// textExtensions are files an agent or its tooling reads as text or runs as a
// script. They are scanned in full whatever their size, NUL content or magic
// number, so none of those can be used to skip the scan.
var textExtensions = map[string]struct{}{
	".md": {}, ".markdown": {}, ".mdx": {}, ".mdc": {}, ".txt": {}, ".rst": {}, ".rules": {}, ".prompt": {}, ".instructions": {},
	".json": {}, ".jsonc": {}, ".json5": {}, ".yaml": {}, ".yml": {}, ".toml": {}, ".xml": {}, ".html": {}, ".htm": {},
	".csv": {}, ".ini": {}, ".cfg": {}, ".conf": {}, ".env": {},
	".sh": {}, ".bash": {}, ".zsh": {}, ".fish": {}, ".ps1": {}, ".psm1": {}, ".bat": {}, ".cmd": {},
	".py": {}, ".js": {}, ".mjs": {}, ".cjs": {}, ".ts": {}, ".tsx": {}, ".jsx": {}, ".rb": {}, ".go": {}, ".rs": {}, ".lua": {}, ".pl": {}, ".php": {},
}

// binaryFormats lists, per extension, the magic numbers of well-known binary
// formats. A file with an extension that is not known text is scanned only when
// it is not one of these AND is dominantly valid UTF-8: real binary data is
// mostly invalid UTF-8, and scanning it would reject packages for code points
// that occur in compressed bytes by chance (about one in two million positions).
var binaryFormats = map[string][][]byte{
	".png": {[]byte("\x89PNG")}, ".jpg": {[]byte("\xff\xd8\xff")}, ".jpeg": {[]byte("\xff\xd8\xff")},
	".gif": {[]byte("GIF8")}, ".webp": {[]byte("RIFF")}, ".wav": {[]byte("RIFF")}, ".pdf": {[]byte("%PDF")},
	".zip": {[]byte("PK\x03\x04")}, ".jar": {[]byte("PK\x03\x04")}, ".gz": {[]byte("\x1f\x8b")}, ".tgz": {[]byte("\x1f\x8b")},
	".wasm": {[]byte("\x00asm")}, ".so": {[]byte("\x7fELF")},
}

// proseExtensions are the only files where a balanced bidirectional isolate is
// accepted, as UAX #9 recommends for right-to-left text. Everywhere else (source
// code, scripts, extensionless files, data) an isolate is refused, because
// reordering a displayed line is the Trojan Source attack and a file cannot be
// reliably told apart from code by name or content.
var proseExtensions = map[string]struct{}{
	".md": {}, ".markdown": {}, ".mdx": {}, ".mdc": {}, ".txt": {}, ".rst": {},
	".ftl": {}, ".po": {}, ".prompt": {}, ".instructions": {}, ".rules": {},
}

// isKnownText also covers files without an extension and dotfiles such as
// .cursorrules, which carry instructions or scripts under no recognizable type.
func isKnownText(path string) bool {
	extension := strings.ToLower(filepath.Ext(path))
	if extension == "" || strings.HasPrefix(filepath.Base(path), ".") {
		return true
	}
	_, text := textExtensions[extension]
	return text
}

func isProse(path string) bool {
	_, prose := proseExtensions[strings.ToLower(filepath.Ext(path))]
	return prose && !strings.HasPrefix(filepath.Base(path), ".")
}

func isKnownBinary(path string, prefix []byte) bool {
	for _, magic := range binaryFormats[strings.ToLower(filepath.Ext(path))] {
		if bytes.HasPrefix(prefix, magic) {
			return true
		}
	}
	return false
}

// ErrHiddenUnicode marks a refusal caused by invisible or reordering code
// points. It is not overridable: a legitimate package has no use for them.
var ErrHiddenUnicode = errors.New("package content contains hidden Unicode")

// Check walks root and returns ErrHiddenUnicode, wrapped with the first
// findings, when any text file contains a refused code point. Symbolic links
// are not followed and VCS metadata is skipped.
func Check(root string) error {
	var report []string
	total := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		hits, err := scanFile(path)
		if err != nil {
			return err
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			relative = path
		}
		for _, hit := range hits {
			total++
			if len(report) < maxReportedHits {
				report = append(report, fmt.Sprintf("%s:%d:%d U+%04X (%s)", filepath.ToSlash(relative), hit.Line, hit.Column, hit.Rune, hit.Class))
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("scan package content for hidden Unicode: %w", err)
	}
	if total == 0 {
		return nil
	}
	more := ""
	if total > len(report) {
		more = fmt.Sprintf(" and %d more", total-len(report))
	}
	return fmt.Errorf("%w that can carry instructions invisible to a reviewer: %s%s; remove these characters from the package", ErrHiddenUnicode, strings.Join(report, ", "), more)
}

func scanFile(path string) ([]domain.HiddenUnicodeHit, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	prefix := make([]byte, 16)
	n, err := io.ReadFull(file, prefix)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, err
	}
	prefix = prefix[:n]
	known := isKnownText(path)
	utf16 := hasUTF16BOM(prefix)
	if !known {
		if isKnownBinary(path, prefix) {
			return nil, nil
		}
		// A binary may begin with the same two bytes as a UTF-16 BOM, so an
		// unfamiliar file that does is judged by what it decodes to.
		text, err := looksLikeText(file)
		if err != nil {
			return nil, err
		}
		if !text && utf16 {
			text, err = looksLikeUTF16Text(file)
			if err != nil {
				return nil, err
			}
		}
		if !text {
			return nil, nil
		}
	}
	options := domain.HiddenUnicodeOptions{RefuseIsolates: !isProse(path)}
	// Every scanned file is read as UTF-8, where invalid bytes carry no code
	// point. A file that announces UTF-16 (for example a Windows PowerShell
	// script) is read a second time as UTF-16, because a consumer may pick either.
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	hits, err := domain.ScanHiddenUnicodeReader(bufio.NewReaderSize(file, 64<<10), maxReportedHits, options)
	if err != nil || len(hits) > 0 || !utf16 {
		return hits, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	decoded := transform.NewReader(bufio.NewReaderSize(file, 64<<10), unicode.BOMOverride(unicode.UTF8.NewDecoder()))
	return domain.ScanHiddenUnicodeReader(decoded, maxReportedHits, options)
}

// maxInvalidPercent is the share of invalid UTF-8 bytes above which a file with
// an unfamiliar extension is treated as binary. Real binaries are mostly
// invalid UTF-8 (random or compressed data is about 40% invalid); a text file
// with a few broken bytes, which a reader renders as U+FFFD while still showing
// the rest, stays far below it and is scanned.
const maxInvalidPercent = 10

// looksLikeText reports whether file is dominantly valid UTF-8.
func looksLikeText(file *os.File) (bool, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return false, err
	}
	reader := bufio.NewReaderSize(file, 64<<10)
	var total, invalid int64
	for {
		r, size, err := reader.ReadRune()
		if errors.Is(err, io.EOF) {
			return invalid*100 <= total*maxInvalidPercent, nil
		}
		if err != nil {
			return false, err
		}
		total += int64(size)
		if r == utf8.RuneError && size == 1 {
			invalid++
		}
	}
}

// minASCIIPercent is the share of ASCII among the decoded code points of a UTF-16
// file below which it is treated as binary. Random 16-bit data is about 0.4%
// ASCII; UTF-16 source, markup and prose are far above this.
const minASCIIPercent = 30

func looksLikeUTF16Text(file *os.File) (bool, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return false, err
	}
	reader := bufio.NewReaderSize(transform.NewReader(bufio.NewReaderSize(file, 64<<10), unicode.BOMOverride(unicode.UTF8.NewDecoder())), 64<<10)
	var total, ascii int64
	for {
		r, _, err := reader.ReadRune()
		if errors.Is(err, io.EOF) {
			return total > 0 && ascii*100 >= total*minASCIIPercent, nil
		}
		if err != nil {
			return false, err
		}
		total++
		if r < utf8.RuneSelf {
			ascii++
		}
	}
}

func hasUTF16BOM(prefix []byte) bool {
	return len(prefix) >= 2 && (prefix[0] == 0xFF && prefix[1] == 0xFE || prefix[0] == 0xFE && prefix[1] == 0xFF)
}
