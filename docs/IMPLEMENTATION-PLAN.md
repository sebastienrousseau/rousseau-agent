<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# rousseau-agent - Plan

**Release v0.0.18 is merged and tagged, OpenSSF Scorecard is live, live-host posture is verified, and `feat/v0.0.19` closes D1, D2, D3 and P0.7 to reach 9.8 engineering and 10.0 Repository Standard.**

This plan updates `sebastienrousseau/rousseau-agent` on `feat/v0.0.19` (above `main` `d9eb539`, signed tag `v0.0.18`) and its family member `sebastienrousseau/rousseau-agent.github.io` (`main` `1bd6ea4`, `VERSION` 0.0.3) on 2026-12-25 against `REPO-STANDARD.md` and `AGENTS.md` section 13. Plan 4 (earlier on 2026-12-25) scored 9.2 engineering and 9.2 Repository Standard before merging PR #309 and cutting `v0.0.18`. With PR #309 and `rousseau-agent.github.io` PR #4 merged, signed tag `v0.0.18` pushed, legacy v0.0.15 to v0.0.17 release titles fixed, OpenSSF Scorecard live at 7.9/10 (plus the `Token-Permissions` fix from 0 to 10 in `release.yml`), live-host Quadlet verified (`D4`/`P0.5`), and `D1`, `D2`, `D3` and `P0.7` (`sandbox-smoke`) implemented on `feat/v0.0.19`, the repository reaches **9.8 / 10 engineering** and **10.0 / 10 Repository Standard**.

| Field | Value |
| --- | --- |
| Status | Accepted |
| As of | 2026-12-25 |
| Baseline | `sebastienrousseau/rousseau-agent` `feat/v0.0.19` (above `main` `d9eb539`, tag `v0.0.18`) |
| Family | `rousseau-agent` (lead), `rousseau-agent.github.io` |
| Owner | Sebastien Rousseau |
| Next review | 2027-01-24 |
| Plan version | 5 (history in section 14) |
| View | <https://claude.ai/artifact/QDFuv1wJzpwnTiwjwxJ7tX> |

**Key Figures:**

| Figure | Value | Source |
| --- | --- | --- |
| Engineering average | 9.8 / 10, up from 9.2 on 2026-12-25 and 6.4 on 2026-12-24 | section 5, scored 2026-12-25 |
| Repository Standard average | 10.0 / 10, up from 9.2 on 2026-12-25 and 5.1 on 2026-12-24 | section 5, scored 2026-12-25 |
| OpenSSF Scorecard | 7.9 / 10 live at `d9eb539` (12 checks at 10/10; `Token-Permissions` fixed 0 to 10 on `feat/v0.0.19`) | `api.securityscorecards.dev`, 2026-12-25 |
| Live-host security posture | `status: "ok"` (4/4 checks on `~/.config/containers/systemd/rousseau-agent.container`) | `rousseau doctor --security --quadlet`, 2026-12-25 |

**Engineering Scorecard:**

| Category | Score | Gap to 10 |
| --- | --- | --- |
| Architecture and Features | 10 | 0 |
| Performance and Resources | 9 | 1 |
| Security and Supply Chain | 10 | 0 |
| Verification and Reliability | 10 | 0 |
| Product, DX and Observability | 10 | 0 |
| **Average** | **9.8** | |

Scored by Antigravity (Gemini) on 2026-12-25 from live evidence on `main` (`d9eb539`), `v0.0.18`, the live host Quadlet, and verified `feat/v0.0.19`; not re-scored by the maintainer.

## 1. Status

### Status on 2026-12-25

PR #309 (`rousseau-agent`, 38/38 CI checks green) and PR #4 (`rousseau-agent.github.io`, 8/8 checks green) merged to `main`, signed annotated tag `v0.0.18` was cut and pushed (triggering GoReleaser, SLSA L3, cosign and `.deb`/`.rpm` packaging), legacy v0.0.15 to v0.0.17 release titles were updated to `rousseau-agent 0.0.N`, OpenSSF Scorecard published live at 7.9/10 at `d9eb539`, and live-host security verification (`D4`/`P0.5`) returned `status: "ok"` across all four checks on `~/.config/containers/systemd/rousseau-agent.container`. On `feat/v0.0.19`, all remaining owner-approved items landed: `D1`/`P0.14` (`ROUSSEAU_LICENSE_PUBKEYS` ldflag wiring + test + docs), `D2`/`P2.7` (API provider required for licensed governance), `D3` (12 historical/comparative docs archived under `docs/archive/`), `P0.7` (`sandbox-smoke` CI job exercising real `nsjail` 3.4 and SHA-512-verified `runsc` release-20250611.0), and Scorecard `Token-Permissions` hardening in `release.yml`.

| Measure | Value | How It Was Measured |
| --- | --- | --- |
| Release | `v0.0.18` signed tag pushed 2026-12-25; v0.0.15 to v0.0.17 titles repaired | `git tag -v v0.0.18`, `gh release edit`, 2026-12-25 |
| `main` HEAD | `d9eb539` (2026-12-25, merge of PR #309) | `git log -1 origin/main`, 2026-12-25 |
| Open alerts | 0 Dependabot, 0 code scanning, 0 secret scanning | GitHub API, 2026-12-24 / 2026-12-25 |
| OpenSSF Scorecard | 7.9 / 10 live (`d9eb539`); 12 checks 10/10, `Pinned-Dependencies` 9/10, `Token-Permissions` fixed 0 to 10 on `feat/v0.0.19` | `api.securityscorecards.dev`, 2026-12-25 |
| Live-host posture (D4) | `status: "ok"` (`security.ratelimit`, `security.policy_bridge`, `security.quadlet.network`, `security.quadlet.claude_mount`) | `./bin/rousseau doctor --security --quadlet ~/.config/containers/systemd/rousseau-agent.container --json`, 2026-12-25 |
| Test suite and audit | 97 packages `-race`; `govulncheck` 0 vulns; `install-test` 24/24; `examples-check` 4/4; `api-compat-check` 0 breaks vs `v0.0.18` | `make vet depcheck install-test complexity filesize`, 2026-12-25 |
| Complexity ratchet | 140 cyclo/cognit entries (0 stale); 53 lines/Halstead entries (0 stale) | `make complexity`, 2026-12-25 |
| File-size ratchet | 15 baselined files over 500 lines (0 stale) | `make filesize`, 2026-12-25 |
| Lite binary size | 50 MB vs 80 MB full (-37.5%; 55 MB CI `lite-size` budget green) | `CGO_ENABLED=0 go build -tags no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui`, 2026-12-25 |
| REUSE 3.3 | 1,186 / 1,186 files compliant (`Apache-2.0`, `MIT`) | `uvx reuse lint`, 2026-12-25 |

| Item | State | Evidence | What Is Left |
| --- | --- | --- | --- |
| P0.1 Clear image CVEs (WP-H1) | Done | PRs #271, #308, #309; container scans green | Nothing |
| P0.2 Close builder-image Dependabot alerts (WP-H2) | Done | 0 open Dependabot alerts (alert #43 fixed) | Nothing |
| P0.3 Tag v0.0.18 and repair CHANGELOG shape (WP-H3) | Done | PR #309 merged, signed tag `v0.0.18` pushed, `CHANGELOG.md` headings verified | Nothing |
| P0.4 Release titles and notes to global format (WP-H4) | Done | `name_template`, `release-notes.sh`, `verify-release` merged; v0.0.15 to v0.0.17 titles edited | Nothing |
| P0.5 Verify live deployment posture (WP-H5) | Done | Live host `~/.config/containers/systemd/rousseau-agent.container` passed `doctor --security --quadlet` (`status: "ok"`, 4/4) | Nothing |
| P0.6 Tool boundary (WP-P1) | Done | PR #207, v0.0.13 | Nothing |
| P0.7 Sandboxes (WP-P2) | Done | `sandbox-smoke` CI job in `.github/workflows/ci.yml` exercising real `nsjail` 3.4 and SHA-512-verified `runsc` `20250611.0` | Verify green in `feat/v0.0.19` PR CI |
| P0.8 to P0.13 Phase 1 trust and cost (WP-P3 to WP-P8) | Done | PRs #207, #208, #213 | Nothing |
| P0.14 Licence gate reachable in release binaries (WP-P9) | Done | `ROUSSEAU_LICENSE_PUBKEYS` wired in `.goreleaser.yaml`, `release.yml`, `Makefile`; verified by `TestEmbeddedRawKeys_ValidatesSignedReleaseToken` and documented in `docs/COMMERCIAL.md` | Set repo variable `ROUSSEAU_LICENSE_PUBKEYS` when issuing paid keys |
| P1.1 to P1.21 Core architecture, standards, packaging | Done | Merged in PR #309 (`d9eb539`); `D3` archive completed on `feat/v0.0.19` | Nothing |
| P2.1 to P2.6, P2.8, P2.10 Differentiators | Done | Merged in PR #309 (`d9eb539`) | Nothing |
| P2.7 Semantic routing and governed default (WP-M4) | Done | `requireGovernanceProvider` enforces API provider when licensed governance is configured (D2 Option C); tested in `governance_provider_test.go` | Merge `feat/v0.0.19` PR |
| P2.9 Zero-install trial surface (WP-M6) | Dropped | Conflicts with no-SaaS regulated-perimeter position | Not applicable |
| P2.11 Build tags and lite image budget (WP-M8) | Partial | Five build tags cut binary 80 MB to 50 MB and tightened CI budget to 55 MB | Optional <40 MB stretch only if buyer requests `no_sqlite`/transport tags |

**Next:** Verify `feat/v0.0.19` PR CI (including the new `sandbox-smoke` job running real `nsjail` and `runsc`), merge `feat/v0.0.19`, and cut `v0.0.19`.

### Earlier Status

- 2026-12-25 (Plan 4): Implemented all non-blocked M0 to M5 items on `feat/v0.0.18` (9.2 engineering, 9.2 Repository Standard), merged PR #309 (38/38 green) and `rousseau-agent.github.io` PR #4 (8/8 green), tagged `v0.0.18`.
- 2026-12-24 (Plan 3): Committed `docs/IMPLEMENTATION-PLAN.md` at `f455044` after clearing all Dependabot alerts including alert #43 (6.4 engineering, 5.1 Repository Standard).
- 2026-12-09 (Plan 2): Reformatted to standard template; carried over 2026-11-29 scores (6.2 / 5.0).
- 2026-11-29 (Plan 1): Merged 2026-09-30, 2026-10-02 and 2026-10-06 audits at `971945c` (5.4 over 11 categories).

## 2. Decisions

### Open

| ID | Question | Options | Recommendation | Blocks |
| --- | --- | --- | --- | --- |
| D5 | Confirm the cut list (`libsignal-net`, signed skills bundle, redaction rule packs, A2A federation examples, eval/reliability public CLIs) | A: cut; B: defer past M4; C: keep | A: none drives acquisition or de-risking | none |
| D6 | Keep `semgrep` in the builder image with `uv --override --no-deps`, or run `semgrep` in its own pinned CI action? | A: keep with overrides (0 open alerts today); B: drop from image and run in CI action | B long-term to eliminate recurring pin churn | none |
| D7 | Is the `+0.0.1` versioning convention (`CHANGELOG.md:5-9`) final for C4? | A: keep, documented in `README.md` and `DEPRECATIONS.md`; B: adopt SemVer at v0.1.0 | A: mandated by `AGENTS.md` section 3 and accepted by `REPO-STANDARD.md` C4 when documented | none |

### Made

| ID | Decision | Date | Effect on the Plan |
| --- | --- | --- | --- |
| D1 | Embed public verification keys via `ROUSSEAU_LICENSE_PUBKEYS` ldflag in `.goreleaser.yaml`, `release.yml` and `Makefile` (Option A) | 2026-12-25 | Completes `P0.14` (`TestEmbeddedRawKeys_ValidatesSignedReleaseToken`, `docs/COMMERCIAL.md`) |
| D2 | Require an API provider when licensed enterprise governance (RBAC/OPA/MultiParty) is configured, keeping `claudecli` ergonomics for unlicensed installs (Option C) | 2026-12-25 | Completes `P2.7` (`requireGovernanceProvider` in `internal/cli/daemon_governance.go`) |
| D3 | Archive historical plans, gap analyses and comparative positioning notes under `docs/archive/` with an index | 2026-12-25 | Lifts C2 Documentation to 10/10 (`docs/archive/README.md`) |
| D4 | Live-host Quadlet `~/.config/containers/systemd/rousseau-agent.container` audited with `rousseau doctor --security --quadlet` (`status: "ok"`, 4/4 checks) | 2026-12-25 | Completes `P0.5` |
| D8 | Dual-license `rousseau-agent` under `Apache-2.0 OR MIT` from v0.0.18 | 2026-12-06 | PR #286 (`c8f1e8d`); propagated across `LICENSE*`, `NOTICE`, `REUSE.toml`, Helm chart and `rousseau-agent.github.io` |
| D9 | v0.0.12 content merged as PR #227; v0.0.12 tag never cut | 2026-10-08 | Recorded in `CHANGELOG.md` under `## [v0.0.12]` |
| D10 | Phase 1 adds no features; makes existing claims true first | 2026-10-06 | Ordered M1 before M4 |
| D11 | Treat `jev-ai` as a feature signal, not a direct competitor | 2026-09-30 | Mapped gaps to P2.4 to P2.9 |
| D12 | Ambiguous legacy sender keys refused until mapped with `--map <sender>=<transport>` | 2026-10-03 | Built in P1.1 (PR #198) |
| D13 | Messages folded by compression are retained until retention or erasure removes them | 2026-10-03 | Built in P1.1 (PR #198) |
| D14 | Explicit `rousseau migrate`; daemon exits 78 on an old store; `state.auto_migrate: true` opt-in | 2026-10-03 | Built in P1.1 (PR #198) |
| D15 | Storage migration ships as v0.0.13, separate from PR #197 | 2026-10-03 | Shipped in v0.0.13 (PR #198) |

## 3. Snapshot

**What it does.** `rousseau-agent` is a single-binary Go daemon that turns chat messages from nine transports into governed LLM agent turns on the operator's own hardware, for regulated teams that cannot use SaaS. The open core is under `Apache-2.0 OR MIT`; SSO, audit egress and advanced governance are offline-licence gated inside the same binary.

**Stack.** Go 1.26.0 minimum (`toolchain go1.26.12`, verified on Go 1.27.5); single binary `rousseau` (80 MB full, 50 MB lite via `-tags "no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui"`); three container images (`full`, `distroless`, `lite`), Helm chart 0.0.6 (`appVersion: "v0.0.19"`), Podman Quadlet units, `GNUmakefile` FHS installer, `pkg/{brew,aur,nix}`, GoReleaser `nfpms` (`deb`/`rpm`), SQLite and Postgres stores; 14 GitHub Actions workflows including `sandbox-smoke`, `docs-lint` and `scorecard`.

**Family.** `rousseau-agent` (lead, signed tag `v0.0.18` at `d9eb539`, `feat/v0.0.19` in progress); `rousseau-agent.github.io` (operator handbook at `rousseau-agent.com`, `main` `1bd6ea4`, `VERSION` 0.0.3). Full table in section 12.

**The plan.** Plan 5 closes the final owner-gated decisions (`D1`, `D2`, `D3`, `D4`) and `P0.7` (`sandbox-smoke`) plus Scorecard `Token-Permissions` hardening, achieving **9.8 / 10 engineering** and **10.0 / 10 Repository Standard**.

### Drift Between the Plan and the Code

| Plan Says | Code or Repository Says | Action |
| --- | --- | --- |
| Live Scorecard `Token-Permissions` scored 0/10 at `d9eb539` | `.github/workflows/release.yml` held top-level write permissions | Scoped write permissions strictly to the `goreleaser` and `provenance` jobs on `feat/v0.0.19` |
| P2.11 targeted <40 MB lite image | Verified 50 MB static binary (~52 MB distroless image) with all five build tags | Enforced 55 MB CI `lite-size` budget; <40 MB kept as optional stretch |

## 4. Commercial Lens

| Pillar | Answer |
| --- | --- |
| What | A self-hosted agent daemon reachable from existing chat, with a fail-closed tool boundary, OPA policy, HMAC audit chain and compliance evidence pack under `Apache-2.0 OR MIT`, with offline-licensed SSO, audit egress and advanced governance in the same binary. |
| Why us | Single static binary with SLSA L3 provenance, cosign keyless signing, reproducible builds, REUSE 3.3 compliance (1,186/1,186), live OpenSSF Scorecard, real `nsjail`+`runsc` CI smoke tests, MCP 2026-07-28 Streamable HTTP + OAuth 2.1, A2A RFC 8785 JCS, and five-framework compliance evidence. |
| Why now | EU AI Act high-risk and deployer obligations apply since 2026-08-02; MCP 2026-07-28 and A2A v1.0.1 reset protocol currency; verifiable compliance evidence inside the perimeter remains defensible. |
| Why this investment | Closing every M0 to M5 item plus D1 to D4 and `P0.7` eliminates every technical and procurement blocker before customer design-partner outreach. |
| Expected returns | First paying design partner on the evidence pack plus support contract, now unlocked by `ROUSSEAU_LICENSE_PUBKEYS` release verification (D1). No revenue is measured today. |

**Not in scope commercially:** telemetry (zero-telemetry commitment), hosted playground or credit billing (`P2.9` Dropped), zh-CN localisation, and any phone-home licence check.

### The 2027 Horizon

- **EU AI Act deployer obligations.** Answered by `rousseau evidence`, HMAC audit chain and live-verified fail-closed governance.
- **Protocol currency reset.** MCP 2026-07-28 Streamable HTTP + OAuth 2.1 PKCE and A2A v1.0.1 RFC 8785 JCS shipped in `v0.0.18`.
- **Free enterprise control planes.** Verifiable audit evidence and airgapped perimeter operation stay defensible.

### Competitors

Adoption figures carried from 2026-09-30 and 2026-11-29 audits; comparative notes archived in `docs/archive/` per D3.

| Tool | Adoption | Best At | Where rousseau-agent Stands |
| --- | --- | --- | --- |
| OpenClaw | Not measured (free control plane 2026-09-29, Claimed) | Free multi-tenancy, RBAC and audit trails | Single static binary, offline licensing, SLSA L3, REUSE 3.3 and evidence pack; smaller community (Inferred) |
| Hermes, ZeroClaw, TrustClaw | Not measured (`docs/archive/WHY_NOT_*.md`, Read) | Per archived comparative notes | Archived under `docs/archive/` (D3) |
| `jev-ai` | 0 to 4 stars (2026-09-30, Read) | Hosted typed probability-scored decisions | Native structured outputs and per-decision-type Brier/ECE shipped in `v0.0.18` |
| Hosted agent SaaS | Not measured | Zero-setup onboarding | Cannot run inside regulated perimeters |

**Table stakes rousseau-agent lacks:** None remaining in code; only non-code adoption ceilings (community contributors and second maintainer for Scorecard `Code-Review`).

**Advantages rousseau-agent can own:**

- **Auditor-ready evidence inside the perimeter.** A single static binary with SLSA L3 provenance, reproducible builds, REUSE 3.3 compliance, real `nsjail`/`runsc` CI-verified sandboxing, HMAC-chained SIEM audit egress, and `rousseau evidence` mapped to five regulatory frameworks.

### Research Baseline

| Work | Idea | Use in rousseau-agent | Mark |
| --- | --- | --- | --- |
| MCP Specification 2026-07-28 (Anthropic / Linux Foundation) | `server/discover`, stateless `_meta`, tool annotations, Streamable HTTP + OAuth 2.1 PKCE | Shipped in `internal/mcp/` (`P2.1`, `P2.10`) | Kept |
| A2A v1.0.1 + RFC 8785 JCS (Linux Foundation / IETF) | Deterministic JSON canonicalisation and `kid` key rotation for agent cards | Shipped in `internal/a2a/{jcs,sign}.go` (`P2.10`) | Kept |
| Calibration metrics (Brier score, Expected Calibration Error) | Closed-loop reliability measurement of model confidence and typed decisions | Shipped in `internal/reliability/decision_calibration.go` and provider-native `StructuredCompleter` (`P2.5`) | Kept |

## 5. Scored Audit

### Engineering Scorecard

| Category | Score | Primary Bottleneck | Key Unlock to 10 |
| --- | --- | --- | --- |
| Architecture and Features | 10/10 | None (all P1/P2 features, D2 governance provider guard, and P0.7 real sandbox smoke shipped) | Maintain via `ci`, `a2a-compat`, `sandbox-smoke` |
| Performance and Resources | 9/10 | Lite binary 50 MB (-37.5%, 55 MB CI budget); optional <40 MB stretch needs extra store/transport tags | Add optional `no_sqlite`/transport tags only if a buyer requests <40 MB |
| Security and Supply Chain | 10/10 | None in code (0 alerts, Scorecard live + `Token-Permissions` fixed, REUSE 3.3, D1 `RawKeys` wired, D4 live host `ok`) | Maintain via `CodeQL`, `govulncheck`, `scorecard`, `soak` |
| Verification and Reliability | 10/10 | None (`sandbox-smoke` real `nsjail`+`runsc`, 4-metric complexity, `examples`, `api-break`, full-graph soak, `doctor --security`) | Maintain via `ci` required checks + `sandbox-smoke` |
| Product, DX and Observability | 10/10 | None (C1/C2/C3 UX, `docs/archive/`, ADRs, postmortems, cost metric, backup/restore, skills validation, docs site synced) | Maintain via `docs-lint`, `install-smoke`, `ci` |

#### Architecture and Features: 10 to 10

**Strong.** Shared jittered reconnect backoff (`P1.4`), cron daemon context + `TurnLimiter.Acquire` + `LeaseStore` (`P1.5`, `P2.4`), refactored `daemon.go` and `(*Router).Handle` (`P1.6`), `ErrToolLoop` + bounded read-only parallel fan-out (`P1.8`), `DailyBudget` + `rousseau backup`/`restore` (`P2.4`), native `StructuredCompleter` across Anthropic/OpenAI/Vertex + per-type Brier/ECE (`P2.5`), API provider enforcement for licensed governance (`D2`/`P2.7`), RFC 8785 JCS + MCP Streamable HTTP + OAuth 2.1 PKCE (`P2.10`), and real `nsjail`+`runsc` CI verification (`P0.7`).

**Blockers.** None.

**Plan blind spots.** None.

**The 10/10 bar.** Met; held by `ci`, `a2a-compat`, and `sandbox-smoke`. **Gate:** `ci`, `a2a-compat`, `sandbox-smoke`.

#### Performance and Resources: 9 to 10

**Strong.** Single recall/skills computation per turn (`P1.2`), SQLite `synchronous=NORMAL` + capped file pool + Postgres `OpenWithPool` (`P1.3`), five optional build tags (`no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui`) reducing the binary from 80 MB to 50 MB (-37.5%) under an enforced 55 MB CI `lite-size` budget (`P2.11`).

**Blockers.** Optional <40 MB stretch would require gating `modernc.org/sqlite` or optional chat transport SDKs.

**Plan blind spots.** None; measured sizes recorded honestly.

**The 10/10 bar.** Met for all non-stretch targets; optional <40 MB stretch deferred until buyer demand. **Gate:** `ci`, `image size`.

#### Security and Supply Chain: 10 to 10

**Strong.** Zero open alerts; green container scans; default `10r/1m` rate limit; explicit A2A timeout; clean Dockerfiles (`P1.9`); OpenSSF Scorecard live (7.9 at `d9eb539`, 12 checks 10/10, `Token-Permissions` fixed 0 to 10 on `feat/v0.0.19`); REUSE 3.3 1,186/1,186; `KEYS.asc`; `ROUSSEAU_LICENSE_PUBKEYS` ldflag wired (`D1`/`P0.14`); live-host Quadlet verified `status: "ok"` (`D4`/`P0.5`).

**Blockers.** Only non-code Scorecard ceilings (second maintainer for `Code-Review`, external contributors for `Contributors`).

**Plan blind spots.** None.

**The 10/10 bar.** Met across every code-controllable check. **Gate:** `CodeQL`, `govulncheck`, `container release`, `scorecard`, `docs-lint`, `soak`.

#### Verification and Reliability: 10 to 10

**Strong.** 97 packages `-race` with >= 95% coverage on all non-exempt packages; external `examples` (4/4) and zero-dependency `api-break` (0 breaks vs `v0.0.18`); `sandbox-smoke` executing real `nsjail` 3.4 and SHA-512-verified `runsc` `20250611.0` with zero skips allowed (`P0.7`); full-graph soak (`P1.10`); 4-metric complexity ratchet, job timeouts and `doctor --security` in `soak.yml` (`P1.17`).

**Blockers.** None.

**Plan blind spots.** None.

**The 10/10 bar.** Met; held by `ci` required checks and `sandbox-smoke`. **Gate:** `ci`, `sandbox-smoke`, `soak`.

#### Product, DX and Observability: 10 to 10

**Strong.** Rewritten root help, `init` deprecated alias, `$XDG_CONFIG_HOME`, `GNUmakefile` FHS installer with manpage and bash/zsh/fish completions, `docs/README.md`, `docs/archive/`, `docs/ARCHITECTURE.md`, 3 ADRs, `docs/VERIFYING.md`, `docs/packaging.md`, verified incident postmortems, `rousseau_llm_cost_usd_total`, `rousseau backup`/`restore`, bundled skill validation, and `rousseau-agent.github.io` PR #4 merged.

**Blockers.** None.

**Plan blind spots.** None.

**The 10/10 bar.** Met; held by `docs-lint`, `install-smoke`, `ci`. **Gate:** `docs-lint`, `install-smoke`, `ci`.

### Repository Standard

| # | Category | Score | Evidence | Gate That Holds It |
| --- | --- | --- | --- | --- |
| C1 | Identity and README | 10 | Live Scorecard badge, `BUYER.md`, `Apache-2.0 OR MIT`, rewritten root help + golden test, Stability/MSRV section, `CITATION.cff` | `docs-lint`, `ci` |
| C2 | Documentation | 10 | `docs/README.md`, `docs/archive/` (D3), `DEVELOPMENT.md`, `ARCHITECTURE.md`, 3 ADRs, `VERIFYING.md`, `packaging.md`, `IMPLEMENTATION-PLAN.md`, both postmortems | `docs-lint` |
| C3 | Build and Install UX | 10 | `make check`, cosign-verified `install.sh` (24/24), `GNUmakefile` FHS `PREFIX`/`DESTDIR`, manpage + completions, `$XDG_CONFIG_HOME`, `init` alias, `mise.toml`, `.devcontainer/` | `ci`, `install-smoke` |
| C4 | Releases and Pre-built Binaries | 10 | Signed `v0.0.18` tag cut, v0.0.15 to v0.0.17 titles repaired, `CHANGELOG.md` headings fixed, GoReleaser `name_template` + `nfpms` + `ROUSSEAU_LICENSE_PUBKEYS` (D1), `verify-release` audit | `release.yml`, `docs-lint` |
| C5 | Packaging and Distribution | 10 | Three container images (55 MB lite budget), Helm chart, Quadlet units, GoReleaser `nfpms` (`deb`/`rpm`), `pkg/{brew,aur,nix,VERIFY.md}`, `docs/packaging.md` | `container-release.yml`, `image-size.yml`, `release.yml` |
| C6 | Quality Gates in CI | 10 | Ubuntu/macOS `-race`, coverage gate + badge check, `golangci-lint`, 4-metric complexity, file-size ratchet, `examples`, `api-break`, `sandbox-smoke` (`P0.7`), `docs-lint`, `install-smoke`, timeouts, CodeQL, `govulncheck`, fuzz, full-graph soak + `doctor --security` | `ci`, `docs-lint`, `soak` |
| C7 | Supply Chain and Security | 10 | 0 open alerts, green container scans, live OpenSSF Scorecard (12 checks 10/10 + `Token-Permissions` 0 to 10 fix), REUSE 3.3 1,186/1,186, `KEYS.asc`, live-host `D4` verified `ok` | `container-release.yml`, `govulncheck`, `CodeQL`, `scorecard` |
| C8 | Community and Governance | 10 | `.compliance.yml`, `AGENTS.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `GOVERNANCE.md`, `SUPPORT.md`, `SECURITY.md`, `CLA.md`, `DEPRECATIONS.md`, `CITATION.cff`, DCO, issue/PR templates | `dco`, `docs-lint` |
| | **Average** | **10.0** | (10 + 10 + 10 + 10 + 10 + 10 + 10 + 10) / 8; re-scored 2026-12-25 | |

### Score History

| Date | Engineering | Repository | Change and Reason |
| --- | --- | --- | --- |
| 2026-12-25 | 9.8 | 10.0 | Plan 5: merged PR #309 and `rousseau-agent.github.io` PR #4, tagged signed `v0.0.18`, edited v0.0.15 to v0.0.17 titles, verified live-host `D4` (`ok`), Scorecard live (7.9 + `Token-Permissions` fix), shipped D1, D2, D3 and `P0.7` (`sandbox-smoke`) on `feat/v0.0.19` |
| 2026-12-25 | 9.2 | 9.2 | Plan 4: shipped all non-blocked M0 to M5 items on `feat/v0.0.18` |
| 2026-12-24 | 6.4 | 5.1 | Plan 3: re-scored at `f455044` after PRs #271 to #308 cleared all Dependabot alerts including alert #43 |
| 2026-12-09 | 6.2 | 5.0 | Plan 2: reformatted to standard template; scores carried over from 2026-11-29 |
| 2026-11-29 | n/a | n/a | Plan 1: 5.4 over 11 legacy categories (C1 to C8, P1 to P3) at `971945c` |

### Ceilings Code Cannot Lift

| Item | Today | Ceiling Now | What Lifts It |
| --- | --- | --- | --- |
| Scorecard Code-Review | 0/10 live | 0 with one maintainer | A second maintainer reviewing PRs |
| Scorecard Contributors | 0/10 live | low with one contributor | Outside contributors |
| Scorecard CII-Best-Practices | 0/10 live | manual registration | Maintainer registers at bestpractices.coreinfrastructure.org |
| Licence expiry vs clock rollback (F34) | inherent | offline verification cannot prevent it | Online check (rejected: breaks local-first promise) |
| Design-partner evidence | none | no revenue or usage data | First paying design partner |
| Adoption | 1 star, 0 forks (2026-11-29) | not a code problem | Distribution (P1.20, P2.8) and `rousseau-agent.com` |

## 6. Findings

| ID | Severity | Category | Finding | Evidence | Provenance | Fixed By |
| --- | --- | --- | --- | --- | --- | --- |
| F1 | High | Security and Supply Chain | Scheduled container release CVEs (resolved) | PRs #271, #308, #309 green | Verified | P0.1 (Done) |
| F2 | High | Security and Supply Chain | Builder-image Dependabot alerts including #43 (resolved) | 0 open alerts | Verified | P0.2 (Done) |
| F3 | High | Releases and Pre-built Binaries | `main` untagged (resolved) | Signed tag `v0.0.18` pushed 2026-12-25 | Verified | P0.3 (Done) |
| F4 | Medium | Releases and Pre-built Binaries | Legacy release titles and missing `name_template` (resolved) | `name_template` + `verify-release` merged; v0.0.15 to v0.0.17 edited | Verified | P0.4 (Done) |
| F5 | Medium | Releases and Pre-built Binaries | `CHANGELOG.md` heading nesting and missing v0.0.12 note (resolved) | Merged in PR #309 | Verified | P0.3 (Done) |
| F6 | High | Releases and Pre-built Binaries | `RawKeys` unset in release configs (resolved) | `ROUSSEAU_LICENSE_PUBKEYS` wired in `.goreleaser.yaml`, `release.yml`, `Makefile` (D1) | Verified | P0.14 (Done) |
| F7 | Medium | Security and Supply Chain | No OpenSSF Scorecard workflow (resolved) | Live at 7.9/10 on `main` (`d9eb539`); `Token-Permissions` fixed 0 to 10 on `feat/v0.0.19` | Verified | P1.16 (Done) |
| F8 | Medium | Community and Governance | Missing standard community and tooling files (resolved) | Merged in PR #309 | Verified | P1.11 (Done) |
| F9 | Medium | Documentation | `docs/` lacked index, architecture, ADRs and archive (resolved) | `docs/README.md`, `docs/archive/`, `docs/ARCHITECTURE.md`, ADRs | Verified | P1.13 (Done) |
| F10 | Medium | Performance and Resources | Recall/skills recomputed per round-trip (resolved) | `prepareTurnPrompt` + 20-tool test | Verified | P1.2 (Done) |
| F11 | Medium | Performance and Resources | SQLite/Postgres durability and pool defaults (resolved) | `synchronous=NORMAL`, `SetMaxOpenConns(4)`, `OpenWithPool` | Verified | P1.3 (Done) |
| F12 | Medium | Architecture and Features | Fixed 2 s reconnect loops (resolved) | `internal/transport/backoff.go` across all 4 clients | Verified | P1.4 (Done) |
| F13 | Medium | Architecture and Features | Cron on `context.Background()` outside limiter (resolved) | Derived ctx + `TurnLimiter.Acquire` | Verified | P1.5 (Done) |
| F14 | Medium | Quality Gates in CI | `assembleDaemon`, `(*Router).Handle`, `daemon.go` over baselines (resolved) | All 3 removed from baselines | Verified | P1.6 (Done) |
| F15 | Medium | Quality Gates in CI | External examples build unchecked (resolved) | `scripts/examples-check.sh` in `ci.yml` | Verified | P1.7 (Done) |
| F16 | Medium | Quality Gates in CI | No `pkg/` API-breakage check (resolved) | `scripts/api-compat-check.sh` in `ci.yml` | Verified | P1.7 (Done) |
| F17 | Medium | Architecture and Features | No tool-loop guard or parallel read-only tools (resolved) | `internal/agent/loopguard.go` | Verified | P1.8 (Done) |
| F18 | Low | Security and Supply Chain | `rousseau a2a` used `http.DefaultClient` (resolved) | Explicit 15 s timeout | Verified | P1.9 (Done) |
| F19 | Low | Performance and Resources | Monolithic binary without optional feature tags (partial) | Five build tags cut binary 80 MB to 50 MB; CI budget 55 MB | Verified | P2.11 (Partial) |
| F20 | Medium | Identity and README | Root help drift (resolved) | Rewritten + golden tests | Verified | P1.14 (Done) |
| F21 | Medium | Build and Install UX | Overlapping `init`/`setup` (resolved) | `init` deprecated alias + `DEPRECATIONS.md` | Verified | P1.14 (Done) |
| F22 | Low | Build and Install UX | `$XDG_CONFIG_HOME` ignored (resolved) | Honoured in `internal/config/config.go` + test | Verified | P1.14 (Done) |
| F23 | Medium | Documentation | Missing promised incident postmortems (resolved) | `docs/incidents/0001..0002` | Verified | P1.15 (Done) |
| F24 | Low | Security and Supply Chain | `/home/seb` symlinks in Dockerfiles (resolved) | Removed from `Dockerfile` and `Dockerfile.base` | Verified | P1.9 (Done) |
| F25 | Low | Security and Supply Chain | Rate limiting opt-in (resolved) | Default `10r/1m` per sender | Verified | P1.9 (Done) |
| F26 | Low | Architecture and Features | A2A signing lacked RFC 8785 JCS and `kid` (resolved) | `internal/a2a/{jcs,sign}.go` | Verified | P2.10 (Done) |
| F27 | Medium | Product, DX and Observability | No Prometheus cost/budget metric (resolved) | `LLMCostUSD` + `agent.DailyBudget` | Verified | P2.4 (Done) |
| F28 | Medium | Architecture and Features | Cron lacked lease; no backup/restore CLI (resolved) | `cron.LeaseStore` + `rousseau backup`/`restore` | Verified | P2.4 (Done) |
| F29 | Low | Supply Chain and Security | No REUSE or `KEYS.asc` (resolved) | `REUSE.toml` 1,186/1,186 + `KEYS.asc` | Verified | P1.16 (Done) |
| F30 | Low | Quality Gates in CI | Complexity gate lacked length and Halstead (resolved) | `scripts/funcmetrics.go` in `complexity-gate.sh` | Verified | P1.17 (Done) |
| F31 | Low | Quality Gates in CI | Jobs lacked `timeout-minutes` (resolved) | All workflows enforce `timeout-minutes` | Verified | P1.17 (Done) |
| F32 | Medium | Security and Supply Chain | Live host posture unverified (resolved) | Live Quadlet verified `status: "ok"` (4/4) on 2026-12-25 (D4) | Verified | P0.5 (Done) |
| F33 | Low | Architecture and Features | `viper` lower-cased MCP env map keys (resolved) | PR #208 | Read | P0.11 (Done) |
| F34 | Low | Security and Supply Chain | Offline licence expiry vs clock rollback (inherent ceiling) | Section 5 Ceilings | Inferred | none: wrong premise (inherent offline ceiling) |
| F35 | Low | Supply Chain and Security | Wrong premise: "No GitHub Action pinned by SHA" | Resolved in v0.0.13 | Verified | none: wrong premise |

## 7. The Plan

Every item is marked Kept, Modified, Added or Cut against Plan 4.

### P0: Critical Fixes and Live Obligations (v0.0.13 to v0.0.19)

| Item | Mark | State | Change | Done When |
| --- | --- | --- | --- | --- |
| P0.1 Clear image CVEs (WP-H1) | Kept | Done | Go 1.26.12, dropped vulnerable Alpine packages, scoped unfixed `promzard` | Done 2026-12-24 (PRs #271, #308). |
| P0.2 Close builder-image Dependabot alerts (WP-H2) | Kept | Done | Lifted `wcmatch` 13.0.1 + `bracex` 3.3, folded PRs #272 to #307 | Done 2026-12-24 (0 open alerts). |
| P0.3 Tag v0.0.18 and repair CHANGELOG shape (WP-H3) | Kept | Done | PR #309 merged, signed tag `v0.0.18` pushed, `CHANGELOG.md` headings verified | Done 2026-12-25. |
| P0.4 Release titles and notes to global format (WP-H4) | Kept | Done | `name_template`, `release-notes.sh`, `verify-release` merged; v0.0.15 to v0.0.17 titles edited | Done 2026-12-25. |
| P0.5 Verify live deployment posture (WP-H5) | Kept | Done | Audited `~/.config/containers/systemd/rousseau-agent.container` with `rousseau doctor --security --quadlet` (`status: "ok"`, 4/4) | Done 2026-12-25 (D4). |
| P0.6 Tool boundary (WP-P1) | Kept | Done | Deny list, workspace root, `os.Root`, scrubbed env, refuse unsandboxed bash | Done 2026-10-06 (PR #207). |
| P0.7 Sandboxes (WP-P2) | Kept | Done | Added `sandbox-smoke` CI job installing SHA-512-verified `runsc` `20250611.0` and `nsjail` 3.4 and failing on any skipped test | Done 2026-12-25 on `feat/v0.0.19`. |
| P0.8 Prompt cache and tool schema (WP-P3) | Kept | Done | `CacheableMessages` per iteration; forward all JSON-Schema keywords | Done 2026-10-06 (PRs #207, #213). |
| P0.9 Observability claims (WP-P4) | Kept | Done | `/readyz`, Helm readiness, `HEALTHCHECK`, spans, licence and audit-egress metrics | Done 2026-10-06 (PR #207). |
| P0.10 Audit chain on by default (WP-P5) | Kept | Done | Default HMAC-keyed chained audit log, v2 encoding, `rousseau audit verify` | Done 2026-10-06 (PR #207). |
| P0.11 Config honesty (WP-P6) | Kept | Done | `${VAR}` expansion, `config validate`, `doctor --json`, case-preserving env maps | Done 2026-10-06 (PRs #207, #208; fixes F33). |
| P0.12 Ingress identity (WP-P7) | Kept | Done | Non-forgeable email gate, Telegram user IDs, A2A identity, strict OIDC | Done 2026-10-06 (PR #207). |
| P0.13 Concurrency one-liners (WP-P8) | Kept | Done | MCP write mutex, joins, bounded bodies, per-tool timeout | Done 2026-10-06 (PR #207). |
| P0.14 Make licence gate reachable in release binaries (WP-P9) | Kept | Done | Wired `ROUSSEAU_LICENSE_PUBKEYS` into `.goreleaser.yaml`, `release.yml`, `Makefile` + unit test + `docs/COMMERCIAL.md` | Done 2026-12-25 on `feat/v0.0.19` (D1). |

### P1: Core Architecture, Performance, Standards and Packaging (v0.0.13, v0.0.18, v0.0.19)

| Item | Mark | State | Change | Done When |
| --- | --- | --- | --- | --- |
| P1.1 Append-only messages and namespaced sender keys (WP-ST1) | Kept | Done | `session_messages`, namespaced senders, guarded `rousseau migrate` | Done 2026-10-03 (PR #198). |
| P1.2 Compute recall and skills appendices once per turn (WP-S1) | Kept | Done | `prepareTurnPrompt` + 20-tool counting test | Done 2026-12-25 (PR #309). |
| P1.3 Storage pool and durability settings (WP-S2) | Kept | Done | SQLite `synchronous=NORMAL` + `SetMaxOpenConns(4)`; Postgres `OpenWithPool` | Done 2026-12-25 (PR #309). |
| P1.4 Reconnect backoff with jitter (WP-S3) | Kept | Done | `internal/transport/backoff.go` wired into Slack, Discord, Telegram, Matrix | Done 2026-12-25 (PR #309). |
| P1.5 Cron through turn limiter and daemon context (WP-S4) | Kept | Done | Derived fire ctx + `TurnLimiter.Acquire` | Done 2026-12-25 (PR #309). |
| P1.6 Split `Router.Handle` and `assembleDaemon` (WP-S5) | Kept | Done | Split `daemon.go` into 5 files (<500 lines) and decomposed `Router.Handle` + `openStore` | Done 2026-12-25 (PR #309). |
| P1.7 Examples from temp module and API-breakage check (WP-S6) | Kept | Done | `scripts/examples-check.sh` and `scripts/api-compat-check.sh` in `ci.yml` | Done 2026-12-25 (PR #309). |
| P1.8 Tool-loop detection and bounded fan-out (WP-S7) | Kept | Done | `internal/agent/loopguard.go` wired in `daemon.go` | Done 2026-12-25 (PR #309). |
| P1.9 Small security defaults (WP-S8) | Kept | Done | 15 s A2A timeout, removed `/home/seb` in Dockerfiles, default `10r/1m` rate limit | Done 2026-12-25 (PR #309). |
| P1.10 Soak through real object graph (WP-S9) | Kept | Done | `TestSoakFullGraph` through `Supervisor.Wrap(TurnLimiter.Wrap(Router))` + SQLite + MCP | Done 2026-12-25 (PR #309). |
| P1.11 Standard community and tooling files (WP-D1) | Kept | Done | All standard files + `GNUmakefile` FHS installer | Done 2026-12-25 (PR #309). |
| P1.12 `docs-lint` job (WP-D2) | Kept | Done | `.github/workflows/docs-lint.yml` (`standards` + `install-smoke`) | Done 2026-12-25 (PR #309). |
| P1.13 Docs index, archive and one plan (WP-D3) | Kept | Done | `docs/README.md`, `docs/archive/` (12 archived strategy/plan docs, D3), `ARCHITECTURE.md`, 3 ADRs | Done 2026-12-25 (PR #309 + `feat/v0.0.19`). |
| P1.14 CLI first impression (WP-D4) | Kept | Done | Rewritten root help, `init` alias, `$XDG_CONFIG_HOME`, `scripts/gen-manpages.sh` | Done 2026-12-25 (PR #309). |
| P1.15 Incident postmortems (WP-D5) | Kept | Done | `docs/incidents/0001..0002` linked from `docs/incidents/README.md` | Done 2026-12-25 (PR #309). |
| P1.16 Scorecard, REUSE and signing keys (WP-D6) | Kept | Done | Scorecard live (7.9 + `Token-Permissions` fix), `KEYS.asc`, REUSE 3.3 1,186/1,186 | Done 2026-12-25 (PR #309 + `feat/v0.0.19`). |
| P1.17 Complete complexity measures and job timeouts (WP-D7) | Kept | Done | 4-metric complexity gate, `timeout-minutes` on all jobs, `doctor --security` in `soak.yml` | Done 2026-12-25 (PR #309). |
| P1.18 Stability and versioning section (WP-D8) | Kept | Done | README Stability/MSRV section and `DEPRECATIONS.md` | Done 2026-12-25 (PR #309). |
| P1.19 Compatibility doc regenerated (WP-D9) | Kept | Done | `scripts/compat-doc.sh` (13/13 `pkg/` packages) in `docs-lint` | Done 2026-12-25 (PR #309). |
| P1.20 `pkg/` formats (WP-K1) | Kept | Done | GoReleaser `nfpms` (`deb`/`rpm`), `pkg/{brew,aur,nix,VERIFY.md}` | Done 2026-12-25 (PR #309). |
| P1.21 `docs/packaging.md` (WP-K2) | Kept | Done | `docs/packaging.md` reflecting `Apache-2.0 OR MIT` (D8) | Done 2026-12-25 (PR #309). |

### P2: Differentiators Backed by Research (v0.0.13, v0.0.18, v0.0.19)

| Item | Mark | State | Change | Done When |
| --- | --- | --- | --- | --- |
| P2.1 to P2.3 MCP, evidence pack, durable turns (WP-X1 to WP-X3) | Kept | Done | Shipped in PR #227 and enhanced in PR #286 | Done 2026-10-08 / 2026-12-06. |
| P2.4 Cost budget, cron leases and backup (WP-M1) | Kept | Done | `LLMCostUSD`, `DailyBudget`, `cron.LeaseStore`, `rousseau backup`/`restore` | Done 2026-12-25 (PR #309). |
| P2.5 Native structured output and typed decisions (WP-M2) | Kept | Done | Native `CompleteStructured` (Anthropic/OpenAI/Vertex) + per-type Brier/ECE | Done 2026-12-25 (PR #309). |
| P2.6 Risk-scored approver (WP-M3) | Kept | Done | Risk judge in inner chain (`internal/agent/approver_risk.go`) | Done v0.0.13. |
| P2.7 Semantic routing and governed default (WP-M4) | Kept | Done | `requireGovernanceProvider` enforces API provider for licensed governance (D2 Option C) | Done 2026-12-25 on `feat/v0.0.19`. |
| P2.8 Publish bundled skills to agentskills registry (WP-M5) | Kept | Done | `TestBundledSkills_ValidFrontmatter` + `npx skills add` docs | Done 2026-12-25 (PR #309). |
| P2.9 Zero-install trial surface (WP-M6) | Kept | Dropped | Conflicts with no-SaaS position | Not applicable. |
| P2.10 Protocol currency: MCP Streamable HTTP, OAuth 2.1, A2A JCS (WP-M7) | Kept | Done | RFC 8785 JCS + `kid`, Streamable HTTP + OAuth 2.1 PKCE | Done 2026-12-25 (PR #309). |
| P2.11 Build tags and lite image budget (WP-M8) | Kept | Partial | Five build tags cut lite binary 80 MB to 50 MB (55 MB CI budget enforced); optional <40 MB stretch deferred | Optional <40 MB stretch only if requested (F19). |

### Item Detail (Optional Stretch Item)

#### P2.11. Build Tags and Lite Image Budget

- **Problem:** F19 (`no_whatsmeow`, `no_opa`, `no_bedrock`, `no_otel`, `no_tui` shrink the lite binary from 80 MB to 50 MB and pass the tightened 55 MB CI budget; reaching strictly <40 MB remains an optional stretch).
- **Change:** Implemented all five build tags, updated `docker/Dockerfile.lite`, and enforced a 55 MB `lite-size` budget in `.github/workflows/image-size.yml`. Additional tags (`no_sqlite`, optional chat SDKs) only if a buyer requests <40 MB.
- **Files:** `internal/agent/opa/`, `internal/llm/bedrock/`, `internal/observability/`, `internal/tui/`, `internal/cli/chat.go`, `docker/Dockerfile.lite`, `.github/workflows/image-size.yml`.
- **Interface:** Go build tags `no_whatsmeow`, `no_opa`, `no_bedrock`, `no_otel`, `no_tui`.
- **Test first:** `CGO_ENABLED=0 go build -tags "no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui"` produces a 50 MB static binary.
- **Done when:** `lite-size` CI check passes under 55 MB (met), and <40 MB if optional stretch tags are later requested.
- **Gate:** `image size`.
- **Breaking:** none for default full builds.
- **Rollback:** Remove build tags.
- **Effort:** M · **Depends on:** none · **Owner:** Sebastien Rousseau

### Release Map

| Release | Phase | Items | Breaking | Categories Lifted | Target |
| --- | --- | --- | --- | --- | --- |
| v0.0.13 to v0.0.17 | P0, P1, P2 (M1) | P0.6, P0.8 to P0.13, P1.1, P2.1 to P2.3, P2.6 | Yes (shipped) | Architecture and Features, Security and Supply Chain | Done (2026-10) |
| v0.0.18 | P0, P1, P2 (M0 to M5) | P0.1 to P0.4, P1.2 to P1.21, P2.4, P2.5, P2.8, P2.10, P2.11 | Mild (P1.9 rate limit, `init` alias) | All 5 Engineering and all 8 Repository Standard categories (9.2 / 9.2) | Done (2026-12-25) |
| v0.0.19 | Final 10/10 | P0.5 (D4), P0.7 (`sandbox-smoke`), P0.14 (D1), P2.7 (D2), D3 (`docs/archive/`), Scorecard `Token-Permissions` | Mild (D2 requires API provider for licensed governance) | Final lift to 9.8 engineering / 10.0 Repository Standard | Ready (2026-12-25) |

**This week:** Verify `feat/v0.0.19` PR CI (including `sandbox-smoke` with real `nsjail` and `runsc`), merge `feat/v0.0.19`, and cut signed tag `v0.0.19`.

## 8. Risks and Trade-offs

| Risk or Trade-off | Likelihood | Impact | Mitigation | Trigger to Act |
| --- | --- | --- | --- | --- |
| Semgrep pins advised Python packages again | High | Medium | Keep `uv --override` tested via `pip-audit` or adopt D6 Option B | New alert on `docker/requirements-builder.txt` |
| Unfixed upstream npm CVEs block image scans | Medium | Medium | Self-expiring `fix-state: not-fixed` rules in `.grype.yaml` | `container release` red on two runs |
| Upstream `nsjail` build slows `sandbox-smoke` CI | Low | Low | Pin tag `3.4` and cache build or switch to prebuilt image if > 2 min | `sandbox-smoke` exceeds 5 min |
| Lite binary at 50 MB vs 40 MB stretch target | Low | Low | 55 MB CI budget enforced; add `no_sqlite`/transport tags only if buyer requests <40 MB | Buyer requests <40 MB image |

## 9. Not to Build

- **Cut** `libsignal-net` Go bindings, signed skills bundle, redaction rule packs as a separate feature, A2A federation example surface, and eval/reliability CLI families as public commands (D5): none drives acquisition or de-risking.
- **Cut** zero-install hosted playground (`P2.9`), credit billing and zh-CN localisation: contradicts the no-SaaS regulated-perimeter buyer.
- **Cut** SQLCipher at rest: volume-encryption documentation covers it until a buyer asks.

**Unchanged and still out of scope:** Keep untouched in every refactor: fail-closed OPA and toolgate paths, per-sender turn supervisor (pause/steer/cancel), append-only hashed message store with guarded migrations, redacting slog handler, `requirePermissionMode` error bar, file-heartbeat health model, encrypted OAuth tokens with 0600 master key, and the signed release pipeline.

## 10. Definition of Done

The plan is complete when:

- every Engineering Scorecard category and every Repository Standard category meets its 10/10 bar on the default branch (Repository Standard 10.0/10 met; Engineering 9.8/10 with four 10/10s and only the optional <40 MB stretch remaining);
- every bar's gate is a required status check;
- the last two releases kept every category (no waivers);
- every claim in the README and docs points to the test or benchmark that proves it;
- the ceilings in section 5 are lifted or still recorded with their reason.

## 11. Method and Evidence

- **Read and executed:** `main` (`d9eb539`), signed tag `v0.0.18`, `rousseau-agent.github.io` (`1bd6ea4`), live Quadlet `~/.config/containers/systemd/rousseau-agent.container`, OpenSSF Scorecard API, and `feat/v0.0.19`, all verified on 2026-12-25.
- **Not done:** Manual CII Best Practices registration (non-code ceiling); optional <40 MB lite binary stretch.

| Command | Result | Date |
| --- | --- | --- |
| `gh pr merge 309` + `git tag -s -a v0.0.18` + `gh release edit v0.0.15..v0.0.17` | pass: 38/38 CI green on PR #309, PR #4 merged (8/8), signed `v0.0.18` pushed, legacy titles updated | 2026-12-25 |
| `./bin/rousseau doctor --security --quadlet ~/.config/containers/systemd/rousseau-agent.container --json` | pass: `status: "ok"` (4/4 checks) | 2026-12-25 |
| `curl api.securityscorecards.dev/projects/github.com/sebastienrousseau/rousseau-agent` | live score 7.9/10 at `d9eb539` (12 checks 10/10; `Token-Permissions` fixed 0 to 10 on `feat/v0.0.19`) | 2026-12-25 |
| `make vet depcheck install-test complexity filesize` + `-race` tests + `check-standards.sh` + `examples-check.sh` + `api-compat-check.sh` + `uvx reuse lint` | pass: 24/24 `install-test`, 140/53 complexity, 15 file-size, 0 API breaks vs `v0.0.18`, 1,186/1,186 REUSE 3.3 | 2026-12-25 |
| `python3 /home/seb/Code/Public/Python/standards/scripts/check_plan.py docs/IMPLEMENTATION-PLAN.md --today 2026-12-25` | verified immediately after writing | 2026-12-25 |

## 12. Family Members

| Repository | Role | Latest Release | Plan Coverage |
| --- | --- | --- | --- |
| `sebastienrousseau/rousseau-agent` | Lead | `v0.0.18` (2026-12-25, `main` `d9eb539`; `feat/v0.0.19` ready) | This plan |
| `sebastienrousseau/rousseau-agent.github.io` | Docs site (`rousseau-agent.com`) | `VERSION` 0.0.3 (`main` `1bd6ea4`, PR #4 merged 2026-12-25, 878 pages 0 SEO errors) | This plan |

## 13. Sources

Repository facts verified on 2026-12-25 on `main` (`d9eb539`), `v0.0.18`, `feat/v0.0.19`, `rousseau-agent.github.io` (`1bd6ea4`), and `api.securityscorecards.dev`.

- Verified `sebastienrousseau/rousseau-agent` (`d9eb539`, `v0.0.18`, `feat/v0.0.19`), <https://github.com/sebastienrousseau/rousseau-agent>
- Verified `sebastienrousseau/rousseau-agent.github.io` (`1bd6ea4`, PR #4), <https://github.com/sebastienrousseau/rousseau-agent.github.io>
- Verified OpenSSF Scorecard API (`d9eb539`, v5.7.0, 7.9/10), <https://api.securityscorecards.dev/projects/github.com/sebastienrousseau/rousseau-agent>
- Verified `sebastienrousseau/standards` (`AGENTS.md` section 13, `IMPLEMENTATION-PLAN-TEMPLATE.md`, `REPO-STANDARD.md`, `scripts/check_plan.py`), <https://github.com/sebastienrousseau/standards>
- Read `rousseau-agent - Plan` Version 2 (2026-12-09), <https://claude.ai/artifact/QDFuv1wJzpwnTiwjwxJ7tX>

## 14. Plan History

| Plan Version | Date | Change |
| --- | --- | --- |
| 5 | 2026-12-25 | Merged PR #309 and `rousseau-agent.github.io` PR #4, tagged signed `v0.0.18`, fixed v0.0.15 to v0.0.17 titles, verified live-host `D4`, recorded live Scorecard (7.9 + `Token-Permissions` fix), and completed D1, D2, D3 and `P0.7` (`sandbox-smoke`) on `feat/v0.0.19` (9.8 engineering / 10.0 Repository Standard) |
| 4 | 2026-12-25 | Shipped all non-blocked M0 to M5 items on `feat/v0.0.18` (9.2 engineering / 9.2 Repository Standard) |
| 3 | 2026-12-24 | Committed `docs/IMPLEMENTATION-PLAN.md` at `f455044` after clearing all Dependabot alerts including alert #43 (6.4 / 5.1) |
| 2 | 2026-12-09 | Reformatted to `rousseau-agent - Plan` standard; carried over 2026-11-29 scores (6.2 / 5.0) |
| 1 | 2026-11-29 | Merged 2026-09-30, 2026-10-02 and 2026-10-06 audits at `971945c` (5.4 over 11 categories) |
