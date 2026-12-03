package domain

import (
	"bytes"
	"strings"
	"testing"
)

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

func TestScanHiddenUnicodeAcceptsLegitimateTagBidiAndIdeographicUses(t *testing.T) {
	t.Parallel()
	england := "\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F"
	ivs := "葛\U000E0100"
	isolates := "⁧مرحبا⁩ text ⁨x⁩"
	for name, text := range map[string]string{"england flag": "hi " + england + "!", "ivs": ivs, "balanced isolates": isolates} {
		if hits := ScanHiddenUnicode([]byte(text), 10); len(hits) != 0 {
			t.Errorf("%s refused: %+v", name, hits)
		}
	}
}

func TestScanHiddenUnicodeStillRefusesAbusesOfThoseSameCharacters(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{
		"tag text without a flag":       "x\U000E0069\U000E0067\U000E006E\U000E006F\U000E0072\U000E0065",
		"flag tags without the cancel":  "\U0001F3F4\U000E0067\U000E0062 and more",
		"uppercase tag after the flag":  "\U0001F3F4\U000E0047\U000E007F",
		"flag letters that spell text":  "\U0001F3F4\U000E0069\U000E0067\U000E006E\U000E007F",
		"too many flag tags":            "\U0001F3F4" + strings.Repeat("\U000E0061", 9) + "\U000E007F",
		"variation selector after text": "abc\U000E0100",
		"unbalanced isolate":            "start ⁦ hidden\nnext line",
		"stray isolate close":           "a ⁩ b",
		"override":                      "a ‮ b",
		"isolate nested too deep":       "⁦⁦⁦⁦x⁩⁩⁩⁩",
	} {
		if hits := ScanHiddenUnicode([]byte(text), 10); len(hits) == 0 {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestScanHiddenUnicodeCanRefuseIsolatesInSourceCode(t *testing.T) {
	t.Parallel()
	text := []byte("a \u2067\u0645\u2069 b")
	if hits := ScanHiddenUnicode(text, 5); len(hits) != 0 {
		t.Fatalf("prose refused: %+v", hits)
	}
	hits, err := ScanHiddenUnicodeReader(bytes.NewReader(text), 5, HiddenUnicodeOptions{RefuseIsolates: true})
	if err != nil || len(hits) != 2 {
		t.Fatalf("source code accepted isolates: %+v err=%v", hits, err)
	}
}
