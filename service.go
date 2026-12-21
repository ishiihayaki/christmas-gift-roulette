package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

type Participant struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
type SessionStatus string

const (
	Idle            SessionStatus = "IDLE"
	Ready           SessionStatus = "READY"
	ResultConfirmed SessionStatus = "RESULT_CONFIRMED"
	Completed       SessionStatus = "COMPLETED"
)

type Session struct {
	SessionID    string        `json:"sessionId"`
	Participants []Participant `json:"participants"`
	Pairs        []Pair        `json:"pairs"`
	CurrentIndex int           `json:"currentIndex"`
	Status       SessionStatus `json:"status"`
}

func (s Session) Clone() Session {
	s.Participants = slices.Clone(s.Participants)
	s.Pairs = slices.Clone(s.Pairs)
	return s
}
func idleSession() Session {
	return Session{Status: Idle, Participants: []Participant{}, Pairs: []Pair{}}
}

var (
	ErrInvalidNames    = errors.New("invalid names")
	ErrInvalidState    = errors.New("invalid state")
	ErrSessionMismatch = errors.New("session mismatch")
	ErrIndexMismatch   = errors.New("index mismatch")
	ErrStorage         = errors.New("storage failure")
	ErrUncertain       = errors.New("cannot verify stored state")
)

type NameError struct {
	Code  string
	Index int
}

func (e *NameError) Error() string { return fmt.Sprintf("%s at %d", e.Code, e.Index) }
func (e *NameError) Unwrap() error { return ErrInvalidNames }
func normalizeNames(names []string) ([]Participant, error) {
	if len(names) < 2 || len(names) > 30 {
		return nil, &NameError{"INVALID_COUNT", -1}
	}
	ps := make([]Participant, len(names))
	seen := map[string]bool{}
	for i, raw := range names {
		name := strings.TrimSpace(raw)
		key := strings.Map(func(r rune) rune {
			if 'A' <= r && r <= 'Z' {
				return r + 32
			}
			return r
		}, name)
		switch {
		case name == "":
			return nil, &NameError{"EMPTY_NAME", i}
		case utf8.RuneCountInString(name) > 10:
			return nil, &NameError{"NAME_TOO_LONG", i}
		case seen[key]:
			return nil, &NameError{"DUPLICATE_NAME", i}
		}
		seen[key] = true
		ps[i] = Participant{i + 1, name}
	}
	return ps, nil
}

type Storage interface {
	Load() (Session, error)
	Save(Session) error
}
type Service struct {
	mu        sync.Mutex
	session   Session
	storage   Storage
	uncertain bool
}

func NewService(store Storage) (*Service, error) {
	s, err := store.Load()
	if err == nil {
		err = validateSession(s)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrStorage, err)
	}
	return &Service{storage: store, session: s.Clone()}, nil
}
func (s *Service) Snapshot() (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.uncertain {
		return Session{}, ErrStorage
	}
	return s.session.Clone(), nil
}
func (s *Service) commit(next Session) (Session, error) {
	if err := s.storage.Save(next.Clone()); err != nil {
		s.uncertain = errors.Is(err, ErrUncertain)
		return Session{}, fmt.Errorf("%w: %w", ErrStorage, err)
	}
	s.session = next
	return next.Clone(), nil
}
func (s *Service) Start(names []string) (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.uncertain {
		return Session{}, ErrStorage
	}
	if s.session.Status != Idle {
		return Session{}, ErrInvalidState
	}
	ps, err := normalizeNames(names)
	if err != nil {
		return Session{}, err
	}
	ids := make([]int, len(ps))
	for i, p := range ps {
		ids[i] = p.ID
	}
	pairs, err := generatePairs(ids)
	if err != nil {
		return Session{}, err
	}
	var id [16]byte
	if _, err = rand.Read(id[:]); err != nil {
		return Session{}, ErrGenerationFailed
	}
	return s.commit(Session{SessionID: hex.EncodeToString(id[:]), Status: Ready, Participants: ps, Pairs: pairs})
}
func (s *Service) Draw(id string, i int) (Session, error)    { return s.step(id, i, Ready) }
func (s *Service) Advance(id string, i int) (Session, error) { return s.step(id, i, ResultConfirmed) }
func (s *Service) step(id string, i int, required SessionStatus) (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.uncertain {
		return Session{}, ErrStorage
	}
	if s.session.SessionID != id {
		return Session{}, ErrSessionMismatch
	}
	if s.session.CurrentIndex != i {
		return Session{}, ErrIndexMismatch
	}
	if s.session.Status != required {
		return Session{}, ErrInvalidState
	}
	next := s.session.Clone()
	if required == Ready {
		next.Status = ResultConfirmed
	} else {
		next.CurrentIndex++
		next.Status = Ready
		if next.CurrentIndex == len(next.Pairs) {
			next.Status = Completed
		}
	}
	return s.commit(next)
}
func (s *Service) Reset(id string) (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.uncertain {
		return Session{}, ErrStorage
	}
	if s.session.Status == Idle {
		return Session{}, ErrInvalidState
	}
	if s.session.SessionID != id {
		return Session{}, ErrSessionMismatch
	}
	return s.commit(idleSession())
}
