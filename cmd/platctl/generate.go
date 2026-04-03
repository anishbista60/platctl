package main

import (
	"os"
	"strings"

	"github.com/anishbista/platctl/internal/config"
	"github.com/anishbista/platctl/internal/generate"
	"github.com/anishbista/platctl/internal/registry"
	"github.com/spf13/cobra"
)

func newGenerateCmd(opts *rootOptions) *cobra.Command {
	var (
		configPath     string
		generateAll    bool
		outputDir      string
		methodOverride string
	)

	cmd := &cobra.Command{
		Use:   "generate [app...]",
		Short: "Generate kustomization manifests for one or more apps (or --all)",
		Long: `Generate Kustomize kustomization.yaml files under platform/<app>/{dev,prod}/.

If the config file contains an argocd.repoURL, also generates Argo CD Application
manifests automatically — no extra flags required:

  platform/argocd-application/{dev,prod}/<app>-app.yaml   — one Application per app
  platform/argocd-application/appsofapp/{dev,prod}.yaml   — App-of-Apps per environment`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			reg, err := registry.LoadDefaultRegistry()
			if err != nil {
				return err
			}

			cfg := &config.PlatformConfig{Apps: map[string]config.AppSpec{}}
			if strings.TrimSpace(configPath) != "" {
				cfg, err = config.LoadPlatformConfig(configPath)
				if err != nil {
					if os.IsNotExist(err) || strings.Contains(err.Error(), "no such file") {
						cfg = &config.PlatformConfig{Apps: map[string]config.AppSpec{}}
					} else {
						return err
					}
				}
			}

			overrides := config.AppOverrides{ExtraSet: map[string]any{}}
			if strings.TrimSpace(methodOverride) != "" {
				overrides.Method = &methodOverride
			}

			plan, err := config.ResolveApps(reg, cfg, config.ResolveOptions{
				InstallAll: generateAll,
				Selected:   args,
				Overrides:  overrides,
			})
			if err != nil {
				return err
			}

			genOpts := generate.GenerateOptions{
				OutputDir: outputDir,
				DryRun:    opts.dryRun,
			}

			if err := generate.Generate(plan, genOpts); err != nil {
				return err
			}

			// Automatically generate Argo CD Application manifests when the
			// config has an argocd section with a repoURL — same command, no flags.
			if cfg.ArgoCD != nil && strings.TrimSpace(cfg.ArgoCD.RepoURL) != "" {
				if err := generate.GenerateArgoCDApps(plan, cfg.ArgoCD, genOpts); err != nil {
					return err
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&configPath, "config", "", "Path to platform config (YAML)")
	cmd.Flags().BoolVar(&generateAll, "all", false, "Generate for all enabled platform apps")
	cmd.Flags().StringVar(&outputDir, "output-dir", "platform", "Root output directory (default: platform)")
	cmd.Flags().StringVar(&methodOverride, "method", "", "Override install method: helm|manifest")

	return cmd
}
