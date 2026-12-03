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
	// supplement block (U+E0100-U+E01EF). Its only presentation use is an
	// ideographic variation sequence right after an ideograph, which is accepted;
	// anywhere else it is the carrier of the invisible-payload technique known as
	// Glassworm.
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

func isIdeograph(r rune) bool {
	return r >= 0x3400 && r <= 0x4DBF || r >= 0x4E00 && r <= 0x9FFF || r >= 0xF900 && r <= 0xFAFF || r >= 0x20000 && r <= 0x3FFFF
}

// flagTag reports whether r is a tag character that may spell a subdivision
// flag such as England: lower-case ASCII letters and digits only.
func flagTag(r rune) bool { return r >= 0xE0061 && r <= 0xE007A || r >= 0xE0030 && r <= 0xE0039 }

const (
	tagCancel       = 0xE007F
	blackFlag       = 0x1F3F4
	maxFlagTags     = 8
	maxIsolateDepth = 1
)

// HiddenUnicodeOptions tunes the scan to the kind of file.
type HiddenUnicodeOptions struct {
	// RefuseIsolates refuses bidirectional isolates even when balanced. Set it
	// for everything but prose, where reordering a displayed line is the Trojan
	// Source attack; prose keeps balanced isolates, which UAX #9 recommends for
	// right-to-left text.
	RefuseIsolates bool
}

// subdivisionFlags are the only tag sequences accepted: the three
// recommended-for-general-interchange subdivision flags (England, Scotland,
// Wales). Any other tag text is an instruction smuggled in invisible letters.
var subdivisionFlags = map[string]struct{}{"gbeng": {}, "gbsct": {}, "gbwls": {}}

// ScanHiddenUnicode returns up to limit refused code points or runs in body, in
// order, for prose. Invalid UTF-8 bytes are skipped rather than reported.
func ScanHiddenUnicode(body []byte, limit int) []HiddenUnicodeHit {
	hits, _ := ScanHiddenUnicodeReader(bytes.NewReader(body), limit, HiddenUnicodeOptions{})
	return hits
}

// ScanHiddenUnicodeReader is ScanHiddenUnicode over a stream of any length.
//
// Three legitimate uses are accepted, each only in its own context:
//   - a tag sequence that is a subdivision flag: U+1F3F4, the tags of gbeng,
//     gbsct or gbwls, then U+E007F;
//   - one supplementary variation selector directly after an ideograph (an
//     ideographic variation sequence in Japanese names);
//   - one bidirectional isolate (U+2066-U+2069), not nested, that is balanced
//     within its line, unless options.RefuseIsolates.
//
// Embeddings and overrides (U+202A-U+202E) are refused everywhere.
func ScanHiddenUnicodeReader(source io.Reader, limit int, options HiddenUnicodeOptions) ([]HiddenUnicodeHit, error) {
	reader := bufio.NewReaderSize(source, 64<<10)
	var hits []HiddenUnicodeHit
	add := func(class HiddenUnicodeClass, r rune, line, column int) {
		hits = append(hits, HiddenUnicodeHit{Class: class, Rune: r, Line: line, Column: column})
	}
	line, column := 1, 1
	var previous rune
	var tagSequence struct {
		open         bool
		letters      []byte
		line, column int
		first        rune
	}
	closeTags := func(terminated bool) {
		if tagSequence.open && !terminated {
			add(HiddenUnicodeTag, tagSequence.first, tagSequence.line, tagSequence.column)
		}
		tagSequence.open, tagSequence.letters = false, tagSequence.letters[:0]
	}
	var isolate struct {
		depth        int
		line, column int
		first        rune
	}
	closeIsolates := func() {
		if isolate.depth > 0 {
			add(HiddenUnicodeBidi, isolate.first, isolate.line, isolate.column)
		}
		isolate.depth = 0
	}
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
			closeTags(false)
			runLength, previous = 0, 0
			column++
			continue
		}
		if tagSequence.open && !(r >= 0xE0000 && r <= 0xE007F) {
			closeTags(false)
		}
		switch {
		case r >= 0xE0000 && r <= 0xE007F:
			switch {
			case r == tagCancel && tagSequence.open:
				_, known := subdivisionFlags[string(tagSequence.letters)]
				closeTags(known)
			case flagTag(r) && (previous == blackFlag || tagSequence.open) && len(tagSequence.letters) < maxFlagTags:
				if !tagSequence.open {
					tagSequence.open, tagSequence.line, tagSequence.column, tagSequence.first = true, line, column-1, previous
				}
				tagSequence.letters = append(tagSequence.letters, byte(r-0xE0000))
			default:
				closeTags(true)
				add(HiddenUnicodeTag, r, line, column)
			}
		case r >= 0xE0100 && r <= 0xE01EF:
			if !isIdeograph(previous) {
				add(HiddenUnicodeVariationSupplement, r, line, column)
			}
		case r >= 0x202A && r <= 0x202E:
			add(HiddenUnicodeBidi, r, line, column)
		case r >= 0x2066 && r <= 0x2069 && options.RefuseIsolates:
			add(HiddenUnicodeBidi, r, line, column)
		case r >= 0x2066 && r <= 0x2068:
			if isolate.depth == 0 {
				isolate.line, isolate.column, isolate.first = line, column, r
			}
			isolate.depth++
			if isolate.depth > maxIsolateDepth {
				add(HiddenUnicodeBidi, r, line, column)
				isolate.depth = maxIsolateDepth
			}
		case r == 0x2069:
			if isolate.depth == 0 {
				add(HiddenUnicodeBidi, r, line, column)
			} else {
				isolate.depth--
			}
		}
		if isInvisibleFormat(r) {
			if runLength == 0 {
				runLine, runColumn, runRune = line, column, r
			}
			runLength++
			if runLength == MinInvisibleRun {
				add(HiddenUnicodeInvisibleRun, runRune, runLine, runColumn)
			}
		} else {
			runLength = 0
		}
		previous = r
		if r == '\n' {
			closeIsolates()
			line, column = line+1, 1
			continue
		}
		column++
	}
	if len(hits) < limit {
		closeTags(false)
		closeIsolates()
	}
	return hits, nil
}
