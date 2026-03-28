package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/anishbista/platctl/internal/config"
	"github.com/anishbista/platctl/internal/registry"
	"github.com/spf13/cobra"
)

func newListCmd(_ *rootOptions) *cobra.Command {
	var configPath string
	var onlyEnabled bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List platform apps and their resolved configuration",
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
					} else {
						if strings.Contains(err.Error(), "no such file") {
							cfg = &config.PlatformConfig{Apps: map[string]config.AppSpec{}}
						} else {
							return err
						}
					}
				}
			}
			if cfg.Apps == nil {
				cfg.Apps = map[string]config.AppSpec{}
			}

			fmt.Printf("%-28s %-8s %-10s %-12s %s\n", "APP", "ENABLED", "METHOD", "VERSION", "NAMESPACE")

			ids := make([]string, 0, len(reg.Apps))
			for id := range reg.Apps {
				ids = append(ids, id)
			}
			sort.Strings(ids)

			for _, id := range ids {
				def := reg.Apps[id]
				appSpec := cfg.Apps[id]
				enabled := def.EnabledByDefault
				if appSpec.Enabled != nil {
					enabled = *appSpec.Enabled
				}
				if onlyEnabled && !enabled {
					continue
				}

				method := def.DefaultMethod
				if appSpec.Method != nil && strings.TrimSpace(*appSpec.Method) != "" {
					method = strings.ToLower(strings.TrimSpace(*appSpec.Method))
				}
				version := def.DefaultVersion
				if appSpec.Version != nil && strings.TrimSpace(*appSpec.Version) != "" {
					version = strings.TrimSpace(*appSpec.Version)
				}
				ns := def.DefaultNamespace
				if appSpec.Namespace != nil && strings.TrimSpace(*appSpec.Namespace) != "" {
					ns = strings.TrimSpace(*appSpec.Namespace)
				}

				fmt.Printf("%-28s %-8v %-10s %-12s %s\n", id, enabled, method, version, ns)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&configPath, "config", "", "Optional path to platform config (YAML)")
	cmd.Flags().BoolVar(&onlyEnabled, "enabled-only", false, "Show only enabled apps")
	return cmd
}
