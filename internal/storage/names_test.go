package storage

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// 仕様: docs/spec/storage.md#受入基準（7. 使えない文字）
func TestSanitizeName(t *testing.T) {
	cases := map[string]string{
		"A/B: C?":        "A／B： C？",
		`a\b*c"d<e>f|g`:  `a＼b＊c＂d＜e＞f｜g`,
		"  ..番組..  ":     "番組",
		"番組\x00\t名":      "番組名",
		"...":            untitled,
		"":               untitled,
		"[新]番組 #1「はじまり」": "[新]番組 #1「はじまり」",
	}
	for in, want := range cases {
		if got := SanitizeName(in); got != want {
			t.Errorf("SanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
}

// 仕様: docs/spec/storage.md#受入基準（10. 日本時間）
func TestLocationDefaultsToJapan(t *testing.T) {
	t.Setenv("TZ", "")
	start := time.Date(2026, 11, 29, 14, 30, 0, 0, time.UTC) // 日本時間 23:30
	got := Stem("番組", "番組 第8話", start, Location(), "")
	if want := "番組 - 2026-11-29 2330 - 番組 第8話"; got != want {
		t.Errorf("Stem = %q, want %q", got, want)
	}
}

func TestLocationFromTZ(t *testing.T) {
	t.Setenv("TZ", "UTC")
	start := time.Date(2026, 11, 29, 14, 30, 0, 0, time.UTC)
	if got := Stem("番組", "番組", start, Location(), ""); !strings.Contains(got, "2026-11-29 1430") {
		t.Errorf("TZ=UTC なのに UTC で書かれていない: %q", got)
	}
}

// 仕様: docs/spec/storage.md#受入基準（8. 長い名前）
func TestStemTruncatesLongTitle(t *testing.T) {
	loc := Location()
	start := time.Date(2026, 11, 29, 23, 30, 0, 0, loc)
	title := strings.Repeat("長", 200)
	for _, suffix := range []string{"", " - チャンネル", " - チャンネル (12)"} {
		stem := Stem("番組", title, start, loc, suffix)
		if n := len(stem) + reservedBytes; n > maxNameBytes {
			t.Errorf("ファイル名が %d バイトで、上限を超えている", n)
		}
		if !utf8.ValidString(stem) {
			t.Errorf("文字の途中で切れている: %q", stem)
		}
		if !strings.HasPrefix(stem, "番組 - 2026-11-29 2330 - 長") || !strings.HasSuffix(stem, "…"+suffix) {
			t.Errorf("番組名の後ろが切られていない: %q", stem)
		}
	}
}

func TestStemTruncatesLongSeries(t *testing.T) {
	loc := Location()
	start := time.Date(2026, 11, 29, 23, 30, 0, 0, loc)
	series := strings.Repeat("シ", 200)
	stem := Stem(series, "番組", start, loc, "")
	if n := len(stem) + reservedBytes; n > maxNameBytes {
		t.Errorf("ファイル名が %d バイトで、上限を超えている", n)
	}
	if !strings.Contains(stem, " - 2026-11-29 2330 - ") {
		t.Errorf("放送日時が残っていない: %q", stem)
	}
	if dir := SeriesDirName(series); len(dir) > maxNameBytes || !strings.HasSuffix(dir, "…") {
		t.Errorf("フォルダ名が切り詰められていない: %d バイト", len(dir))
	}
}
