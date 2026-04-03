package generate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/anishbista/platctl/internal/config"
	"gopkg.in/yaml.v3"
)

// argoApp is the YAML structure for an Argo CD Application object.
type argoApp struct {
	APIVersion string       `yaml:"apiVersion"`
	Kind       string       `yaml:"kind"`
	Metadata   argoMetadata `yaml:"metadata"`
	Spec       argoSpec     `yaml:"spec"`
}

type argoMetadata struct {
	Name       string   `yaml:"name"`
	Namespace  string   `yaml:"namespace"`
	Finalizers []string `yaml:"finalizers,omitempty"`
}

type argoSpec struct {
	Project     string          `yaml:"project"`
	Source      argoSource      `yaml:"source"`
	Destination argoDest        `yaml:"destination"`
	SyncPolicy  *argoSyncPolicy `yaml:"syncPolicy,omitempty"`
}

type argoSource struct {
	RepoURL        string `yaml:"repoURL"`
	TargetRevision string `yaml:"targetRevision"`
	Path           string `yaml:"path"`
}

type argoDest struct {
	Server    string `yaml:"server"`
	Namespace string `yaml:"namespace"`
}

type argoSyncPolicy struct {
	Automated *argoSyncAutomated `yaml:"automated,omitempty"`
}

type argoSyncAutomated struct {
	Prune    bool `yaml:"prune"`
	SelfHeal bool `yaml:"selfHeal"`
}

// GenerateArgoCDApps writes:
//
//	{outDir}/argocd-application/{env}/{app-id}-app.yaml  — one Application per app per env
//	{outDir}/argocd-application/appsofapp/{env}.yaml     — App-of-Apps per env
func GenerateArgoCDApps(apps []config.ResolvedApp, argocd *config.ArgoCDConfig, opts GenerateOptions) error {
	if argocd == nil {
		return fmt.Errorf("argocd config is required (add an 'argocd:' section to platform.yaml)")
	}
	if strings.TrimSpace(argocd.RepoURL) == "" {
		return fmt.Errorf("argocd.repoURL is required")
	}

	outDir := opts.OutputDir
	if outDir == "" {
		outDir = "platform"
	}

	// Resolve defaults.
	targetRev := argocd.TargetRevision
	if targetRev == "" {
		targetRev = "HEAD"
	}
	destServer := argocd.DestinationServer
	if destServer == "" {
		destServer = "https://kubernetes.default.svc"
	}
	project := argocd.Project
	if project == "" {
		project = "default"
	}
	argoNS := argocd.Namespace
	if argoNS == "" {
		argoNS = "argocd"
	}

	var syncPolicy *argoSyncPolicy
	if argocd.SyncPolicy.Automated {
		syncPolicy = &argoSyncPolicy{
			Automated: &argoSyncAutomated{
				Prune:    argocd.SyncPolicy.Prune,
				SelfHeal: argocd.SyncPolicy.SelfHeal,
			},
		}
	}

	for _, env := range envs {
		// --- per-app Application files ---
		envDir := filepath.Join(outDir, "argocd-application", env)

		for _, app := range apps {
			// Path inside the repo pointing to the kustomization for this app+env.
			sourcePath := filepath.ToSlash(filepath.Join(outDir, app.ID, env))

			obj := argoApp{
				APIVersion: "argoproj.io/v1alpha1",
				Kind:       "Application",
				Metadata: argoMetadata{
					Name:      fmt.Sprintf("%s-%s", app.ID, env),
					Namespace: argoNS,
					Finalizers: []string{
						"resources-finalizer.argocd.argoproj.io",
					},
				},
				Spec: argoSpec{
					Project: project,
					Source: argoSource{
						RepoURL:        argocd.RepoURL,
						TargetRevision: targetRev,
						Path:           sourcePath,
					},
					Destination: argoDest{
						Server:    destServer,
						Namespace: app.Namespace,
					},
					SyncPolicy: syncPolicy,
				},
			}

			data, err := marshalArgoApp(obj)
			if err != nil {
				return fmt.Errorf("marshal argo app %q (%s): %w", app.ID, env, err)
			}

			filename := fmt.Sprintf("%s-app.yaml", app.ID)

			if err := writeOrPrint(opts, filepath.Join(envDir, filename), data); err != nil {
				return err
			}
		}

		// --- App-of-Apps watching argocd-application/{env}/ ---
		appsOfAppsDir := filepath.Join(outDir, "argocd-application", "appsofapp")
		appsOfAppsPath := filepath.ToSlash(filepath.Join(outDir, "argocd-application", env))

		appsOfApps := argoApp{
			APIVersion: "argoproj.io/v1alpha1",
			Kind:       "Application",
			Metadata: argoMetadata{
				Name:      fmt.Sprintf("platform-%s", env),
				Namespace: argoNS,
				Finalizers: []string{
					"resources-finalizer.argocd.argoproj.io",
				},
			},
			Spec: argoSpec{
				Project: project,
				Source: argoSource{
					RepoURL:        argocd.RepoURL,
					TargetRevision: targetRev,
					Path:           appsOfAppsPath,
				},
				Destination: argoDest{
					Server:    destServer,
					Namespace: argoNS,
				},
				SyncPolicy: syncPolicy,
			},
		}

		data, err := marshalArgoApp(appsOfApps)
		if err != nil {
			return fmt.Errorf("marshal app-of-apps (%s): %w", env, err)
		}

		if err := writeOrPrint(opts, filepath.Join(appsOfAppsDir, env+".yaml"), data); err != nil {
			return err
		}
	}

	return nil
}

// writeOrPrint either writes to disk or prints a dry-run preview.
func writeOrPrint(opts GenerateOptions, dest string, data []byte) error {
	if opts.DryRun {
		fmt.Printf("[dry-run] would write %s\n", dest)
		fmt.Println(string(data))
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("create directory for %q: %w", dest, err)
	}
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		return fmt.Errorf("write %q: %w", dest, err)
	}
	fmt.Printf("✓ %s\n", dest)
	return nil
}

// marshalArgoApp marshals an argoApp with a leading YAML document separator.
func marshalArgoApp(obj argoApp) ([]byte, error) {
	return yaml.Marshal(obj)
}
