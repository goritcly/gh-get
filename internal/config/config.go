package config

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	GitHub GitHubConfig `toml:"github"`
	Mirror MirrorConfig `toml:"mirror"`
	Proxy  ProxyConfig  `toml:"proxy"`
}

type GitHubConfig struct {
	Token string `toml:"token"`
}

type MirrorConfig struct {
	Mode       string   `toml:"mode"`
	URL        string   `toml:"url"`
	Candidates []string `toml:"candidates"`
	Fallback   string   `toml:"fallback"`
}

type ProxyConfig struct {
	URL string `toml:"url"`
}

func Default() *Config {
	return &Config{
		Mirror: MirrorConfig{
			Mode:     "manual",
			Fallback: "direct",
			Candidates: []string{
				"https://ghfast.top/{url}",
				"https://gh-proxy.com/{url}",
				"https://mirror.ghproxy.com/{url}",
			},
		},
	}
}

func UserPath() string {
	if p := os.Getenv("GH_GET_CONFIG"); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".config", "gh-get", "config.toml")
	}
	return filepath.Join(home, ".config", "gh-get", "config.toml")
}

func Load() (*Config, error) {
	cfg := Default()
	path := UserPath()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		data, err = os.ReadFile("/etc/gh-get/config.toml")
	}
	if err == nil {
		if uerr := toml.Unmarshal(data, cfg); uerr != nil {
			return nil, fmt.Errorf("parse config %s: %w", path, uerr)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	if v := os.Getenv("GH_GET_TOKEN"); v != "" {
		cfg.GitHub.Token = v
	}
	if v := os.Getenv("GH_GET_MIRROR_URL"); v != "" {
		cfg.Mirror.URL = v
		cfg.Mirror.Mode = "manual"
	}
	if v := os.Getenv("GH_GET_PROXY_URL"); v != "" {
		cfg.Proxy.URL = v
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	switch c.Mirror.Mode {
	case "off", "manual", "auto":
	default:
		return fmt.Errorf("mirror.mode must be off, manual or auto, got %q", c.Mirror.Mode)
	}
	if c.Mirror.URL != "" && !strings.Contains(c.Mirror.URL, "{url}") {
		return fmt.Errorf("mirror.url must contain the {url} placeholder, got %q", c.Mirror.URL)
	}
	switch c.Mirror.Fallback {
	case "direct", "none":
	default:
		return fmt.Errorf("mirror.fallback must be direct or none, got %q", c.Mirror.Fallback)
	}
	if c.Proxy.URL != "" {
		u, err := url.Parse(c.Proxy.URL)
		if err != nil {
			return fmt.Errorf("proxy.url: %w", err)
		}
		switch u.Scheme {
		case "http", "https", "socks5", "socks5h":
		default:
			return fmt.Errorf("proxy.url scheme must be http, https or socks5, got %q", u.Scheme)
		}
	}
	return nil
}

func (c *Config) Save() error {
	path := UserPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := toml.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

var settableKeys = []string{"github.token", "mirror.mode", "mirror.url", "mirror.fallback", "proxy.url"}

func (c *Config) Set(key, value string) error {
	switch key {
	case "github.token":
		c.GitHub.Token = value
	case "mirror.mode":
		c.Mirror.Mode = value
	case "mirror.url":
		c.Mirror.URL = value
	case "mirror.fallback":
		c.Mirror.Fallback = value
	case "proxy.url":
		c.Proxy.URL = value
	default:
		return fmt.Errorf("unknown key %q (settable: %s)", key, strings.Join(settableKeys, ", "))
	}
	return c.Validate()
}

func (c *Config) Get(key string) (string, error) {
	switch key {
	case "github.token":
		return c.GitHub.Token, nil
	case "mirror.mode":
		return c.Mirror.Mode, nil
	case "mirror.url":
		return c.Mirror.URL, nil
	case "mirror.fallback":
		return c.Mirror.Fallback, nil
	case "proxy.url":
		return c.Proxy.URL, nil
	default:
		return "", fmt.Errorf("unknown key %q (settable: %s)", key, strings.Join(settableKeys, ", "))
	}
}

func IsRoot() bool {
	return runtime.GOOS != "windows" && os.Geteuid() == 0
}

func CacheDir() string {
	if IsRoot() {
		return "/var/cache/gh-get"
	}
	if x := os.Getenv("XDG_CACHE_HOME"); x != "" {
		return filepath.Join(x, "gh-get")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "gh-get")
}

func StateDir() string {
	if IsRoot() {
		return "/var/lib/gh-get"
	}
	if x := os.Getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "gh-get")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "gh-get")
}

func (c *Config) HTTPClient(timeout time.Duration) (*http.Client, error) {
	tr := &http.Transport{}
	if c.Proxy.URL != "" {
		u, err := url.Parse(c.Proxy.URL)
		if err != nil {
			return nil, fmt.Errorf("proxy.url: %w", err)
		}
		tr.Proxy = http.ProxyURL(u)
	}
	return &http.Client{Timeout: timeout, Transport: tr}, nil
}
