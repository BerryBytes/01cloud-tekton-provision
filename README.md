## 01Cloud Tekton Provision
The 01Cloud Tekton Provision owns the vcluster provision and package install, uninstall on kubernetes cluster.


## Table of Contents

- [Installation](#installation)
- [Usage](#usage)
- [Documentation](#documentation)
- [Contributing](#contributing)


## Prerequisites

- Go 1.27 or newer
- A Kubernetes cluster with Tekton Pipelines installed (see Step 1)
- [golangci-lint](https://golangci-lint.run) v2 for linting (`golangci-lint run ./...`)

## Installation

### Step :: 1 
#### Install the Cloud Native Tekton CRD in kubernetes cluster.

##### Install v1 CRD and Controller

```

kubectl apply -f https://storage.googleapis.com/tekton-releases/pipeline/previous/v0.47.0/release.yaml

```


### Step :: 2
#### Set ENVIRONMENT Variables 
create .env from .env.sample and update it with your required values

### Step :: 3
#### Install the code dependencies library and required modules.
```
go mod tidy

```

### Step :: 4
#### Run code
```
go run main.go

```

### Step :: 5
#### Build binary
```
go build -o main .

```
### Step :: 6
#### Run binary file

```
./main

```

## Documentation

[Click for Document](https://dev-docs.01cloud.io)

## Usage
01Cloud Project


## Spec-Driven Development

This repository uses [GitHub Spec Kit](https://github.com/github/spec-kit). Project principles
live in [`.specify/memory/constitution.md`](.specify/memory/constitution.md). With Claude Code,
use `/speckit-specify` → `/speckit-plan` → `/speckit-tasks` → `/speckit-implement` for new features.

## Contributing
Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for the branching model,
commit message conventions and required checks.

## Releases
Releases follow semantic versioning, and container images are tagged with the git commit SHA.
See [RELEASING.md](RELEASING.md) for the release, deployment and rollback process, and
[`CHANGELOG/`](CHANGELOG) for release notes.
