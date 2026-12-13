# GitHub Actions CI/CD

**Status:** proposed. No workflow files are part of this document; the work items below carry them.

## Goal

Add GitHub Actions for continuous integration, Windows verification, cross-builds, and tag-driven releases. Use the existing `mise.toml` toolchain on Linux and `actions/setup-go` on Windows. Keep the parity count unchanged; this is infrastructure work.

## Current state

- `.github` contains only `dependabot.yml` for devcontainers. There are no workflows.
- `mise.toml` pins Go 1.26, `golangci-lint` 2.15.0, `addlicense` 1.2.0, and `task` 3.55.0.
- `Taskfile.yml` exposes build, test, vet, lint, fmt, addlicense, and addlicense-check.
- `internal/version.version` is a package variable, so a release can inject the tag with `-X github.com/refansa/whatchamacallit/internal/version.version=${tag}`.
- The verification ladder targets linux/amd64, linux/arm64, and windows/amd64.
- `pkg/hwmon` has a Windows-only WMI integration test. It skips unless `WMI_INTEGRATION=1`, and a hosted Windows runner may have no ACPI thermal zone.

## Workflow design

| Workflow | File | Trigger | Jobs | Required |
| --- | --- | --- | --- | --- |
| CI | `.github/workflows/ci.yml` | every push and pull request | `linux`, `windows`, `cross` | yes |
| Release | `.github/workflows/release.yml` | tag `v*` | `build`, `release` | tag only |
| WMI integration | `.github/workflows/wmi-integration.yml` | `workflow_dispatch` | `wmi` | no |

All workflows use `concurrency` with `cancel-in-progress: true`. CI and the WMI job get `contents: read`; the release job gets `contents: write`.

## Linux job

`runs-on: ubuntu-latest`.

1. `actions/checkout`.
2. `jdx/mise-action` with caching, which installs Go, golangci-lint, addlicense, and task from `mise.toml`.
3. Build and vet:

```sh
mise exec -- go build ./...
mise exec -- go vet ./...
```

4. Format check:

```sh
test -z "$(mise exec -- gofmt -l .)"
```

5. Tests, throttled so the job matches the local rule:

```sh
GOMAXPROCS=2 nice -n 19 mise exec -- go test -p 1 -parallel 1 ./... -count=1
```

6. Lint and license:

```sh
mise exec -- golangci-lint run ./...
mise exec -- task addlicense-check
```

This job is the only lint and license gate. The Windows job does not repeat them.

## Windows job

`runs-on: windows-latest`, `shell: bash` for the steps. Git Bash is present on the runner.

1. `actions/checkout`.
2. `actions/setup-go` with `go-version-file: go.mod` and `cache: true`.
3. Build and vet:

```sh
go build ./...
go vet ./...
```

4. Format check:

```sh
test -z "$(gofmt -l .)"
```

5. Tests. Windows has no `nice`, so the command keeps only the parallelism bound:

```sh
GOMAXPROCS=2 go test -p 1 -parallel 1 ./... -count=1
```

6. Compile the Windows test binary explicitly, so the WMI test file is built even if the package test selection changes:

```sh
go test -c -o hwmon.test.exe ./pkg/hwmon
```

`WMI_INTEGRATION` is not set. `TestThermalZones` must skip, not fail.

## Cross-build job

`runs-on: ubuntu-latest`, with a matrix of three entries:

| GOOS | GOARCH |
| --- | --- |
| linux | amd64 |
| linux | arm64 |
| windows | amd64 |

Each entry runs:

```sh
CGO_ENABLED=0 GOOS=$GOOS GOARCH=$GOARCH go build ./...
```

The windows/amd64 entry also runs `GOOS=windows GOARCH=amd64 go vet ./...`, which type-checks the Windows files and tests. The linux/arm64 entry runs `GOOS=linux GOARCH=arm64 go vet ./...`.

## Release workflow

Triggered by a tag matching `v*`. Permissions: `contents: write`.

The `build` job uses the same three-entry matrix. For each target:

```sh
CGO_ENABLED=0 GOOS=$GOOS GOARCH=$GOARCH go build \
  -trimpath -buildvcs=false \
  -ldflags "-s -w -X github.com/refansa/whatchamacallit/internal/version.version=${GITHUB_REF_NAME}" \
  -o "dist/${BINARY}${EXT}" .
```

Archive names:

- `whatchamacallit_${tag}_linux_amd64.tar.gz`
- `whatchamacallit_${tag}_linux_arm64.tar.gz`
- `whatchamacallit_${tag}_windows_amd64.zip`

Each archive contains the binary, `LICENSE`, and `README.md`. The `release` job downloads the artifacts, writes `SHA256SUMS`, and creates a draft GitHub Release with `gh release create "${GITHUB_REF_NAME}" ... --generate-notes --draft`. A maintainer publishes the draft after checking the assets.

The tag is the only version input. A local build keeps `v0.1.0-dev`.

## WMI integration workflow

`workflow_dispatch` only, `runs-on: windows-latest`, `contents: read`.

```sh
GOMAXPROCS=2 WMI_INTEGRATION=1 go test -p 1 -parallel 1 ./pkg/hwmon -run TestThermalZones -v
```

This job is not a required check. A hosted Windows runner may have no `MSAcpi_ThermalZoneTemperature` zone, in which case the test fails with the empty-zone message. The workflow documents that a self-hosted Windows runner or a real Windows host is the reliable environment. It is the CI counterpart of WMI-02.

## Toolchain

| Tool | Version | CI source |
| --- | --- | --- |
| Go | 1.26 | `mise.toml` on Linux, `go.mod` on Windows |
| golangci-lint | 2.15.0 | `mise.toml` |
| addlicense | 1.2.0 | `mise.toml` |
| task | 3.55.0 | `mise.toml` |

`mise.toml` stays the single source of truth for the Linux tools. The Windows job uses only the Go toolchain so it does not depend on mise's Windows support.

## Security and permissions

- CI and the WMI job use `contents: read`.
- The release job uses `contents: write` and `GITHUB_TOKEN`; no other secret is needed.
- No `pull_request_target`, no secrets in pull-request workflows.
- Pin third-party actions to a major version and let Dependabot update the `github-actions` ecosystem. If the repository adopts SHA pinning, pin `jdx/mise-action` and the artifact actions to full SHAs first.
- The release workflow runs only on tags, never on pull requests.

## Required checks and branch protection

After the first green run on `dev`, require `linux`, `windows`, and `cross` on the default branch. Do not require the release workflow or the manual WMI workflow. The release workflow is tag-triggered; the WMI job is environment-dependent.

## Testing the workflows

- Syntax: run `actionlint` locally if it is available. The real check is a pull request that exercises every job.
- CI: open a pull request with a deliberate `gofmt` violation and confirm `linux` fails; revert it and confirm green.
- Windows: the same pull request must show `TestThermalZones` skipped, not failed.
- Cross: break a Windows-only file and confirm the `cross` matrix fails.
- Release: push a throwaway tag on a branch, confirm the draft release contains three archives and `SHA256SUMS`, check `--version` in each binary, then delete the draft and the tag.
- WMI: dispatch the workflow on a Windows host with a thermal zone; confirm it passes. Dispatch it on a runner without a zone and confirm the failure names the environment, then document that outcome.

## Work items

| ID | Item | Depends on | Proof |
| --- | --- | --- | --- |
| CI-01 | CI workflow and Linux job | - | `linux` check green on a pull request |
| CI-02 | Windows CI job | CI-01 | `windows` check green; WMI test skipped |
| CI-03 | Cross-build job | CI-01 | three-entry matrix green |
| CI-04 | Tag-driven release workflow | CI-01, CI-02, CI-03 | draft release with three archives and checksums |
| CI-05 | Manual WMI workflow and required-check docs | CI-02 | manual run on a zone host; docs and branch protection |
| CI-06 | Parity gate job | CI-01, PLT-12 | job fails on a stubbed collector; passes on a full host |

The graph is acyclic: CI-01 feeds CI-02 and CI-03, all three feed CI-04, and CI-02 feeds CI-05. CI-06 reads the expected-known table and the fixtures that PLT-12 builds, so the harness lands before the job has anything to check.

## Out of scope

- Self-hosted runners, except as the documented environment for the manual WMI job.
- Code signing, SBOM, provenance attestations, and notarization.
- Container images, Homebrew, Scoop, or other package-manager distribution.
- The race detector, benchmarks, and fuzzing in CI.
- Dependabot for Go modules; this plan adds only the `github-actions` ecosystem.
- The composite-literal checker in CI; it remains an edit-time TTSR rule unless it becomes a committed tool.

## Risks

- A hosted Windows runner may not expose a thermal zone. The WMI workflow is manual and not required for this reason.
- The Windows test suite may have platform-specific failures that the Linux suite never sees. CI-02 owns fixing them.
- A bad tag can create a broken draft release. Drafts are not published until a maintainer checks the assets.
- Third-party actions are supply-chain surface. Pin versions and let Dependabot track the `github-actions` ecosystem.
- GitHub Actions minutes are finite on private repositories. The matrix is three small jobs plus one release build per target.
