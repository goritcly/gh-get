package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	hc       *http.Client
	token    string
	cacheDir string
}

func NewClient(hc *http.Client, token, cacheDir string) *Client {
	return &Client{hc: hc, token: token, cacheDir: cacheDir}
}

type Release struct {
	TagName string  `json:"tag_name"`
	Assets  []Asset `json:"assets"`
}

type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

func (c *Client) LatestRelease(ctx context.Context, repo string) (*Release, error) {
	return c.release(ctx, "/repos/"+repo+"/releases/latest")
}

func (c *Client) ReleaseByTag(ctx context.Context, repo, tag string) (*Release, error) {
	return c.release(ctx, "/repos/"+repo+"/releases/tags/"+url.PathEscape(tag))
}

func (c *Client) release(ctx context.Context, path string) (*Release, error) {
	body, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var rel Release
	if err := json.Unmarshal(body, &rel); err != nil {
		return nil, fmt.Errorf("decode release: %w", err)
	}
	return &rel, nil
}

type cacheEntry struct {
	ETag string          `json:"etag"`
	Body json.RawMessage `json:"body"`
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	cacheFile := filepath.Join(c.cacheDir, "api", strings.NewReplacer("/", "_").Replace(path)+".json")
	var cached *cacheEntry
	if data, err := os.ReadFile(cacheFile); err == nil {
		var ce cacheEntry
		if json.Unmarshal(data, &ce) == nil && ce.ETag != "" {
			cached = &ce
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com"+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if cached != nil {
		req.Header.Set("If-None-Match", cached.ETag)
	}

	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNotModified:
		return cached.Body, nil
	case http.StatusOK:
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		if etag := resp.Header.Get("ETag"); etag != "" {
			if err := os.MkdirAll(filepath.Dir(cacheFile), 0o755); err == nil {
				data, _ := json.Marshal(cacheEntry{ETag: etag, Body: body})
				_ = os.WriteFile(cacheFile, data, 0o644)
			}
		}
		return body, nil
	case http.StatusNotFound:
		return nil, fmt.Errorf("%s: not found (check repo name, tag, or whether the repo has releases)", path)
	case http.StatusForbidden, http.StatusTooManyRequests:
		if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			msg := "GitHub API rate limit exceeded"
			if reset := resp.Header.Get("X-RateLimit-Reset"); reset != "" {
				if sec, err := strconv.ParseInt(reset, 10, 64); err == nil {
					msg += ", resets at " + time.Unix(sec, 0).Format("15:04:05")
				}
			}
			return nil, fmt.Errorf("%s; set a token via `gh-get config set github.token <PAT>` to raise the limit", msg)
		}
		return nil, fmt.Errorf("%s: %s", path, resp.Status)
	default:
		return nil, fmt.Errorf("%s: %s", path, resp.Status)
	}
}

var repoRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// ParseTarget accepts "owner/repo" or a github.com URL (optionally /releases/tag/<tag>).
func ParseTarget(arg string) (repo, tag string, err error) {
	arg = strings.TrimSpace(arg)
	if strings.HasPrefix(arg, "https://") || strings.HasPrefix(arg, "http://") {
		u, perr := url.Parse(arg)
		if perr != nil {
			return "", "", perr
		}
		if u.Host != "github.com" && u.Host != "www.github.com" {
			return "", "", fmt.Errorf("only github.com URLs are supported, got %q", u.Host)
		}
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
			return "", "", fmt.Errorf("cannot parse owner/repo from URL %q", arg)
		}
		repo = parts[0] + "/" + parts[1]
		if len(parts) >= 5 && parts[2] == "releases" && parts[3] == "tag" {
			tag = parts[4]
		}
		return repo, tag, nil
	}
	if repoRe.MatchString(arg) {
		return arg, "", nil
	}
	return "", "", fmt.Errorf("unrecognized target %q: use owner/repo, a github.com release URL, or a known package name", arg)
}
