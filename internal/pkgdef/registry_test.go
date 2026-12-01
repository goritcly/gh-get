package pkgdef

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/goritcly/gh-get/internal/github"
)

func TestBuiltinsParse(t *testing.T) {
	defs, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	if len(defs) < 10 {
		t.Fatalf("expected at least 10 builtin definitions, got %d", len(defs))
	}
	bat, ok := defs["bat"]
	if !ok || bat.Repo != "sharkdp/bat" || bat.Asset == "" {
		t.Fatalf("bat definition wrong: %+v", bat)
	}
}

func TestUserOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GH_GET_CONFIG", filepath.Join(dir, "config.toml"))
	userDir := filepath.Join(dir, "packages")
	if err := os.MkdirAll(userDir, 0o755); err != nil {
		t.Fatal(err)
	}
	override := `
name = "bat"
repo = "myfork/bat"
asset = "bat_{version}_{arch}.deb"
description = "custom build"
`
	if err := os.WriteFile(filepath.Join(userDir, "bat.toml"), []byte(override), 0o644); err != nil {
		t.Fatal(err)
	}
	custom := `
name = "mytool"
repo = "me/mytool"
`
	if err := os.WriteFile(filepath.Join(userDir, "mytool.toml"), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}

	defs, err := LoadAll()
	if err != nil {
		t.Fatal(err)
	}
	if defs["bat"].Repo != "myfork/bat" {
		t.Fatalf("user override failed: %+v", defs["bat"])
	}
	if _, ok := defs["mytool"]; !ok {
		t.Fatal("user-added definition missing")
	}
	if _, ok := defs["fd"]; !ok {
		t.Fatal("builtin definitions lost")
	}
}

func TestInvalidDefinition(t *testing.T) {
	if _, err := parseDefinition([]byte(`repo = "a/b"`), "x.toml"); err == nil {
		t.Fatal("expected error for missing name")
	}
	if _, err := parseDefinition([]byte(`name = "x"`), "x.toml"); err == nil {
		t.Fatal("expected error for missing repo")
	}
}

// TestBuiltinPatternsMatchLiveReleases hits the GitHub API for every builtin
// definition and checks its asset pattern matches a real amd64 .deb.
// Run with: GH_GET_TEST_NETWORK=1 GH_GET_TOKEN=<pat> go test ./internal/pkgdef -run Live -v
func TestBuiltinPatternsMatchLiveReleases(t *testing.T) {
	if os.Getenv("GH_GET_TEST_NETWORK") == "" {
		t.Skip("set GH_GET_TEST_NETWORK=1 to run live release checks")
	}
	defs, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	gh := github.NewClient(&http.Client{Timeout: 30 * time.Second}, os.Getenv("GH_GET_TOKEN"), t.TempDir())
	for name, def := range defs {
		t.Run(name, func(t *testing.T) {
			rel, err := gh.LatestRelease(context.Background(), def.Repo)
			if err != nil {
				t.Fatalf("latest release: %v", err)
			}
			version := strings.TrimPrefix(rel.TagName, "v")
			got := Select(rel.Assets, "amd64", def.Asset, version)
			if len(got) == 0 {
				t.Fatalf("pattern %q matched no amd64 .deb in %s; assets: %v", def.Asset, rel.TagName, assetNameList(rel.Assets))
			}
			t.Logf("%s -> %s (%d match)", name, got[0].Name, len(got))
		})
	}
}

func assetNameList(assets []github.Asset) []string {
	names := make([]string, 0, len(assets))
	for _, a := range assets {
		names = append(names, a.Name)
	}
	return names
}
