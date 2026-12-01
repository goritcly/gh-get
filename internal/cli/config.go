package cli

import (
	"fmt"

	"github.com/goritcly/gh-get/internal/config"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Show and edit configuration",
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "show",
			Short: "Print the effective configuration (token masked)",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				cfg, err := config.Load()
				if err != nil {
					return err
				}
				if t := cfg.GitHub.Token; t != "" {
					if len(t) > 4 {
						cfg.GitHub.Token = t[:4] + "****"
					} else {
						cfg.GitHub.Token = "****"
					}
				}
				data, err := toml.Marshal(cfg)
				if err != nil {
					return err
				}
				fmt.Print(string(data))
				return nil
			},
		},
		&cobra.Command{
			Use:   "path",
			Short: "Print the config file path",
			Args:  cobra.NoArgs,
			Run: func(cmd *cobra.Command, args []string) {
				fmt.Println(config.UserPath())
			},
		},
		&cobra.Command{
			Use:   "get <key>",
			Short: "Print a config value (github.token, mirror.mode, mirror.url, mirror.fallback, proxy.url)",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				cfg, err := config.Load()
				if err != nil {
					return err
				}
				v, err := cfg.Get(args[0])
				if err != nil {
					return err
				}
				fmt.Println(v)
				return nil
			},
		},
		&cobra.Command{
			Use:   "set <key> <value>",
			Short: "Set a config value and save",
			Example: `  gh-get config set mirror.url 'https://ghfast.top/{url}'
  gh-get config set proxy.url http://127.0.0.1:7890
  gh-get config set mirror.mode off`,
			Args: cobra.ExactArgs(2),
			RunE: func(cmd *cobra.Command, args []string) error {
				cfg, err := config.Load()
				if err != nil {
					return err
				}
				if err := cfg.Set(args[0], args[1]); err != nil {
					return err
				}
				if err := cfg.Save(); err != nil {
					return err
				}
				fmt.Printf("%s = %s\n", args[0], maskIfSecret(args[0], args[1]))
				return nil
			},
		},
	)
	return cmd
}

func maskIfSecret(key, value string) string {
	if key == "github.token" && value != "" {
		if len(value) > 4 {
			return value[:4] + "****"
		}
		return "****"
	}
	return value
}
