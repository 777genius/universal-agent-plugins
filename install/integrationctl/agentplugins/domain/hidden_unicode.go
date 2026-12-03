package domain

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"unicode/utf8"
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
	scanner := hiddenUnicodeScanner{options: options, line: 1, column: 1}
	for len(scanner.hits) < limit {
		r, size, err := reader.ReadRune()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return scanner.hits, err
		}
		if r == utf8.RuneError && size == 1 {
			scanner.skipInvalidByte()
			continue
		}
		scanner.consume(r)
	}
	if len(scanner.hits) < limit {
		scanner.closeTags(false)
		scanner.closeIsolates()
	}
	return scanner.hits, nil
}

// hiddenUnicodeScanner carries the state of one scan: the position, the
// previous code point and the three constructs that span several code points.
type hiddenUnicodeScanner struct {
	options      HiddenUnicodeOptions
	hits         []HiddenUnicodeHit
	line, column int
	previous     rune
	tags         tagSequence
	isolate      isolateSpan
	run          invisibleRun
}

// tagSequence is a possible subdivision flag being read: a black flag followed
// by tag letters, waiting for the cancel tag that completes it.
type tagSequence struct {
	open         bool
	letters      []byte
	line, column int
	first        rune
}

// isolateSpan is the bidirectional isolate open on the current line.
type isolateSpan struct {
	depth        int
	line, column int
	first        rune
}

// invisibleRun counts consecutive invisible code points.
type invisibleRun struct {
	length       int
	line, column int
	first        rune
}

func (s *hiddenUnicodeScanner) add(class HiddenUnicodeClass, r rune, line, column int) {
	s.hits = append(s.hits, HiddenUnicodeHit{Class: class, Rune: r, Line: line, Column: column})
}

func (s *hiddenUnicodeScanner) addHere(class HiddenUnicodeClass, r rune) {
	s.add(class, r, s.line, s.column)
}

// closeTags ends the open tag sequence; one that was not completed by the
// cancel tag of a known flag is reported.
func (s *hiddenUnicodeScanner) closeTags(terminated bool) {
	if s.tags.open && !terminated {
		s.add(HiddenUnicodeTag, s.tags.first, s.tags.line, s.tags.column)
	}
	s.tags.open, s.tags.letters = false, s.tags.letters[:0]
}

// closeIsolates reports an isolate left open at the end of its line.
func (s *hiddenUnicodeScanner) closeIsolates() {
	if s.isolate.depth > 0 {
		s.add(HiddenUnicodeBidi, s.isolate.first, s.isolate.line, s.isolate.column)
	}
	s.isolate.depth = 0
}

// skipInvalidByte steps over a byte that is not UTF-8: it carries no code
// point, so it interrupts every construct but still occupies a column.
func (s *hiddenUnicodeScanner) skipInvalidByte() {
	s.closeTags(false)
	s.run.length, s.previous = 0, 0
	s.column++
}

func (s *hiddenUnicodeScanner) consume(r rune) {
	inTagBlock := r >= 0xE0000 && r <= 0xE007F
	if s.tags.open && !inTagBlock {
		s.closeTags(false)
	}
	switch {
	case inTagBlock:
		s.tagRune(r)
	case r >= 0xE0100 && r <= 0xE01EF:
		if !isIdeograph(s.previous) {
			s.addHere(HiddenUnicodeVariationSupplement, r)
		}
	case r >= 0x202A && r <= 0x202E:
		s.addHere(HiddenUnicodeBidi, r)
	case r >= 0x2066 && r <= 0x2069:
		s.isolateRune(r)
	}
	s.trackInvisibleRun(r)
	s.previous = r
	if r == '\n' {
		s.closeIsolates()
		s.line, s.column = s.line+1, 1
		return
	}
	s.column++
}

func (s *hiddenUnicodeScanner) tagRune(r rune) {
	switch {
	case r == tagCancel && s.tags.open:
		_, known := subdivisionFlags[string(s.tags.letters)]
		s.closeTags(known)
	case flagTag(r) && (s.previous == blackFlag || s.tags.open) && len(s.tags.letters) < maxFlagTags:
		if !s.tags.open {
			s.tags.open, s.tags.line, s.tags.column, s.tags.first = true, s.line, s.column-1, s.previous
		}
		s.tags.letters = append(s.tags.letters, byte(r-0xE0000))
	default:
		s.closeTags(true)
		s.addHere(HiddenUnicodeTag, r)
	}
}

func (s *hiddenUnicodeScanner) isolateRune(r rune) {
	switch {
	case s.options.RefuseIsolates:
		s.addHere(HiddenUnicodeBidi, r)
	case r == 0x2069 && s.isolate.depth == 0:
		s.addHere(HiddenUnicodeBidi, r)
	case r == 0x2069:
		s.isolate.depth--
	default:
		if s.isolate.depth == 0 {
			s.isolate.line, s.isolate.column, s.isolate.first = s.line, s.column, r
		}
		s.isolate.depth++
		if s.isolate.depth > maxIsolateDepth {
			s.addHere(HiddenUnicodeBidi, r)
			s.isolate.depth = maxIsolateDepth
		}
	}
}

func (s *hiddenUnicodeScanner) trackInvisibleRun(r rune) {
	if !isInvisibleFormat(r) {
		s.run.length = 0
		return
	}
	if s.run.length == 0 {
		s.run.line, s.run.column, s.run.first = s.line, s.column, r
	}
	s.run.length++
	if s.run.length == MinInvisibleRun {
		s.add(HiddenUnicodeInvisibleRun, s.run.first, s.run.line, s.run.column)
	}
}
