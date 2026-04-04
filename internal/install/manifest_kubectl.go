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

	globalArgs := []string{}
	if k.opts.Kubeconfig != "" {
		globalArgs = append(globalArgs, "--kubeconfig", k.opts.Kubeconfig)
	}
	if k.opts.Context != "" {
		globalArgs = append(globalArgs, "--context", k.opts.Context)
	}

	// Ensure the target namespace exists before applying the manifest.
	if app.Namespace != "" {
		nsArgs := append(globalArgs, "create", "namespace", app.Namespace, "--dry-run=client", "-o", "yaml")
		if k.opts.DryRun {
			fmt.Printf("[dry-run] kubectl %v | kubectl apply -f -\n", nsArgs)
		} else {
			nsCmd := exec.CommandContext(ctx, "kubectl", nsArgs...)
			applyNsCmd := exec.CommandContext(ctx, "kubectl", append(globalArgs, "apply", "-f", "-")...)
			pipe, err := nsCmd.StdoutPipe()
			if err != nil {
				return fmt.Errorf("create namespace pipe for %q: %w", app.ID, err)
			}
			applyNsCmd.Stdin = pipe
			var nsOut bytes.Buffer
			applyNsCmd.Stderr = &nsOut
			if err := nsCmd.Start(); err != nil {
				return fmt.Errorf("create namespace for %q: %w", app.ID, err)
			}
			if err := applyNsCmd.Start(); err != nil {
				return fmt.Errorf("apply namespace for %q: %w", app.ID, err)
			}
			_ = nsCmd.Wait()
			if err := applyNsCmd.Wait(); err != nil {
				return fmt.Errorf("apply namespace for %q: %w: %s", app.ID, err, strings.TrimSpace(nsOut.String()))
			}
		}
	}

	args := append(globalArgs, "apply", "--server-side", "--force-conflicts")
	if app.Namespace != "" {
		args = append(args, "-n", app.Namespace)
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

	globalArgs := []string{}
	if k.opts.Kubeconfig != "" {
		globalArgs = append(globalArgs, "--kubeconfig", k.opts.Kubeconfig)
	}
	if k.opts.Context != "" {
		globalArgs = append(globalArgs, "--context", k.opts.Context)
	}

	args := append(globalArgs, "delete", "--ignore-not-found")
	if app.Namespace != "" {
		args = append(args, "-n", app.Namespace)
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
