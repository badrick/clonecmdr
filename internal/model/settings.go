package model

import "sync"

type Settings struct {
	LogRetention       int    `json:"logRetention"`       // runs kept per pair, 0 = keep all
	Theme              string `json:"theme"`              // ui theme mode; "" = default
	DisableUpdateCheck bool   `json:"disableUpdateCheck"` // false = check for updates at startup
	Scale              int    `json:"scale,omitempty"`    // ui scale in percent on top of the system scaling; 0 = 100
}

type SettingsStore struct {
	mu   sync.Mutex
	path string
}

func NewSettingsStore(path string) *SettingsStore {
	return &SettingsStore{path: path}
}

func (s *SettingsStore) Load() (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var st Settings
	err := readJSON(s.path, &st)
	return st, err
}

func (s *SettingsStore) Save(st Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return writeJSON(s.path, st)
}
