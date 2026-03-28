package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/anishbista/platctl/internal/config"
	"github.com/anishbista/platctl/internal/engine"
	"github.com/anishbista/platctl/internal/install"
	"github.com/anishbista/platctl/internal/registry"
	"github.com/spf13/cobra"
)

func newInstallCmd(opts *rootOptions) *cobra.Command {
	var (
		configPath        string
		installAll        bool
		versionOverride   string
		methodOverride    string
		namespaceOverride string
		setFlags          []string
	)

	cmd := &cobra.Command{
		Use:   "install [app...]",
		Short: "Install one app (or --all) into your Kubernetes cluster",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			reg, err := registry.LoadDefaultRegistry()
			if err != nil {
				return err
			}

			var cfg *config.PlatformConfig
			if configPath != "" {
				cfg, err = config.LoadPlatformConfig(configPath)
				if err != nil {
					if os.IsNotExist(err) {
						cfg = &config.PlatformConfig{Apps: map[string]config.AppSpec{}}
					} else {
						// config.LoadPlatformConfig wraps the error, so we fall back to a substring check.
						if strings.Contains(err.Error(), "no such file") {
							cfg = &config.PlatformConfig{Apps: map[string]config.AppSpec{}}
						} else {
							return err
						}
					}
				}
			} else {
				cfg = &config.PlatformConfig{Apps: map[string]config.AppSpec{}}
			}

			overrides := config.AppOverrides{
				ExtraSet: map[string]any{},
			}

			// Allow env vars to override flags when flags are omitted.
			if versionOverride == "" {
				versionOverride = os.Getenv("PLATCTL_VERSION")
			}
			if methodOverride == "" {
				methodOverride = os.Getenv("PLATCTL_METHOD")
			}
			if namespaceOverride == "" {
				namespaceOverride = os.Getenv("PLATCTL_NAMESPACE")
			}

			if strings.TrimSpace(versionOverride) != "" {
				overrides.Version = &versionOverride
			}
			if strings.TrimSpace(methodOverride) != "" {
				overrides.Method = &methodOverride
			}
			if strings.TrimSpace(namespaceOverride) != "" {
				overrides.Namespace = &namespaceOverride
			}

			for _, s := range setFlags {
				kv := strings.SplitN(s, "=", 2)
				if len(kv) != 2 {
					return fmt.Errorf("--set expects key=value, got %q", s)
				}
				key := strings.TrimSpace(kv[0])
				val := strings.TrimSpace(kv[1])
				if key == "" {
					return fmt.Errorf("--set expects non-empty key: %q", s)
				}
				overrides.ExtraSet[key] = parseSetValue(val)
			}

			resolveOpt := config.ResolveOptions{
				InstallAll: installAll,
				Selected:   args,
				Overrides:  overrides,
			}

			plan, err := config.ResolveApps(reg, cfg, resolveOpt)
			if err != nil {
				return err
			}

			installOpts := install.InstallOptions{
				Kubeconfig: opts.kubeconfig,
				Context:    opts.context,
				DryRun:     opts.dryRun,
				Debug:      opts.debug,
			}

			eng := engine.NewEngine(installOpts)
			return eng.Install(context.Background(), plan)
		},
	}

	cmd.Flags().StringVar(&configPath, "config", "", "Optional path to platform config (YAML)")
	cmd.Flags().BoolVar(&installAll, "all", false, "Install the enabled platform apps (including dependencies)")
	cmd.Flags().StringVar(&versionOverride, "version", "", "Override app version (applies to selected apps)")
	cmd.Flags().StringVar(&methodOverride, "method", "", "Override install method: helm|manifest (applies to selected apps)")
	cmd.Flags().StringVar(&namespaceOverride, "namespace", "", "Override target namespace (applies to selected apps)")
	cmd.Flags().StringArrayVar(&setFlags, "set", nil, "Helm-style key=value overrides (repeatable)")

	return cmd
}

func parseSetValue(raw string) any {
	switch strings.ToLower(raw) {
	case "true":
		return true
	case "false":
		return false
	case "null":
		return nil
	}

	if i, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return i
	}
	if u, err := strconv.ParseUint(raw, 10, 64); err == nil {
		return u
	}
	if f, err := strconv.ParseFloat(raw, 64); err == nil {
		return f
	}

	return raw
}
