
package generate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/anishbista/platctl/internal/config"
	"gopkg.in/yaml.v3"
)

// helmKustomization is the YAML structure for a helm-based kustomization.
type helmKustomization struct {
	APIVersion string      `yaml:"apiVersion"`
	Kind       string      `yaml:"kind"`
	HelmCharts []helmChart `yaml:"helmCharts"`
}

type helmChart struct {
	Name         string         `yaml:"name"`
	Repo         string         `yaml:"repo"`
	Version      string         `yaml:"version,omitempty"`
	ReleaseName  string         `yaml:"releaseName"`
	Namespace    string         `yaml:"namespace,omitempty"`
	ValuesInline map[string]any `yaml:"valuesInline,omitempty"`
}

// manifestKustomization is the YAML structure for a manifest-based kustomization.
type manifestKustomization struct {
	APIVersion string   `yaml:"apiVersion"`
	Kind       string   `yaml:"kind"`
	Namespace  string   `yaml:"namespace,omitempty"`
	Resources  []string `yaml:"resources"`
}

var envs = []string{"dev", "prod"}

// GenerateOptions controls the generate command.
type GenerateOptions struct {
	OutputDir string
	DryRun    bool
}

// Generate writes the platform/ kustomization directory tree for the resolved apps.
func Generate(apps []config.ResolvedApp, opts GenerateOptions) error {
	outDir := opts.OutputDir
	if outDir == "" {
		outDir = "platform"
	}

	for _, app := range apps {
		for _, env := range envs {
			dir := filepath.Join(outDir, app.ID, env)

			data, err := renderKustomization(app)
			if err != nil {
				return fmt.Errorf("render kustomization for %q (%s): %w", app.ID, env, err)
			}

			if opts.DryRun {
				fmt.Printf("[dry-run] would write %s\n", filepath.Join(dir, "kustomization.yaml"))
				fmt.Println(string(data))
				continue
			}

			if err := os.MkdirAll(dir, 0o755); err != nil {
				return fmt.Errorf("create directory %q: %w", dir, err)
			}

			dest := filepath.Join(dir, "kustomization.yaml")
			if err := os.WriteFile(dest, data, 0o644); err != nil {
				return fmt.Errorf("write %q: %w", dest, err)
			}

			fmt.Printf("✓ %s\n", dest)
		}
	}

	return nil
}

func renderKustomization(app config.ResolvedApp) ([]byte, error) {
	switch strings.ToLower(app.Method) {
	case "helm":
		return renderHelm(app)
	case "manifest":
		return renderManifest(app)
	default:
		return nil, fmt.Errorf("unknown install method %q (supported: helm, manifest)", app.Method)
	}
}

func renderHelm(app config.ResolvedApp) ([]byte, error) {
	if app.HelmRepoURL == "" {
		return nil, fmt.Errorf("app %q: missing helm repoURL (registry entry has no helm.repoURL)", app.ID)
	}
	if app.HelmChart == "" {
		return nil, fmt.Errorf("app %q: missing helm chart name (registry entry has no helm.chart)", app.ID)
	}

	release := app.HelmRelease
	if release == "" {
		release = app.ID
	}

	// Build valuesInline by merging base Values with SetOverrides (dotted keys expanded).
	valuesInline := mergeInlineMaps(app.Values, expandDottedKeys(app.SetOverrides))

	k := helmKustomization{
		APIVersion: "kustomize.config.k8s.io/v1beta1",
		Kind:       "Kustomization",
		HelmCharts: []helmChart{
			{
				Name:         app.HelmChart,
				Repo:         app.HelmRepoURL,
				Version:      app.Version,
				ReleaseName:  release,
				Namespace:    app.Namespace,
				ValuesInline: valuesInline,
			},
		},
	}

	return yaml.Marshal(k)
}

func renderManifest(app config.ResolvedApp) ([]byte, error) {
	if app.ManifestURL == "" {
		return nil, fmt.Errorf("app %q: missing manifest URL (registry entry has no manifest.url)", app.ID)
	}

	ns := app.ManifestNamespace
	if ns == "" {
		ns = app.Namespace
	}

	k := manifestKustomization{
		APIVersion: "kustomize.config.k8s.io/v1beta1",
		Kind:       "Kustomization",
		Namespace:  ns,
		Resources:  []string{app.ManifestURL},
	}

	return yaml.Marshal(k)
}

// expandDottedKeys converts flat dotted-key notation into a nested map.
// e.g. {"crds.enabled": true} becomes {"crds": {"enabled": true}}.
func expandDottedKeys(src map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range src {
		expandDottedKey(out, k, v)
	}
	return out
}

func expandDottedKey(dst map[string]any, key string, value any) {
	idx := strings.Index(key, ".")
	if idx == -1 {
		dst[key] = value
		return
	}
	head, tail := key[:idx], key[idx+1:]
	child, ok := dst[head].(map[string]any)
	if !ok {
		child = map[string]any{}
	}
	expandDottedKey(child, tail, value)
	dst[head] = child
}

// mergeInlineMaps deep-merges src into a copy of base. src takes precedence.
// Returns nil when the merged result is empty.
func mergeInlineMaps(base, src map[string]any) map[string]any {
	if len(base) == 0 && len(src) == 0 {
		return nil
	}
	out := make(map[string]any, len(base)+len(src))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range src {
		if srcMap, ok := v.(map[string]any); ok {
			if dstMap, ok := out[k].(map[string]any); ok {
				out[k] = mergeInlineMaps(dstMap, srcMap)
				continue
			}
		}
		out[k] = v
	}
	return out
}
