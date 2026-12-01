package storage

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// marksFile は、保存先の .tottoku/ に置く覚え書きのファイル。
const marksFile = "library.json"

// 取り込まない理由。
const (
	// ExcludeDeleted は、利用者がライブラリで消した録画。
	ExcludeDeleted = "deleted"
	// ExcludeSkipped は、ルールの「取り込まない」で外した録画。
	ExcludeSkipped = "skipped"
)

// Exclusion は、もう取り込まない録画の覚え書き。denpa の録画は番号で、フォルダの録画は識別情報で見分ける。
// 仕様: docs/spec/ingest.md#二重に取り込まない
type Exclusion struct {
	Reason      string    `json:"reason"`
	DenpaID     string    `json:"denpaId,omitempty"`
	Fingerprint string    `json:"fingerprint,omitempty"`
	Title       string    `json:"title,omitempty"`
	At          time.Time `json:"at"`
}

func (e Exclusion) matches(denpaID, fingerprint string) bool {
	return (denpaID != "" && e.DenpaID == denpaID) || (fingerprint != "" && e.Fingerprint == fingerprint)
}

// Marks は、ライブラリを作り直すのに欠かせない覚え書き。設定のフォルダが無くなっても、これがあれば元どおりに動く。
// 仕様: docs/spec/storage.md#実現内容what
type Marks struct {
	// DenpaFirstConnectedAt は、初めて denpa につないだ日時（これより前に終わった録画は自動で取り込まない）。
	DenpaFirstConnectedAt time.Time   `json:"denpaFirstConnectedAt,omitzero"`
	Excluded              []Exclusion `json:"excluded"`
}

func (s *Store) marksPath() string {
	return filepath.Join(s.Root, metaDir, marksFile)
}

func (s *Store) loadMarks() (Marks, error) {
	var m Marks
	b, err := os.ReadFile(s.marksPath())
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return m, err
	}
	err = json.Unmarshal(b, &m)
	return m, err
}

func (s *Store) saveMarks(m Marks) error {
	if m.Excluded == nil {
		m.Excluded = []Exclusion{}
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return WriteFile(s.marksPath(), func(w io.Writer) error {
		_, err := w.Write(append(b, '\n'))
		return err
	})
}

// Marks は、覚え書きを読む。
func (s *Store) Marks() (Marks, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadMarks()
}

// DenpaFirstConnected は、初めて denpa につないだ日時を返す。まだ覚えていなければ t を覚えて返す。
// 仕様: docs/spec/ingest.md#初めて-denpa-につないだとき
func (s *Store) DenpaFirstConnected(t time.Time) (time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.loadMarks()
	if err != nil {
		return time.Time{}, err
	}
	if !m.DenpaFirstConnectedAt.IsZero() {
		return m.DenpaFirstConnectedAt, nil
	}
	m.DenpaFirstConnectedAt = t.In(s.Loc)
	return m.DenpaFirstConnectedAt, s.saveMarks(m)
}

// Exclude は、もう取り込まない録画として覚える。すでに覚えていれば何もしない。
// 仕様: docs/spec/ingest.md#二重に取り込まない
func (s *Store) Exclude(e Exclusion) error {
	if e.DenpaID == "" && e.Fingerprint == "" {
		return errors.New("denpa の録画の番号か識別情報が要る")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.loadMarks()
	if err != nil {
		return err
	}
	for _, x := range m.Excluded {
		if x.matches(e.DenpaID, e.Fingerprint) {
			return nil
		}
	}
	if e.At.IsZero() {
		e.At = time.Now()
	}
	e.At = e.At.In(s.Loc)
	m.Excluded = append(m.Excluded, e)
	return s.saveMarks(m)
}

// Excluded は、もう取り込まない録画かどうかを返す。
// 仕様: docs/spec/ingest.md#二重に取り込まない
func (s *Store) Excluded(denpaID, fingerprint string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.loadMarks()
	if err != nil {
		return false, err
	}
	for _, x := range m.Excluded {
		if x.matches(denpaID, fingerprint) {
			return true, nil
		}
	}
	return false, nil
}

// Unexclude は、利用者が画面から選んで取り込むときに、取り込まない覚え書きから外す。
// 仕様: docs/spec/ingest.md#二重に取り込まない
func (s *Store) Unexclude(denpaID, fingerprint string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.loadMarks()
	if err != nil {
		return err
	}
	kept := m.Excluded[:0]
	for _, x := range m.Excluded {
		if !x.matches(denpaID, fingerprint) {
			kept = append(kept, x)
		}
	}
	m.Excluded = kept
	return s.saveMarks(m)
}
