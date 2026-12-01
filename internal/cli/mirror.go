package cli

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/goritcly/gh-get/internal/config"
	"github.com/goritcly/gh-get/internal/mirror"
	"github.com/spf13/cobra"
)

const probeURL = "https://raw.githubusercontent.com/github/gitignore/main/Node.gitignore"

func newMirrorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mirror",
		Short: "Manage GitHub download mirrors (accelerators)",
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "list",
			Short: "Show mirror configuration and candidates",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				cfg, err := config.Load()
				if err != nil {
					return err
				}
				fmt.Printf("mode:     %s\n", cfg.Mirror.Mode)
				fmt.Printf("url:      %s\n", orNone(cfg.Mirror.URL))
				fmt.Printf("fallback: %s\n", cfg.Mirror.Fallback)
				fmt.Println("candidates:")
				for _, c := range cfg.Mirror.Candidates {
					fmt.Printf("  %s\n", c)
				}
				return nil
			},
		},
		newMirrorTestCmd(),
		&cobra.Command{
			Use:   "set <url|off>",
			Short: "Set the mirror template ({url} placeholder) or turn mirroring off",
			Example: `  gh-get mirror set 'https://ghfast.top/{url}'
  gh-get mirror set off`,
			Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				cfg, err := config.Load()
				if err != nil {
					return err
				}
				if args[0] == "off" {
					cfg.Mirror.Mode = "off"
				} else {
					if !strings.Contains(args[0], "{url}") {
						return fmt.Errorf("mirror template must contain {url}, e.g. https://ghfast.top/{url}")
					}
					cfg.Mirror.URL = args[0]
					cfg.Mirror.Mode = "manual"
				}
				if err := cfg.Save(); err != nil {
					return err
				}
				fmt.Printf("mirror: %s (mode %s)\n", orNone(cfg.Mirror.URL), cfg.Mirror.Mode)
				return nil
			},
		},
	)
	return cmd
}

func newMirrorTestCmd() *cobra.Command {
	var auto bool
	cmd := &cobra.Command{
		Use:   "test",
		Short: "Probe all candidate mirrors and direct connection, report latency",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			templates := []string{""}
			seen := map[string]bool{}
			for _, c := range cfg.Mirror.Candidates {
				if !seen[c] {
					templates = append(templates, c)
					seen[c] = true
				}
			}
			if u := cfg.Mirror.URL; u != "" && !seen[u] {
				templates = append(templates, u)
			}

			hc, err := cfg.HTTPClient(0)
			if err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "==> Probing %d sources (timeout 10s each)...\n", len(templates))
			results := mirror.Probe(cmd.Context(), hc, templates, probeURL, 10*time.Second)
			sort.SliceStable(results, func(i, j int) bool {
				if results[i].OK != results[j].OK {
					return results[i].OK
				}
				return results[i].Latency < results[j].Latency
			})

			w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
			fmt.Fprintln(w, "SOURCE\tLATENCY\tSTATUS")
			for _, r := range results {
				src := r.Template
				if src == "" {
					src = "(direct)"
				}
				if r.OK {
					fmt.Fprintf(w, "%s\t%s\tok\n", src, r.Latency.Round(time.Millisecond))
				} else {
					fmt.Fprintf(w, "%s\t-\tfailed: %v\n", src, r.Err)
				}
			}
			if err := w.Flush(); err != nil {
				return err
			}

			if auto {
				best := results[0]
				if !best.OK {
					return fmt.Errorf("no working source found")
				}
				if best.Template == "" {
					cfg.Mirror.Mode = "off"
					fmt.Println("==> Direct connection is fastest; mirror disabled")
				} else {
					cfg.Mirror.URL = best.Template
					cfg.Mirror.Mode = "manual"
					fmt.Printf("==> Using fastest mirror: %s\n", best.Template)
				}
				return cfg.Save()
			}
			fmt.Println("Tip: re-run with --auto to use the fastest source, or `gh-get mirror set <url>`.")
			return nil
		},
	}
	cmd.Flags().BoolVar(&auto, "auto", false, "save the fastest working source to config")
	return cmd
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}
