# Release notes for v1.7.0

### Enhancement

- Upgraded Go from 1.18 to 1.27 and golangci-lint from v1.50 to v2.16 (Go 1.27.5 build image)
- Added a golangci-lint v2 configuration (`.golangci.yml`)
- Set up GitHub Spec Kit for spec-driven development, with a project constitution

### Bug or Regression

- Fixed a non-constant log format string when publishing to a queue
- Pipeline run completion now uses a `switch` on the condition reason (`Succeeded` / `Failed`)
- `Close()` errors on pod log streams and log files are now explicitly handled

### Other (Cleanup or Flake)

- Replaced the invalid `latest` version of `01cloud-store` in `go.mod` with a pinned version (`v1.0.0`)
- Repository history reset for open-sourcing; added CONTRIBUTING.md and RELEASING.md
