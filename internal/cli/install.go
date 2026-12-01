package cli

import (
	"bufio"
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/goritcly/gh-get/internal/config"
	"github.com/goritcly/gh-get/internal/download"
	"github.com/goritcly/gh-get/internal/dpkg"
	"github.com/goritcly/gh-get/internal/github"
	"github.com/goritcly/gh-get/internal/mirror"
	"github.com/goritcly/gh-get/internal/pkgdef"
	"github.com/goritcly/gh-get/internal/state"
	"github.com/spf13/cobra"
)

func newInstallCmd() *cobra.Command {
	var tag, assetPattern string
	cmd := &cobra.Command{
		Use:   "install <name | owner/repo | release-url>...",
		Short: "Install .deb packages from GitHub Releases",
		Example: `  gh-get install ripgrep
  gh-get install sharkdp/bat
  gh-get install cli/cli --tag v2.63.0
  gh-get install https://github.com/sharkdp/bat/releases/tag/v0.24.0
  gh-get install gohugoio/hugo --asset 'hugo_extended_{version}_linux-{arch}.deb'`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			for _, arg := range args {
				if err := installOne(cmd.Context(), cfg, arg, tag, assetPattern); err != nil {
					return fmt.Errorf("%s: %w", arg, err)
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&tag, "tag", "", "install a specific release tag instead of latest")
	cmd.Flags().StringVar(&assetPattern, "asset", "", "glob to pick the .deb asset, may contain {arch} and {version}")
	return cmd
}

func installOne(ctx context.Context, cfg *config.Config, arg, tagFlag, assetPattern string) error {
	repo, tag, patterns, err := resolveTarget(arg, assetPattern)
	if err != nil {
		return err
	}
	if tagFlag != "" {
		tag = tagFlag
	}

	gh, err := newGitHubClient(cfg)
	if err != nil {
		return err
	}
	var rel *github.Release
	if tag == "" {
		rel, err = gh.LatestRelease(ctx, repo)
	} else {
		rel, err = gh.ReleaseByTag(ctx, repo, tag)
	}
	if err != nil {
		return err
	}
	return applyRelease(ctx, cfg, repo, rel, patterns)
}

// resolveTarget maps a bare package name to its definition, or parses
// owner/repo / release URL forms.
func resolveTarget(arg, assetFlag string) (repo, tag string, patterns pkgdef.Patterns, err error) {
	if def, ok, lerr := pkgdef.Lookup(arg); lerr != nil {
		return "", "", nil, lerr
	} else if ok {
		patterns = def.Asset
		if assetFlag != "" {
			patterns = pkgdef.Patterns{assetFlag}
		}
		return def.Repo, "", patterns, nil
	}
	repo, tag, err = github.ParseTarget(arg)
	if assetFlag != "" {
		patterns = pkgdef.Patterns{assetFlag}
	}
	return repo, tag, patterns, err
}

func newGitHubClient(cfg *config.Config) (*github.Client, error) {
	hc, err := cfg.HTTPClient(30 * time.Second)
	if err != nil {
		return nil, err
	}
	return github.NewClient(hc, cfg.GitHub.Token, config.CacheDir()), nil
}

// applyRelease selects a .deb asset from the release, downloads it through
// the mirror/proxy chain, installs it with apt and records it in state.
func applyRelease(ctx context.Context, cfg *config.Config, repo string, rel *github.Release, patterns pkgdef.Patterns) error {
	arch, err := dpkg.Arch()
	if err != nil {
		return err
	}
	version := strings.TrimPrefix(rel.TagName, "v")
	cands := pkgdef.Select(rel.Assets, arch, patterns, version)
	if len(cands) == 0 {
		return fmt.Errorf("no .deb asset for %s in %s (assets: %s)", arch, rel.TagName, assetNames(rel.Assets))
	}
	asset, err := chooseAsset(cands)
	if err != nil {
		return err
	}

	if err := validateAssetURL(asset.URL); err != nil {
		return err
	}
	name := filepath.Base(asset.Name)
	if name != asset.Name || name == "." || name == ".." {
		return fmt.Errorf("unsafe asset name %q", asset.Name)
	}
	dest := filepath.Join(config.CacheDir(), name)
	if err := os.MkdirAll(config.CacheDir(), 0o755); err != nil {
		return err
	}

	dlHC, err := cfg.HTTPClient(0)
	if err != nil {
		return err
	}
	if err := download.Fetch(ctx, dlHC, mirror.URLs(cfg, asset.URL), dest, asset.Size); err != nil {
		return err
	}

	pkgName, pkgVersion, err := dpkg.Info(dest)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "==> Installing %s %s\n", pkgName, pkgVersion)
	if err := dpkg.Install(dest); err != nil {
		return fmt.Errorf("apt-get install failed: %w", err)
	}

	st, err := state.Load(config.StateDir())
	if err != nil {
		return err
	}
	st.Packages[pkgName] = state.Record{
		Name:        pkgName,
		Repo:        repo,
		Tag:         rel.TagName,
		Version:     pkgVersion,
		Asset:       asset.Name,
		InstalledAt: time.Now(),
	}
	if err := st.Save(config.StateDir()); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "==> Installed %s %s (from %s %s)\n", pkgName, pkgVersion, repo, rel.TagName)
	return nil
}

func chooseAsset(cands []github.Asset) (github.Asset, error) {
	if len(cands) == 1 {
		return cands[0], nil
	}
	fmt.Fprintln(os.Stderr, "Multiple matching .deb assets:")
	for i, a := range cands {
		fmt.Fprintf(os.Stderr, "  [%d] %s (%d bytes)\n", i+1, a.Name, a.Size)
	}
	fmt.Fprint(os.Stderr, "Select one (or re-run with --asset): ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return github.Asset{}, fmt.Errorf("no selection made: %w", err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || n < 1 || n > len(cands) {
		return github.Asset{}, fmt.Errorf("invalid selection %q", strings.TrimSpace(line))
	}
	return cands[n-1], nil
}

func validateAssetURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "https" || u.Host != "github.com" {
		return fmt.Errorf("unexpected asset URL %q: want https://github.com/...", raw)
	}
	return nil
}

func assetNames(assets []github.Asset) string {
	names := make([]string, 0, len(assets))
	for _, a := range assets {
		names = append(names, a.Name)
	}
	if len(names) == 0 {
		return "(none)"
	}
	return strings.Join(names, ", ")
}
