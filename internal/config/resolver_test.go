package config

import (
	"testing"

	"github.com/anishbista/platctl/internal/registry"
)

func TestResolveApps_AppliesCLIOverridesToSelectedApps(t *testing.T) {
	reg, err := registry.LoadDefaultRegistry()
	if err != nil {
		t.Fatalf("LoadDefaultRegistry() error = %v", err)
	}

	cfg := &PlatformConfig{
		Apps: map[string]AppSpec{
			"cert-manager": {Enabled: boolPtr(true)},
			"argocd":       {Enabled: boolPtr(true)},
		},
	}

	apps, err := ResolveApps(reg, cfg, ResolveOptions{
		Selected: []string{"argocd"},
		Overrides: AppOverrides{
			Method: strPtr("manifest"),
		},
	})
	if err != nil {
		t.Fatalf("ResolveApps() error = %v", err)
	}
	if len(apps) != 1 {
		t.Fatalf("ResolveApps() app count = %d, want 1", len(apps))
	}

	if got := apps[0].ID; got != "argocd" {
		t.Fatalf("resolved app = %q, want argocd", got)
	}
	if got := apps[0].Method; got != "manifest" {
		t.Fatalf("argocd method = %q, want manifest", got)
	}
}

func TestResolveApps_MergesNestedHelmValues(t *testing.T) {
	reg := &registry.Registry{
		Apps: map[string]registry.AppDefinition{
			"argocd": {
				EnabledByDefault: true,
				DefaultMethod:    "helm",
				DefaultNamespace: "argocd",
				DefaultHelmValues: map[string]any{
					"server": map[string]any{
						"insecure": false,
					},
					"configs": map[string]any{
						"cm": map[string]any{
							"accounts.admin": "apiKey",
						},
					},
				},
			},
		},
	}

	cfg := &PlatformConfig{
		Apps: map[string]AppSpec{
			"argocd": {
				Values: map[string]any{
					"server": map[string]any{
						"insecure": true,
					},
					"configs": map[string]any{
						"params": map[string]any{
							"server.insecure": "true",
						},
					},
					"extraObjects": []any{
						map[string]any{"kind": "ConfigMap"},
					},
				},
			},
		},
	}

	apps, err := ResolveApps(reg, cfg, ResolveOptions{
		Selected: []string{"argocd"},
	})
	if err != nil {
		t.Fatalf("ResolveApps() error = %v", err)
	}
	if len(apps) != 1 {
		t.Fatalf("ResolveApps() app count = %d, want 1", len(apps))
	}

	values := apps[0].Values
	server := values["server"].(map[string]any)
	if got := server["insecure"]; got != true {
		t.Fatalf("server.insecure = %#v, want true", got)
	}

	configs := values["configs"].(map[string]any)
	cm := configs["cm"].(map[string]any)
	if got := cm["accounts.admin"]; got != "apiKey" {
		t.Fatalf("configs.cm.accounts.admin = %#v, want apiKey", got)
	}
	params := configs["params"].(map[string]any)
	if got := params["server.insecure"]; got != "true" {
		t.Fatalf("configs.params.server.insecure = %#v, want true", got)
	}

	extraObjects := values["extraObjects"].([]any)
	if len(extraObjects) != 1 {
		t.Fatalf("extraObjects length = %d, want 1", len(extraObjects))
	}
}

func TestResolveApps_MergesConfigAndCLISetOverrides(t *testing.T) {
	reg := &registry.Registry{
		Apps: map[string]registry.AppDefinition{
			"cert-manager": {
				EnabledByDefault: true,
				DefaultMethod:    "helm",
				DefaultNamespace: "cert-manager",
			},
		},
	}

	cfg := &PlatformConfig{
		Apps: map[string]AppSpec{
			"cert-manager": {
				Set: map[string]any{
					"crds.enabled": true,
					"replicaCount": 1,
				},
			},
		},
	}

	apps, err := ResolveApps(reg, cfg, ResolveOptions{
		Selected: []string{"cert-manager"},
		Overrides: AppOverrides{
			ExtraSet: map[string]any{
				"replicaCount": 2,
				"featureGates": "ExperimentalGatewayAPISupport=true",
			},
		},
	})
	if err != nil {
		t.Fatalf("ResolveApps() error = %v", err)
	}
	if len(apps) != 1 {
		t.Fatalf("ResolveApps() app count = %d, want 1", len(apps))
	}

	set := apps[0].SetOverrides
	if got := set["crds.enabled"]; got != true {
		t.Fatalf("set crds.enabled = %#v, want true", got)
	}
	if got := set["replicaCount"]; got != 2 {
		t.Fatalf("set replicaCount = %#v, want 2", got)
	}
	if got := set["featureGates"]; got != "ExperimentalGatewayAPISupport=true" {
		t.Fatalf("set featureGates = %#v, want override", got)
	}
}

func TestResolveApps_MapsCRDsShortcutToHelmSetOverride(t *testing.T) {
	reg := &registry.Registry{
		Apps: map[string]registry.AppDefinition{
			"cert-manager": {
				EnabledByDefault: true,
				DefaultMethod:    "helm",
				DefaultNamespace: "cert-manager",
			},
		},
	}

	cfg := &PlatformConfig{
		Apps: map[string]AppSpec{
			"cert-manager": {
				CRDs: boolPtr(true),
			},
		},
	}

	apps, err := ResolveApps(reg, cfg, ResolveOptions{
		Selected: []string{"cert-manager"},
	})
	if err != nil {
		t.Fatalf("ResolveApps() error = %v", err)
	}

	if got := apps[0].SetOverrides["crds.enabled"]; got != true {
		t.Fatalf("set crds.enabled = %#v, want true", got)
	}
}

func TestResolveApps_CRDsShortcutAllowsMoreSpecificOverrides(t *testing.T) {
	reg := &registry.Registry{
		Apps: map[string]registry.AppDefinition{
			"cert-manager": {
				EnabledByDefault: true,
				DefaultMethod:    "helm",
				DefaultNamespace: "cert-manager",
			},
		},
	}

	cfg := &PlatformConfig{
		Apps: map[string]AppSpec{
			"cert-manager": {
				CRDs: boolPtr(true),
				Set: map[string]any{
					"crds.enabled": false,
				},
			},
		},
	}

	apps, err := ResolveApps(reg, cfg, ResolveOptions{
		Selected: []string{"cert-manager"},
		Overrides: AppOverrides{
			ExtraSet: map[string]any{
				"crds.enabled": true,
			},
		},
	})
	if err != nil {
		t.Fatalf("ResolveApps() error = %v", err)
	}

	if got := apps[0].SetOverrides["crds.enabled"]; got != true {
		t.Fatalf("set crds.enabled = %#v, want true", got)
	}
}

func TestResolveApps_IgnoresCRDsShortcutForManifestApps(t *testing.T) {
	// crds: true is silently ignored for manifest installs — CRDs are bundled
	// in the manifest and there is no helm flag to set.
	reg := &registry.Registry{
		Apps: map[string]registry.AppDefinition{
			"gateway-api": {
				EnabledByDefault: true,
				DefaultMethod:    "manifest",
				DefaultNamespace: "gateway-system",
				Manifest: &registry.ManifestSource{
					URL: "https://example.com/gateway-api.yaml",
				},
			},
		},
	}

	cfg := &PlatformConfig{
		Apps: map[string]AppSpec{
			"gateway-api": {
				CRDs: boolPtr(true),
			},
		},
	}

	apps, err := ResolveApps(reg, cfg, ResolveOptions{
		Selected: []string{"gateway-api"},
	})
	if err != nil {
		t.Fatalf("ResolveApps() unexpected error: %v", err)
	}
	// crds flag must NOT appear in SetOverrides for a manifest install
	if _, ok := apps[0].SetOverrides["crds.enabled"]; ok {
		t.Fatalf("SetOverrides should not contain crds.enabled for manifest method")
	}
}

func TestResolveApps_DoesNotForceManifestNamespaceWithoutRegistryOverride(t *testing.T) {
	reg := &registry.Registry{
		Apps: map[string]registry.AppDefinition{
			"reloader": {
				EnabledByDefault: true,
				DefaultMethod:    "manifest",
				DefaultNamespace: "reloader",
				Manifest: &registry.ManifestSource{
					URL: "https://example.com/reloader.yaml",
				},
			},
		},
	}

	cfg := &PlatformConfig{
		Apps: map[string]AppSpec{
			"reloader": {
				Enabled:   boolPtr(true),
				Method:    strPtr("manifest"),
				Namespace: strPtr("reloader"),
			},
		},
	}

	apps, err := ResolveApps(reg, cfg, ResolveOptions{
		Selected: []string{"reloader"},
	})
	if err != nil {
		t.Fatalf("ResolveApps() error = %v", err)
	}
	if len(apps) != 1 {
		t.Fatalf("ResolveApps() app count = %d, want 1", len(apps))
	}
	if got := apps[0].ManifestNamespace; got != "" {
		t.Fatalf("ManifestNamespace = %q, want empty", got)
	}
}

func boolPtr(v bool) *bool {
	return &v
}

func strPtr(v string) *string {
	return &v
}
