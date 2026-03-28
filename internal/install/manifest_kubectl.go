package install

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/anishbista/platctl/internal/config"
)

type KubectlManifestInstaller struct {
	opts InstallOptions
}

func NewKubectlManifestInstaller(opts InstallOptions) *KubectlManifestInstaller {
	return &KubectlManifestInstaller{opts: opts}
}

func (k *KubectlManifestInstaller) Install(ctx context.Context, app config.ResolvedApp) error {
	if app.ManifestURL == "" {
		return fmt.Errorf("manifest app %q missing manifest URL in registry/config", app.ID)
	}

	ns := app.ManifestNamespace
	if ns == "" {
		ns = app.Namespace
	}

	args := []string{}
	if k.opts.Kubeconfig != "" {
		args = append(args, "--kubeconfig", k.opts.Kubeconfig)
	}
	if k.opts.Context != "" {
		args = append(args, "--context", k.opts.Context)
	}
	args = append(args, "apply")
	if ns != "" {
		args = append(args, "--namespace", ns)
	}
	args = append(args, "-f", app.ManifestURL)

	if k.opts.DryRun {
		fmt.Printf("[dry-run] kubectl %v\n", args)
		return nil
	}

	cmd := exec.CommandContext(ctx, "kubectl", args...)
	if k.opts.Debug {
		fmt.Printf("[debug] running: kubectl %v\n", args)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("kubectl apply for %q: %w", app.ID, err)
		}
		return nil
	}

	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(output.String())
		if msg == "" {
			return fmt.Errorf("kubectl apply for %q: %w", app.ID, err)
		}
		return fmt.Errorf("kubectl apply for %q: %w: %s", app.ID, err, msg)
	}

	return nil
}

func (k *KubectlManifestInstaller) Uninstall(ctx context.Context, app config.ResolvedApp) error {
	if app.ManifestURL == "" {
		return fmt.Errorf("manifest app %q missing manifest URL in registry/config", app.ID)
	}

	ns := app.ManifestNamespace
	if ns == "" {
		ns = app.Namespace
	}

	args := []string{}
	if k.opts.Kubeconfig != "" {
		args = append(args, "--kubeconfig", k.opts.Kubeconfig)
	}
	if k.opts.Context != "" {
		args = append(args, "--context", k.opts.Context)
	}
	args = append(args, "delete")
	if ns != "" {
		args = append(args, "--namespace", ns)
	}
	args = append(args, "--ignore-not-found", "-f", app.ManifestURL)

	if k.opts.DryRun {
		fmt.Printf("[dry-run] kubectl %v\n", args)
		return nil
	}

	cmd := exec.CommandContext(ctx, "kubectl", args...)
	if k.opts.Debug {
		fmt.Printf("[debug] running: kubectl %v\n", args)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("kubectl delete for %q: %w", app.ID, err)
		}
		return nil
	}

	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(output.String())
		if msg == "" {
			return fmt.Errorf("kubectl delete for %q: %w", app.ID, err)
		}
		return fmt.Errorf("kubectl delete for %q: %w: %s", app.ID, err, msg)
	}

	return nil
}
