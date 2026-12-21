package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

type testStore struct {
	state Session
	fail  error
}

func (m *testStore) Load() (Session, error) { return m.state, nil }
func (m *testStore) Save(s Session) error {
	if m.fail == nil {
		m.state = s
	}
	return m.fail
}
func newTestService(t *testing.T, store Storage) *Service {
	t.Helper()
	s, e := NewService(store)
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func TestDrawConstraints(t *testing.T) {
	for n := 2; n <= 30; n++ {
		ids := make([]int, n)
		for i := range ids {
			ids[i] = i + 1
		}
		orig := slices.Clone(ids)
		for j := 0; j < 1000; j++ {
			pairs, e := generatePairs(ids)
			if e != nil || len(pairs) != n || !slices.Equal(ids, orig) {
				t.Fatal(n, j, e)
			}
			g, r := map[int]bool{}, map[int]bool{}
			for _, p := range pairs {
				a, b := p.GiverID, p.ReceiverID
				if a == b || a < 1 || a > n || b < 1 || b > n || g[a] || r[b] {
					t.Fatal(n, j, pairs)
				}
				g[a] = true
				r[b] = true
			}
		}
	}
}
func TestAllSteps(t *testing.T) {
	for n := 2; n <= 30; n++ {
		m := &testStore{state: idleSession()}
		s := newTestService(t, m)
		names := make([]string, n)
		for i := range names {
			names[i] = fmt.Sprint(i)
		}
		x, e := s.Start(names)
		if e != nil {
			t.Fatal(e)
		}
		id := x.SessionID
		x.Pairs[0].ReceiverID = 0
		x.Participants[0].Name = ""
		if _, e = s.Reset("other"); !errors.Is(e, ErrSessionMismatch) {
			t.Fatal(e)
		}
		for i := range n {
			before, e := s.Snapshot()
			if e != nil || validateSession(before) != nil || before.Status != Ready {
				t.Fatal(i, e)
			}
			if _, e = s.Advance(id, i); !errors.Is(e, ErrInvalidState) {
				t.Fatal(e)
			}
			if _, e = s.Draw(id, i+1); !errors.Is(e, ErrIndexMismatch) {
				t.Fatal(e)
			}
			candidates := candidateIDs(before)
			if !slices.Contains(candidates, before.Pairs[i].ReceiverID) || slices.Contains(candidates, before.Pairs[i].GiverID) {
				t.Fatal(candidates)
			}
			drawn, e := s.Draw(id, i)
			if e != nil || drawn.Status != ResultConfirmed || drawn.CurrentIndex != i || !slices.Equal(candidateIDs(drawn), candidates) {
				t.Fatal(i, e)
			}
			if _, e = s.Draw(id, i); !errors.Is(e, ErrInvalidState) {
				t.Fatal(e)
			}
			x, e = s.Advance(id, i)
			if e != nil || x.CurrentIndex != i+1 {
				t.Fatal(i, e)
			}
		}
		if x.Status != Completed || len(candidateIDs(x)) != 0 {
			t.Fatal(x)
		}
		x, e = s.Reset(id)
		if e != nil || x.Status != Idle {
			t.Fatal(e)
		}
	}
}
func TestRemainingCandidate(t *testing.T) {
	ps, _ := normalizeNames([]string{"A", "B", "C", "D"})
	x := Session{"id", ps, []Pair{{3, 1}, {1, 4}, {4, 2}, {2, 3}}, 2, Ready}
	if !slices.Equal(candidateIDs(x), []int{2}) {
		t.Fatal(candidateIDs(x))
	}
}
func TestNames(t *testing.T) {
	for _, bad := range [][]string{nil, {"A"}, make([]string, 31), {"A", " a "}, {"A", "   "}, {"A", "一二三四五六七八九十人"}} {
		if _, e := normalizeNames(bad); !errors.Is(e, ErrInvalidNames) {
			t.Fatal(bad)
		}
	}
	ps, e := normalizeNames([]string{" A ", "一二三四五六七八九十"})
	if e != nil || ps[0].Name != "A" {
		t.Fatal(ps, e)
	}
}
func TestRaceAndFailure(t *testing.T) {
	m := &testStore{state: idleSession()}
	s := newTestService(t, m)
	x, e := s.Start([]string{"A", "B"})
	if e != nil {
		t.Fatal(e)
	}
	m.fail = errors.New("full")
	if _, e = s.Draw(x.SessionID, 0); !errors.Is(e, ErrStorage) {
		t.Fatal(e)
	}
	if got, _ := s.Snapshot(); !reflect.DeepEqual(got, x) {
		t.Fatal(got)
	}
	m.fail = nil
	for _, op := range []func(string, int) (Session, error){s.Draw, s.Advance} {
		ch := make(chan error, 10)
		for range 10 {
			go func() { _, err := op(x.SessionID, 0); s.Snapshot(); ch <- err }()
		}
		ok := 0
		for range 10 {
			if err := <-ch; err == nil {
				ok++
			} else if !errors.Is(err, ErrInvalidState) && !errors.Is(err, ErrIndexMismatch) {
				t.Fatal(err)
			}
		}
		if ok != 1 {
			t.Fatal(ok)
		}
	}
	m.fail = ErrUncertain
	if _, e = s.Draw(x.SessionID, 1); !errors.Is(e, ErrStorage) {
		t.Fatal(e)
	}
	if _, e = s.Snapshot(); !errors.Is(e, ErrStorage) {
		t.Fatal(e)
	}
}
func TestBackupAndRecovery(t *testing.T) {
	f := JSONStorage{filepath.Join(t.TempDir(), "data")}
	if e := f.Init(); e != nil {
		t.Fatal(e)
	}
	s := newTestService(t, f)
	x, e := s.Start([]string{"A", "B"})
	if e != nil {
		t.Fatal(e)
	}
	result, e := s.Draw(x.SessionID, 0)
	if e != nil {
		t.Fatal(e)
	}
	bak := filepath.Join(f.Dir, "state.bak")
	if old, e := readState(bak); e != nil || !reflect.DeepEqual(old, x) {
		t.Fatal(e)
	}
	restored := newTestService(t, f)
	if y, e := restored.Snapshot(); e != nil || !reflect.DeepEqual(result, y) {
		t.Fatal(e)
	}
	if _, e = restored.Reset(x.SessionID); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(bak); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(f.Dir, "state.json"), []byte("{"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = NewService(f); !errors.Is(e, ErrStorage) {
		t.Fatal(e)
	}
	if f.Init() == nil {
		t.Fatal("reinitialized")
	}
}
