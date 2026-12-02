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

// systemStateDir is where root (e.g. a deb postinst) records packages. It is
// merged into every user's state on read so deb-installed packages — notably
// gh-get itself — are visible to non-root update/upgrade. Overridable in tests.
var systemStateDir = "/var/lib/gh-get"

func Load(dir string) (*State, error) {
	s, err := loadFile(filepath.Join(dir, "state.json"))
	if err != nil {
		return nil, err
	}
	if dir != systemStateDir {
		if sys, serr := loadFile(filepath.Join(systemStateDir, "state.json")); serr == nil {
			for name, rec := range sys.Packages {
				if _, ok := s.Packages[name]; !ok {
					s.Packages[name] = rec
				}
			}
		}
	}
	return s, nil
}

// loadFile reads one state.json, returning an empty State when it is absent.
func loadFile(path string) (*State, error) {
	s := &State{Packages: map[string]Record{}}
	data, err := os.ReadFile(path)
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
