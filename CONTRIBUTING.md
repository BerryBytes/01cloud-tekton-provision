# Contributing to 01Cloud Tekton Provision

Thanks for your interest in contributing! This document describes the git workflow and the
checks every change must pass. For how releases are cut and deployed, see
[RELEASING.md](RELEASING.md).

## Getting started

1. Fork the repository and clone your fork.
2. Install Go 1.27+, Docker (with BuildKit) and, optionally, golangci-lint v2.
3. Copy `env.sample` to `.env` and fill in your values. **Never commit `.env` or any credential.**
4. Build and test:

   ```sh
   go build ./...
   go test ./...
   ```

## Branching model

| Branch            | Purpose                                                             |
|-------------------|---------------------------------------------------------------------|
| `main`            | Default branch. Always reflects the latest released code.          |
| `develop`         | Integration branch. Merges here deploy to the development environment. |
| `release/vX.Y.Z`  | Release candidate. Pushes deploy to staging; promoted to live from here. |
| topic branches    | Your work. Branch off `develop`, open a PR back into `develop`.     |

### Topic branch names

CI runs lint and tests on pushes to these prefixes, so use one of them:

```
feature/<short-description>     # new functionality
feat/<short-description>
fix/<short-description>         # bug fixes
fixes/<short-description>
refactor/<short-description>    # no behaviour change
test/<short-description>        # tests only
```

Use lowercase and hyphens, optionally prefixed with an issue number, for example
`fix/42-pipeline-status-not-published`.

## Commit messages

We follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<optional scope>): <summary in imperative mood, ≤ 72 chars>

<optional body: what and why, wrapped at 72 chars>

<optional footer: Fixes #123, BREAKING CHANGE: ...>
```

Common types: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`, `build`, `perf`.

Examples:

```
feat(vcluster): publish provisioning progress to the status queue
fix(watcher): stop watching after the pipeline run is cancelled
chore: bump Go to 1.27
```

- Keep each commit focused; squash "fix typo" style commits before review.
- Reference issues in the footer (`Fixes #123`).
- Mark breaking changes with `!` after the type (`feat!: ...`) or a `BREAKING CHANGE:` footer.

## Pull requests

1. Rebase your branch on the latest `develop` before opening the PR.
2. Fill in the pull request template: what changed, why, and how you tested it.
3. Keep PRs small and focused; one logical change per PR.
4. At least one maintainer approval is required, and CI must be green.
5. PRs are merged with **squash merge**, so the PR title must itself be a valid Conventional
   Commit message.
6. Delete the branch after merge.

## Required checks

Run these before pushing; CI runs the same checks:

```sh
make fmtcheck        # gofmt
make vet             # go vet ./...
make lint            # golangci-lint (Docker target, uses .golangci.yml)
make test            # go test with coverage (Docker target)
```

Rules (see [`.specify/memory/constitution.md`](.specify/memory/constitution.md)):

- New or changed behaviour ships with tests that run without a live cluster, RabbitMQ or Pub/Sub.
- Errors are returned or logged, never silently dropped.
- Lint suppressions are narrow and carry a comment explaining why.

## Spec-driven development

Larger features follow the [Spec Kit](https://github.com/github/spec-kit) flow
(`/speckit-specify` → `/speckit-plan` → `/speckit-tasks` → `/speckit-implement`). Commit the
generated `specs/NNN-*` folder with your code.

## Security

Do not open public issues for security vulnerabilities. Report them privately via
[GitHub Security Advisories](https://github.com/BerryBytes/01cloud-tekton-provision/security/advisories/new).

Never commit secrets, kubeconfigs, service-account keys or cloud credentials, including in
`data.sample/`. GitHub push protection is enabled and will reject such pushes.
