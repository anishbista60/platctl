package config

// PlatformConfig is the user-facing config file format (e.g. platform.yaml).
type PlatformConfig struct {
	APIVersion string             `yaml:"apiVersion,omitempty"`
	Apps       map[string]AppSpec `yaml:"apps,omitempty"`
}

// AppSpec represents per-app configuration overrides from platform.yaml.
//
// Omitted fields use defaults from the app registry.
type AppSpec struct {
	Enabled   *bool          `yaml:"enabled,omitempty"`
	CRDs      *bool          `yaml:"crds,omitempty"`
	Version   *string        `yaml:"version,omitempty"`
	Method    *string        `yaml:"method,omitempty"`
	Namespace *string        `yaml:"namespace,omitempty"`
	Values    map[string]any `yaml:"values,omitempty"`
	Set       map[string]any `yaml:"set,omitempty"`
}

type ResolvedApp struct {
	ID           string
	Enabled      bool
	Method       string
	Version      string
	Namespace    string
	Values       map[string]any
	SetOverrides map[string]any

	// Helm install sources
	HelmRepoURL string
	HelmChart   string
	HelmRelease string
	// CRDHelmFlag is the helm --set key used to enable CRD installation.
	// Populated from the registry; defaults to "crds.enabled".
	CRDHelmFlag string

	// Manifest install source
	ManifestURL       string
	ManifestNamespace string
}
