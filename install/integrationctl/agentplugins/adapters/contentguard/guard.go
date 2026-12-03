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

	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// maxReportedHits bounds the findings named in the refusal.
const maxReportedHits = 5

// binaryExtensions and binaryMagic positively identify files that are not text.
// Everything else is scanned in full, whatever its name, size or content, so a
// NUL byte, padding or an unfamiliar extension cannot be used to skip the scan.
var binaryExtensions = map[string]struct{}{
	".png": {}, ".jpg": {}, ".jpeg": {}, ".gif": {}, ".webp": {}, ".ico": {}, ".bmp": {}, ".tiff": {}, ".pdf": {},
	".zip": {}, ".gz": {}, ".tgz": {}, ".bz2": {}, ".xz": {}, ".zst": {}, ".7z": {}, ".jar": {},
	".wasm": {}, ".so": {}, ".dylib": {}, ".dll": {}, ".exe": {}, ".a": {}, ".o": {}, ".class": {}, ".pyc": {},
	".ttf": {}, ".otf": {}, ".woff": {}, ".woff2": {}, ".mp3": {}, ".mp4": {}, ".mov": {}, ".wav": {}, ".ogg": {}, ".webm": {},
	".sqlite": {}, ".db": {},
}

var binaryMagic = [][]byte{
	[]byte("\x89PNG"), []byte("\xff\xd8\xff"), []byte("GIF8"), []byte("%PDF"), []byte("PK\x03\x04"), []byte("\x1f\x8b"),
	[]byte("\x7fELF"), []byte("\xcf\xfa\xed\xfe"), []byte("\xfe\xed\xfa\xcf"), []byte("\xca\xfe\xba\xbe"),
	[]byte("\x00asm"), []byte("BZh"), []byte("\xfd7zXZ"), []byte("(\xb5/\xfd"), []byte("7z\xbc\xaf"), []byte("RIFF"), []byte("OggS"), []byte("wOF"),
}

func isBinary(path string, prefix []byte) bool {
	if _, binary := binaryExtensions[strings.ToLower(filepath.Ext(path))]; binary {
		return true
	}
	if len(prefix) >= 2 && bytes.Equal(prefix[:2], []byte("MZ")) {
		return true
	}
	for _, magic := range binaryMagic {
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
	reader := bufio.NewReaderSize(file, 64<<10)
	prefix, err := reader.Peek(16)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if isBinary(path, prefix) {
		return nil, nil
	}
	// A UTF-16 file (for example a Windows PowerShell script) is decoded first;
	// anything else is read as UTF-8, where invalid bytes carry no code point.
	decoded := transform.NewReader(reader, unicode.BOMOverride(unicode.UTF8.NewDecoder()))
	return domain.ScanHiddenUnicodeReader(decoded, maxReportedHits)
}
