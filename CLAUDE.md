# microsvcs

## Project Overview

GitOps microservices platform demonstrating progressive delivery with ArgoCD and Kargo.

## Repository Structure

```
projects/          # Go microservices (red, blue, green, yellow, git-sync)
                   # + order-svc: PostgreSQL migration PoC (compose-only, not
                   # deployed to k8s, not in CI — see projects/order-svc/poc.md)
color/             # demo-flags.goff.yaml only — flag source pulled by the git-sync
                   # sidecar (outside projects/** so flag edits don't trigger CI builds)
k8s/               # Kubernetes manifests (Kustomize: base + dev/staging/prod overlays)
argocd/            # ArgoCD ApplicationSet + project config
kargo/             # Kargo progressive delivery (config.yaml is the single source of truth)
scripts/           # Utility scripts
install.sh         # One-command local platform setup (Kind + ArgoCD + Kargo)
```

## Tech Stack

- **Language**: Go 1.25 with Echo v4 HTTP framework
- **GitOps**: ArgoCD (sync) + Kargo (promotion: dev -> staging -> prod)
- **K8s**: Kind (local), Kustomize overlays per environment
- **CI/CD**: GitHub Actions -> Quay.io registry
- **Feature flags**: GO Feature Flag

## Common Commands

Each service under `projects/<name>/`:

```bash
make run            # Run locally on :8080
make test           # Run tests
make lint           # Lint
make check-format   # Check formatting
make sec            # Security checks (gosec, govulncheck)
make compile        # Build binary
make dockerbuild    # Build Docker image
```

Full platform:

```bash
./install.sh        # Create Kind cluster + ArgoCD + Kargo (~5 min)
```

## Key Endpoints (each color service)

- `GET /` — HTML UI (colored boxes)
- `GET /version` — version + git commit (JSON)
- `GET /healthz` — health check (both liveness and readiness probes use it)
- `GET /metrics` — render-time metrics (Prometheus text format)

git-sync additionally exposes `GET /readyz` (ready once the first sync succeeds).
Its `/healthz` is liveness only; sync failures show up in `/metrics` (`healthy`, `errorCount`).

## Deployment Flow

1. Push to `main` -> GitHub Actions builds image with SHA tag
2. Kargo detects new image -> auto-promotes dev -> staging
3. Production promotion requires **manual approval** via Kargo UI/CLI

## Local Dashboards

| Tool    | URL                      | Credentials |
|---------|--------------------------|-------------|
| ArgoCD  | http://localhost:31443   | admin/admin |
| Kargo   | http://localhost:31444   | admin/admin |

## Kargo Config

`kargo/config.yaml` is the single source of truth for services and environments.
Run `kargo/generate.sh` to regenerate manifests in `kargo/generated/`.

## Known Issues

### Red config path
All color services default to `./demo-flags.goff.yaml`, baked into the image at `/app/demo-flags.goff.yaml`. Red's overlays set `-configFile` explicitly: dev/staging read `/app/config/` (written by the git-sync sidecar), production reads the baked-in file (images up to 3.4.1 default to `/app/config/` and crash without it).

### git-sync not in ArgoCD
git-sync is intentionally excluded from `argocd/applicationset.yaml` (commented out). Kargo stages exist and report healthy for dev/staging, but this is a false green — those stages only commit to git without an `argocd-update` step, so nothing actually deploys. Production stage fails because it does have `argocd-update`.

### Code duplication across color services
`webcolor_ff.go`, `internal/name/`, `internal/version/` are nearly identical across all 4 color services. Red has extra metrics code. A fix in one must be replicated to all four.

### ArgoCD major version pending
ArgoCD chart is at 8.1.4, latest is 9.5.0. Major bump deferred until migration notes are reviewed.
