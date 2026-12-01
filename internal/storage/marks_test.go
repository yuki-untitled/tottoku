package storage

import (
	"testing"
	"time"
)

// 設定のフォルダが無くなっても、保存先を開き直せば覚え書きが残っている。
// 仕様: docs/spec/storage.md#受入基準（2. 作り直せる）・docs/spec/ingest.md#受入基準（7〜9）
func TestMarksSurviveReopen(t *testing.T) {
	root := t.TempDir()
	s := openStore(t, root)
	first := time.Date(2026, 12, 1, 10, 0, 0, 0, Location())
	if got, err := s.DenpaFirstConnected(first); err != nil || !got.Equal(first) {
		t.Fatalf("初めてつないだ日時 = %v, %v", got, err)
	}
	if err := s.Exclude(Exclusion{Reason: ExcludeDeleted, DenpaID: "42", Title: "番組"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Exclude(Exclusion{Reason: ExcludeSkipped, Fingerprint: "sha256:abc"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Exclude(Exclusion{Reason: ExcludeDeleted, DenpaID: "42"}); err != nil {
		t.Fatal(err)
	}

	s = openStore(t, root)
	if got, _ := s.DenpaFirstConnected(first.Add(time.Hour)); !got.Equal(first) {
		t.Errorf("初めてつないだ日時が書き換わった: %v", got)
	}
	for _, c := range []struct {
		denpa, fp string
		want      bool
	}{{"42", "", true}, {"", "sha256:abc", true}, {"43", "sha256:def", false}, {"", "", false}} {
		if got, err := s.Excluded(c.denpa, c.fp); err != nil || got != c.want {
			t.Errorf("Excluded(%q, %q) = %v, %v", c.denpa, c.fp, got, err)
		}
	}
	m, _ := s.Marks()
	if len(m.Excluded) != 2 {
		t.Errorf("同じ録画を二重に覚えている: %+v", m.Excluded)
	}

	if err := s.Unexclude("42", ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Excluded("42", ""); got {
		t.Error("選んで取り込んだ録画が、覚え書きから外れていない")
	}
}

func TestExcludeNeedsID(t *testing.T) {
	if err := openStore(t, t.TempDir()).Exclude(Exclusion{Reason: ExcludeDeleted}); err == nil {
		t.Error("番号も識別情報も無いのにエラーにならない")
	}
}
