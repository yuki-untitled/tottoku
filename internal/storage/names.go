// Package storage は、保存先のフォルダに録画・番組情報・サムネイルを置き、そこからライブラリを作る。
// データベースは持たず、保存先のファイルを正にする。
// 仕様: docs/spec/storage.md
package storage

import (
	"os"
	"strings"
	"time"
	_ "time/tzdata" // Docker のイメージに時間帯の情報が無くても、日本時間を使えるようにする
	"unicode"
	"unicode/utf8"
)

const (
	// maxNameBytes は、Linux のファイル名の上限。
	maxNameBytes = 255
	// reservedBytes は、名前の後ろに付く拡張子（最長 ".m2ts"）と、書きかけの印 ".part" の分。
	reservedBytes = len(".m2ts") + len(partSuffix)
	// untitled は、使えない文字を取り除いて名前が空になったときの名前。
	untitled = "無題"
	// dateLayout は、ファイル名に入れる放送日時の書き方。
	dateLayout = "2006-01-02 1504"
	ellipsis   = "…"
)

// fullwidth は、ファイル名に使えない文字と、置き換える全角の文字。
// 仕様: docs/spec/storage.md#実現内容what
var fullwidth = strings.NewReplacer(
	"/", "／", `\`, "＼", ":", "：", "*", "＊", "?", "？",
	`"`, "＂", "<", "＜", ">", "＞", "|", "｜",
)

// Location は、ファイル名の放送日時を書く時間帯を返す。既定は日本時間で、TZ で変えられる。
// 仕様: docs/spec/storage.md#実現内容what
func Location() *time.Location {
	if tz := strings.TrimPrefix(os.Getenv("TZ"), ":"); tz != "" {
		if loc, err := time.LoadLocation(tz); err == nil {
			return loc
		}
	}
	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		return time.FixedZone("JST", 9*60*60)
	}
	return loc
}

// SanitizeName は、ファイル名・フォルダ名に使えない文字を全角に置き換え、制御文字を除き、
// 前後の空白と "." を取る。空になるときは「無題」にする。
// 仕様: docs/spec/storage.md#実現内容what
func SanitizeName(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, s)
	s = fullwidth.Replace(s)
	s = strings.TrimFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '.' })
	if s == "" {
		return untitled
	}
	return s
}

// truncate は、s を max バイト以内に収める。切るときは後ろを切り、「…」を付ける。
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max < len(ellipsis) {
		return ""
	}
	cut := max - len(ellipsis)
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return strings.TrimRightFunc(s[:cut], unicode.IsSpace) + ellipsis
}

// SeriesDirName は、シリーズのフォルダ名を返す。
// 仕様: docs/spec/storage.md#実現内容what
func SeriesDirName(series string) string {
	return truncate(SanitizeName(series), maxNameBytes)
}

// Stem は、録画のファイル名から拡張子を除いたもの
// `<シリーズ> - <放送日時> - <番組名><suffix>` を返す。
// 長すぎるときは番組名の後ろを切り、それでも収まらなければシリーズの後ろも切る。
// suffix は、名前がぶつかったときに足す「 - <チャンネル名>」や「 (2)」。
// 仕様: docs/spec/storage.md#実現内容what
func Stem(series, title string, start time.Time, loc *time.Location, suffix string) string {
	budget := maxNameBytes - reservedBytes
	series = SanitizeName(series)
	title = SanitizeName(title)
	suffix = fullwidth.Replace(suffix)
	date := " - " + start.In(loc).Format(dateLayout) + " - "

	fixed := len(date) + len(suffix)
	// 番組名は最低でも「…」の分を残し、シリーズを先に切りすぎないようにする。
	if len(series)+fixed+len(ellipsis) > budget {
		series = truncate(series, budget-fixed-len(ellipsis))
	}
	title = truncate(title, budget-fixed-len(series))
	return series + date + title + suffix
}
