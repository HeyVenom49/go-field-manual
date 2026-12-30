// Package memstore is a thread-safe in-memory link.Store, for tests, the
// demo, and running the service without a database.
package memstore

import (
	"context"
	"sync"

	"goguide/45-capstone/link"
)

type Store struct {
	mu    sync.RWMutex
	links map[string]link.Link
}

func New() *Store { return &Store{links: map[string]link.Link{}} }

func (s *Store) Create(_ context.Context, l link.Link) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.links[l.Code]; ok {
		return link.ErrCodeTaken
	}
	s.links[l.Code] = l
	return nil
}

func (s *Store) Get(_ context.Context, code string) (link.Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.links[code]
	if !ok {
		return link.Link{}, link.ErrNotFound
	}
	return l, nil
}

func (s *Store) IncrementHits(_ context.Context, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.links[code]
	if !ok {
		return link.ErrNotFound
	}
	l.Hits++
	s.links[code] = l
	return nil
}

func (s *Store) Delete(_ context.Context, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.links[code]; !ok {
		return link.ErrNotFound
	}
	delete(s.links, code)
	return nil
}

func (s *Store) Ping(context.Context) error { return nil }

var _ link.Store = (*Store)(nil) // compile-time check that Store implements link.Store
