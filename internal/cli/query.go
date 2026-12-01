package cli

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/goritcly/gh-get/internal/config"
	"github.com/goritcly/gh-get/internal/dpkg"
	"github.com/goritcly/gh-get/internal/mirror"
	"github.com/goritcly/gh-get/internal/pkgdef"
	"github.com/goritcly/gh-get/internal/state"
	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	var installedOnly, raw bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List available packages and whether they are installed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if installedOnly {
				st, err := state.Load(config.StateDir())
				if err != nil {
					return err
				}
				names := make([]string, 0, len(st.Packages))
				for n := range st.Packages {
					names = append(names, n)
				}
				sort.Strings(names)
				w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
				fmt.Fprintln(w, "PACKAGE\tVERSION\tREPO\tTAG")
				for _, n := range names {
					r := st.Packages[n]
					fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", r.Name, r.Version, r.Repo, r.Tag)
				}
				return w.Flush()
			}

			defs, err := pkgdef.LoadAll()
			if err != nil {
				return err
			}
			names := make([]string, 0, len(defs))
			for n := range defs {
				names = append(names, n)
			}
			sort.Strings(names)

			if raw {
				for _, n := range names {
					fmt.Println(n)
				}
				return nil
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
			fmt.Fprintln(w, "PACKAGE\tREPO\tINSTALLED\tDESCRIPTION")
			for _, n := range names {
				d := defs[n]
				installed := "-"
				if v, ok := dpkg.InstalledVersion(n); ok {
					installed = v
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", d.Name, d.Repo, installed, d.Description)
			}
			return w.Flush()
		},
	}
	cmd.Flags().BoolVar(&installedOnly, "installed", false, "only list packages installed via gh-get")
	cmd.Flags().BoolVar(&raw, "raw", false, "print package names only")
	return cmd
}

func newSearchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search <keyword>",
		Short: "Search packages by name, repo or description",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			defs, err := pkgdef.LoadAll()
			if err != nil {
				return err
			}
			kw := strings.ToLower(args[0])
			names := make([]string, 0, len(defs))
			for n := range defs {
				names = append(names, n)
			}
			sort.Strings(names)
			found := 0
			for _, n := range names {
				d := defs[n]
				if strings.Contains(strings.ToLower(d.Name), kw) ||
					strings.Contains(strings.ToLower(d.Repo), kw) ||
					strings.Contains(strings.ToLower(d.Description), kw) {
					fmt.Printf("%s (%s) - %s\n", d.Name, d.Repo, d.Description)
					found++
				}
			}
			if found == 0 {
				fmt.Println("No matches. You can still install any repo directly: gh-get install owner/repo")
			}
			return nil
		},
	}
}

func newShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <name>",
		Short: "Show package source, installed version and latest release",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			def, hasDef, err := pkgdef.Lookup(name)
			if err != nil {
				return err
			}
			st, err := state.Load(config.StateDir())
			if err != nil {
				return err
			}
			rec, hasRec := st.Packages[name]
			if !hasDef && !hasRec {
				return fmt.Errorf("unknown package %q (not a builtin definition and not installed via gh-get)", name)
			}

			repo, desc := def.Repo, def.Description
			patterns := def.Asset
			if !hasDef {
				repo, desc = rec.Repo, "(installed via owner/repo)"
				patterns = pkgdef.Patterns{rec.Asset}
			}
			fmt.Printf("Package:     %s\n", name)
			fmt.Printf("Repo:        https://github.com/%s\n", repo)
			if desc != "" {
				fmt.Printf("Description: %s\n", desc)
			}
			if len(patterns) > 0 {
				fmt.Printf("Asset:       %s\n", strings.Join(patterns, ", "))
			}
			if v, ok := dpkg.InstalledVersion(name); ok {
				fmt.Printf("Installed:   %s\n", v)
			} else {
				fmt.Printf("Installed:   no\n")
			}

			gh, err := newGitHubClient(cfg)
			if err != nil {
				return err
			}
			rel, err := gh.LatestRelease(cmd.Context(), repo)
			if err != nil {
				return err
			}
			fmt.Printf("Latest:      %s\n", rel.TagName)
			arch, err := dpkg.Arch()
			if err != nil {
				return err
			}
			cands := pkgdef.Select(rel.Assets, arch, patterns, strings.TrimPrefix(rel.TagName, "v"))
			if len(cands) == 1 {
				fmt.Printf("Download:    %s\n", mirror.URLs(cfg, cands[0].URL)[0])
			}
			return nil
		},
	}
}
