// Package contentguard refuses package content that hides instructions from the
// person who reviews it. It reads an immutable package snapshot and works
// without the network or an external scanner, so it applies to every source and
// to every assessment path (signed index, cache or local scan).
package contentguard

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const (
	// maxFileBytes bounds one scanned file. Larger files are not text an agent
	// reads as instructions and would only make the scan expensive.
	maxFileBytes = 8 << 20
	// binarySniffBytes is the prefix checked for NUL to skip binary files.
	binarySniffBytes = 8 << 10
	// maxReportedHits bounds the findings named in the refusal.
	maxReportedHits = 5
)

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
	if !info.Mode().IsRegular() || info.Size() > maxFileBytes {
		return nil, nil
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if bytes.IndexByte(body[:min(len(body), binarySniffBytes)], 0) >= 0 {
		return nil, nil
	}
	return domain.ScanHiddenUnicode(body, maxReportedHits), nil
}
