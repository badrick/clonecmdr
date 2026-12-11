package model

import "sync"

// UIState is view state that survives restarts; kept apart from Settings, which is saved as a whole.
type UIState struct {
	PairColumnWidths map[int]float32 `json:"pairColumnWidths,omitempty"` // by column index
	PairSortColumn   *int            `json:"pairSortColumn,omitempty"`   // nil = unsorted
	PairSortDesc     bool            `json:"pairSortDesc,omitempty"`
}

type UIStateStore struct {
	mu   sync.Mutex
	path string
}

func NewUIStateStore(path string) *UIStateStore {
	return &UIStateStore{path: path}
}

func (s *UIStateStore) Load() (UIState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var st UIState
	err := readJSON(s.path, &st)
	return st, err
}

// Update loads the state, applies f and saves it.
func (s *UIStateStore) Update(f func(*UIState)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var st UIState
	if err := readJSON(s.path, &st); err != nil {
		return err
	}
	f(&st)
	return writeJSON(s.path, st)
}
