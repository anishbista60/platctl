package main

import (
	"os"

	"github.com/spf13/cobra"
)

type rootOptions struct {
	kubeconfig string
	context    string
	dryRun     bool
	debug      bool
}

func newRootCmd() *cobra.Command {
	opts := &rootOptions{}

	cmd := &cobra.Command{
		Use:   "platctl",
		Short: "Kubernetes platform installer CLI",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// Keep placeholder for any global validations.
			return nil
		},
	}

	// Kubernetes targeting (optional; fall back to default kubeconfig resolution).
	cmd.PersistentFlags().StringVar(&opts.kubeconfig, "kubeconfig", os.Getenv("KUBECONFIG"), "Path to kubeconfig file")
	cmd.PersistentFlags().StringVar(&opts.context, "context", "", "Kubernetes context to use")
	cmd.PersistentFlags().BoolVar(&opts.dryRun, "dry-run", false, "Print actions without executing")
	cmd.PersistentFlags().BoolVar(&opts.debug, "debug", false, "Enable verbose logging")

	cmd.AddCommand(newInstallCmd(opts), newListCmd(opts), newGenerateCmd(opts))
	// Placeholders for later implementation.
	cmd.AddCommand(newUpgradeCmd(opts), newUninstallCmd(opts))

	return cmd
}

