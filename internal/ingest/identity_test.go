package ingest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 同じ中身のファイルは、名前や置き場所が違っても同じ識別情報になり、中身が違えば別になる。
// 仕様: docs/spec/ingest.md#受入基準（4. 二重に取り込まない）
func TestFolderRecordingID(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	data := []byte(strings.Repeat("\x47recording", 1000))
	a := write("a/番組 第1話.ts", data)
	b := write("b/コピー.ts", data)
	other := write("c/別の番組.ts", append([]byte("x"), data...))

	idA, err := FolderRecordingID(a)
	if err != nil {
		t.Fatal(err)
	}
	idB, err := FolderRecordingID(b)
	if err != nil {
		t.Fatal(err)
	}
	idOther, err := FolderRecordingID(other)
	if err != nil {
		t.Fatal(err)
	}
	if idA != idB {
		t.Errorf("同じ中身なのに識別情報が違う: %s と %s", idA, idB)
	}
	if idA == idOther {
		t.Errorf("中身が違うのに識別情報が同じ: %s", idA)
	}
	if !strings.HasPrefix(idA, "sha256:") {
		t.Errorf("識別情報の形が kittoku と違う: %s", idA)
	}
}

func TestFolderRecordingIDMissingFile(t *testing.T) {
	if _, err := FolderRecordingID(filepath.Join(t.TempDir(), "無い.ts")); err == nil {
		t.Error("無いファイルでエラーにならない")
	}
}
