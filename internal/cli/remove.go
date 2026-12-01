package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/goritcly/gh-get/internal/config"
	"github.com/goritcly/gh-get/internal/dpkg"
	"github.com/goritcly/gh-get/internal/state"
	"github.com/spf13/cobra"
)

func newRemoveCmd() *cobra.Command {
	var purge bool
	cmd := &cobra.Command{
		Use:   "remove <name>...",
		Short: "Remove packages installed via gh-get",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := state.Load(config.StateDir())
			if err != nil {
				return err
			}
			for _, name := range args {
				if _, ok := st.Packages[name]; !ok {
					return fmt.Errorf("%q was not installed via gh-get (use apt remove for other packages)", name)
				}
			}
			for _, name := range args {
				if purge {
					err = dpkg.Purge(name)
				} else {
					err = dpkg.Remove(name)
				}
				if err != nil {
					return fmt.Errorf("%s: %w", name, err)
				}
				delete(st.Packages, name)
				fmt.Fprintf(os.Stderr, "==> Removed %s\n", name)
			}
			return st.Save(config.StateDir())
		},
	}
	cmd.Flags().BoolVar(&purge, "purge", false, "also remove configuration files")
	return cmd
}

func newCleanCmd() *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "clean",
		Short: "Clear downloaded .deb cache",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := config.CacheDir()
			entries, err := os.ReadDir(dir)
			if os.IsNotExist(err) {
				fmt.Println("Cache is already empty.")
				return nil
			}
			if err != nil {
				return err
			}
			var freed int64
			var removed int
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				if strings.HasSuffix(e.Name(), ".deb") || strings.HasSuffix(e.Name(), ".part") {
					p := filepath.Join(dir, e.Name())
					if fi, err := os.Stat(p); err == nil {
						freed += fi.Size()
					}
					if err := os.Remove(p); err != nil {
						return err
					}
					removed++
				}
			}
			if all {
				apiDir := filepath.Join(dir, "api")
				if fi, err := os.Stat(apiDir); err == nil && fi.IsDir() {
					entries, _ := os.ReadDir(apiDir)
					for _, e := range entries {
						if fi, err := os.Stat(filepath.Join(apiDir, e.Name())); err == nil {
							freed += fi.Size()
						}
					}
					if err := os.RemoveAll(apiDir); err != nil {
						return err
					}
					removed += len(entries)
				}
			}
			fmt.Printf("Removed %d cached files (%.1f MB freed).\n", removed, float64(freed)/1024/1024)
			return nil
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "also clear the GitHub API response cache")
	return cmd
}
