package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type Record struct {
	Name        string    `json:"name"`
	Repo        string    `json:"repo"`
	Tag         string    `json:"tag"`
	Version     string    `json:"version"`
	Asset       string    `json:"asset"`
	InstalledAt time.Time `json:"installed_at"`
}

type State struct {
	Packages map[string]Record `json:"packages"`
}

func Load(dir string) (*State, error) {
	s := &State{Packages: map[string]Record{}}
	data, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, err
	}
	if s.Packages == nil {
		s.Packages = map[string]Record{}
	}
	return s, nil
}

func (s *State) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "state.json"), data, 0o644)
}
