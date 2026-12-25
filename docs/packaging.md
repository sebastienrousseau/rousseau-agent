<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# Packaging Guide for Distribution Maintainers

This document gives Linux, BSD, Homebrew, AUR and Nix packagers everything
required to build, test and verify `rousseau-agent` reproducibly.

## Licence

Starting from `v0.0.18`, `rousseau-agent` is dual-licensed under
**`Apache-2.0 OR MIT`** at the downstream recipient's option. Both full
texts ship in `LICENSE-APACHE` and `LICENSE-MIT` (and in `LICENSES/` for
REUSE 3.2 compliance). Releases `v0.0.4` through `v0.0.17` were published
under `FSL-1.1-Apache-2.0`.

## Toolchain Policy

- **Minimum Go version:** Go 1.26.0 (`go.mod` `go 1.26.0`, CI toolchain
  `1.26.12`).
- **CGO:** `CGO_ENABLED=0` is the default and recommended build mode.
  SQLite is provided by pure-Go `modernc.org/sqlite`, so no C compiler or
  system `libsqlite3` is required.
- **Reproducible builds:** pass `-trimpath` and explicit `-ldflags`
  (`version`, `commit`, `buildDate`). CI verifies bit-identical builds
  across consecutive runs (`.github/workflows/reproducible-build.yml`).

## Dependency Pinning and Offline Builds

`go.mod` and `go.sum` pin every direct and transitive Go module with
cryptographic hashes verified against `sum.golang.org`. For air-gapped
distro builders:

```sh
# On a connected staging machine:
go mod vendor

# In an offline build sandbox:
CGO_ENABLED=0 go build -mod=vendor -trimpath -o bin/rousseau ./cmd/rousseau
go test -mod=vendor -count=1 ./internal/... ./pkg/... ./cmd/...
```

PostgreSQL integration tests skip automatically when
`ROUSSEAU_TEST_POSTGRES_URL` is unset, so the offline test suite needs no
network or external services.

## FHS Installation (`GNUmakefile`)

`GNUmakefile` implements the standard Unix install contract honouring
`PREFIX` (default `/usr/local`) and `DESTDIR`:

```sh
make -f GNUmakefile DESTDIR=/tmp/stage PREFIX=/usr install
```

This installs:

- `$(PREFIX)/bin/rousseau`
- `$(PREFIX)/share/man/man1/rousseau.1` (generated at build time)
- bash, zsh and fish shell completions in standard vendor directories

## Distribution Recipes

Reference recipes live under [`pkg/`](../pkg/):

- Homebrew formula: `pkg/brew/rousseau-agent.rb`
- Arch Linux AUR: `pkg/aur/PKGBUILD`
- Nix flake: `pkg/nix/flake.nix`
- Debian (`.deb`) and RPM (`.rpm`): produced by GoReleaser `nfpms` on tag

## Cryptographic Verification

See [`docs/VERIFYING.md`](./VERIFYING.md) for SSH tag verification against
`KEYS.asc`, cosign keyless signature verification and SLSA L3 provenance.
