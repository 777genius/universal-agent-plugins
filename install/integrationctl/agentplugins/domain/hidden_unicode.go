package domain

import "unicode/utf8"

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
)

// HiddenUnicodeHit locates one refused code point. Line and Column are 1-based;
// Column counts code points.
type HiddenUnicodeHit struct {
	Class  HiddenUnicodeClass
	Rune   rune
	Line   int
	Column int
}

// ClassifyHiddenUnicode reports the class of a refused code point. Zero-width
// joiners, emoji variation selectors and directional marks are deliberately
// not refused: they occur in ordinary emoji and right-to-left text.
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

// ScanHiddenUnicode returns up to limit refused code points in body, in order.
// Invalid UTF-8 bytes are skipped rather than reported.
func ScanHiddenUnicode(body []byte, limit int) []HiddenUnicodeHit {
	var hits []HiddenUnicodeHit
	line, column := 1, 1
	for offset := 0; offset < len(body) && len(hits) < limit; {
		r, size := utf8.DecodeRune(body[offset:])
		offset += size
		if r == utf8.RuneError && size == 1 {
			column++
			continue
		}
		if class, refused := ClassifyHiddenUnicode(r); refused {
			hits = append(hits, HiddenUnicodeHit{Class: class, Rune: r, Line: line, Column: column})
		}
		if r == '\n' {
			line, column = line+1, 1
			continue
		}
		column++
	}
	return hits
}
