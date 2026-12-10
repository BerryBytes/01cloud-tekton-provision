# Release Process

This document describes how a release of 01Cloud Tekton Provision is cut, deployed and, if
needed, rolled back. For day-to-day git workflow see [CONTRIBUTING.md](CONTRIBUTING.md).

## Versioning

Releases follow [Semantic Versioning](https://semver.org/): `vMAJOR.MINOR.PATCH`.

| Bump    | When                                                                      |
|---------|---------------------------------------------------------------------------|
| `MAJOR` | Breaking change to the queue message contract, required env vars or Tekton resources |
| `MINOR` | New functionality, Go toolchain or major dependency upgrades              |
| `PATCH` | Backwards-compatible bug fixes                                            |

Tags always use the form `v1.7.0` (a leading `v`, no dot after it).

## Container images

- Images are built from the repository `Dockerfile` and pushed to the 01Cloud container registry.
- **Every image is tagged with the full git commit SHA** (`git rev-parse HEAD`). The SHA tag is
  immutable and is what gets deployed, so a running pod can always be traced back to its exact
  commit.

## Environments

| Environment | Source                          | Kubernetes namespace |
|-------------|---------------------------------|----------------------|
| Development | `develop` branch                | `01cloud`            |
| Staging     | `release/vX.Y.Z` branch         | `01cloud-staging`    |
| Live        | promoted `release/vX.Y.Z` build | `01cloud-stable`     |

## CI configuration

The build, deploy and promote workflows need these repository settings
(**Settings → Secrets and variables → Actions**):

| Kind     | Name                 | Value                                                        |
|----------|----------------------|--------------------------------------------------------------|
| Variable | `REGISTRY`           | Container registry host (images go to `$REGISTRY/01cloud-service/01cloud-tekton-provision`) |
| Secret   | `REGISTRY_USERNAME`  | Registry robot/user name with push access                    |
| Secret   | `REGISTRY_PASSWORD`  | Registry password or token                                   |
| Secret   | `KUBECONFIG`         | Plain-text kubeconfig for development and live (`01cloud`, `01cloud-stable`) |
| Secret   | `KUBECONFIG_STAGING` | Plain-text kubeconfig for staging (`01cloud-staging`)        |
| Secret   | `GOOGLE_CHAT_WEBHOOK`| Optional: release notifications (the notify job never fails the run) |

Use a kubeconfig for a service account scoped to the target namespaces, never a cluster-admin
kubeconfig. [`deploy/github-deployer-rbac.yaml`](deploy/github-deployer-rbac.yaml) creates one.
Generate the secret from it (run with cluster-admin access):

```sh
kubectl apply -f deploy/github-deployer-rbac.yaml
NS=01cloud-stable
SERVER=$(kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}')
CA=$(kubectl -n $NS get secret github-deployer-token -o jsonpath='{.data.ca\.crt}')
TOKEN=$(kubectl -n $NS get secret github-deployer-token -o jsonpath='{.data.token}' | base64 -d)
cat <<KCFG | gh secret set KUBECONFIG -R BerryBytes/01cloud-tekton-provision
apiVersion: v1
kind: Config
clusters: [{name: cluster, cluster: {server: $SERVER, certificate-authority-data: $CA}}]
users: [{name: github-deployer, user: {token: $TOKEN}}]
contexts: [{name: deployer, context: {cluster: cluster, user: github-deployer}}]
current-context: deployer
KCFG
```

For the registry, create a **robot account** with push access to the `01cloud-service` project
only, and store its name and token as `REGISTRY_USERNAME` / `REGISTRY_PASSWORD`. Never use an
admin registry account.

Build and deploy jobs only run in `BerryBytes/01cloud-tekton-provision`, so forks never need
these secrets. Lint and test need no secrets, so they also run for pull requests from forks.

## Cutting a release

1. **Freeze**: make sure everything intended for the release is merged into `develop` and CI is green.
2. **Branch**: create the release branch from `develop`:

   ```sh
   git checkout develop && git pull
   git checkout -b release/v1.7.0
   ```

3. **Changelog**: add `CHANGELOG/CHANGELOG-1.7.0.md` (see the format below) and commit it on the
   release branch.
4. **Push**: `git push -u origin release/v1.7.0`. The *Staging Release* workflow lints, tests,
   builds the SHA-tagged image and deploys it to staging.
5. **Verify on staging**: the pod is `Running` with no restarts, and the logs show no
   `fatal`/`error` lines at startup. Run a cluster create, vcluster provision and package install
   against staging.
6. **Promote to live**: run the *Promote to Live* workflow (`workflow_dispatch`) on the release
   branch. It verifies that the branch is a `release/` branch and that the SHA image exists, then
   updates `deployment/01cloud-tekton-provision` in `01cloud-stable`.
7. **Tag and merge back**:

   ```sh
   git checkout main && git merge --no-ff release/v1.7.0
   git tag -a v1.7.0 -m "v1.7.0"
   git push origin main v1.7.0
   git checkout develop && git merge --no-ff release/v1.7.0 && git push origin develop
   ```

8. **GitHub Release**: create a release from the tag and paste the changelog:

   ```sh
   gh release create v1.7.0 --title "v1.7.0" --notes-file CHANGELOG/CHANGELOG-1.7.0.md
   ```

## Hotfixes

1. Branch `release/vX.Y.(Z+1)` from the latest release tag.
2. Apply the fix (with a test), add a changelog file, and follow steps 4–8 above.

## Manual deployment

If CI is unavailable, a maintainer with cluster access can deploy by hand:

```sh
SHA=$(git rev-parse HEAD)
IMAGE=<registry>/01cloud-service/01cloud-tekton-provision:$SHA

DOCKER_BUILDKIT=1 docker build . -t "$IMAGE"
docker push "$IMAGE"

kubectl -n 01cloud-stable set image deployment/01cloud-tekton-provision \
  01cloud-tekton-provision="$IMAGE"
kubectl -n 01cloud-stable rollout status deployment/01cloud-tekton-provision
kubectl -n 01cloud-stable logs deployment/01cloud-tekton-provision --tail=50
```

## Rollback

```sh
kubectl -n 01cloud-stable rollout undo deployment/01cloud-tekton-provision
# or pin a specific known-good image:
kubectl -n 01cloud-stable set image deployment/01cloud-tekton-provision \
  01cloud-tekton-provision=<registry>/01cloud-service/01cloud-tekton-provision:<previous-sha>
```

Then open a `fix/` branch for the root cause and follow the hotfix process.

## Changelog format

One file per release in `CHANGELOG/`, named `CHANGELOG-X.Y.Z.md`:

```markdown
# Release notes for vX.Y.Z

### Feature
- Short description (#PR)

### Bug or Regression
- Short description (#PR)

### Other (Cleanup or Flake)
- Short description (#PR)
```

Omit empty sections. Link each entry to its pull request.

## Release checklist

- [ ] `develop` CI green; release branch created
- [ ] Changelog file added
- [ ] Staging deployed and verified
- [ ] Promoted to live; pod healthy in `01cloud-stable`
- [ ] Tag pushed, merged back to `main` and `develop`
- [ ] GitHub Release published
