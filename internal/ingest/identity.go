// Package ingest は、録画サーバーやフォルダから録画を取り込む。
// 仕様: docs/spec/ingest.md
package ingest

import (
	"github.com/yuki-untitled/kittoku/core/project"
)

// FolderRecordingID は、フォルダから取り込む録画を見分けるための識別情報を返す。
// kittoku のプロジェクトファイルと同じもの（ファイルの大きさと中身の一部から作る）なので、
// ファイル名や置き場所が変わっても、同じ録画なら同じ値になる。
// 仕様: docs/spec/ingest.md#二重に取り込まない
func FolderRecordingID(path string) (string, error) {
	_, id, err := project.Fingerprint(path)
	if err != nil {
		return "", err
	}
	return id, nil
}
