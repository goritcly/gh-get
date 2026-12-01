package cli

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/goritcly/gh-get/internal/config"
	"github.com/goritcly/gh-get/internal/dpkg"
	"github.com/goritcly/gh-get/internal/github"
	"github.com/goritcly/gh-get/internal/pkgdef"
	"github.com/goritcly/gh-get/internal/state"
	"github.com/spf13/cobra"
)

func newUpdateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "Check GitHub Releases for newer versions of installed packages",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			st, err := state.Load(config.StateDir())
			if err != nil {
				return err
			}
			if len(st.Packages) == 0 {
				fmt.Println("No packages installed via gh-get yet.")
				return nil
			}
			gh, err := newGitHubClient(cfg)
			if err != nil {
				return err
			}
			names := sortedRecordNames(st)
			w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
			fmt.Fprintln(w, "PACKAGE\tINSTALLED\tLATEST\tSTATUS")
			for _, n := range names {
				rec := st.Packages[n]
				rel, rerr := gh.LatestRelease(cmd.Context(), rec.Repo)
				if rerr != nil {
					fmt.Fprintf(w, "%s\t-\t-\tcheck failed: %v\n", n, rerr)
					continue
				}
				installed, ok := dpkg.InstalledVersion(n)
				if !ok {
					fmt.Fprintf(w, "%s\t-\t%s\tnot installed\n", n, rel.TagName)
					continue
				}
				latest := strings.TrimPrefix(rel.TagName, "v")
				cmp, cerr := dpkg.CompareVersions(installed, latest)
				if cerr != nil {
					return cerr
				}
				status := "up to date"
				if cmp < 0 {
					status = "update available"
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", n, installed, rel.TagName, status)
			}
			return w.Flush()
		},
	}
}

func newUpgradeCmd() *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "upgrade [name...]",
		Short: "Upgrade packages installed via gh-get (all, or the named ones)",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			st, err := state.Load(config.StateDir())
			if err != nil {
				return err
			}
			if len(st.Packages) == 0 {
				fmt.Println("No packages installed via gh-get yet.")
				return nil
			}
			names := sortedRecordNames(st)
			if len(args) > 0 {
				names = nil
				for _, a := range args {
					if _, ok := st.Packages[a]; !ok {
						return fmt.Errorf("%q was not installed via gh-get (see `gh-get list --installed`)", a)
					}
					names = append(names, a)
				}
			}
			defs, err := pkgdef.LoadAll()
			if err != nil {
				return err
			}
			gh, err := newGitHubClient(cfg)
			if err != nil {
				return err
			}
			for _, n := range names {
				rec := st.Packages[n]
				if err := upgradeOne(cmd.Context(), cfg, gh, defs, rec, dryRun); err != nil {
					return fmt.Errorf("%s: %w", n, err)
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "only show what would be upgraded")
	return cmd
}

func upgradeOne(ctx context.Context, cfg *config.Config, gh *github.Client, defs map[string]pkgdef.Definition, rec state.Record, dryRun bool) error {
	rel, err := gh.LatestRelease(ctx, rec.Repo)
	if err != nil {
		return err
	}
	installed, ok := dpkg.InstalledVersion(rec.Name)
	if !ok {
		fmt.Fprintf(os.Stderr, "==> %s: not installed on this system, skipping\n", rec.Name)
		return nil
	}
	latest := strings.TrimPrefix(rel.TagName, "v")
	cmp, err := dpkg.CompareVersions(installed, latest)
	if err != nil {
		return err
	}
	if cmp >= 0 {
		fmt.Fprintf(os.Stderr, "==> %s %s is up to date\n", rec.Name, installed)
		return nil
	}
	if dryRun {
		fmt.Printf("would upgrade %s: %s -> %s (%s)\n", rec.Name, installed, latest, rel.TagName)
		return nil
	}

	var patterns pkgdef.Patterns
	if def, ok := defs[rec.Name]; ok {
		patterns = def.Asset
	}
	if len(patterns) == 0 {
		tagVer := strings.TrimPrefix(rec.Tag, "v")
		if strings.Contains(rec.Asset, tagVer) {
			patterns = pkgdef.Patterns{strings.ReplaceAll(rec.Asset, tagVer, "{version}")}
		}
	}
	fmt.Fprintf(os.Stderr, "==> Upgrading %s: %s -> %s\n", rec.Name, installed, latest)
	return applyRelease(ctx, cfg, rec.Repo, rel, patterns)
}

func sortedRecordNames(st *state.State) []string {
	names := make([]string, 0, len(st.Packages))
	for n := range st.Packages {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
