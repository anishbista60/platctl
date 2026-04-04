package config

// PlatformConfig is the user-facing config file format (e.g. platform.yaml).
type PlatformConfig struct {
	APIVersion string             `yaml:"apiVersion,omitempty"`
	ArgoCD     *ArgoCDConfig      `yaml:"argocd,omitempty"`
	Apps       map[string]AppSpec `yaml:"apps,omitempty"`
}

// ArgoCDConfig holds the GitOps/Argo CD settings used when generating
// Application manifests (platctl generate --argocd-apps).
type ArgoCDConfig struct {
	// RepoURL is the Git repository URL (required for argocd-app generation).
	RepoURL string `yaml:"repoURL"`
	// TargetRevision is the branch, tag, or commit SHA to track. Default: HEAD.
	TargetRevision string `yaml:"targetRevision,omitempty"`
	// DestinationServer is the Kubernetes API server URL. Default: https://kubernetes.default.svc
	DestinationServer string `yaml:"destinationServer,omitempty"`
	// Project is the Argo CD project name. Default: default
	Project string `yaml:"project,omitempty"`
	// Namespace is where Argo CD Application objects are created. Default: argocd
	Namespace string `yaml:"namespace,omitempty"`
	// SyncPolicy configures automated sync behaviour.
	SyncPolicy ArgoCDSyncPolicy `yaml:"syncPolicy,omitempty"`
}

// ArgoCDSyncPolicy controls automated sync, pruning, and self-healing.
type ArgoCDSyncPolicy struct {
	Automated bool `yaml:"automated,omitempty"`
	Prune     bool `yaml:"prune,omitempty"`
	SelfHeal  bool `yaml:"selfHeal,omitempty"`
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
	CRDHelmFlag          string
	SkipSchemaValidation bool

	// Manifest install source
	ManifestURL       string
	ManifestNamespace string
}
