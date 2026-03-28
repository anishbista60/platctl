package main

import (
	"context"
	"os"
	"strings"

	"github.com/anishbista/platctl/internal/config"
	"github.com/anishbista/platctl/internal/engine"
	"github.com/anishbista/platctl/internal/install"
	"github.com/anishbista/platctl/internal/registry"
	"github.com/spf13/cobra"
)

func newUninstallCmd(opts *rootOptions) *cobra.Command {
	var configPath string
	var uninstallAll bool

	cmd := &cobra.Command{
		Use:   "uninstall [app...]",
		Short: "Uninstall one app (or --all) from your Kubernetes cluster",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			reg, err := registry.LoadDefaultRegistry()
			if err != nil {
				return err
			}

			cfg := &config.PlatformConfig{Apps: map[string]config.AppSpec{}}
			if strings.TrimSpace(configPath) != "" {
				cfg, err = config.LoadPlatformConfig(configPath)
				if err != nil {
					if os.IsNotExist(err) {
						cfg = &config.PlatformConfig{Apps: map[string]config.AppSpec{}}
					} else if strings.Contains(err.Error(), "no such file") {
						cfg = &config.PlatformConfig{Apps: map[string]config.AppSpec{}}
					} else {
						return err
					}
				}
			}

			plan, err := config.ResolveApps(reg, cfg, config.ResolveOptions{
				InstallAll: uninstallAll,
				Selected:   args,
				Overrides: config.AppOverrides{
					ExtraSet: map[string]any{},
				},
			})
			if err != nil {
				return err
			}

			eng := engine.NewEngine(install.InstallOptions{
				Kubeconfig: opts.kubeconfig,
				Context:    opts.context,
				DryRun:     opts.dryRun,
				Debug:      opts.debug,
			})
			return eng.Uninstall(context.Background(), plan)
		},
	}

	cmd.Flags().StringVar(&configPath, "config", "", "Optional path to platform config (YAML)")
	cmd.Flags().BoolVar(&uninstallAll, "all", false, "Uninstall the enabled platform apps")
	return cmd
}
