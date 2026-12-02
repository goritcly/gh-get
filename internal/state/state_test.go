package state

import "testing"

func withSystemDir(t *testing.T, dir string) {
	t.Helper()
	old := systemStateDir
	systemStateDir = dir
	t.Cleanup(func() { systemStateDir = old })
}

func TestLoadMergesSystemState(t *testing.T) {
	userDir, sysDir := t.TempDir(), t.TempDir()
	withSystemDir(t, sysDir)

	if err := (&State{Packages: map[string]Record{
		"gh-get": {Name: "gh-get", Repo: "goritcly/gh-get", Version: "0.2.0"},
	}}).Save(sysDir); err != nil {
		t.Fatal(err)
	}
	if err := (&State{Packages: map[string]Record{
		"ripgrep": {Name: "ripgrep", Repo: "BurntSushi/ripgrep", Version: "14.0.0"},
	}}).Save(userDir); err != nil {
		t.Fatal(err)
	}

	st, err := Load(userDir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := st.Packages["gh-get"]; !ok {
		t.Error("system gh-get record was not merged into user state")
	}
	if _, ok := st.Packages["ripgrep"]; !ok {
		t.Error("user ripgrep record missing")
	}
}

func TestLoadUserWinsOnConflict(t *testing.T) {
	userDir, sysDir := t.TempDir(), t.TempDir()
	withSystemDir(t, sysDir)

	if err := (&State{Packages: map[string]Record{
		"gh-get": {Name: "gh-get", Version: "0.1.0"},
	}}).Save(sysDir); err != nil {
		t.Fatal(err)
	}
	if err := (&State{Packages: map[string]Record{
		"gh-get": {Name: "gh-get", Version: "0.2.0"},
	}}).Save(userDir); err != nil {
		t.Fatal(err)
	}

	st, err := Load(userDir)
	if err != nil {
		t.Fatal(err)
	}
	if got := st.Packages["gh-get"].Version; got != "0.2.0" {
		t.Errorf("user record should win on name conflict, got %q", got)
	}
}

func TestLoadWithoutSystemFile(t *testing.T) {
	userDir, sysDir := t.TempDir(), t.TempDir()
	withSystemDir(t, sysDir)

	if err := (&State{Packages: map[string]Record{
		"ripgrep": {Name: "ripgrep", Version: "14.0.0"},
	}}).Save(userDir); err != nil {
		t.Fatal(err)
	}

	st, err := Load(userDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Packages) != 1 {
		t.Errorf("expected 1 package, got %d", len(st.Packages))
	}
}

func TestLoadSystemDirItself(t *testing.T) {
	sysDir := t.TempDir()
	withSystemDir(t, sysDir)

	if err := (&State{Packages: map[string]Record{
		"gh-get": {Name: "gh-get", Version: "0.2.0"},
	}}).Save(sysDir); err != nil {
		t.Fatal(err)
	}

	st, err := Load(sysDir)
	if err != nil {
		t.Fatal(err)
	}
	if got := st.Packages["gh-get"].Version; got != "0.2.0" {
		t.Errorf("unexpected version %q", got)
	}
}