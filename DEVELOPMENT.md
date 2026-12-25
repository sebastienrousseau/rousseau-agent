<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# Development

Single entry point for setting up a development environment, reproducing
every CI gate locally, and cutting releases for `rousseau-agent`.

## Toolchain

Minimum supported Go version: **Go 1.26.0** (pinned CI toolchain in
`go.mod` and `mise.toml`: Go `1.26.12`).

Install pinned development tools with `mise` (recommended) or Go:

```sh
mise install
```

Or install Go linters directly:

```sh
make setup
```

## Reproducing Every CI Gate Locally

Run the full repository gate:

```sh
make check
```

Individual gates matching `.github/workflows/ci.yml` and `docs-lint.yml`:

| Gate | Command | What It Checks |
| --- | --- | --- |
| Vet & invariants | `make vet depcheck install-test` | `go vet`, provider/store isolation from `internal/agent`, offline `install.sh` signature failure tests |
| Lint | `make lint` | `golangci-lint` (CI pins `v2.13.2`) |
| Complexity ratchet | `make complexity` | Cyclomatic <= 10, cognitive <= 15 against `.complexity-baseline.txt` |
| File-size ratchet | `make filesize` | Non-test `.go` files <= 500 lines against `.file-size-baseline.txt` |
| Race tests | `make test-race` | All packages with `-race -count=1` |
| Coverage gate | `make cover-gate` | Coverage floor (`scripts/coverage-gate.sh`) |
| Vulnerability scan | `make vuln` | `govulncheck ./...` |
| External examples | `bash scripts/examples-check.sh` | Builds `pkg/` examples from isolated temp modules outside this repo |
| Standards & docs | `bash scripts/check-standards.sh` | Required files, CHANGELOG headings, `docs/compatibility.md` parity, plan template |
| Unix stage install | `make -f GNUmakefile DESTDIR=/tmp/stage install` | FHS binary + generated completions + manpages |

### PostgreSQL Integration Tests

PostgreSQL store tests (`internal/state/postgres`) run automatically
when `ROUSSEAU_TEST_POSTGRES_URL` is set:

```sh
ROUSSEAU_TEST_POSTGRES_URL="postgres://postgres:rousseau_ci@localhost:5432/rousseau?sslmode=disable" \
  go test -race -count=1 ./internal/state/postgres/...
```

## Repository Layout

- `cmd/rousseau/`: CLI entry point.
- `pkg/`: Public Go embedding surface (re-exports checked by `scripts/compat-doc.sh`).
- `internal/`: Private implementation (agent loop, transports, LLM providers, SQLite/Postgres stores, MCP, A2A, OPA, audit egress, CLI).
- `docker/`: Containerfiles (`Dockerfile`, `Dockerfile.distroless`, `Dockerfile.lite`, `Dockerfile.base`, `Dockerfile.builder`), Quadlet units, hashed Python builder lockfile.
- `deploy/helm/`: Production Helm chart.
- `docs/`: Operator handbook, compliance mappings, ADRs (`docs/adr/`), architecture (`docs/ARCHITECTURE.md`), and the living implementation plan (`docs/IMPLEMENTATION-PLAN.md`).
- `pkg/brew/`, `pkg/aur/`, `pkg/nix/`: Distribution packaging recipes.

## Release Model

Releases increment strictly by `+0.0.1` (`v0.0.17` -> `v0.0.18`). Tags
are signed annotated tags (`git tag -s v0.0.18 -m "rousseau-agent v0.0.18"`).
`.github/workflows/release.yml` runs GoReleaser, CycloneDX SBOMs,
cosign keyless signatures, SLSA L3 provenance, and verifies the GitHub
release title matches `rousseau-agent <VERSION>`.
