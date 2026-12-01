package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("GH_GET_CONFIG", filepath.Join(t.TempDir(), "missing.toml"))
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mirror.Mode != "manual" || cfg.Mirror.Fallback != "direct" {
		t.Fatalf("unexpected defaults: %+v", cfg.Mirror)
	}
	if len(cfg.Mirror.Candidates) == 0 {
		t.Fatal("expected default mirror candidates")
	}
}

func TestLoadFileAndEnvOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	content := `
[github]
token = "file-token"

[mirror]
mode = "manual"
url = "https://ghfast.top/{url}"

[proxy]
url = "http://127.0.0.1:7890"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GH_GET_CONFIG", path)
	t.Setenv("GH_GET_TOKEN", "env-token")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.GitHub.Token != "env-token" {
		t.Fatalf("env token override failed: %q", cfg.GitHub.Token)
	}
	if cfg.Mirror.URL != "https://ghfast.top/{url}" || cfg.Proxy.URL != "http://127.0.0.1:7890" {
		t.Fatalf("file values not loaded: %+v", cfg)
	}
}

func TestSetSaveReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	t.Setenv("GH_GET_CONFIG", path)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set("mirror.url", "https://gh-proxy.com/{url}"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set("proxy.url", "socks5://127.0.0.1:1080"); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}

	reloaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Mirror.URL != "https://gh-proxy.com/{url}" || reloaded.Proxy.URL != "socks5://127.0.0.1:1080" {
		t.Fatalf("roundtrip failed: %+v", reloaded)
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{"defaults ok", func(c *Config) {}, false},
		{"bad mode", func(c *Config) { c.Mirror.Mode = "fast" }, true},
		{"url without placeholder", func(c *Config) { c.Mirror.URL = "https://ghfast.top/" }, true},
		{"bad fallback", func(c *Config) { c.Mirror.Fallback = "maybe" }, true},
		{"bad proxy scheme", func(c *Config) { c.Proxy.URL = "ftp://x" }, true},
		{"socks5 ok", func(c *Config) { c.Proxy.URL = "socks5://127.0.0.1:1080" }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Default()
			tc.mutate(cfg)
			err := cfg.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestSetUnknownKey(t *testing.T) {
	cfg := Default()
	if err := cfg.Set("mirror.nope", "x"); err == nil {
		t.Fatal("expected error for unknown key")
	}
	if _, err := cfg.Get("mirror.nope"); err == nil {
		t.Fatal("expected error for unknown key")
	}
}
