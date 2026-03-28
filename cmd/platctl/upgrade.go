package main

import "github.com/spf13/cobra"

func newUpgradeCmd(_ *rootOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "upgrade [app...]",
		Short: "Upgrade one app (dependency ordering will apply)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
}

