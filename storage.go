package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

func validateSession(s Session) error {
	bad := errors.New("invalid saved session")
	if s.Status == Idle {
		if !reflect.DeepEqual(s, idleSession()) {
			return bad
		}
		return nil
	}
	n := len(s.Participants)
	if strings.TrimSpace(s.SessionID) == "" || len(s.Pairs) != n {
		return bad
	}
	switch s.Status {
	case Completed:
		if s.CurrentIndex != n {
			return bad
		}
	case Ready, ResultConfirmed:
		if s.CurrentIndex < 0 || s.CurrentIndex >= n {
			return bad
		}
	default:
		return bad
	}
	names := make([]string, n)
	for i, p := range s.Participants {
		names[i] = p.Name
	}
	ps, e := normalizeNames(names)
	if e != nil || !slices.Equal(ps, s.Participants) {
		return bad
	}
	g, r := map[int]bool{}, map[int]bool{}
	for _, p := range s.Pairs {
		a, b := p.GiverID, p.ReceiverID
		if a < 1 || a > n || b < 1 || b > n || a == b || g[a] || r[b] {
			return bad
		}
		g[a] = true
		r[b] = true
	}
	return nil
}

type JSONStorage struct{ Dir string }

func readState(path string) (Session, error) {
	var s Session
	b, e := os.ReadFile(path)
	if e != nil {
		return s, e
	}
	// currentIndex が欠けたファイルを誤って先頭に戻さない。
	var raw map[string]json.RawMessage
	if e = json.Unmarshal(b, &raw); e != nil {
		return s, e
	}
	for _, k := range []string{"sessionId", "status", "participants", "pairs", "currentIndex"} {
		if len(raw[k]) == 0 || string(raw[k]) == "null" {
			return s, errors.New("missing " + k)
		}
	}
	if e = json.Unmarshal(b, &s); e != nil {
		return s, e
	}
	return s, validateSession(s)
}
func (f JSONStorage) Load() (Session, error) { return readState(filepath.Join(f.Dir, "state.json")) }

// 初回のみ明示的に呼ぶ。既存のフォルダがあれば何も書き換えない。
func (f JSONStorage) Init() error {
	if e := os.Mkdir(f.Dir, 0700); e != nil {
		return e
	}
	return f.replace("state.json", idleSession())
}
func (f JSONStorage) replace(name string, s Session) error {
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	file, e := os.CreateTemp(f.Dir, "state-*.tmp")
	if e != nil {
		return e
	}
	path := file.Name()
	defer os.Remove(path)
	if _, e = file.Write(b); e == nil {
		e = file.Sync()
	}
	closeErr := file.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	verify := func(p string) error {
		got, e := readState(p)
		if e != nil {
			return e
		}
		if !reflect.DeepEqual(got, s) {
			return errors.New("state verification failed")
		}
		return nil
	}
	if e = verify(path); e != nil {
		return e
	}
	dst := filepath.Join(f.Dir, name)
	if e = os.Rename(path, dst); e != nil {
		return e
	}
	if e = verify(dst); e != nil {
		return fmt.Errorf("%w: %w", ErrUncertain, e)
	}
	return nil
}
func (f JSONStorage) Save(next Session) error {
	if e := validateSession(next); e != nil {
		return e
	}
	prev, e := f.Load()
	if e != nil {
		return fmt.Errorf("%w: %w", ErrUncertain, e)
	}
	if next.SessionID != "" && prev.SessionID == next.SessionID {
		if e = f.replace("state.bak", prev); e != nil {
			return e
		}
	} else {
		if e = os.Remove(filepath.Join(f.Dir, "state.bak")); e != nil && !errors.Is(e, os.ErrNotExist) {
			return e
		}
		files, e := os.ReadDir(f.Dir)
		if e != nil {
			return e
		}
		for _, v := range files {
			if !v.IsDir() && strings.HasPrefix(v.Name(), "state-") && strings.HasSuffix(v.Name(), ".tmp") {
				if e = os.Remove(filepath.Join(f.Dir, v.Name())); e != nil {
					return e
				}
			}
		}
	}
	if e = f.replace("state.json", next); e != nil {
		// 置換の成否が曖昧なら以降のGETも止める。
		if got, err := f.Load(); err != nil || !reflect.DeepEqual(prev, got) {
			return fmt.Errorf("%w: %w", ErrUncertain, e)
		}
	}
	return e
}
