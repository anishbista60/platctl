package engine

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/anishbista/platctl/internal/config"
	"github.com/anishbista/platctl/internal/install"
)

type Engine struct {
	helmInstaller     install.Installer
	manifestInstaller install.Installer
}

func NewEngine(opts install.InstallOptions) *Engine {
	return &Engine{
		helmInstaller:     install.NewHelmShellInstaller(opts),
		manifestInstaller: install.NewKubectlManifestInstaller(opts),
	}
}

func (e *Engine) Install(ctx context.Context, apps []config.ResolvedApp) error {
	if len(apps) == 0 {
		return nil
	}

	order := sortedApps(apps)

	for _, app := range order {
		switch strings.ToLower(app.Method) {
		case "helm":
			if err := e.helmInstaller.Install(ctx, app); err != nil {
				return err
			}
		case "manifest":
			if err := e.manifestInstaller.Install(ctx, app); err != nil {
				return err
			}
		default:
			return fmt.Errorf("app %q has unknown method %q (expected helm|manifest)", app.ID, app.Method)
		}

		fmt.Printf("✓ %s\n", app.ID)
	}

	return nil
}

func (e *Engine) Uninstall(ctx context.Context, apps []config.ResolvedApp) error {
	if len(apps) == 0 {
		return nil
	}

	order := sortedAppsDescending(apps)

	for _, app := range order {
		switch strings.ToLower(app.Method) {
		case "helm":
			if err := e.helmInstaller.Uninstall(ctx, app); err != nil {
				return err
			}
		case "manifest":
			if err := e.manifestInstaller.Uninstall(ctx, app); err != nil {
				return err
			}
		default:
			return fmt.Errorf("app %q has unknown method %q (expected helm|manifest)", app.ID, app.Method)
		}

		fmt.Printf("✓ %s\n", app.ID)
	}

	return nil
}

func sortedApps(apps []config.ResolvedApp) []config.ResolvedApp {
	order := append([]config.ResolvedApp(nil), apps...)
	sort.Slice(order, func(i, j int) bool {
		return order[i].ID < order[j].ID
	})
	return order
}

func sortedAppsDescending(apps []config.ResolvedApp) []config.ResolvedApp {
	order := sortedApps(apps)
	for i, j := 0, len(order)-1; i < j; i, j = i+1, j-1 {
		order[i], order[j] = order[j], order[i]
	}
	return order
}
