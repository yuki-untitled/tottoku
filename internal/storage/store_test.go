package storage

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func openStore(t *testing.T, root string) *Store {
	t.Helper()
	s, err := Open(root, Location())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func writeVideo(t *testing.T, s *Store, p Program, ext string) {
	t.Helper()
	if err := WriteFile(s.Path(p, ext), func(w io.Writer) error {
		_, err := w.Write([]byte("video"))
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func place(t *testing.T, s *Store, info Info, exts ...string) Program {
	t.Helper()
	p, err := s.Place(info)
	if err != nil {
		t.Fatal(err)
	}
	for _, ext := range exts {
		writeVideo(t, s, p, ext)
	}
	return p
}

func scan(t *testing.T, s *Store) []Program {
	t.Helper()
	progs, err := s.Scan()
	if err != nil {
		t.Fatal(err)
	}
	return progs
}

func sampleInfo() Info {
	return Info{
		Title:       "番組 第8話",
		Series:      "番組",
		Channel:     "テレビ1",
		StartAt:     time.Date(2026, 11, 29, 23, 30, 0, 0, Location()),
		EndAt:       time.Date(2026, 11, 30, 0, 0, 0, 0, Location()),
		Description: "説明",
		Source:      SourceDenpa,
		DenpaID:     "42",
	}
}

// 仕様: docs/spec/storage.md#受入基準（1. tottoku なしでも使える・2. 作り直せる）
func TestPlaceAndRebuild(t *testing.T) {
	root := t.TempDir()
	s := openStore(t, root)
	p := place(t, s, sampleInfo(), ".ts", ".mp4")

	for _, name := range []string{"番組 - 2026-11-29 2330 - 番組 第8話.ts", "番組 - 2026-11-29 2330 - 番組 第8話.mp4", "番組 - 2026-11-29 2330 - 番組 第8話.json"} {
		if _, err := os.Stat(filepath.Join(root, "番組", name)); err != nil {
			t.Errorf("保存先に %s が無い: %v", name, err)
		}
	}

	// 別の Store で開き直しても（設定を持たなくても）、同じ番組が同じ番組情報で出る。
	progs := scan(t, openStore(t, root))
	if len(progs) != 1 {
		t.Fatalf("番組が %d 件（1 件のはず）", len(progs))
	}
	got := progs[0]
	if got.ID() != p.ID() || !got.HasInfo || strings.Join(got.Videos, ",") != ".mp4,.ts" {
		t.Errorf("番組が違う: %+v", got)
	}
	if got.Info.Title != "番組 第8話" || got.Info.Channel != "テレビ1" || got.Info.DenpaID != "42" || !got.Info.StartAt.Equal(sampleInfo().StartAt) {
		t.Errorf("番組情報が違う: %+v", got.Info)
	}
}

// 仕様: docs/spec/storage.md#受入基準（4. 外での変更）
func TestScanFollowsVideos(t *testing.T) {
	root := t.TempDir()
	s := openStore(t, root)
	both := place(t, s, sampleInfo(), ".ts", ".mp4")
	info := sampleInfo()
	info.Title = "番組 第9話"
	tsOnly := place(t, s, info, ".ts")

	if err := os.Remove(s.Path(both, ".mp4")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(s.Path(tsOnly, ".ts")); err != nil {
		t.Fatal(err)
	}
	progs := scan(t, s)
	if len(progs) != 1 || progs[0].ID() != both.ID() || strings.Join(progs[0].Videos, ",") != ".ts" {
		t.Fatalf("MP4 を消した番組だけが元の TS で残るはず: %+v", progs)
	}
	if _, err := os.Stat(s.Path(tsOnly, infoExt)); err != nil {
		t.Errorf("動画を消した番組の .json は消さずに置いておくはず: %v", err)
	}
}

// 仕様: docs/spec/storage.md#受入基準（6. 外で足した動画）
func TestScanVideoWithoutInfo(t *testing.T) {
	root := t.TempDir()
	s := openStore(t, root)
	dir := filepath.Join(root, "番組")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "手で置いた録画.MP4")
	if err := os.WriteFile(path, []byte("v"), 0o644); err != nil {
		t.Fatal(err)
	}
	mod := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, mod, mod); err != nil {
		t.Fatal(err)
	}
	progs := scan(t, s)
	if len(progs) != 1 {
		t.Fatalf("番組が %d 件（1 件のはず）", len(progs))
	}
	got := progs[0]
	if got.HasInfo || got.Info.Title != "手で置いた録画" || got.Info.Series != "番組" || !got.Info.StartAt.Equal(mod) {
		t.Errorf("ファイル名と更新日時から番組情報を作るはず: %+v", got)
	}
}

// 仕様: docs/spec/storage.md#受入基準（9. 名前がぶつかる）
func TestPlaceAvoidsCollision(t *testing.T) {
	s := openStore(t, t.TempDir())
	first := place(t, s, sampleInfo(), ".ts")
	info := sampleInfo()
	info.Channel = "テレビ2"
	second := place(t, s, info, ".ts")
	third := place(t, s, info, ".ts")

	if !strings.HasSuffix(second.Stem, "番組 第8話 - テレビ2") {
		t.Errorf("2 つ目にチャンネル名が付いていない: %q", second.Stem)
	}
	if !strings.HasSuffix(third.Stem, "番組 第8話 - テレビ2 (2)") {
		t.Errorf("3 つ目に番号が付いていない: %q", third.Stem)
	}
	if first.Stem == second.Stem || len(scan(t, s)) != 3 {
		t.Errorf("3 件とも一覧に出るはず")
	}
}

// 仕様: docs/spec/storage.md#受入基準（3. シリーズの名前を直す）
func TestRenameSeries(t *testing.T) {
	root := t.TempDir()
	s := openStore(t, root)
	p := place(t, s, sampleInfo(), ".ts", ".mp4")
	if err := os.WriteFile(s.Path(p, thumbExt), []byte("jpg"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "番組", "手で置いた録画.ts"), []byte("v"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := s.RenameSeries("番組", "番組（2026）"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "番組")); !os.IsNotExist(err) {
		t.Errorf("前のシリーズのフォルダが残っている: %v", err)
	}
	progs := scan(t, s)
	if len(progs) != 2 {
		t.Fatalf("番組が %d 件（2 件のはず）", len(progs))
	}
	for _, got := range progs {
		if got.Dir != "番組（2026）" || got.Info.Series != "番組（2026）" {
			t.Errorf("新しいシリーズに移っていない: %+v", got)
		}
		if got.HasInfo {
			if got.Stem != "番組（2026） - 2026-11-29 2330 - 番組 第8話" || !got.HasThumbnail || len(got.Videos) != 2 {
				t.Errorf("ファイル名が新しいシリーズになっていない: %+v", got)
			}
		}
	}
}

// 仕様: docs/spec/storage.md#実現内容what（書きかけのファイルは次に起動したときに消す・.tottoku は番組として読まない）
func TestOpenRemovesPartialAndSkipsMeta(t *testing.T) {
	root := t.TempDir()
	s := openStore(t, root)
	p := place(t, s, sampleInfo())
	if err := os.WriteFile(s.Path(p, ".ts")+partSuffix, []byte("途中"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, metaDir, "x.ts"), []byte("v"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := scan(t, s); len(got) != 0 {
		t.Errorf("書きかけと .tottoku の中は番組にならないはず: %+v", got)
	}
	openStore(t, root)
	if _, err := os.Stat(s.Path(p, ".ts") + partSuffix); !os.IsNotExist(err) {
		t.Errorf("書きかけのファイルが消えていない: %v", err)
	}
}
