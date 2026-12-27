# Changelog

All notable changes to `rousseau-agent` are documented here.

Versioning follows the project convention: every release increments by
exactly `+0.0.1`. `v0.0.1` is the first tag; `v0.1.0` only follows
`v0.0.999`; `v1.0.0` only follows `v0.999.999`. The version number
carries no semantic-version meaning — breaking-change intent is
signalled in the release-notes entry, not in the version string.

The format is loosely based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); commit
messages follow Conventional Commits (`feat:`, `fix:`, `refactor:`,
`docs:`, `test:`, `chore:`, `ci:`).

## [Unreleased]

## [v0.0.25]

- **WhatsApp Protocol Refresh (`go.mau.fi/whatsmeow`):** Upgraded
  `go.mau.fi/whatsmeow` from `v0.0.0-20260709092057-73fe7355f59f` to
  `v0.0.0-20261222190848-64f7de68a738` (WhatsApp Web client version
  `2.3000.1042386815` -> `2.3000.1060380832`, plus companion
  `go.mau.fi/libsignal v0.2.3` and `go.mau.fi/util v0.12.0`), resolving
  Meta `405 Client outdated` rejections on QR pairing and reconnects.
- **Dependency & CI Maintenance (Dependabot PRs #316-#321):** Upgraded
  `modernc.org/sqlite` (`v1.61.0 -> v1.64.0`), `github.com/coder/websocket`
  (`v1.8.15 -> v1.8.17`), `github.com/aws/aws-sdk-go-v2` (`v1.51.0 -> v1.51.2`),
  `aws-sdk-go-v2/config` (`v1.34.1 -> v1.34.3`),
  `aws-sdk-go-v2/service/bedrockruntime` (`v1.63.10 -> v1.66.3`),
  `github.com/aws/smithy-go` (`v1.31.0 -> v1.32.1`), and
  `golangci/golangci-lint-action` (`v9 -> v10.0.0`).
- **Test Alignment (`internal/transport/whatsapp/sender_wm_test.go`):**
  Updated `TestWMSender_NotLoggedInSurfacesError` for `whatsmeow`'s
  updated `SendChatPresence` guard ordering (`ErrNotConnected`).
- **Release Metadata:** Bumped Helm chart `version` (`0.0.11 -> 0.0.12`),
  `appVersion` (`v0.0.24 -> v0.0.25`), `README.md`, `CITATION.cff`, and
  `pkg/{brew,aur,nix}` manifests to `v0.0.25`.

## [v0.0.24]

- **Builder Image Fix (`docker/Dockerfile.builder`):** Added `libffi-dev`
  and `libyaml-dev` to the system toolchain packages so `mise ruby@3.3`
  source builds (`fiddle` and `psych` extensions via `ruby-build`) succeed
  on Ubuntu 26.04.
- **OpenSSF Best Practices (CII) Passing Badge & Scorecard (`8.8 / 10`):**
  Earned the OpenSSF Best Practices Passing badge (`18737`,
  <https://www.bestpractices.dev/projects/18737>), added the badge to
  `README.md`, and recorded the updated `8.8 / 10` live OpenSSF Scorecard
  score (`CII-Best-Practices` `5/10`) in `docs/IMPLEMENTATION-PLAN.md`
  (Plan v10).
- **Release Notes Hardening (`scripts/release-notes.sh`):** Normalised any
  em dashes (`U+2014`) in auto-generated PR titles and highlights to ASCII
  hyphens so `verify-release` never fails on upstream PR title punctuation.

## [v0.0.23]

- **Supply-Chain Pinning (OpenSSF Scorecard `Pinned-Dependencies`):**
  Replaced all three unpinned `npm install -g` calls in `docker/Dockerfile`
  (`npm@12.2.3`, `pnpm@12.15.0`, and `@anthropic-ai/claude-code@2.1.285`)
  with direct SHA-256-verified registry tarball installs (including native
  `x64`/`arm64` musl tarballs for `claude-code` with zero postinstall script
  execution), and moved matrix variables into `env:` in
  `.github/workflows/cross-arch.yml` so Scorecard's shell parser reports zero
  errors.
- **Builder Image Hardening (Decision D6):** Removed `semgrep` and its 6
  transitive CVE override pins from `docker/requirements-builder.txt`
  (shrinking from 76 packages / 1,214 lines to 11 SHA-256-locked `pre-commit`
  packages / 133 lines) and dropped `--no-deps` from
  `docker/Dockerfile.builder` so `pip install --require-hashes` validates
  full dependency resolution.
- **Baseline & Documentation Hygiene:** Tightened `.complexity-baseline.txt`,
  `.complexity-metrics-baseline.txt` (removed stale `cli.startMCPClients`,
  shrunk `(*Agent).turnWithStats`), and `.file-size-baseline.txt`
  (`internal/agent/agent.go` `681 -> 672` lines); synced
  `docs/IMPLEMENTATION-PLAN.md` (Plan v9) and package manifests to `v0.0.23`.

## [v0.0.22]

- **Formal Verification (Lean 4.37.1):** Added pure Lean 4 formal proof
  suite under `formal/` (`51` machine-checked theorems across 7 pillars:
  `Functionalities`, `Speed`, `Performance`, `Resilience`, `Stability`,
  `Security`, and `Efficiency`; zero external dependencies, zero `sorry`,
  zero custom axioms), `scripts/verify-lean.sh`, `make verify-lean`,
  `.github/workflows/formal-verify.yml` (SHA-256 verified Lean 4.37.1
  toolchain), and `test/conformance/lean_conformance_test.go` cross-checking
  production Go packages against every formally proved invariant.
- **Zero Core Coverage Exemptions:** Eliminated all 6 remaining core
  package coverage exemptions in `scripts/coverage-gate.sh`
  (`internal/agent/opa` 97.5%, `internal/skills/bundle` 100.0%,
  `internal/transport` 96.1%, `internal/state/sqlite` 95.4%,
  `internal/cli` 95.0%, `internal/state/postgres` 95.7% without live
  Postgres), raising the repo-wide coverage floor in CI to `>= 95%`
  with `>= 95%` enforced across every core package.

## [v0.0.21]

- **Licensing (D1 / P0.14):** First release built with the production
  `ROUSSEAU_LICENSE_PUBKEYS` Ed25519 verification key embedded via
  GitHub Actions repository variables (verified live in `release.yml`
  `dry-run` `51861034386`).
- **Governance & Plan Closeout (D5–D7):** Recorded maintainer decisions
  `D5` (cut list), `D6` (`semgrep` CI action migration on next pin
  churn), and `D7` (`+0.0.1` monotonic versioning) in
  `docs/IMPLEMENTATION-PLAN.md` (Plan v7, 0 open decisions); backfilled
  `v0.0.19` release notes so both recent releases pass global invariants;
  synced `rousseau-agent.github.io`, Helm chart `appVersion`, and
  `pkg/{brew,aur,nix}` to `v0.0.21`.

## [v0.0.20]

- **Cost Budget & Cron Persistence (P2.4):** Wired `agent.budget.per_sender_usd_per_day`
  into `internal/config` and `internal/agent` to enforce daily per-sender USD
  spend ceilings across turns, and added atomic persistent `cron_leases` and
  `next_run_at` tracking to both the SQLite and PostgreSQL cron stores.
- **MCP Streamable HTTP + OAuth 2.1 (P2.10):** Wired `mcp.clients.<name>.url`
  and `mcp.clients.<name>.oauth` (`token` / `token_file`) into daemon tool
  discovery via `internal/tools/mcp.RegisterToolClient` alongside stdio clients.
- **Decision Calibration & Eval Suite (P2.5, P2.6, P2.7):** Added
  `DecideWithRecorder` / `RecordDecisionOutcome`, exposed per-decision-type
  Brier and ECE in `rousseau reliability` (human and `--json`), and added
  `test/redteam/` plus `.github/workflows/eval.yml` measuring risk-approver
  escalation/false-positive rates (100% / 0%), structured-output schema validity
  (100%), and semantic-routing cost savings (53.3%).
- **CLI UX (P1.14 / C3):** Added `--json` to `rousseau status`, `rousseau version`,
  and `rousseau health`; upgraded `rousseau setup` with `--provider`,
  `--transport`, `--non-interactive`, `permission_mode: dontAsk` default, and
  `0600` `api_key_file` / `${ENV}` secret handling.
- **Performance & Lite Image (<40 MB, P1.3, P1.10, P2.11):** Added `no_postgres`,
  `no_vertex`, and `no_openai` build tags alongside the existing five lite tags,
  cutting the static `:lite` binary from 50 MB to 25.2 MB (~28 MB distroless
  image, enforced under a 40 MB CI budget with per-package size reporting);
  upgraded `TestSoak` to drive the full daemon object graph for the full
  `SOAK_DURATION`; added per-push `bench-smoke` in CI (`BenchmarkSave_AppendOneTurn`
  1.0 fsyncs/turn and `BenchmarkTurn_20Tools_SingleRecall` 1.0 recalls/turn).
- **Release, Packaging & Docs Quality (P0.4, P0.14, P1.12, P1.13, P1.20, P2.8):**
  Wired `scripts/release-notes.sh` and `.deb`/`.rpm` install verification into
  `.github/workflows/release.yml`, added `scripts/license-dryrun-check.sh`,
  synced `pkg/{brew,aur,nix}`, Helm `appVersion`, and `README.md` to `v0.0.20`,
  organized feature guides under `docs/guides/` (`docs/*.md` < 15), and expanded
  `docs-lint` with full relative-link, Markdown-fence, typo, REUSE/SPDX, and
  60-second Quick Start smoke checks.

## [v0.0.19]

- **Licensing (D1 / P0.14):** Release builds and `Makefile` now inject
  `internal/license.RawKeys` via `ROUSSEAU_LICENSE_PUBKEYS` (`LICENSE_PUBKEYS`
  locally), making offline Ed25519 licence verification reachable in
  signed public releases without committing private keys.
- **Governance (D2 / P2.7):** Unattended daemons with licensed advanced
  governance (`RBAC`, `OPA`, or multi-party rules) now require an API
  provider (`anthropic`, `openai`, `bedrock`, `vertex`) by default so
  the native in-process approver chain governs every tool call
  (`claudecli.allow_licensed_governance: true` opts out explicitly).
- **Documentation (D3):** Archived historical plans, gap analyses, and
  comparative positioning notes under `docs/archive/` with an archive
  index; updated all cross-references.
- **Verification (P0.7):** Added the `sandbox-smoke` CI job exercising
  real `nsjail` and gVisor `runsc` binaries against
  `internal/tools/sandbox` smoke tests (zero skips allowed).
- **Helm:** Bumped `appVersion` to `v0.0.19`.

## [v0.0.18]

- **Licensing:** rousseau-agent is dual-licensed under Apache-2.0 OR
  MIT from this version, the maintainer's choice to align it with his
  other projects. `LICENSE` now holds the Apache-2.0 text beside
  `LICENSE-APACHE` and `LICENSE-MIT`; `NOTICE`, the README, `CLA.md`,
  `docs/LICENSE-RATIONALE.md`, `docs/COMMERCIAL.md`, the compliance
  docs, `glama.json` and the Helm chart's `licenses` annotation say so,
  and release archives ship both licence texts. Releases v0.0.4 to
  v0.0.17 were published under FSL-1.1-Apache-2.0 and remain under
  those terms; v0.0.3 and earlier stay Apache-2.0 OR MIT.
- **Security:** `golang.org/x/net` moves from v0.60.0 to v0.63.0
  (GO-2026-6866, GO-2026-6860, in its html package) and
  `golang.org/x/crypto` from v0.58.0 to v0.60.0 (GO-2026-5932, its
  openpgp package). govulncheck found neither reachable from rousseau's
  code; both are moved so no affected version resolves. x/sync, x/sys,
  x/term and x/text follow.
- **MCP:** the four `rousseau mcp` tools now carry behaviour
  annotations (read-only, idempotent, closed-world) and an output
  schema, and each call returns `structuredContent` that conforms to
  it beside the unchanged text block. Every description says what the
  tool returns field by field, when to use a sibling tool instead, an
  example for each argument, and how it fails. Tool names, argument names
  and text output are unchanged; `tool_docs_test.go` holds each tool
  to this and checks each structured result against its schema.
- **Docs:** the README said `rousseau mcp` exposes the daemon's tools;
  it exposes recorded sessions and cron jobs, and now says so and
  names the four tools.
- **Security:** the builder image's hashed Python tree moves filelock
  from 4.2.6 to 4.3.2, outside the 30 advisories published against it
  on 2026-12-05 (fixed in 4.2.12 and 4.3.0). The recipe's floor rises
  to `filelock>=4.3.0`; nothing else in the resolved tree changes.
- **Security:** the full runtime image no longer installs Alpine's
  `python3`, `py3-pip`, `pipx` or `sqlite-dev`. They carried High
  findings with no fixed release (python3 3.14.10-r2 CVE-2026-119170;
  sqlite 3.53.4-r0 CVE-2026-119586, CVE-2026-119379, CVE-2026-119374,
  CVE-2026-119373) and nothing in the image needs them. `gnupg` goes
  too: Alpine's `gpg` links the sqlite library, and the image's git
  config signs and verifies with SSH (`gpg.format=ssh`), so the image
  no longer carries `sqlite-libs` at all. GPG keys copied in through
  `host-keys.list` have no `gpg` to use them in this image; the daemon's
  SQLite is `modernc.org/sqlite` inside the static binary, and the
  agent's Python is the mise-managed `python@3.12`, which keeps its own
  pip but is now built without the `sqlite3` module. The `sqlite3`
  command-line tool is gone from the image too; run the SQL in
  `docs/compliance/` on the host against the state volume.
- **Security:** the full runtime image moves npm to 12.2.3, which
  bundles the fixed undici 6.29.1, so the undici replacement step goes.
  The tar copies bundled in npm and pnpm move in place from 7.5.22 to
  7.5.24 (GHSA-ph3c-p786-j4rp), the newest release their ranges accept,
  checked against a recorded SHA-256. The 20 tar advisories fixed only
  in tar 8.x are recorded in `.grype.yaml`, scoped to those two bundled
  copies, until npm and pnpm bundle tar 8.
- **Security:** the builder image's Python tree moves `wcmatch` 8.5.2
  to 11.2 (GHSA-53pm-wgxf-c6qf) through one more lock override, since
  semgrep pins `wcmatch~=8.3`; semgrep's exclude globbing works on it.
- **Security:** the full runtime image moves to `node:22-alpine`
  22.23.5 (Dependabot #281), and the Go AWS SDK, smithy-go and pgx/v5
  take Dependabot's patch releases (#272, #273, #275, #276, #277), as do
  six GitHub Actions (#283).
- **MCP:** `glama.json` and the Glama score badge describe `rousseau
  mcp` (4 read-only tools) ahead of its Glama listing.
- **CI:** the monthly dotfiles pin job pushes its bump branch and
  reports it in the job summary instead of failing on `gh pr create`,
  which the repository does not allow GitHub Actions to run.
- **Security:** Go 1.26.11 everywhere (go.mod toolchain, every
  `setup-go`, the three images' `golang:1.26.11-alpine3.24` builder base
  and `MISE_GO`): GO-2026-6859 in net/http, reported by govulncheck, and
  the go binary CVEs the image scan reports against 1.26.10, are fixed
  in 1.26.11.
- **Security:** the builder image's hashed Python tree
  (`docker/requirements-builder.txt`) floors `filelock >= 4.2.1`
  (GHSA-9vhv-jxww-xfm5, GHSA-567q-5qvw-pf92, GHSA-v4x8-3wr5-3wq8; it pinned
  4.0.12), `virtualenv >= 21.14.13` (GHSA-cx6f-vjhg-g3cc; it pinned 21.14.5)
  and `certifi >= 2026.10.19` (PYSEC-2026-4320; it pinned 2026.7.22), all
  through pre-commit.
- **Security:** the builder image's Python tree moves `mcp` 1.29.0 to
  1.30.0 (GHSA-84m7-p3x7-pcfv, GHSA-5h93-6whr-6q8j, GHSA-rwrf-2pqf-9j8j,
  GHSA-w4fh-qvv9-3v23) and the `opentelemetry` 1.37.0 family to 1.45.2
  (GHSA-xcq7-p3pf-p88h). Every semgrep release up to 1.183.0 pins the
  affected versions exactly, so the lock overrides those pins and pip
  installs it with `--no-deps`; semgrep 1.183.0 scans, traces and serves
  MCP with them. `pre-commit` moves to 4.7.0 and `semgrep` to 1.183.0.
- **Security:** Go 1.26.10 everywhere (go.mod toolchain, every
  `setup-go`, the three images' `golang:1.26.10-alpine3.24` builder base
  and `MISE_GO`): GO-2026-6809, the crypto/x509 intermediate-certificate
  distrust, reached from `observability.StartMetricsServer`, is fixed in
  1.26.10 (2026-10-20, the only fixed 1.26 release).
- **Security:** the runtime image installs npm 12.2.1 and pnpm 12.15.0.
  pnpm 12.15.0 bundles undici 6.29.1 (GHSA-xjj6-f33q-929c); npm 12.2.1
  bundles the fixed brace-expansion, ip-address and http-cache-semantics,
  so their `.grype.yaml` exceptions go. Its undici 6.29.0 is still
  affected and no npm release bundles 6.29.1 yet: `.grype.yaml` scopes
  that one advisory to npm's bundled copy until one does.
- **Dependencies:** folded from Dependabot (#288 to #292):
  `golang.org/x/oauth2` v0.38.0, `open-policy-agent/opa` v1.23.0 (its
  indirect tree moves with it, and `rcrowley/go-metrics` and
  `tchap/go-patricia/v2` leave `go.sum`), `aws-sdk-go-v2` v1.49.0
  (`smithy-go` v1.28.11), `emersion/go-imap/v2` v2.0.0-beta.9 and
  `charmbracelet/bubbles` v1.0.1.
- **Security:** the builder image's hashed Python tree moves `wcmatch`
  from 11.2 to 13.0.1 (Dependabot alert #43, GHSA-5fhc-4v76-7q52 /
  CVE-2026-141598, fixed in 13.0) alongside `bracex` 3.3 to satisfy
  `wcmatch` 13.0.1's `bracex>=3.2.3` requirement. `.grype.yaml` scopes
  `GHSA-fc4x-77cm-c82f` (CVE-2026-127109, `promzard` 4.0.0 bundled in
  `npm` 12.2.3, `fix-state: not-fixed`) to npm's copy so the rule
  expires automatically once an upstream fix ships.
- **Dependencies:** folded from Dependabot (#301 to #307):
  `golang.org/x/crypto` v0.62.0 (`golang.org/x/net` v0.65.0),
  `emersion/go-imap/v2` v2.0.0-beta.10, `node:22-alpine` runtime digest
  `83d923b3c744`, `aws-sdk-go-v2` v1.51.0 (`smithy-go` v1.31.0),
  `aws-sdk-go-v2/config` v1.34.1 (and its AWS indirect modules;
  unused `cenkalti/backoff/v5` leaves `go.mod`),
  `charmbracelet/bubbletea` v1.3.11, and `wcmatch` 13.0.1 / `bracex`
  3.3 in `docker/requirements-builder.txt`.
- Helm chart 0.0.6 tracks v0.0.18 (`appVersion: "v0.0.18"`).

## [v0.0.17]

- **Not fixed yet:** the builder image keeps the MCP Python SDK at
  `1.29.0`, which has unbounded session accumulation in its
  StreamableHTTP transport (GHSA-84m7-p3x7-pcfv, CVE-2026-59951,
  medium). It is only there as a dependency of semgrep, and every
  semgrep release up to `1.181.0` pins `mcp==1.29.0` exactly. The
  builder runs semgrep as a CLI scanner and never starts its MCP
  server, the only code path the advisory affects.
- **Dependencies:**
  - `github.com/anthropics/anthropic-sdk-go` updated to `1.81.0`.
  - `github.com/aws/aws-sdk-go-v2/config` updated to `1.33.9` and
    `service/bedrockruntime` to `1.63.4` (core `1.47.3`, `smithy-go`
    `1.28.5`).
  - `github.com/open-policy-agent/opa` updated to `1.21.2`.
  - `golang.org/x/crypto` updated to `0.58.0` and `golang.org/x/text`
    to `0.43.0`.
  - `goreleaser/goreleaser-action` updated to `7.3.0`.
  - `golang:1.26.9-alpine3.24` and `devcontainers/base` image digests
    refreshed.
- **Tests:** `TestKeyedMutex_SerializesSameKeyAndCleansUp` no longer
  flakes. It checked that unused keys are dropped before the second
  holder had unlocked.
- Helm chart 0.0.5 tracks v0.0.17 (`appVersion: "v0.0.17"`).

## [v0.0.16]

- **`install.sh` accepts signed releases again.** With cosign on
  `PATH`, the installer verifies `checksums.txt.sig` against
  `checksums.txt.pem` and refuses a release missing either. No release
  has shipped the `.pem` (v0.0.11, v0.0.14 and v0.0.15 included): the GoReleaser
  `signs:` entry never set `certificate`, so `${certificate}` expanded
  to nothing and cosign wrote no certificate file. The entry now names
  `${artifact}.pem`, which GoReleaser uploads with the signature.
  To install v0.0.15 or earlier with cosign present, set
  `ROUSSEAU_SKIP_COSIGN=1`.
- **The container starts again.** v0.0.14 and v0.0.15 refuse to run bash until
  `tools.bash.sandbox` is chosen, the image ships neither nsjail nor
  gVisor, and `ROUSSEAU_TOOLS_BASH_SANDBOX_ALLOW_UNSANDBOXED` was
  ignored: viper only reads environment variables for keys it has a
  default for, and these had none. Both `tools.bash.sandbox.kind` and
  `tools.bash.sandbox.allow_unsandboxed` now have defaults, so the
  variables work, and the refusal names the variable. The shipped
  `rousseau-agent.container` sets the opt-in: bash runs inside the
  container, which is the boundary (rootless, no capabilities, seccomp,
  read-only rootfs, its own network namespace). A v0.0.14 or v0.0.15 install can
  set `tools.bash.sandbox.allow_unsandboxed: true` in a mounted
  `config.yaml` instead.
- **WhatsApp recovers from a failed reconnect.** After three missed
  keepalives the bridge drops the socket and dials again; if that one
  dial failed (a DNS timeout on 2026-10-13), nothing tried again, since
  no socket means no keepalive loop, and the session still read as
  connected, so `rousseau health whatsapp` stayed green and Quadlet's
  `HealthOnFailure=kill` never fired. The daemon sat deaf for two days.
  The reconnect now retries (5s, 15s, 30s, then every minute) until a
  dial succeeds or the client stops, and the session reads as down
  until WhatsApp confirms the new connection. The keepalive code moves
  to `whatsapp/keepalive.go`, taking `client.go` under 500 lines.
- The Discord transport now fetches attachments only from
  `https://cdn.discordapp.com` and `https://media.discordapp.net`.
  The URL comes from the gateway payload; before, the daemon fetched
  whatever URL it held.
- Discord and Slack check a download URL with one anchored pattern
  (`transport.FetchPattern`: exact scheme, exact host, then a path)
  right before the request. Slack already refused other hosts, but its
  parse-and-compare helper is not a check CodeQL's request-forgery
  query recognises, so the alert stayed open on safe code.
- **Both Quadlet units run podman's init** (`RunInit=true`). The daemon
  and `sleep infinity` were PID 1 and never reaped the git and timeout
  processes claude's tools leave behind; a day of use left dozens of
  zombies.
- **Logs keep their level.** `rousseau-agent.container` uses
  `LogDriver=passthrough`. The journald driver files all of stderr at
  error priority, and slog writes to stderr, so every INFO line showed
  under `journalctl -p err`. Read logs with
  `journalctl --user -u rousseau-agent`; `podman logs` no longer shows
  them.
- `docker/README.md` covers giving the agent GitHub access: a
  fine-grained token without Workflows permission stored as a podman
  secret, and `claudecli.env_passthrough` for `GH_TOKEN`,
  `GITHUB_TOKEN` and `GIT_CONFIG_*`, without which claude's scrubbed
  environment hides both the token and the git identity. It also covers
  mounting `config.yaml` read-only and raising `agent.turn_timeout` for
  long coding turns.
- The container release builds the multi-arch manifest's arguments as
  bash arrays instead of unquoted `$(...)`, clearing the two shellcheck
  warnings actionlint reported. The arguments are unchanged.
- CI now fails on a non-test Go file over 500 lines unless it is in
  `.file-size-baseline.txt`, and on a baselined file that grows
  (`make filesize`). `internal/config/config.go` (1,360 lines) and
  `internal/transport/discord/client.go` (567) are split by concern
  into files of their own package; nothing else changed. 17 older
  files are baselined.
- Helm chart 0.0.4 tracks v0.0.16.

## [v0.0.15]

- **Dependencies & Supply Chain**:
  - `github.com/anthropics/anthropic-sdk-go` updated to `1.79.0`.
  - `github.com/aws/aws-sdk-go-v2/config` updated to `1.33.7`.
  - `github.com/aws/aws-sdk-go-v2/service/bedrockruntime` updated to `1.63.2`.
  - `github.com/aws/smithy-go` updated to `1.28.4`.
  - `anchore/sbom-action` updated to `0.24.3`.
  - `actions/upload-artifact` updated to `7.0.2`.
  - `actions/download-artifact` updated to `8.0.2`.
  - `devcontainers/base` updated to digest `0b997af`.
- Helm chart 0.0.3 tracks v0.0.15 (`appVersion: "v0.0.15"`).

## [v0.0.14]

- **Release binaries are back.** The v0.0.13 tag published its container
  images, but the binary release stopped at signing: the workflow had
  picked up cosign 3, which ignores the `--output-signature` and
  `--output-certificate` flags our GoReleaser config uses. The release
  job now installs cosign 2.5.2, the version v0.0.11 signed with, so
  `checksums.txt.sig` and `.pem` are produced as `install.sh` expects.
  The v0.0.13 code and images are unchanged; v0.0.14 adds the binaries.
- otel modules move to 1.47.0 and `golang.org/x/crypto` to 0.57.0.
  Dependabot now groups otel, `golang.org/x` and Docker updates into
  one PR each, and holds new Go minor and Node major base images for a
  deliberate update.
- **Built with Go 1.26.9 and `golang.org/x/net` 0.60.0.** govulncheck
  flagged the `net/http` fix in Go 1.26.9 and GO-2026-6617 in
  `x/net`; the toolchain line, every workflow and the image bases move
  to 1.26.9, so v0.0.14 binaries and images carry both fixes.
- Helm chart 0.0.3 tracks v0.0.14.

## [v0.0.13]

### Security

Fixes from the 2026-10-08 security audit.

- **Recall is scoped to the sender (High).** Automatic recall searched
  every session and put other senders' titles and snippets into the
  current sender's system prompt, where the model could repeat them.
  Recall now searches only sessions whose sender equals the current
  session's sender (local `rousseau chat` sessions form their own
  scope), and recalled text is wrapped in an untrusted-data fence the
  snippets cannot close. Vector recall returns nothing unless it can
  check each hit's owner. **API change:** `RecallSearcher.Search` (and
  `pkg/state/sqlite`'s `RecallSearcher`) now takes the sender; stores
  gain `SearchScoped`.

- **Email sender authentication can no longer be forged (High).** The
  Authentication-Results gate accepted any header carrying
  `dkim=pass`, including one the sender wrote, and was off by default,
  so a forged `From:` of an allowlisted address got a full agent turn.
  Only headers whose authserv-id is `email.trusted_authserv_id` now
  count, and only the topmost of them; DMARC decides when present.
  **Breaking:** an email allowlist without
  `require_authentication_results` + `trusted_authserv_id` refuses to
  start (exit 78); `email.insecure_trust_from: true` keeps the old
  behaviour for test inboxes. `rousseau doctor` reports the state.

- **Multi-party approval no longer bypasses policy (High).** For a
  tool covered by a multi-party rule, the vote replaced the inner
  approver chain, so RBAC, OPA, the risk judge and pattern deny rules
  never ran, and voters saw only the tool name. The inner chain now
  runs first and a deny ends the request; requests carry a digest and
  summary of the exact input. **Chat change:** `/pending` lists open
  requests and `/approve <token> <digest>` must quote the first 8
  characters of the input digest. The audit record gains
  `input_sha256` and `input_summary`.

- **The claude CLI no longer inherits the daemon's secrets (Medium).**
  The claude child process got the daemon's full environment (every
  channel token and provider key) while running its own Bash tool, so
  a prompt injection could read them with `env`. It now gets the
  envscrub baseline plus `ANTHROPIC_*`, `CLAUDE_*`, and proxy and CA
  settings. **Breaking for some setups:** variables claude's own MCP
  servers or Bedrock/Vertex modes need (e.g. `AWS_*`, `GOOGLE_*`) go in
  `claudecli.env_passthrough`.

- Tool error text is now capped like tool output
  (`agent.max_tool_output_bytes`), so a tool that echoes a large body
  into its error cannot flood the context.

- **Daemon file tools are confined to a workspace by default
  (Medium).** With `tools.fs.root` unset, read, write, edit and grep
  could reach all of `$HOME` except a short deny list. The daemon now
  defaults the root to `$XDG_DATA_HOME/rousseau/workspace` (interactive
  `rousseau chat` is unchanged). The deny list adds GitHub CLI, gcloud,
  Azure, npm, PyPI and Cargo credentials, `pass`, shell histories and
  the audit chain key; a new write-only list blocks shell start-up
  files, systemd user units, autostart entries, `~/.local/bin`,
  LaunchAgents and any `.git/hooks` path. Matching is case-insensitive
  on macOS and Windows. **Breaking:** set `tools.fs.root: "/"` to keep
  unrestricted daemon file tools.

- The Gmail send tool rejects CR/LF in `to`, `subject` and `from`,
  parses addresses, and RFC 2047-encodes the subject, so a model-
  supplied subject can no longer inject a hidden `Bcc:` header
  (Medium).

- **grep stays inside the guard (Medium).** Only grep's starting
  directory went through the guard; the walk then descended freely (a
  search from `$HOME` read `~/.ssh`) and opened symlinked files that
  pointed out of the workspace. Every directory and file is now
  checked, symlinks, FIFOs and devices are never opened, and total
  output is capped at 64 KiB (512 bytes per line). `read` no longer
  blocks when pointed at a FIFO.

- Bash output is capped while the command runs (1 MiB) instead of
  after it finishes, and a timeout kills the whole process group, so a
  backgrounded child can neither keep the call blocked nor survive it.
  Applies to direct execution and the sandbox backends.
- `spawn_subagent` can only lower operator limits: the model's token
  budget and concurrency are clamped to the operator's, the task count,
  turns and timeout are enforced server-side, and a task's system text
  is appended to the parent's prompt instead of replacing it.
- MCP: tools with invalid names (outside `[A-Za-z0-9_.-]{1,64}`) are
  skipped; descriptions are capped at 2 KiB, schemas over 64 KiB fall
  back to the permissive schema, and error bodies in tool errors are
  capped at 4 KiB. A server line over the 1 MiB limit, or a server that
  exits, now fails pending and later calls at once instead of after the
  request timeout.

- **File tools cannot be raced out of the workspace (Medium).** read,
  grep, write and edit now open and write beneath the workspace root
  through Go's `os.Root`, so a directory swapped for a symlink between
  the path check and the file operation (for example by a bash loop)
  cannot redirect a read or a write outside the root. Writes are
  atomic (temp file, sync, rename), keep an existing file's
  permissions, refuse read-only files, and create a missing root
  0700. `edit` reads with the same size cap and regular-file check as
  `read` (L-4).

- **Outbound integration tools need approval by default (Low).** With
  no approver configured (`allow_all`), the daemon ran tools that send
  data to third parties (GitHub issues and comments, Gmail send,
  Calendar events, Slack posts and reactions, Linear writes, every
  Composio action) without asking. They are now denied unless an
  approver allows them; `agent.approver.allow_outbound: true` restores
  the old behaviour. `rousseau doctor` and `rousseau evidence` report
  the posture. `a2a_dispatch` is outbound too; MCP tools are not yet
  classified.

- **gVisor counts as a sandbox only with filesystem isolation
  (Medium).** The gVisor backend ran `runsc do` with the host's `/` as
  the container root, so bash commands could read `$HOME` and every
  secret on the host while the daemon reported itself sandboxed. Each
  run now gets a private root holding only the configured read-only
  and writable mounts, with writes kept in a memory overlay. A mount of
  `/`, `$HOME` or a parent of `$HOME` is refused at start-up and on
  every run. **Breaking:** runsc release-20250611.0 or later is
  required, and writes to gVisor `writable` paths no longer reach the
  host.

- **Group conversations are off by default and get their own sessions
  (Medium).** In a Telegram group, Slack channel, Discord server,
  Signal group, Matrix room or iMessage group chat, the agent answered
  an allowlisted member from that member's private session, so its
  history, recall and tool output reached every member. Group messages
  are now ignored, control verbs included, unless
  `<transport>.allow_groups: true` is set. When it is, each (sender,
  conversation) pair gets its own session and turn, so private history
  never reaches a group. Turns in a group are not resumed after a
  restart. **Breaking:** bots used in groups need `allow_groups: true`.

- **Email ignores auto-replies and bounces (Low).** An out-of-office
  reply or a bounce from an allowlisted address started an agent turn,
  and the agent's reply could start another, in a loop. Mail with
  `Auto-Submitted` (other than `no`), `Precedence: bulk|list|junk|
  auto_reply`, `List-Id` or `List-Unsubscribe`, or from
  `MAILER-DAEMON`/`postmaster`, is now dropped, and replies carry
  `Auto-Submitted: auto-replied`. The body given to the agent is the
  first `text/plain` MIME part, decoded and capped at 256 KiB, instead
  of the raw message source.

- **SSO login is bound to the handle, single-use and DM-only
  (Medium).** `/login` bound any handle that pasted a valid token, so
  a token seen in a group, a log or a screenshot signed its finder in
  as the token's owner, and an issuer's tokens for any other client
  were accepted when no audience was set. Now a token whose transport
  claim names a handle binds only that handle, each token signs in
  once (keyed on `jti`, or a digest of the signed input, in a new
  `sso_spent_tokens` table on SQLite and Postgres), and `/login` in a
  group binds nothing. **Breaking:** `sso.oidc.audience` is required;
  `sso.oidc.allow_any_audience: true` is the explicit opt-out.

- **Pattern rules match canonical, per-field input (Medium).** Deny
  patterns matched the raw JSON text, so `{"command":"rm -rf /"}`,
  a repeated key or a differently cased key ran a denied command.
  Tool input is now canonicalised (escapes decoded, keys unique and
  case-folded, numbers exact) before rules and tools see it, input
  with repeated keys is denied, and a rule can match one `field`,
  fully anchored. Allow rules match the tool name exactly.
  `rousseau doctor` warns on unanchored allow patterns.

- **Hook-rewritten input is approved again (Medium).** A PreToolUse
  hook that answered "modify" replaced the input after approval, and
  a later hook's deny could be lost. Rewritten input now goes back
  through the approver, a deny from any hook wins, a rewrite that is
  not valid JSON is denied, and `hooks[].fail_closed: true` denies
  when a hook fails or times out. Hook timeouts are now enforced when
  a hook's child keeps its output open.

- **Log redaction catches every secret (Medium).** The redacting log
  handler stopped at the first matching rule, skipped the log message
  and matched `LogValuer` attributes before resolving them, and it
  missed current token formats. Every rule now runs over attribute
  values and the message, values are resolved first, and rules cover
  OpenAI project/service keys, Slack `xoxp-`/`xoxe-`, GitHub
  `gho_`/`ghs_`/`ghu_`/`ghr_`, Telegram bot tokens, Google `ya29.`
  tokens, Bearer headers, PEM private keys and URL passwords.

- **Bot tokens and passwords stay out of logged URL errors (Medium).**
  Telegram puts the bot token in the request path and BlueBubbles the
  password in the query, and a network error quoted the full URL into
  the log. Those URLs are now redacted in every request error.

- **Error details and secrets stay out of chat (Low).** Cron failures,
  failed turns and failed tools posted the full error, which can carry
  child-process output, into chat. Chat now shows "failed (ref …)"
  and the log holds the detail under the same ref. Progress bullets
  pass through the redactor. `rousseau doctor` redacts every Postgres
  DSN form, keyword and query-string passwords included (L-11).

- **Transport input checks (Info).** Every transport marks direct
  conversations (`IncomingMessage.IsDirect`). Telegram drops messages
  sent as a channel or by an anonymous group admin, which share one
  sender ID across Telegram (I-1). Signal refuses attachment IDs that
  are paths (S-12). Slack sends its bot token only to
  `https://files.slack.com`, refuses cross-host redirects and treats
  an oversized file as an error (S-13).

- **/link needs confirmation and /unlink needs ownership (Low).** Any
  sender could `/link` a handle they did not control to their identity
  or `/unlink` someone else's handle. `/link <transport>:<sender>` now
  issues a six-digit code, valid 10 minutes, that the target handle
  must send back with `/confirm <code>`; a wrong code cancels the
  request. `/unlink` only removes a handle linked to the caller's own
  identity, and both reject unknown transports.

- **Strangers get no replies (Low).** A sender outside the allowlist
  got answers from control verbs (`/status`, `/cancel`), rate-limit
  notices and some command errors, which confirmed the bot existed.
  Everything now stays silent for them except `/login` when SSO is on.
  `/logout` without a binding replies "not signed in" and writes no
  audit record.

- **The release image no longer runs a second repository's code
  (High).** `docker/Dockerfile` ran `chezmoi init --apply` against the
  dotfiles repository's `main` branch at build time, so whatever was
  there, `run_` scripts included, executed inside every signed and
  attested image, and builds were not reproducible from the tag. The
  release image now gets a reviewed `.gitconfig` instead and ships no
  chezmoi. The dev image (`Dockerfile.builder`) fetches the dotfiles at
  a pinned commit with checksum checks; `scripts/dotfiles-pin.sh` and a
  monthly workflow keep the pin current.

- **A2A tasks belong to the peer that sent them (Medium).** Only
  `POST /tasks` recorded the authenticated peer; `/message:send` and
  JSON-RPC fell back to the body's `from_agent`, so a token holder
  could act as any other peer, and any peer could read, follow or
  cancel another's task. Every route now records the authenticated
  peer as the task owner, other peers get 404, and a reused task ID is
  refused (409) instead of replacing the running task.

- **The A2A agent card is signed only for a configured URL (Medium).**
  The card URL came from `Host` / `X-Forwarded-Host` and was signed
  with the operator's key, so a forged header got a validly signed
  card pointing at an attacker. Cards are signed only when
  `a2a.server.public_url` is set and always advertise it; forwarded
  headers count only from `a2a.server.trusted_proxies`. **Breaking:**
  without `public_url` the card is served unsigned.

- **A2A and SCIM listen on loopback unless TLS is configured
  (Medium).** The A2A server listened on `:8443` in plaintext with no
  body or idle timeouts and no limit on concurrent tasks. The default
  bind is now `127.0.0.1:8443`; a non-loopback A2A or SCIM bind without
  `tls_cert_file` + `tls_key_file` refuses to start unless
  `allow_plaintext: true`. Requests get read and idle deadlines, and a
  peer may run 4 tasks at once (32 in total, `max_inflight_per_peer` /
  `max_inflight`); more get 429. **Breaking:** off-host plaintext
  binds no longer start.

- A2A hardening (Low): bearer tokens are kept only as SHA-256 digests
  and compared in constant time; peers and `/readyz` get "failed (ref
  …)" instead of internal error text; a client that trusts publisher
  keys no longer falls back to the unsigned legacy card on a 404; the
  default artifact fetcher refuses loopback, private, link-local
  (cloud metadata) and CGNAT addresses and ignores proxy variables.

- **Release pipeline (Medium).** `install.sh` refuses to install when
  a release's signature is missing (`ROUSSEAU_SKIP_COSIGN=1`
  overrides) and accepts only this repository's `release.yml` at the
  exact tag as signer, not any fork. `container-release` jobs get only
  the permissions they use. The DCO exemption for Dependabot keys on
  the PR opener's account, not a free-text author name. Dispatch
  inputs reach workflow scripts as validated environment variables
  instead of being pasted into them. Release builds no longer restore
  caches written by main or PR runs.

- **Provenance covers what is shipped (Low).** SLSA provenance
  attested four binaries a separate workflow rebuilt, never the
  archives on the release page. `release.yml` now attests the
  GoReleaser archives themselves, checked against `checksums.txt`;
  `slsa.yml` is removed. Image bases are pinned by multi-arch digest,
  toolchains by exact version, builder Python packages by hash, and
  Dependabot watches the Dockerfiles.

- **Helm chart tracks the release (Low).** The chart's appVersion was
  v0.0.3, the default full image ran under the distroless UID, the
  probes hit a metrics port the daemon never opened, and the mounted
  config was never read. The chart is now 0.0.2 for v0.0.13, defaults
  to the distroless image (`image.flavour`), sets `metrics_addr` and
  `--config`, and has an optional NetworkPolicy; a release fails if
  appVersion does not match the tag. **Breaking:** the full image
  needs `image.flavour=full` and UID/GID 1000.

- **Audit chain v2 (Low).** Chain fields were joined with a NUL byte,
  so two different records could hash alike, and an exported boot
  record could never verify. New records use a length-prefixed,
  versioned encoding with canonical detail JSON; existing v1 chains
  still verify. `rousseau audit verify <file>` checks an OTLP-JSON
  export from a SIEM or collector.

- **The audit chain key must be owner-only (Low).** A key readable by
  group or others now stops startup; the configured key file and
  `$XDG_STATE_HOME/rousseau` are denied to file tools; `rousseau
  evidence` fingerprints the key the daemon actually uses.
  **Breaking:** `chmod 0600` the key (podman secrets: `mode=0400`).

- Erasure and search (Low): `session delete-by-sender` also clears the
  interrupted-turn journal on both drivers and lists SQLite migration
  backups that still hold the erased data. Recall quotes each search
  term, so words like `don't` no longer break it. Session search and
  the MCP session tools clamp limits to 1..200 (default 20); the MCP
  list tool no longer returns every session when no limit is given.
  Skill signatures are checked over the bytes that were loaded, not a
  second read of the file.

- **Sign-in and approval (Low).** The OAuth loopback flow uses PKCE,
  ignores stray callbacks and no longer logs the auth URL. OIDC keys
  are used only for their declared `alg` and `use`, discovery and JWKS
  are capped at 1 MiB, `jwks_uri` must be https on the issuer's host
  (or `sso.oidc.jwks_allowed_hosts`), and failed refreshes back off
  while the last good keys keep working. Tool calls the claude CLI
  makes are judged as the user whose turn caused them, and a stalled
  toolgate client times out. Multi-party rules can name
  `approver_groups`; only members may vote. An expired licence now
  switches licensed features off at runtime and sets
  `rousseau_license_valid` to 0.

### Phase 1: trust and cost (2026-10-06)

Security and correctness work from the October 2026 audit. Three
entries change behaviour for existing deployments.

- **BREAKING: unattended daemons refuse to start with an unsandboxed
  bash tool** unless `tools.bash.sandbox.allow_unsandboxed: true` (or
  a sandbox kind) is set. Same refusal shape as `claudecli.permission_mode`.
- **BREAKING: subprocess environment is scrubbed.** bash commands,
  sandbox backends and MCP servers inherit only PATH, HOME, locale,
  TERM and scratch-dir variables. Name extra variables (or `PREFIX*`)
  in `tools.bash.env_passthrough` / `mcp.clients.<name>.env_passthrough`.
- **BREAKING: Telegram identity is the sending user, not the chat.**
  Group allow-lists keyed by chat id must switch to user ids. Private
  chats are unaffected. A2A sessions are keyed by the authenticated
  peer (`a2a/tok:<fingerprint>`), not the body's `from_agent`.
- File tools (`read`, `write`, `edit`, `grep`) are confined by a
  symlink-resolved deny list (daemon config and state, `~/.ssh`,
  `~/.gnupg`, `~/.aws`, `~/.kube`, `~/.docker`, `~/.claude`, `/proc`,
  `/sys`, `/dev`) and an optional workspace root (`tools.fs.root`,
  `tools.fs.deny`). `read` refuses non-regular files and caps at 4 MiB.
- Prompt caching is now active on the Anthropic provider; tool
  schemas forward `required` and other JSON-Schema keywords.
- `${VAR}` references in config are expanded (unset is an error); an
  explicit `--config` path that does not exist is an error; config
  failures exit 78.
- Unknown tool names and mid-tool cancellation produce tool_results
  instead of leaving a dangling `tool_use`; each tool execution is
  bounded by `agent.tool_timeout` (default 10m) and its output capped at
  `agent.max_tool_output_bytes` (default 64 KiB) with a truncation marker.
- Session compression also triggers on an estimated prompt size
  (`agent.compression.trigger_tokens`, default 120000), so a few
  messages carrying large tool outputs are condensed before they
  overflow the context window.
- `rousseau evidence` emits a compliance evidence pack: build stamp,
  config hash and summary, licence state, audit-chain head and HMAC key
  fingerprint, effective controls, retention settings, the doctor
  report and, with `--daemon`, readiness and `rousseau_*` metrics, with
  each field mapped to the EU AI Act, GDPR, DORA, SOC 2 and HIPAA
  articles in `docs/compliance/`. The pack holds no secrets.
- MCP client: `tools/list` follows `nextCursor`, so servers that page
  their tools no longer lose everything after the first page; a `ping`
  from the server is answered and other server requests get "method
  not found" instead of silence; and a tool result with `isError`
  passes the server's error text to the model instead of a generic
  "server reported error".
- MCP client speaks protocol revision 2026-07-28: it probes each server
  with `server/discover` and, when the server answers, sends the version
  and client info in every request's `_meta` with no `initialize`.
  Other servers fall back to `initialize`, now offering 2025-11-25 and
  accepting 2025-06-18, 2025-03-26 or 2024-11-05; any other negotiated
  version is refused. Abandoned requests send `notifications/cancelled`.
- MCP server (`rousseau mcp`) speaks protocol revision 2026-07-28: it
  answers `server/discover`, serves requests that carry the version in
  `_meta` without `initialize` (results marked `resultType: complete`,
  `tools/list` with cache hints), and refuses other stateless versions
  with -32022 and the supported list. `initialize` now echoes the
  client's version when it is 2025-11-25, 2025-06-18, 2025-03-26 or
  2024-11-05 instead of always answering 2024-11-05. Unknown
  notifications are no longer answered with an error.
- Durable turns: the agent saves the session after every complete
  iteration, and the router saves the sender's message before the turn
  and the session after a failed, timed-out or cancelled turn. Before,
  only a successful turn was saved, so a failure lost the message and
  every tool call that had already run. The restart notice now lists
  the tool calls that ran before the interruption, read from that
  checkpoint.
- `agent.resume_interrupted` (off by default) continues a turn a
  restart cut off from its last checkpoint and delivers the reply,
  marked as resumed; a turn that had finished but whose reply was never
  delivered is re-sent without a model call. If resuming fails, the
  sender gets the notice listing what had run.
- The provider router (`provider: router`) now streams: a turn is
  streamed from the routed child, and a child without streaming is
  replayed as one text delta. Before, routing turned token streaming
  off for every provider behind it.
- The Postgres driver now supports GDPR erasure (`session
  delete-by-sender`, with bare-identifier resolution), `state.session_ttl`
  retention, and the interrupted-turn journal, which were SQLite-only.
  `reliability` and `eval` read and write persisted samples on either
  driver.
- Transports carry the conversation, message and thread ids of each
  inbound message (`IncomingMessage.Conversation/MessageID/Thread`);
  Slack and Telegram answer inside the thread or topic the message came
  from, email replies thread under the inbound Message-ID with a
  "Re: " subject, and Signal group messages are answered in the group
  instead of by direct message. Replies longer than a platform cap are
  split into several messages (Telegram 4096, Discord 2000, Slack
  4000, Matrix 32 KiB, WhatsApp 60000) instead of being rejected.
- OIDC requires `exp` and `iss`; unknown-kid JWKS refreshes are
  rate-limited; a missing audience logs a startup warning.
- Audit egress is hash-chained by default with a generated HMAC key
  (`$XDG_STATE_HOME/rousseau/audit-chain.key`).
- `/readyz` on the metrics listener follows the transport link state;
  Helm readiness uses it; the full image has a `HEALTHCHECK`.
- New metrics: `rousseau_license_valid`,
  `rousseau_license_expires_timestamp_seconds`,
  `rousseau_audit_egress_*`. Spans for `agent.turn`,
  `provider.complete` and `agent.tool`; trace context propagates to
  A2A peers.
- MCP client stdin writes are serialised; WhatsApp joins in-flight
  work on shutdown; A2A tasks are evicted after `TaskRetention`;
  transport response bodies are bounded.
- nsjail backend: corrected flag spellings, minimal read-only root,
  `--keep_env`; smoke tests run when the binary is present.
- Email: `email.require_authentication_results` drops mail without a
  `dkim=pass` for the From domain (off by default, warns when off).

## [v0.0.12]

No `v0.0.12` tag was cut (decision D9): the MCP 2026-07-28, evidence
pack and durable-turns work merged in PR #227 shipped inside `v0.0.13`.

## [v0.0.2] to [v0.0.11]

Roadmap Wave 1 to Wave 4 delivery, coverage hardening, DCO adoption and
operator UX polish across tags `v0.0.2` through `v0.0.11`.

### Added - Wave 1 (unblock credibility)

- **MCP client** (`internal/mcp/client`) — consume tools from
  external MCP servers (github, playwright, postgres, filesystem, …)
  by declaring them under `mcp.clients` in `config.yaml`. Stdio
  transport shipped; SSE / HTTP follow-ups.
- **spawn_subagent tool** — registers the existing
  `subagent.Spawn` primitive as a model-callable tool with a
  structured JSON summary output.
- **Container-release workflow** (`.github/workflows/container-
  release.yml`) — publishes both `full` and `distroless` images to
  ghcr.io on tag, cosign-signed with SLSA build attestations.
- **Benchmark harness** (`test/benchmarks/`) — SWE-Bench Verified,
  Aider Polyglot, and Terminal-Bench runners behind `//go:build
  bench`; weekly CI workflow uploads JSON artefacts.
- **`docs/compatibility.md`** — pkg/ vs internal/ stability
  contract; version-bump-neutral (per project convention every
  release increments by +0.0.1).

### Added — Wave 2 (Hermes-parity)

- **Voice-note transcription** (`internal/media/audio`) — Whisper.cpp
  local backend + OpenAI Whisper API fallback + Noop for tests.
  Wired end-to-end into WhatsApp (baseline), Telegram, and Discord —
  audio-only messages route through the transcriber and are delivered
  to the handler as normal text. Signal / iMessage / Matrix carry the
  same `Transcriber` config surface (uniform operator knob) with
  per-protocol audio-detection landing in v0.0.3.
- **Identity resolver** (`internal/identity` +
  `internal/state/sqlite/identity.go`) — maps
  `<transport>:<sender>` pairs to a stable identity so a
  conversation can span WhatsApp → Slack → email. Chat commands
  (`/whoami`, `/link`) in a follow-up.
- **Per-session cost telemetry** (`internal/pricing` +
  `internal/state/sqlite/session_costs.go` + `internal/state/sqlite/
  cost_recorder.go`) — records every completion's usage + estimated
  USD cost; `rousseau session cost [session-id]` CLI (with
  `--group-by`, `--since`, `--json`).
- **Prompt-cache instrumentation** — Anthropic adapter now sets
  1-hour TTL on system+tools and 5-minute TTL on messages (matches
  2026 caching guidance); `rousseau_prompt_cache_tokens_total`
  Prometheus counter split by type + TTL bucket for hit-ratio
  charts.

### Added — Wave 3 (differentiators)

- **Multi-model routing** (`internal/llm/router`) — new
  `provider: router` selects a child provider per request based on
  configurable rules (message length, tool-use count, session-id
  prefix). Emits `rousseau_router_decisions_total` metric.
- **Lifecycle hooks** (`internal/agent/hooks`) — external scripts
  fire at `pre_tool_use` / `post_tool_use` / `pre_turn` /
  `post_turn` / `on_error`. Deny verdict blocks the operation with
  a synthetic error surfaced to the model. Fail-open on hook errors.
- **Signed skills** (`internal/skills/verify.go`) —
  `SSHKeygenVerifier` verifies skill files via `ssh-keygen -Y
  verify` against an OpenSSH allowed-signers file. Strict mode
  drops unsigned skills; non-strict logs a WARN.
- **Bundled skills** (`skills/`) — starter set (`git-rebase`,
  `review-diff`, `whatsapp-transcript-summary`, `podman-quadlet`)
  copied into the container image at `/etc/rousseau/skills/`;
  user-drops under `~/.local/share/rousseau/skills/` still win.
- **Sandbox scaffold** (`internal/tools/sandbox` +
  `docs/security/sandbox.md`) — `none` backend fully shipped;
  `gvisor` / `nsjail` scaffolds wire the argv but need runtime
  binaries on PATH; `firecracker` scaffold-only.
- **A2A protocol runtime** (`internal/a2a`, `internal/a2a/server`,
  `internal/a2a/client`, `docs/a2a.md`, `examples/embed-a2a`) —
  HTTP/JSON server with SSE task streaming
  (`GET /.well-known/agent-capabilities`, `POST /tasks`,
  `GET /tasks/{id}`, `GET /tasks/{id}/events`,
  `POST /tasks/{id}/cancel`), bearer-token auth allowlist, in-memory
  task store with bounded history-replay so late SSE subscribers
  don't lose events, plus a matching client that `SubmitTask` →
  drains updates on a channel until terminal Status.

### Added — Wave 4 (moonshot scaffolds)

- **Letta-style memory runtime** (`internal/memory/letta` +
  `docs/memory-letta.md`) — in-memory `Store` (`NewMemoryStore`)
  implementing byte-budgeted core memory with auto-demotion of the
  oldest facts into substring-ranked archival memory on `WriteCore`.
  Persistent SQLite/vector backend still deferred (`NewSQLiteStore`
  returns `ErrScaffold`).
- **Plan-mode runtime** (`internal/agent/plan` +
  `docs/plan-mode.md`) — `Executor.Run` / `Rewind(n)` / `Resume`
  driving a Plan step-by-step with per-step approval gates and
  checkpoint recording. `MemoryCheckpointStore` ships as the
  default backend; SQLite persistence + the `/plan` chat command
  are follow-ups.
- **Workspace resolver runtime** (originally `internal/tenant` +
  `docs/multi-tenant.md`; renamed in v0.0.3 to `internal/workspace` +
  `docs/workspaces.md` — see ROADMAP §2.5) — `NewMapResolver([]Config)` →
  `Registry` with three allowlist patterns (exact
  `<transport>:<sender>`, transport-agnostic `<sender>`, catch-all
  `*`) + `ConfigFor(id)` / `All()` accessors for downstream
  per-workspace credentials + approver rules.

### Coverage

- `pkg/*` façade packages moved from 0% test coverage to 91.7%.
- Every new package ships with race-clean, `vet`-clean tests.

### Fixes

- `slsa.yml` example-verification comment referenced `v0.1.0` (a
  version that only comes after v0.0.999 per the project's
  monotonic +0.0.1 policy); corrected to `v0.0.1`.
- **Quadlet restart policy** (`docker/rousseau-agent.container`) —
  `Restart=on-failure` → `Restart=always`. whatsmeow exits cleanly
  (`status=0`) when its WhatsApp session is displaced
  (`StreamReplaced`, stream-end frame), which `on-failure` doesn't
  match, so a displacement left the bridge dead until manual
  restart. Now auto-recovers in ~10s. Rate-limited by
  `StartLimitBurst=5` / `StartLimitIntervalSec=600` so a genuinely
  broken image surfaces as `failed` in `systemctl status` rather
  than spinning silently.

### Licensing

- **Core relicensed to
  [FSL-1.1-Apache-2.0](https://fsl.software/FSL-1.1-Apache-2.0.template.md)**
  (Functional Source License, Version 1.1, Apache 2.0 Future
  License). Each version automatically transitions to Apache 2.0
  on the second anniversary of its release — the same fair-source
  pattern Sentry adopted. Rationale: block the hyperscaler-fork
  attack that forced HashiCorp / Elastic / MongoDB / Sentry to
  relicense under commercial pressure. Migration executed at
  ~1 GitHub star, when the cost is negligible.

  Versions v0.0.3 and earlier remain under the original Apache-2.0
  OR MIT dual license. `LICENSE-APACHE` and `LICENSE-MIT` are
  preserved in the tree as evidence of those historical terms.
  New versions ship under FSL-1.1-Apache-2.0 (see `LICENSE`). Full
  reasoning in `docs/LICENSE-RATIONALE.md`.
- **Contributor License Agreement adopted (Developer Certificate
  of Origin).** Every commit must carry a `Signed-off-by:` trailer
  (`git commit -s`). CI enforces via
  `.github/workflows/dco.yml`; the check emits paste-ready
  remediation commands on failure. Full text of the DCO
  attestation, corporate-contribution guidance, and rationale for
  DCO over a copyright-assignment CLA in `CLA.md`.

### Housekeeping

- `.gitignore` excludes `test/benchmarks/results/`.
- `docs/compatibility.md` documents the stability contract for
  `pkg/`, CLI flags, config schema, container tags, MCP protocol,
  providers, transports, metrics, and on-disk formats.
- **`make deploy`** — one-command update pipeline for the Quadlet
  daemon: rebuilds `localhost/rousseau-agent:local`, runs
  `systemctl --user restart rousseau-agent.service`, polls for
  `is-active`, then execs `rousseau version` inside the container
  to confirm the new binary is live. Replaces the previous
  three-step `make image && systemctl --user restart … && podman
  exec … version` incantation. Podman-only; guards on the unit
  being installed.

## [v0.0.1]

Marks the first cut of `rousseau-agent` with a versioned, attested
release artefact. Every capability listed here already existed on
`main`; this tag freezes it into a downloadable, verifiable bundle.

### Provider surface (LLM)

- Anthropic Messages API, with prompt-cache breakpoints on system
  prompt + tools (1-hour TTL) and last message (5-minute TTL)
- OpenAI Chat Completions (also drives OpenRouter and Ollama presets)
- Google Vertex AI with OAuth2 (service account or ADC)
- AWS Bedrock (Anthropic and Meta model families)
- Local `claude` CLI (`claudecli`) — inherits your Claude Code auth
  without plumbing API keys; opt-in `--bare` mode via
  `ROUSSEAU_CLAUDECLI_BARE=1` cuts cold-start when the mounted
  workspace is large

### Transports (chat channels)

- WhatsApp (via `whatsmeow`, incl. LID → PN self-chat substitution)
- Slack (Bolt + Socket Mode)
- Discord
- Telegram
- Signal (via `signal-cli`)
- Matrix (Synapse-compatible)
- SMS (Twilio, Vonage)
- iMessage (macOS-only)
- Email (IMAP + SMTP)

Each transport plugs into the same allowlist-first router; a single
daemon can run any single transport, and the same binary handles all
nine.

### Agent loop

- `internal/agent/agent.go` `Turn` orchestrates compression → recall
  system-prompt appendix → provider `Complete` → tool dispatch with
  approver gate → loop until end-of-turn
- Sub-agent primitive (`internal/agent/subagent`) available as a Go API
  (surfacing to the loop as a tool ships in a later release — see
  ROADMAP)
- Compression via `internal/agent/compressor` collapses long sessions
  while preserving credentials, TODOs, and cached prefixes
- Recall via SQLite FTS5 + hybrid vector search (`internal/recall`);
  configurable embedder (`voyage-ai` or the `noop` deterministic
  stub for tests)

### Tools

- Built-in filesystem set: `bash`, `read`, `write`, `edit`, `grep`
- Native integrations: GitHub, Slack, Google (Gmail/Calendar/Drive),
  Linear, Stripe
- Composio meta-integration adapter (registers every action the
  authenticated user has on Composio)

### Skills

- YAML-front-matter Markdown skills loader; skills with matched
  triggers get spliced into the system prompt as `## Skill Name`
  sections
- Skills directory resolves in this order: `--skills-dir` flag,
  `$ROUSSEAU_SKILLS_DIR`, `~/.local/share/rousseau/skills/`

### Scheduler

- `robfig/cron`-backed job runner with SQLite persistence
- Configurable poll interval (60 s default), delivery hook to any
  transport, Prometheus `rousseau_cron_fires_total{job,status}`

### OAuth broker

- Concurrent-flow-safe OAuth2 broker (`internal/auth/oauth/broker.go`)
- AEAD-encrypted token vault (SQLite-backed)
- Google, Linear, Composio flows

### MCP

- Server mode (`internal/mcp/server`) — rousseau exposes its tool
  registry as an MCP endpoint for external clients (Claude Desktop,
  Cursor, etc.)
- Client mode ships in v0.0.2 (see ROADMAP W1.3)

### Observability

- `log/slog`-only, dotted event names (`agent.turn`,
  `whatsapp.incoming`), redaction middleware for auth tokens
- Prometheus metrics: provider latency + errors, transport in/out,
  cron fires, tool calls, compressor rewrites, session gauge, panics
  recovered
- OpenTelemetry tracing via OTLP-HTTP (noop when no endpoint set)

### Supply-chain

- SLSA Level 3 provenance via `slsa-github-generator` reusable
  workflow — attests every artefact against a GitHub OIDC identity
- CycloneDX SBOM per archive (Syft-generated)
- Cosign-signed checksums file
- Reproducible bit-identical builds verified in CI
  (`reproducible-build.yml`)
- Cross-platform binaries in one release: Linux amd64/arm64/armv6/
  armv7/riscv64, macOS amd64/arm64, Windows amd64
- Two-flavour binaries: `rousseau` (full, all transports) and
  `rousseau-lite` (`-tags no_whatsmeow`, ~14 % smaller for operators
  who don't need WhatsApp)

### Container

- Two Dockerfile flavours:
  - `docker/Dockerfile` — full agent runtime with bash/git/python/
    node/mise/chezmoi for coding-tool use inside the container
  - `docker/Dockerfile.distroless` — minimal runtime for
    daemon-only deployments (WhatsApp bridge, cron scheduler, etc.)
- Rootless Podman with dropped capabilities, read-only rootfs,
  seccomp profile, UID/GID keep-id

### Quality gates

- 83.5 % test coverage across 159 test files, race detector on Linux
  and macOS
- `golangci-lint` v2 with 18 linters, `forbidigo` blocks `fmt.Print*`
  outside `main` and tests
- Fuzz tests on MCP protocol parsing and every transport that reads
  external bytes (WhatsApp, Discord, Email, Slack)
- `govulncheck` blocking on CVEs reaching imported symbols

## Verifying a release

```bash
# Grab the release + attestation
gh release download v0.0.1 -R sebastienrousseau/rousseau-agent \
    -p 'rousseau_v0.0.1_linux_amd64.tar.gz' \
    -p 'checksums.txt' \
    -p 'checksums.txt.sig' \
    -p 'multiple.intoto.jsonl'

# Verify the SLSA provenance (source-tag must match the release tag)
slsa-verifier verify-artifact \
    --provenance-path multiple.intoto.jsonl \
    --source-uri github.com/sebastienrousseau/rousseau-agent \
    --source-tag v0.0.1 \
    rousseau_v0.0.1_linux_amd64.tar.gz

# Verify cosign signature on the checksums
cosign verify-blob \
    --certificate-identity-regexp 'https://github.com/sebastienrousseau/rousseau-agent/.*' \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com \
    --signature checksums.txt.sig \
    checksums.txt
```

[Unreleased]: https://github.com/sebastienrousseau/rousseau-agent/compare/v0.0.1...HEAD
[v0.0.1]: https://github.com/sebastienrousseau/rousseau-agent/releases/tag/v0.0.1
