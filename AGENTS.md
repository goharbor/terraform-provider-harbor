# Agent guide for Terraform Harbor Provider

## Scope

This repository is the Terraform provider maintained under the Harbor project, a CNCF graduated project.
Read `README.md`, `CONTRIBUTING.md`, and `SECURITY.md` before making changes.
Keep contributions focused, reviewable, and consistent with existing code.
Discuss substantial changes in an issue first.
Do not introduce unrelated refactors, dependency upgrades, or release changes.
Do not commit, push, open a PR, publish a release, or change shared infrastructure without explicit user authorization.
An existing issue does not authorize the agent to publish changes on the user's behalf.

## Commits and DCO

The DCO (Developer Certificate of Origin) sign-off is mandatory, as described in `CONTRIBUTING.md`.
Every commit must carry the human contributor's `Signed-off-by` trailer:

```sh
git commit -s -m "Describe the change"
```

Use the contributor's verified Git identity. Never invent an identity or sign off on another person's behalf.
DCO sign-off (`-s`) is not cryptographic commit signing (`-S`).

## Issues and pull requests

- Read the entire issue discussion and linked issues or PRs before starting implementation.
- Search for existing issues and open PRs covering the same work. If one already covers it, tell the user
  rather than creating a duplicate. A replacement for an abandoned or defective PR must explain why and link it.
- Do not submit drive-by refactors, mass renames, formatting-only changes, or typo sweeps unrelated to the agreed issue.
- Use a meaningful semantic PR title (`fix:`, `feat:`, `docs:`, `test:`, `ci:`, `chore:`, `refactor:`, `revert:`).
  PR titles are used for release notes.
- Describe the problem, the chosen solution, and any user-facing or compatibility impact. Link the agreed issue.
- Call out changes to defaults, validation, schemas, state, imports, authentication, or supported versions.
- If a change depends on Harbor or another repository, link that dependency and explain the merge or release order.
- Record exact verification commands, results, and environment (Terraform, Harbor app and chart versions).
  Distinguish local tests, real-Harbor acceptance tests, skipped tests, and checks left to CI.
  For bug fixes, state whether the regression test was observed failing before the fix.
- Verify links, quoted requirements, and claimed test results. Never invent URLs or maintainer approval.
- Disclose relevant AI assistance. The human contributor reviews and takes responsibility for every change.
- Prepare the branch and PR description locally. Obtain explicit user authorization before pushing or opening the PR.
- During review, keep code, tests, docs, and the PR description synchronized; rerun affected checks after changes.

## Repository map

- `main.go`: provider plugin entry point.
- `provider/`: Terraform schemas, resource/data-source lifecycle, and provider tests.
- `provider/provider.go`: resource/data-source registration and provider configuration.
- `client/`: Harbor HTTP API client and API-specific operations.
- `models/`: Harbor request/response models.
- `docs/`: Terraform Registry provider, resource, and data-source documentation, maintained manually.
- `.github/workflows/test.yml`: authoritative build and acceptance-test matrix, including Harbor setup.
- `kind-cluster.yaml`: kind cluster configuration used by the acceptance-test job.
- `.goreleaser.yml` and `.github/workflows/release.yml`: release configuration; change only for release work.

## Code rules

Use the Go version declared in `go.mod`. This provider uses Terraform Plugin SDK v2, not Plugin Framework.
Keep `go.mod` and `go.sum` consistent and avoid unrelated dependency changes.
Follow existing Go naming, error-handling, and test patterns rather than introducing a new abstraction.
Return actionable errors with context. Preserve underlying errors with `%w` when wrapping them.
Do not terminate the provider process with `log.Fatal` or panic for recoverable API or configuration errors.
Use the existing HTTP client for Harbor requests so authentication, headers, and error handling stay consistent.
Keep request/response payloads faithful to the Harbor API and handle non-success responses explicitly.
Keep HTTP behavior in `client/`, payload types in `models/`, and Terraform state/schema behavior in `provider/`.
Register new resources and data sources in `Provider()` with tests, docs, and examples in the same change.
Comments explain non-obvious decisions or compatibility constraints, not the code or private conversations.
Format changed Go files with `gofmt`; do not reformat unrelated files.

Preserve existing Terraform configurations, state IDs, imports, defaults, and CRUD behavior.
Handle remote deletion during Read by clearing the resource ID where appropriate.
Treat omitted, unknown, and explicitly cleared values distinctly when the SDK exposes that distinction.
For schema-breaking changes, explain migration and compatibility implications.
Never log passwords, robot secrets, bearer tokens, session cookies, or sensitive headers.
Preserve sensitive/write-only field handling; write-only secrets must not be persisted in Terraform state.

## Tests

Add a regression test for bug fixes and meaningful positive/negative tests for new behavior.
Use existing test helpers and production code paths. Do not weaken assertions or add skips to hide failures.
Skipped acceptance tests are not a pass.

### Local tests (no real Harbor)

`client/*_test.go` contains HTTP tests using `httptest`; assert request methods, paths, and payloads where relevant.
`provider/*_unit_test.go` covers schema, validation, and provider behavior locally.
There is no separate integration suite or Make target.
Unset `TF_ACC` so an inherited environment cannot trigger real-Harbor acceptance tests. While iterating, narrow
the run, for example `env -u TF_ACC go test -count=1 -v ./client -run '^TestResolveOrCreateLdapGroup_'`.

### Acceptance tests (real Harbor)

`provider/` contains `TestAcc*` tests that create, update, and delete real resources.
Some change global authentication or system configuration.
Use only a disposable Harbor instance explicitly approved for testing, never production or a shared registry.
Check the target URL and credentials before running. Install Terraform with its wrapper disabled, as CI does.
Set these variables from the actual test environment; do not commit credentials:

- `TF_ACC=1`: enables acceptance tests.
- `HARBOR_URL`, `HARBOR_USERNAME`, `HARBOR_PASSWORD`: required by `testAccPreCheck`.
- `HARBOR_APP_VERSION`: Harbor application version, read by `getTestHarborVersion()` for version gates.
- `HARBOR_VERSION`: Helm chart version in CI, not the Harbor application version.
- `TERRAFORM_VERSION`: Terraform version used for the run, exported by CI.
- `HARBOR_LDAP_URL`: LDAP endpoint reachable from Harbor; CI runs OpenLDAP on the kind network.
- `HARBOR_SCANNER_URL`, `HARBOR_REGISTRY_TEST_ENDPOINT`: overrides for scanner and registry scenarios.
- `HARBOR_REPLICATION_ENDPOINT`: replication endpoint exported by CI.

```sh
TF_ACC=1 go test -count=1 -v -cover -timeout 30m ./provider/
TF_ACC=1 go test -count=1 -v -timeout 30m -tags internal_auth ./provider/
TF_ACC=1 go test -count=1 -v -timeout 30m -tags external_auth ./provider/
```

The first command matches CI. Build-tagged files are excluded from it:
`internal_auth` covers user and project-member-user tests, `external_auth` covers project-member-group tests.
Run each tag against an instance configured for that authentication mode, and include it when modifying those resources.
Test creation, update, refresh, deletion, and import where supported, including stable plans after apply.
Cover secret rotation and state non-disclosure for write-only fields.
Use `.github/workflows/test.yml` to reproduce kind, Helm, OpenLDAP, networking, and readiness setup.
Do not claim compatibility across the matrix based on one local run.

## Required checks before committing

Run from the repository root, aligned with `.github/workflows/test.yml`:

1. `gofmt` on changed Go files; review the resulting diff.
2. `go build -v .` (CI check).
3. `env -u TF_ACC go test -count=1 ./...`
4. `env -u TF_ACC go test -count=1 -race ./client ./provider`
5. `go vet ./...`
6. `go generate ./...` (CI check). No `//go:generate` directive exists today, so it is a no-op;
   if one is added, commit its output: CI fails when `git diff --compact-summary --exit-code` is not clean.
7. Relevant real-Harbor acceptance tests, including applicable build tags.
8. `git diff --check`, then `git status --short` for unintended files, secrets, binaries, state, or plan files.

For documentation-only changes, review the affected docs and run `git diff --check`; Go checks are not required.
Fix failures introduced by the change. Report unrelated failures without silently modifying unrelated files.
If tooling or a disposable Harbor is unavailable, state which checks were not run and why.
Passing checks does not authorize committing, pushing, or opening a PR.

## Run it like a user

Unit tests do not prove that a user-facing change works with Terraform and Harbor.
For resource, data-source, authentication, or state changes, run the locally built provider through Terraform CLI
development overrides, with a minimal configuration, against an explicitly approved disposable Harbor instance.
Keep configuration, credentials, state, and plan files outside tracked paths. Never commit them.
Confirm the Harbor endpoint before applying.
Before provisioning a cluster, confirm the Kubernetes context with the user.

- For a bug fix, reproduce the reported behavior before the fix when feasible, then repeat it after.
- `terraform apply`, inspect the documented attributes, and verify the result in Harbor.
- `terraform plan` again: unchanged configuration must produce no diff.
- Change a meaningful attribute, apply, and verify both Terraform state and the Harbor API result.
- Exercise refresh and import where relevant; check stable IDs and no unintended recreation.
- For data sources, verify reads of existing objects and the behavior for missing objects.
- For authentication or write-only secrets, verify the login or rotation flow without exposing credentials.
- Destroy only the resources created for the scenario and verify cleanup.

Record versions, commands, observed behavior, and limitations in the PR description, with secrets redacted.
If a scenario cannot be run, explain the blocker; unit tests are not equivalent proof.

## Harbor and Terraform compatibility

The compatibility section of `README.md` and the matrix in `.github/workflows/test.yml` are the source of truth
for supported versions. Do not duplicate their version lists here; update both together when support changes.
CI reads the Harbor application version from the chart's `appVersion`; chart and application versions differ.
Check Harbor API availability across supported versions before adding fields or endpoints.
Document minimum Harbor versions for version-specific features and test supported and unsupported behavior.
Use the `compareVersion` and `getTestHarborVersion` helpers for version gates, with explicit skip reasons.
Do not silently raise the minimum supported Harbor or Terraform version to make tests pass.

## Documentation

Update documentation in the same PR for every user-facing schema or behavior change:

- `docs/resources/<name>.md` or `docs/data-sources/<name>.md` for the affected resource or data source.
- `docs/index.md` for provider configuration, authentication, or environment variables.
- `README.md` for compatibility changes; `CONTRIBUTING.md` for contributor workflow changes.

Use clear English, matching existing docs. Include defaults, constraints, minimum Harbor versions, import syntax,
security/state implications, and runnable examples consistent with the actual schema.

## References

- [Harbor contribution guide and DCO](https://github.com/goharbor/harbor/blob/main/CONTRIBUTING.md)
- [Argo CD agent guide](https://github.com/argoproj/argo-cd/blob/master/AGENTS.md)
- [Kubernetes agent guide](https://github.com/kubernetes/kubernetes/blob/master/AGENTS.md)

Follow `SECURITY.md` for vulnerability reporting; do not publish sensitive findings in public issues.
