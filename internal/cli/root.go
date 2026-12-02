package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var Version = "0.1.0-dev"

func Execute() error {
	root := &cobra.Command{
		Use:           "gh-get",
		Short:         "Install .deb packages from GitHub Releases, with mirror/proxy acceleration",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(
		newInstallCmd(),
		newListCmd(),
		newSearchCmd(),
		newShowCmd(),
		newUpdateCmd(),
		newUpgradeCmd(),
		newRemoveCmd(),
		newCleanCmd(),
		newMirrorCmd(),
		newConfigCmd(),
		newSelfRegisterCmd(),
		&cobra.Command{
			Use:   "version",
			Short: "Print version",
			Args:  cobra.NoArgs,
			Run: func(cmd *cobra.Command, args []string) {
				fmt.Println("gh-get", Version)
			},
		},
	)
	return root.Execute()
}
