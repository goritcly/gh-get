package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/goritcly/gh-get/internal/config"
	"github.com/goritcly/gh-get/internal/dpkg"
	"github.com/goritcly/gh-get/internal/state"
	"github.com/spf13/cobra"
)

const selfRepo = "goritcly/gh-get"

// newSelfRegisterCmd records gh-get itself in state so update/upgrade manage it.
// Invoked by the deb postinst (as root) on any deb install path.
func newSelfRegisterCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "self-register",
		Short:  "Record gh-get itself in state so update/upgrade can manage it",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			arch, err := dpkg.Arch()
			if err != nil {
				return err
			}
			dir := config.StateDir()
			st, err := state.Load(dir)
			if err != nil {
				return err
			}
			st.Packages["gh-get"] = state.Record{
				Name:        "gh-get",
				Repo:        selfRepo,
				Tag:         "v" + Version,
				Version:     Version,
				Asset:       fmt.Sprintf("gh-get_%s_%s.deb", Version, arch),
				InstalledAt: time.Now(),
			}
			if err := st.Save(dir); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "==> Registered gh-get %s\n", Version)
			return nil
		},
	}
}