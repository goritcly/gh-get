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

type Definition struct {
	Name        string `toml:"name"`
	Repo        string `toml:"repo"`
	Asset       string `toml:"asset"`
	Description string `toml:"description"`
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
	var def Definition
	if err := toml.Unmarshal(data, &def); err != nil {
		return Definition{}, fmt.Errorf("parse %s: %w", filename, err)
	}
	if def.Name == "" || def.Repo == "" {
		return Definition{}, fmt.Errorf("%s: name and repo are required", filename)
	}
	return def, nil
}
