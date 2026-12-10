# Release notes for v1.7.0

The first open-source release of **01Cloud Tekton Provision**, the 01Cloud tenant provisioner.
It provisions vclusters and installs, updates and uninstalls packages on Kubernetes through
Tekton Pipelines, driven by RabbitMQ messages.

### Highlights

- **Go 1.27**: upgraded from Go 1.18, built and linted with golangci-lint v2.16 (Go 1.27.5).
- **Open source**: the repository now has a fresh history, plus contributor and release guides.
  It builds without any private credentials.
- **Spec-driven development**: GitHub Spec Kit is set up for Claude Code, with a project constitution.

### Enhancement

- Upgraded Go from 1.18 to 1.27 and golangci-lint from v1.50 to v2.16
- Added a golangci-lint v2 configuration (`.golangci.yml`)
- Set up GitHub Spec Kit (`.specify/`, `.claude/skills/speckit-*`) with a project constitution
- CI: lint and tests run on pull requests from forks; actions/checkout v5
- CI: images are pushed to the 01Cloud container registry and deployed with `kubectl rollout status`

### Bug or Regression

- Fixed a non-constant log format string when publishing to a queue
- Pipeline run completion now uses a `switch` on the condition reason (`Succeeded` / `Failed`)
- `Close()` errors on pod log streams and log files are now explicitly handled

### Other (Cleanup or Flake)

- Replaced the invalid `latest` version of `01cloud-store` in `go.mod` with a pinned version (`v1.0.0`)
- Removed SSH/`GOPRIVATE` build plumbing; `01cloud-store` is now a public module
- Added CONTRIBUTING.md, RELEASING.md and a GitHub pull request template

### Upgrade notes

- Building from source requires **Go 1.27 or newer**.
- The container image is tagged with the commit SHA:
  `01cloud-tekton-provision:206ca2438e083afd7efa3401df95246aca3b7bf4`.
- RabbitMQ: queues are declared as non-durable, which RabbitMQ 4.x rejects by default
  (`transient_nonexcl_queues`). Run this release against **RabbitMQ 3.13**.
- CI needs the `REGISTRY` variable and the `REGISTRY_USERNAME`, `REGISTRY_PASSWORD` and
  `KUBECONFIG` secrets. See [RELEASING.md](../RELEASING.md#ci-configuration).
