package model

import (
	"errors"
	"sync"
)

var ErrPairNotFound = errors.New("pair not found")

type pairsFile struct {
	Pairs []Pair `json:"pairs"`
}

type PairStore struct {
	mu   sync.Mutex
	path string
}

func NewPairStore(path string) *PairStore {
	return &PairStore{path: path}
}

func (s *PairStore) List() ([]Pair, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}

func (s *PairStore) Get(id string) (Pair, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pairs, err := s.load()
	if err != nil {
		return Pair{}, err
	}
	for _, p := range pairs {
		if p.ID == id {
			return p, nil
		}
	}
	return Pair{}, ErrPairNotFound
}

// Save inserts the pair (assigning an ID if empty) or replaces the pair with the same ID.
func (s *PairStore) Save(p Pair) (Pair, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pairs, err := s.load()
	if err != nil {
		return Pair{}, err
	}
	if p.ID == "" {
		p.ID = NewID()
	}
	replaced := false
	for i := range pairs {
		if pairs[i].ID == p.ID {
			pairs[i] = p
			replaced = true
			break
		}
	}
	if !replaced {
		pairs = append(pairs, p)
	}
	return p, writeJSON(s.path, pairsFile{Pairs: pairs})
}

func (s *PairStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pairs, err := s.load()
	if err != nil {
		return err
	}
	for i := range pairs {
		if pairs[i].ID == id {
			pairs = append(pairs[:i], pairs[i+1:]...)
			return writeJSON(s.path, pairsFile{Pairs: pairs})
		}
	}
	return ErrPairNotFound
}

func (s *PairStore) load() ([]Pair, error) {
	var f pairsFile
	if err := readJSON(s.path, &f); err != nil {
		return nil, err
	}
	return f.Pairs, nil
}
