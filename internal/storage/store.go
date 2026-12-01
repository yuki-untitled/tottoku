package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yuki-untitled/kittoku/core"
)

const (
	// metaDir は、保存先の中の覚え書きのフォルダ。番組としては読まない。
	metaDir    = ".tottoku"
	partSuffix = ".part"
	infoExt    = ".json"
	thumbExt   = ".jpg"
)

// videoExts は、動画として扱う拡張子。
var videoExts = map[string]bool{".ts": true, ".m2ts": true, ".mts": true, ".mp4": true}

// Store は、保存先のフォルダ。
// 仕様: docs/spec/storage.md
type Store struct {
	Root string
	Loc  *time.Location

	mu sync.Mutex
}

// Open は、保存先を開く。フォルダが無ければ作り、強制的に止められて残った書きかけのファイルを消す。
// 仕様: docs/spec/storage.md#実現内容what
func Open(root string, loc *time.Location) (*Store, error) {
	if loc == nil {
		loc = Location()
	}
	if err := os.MkdirAll(filepath.Join(root, metaDir), 0o755); err != nil {
		return nil, err
	}
	s := &Store{Root: root, Loc: loc}
	if err := s.removePartial(); err != nil {
		return nil, err
	}
	return s, nil
}

// removePartial は、書きかけのファイル（.part）を消す。
func (s *Store) removePartial() error {
	return filepath.WalkDir(s.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), partSuffix) {
			if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
		return nil
	})
}

// splitName は、ファイル名を、拡張子を除いた名前と、小文字にした拡張子に分ける。
func splitName(name string) (stem, ext string) {
	ext = filepath.Ext(name)
	return strings.TrimSuffix(name, ext), strings.ToLower(ext)
}

// Scan は、保存先のファイルからライブラリの一覧を作る。動画を正にし、動画が 1 つも無い番組は出さない。
// .json の無い動画は、ファイル名を番組名、更新日時を放送日時とする。
// 仕様: docs/spec/storage.md#実現内容what
func (s *Store) Scan() ([]Program, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.scan(s.Root)
}

func (s *Store) scan(top string) ([]Program, error) {
	type entry struct {
		Program
		modTime time.Time
		info    string // .json の置き場所
	}
	found := map[string]*entry{}
	get := func(dir, stem string) *entry {
		key := dir + "\x00" + stem
		e, ok := found[key]
		if !ok {
			e = &entry{Program: Program{Dir: dir, Stem: stem}}
			found[key] = e
		}
		return e
	}

	err := filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p != top && strings.HasPrefix(name, ".") {
				return filepath.SkipDir // .tottoku と、隠しフォルダ
			}
			return nil
		}
		if strings.HasPrefix(name, ".") || strings.HasSuffix(name, partSuffix) {
			return nil
		}
		rel, err := filepath.Rel(s.Root, filepath.Dir(p))
		if err != nil {
			return err
		}
		dir := filepath.ToSlash(rel)
		if dir == "." {
			dir = ""
		}
		stem, ext := splitName(name)
		switch {
		case videoExts[ext]:
			e := get(dir, stem)
			e.Videos = append(e.Videos, ext)
			if fi, err := d.Info(); err == nil && (e.modTime.IsZero() || fi.ModTime().Before(e.modTime)) {
				e.modTime = fi.ModTime()
			}
		case ext == infoExt:
			get(dir, stem).info = p
		case ext == thumbExt:
			get(dir, stem).HasThumbnail = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	var out []Program
	for _, e := range found {
		if len(e.Videos) == 0 {
			continue // 動画の無い番組は出さない（.json と .jpg は消さずに置いておく）
		}
		sort.Strings(e.Videos)
		if e.info != "" {
			if info, err := readInfo(e.info); err == nil {
				e.Info, e.HasInfo = info, true
			}
		}
		if !e.HasInfo {
			e.Info = Info{Title: e.Stem, Series: path.Base(e.Dir), StartAt: e.modTime.In(s.Loc)}
			if e.Dir == "" {
				e.Info.Series = ""
			}
		}
		out = append(out, e.Program)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return out, nil
}

func readInfo(p string) (Info, error) {
	var info Info
	b, err := os.ReadFile(p)
	if err != nil {
		return info, err
	}
	err = json.Unmarshal(b, &info)
	return info, err
}

// Path は、番組のファイル（拡張子 ext）の置き場所を返す。
func (s *Store) Path(p Program, ext string) string {
	return filepath.Join(s.Root, filepath.FromSlash(p.Dir), p.Stem+ext)
}

// stemsIn は、フォルダの中のファイルの、拡張子を除いた名前（書きかけも含む）を返す。
func stemsIn(dir string) (map[string]bool, error) {
	ents, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]bool{}, nil
	}
	if err != nil {
		return nil, err
	}
	stems := map[string]bool{}
	for _, e := range ents {
		stem, _ := splitName(strings.TrimSuffix(e.Name(), partSuffix))
		stems[stem] = true
	}
	return stems, nil
}

// freeStem は、フォルダの中でほかのファイルとぶつからない名前を返す。
// ぶつかるときは「 - <チャンネル名>」を足し、それでもぶつかれば「 (2)」「 (3)」と番号を足す。
// 仕様: docs/spec/storage.md#実現内容what
func (s *Store) freeStem(dirPath string, info Info) (string, error) {
	stems, err := stemsIn(dirPath)
	if err != nil {
		return "", err
	}
	candidate := func(suffix string) string {
		return Stem(info.Series, info.Title, info.StartAt, s.Loc, suffix)
	}
	if st := candidate(""); !stems[st] {
		return st, nil
	}
	base := ""
	if info.Channel != "" {
		base = " - " + SanitizeName(info.Channel)
		if st := candidate(base); !stems[st] {
			return st, nil
		}
	}
	for n := 2; ; n++ {
		if st := candidate(fmt.Sprintf("%s (%d)", base, n)); !stems[st] {
			return st, nil
		}
	}
}

// Place は、新しい番組の置き場所を決め、番組情報の .json を書く（.json が場所を押さえる）。
// 動画とサムネイルは、返した Program の Path に書く。
// 仕様: docs/spec/storage.md#実現内容what
func (s *Store) Place(info Info) (Program, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := SeriesDirName(info.Series)
	dirPath := filepath.Join(s.Root, dir)
	if err := os.MkdirAll(dirPath, 0o755); err != nil {
		return Program{}, err
	}
	stem, err := s.freeStem(dirPath, info)
	if err != nil {
		return Program{}, err
	}
	p := Program{Dir: dir, Stem: stem, Info: info, HasInfo: true}
	if err := s.writeInfo(p); err != nil {
		return Program{}, err
	}
	return p, nil
}

// WriteInfo は、番組情報の .json を書き直す。
func (s *Store) WriteInfo(p Program) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeInfo(p)
}

func (s *Store) writeInfo(p Program) error {
	info := p.Info
	info.StartAt = info.StartAt.In(s.Loc)
	if !info.EndAt.IsZero() {
		info.EndAt = info.EndAt.In(s.Loc)
	}
	b, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	return WriteFile(s.Path(p, infoExt), func(w io.Writer) error {
		_, err := w.Write(append(b, '\n'))
		return err
	})
}

// WriteFile は、書き終えてから名前を付ける（途中で止まっても壊れたファイルを残さない）。
// 仕様: docs/spec/storage.md#実現内容what
func WriteFile(outPath string, fn func(io.Writer) error) error {
	return core.WriteAtomic(outPath, fn)
}

// RenameSeries は、シリーズのフォルダ dir の番組を、新しいシリーズの名前のフォルダとファイル名へ移し、
// .json のシリーズも書き換える。
// 仕様: docs/spec/storage.md#実現内容what
func (s *Store) RenameSeries(dir, series string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if dir == "" {
		return errors.New("保存先の直下の番組は、シリーズとして名前を直せない")
	}
	oldPath := filepath.Join(s.Root, filepath.FromSlash(dir))
	progs, err := s.scan(oldPath)
	if err != nil {
		return err
	}
	newDir := SeriesDirName(series)
	newPath := filepath.Join(s.Root, newDir)
	if err := os.MkdirAll(newPath, 0o755); err != nil {
		return err
	}
	for _, p := range progs {
		if p.Dir != dir {
			continue // シリーズのフォルダの中のさらに下のフォルダは動かさない
		}
		next := p
		next.Dir = newDir
		if p.HasInfo {
			next.Info.Series = series
			if newDir != dir || Stem(series, p.Info.Title, p.Info.StartAt, s.Loc, "") != p.Stem {
				if next.Stem, err = s.freeStem(newPath, next.Info); err != nil {
					return err
				}
			}
		} else if newDir != dir {
			stems, err := stemsIn(newPath)
			if err != nil {
				return err
			}
			for n := 2; stems[next.Stem]; n++ {
				next.Stem = fmt.Sprintf("%s (%d)", p.Stem, n)
			}
		}
		if err := s.move(p, next); err != nil {
			return err
		}
		if p.HasInfo {
			if err := s.writeInfo(next); err != nil {
				return err
			}
		}
	}
	if newDir != dir {
		_ = os.Remove(oldPath) // 空になったときだけ消える
	}
	return nil
}

// move は、番組の動画・.json・.jpg を新しい場所へ移す。
func (s *Store) move(from, to Program) error {
	if from.Dir == to.Dir && from.Stem == to.Stem {
		return nil
	}
	exts := append([]string{}, from.Videos...)
	exts = append(exts, infoExt, thumbExt)
	for _, ext := range exts {
		src := s.findFile(from, ext)
		if src == "" {
			continue
		}
		if err := os.Rename(src, s.Path(to, filepath.Ext(src))); err != nil {
			return err
		}
	}
	return nil
}

// findFile は、番組のファイルのうち、拡張子が ext（大文字・小文字は問わない）のものを探す。
func (s *Store) findFile(p Program, ext string) string {
	dirPath := filepath.Join(s.Root, filepath.FromSlash(p.Dir))
	ents, err := os.ReadDir(dirPath)
	if err != nil {
		return ""
	}
	for _, e := range ents {
		stem, x := splitName(e.Name())
		if stem == p.Stem && x == ext && !e.IsDir() {
			return filepath.Join(dirPath, e.Name())
		}
	}
	return ""
}
