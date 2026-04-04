package install

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/anishbista/platctl/internal/config"
	"gopkg.in/yaml.v3"
)

type HelmShellInstaller struct {
	opts InstallOptions
}

func NewHelmShellInstaller(opts InstallOptions) *HelmShellInstaller {
	return &HelmShellInstaller{opts: opts}
}

func (h *HelmShellInstaller) Install(ctx context.Context, app config.ResolvedApp) error {
	if app.HelmRepoURL == "" {
		return fmt.Errorf("helm app %q missing helm repoURL in registry/config", app.ID)
	}
	if app.HelmChart == "" {
		return fmt.Errorf("helm app %q missing helm chart in registry/config", app.ID)
	}
	if app.HelmRelease == "" {
		return fmt.Errorf("helm app %q missing helm release name in registry/config", app.ID)
	}

	repoAlias := strings.ReplaceAll(app.ID, "_", "-")

	env := os.Environ()
	if h.opts.Kubeconfig != "" {
		env = append(env, "KUBECONFIG="+h.opts.Kubeconfig)
	}

	chartRef := fmt.Sprintf("%s/%s", repoAlias, app.HelmChart)

	repoAdd := []string{"repo", "add", "--force-update", repoAlias, app.HelmRepoURL}
	upgrade := []string{
		"upgrade", "--install",
		app.HelmRelease,
		chartRef,
		"--namespace", app.Namespace,
		"--create-namespace",
	}

	if h.opts.Context != "" {
		upgrade = append(upgrade, "--kube-context", h.opts.Context)
	}
	if app.Version != "" {
		upgrade = append(upgrade, "--version", app.Version)
	}
	if app.SkipSchemaValidation {
		upgrade = append(upgrade, "--skip-schema-validation")
	}

	valuesPath, cleanup, err := writeHelmValuesFile(app)
	if err != nil {
		return err
	}
	defer cleanup()

	if valuesPath != "" {
		upgrade = append(upgrade, "--values", valuesPath)
	}

	keys := make([]string, 0, len(app.SetOverrides))
	for k := range app.SetOverrides {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		v := app.SetOverrides[k]
		if isNonStringLike(v) {
			upgrade = append(upgrade, "--set", fmt.Sprintf("%s=%v", k, v))
		} else {
			upgrade = append(upgrade, "--set-string", fmt.Sprintf("%s=%v", k, v))
		}
	}

	if h.opts.DryRun {
		fmt.Printf("[dry-run] helm %v\n", repoAdd)
		fmt.Printf("[dry-run] helm %v\n", upgrade)
		return nil
	}

	if err := runHelm(ctx, h.opts.Debug, env, repoAdd); err != nil {
		return fmt.Errorf("helm repo add for %q: %w", app.ID, err)
	}
	if err := runHelm(ctx, h.opts.Debug, env, upgrade); err != nil {
		return fmt.Errorf("helm upgrade --install for %q: %w", app.ID, err)
	}

	return nil
}

func (h *HelmShellInstaller) Uninstall(ctx context.Context, app config.ResolvedApp) error {
	if app.HelmRelease == "" {
		return fmt.Errorf("helm app %q missing helm release name in registry/config", app.ID)
	}

	env := os.Environ()
	if h.opts.Kubeconfig != "" {
		env = append(env, "KUBECONFIG="+h.opts.Kubeconfig)
	}

	args := []string{"uninstall", app.HelmRelease}
	if app.Namespace != "" {
		args = append(args, "--namespace", app.Namespace)
	}
	if h.opts.Context != "" {
		args = append(args, "--kube-context", h.opts.Context)
	}
	args = append(args, "--ignore-not-found")

	if h.opts.DryRun {
		fmt.Printf("[dry-run] helm %v\n", args)
		return nil
	}

	if err := runHelm(ctx, h.opts.Debug, env, args); err != nil {
		return fmt.Errorf("helm uninstall for %q: %w", app.ID, err)
	}

	return nil
}

func writeHelmValuesFile(app config.ResolvedApp) (string, func(), error) {
	if len(app.Values) == 0 {
		return "", func() {}, nil
	}

	dir, err := os.MkdirTemp("", "platctl-helm-values-")
	if err != nil {
		return "", nil, fmt.Errorf("create temp values dir for %q: %w", app.ID, err)
	}

	cleanup := func() {
		_ = os.RemoveAll(dir)
	}

	valuesPath := filepath.Join(dir, app.ID+"-values.yaml")
	data, err := yaml.Marshal(app.Values)
	if err != nil {
		cleanup()
		return "", nil, fmt.Errorf("marshal helm values for %q: %w", app.ID, err)
	}
	if err := os.WriteFile(valuesPath, data, 0o600); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("write temp values file for %q: %w", app.ID, err)
	}

	return valuesPath, cleanup, nil
}

func runHelm(ctx context.Context, debug bool, env []string, args []string) error {
	cmd := exec.CommandContext(ctx, "helm", args...)
	cmd.Env = env
	if debug {
		fmt.Printf("[debug] running: %s %v\n", cmd.Path, args)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}

	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(output.String())
		if msg == "" {
			return err
		}
		return fmt.Errorf("%w: %s", err, msg)
	}

	return nil
}

func isNonStringLike(v any) bool {
	switch v.(type) {
	case bool, int, int32, int64, uint, uint32, uint64, float32, float64:
		return true
	default:
		return false
	}
}
