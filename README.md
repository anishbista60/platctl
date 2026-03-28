# platctl

`platctl` is a Kubernetes platform installer CLI.

## Build

From this directory:

```bash
go build -o ./platctl-bin ./cmd/platctl
```

## Usage

### Install

```bash
./platctl-bin install argocd --config platform.yaml
./platctl-bin install --all --config platform.yaml --dry-run
./platctl-bin install argocd --version 7.8.0 --set server.insecure=true
./platctl-bin install cert-manager --version v1.20.1 --set crds.enabled=true
./platctl-bin install argocd --method manifest
```

Supported flags:
- `--config` (optional)
- `--all` (install enabled platform apps, including dependencies)
- `--version`, `--method` (`helm|manifest`), `--namespace` (apply to selected apps)
- `--set key=value` (repeatable; applied as highest-precedence Helm overrides, with bool/number values passed as typed Helm `--set`)

Config file Helm overrides:

```yaml
apps:
  cert-manager:
    crds: true
```

`crds: true` is shorthand for Helm `--set crds.enabled=true`.

You can also use explicit `set:` overrides:

```yaml
apps:
  cert-manager:
    set:
      crds.enabled: true
```

`platform.yaml` `set:` entries are converted to Helm `--set` / `--set-string` flags. Precedence is: `crds` shortcut, then config `set:`, then CLI `--set`.

### Uninstall

```bash
./platctl-bin uninstall argocd --config platform.yaml
./platctl-bin uninstall --all --config platform.yaml --dry-run
```

Env fallbacks (used only when the corresponding flag is omitted):
- `PLATCTL_VERSION`
- `PLATCTL_METHOD`
- `PLATCTL_NAMESPACE`

### List

```bash
./platctl-bin list --config platform.yaml
./platctl-bin list --enabled-only
```

## Registry notes

The embedded app registry lives in `internal/registry/registry.yaml`.

Right now only `cert-manager` and `argocd` have complete Helm source fields. `argocd` also supports the upstream plain-manifest install at `https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml`. Other apps are disabled by default and include placeholders, so enable and fill them in before running `--all`.
