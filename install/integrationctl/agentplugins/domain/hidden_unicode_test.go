package domain

import "testing"

func TestScanHiddenUnicodeRefusesInvisiblePayloadCarriersOnly(t *testing.T) {
	t.Parallel()
	tag := string(rune(0xE0049)) // tag latin capital letter I
	body := []byte("line one\nok‍ emoji \U0001F44D️ rtl ‏\nsneaky" + tag + "!\nbidi‮ here\nvs\U000E0100.")
	hits := ScanHiddenUnicode(body, 10)
	if len(hits) != 3 {
		t.Fatalf("hits = %+v, want tag, bidi override and variation selector only", hits)
	}
	want := []struct {
		class        HiddenUnicodeClass
		line, column int
	}{{HiddenUnicodeTag, 3, 7}, {HiddenUnicodeBidi, 4, 5}, {HiddenUnicodeVariationSupplement, 5, 3}}
	for index, expected := range want {
		if hits[index].Class != expected.class || hits[index].Line != expected.line || hits[index].Column != expected.column {
			t.Fatalf("hit %d = %+v, want %+v", index, hits[index], expected)
		}
	}
}

func TestScanHiddenUnicodeHonorsLimitAndSkipsInvalidUTF8(t *testing.T) {
	t.Parallel()
	if hits := ScanHiddenUnicode([]byte("\xff\xfe‮‮‮"), 2); len(hits) != 2 || hits[0].Column != 3 {
		t.Fatalf("hits = %+v, want two hits starting at column 3", hits)
	}
	if hits := ScanHiddenUnicode([]byte("plain ascii and ünïcode ✓"), 5); len(hits) != 0 {
		t.Fatalf("hits = %+v on clean text", hits)
	}
}

func TestScanHiddenUnicodeRefusesRunsOfInvisibleCharactersOnly(t *testing.T) {
	t.Parallel()
	zeroWidth := "​‌‍​‌‍​‌"
	hits := ScanHiddenUnicode([]byte("a "+zeroWidth+" b"), 10)
	if len(hits) != 1 || hits[0].Class != HiddenUnicodeInvisibleRun || hits[0].Line != 1 || hits[0].Column != 3 {
		t.Fatalf("hits = %+v, want one invisible run at column 3", hits)
	}
	// Emoji sequences, a lone zero-width space and separated characters are text.
	benign := "\U0001F468‍\U0001F469‍\U0001F467‍\U0001F466 ❤️ x​y​z​ ️"
	if hits := ScanHiddenUnicode([]byte(benign), 10); len(hits) != 0 {
		t.Fatalf("benign text refused: %+v", hits)
	}
}
