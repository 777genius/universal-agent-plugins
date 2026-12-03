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

// binaryFormats lists, per extension, the magic numbers of formats that are
// not text. A file is skipped only when its extension AND its first bytes both
// say binary, so a text payload cannot hide behind a lone file name or a lone
// printable prefix such as "BZh". Everything else is scanned in full, whatever
// its size, name or NUL content. Files that carry real binary data but are not
// listed are scanned too; the scanner ignores invalid UTF-8, so this costs time,
// not correctness.
var binaryFormats = map[string][][]byte{
	".png": {[]byte("\x89PNG")}, ".jpg": {[]byte("\xff\xd8\xff")}, ".jpeg": {[]byte("\xff\xd8\xff")},
	".gif": {[]byte("GIF8")}, ".webp": {[]byte("RIFF")}, ".wav": {[]byte("RIFF")}, ".ico": {[]byte("\x00\x00\x01\x00")},
	".pdf": {[]byte("%PDF")}, ".zip": {[]byte("PK\x03\x04")}, ".jar": {[]byte("PK\x03\x04")},
	".gz": {[]byte("\x1f\x8b")}, ".tgz": {[]byte("\x1f\x8b")}, ".bz2": {[]byte("BZh")}, ".xz": {[]byte("\xfd7zXZ")},
	".zst": {[]byte("(\xb5/\xfd")}, ".7z": {[]byte("7z\xbc\xaf")}, ".wasm": {[]byte("\x00asm")},
	".so": {[]byte("\x7fELF")}, ".dylib": {[]byte("\xcf\xfa\xed\xfe"), []byte("\xca\xfe\xba\xbe")},
	".dll": {[]byte("MZ")}, ".exe": {[]byte("MZ")}, ".woff": {[]byte("wOFF")}, ".woff2": {[]byte("wOF2")},
	".ttf": {[]byte("\x00\x01\x00\x00")}, ".otf": {[]byte("OTTO")}, ".ogg": {[]byte("OggS")},
	".sqlite": {[]byte("SQLite format 3\x00")}, ".db": {[]byte("SQLite format 3\x00")},
}

func isBinary(path string, prefix []byte) bool {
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
	if isBinary(path, prefix) {
		return nil, nil
	}
	// Every file is read as UTF-8, where invalid bytes carry no code point. A file
	// that announces UTF-16 (for example a Windows PowerShell script) is read a
	// second time as UTF-16, because a consumer may pick either encoding.
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	hits, err := domain.ScanHiddenUnicodeReader(bufio.NewReaderSize(file, 64<<10), maxReportedHits)
	if err != nil || len(hits) > 0 || !hasUTF16BOM(prefix) {
		return hits, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	decoded := transform.NewReader(bufio.NewReaderSize(file, 64<<10), unicode.BOMOverride(unicode.UTF8.NewDecoder()))
	return domain.ScanHiddenUnicodeReader(decoded, maxReportedHits)
}

func hasUTF16BOM(prefix []byte) bool {
	return len(prefix) >= 2 && (prefix[0] == 0xFF && prefix[1] == 0xFE || prefix[0] == 0xFE && prefix[1] == 0xFF)
}
