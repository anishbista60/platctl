package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/anishbista/platctl/internal/registry"
	"gopkg.in/yaml.v3"
)

type AppOverrides struct {
	Version   *string
	Method    *string
	Namespace *string
	ExtraSet  map[string]any
}

type ResolveOptions struct {
	InstallAll bool
	Selected   []string
	Overrides  AppOverrides
}

func LoadPlatformConfig(path string) (*PlatformConfig, error) {
	if path == "" {
		return nil, fmt.Errorf("config path is required")
	}

	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read platform config %q: %w", path, err)
	}

	// Accept a simple default file name if the user passes a directory by mistake.
	if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		return nil, fmt.Errorf("config path %q is a directory (expected a file)", path)
	}

	var cfg PlatformConfig
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("parse platform config %q: %w", path, err)
	}
	if cfg.Apps == nil {
		cfg.Apps = map[string]AppSpec{}
	}

	_ = filepath.Clean(path)
	return &cfg, nil
}

func ResolveApps(reg *registry.Registry, cfg *PlatformConfig, opt ResolveOptions) ([]ResolvedApp, error) {
	if reg == nil {
		return nil, fmt.Errorf("registry is required")
	}
	if cfg == nil {
		cfg = &PlatformConfig{Apps: map[string]AppSpec{}}
	}

	selected := make(map[string]struct{})
	if opt.InstallAll {
		for id, def := range reg.Apps {
			if !isEnabledByDefault(cfg, id, def.EnabledByDefault) {
				continue
			}
			selected[id] = struct{}{}
		}
	} else {
		if len(opt.Selected) == 0 {
			return nil, fmt.Errorf("no apps selected (use app args or --all)")
		}
		for _, id := range opt.Selected {
			selected[id] = struct{}{}
		}
	}

	resolved := make(map[string]ResolvedApp)

	// Resolve selected apps exactly as requested.
	for id := range selected {
		def, ok := reg.Apps[id]
		if !ok {
			return nil, fmt.Errorf("unknown app %q (not found in registry)", id)
		}

		appSpec := cfg.Apps[id]
		enabled := resolveEnabled(&appSpec, def.EnabledByDefault)
		if !enabled {
			return nil, fmt.Errorf("app %q is disabled in platform config", id)
		}

		method := def.DefaultMethod
		if appSpec.Method != nil && strings.TrimSpace(*appSpec.Method) != "" {
			method = strings.ToLower(strings.TrimSpace(*appSpec.Method))
		}
		if opt.Overrides.Method != nil && strings.TrimSpace(*opt.Overrides.Method) != "" {
			method = strings.ToLower(strings.TrimSpace(*opt.Overrides.Method))
		}

		version := def.DefaultVersion
		if appSpec.Version != nil && strings.TrimSpace(*appSpec.Version) != "" {
			version = strings.TrimSpace(*appSpec.Version)
		}
		if opt.Overrides.Version != nil && strings.TrimSpace(*opt.Overrides.Version) != "" {
			version = strings.TrimSpace(*opt.Overrides.Version)
		}

		ns := def.DefaultNamespace
		if appSpec.Namespace != nil && strings.TrimSpace(*appSpec.Namespace) != "" {
			ns = strings.TrimSpace(*appSpec.Namespace)
		}
		if opt.Overrides.Namespace != nil && strings.TrimSpace(*opt.Overrides.Namespace) != "" {
			ns = strings.TrimSpace(*opt.Overrides.Namespace)
		}

		if appSpec.CRDs != nil && method != "helm" {
			return nil, fmt.Errorf("app %q uses crds only with helm method", id)
		}

		values := map[string]any{}
		mergeValues(values, def.DefaultHelmValues)
		mergeValues(values, appSpec.Values)

		setOverrides := map[string]any{}
		if appSpec.CRDs != nil {
			setOverrides["crds.enabled"] = *appSpec.CRDs
		}
		mergeValues(setOverrides, appSpec.Set)
		mergeValues(setOverrides, opt.Overrides.ExtraSet)

		resolved[id] = ResolvedApp{
			ID:           id,
			Enabled:      true,
			Method:       method,
			Version:      version,
			Namespace:    ns,
			Values:       values,
			SetOverrides: setOverrides,

			HelmRepoURL:       "",
			HelmChart:         "",
			HelmRelease:       "",
			ManifestURL:       "",
			ManifestNamespace: "",
		}

		// Populate install source details from registry.
		if def.Helm != nil {
			release := strings.TrimSpace(def.Helm.Release)
			if release == "" {
				release = id
			}
			res := resolved[id]
			res.HelmRepoURL = def.Helm.RepoURL
			res.HelmChart = def.Helm.Chart
			res.HelmRelease = release
			resolved[id] = res
		}
		if def.Manifest != nil {
			res := resolved[id]
			res.ManifestURL = def.Manifest.URL
			if strings.TrimSpace(def.Manifest.Namespace) != "" {
				res.ManifestNamespace = strings.TrimSpace(def.Manifest.Namespace)
			}
			resolved[id] = res
		}
	}

	ids := make([]string, 0, len(resolved))
	for id := range resolved {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	plan := make([]ResolvedApp, 0, len(resolved))
	for _, id := range ids {
		plan = append(plan, resolved[id])
	}
	return plan, nil
}

func resolveEnabled(appSpec *AppSpec, enabledByDefault bool) bool {
	if appSpec != nil && appSpec.Enabled != nil {
		return *appSpec.Enabled
	}
	return enabledByDefault
}

func isEnabledByDefault(cfg *PlatformConfig, appID string, enabledByDefault bool) bool {
	appSpec, ok := cfg.Apps[appID]
	if !ok {
		return enabledByDefault
	}
	if appSpec.Enabled == nil {
		return enabledByDefault
	}
	return *appSpec.Enabled
}

func mergeValues(dst map[string]any, src map[string]any) {
	for k, v := range src {
		if nested, ok := toStringAnyMap(v); ok {
			existing, _ := toStringAnyMap(dst[k])
			if existing == nil {
				existing = map[string]any{}
			}
			mergeValues(existing, nested)
			dst[k] = existing
			continue
		}
		dst[k] = cloneValue(v)
	}
}

func toStringAnyMap(v any) (map[string]any, bool) {
	switch typed := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))
		for k, vv := range typed {
			out[k] = cloneValue(vv)
		}
		return out, true
	case map[any]any:
		out := make(map[string]any, len(typed))
		for kk, vv := range typed {
			ks, ok := kk.(string)
			if !ok {
				continue
			}
			out[ks] = cloneValue(vv)
		}
		return out, true
	default:
		return nil, false
	}
}

func cloneValue(v any) any {
	if nested, ok := toStringAnyMap(v); ok {
		return nested
	}

	switch typed := v.(type) {
	case []any:
		out := make([]any, 0, len(typed))
		for _, item := range typed {
			out = append(out, cloneValue(item))
		}
		return out
	case []string:
		out := make([]string, len(typed))
		copy(out, typed)
		return out
	case []int:
		out := make([]int, len(typed))
		copy(out, typed)
		return out
	case []bool:
		out := make([]bool, len(typed))
		copy(out, typed)
		return out
	default:
		return v
	}
}

func cloneSetOverrideMap(src map[string]any) map[string]any {
	if len(src) == 0 {
		return map[string]any{}
	}
	out := make(map[string]any, len(src))
	for k, v := range src {
		out[k] = cloneValue(v)
	}
	return out
}
