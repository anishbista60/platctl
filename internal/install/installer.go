package install

import (
	"context"

	"github.com/anishbista/platctl/internal/config"
)

type InstallOptions struct {
	Kubeconfig string
	Context    string
	DryRun     bool
	Debug      bool
}

type Installer interface {
	Install(ctx context.Context, app config.ResolvedApp) error
	Uninstall(ctx context.Context, app config.ResolvedApp) error
}
