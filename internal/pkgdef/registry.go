package pkgdef

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/goritcly/gh-get/internal/config"
	"github.com/pelletier/go-toml/v2"
)

//go:embed packages/*.toml
var builtinFS embed.FS

// Patterns is an ordered list of asset glob patterns. The first pattern that
// matches a release asset wins. In TOML it may be written as a single string
// or an array of strings.
type Patterns []string

type Definition struct {
	Name        string   `toml:"name"`
	Repo        string   `toml:"repo"`
	Asset       Patterns `toml:"asset"`
	Description string   `toml:"description"`
}

// rawDefinition accepts asset as either a string or an array; normalizeAsset
// converts it to Patterns after unmarshaling.
type rawDefinition struct {
	Name        string      `toml:"name"`
	Repo        string      `toml:"repo"`
	Asset       interface{} `toml:"asset"`
	Description string      `toml:"description"`
}

func normalizeAsset(v interface{}, filename string) (Patterns, error) {
	switch a := v.(type) {
	case nil:
		return nil, nil
	case string:
		if a == "" {
			return nil, nil
		}
		return Patterns{a}, nil
	case []interface{}:
		out := make(Patterns, 0, len(a))
		for _, e := range a {
			s, ok := e.(string)
			if !ok {
				return nil, fmt.Errorf("%s: asset array elements must be strings", filename)
			}
			out = append(out, s)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("%s: asset must be a string or an array of strings", filename)
	}
}

func Builtins() (map[string]Definition, error) {
	entries, err := builtinFS.ReadDir("packages")
	if err != nil {
		return nil, err
	}
	defs := map[string]Definition{}
	for _, e := range entries {
		data, err := builtinFS.ReadFile("packages/" + e.Name())
		if err != nil {
			return nil, err
		}
		def, err := parseDefinition(data, e.Name())
		if err != nil {
			return nil, err
		}
		defs[def.Name] = def
	}
	return defs, nil
}

func UserDir() string {
	return filepath.Join(filepath.Dir(config.UserPath()), "packages")
}

// LoadAll merges builtin definitions with user overrides from
// ~/.config/gh-get/packages/*.toml (user wins on name conflicts).
func LoadAll() (map[string]Definition, error) {
	defs, err := Builtins()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(UserDir())
	if os.IsNotExist(err) {
		return defs, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".toml") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(UserDir(), e.Name()))
		if err != nil {
			return nil, err
		}
		def, err := parseDefinition(data, e.Name())
		if err != nil {
			return nil, err
		}
		defs[def.Name] = def
	}
	return defs, nil
}

func Lookup(name string) (Definition, bool, error) {
	defs, err := LoadAll()
	if err != nil {
		return Definition{}, false, err
	}
	def, ok := defs[name]
	return def, ok, nil
}

func parseDefinition(data []byte, filename string) (Definition, error) {
	var raw rawDefinition
	if err := toml.Unmarshal(data, &raw); err != nil {
		return Definition{}, fmt.Errorf("parse %s: %w", filename, err)
	}
	if raw.Name == "" || raw.Repo == "" {
		return Definition{}, fmt.Errorf("%s: name and repo are required", filename)
	}
	pats, err := normalizeAsset(raw.Asset, filename)
	if err != nil {
		return Definition{}, err
	}
	return Definition{
		Name:        raw.Name,
		Repo:        raw.Repo,
		Asset:       pats,
		Description: raw.Description,
	}, nil
}
