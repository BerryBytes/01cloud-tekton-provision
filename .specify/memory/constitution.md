<!--
Sync Impact Report
- Version change: 1.0.0 -> 1.0.1 (PATCH: dependency constraint clarified, private SSH access removed)
- Principles added: I. Go Toolchain Currency, II. Quality Gates Before Merge,
  III. Test Coverage For Behavior Changes, IV. Explicit Error Handling & Observability,
  V. Open-Source Readiness
- Sections added: Technology & Security Constraints, Development Workflow, Governance
- Templates: plan-template.md, spec-template.md, tasks-template.md reviewed — no changes required
  (their "Constitution Check" gates resolve against this file at command time)
- Deferred items: none
-->

# 01Cloud Tekton Provision Constitution

## Core Principles

### I. Go Toolchain Currency
The service MUST build with a Go release that is still supported upstream (one of the two
newest major releases). The `go` directive in `go.mod`, the golangci-lint base image in the
`Dockerfile`, and CI MUST name the same Go major version and be bumped together in one change.
Dependencies MUST be pinned to real semantic versions; floating versions such as `latest` are
forbidden in `go.mod`.

### II. Quality Gates Before Merge (NON-NEGOTIABLE)
Every change MUST pass `gofmt`, `go vet ./...`, `golangci-lint run` (using the repository
`.golangci.yml`) and `go test ./...` before it is merged. Any lint suppression MUST be scoped
as narrowly as possible and carry a comment explaining why.

### III. Test Coverage For Behavior Changes
Any change to pipeline, pipeline-run, task, secret, watcher or message-publishing behavior MUST
ship with tests that exercise the new behavior. Tests MUST run without a live Kubernetes cluster,
RabbitMQ or Pub/Sub. Use fakes or file fixtures under `data.sample/` instead.

### IV. Explicit Error Handling & Observability
Errors MUST be returned or logged. They MUST NOT be silently dropped, and an intentional discard
uses `_ =` at the call site. Log calls MUST use constant format strings with arguments. Every
pipeline outcome (Succeeded or Failed) MUST be published to the status queue, so the control
plane never waits on a run that has already finished.

### V. Open-Source Readiness
The repository is public. Secrets, credentials, internal hostnames and customer data MUST NOT be
committed; configuration comes from the environment (see `env.sample`). Public-facing docs
(README, CHANGELOG) MUST stay accurate for an external contributor setting the project up from
scratch.

## Technology & Security Constraints

- Language: Go (see Principle I). Orchestration: Tekton Pipelines on Kubernetes. Messaging:
  RabbitMQ (AMQP) and Google Cloud Pub/Sub. Realtime logs: WebSocket.
- Container images are built from the multi-stage `Dockerfile` (lint, test and builder stages,
  then a minimal runtime image). The runtime image MUST NOT contain the Go toolchain or source.
- All dependencies, including `github.com/berrybytes/01cloud-store`, MUST be public modules
  that resolve through the Go module proxy, so forks and external contributors can build
  without credentials.

## Development Workflow

- Non-trivial features follow the Spec Kit flow: `/speckit-specify` → `/speckit-plan` →
  `/speckit-tasks` → `/speckit-implement` → `/speckit-converge`. Specs live in `specs/NNN-*`
  and are committed with the code.
- Branch names follow the existing CI triggers (`feature/**`, `feat/**`, `fix/**`, `fixes/**`,
  `refactor/**`, `test/**`). Changes reach `develop` and then the release branches via pull requests.
- Pull requests use the repository PR template and MUST describe how the change was tested.

## Governance

This constitution supersedes conflicting informal practice. Amendments are made by pull request
that updates this file, includes a Sync Impact Report, and bumps the version: MAJOR for removing
or redefining a principle, MINOR for adding a principle or section, PATCH for clarifications.
Reviewers MUST check that a change complies with the Core Principles. Any deviation MUST be
justified in the plan's Complexity Tracking section.

**Version**: 1.0.1 | **Ratified**: 2026-12-10 | **Last Amended**: 2026-12-10
