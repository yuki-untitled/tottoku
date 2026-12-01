package storage

import "time"

// 取り込み元。
const (
	SourceDenpa  = "denpa"
	SourceFolder = "folder"
)

// Info は、録画と同じ名前の .json に書く番組情報。人が読めて、スクリプトからも扱える形にする。
// 仕様: docs/spec/storage.md#実現内容what
type Info struct {
	Title       string    `json:"title"`
	Series      string    `json:"series"`
	Channel     string    `json:"channel,omitempty"`
	StartAt     time.Time `json:"startAt"`
	EndAt       time.Time `json:"endAt,omitzero"`
	Description string    `json:"description,omitempty"`
	Extended    string    `json:"extended,omitempty"`
	// Source は取り込み元（denpa / folder）。
	Source string `json:"source,omitempty"`
	// DenpaID は denpa の録画の番号。
	DenpaID string `json:"denpaId,omitempty"`
	// Fingerprint は、kittoku のプロジェクトファイルと同じ識別情報。
	Fingerprint string `json:"fingerprint,omitempty"`
}

// Program は、保存先の 1 つの番組（拡張子を除いた名前が同じ動画・.json・.jpg）。
// 仕様: docs/spec/storage.md#実現内容what
type Program struct {
	// Dir は、保存先から見たシリーズのフォルダ（保存先の直下なら ""）。
	Dir string
	// Stem は、拡張子を除いたファイル名。
	Stem string
	Info Info
	// HasInfo は、.json があって読めたか。無ければ Info はファイル名と更新日時から作ったもの。
	HasInfo bool
	// Videos は、動画の拡張子（".ts"・".mp4" など）。
	Videos []string
	// HasThumbnail は、.jpg があるか。
	HasThumbnail bool
}

// ID は、保存先の中で番組を見分ける値（シリーズのフォルダと、拡張子を除いたファイル名）。
func (p Program) ID() string {
	if p.Dir == "" {
		return p.Stem
	}
	return p.Dir + "/" + p.Stem
}
