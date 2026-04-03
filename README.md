# platctl

`platctl` is a Kubernetes platform installer and GitOps manifest generator CLI. It manages a curated registry of platform tools (cert-manager, Argo CD, Kyverno, etc.) and can both install them directly via Helm/kubectl and generate Kustomize manifests for GitOps workflows.

## Installation

### From releases

Download a pre-built binary from [GitHub Releases](https://github.com/anishbista/platctl/releases).

### From source

```bash
go install github.com/anishbista/platctl/cmd/platctl@latest
```

Or build locally:

```bash
go build -o platctl ./cmd/platctl
```

## Quick start

```bash
# Install Argo CD using Helm
platctl install argocd --config platform.yaml

# Install cert-manager with CRDs enabled
platctl install cert-manager --config platform.yaml

# Generate kustomization files for all enabled apps
platctl generate --all --config platform.yaml
```

---

## Commands

### `install`

Install one or more apps directly into a Kubernetes cluster.

```bash
# Install a single app
platctl install argocd --config platform.yaml

# Install using manifest method instead of Helm
platctl install argocd --method manifest

# Install with an explicit version (overrides registry default)
platctl install cert-manager --version v1.17.2

# Install all enabled apps from config
platctl install --all --config platform.yaml

# Dry-run: print what would be executed without running it
platctl install argocd --dry-run
```

**Flags:**

| Flag | Description |
|---|---|
| `--config` | Path to `platform.yaml` (optional) |
| `--all` | Install all enabled apps from config |
| `--version` | Override chart/manifest version for selected apps |
| `--method` | Override install method: `helm` or `manifest` |
| `--namespace` | Override target namespace |
| `--set key=value` | Pass extra Helm `--set` overrides (repeatable) |
| `--dry-run` | Print actions without executing |

---

### `generate`

Generate Kustomize `kustomization.yaml` files under `platform/<app>/{dev,prod}/`.

```bash
# Generate for a single app
platctl generate argocd --config platform.yaml

# Generate for all enabled apps
platctl generate --all --config platform.yaml

# Override output directory
platctl generate --all --output-dir gitops/platform

# Force manifest method for all
platctl generate argocd --method manifest

# Dry-run: print what would be written
platctl generate --all --dry-run
```

**Output structure:**

```
platform/
  argocd/
    dev/kustomization.yaml
    prod/kustomization.yaml
  cert-manager/
    dev/kustomization.yaml
    prod/kustomization.yaml
```

**Helm output example** (cert-manager with CRDs):

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
helmCharts:
  - name: cert-manager
    repo: https://charts.jetstack.io
    version: v1.17.2
    releaseName: cert-manager
    namespace: cert-manager
    valuesInline:
      crds:
        enabled: true
```

**Manifest output example** (Argo CD):

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: argocd
resources:
  - https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
```

---

### `uninstall`

Uninstall apps from the cluster.

```bash
platctl uninstall argocd --config platform.yaml
platctl uninstall --all --config platform.yaml --dry-run
```

### `list`

List all registry apps and their status.

```bash
platctl list
platctl list --config platform.yaml
platctl list --enabled-only
```

---

## Configuration (`platform.yaml`)

`platform.yaml` declares which apps are active and lets you override registry defaults per-app.

```yaml
apiVersion: platctl/v1alpha1

apps:
  argocd:
    enabled: true
    method: helm          # helm | manifest — defaults to registry default
    namespace: argocd

  cert-manager:
    enabled: true
    method: helm
    namespace: cert-manager
    version: v1.17.2      # override registry default version
    crds: true            # shorthand for crds.enabled=true (helm only)

  argocd-image-updater:
    enabled: true
    method: manifest      # use manifest install even though helm is the registry default

  external-secrets:
    enabled: true
    method: helm
    namespace: external-secrets
    set:
      installCRDs: "true"   # explicit helm --set override
```

### `version` field

Specifies the Helm chart version (or app version for manifests).

- **config.yaml `version`** wins over the registry default.
- If omitted, the registry `defaultVersion` is used.
- Override everything at the CLI with `--version`.

**Priority (highest → lowest):** `--version` flag → `platform.yaml version` → registry `defaultVersion`

### `method` field

Selects the install method for each app.

| Method | Description |
|---|---|
| `helm` | Uses the Helm chart from the registry `helm.repoURL` |
| `manifest` | Applies a plain YAML manifest from the registry `manifest.url` |

If `method` is omitted, the registry `defaultMethod` is used (almost always `helm`).

**Per-app flexibility:** each app in `platform.yaml` can independently use a different method:

```yaml
apps:
  argocd:
    method: manifest   # plain YAML install
  cert-manager:
    method: helm       # Helm install
  kyverno:
    method: helm
```

### `crds` field (Helm only)

Shorthand for enabling CRD installation via the chart's native flag.

```yaml
apps:
  cert-manager:
    crds: true   # expands to --set crds.enabled=true
```

The CRD flag name is chart-specific and defined in the registry (`crdHelmFlag`). For cert-manager it is `crds.enabled`. For other charts (e.g. external-secrets, kyverno) CRDs are installed by default and no explicit flag is needed.

### `set` field

Arbitrary Helm `--set` overrides, applied after `crds` and `values`:

```yaml
apps:
  argocd:
    set:
      server.insecure: "true"
      redis.enabled: "false"
```

---

## App Registry (`internal/registry/registry.yaml`)

The embedded registry defines all supported platform apps. Each entry declares:

| Field | Description |
|---|---|
| `defaultMethod` | `helm` or `manifest` (used when config omits `method`) |
| `defaultVersion` | Chart/manifest version used when config omits `version` |
| `defaultNamespace` | Namespace used when config omits `namespace` |
| `helm.repoURL` | Helm repository URL |
| `helm.chart` | Helm chart name |
| `helm.crdHelmFlag` | Helm `--set` key for CRD installation (default: `crds.enabled`) |
| `manifest.url` | URL to plain Kubernetes manifest |

**Supported apps:**

| App | Default Method | Default Version | CRD Flag |
|---|---|---|---|
| `cert-manager` | helm | v1.17.2 | `crds.enabled` (opt-in) |
| `argocd` | helm | 7.8.26 | bundled |
| `argocd-image-updater` | helm | 0.11.3 | none |
| `external-secrets` | helm | 0.14.4 | bundled |
| `opentelemetry-operator` | helm | 0.87.0 | bundled |
| `kyverno` | helm | 3.3.7 | bundled |
| `velero` | helm | 9.0.0 | bundled |
| `cloudnativepg` | helm | 0.23.2 | bundled |
| `kubecost` | helm | 2.6.0 | none |
| `reloader` | helm | 1.2.0 | none |

> **CRD installation patterns:**
> - **opt-in** — chart does not install CRDs unless explicitly told (e.g. cert-manager: set `crds: true`)
> - **bundled** — chart installs CRDs automatically as part of the release
> - **none** — app does not use CRDs

---

## Environment variable fallbacks

When the corresponding flag is omitted, these env vars are checked:

| Env var | Flag |
|---|---|
| `PLATCTL_VERSION` | `--version` |
| `PLATCTL_METHOD` | `--method` |
| `PLATCTL_NAMESPACE` | `--namespace` |
| `KUBECONFIG` | `--kubeconfig` |

---

## Releasing

Tags following `vMAJOR.MINOR.PATCH` trigger the release workflow automatically. GoReleaser builds binaries for Linux, macOS, and Windows (amd64 + arm64) and attaches them to the GitHub release.

```bash
git tag v0.2.0
git push origin v0.2.0
```

---

## Development

```bash
# Run all tests
go test ./...

# Run with race detector
go test -race ./...

# Build binary
go build -o platctl ./cmd/platctl

# Lint (requires golangci-lint)
golangci-lint run
```
