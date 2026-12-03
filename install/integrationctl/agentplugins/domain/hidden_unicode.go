package domain

import (
	"bufio"
	"bytes"
	"io"
)

// HiddenUnicodeClass names why a code point is refused inside package content.
type HiddenUnicodeClass string

const (
	// HiddenUnicodeTag is a Unicode tag character (U+E0000-U+E007F). It renders
	// as nothing yet can spell out a complete instruction for a model.
	HiddenUnicodeTag HiddenUnicodeClass = "tag character"
	// HiddenUnicodeVariationSupplement is a variation selector from the
	// supplement block (U+E0100-U+E01EF). Unlike the emoji selectors
	// U+FE00-U+FE0F it has no presentation use in agent instructions and is the
	// carrier of the invisible-payload technique known as Glassworm.
	HiddenUnicodeVariationSupplement HiddenUnicodeClass = "variation selector"
	// HiddenUnicodeBidi is a bidirectional embedding, override or isolate
	// control (U+202A-U+202E, U+2066-U+2069) that reorders displayed text so a
	// reviewer reads something different from what a model receives.
	HiddenUnicodeBidi HiddenUnicodeClass = "bidirectional control"
	// HiddenUnicodeInvisibleRun is a run of at least MinInvisibleRun invisible
	// code points (zero-width characters, word joiner and invisible operators,
	// variation selectors). One of them occurs in emoji and some scripts; a run
	// has no reading and is how a payload is hidden bit by bit.
	HiddenUnicodeInvisibleRun HiddenUnicodeClass = "run of invisible characters"
)

// MinInvisibleRun is the length of a run of invisible code points that is
// refused. Legitimate text never places this many in a row.
const MinInvisibleRun = 8

func isInvisibleFormat(r rune) bool {
	switch {
	case r == 0x180E, r >= 0x200B && r <= 0x200D, r >= 0x2060 && r <= 0x2064, r >= 0xFE00 && r <= 0xFE0F:
		return true
	}
	return false
}

// HiddenUnicodeHit locates one refused code point or run. Line and Column are
// 1-based; Column counts code points. For a run they locate its first member.
type HiddenUnicodeHit struct {
	Class  HiddenUnicodeClass
	Rune   rune
	Line   int
	Column int
}

// ClassifyHiddenUnicode reports the class of a code point refused on its own.
// Zero-width joiners, emoji variation selectors and directional marks are
// deliberately not refused singly: they occur in ordinary emoji and
// right-to-left text. See HiddenUnicodeInvisibleRun for runs of them.
func ClassifyHiddenUnicode(r rune) (HiddenUnicodeClass, bool) {
	switch {
	case r >= 0xE0000 && r <= 0xE007F:
		return HiddenUnicodeTag, true
	case r >= 0xE0100 && r <= 0xE01EF:
		return HiddenUnicodeVariationSupplement, true
	case r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069:
		return HiddenUnicodeBidi, true
	}
	return "", false
}

// ScanHiddenUnicode returns up to limit refused code points or runs in body, in
// order. Invalid UTF-8 bytes are skipped rather than reported.
func ScanHiddenUnicode(body []byte, limit int) []HiddenUnicodeHit {
	hits, _ := ScanHiddenUnicodeReader(bytes.NewReader(body), limit)
	return hits
}

// ScanHiddenUnicodeReader is ScanHiddenUnicode over a stream of any length.
func ScanHiddenUnicodeReader(source io.Reader, limit int) ([]HiddenUnicodeHit, error) {
	reader := bufio.NewReaderSize(source, 64<<10)
	var hits []HiddenUnicodeHit
	line, column := 1, 1
	runLength, runLine, runColumn := 0, 0, 0
	var runRune rune
	for len(hits) < limit {
		r, size, err := reader.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return hits, err
		}
		if r == 0xFFFD && size == 1 {
			// Invalid UTF-8 carries no code point.
			runLength = 0
			column++
			continue
		}
		if class, refused := ClassifyHiddenUnicode(r); refused {
			hits = append(hits, HiddenUnicodeHit{Class: class, Rune: r, Line: line, Column: column})
		}
		if isInvisibleFormat(r) {
			if runLength == 0 {
				runLine, runColumn, runRune = line, column, r
			}
			runLength++
			if runLength == MinInvisibleRun {
				hits = append(hits, HiddenUnicodeHit{Class: HiddenUnicodeInvisibleRun, Rune: runRune, Line: runLine, Column: runColumn})
			}
		} else {
			runLength = 0
		}
		if r == '\n' {
			line, column = line+1, 1
			continue
		}
		column++
	}
	return hits, nil
}
