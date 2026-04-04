package registry

import (
	_ "embed"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed registry.yaml
var registryYAML []byte

type Registry struct {
	Apps map[string]AppDefinition `yaml:"apps"`
}

type AppDefinition struct {
	Description       string         `yaml:"description,omitempty"`
	EnabledByDefault  bool           `yaml:"enabledByDefault,omitempty"`
	DefaultMethod     string         `yaml:"defaultMethod,omitempty"`
	DefaultVersion    string         `yaml:"defaultVersion,omitempty"`
	DefaultNamespace  string         `yaml:"defaultNamespace,omitempty"`
	DefaultHelmValues map[string]any `yaml:"defaultHelmValues,omitempty"`

	Helm     *HelmSource     `yaml:"helm,omitempty"`
	Manifest *ManifestSource `yaml:"manifest,omitempty"`
}

type HelmSource struct {
	RepoURL    string `yaml:"repoURL,omitempty"`
	Chart      string `yaml:"chart,omitempty"`
	Release    string `yaml:"release,omitempty"`
	// CRDHelmFlag is the helm --set key used to enable CRD installation for this chart.
	// Defaults to "crds.enabled" when empty. Only relevant for apps where CRDs are not
	// installed by default and the user must opt in (e.g. cert-manager).
	CRDHelmFlag string `yaml:"crdHelmFlag,omitempty"`
	// SkipSchemaValidation disables OpenAPI/JSON-schema validation during helm install.
	// Use when the chart ships a malformed values.schema.json.
	SkipSchemaValidation bool `yaml:"skipSchemaValidation,omitempty"`
}

type ManifestSource struct {
	URL       string `yaml:"url,omitempty"`
	Namespace string `yaml:"namespace,omitempty"`
}

func LoadDefaultRegistry() (*Registry, error) {
	var r Registry
	if err := yaml.Unmarshal(registryYAML, &r); err != nil {
		return nil, fmt.Errorf("parse embedded registry: %w", err)
	}
	if r.Apps == nil {
		r.Apps = map[string]AppDefinition{}
	}

	for id, app := range r.Apps {
		app.DefaultMethod = strings.ToLower(strings.TrimSpace(app.DefaultMethod))
		if app.DefaultMethod == "" {
			app.DefaultMethod = "helm"
		}
		r.Apps[id] = app
	}

	return &r, nil
}
