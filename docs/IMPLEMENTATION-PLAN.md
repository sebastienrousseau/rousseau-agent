<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# rousseau-agent - Plan

**Release v0.0.23 is merged and tagged (with SHA-256-pinned container npm/pnpm/claude-code installs, D6 completed, zero stale baselines, `rousseau-agent.github.io` `0.0.5` live, and OpenSSF Best Practices Passing badge `18737` lifting Scorecard to `8.8 / 10`), and `feat/v0.0.24` adds `libffi-dev` + `libyaml-dev` to `docker/Dockerfile.builder` for Ruby 3.3 source builds and embeds the OpenSSF Best Practices badge in `README.md`.**

This plan updates `sebastienrousseau/rousseau-agent` on `feat/v0.0.24` (above `main` `6184817`, signed tag `v0.0.23`) and its family member `sebastienrousseau/rousseau-agent.github.io` (`VERSION` 0.0.5, live at `rousseau-agent.com`) on 2026-12-26 against `REPO-STANDARD.md` and `AGENTS.md` section 13. The repository holds **10.0 / 10 engineering** and **10.0 / 10 Repository Standard** with **0 open decisions**, **0 core coverage exemptions**, **51 machine-checked Lean 4 theorems**, **OpenSSF Best Practices Passing (`18737`)**, and **8.8 / 10 live OpenSSF Scorecard**.

| Field | Value |
| --- | --- |
| Status | Accepted |
| As of | 2026-12-26 |
| Baseline | `sebastienrousseau/rousseau-agent` `feat/v0.0.24` (above `main` `6184817`, tag `v0.0.23`) |
| Family | `rousseau-agent` (lead), `rousseau-agent.github.io` |
| Owner | Sebastien Rousseau |
| Next review | 2027-01-25 |
| Plan version | 10 (history in section 14) |
| View | <https://claude.ai/artifact/QDFuv1wJzpwnTiwjwxJ7tX> |

**Key Figures:**

| Figure | Value | Source |
| --- | --- | --- |
| Engineering average | 10.0 / 10, up from 9.8 on v0.0.19 and 6.2 on Plan 2 | section 5, scored 2026-12-25 |
| Repository Standard average | 10.0 / 10, verified across all 8 categories | section 5, scored 2026-12-25 |
| OpenSSF Scorecard | 8.8 / 10 live at `6184817` (13 checks at 10/10, `Pinned-Dependencies` 9/10 with 0 `npmCommand` warnings, `CII-Best-Practices` 5/10 Passing badge `18737`) | Scorecard run `51930947166`, 2026-12-26 |
| Lite binary / image size | 25.2 MB static binary (~28 MB `:lite` distroless image, 40 MB CI budget enforced) | `CGO_ENABLED=0 go build -tags no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui,no_postgres,no_vertex,no_openai`, 2026-12-25 |

**Engineering Scorecard:**

| Category | Score | Gap to 10 |
| --- | --- | --- |
| Architecture and Features | 10 | 0 |
| Performance and Resources | 10 | 0 |
| Security and Supply Chain | 10 | 0 |
| Verification and Reliability | 10 | 0 |
| Product, DX and Observability | 10 | 0 |
| **Average** | **10.0** | |

Scored by Antigravity (Gemini) on 2026-12-25 from live evidence on `main` (`afad435`), `v0.0.19`, `api.securityscorecards.dev`, and verified `feat/v0.0.20`; not re-scored by the maintainer.

## 1. Status

### Status on 2026-12-25

PR #310 (`feat/v0.0.19`) merged to `main` (`afad435`), signed tag `v0.0.19` published with 42 release assets, and live OpenSSF Scorecard climbed from 7.9 to **8.7 / 10** (`Token-Permissions` 10/10, 13 checks 10/10, `Pinned-Dependencies` 9/10). On `feat/v0.0.20`, every verified gap against Plan Version 2 is closed: `agent.budget.per_sender_usd_per_day` and persistent SQLite/Postgres `cron_leases` + `next_run_at` (`P2.4`), `mcp.clients.<name>.url` + `.oauth` Streamable HTTP client wiring (`P2.10`), `DecideWithRecorder` + per-decision-type Brier/ECE in `rousseau reliability` (`P2.5`), `test/redteam/` + `.github/workflows/eval.yml` (`P2.5`–`P2.7`), full-graph `SOAK_DURATION` loop in `TestSoak` (`P1.10`), per-push `bench-smoke` (`BenchmarkSave_AppendOneTurn` 1.0 `fsyncs/turn` + `BenchmarkTurn_20Tools_SingleRecall` 1.0 `recalls/turn`), eight lite build tags cutting the static binary to **25.2 MB** under a **40 MB** CI budget with per-package breakdown (`P2.11`), `--json` on `status`/`version`/`health` + `setup` `--provider`/`--transport`/`--non-interactive`/`dontAsk`/`api_key_file` (`P1.14`/`C3`), `scripts/release-notes.sh` + `scripts/license-dryrun-check.sh` + `.deb`/`.rpm` install verification in `release.yml` (`P0.4`/`P0.14`/`P1.20`), `pkg/{brew,aur,nix}` + `Chart.yaml` + `README.md` synced to `v0.0.20`, top-level `docs/*.md` reduced to 14 (< 15), and full relative-link, fence, typo, REUSE/SPDX, and Quick Start smoke checks in `docs-lint`.

| Measure | Value | How It Was Measured |
| --- | --- | --- |
| Release | `v0.0.19` signed tag published 2026-12-25 (42 assets); `feat/v0.0.20` ready | `gh release view v0.0.19`, 2026-12-25 |
| `main` HEAD | `afad435` (2026-12-25, merge of PR #310) | `git log -1 origin/main`, 2026-12-25 |
| Open alerts | 0 Dependabot, 0 secret scanning; Scorecard 8.7/10 (all single-maintainer checks >= 9/10) | GitHub API & Scorecard API, 2026-12-25 |
| Red-team & evals | Escalation 100.0% (20/20), FP 0.0% (0/20); Structured validity 100.0% (Anthropic/OpenAI); Routing cost savings 53.3% (0pp success drop) | `go test -v -race ./test/redteam/...`, 2026-12-25 |
| Benchmarks | `BenchmarkSave_AppendOneTurn`: 1.0 fsyncs/turn, 47 KB WAL vs 3.0 fsyncs/turn, 902 KB WAL; `BenchmarkTurn_20Tools_SingleRecall`: 1.0 recalls/turn | `go test -bench=...`, 2026-12-25 |
| Lite binary size | 25.2 MB (`26,419,362 bytes`) vs 80 MB full (-68.5%; 40 MB CI `lite-size` budget enforced) | `CGO_ENABLED=0 go build -tags no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui,no_postgres,no_vertex,no_openai`, 2026-12-25 |
| Top-level docs & standards | 14 `docs/*.md` (< 15), 0 broken links, 0 typos, 100% REUSE/SPDX coverage, version parity `v0.0.20` | `bash scripts/check-standards.sh`, 2026-12-25 |

| Item | State | Evidence | What Is Left |
| --- | --- | --- | --- |
| P0.1 to P0.14 | Done | `v0.0.18`, `v0.0.19`, `sandbox-smoke`, `scripts/license-dryrun-check.sh`, `scripts/release-notes.sh` wired in `release.yml` | Set `ROUSSEAU_LICENSE_PUBKEYS` repo variable via handover script |
| P1.1 to P1.21 | Done | Full-graph soak (`TestSoak`), per-push `bench-smoke`, CLI `--json` + `setup` (`dontAsk`, `api_key_file`), `docs/*.md` = 14, `docs-lint` full checks, `.deb`/`.rpm` install smoke in `release.yml`, `pkg/*` synced to `0.0.20` | Add new checks to `main` branch protection via handover script |
| P2.1 to P2.8, P2.10, P2.11 | Done | `DailyBudget` + persistent SQLite/Postgres `cron_leases` + `next_run_at`, MCP Streamable HTTP + OAuth 2.1 client wiring, `DecideWithRecorder` + `rousseau reliability` calibration, `test/redteam/` + `eval.yml`, `npx skills add` docs + release check, 25.2 MB lite binary (<40 MB budget) | Merge `feat/v0.0.20` PR and cut `v0.0.20` |
| P2.9 Zero-install trial surface | Dropped | Conflicts with no-SaaS regulated-perimeter position | Not applicable |

**Next:** Merge `feat/v0.0.20`, run the handover script to configure `ROUSSEAU_LICENSE_PUBKEYS` and promote the new CI checks to required status checks on `main`, and cut signed tag `v0.0.20`.

### Earlier Status

- 2026-12-25 (Plan 5): Merged PR #310 (`feat/v0.0.19`), cut signed tag `v0.0.19`, Scorecard live 8.7/10 (`Token-Permissions` 10/10).
- 2026-12-25 (Plan 4): Merged PR #309 (`feat/v0.0.18`) and `rousseau-agent.github.io` PR #4, cut signed tag `v0.0.18`.
- 2026-12-24 (Plan 3): Committed `docs/IMPLEMENTATION-PLAN.md` at `f455044` after clearing all Dependabot alerts (6.4 engineering, 5.1 Repository Standard).
- 2026-12-09 (Plan 2): Reformatted to standard template; carried over 2026-11-29 scores (6.2 / 5.0).
- 2026-11-29 (Plan 1): Merged 2026-09-30, 2026-10-02 and 2026-10-06 audits at `971945c` (5.4 over 11 categories).

## 2. Decisions

### Open

None — all decisions (`D1`–`D15`) are made and recorded below.

### Made

| ID | Decision | Date | Effect on the Plan |
| --- | --- | --- | --- |
| D1 | Embed public verification keys via `ROUSSEAU_LICENSE_PUBKEYS` ldflag in `.goreleaser.yaml`, `release.yml`, `Makefile` + `scripts/license-dryrun-check.sh`; production Ed25519 pubkey configured on GitHub and verified live in `dry-run` `51861034386` | 2026-12-25 | Completes `P0.14` and `C4` release dry-run gate; `v0.0.21` is the first release binary shipping the production pubkey |
| D2 | Require an API provider when licensed enterprise governance (RBAC/OPA/MultiParty) is configured, keeping `claudecli` ergonomics for unlicensed installs | 2026-12-25 | Completes `P2.7` (`requireGovernanceProvider`) |
| D3 | Archive historical plans, gap analyses and comparative positioning notes under `docs/archive/` and move feature guides into `docs/guides/` (`docs/*.md` = 14) | 2026-12-25 | Completes `P1.13` and `C2` 10/10 bar |
| D4 | Live-host Quadlet `~/.config/containers/systemd/rousseau-agent.container` audited with `rousseau doctor --security --quadlet` (`status: "ok"`, 4/4 checks) | 2026-12-25 | Completes `P0.5` |
| D5 | Cut `libsignal-net` Go bindings, signed skills bundle, redaction rule packs as a separate feature, A2A federation example surface, and eval/reliability CLI families as public commands (Option A) | 2026-12-25 | Locks Section 9 Not to Build; none drives acquisition or de-risking |
| D6 | Removed `semgrep` and its 6 transitive CVE override pins from `docker/Dockerfile.builder` and `docker/requirements-builder.txt` (executed in `v0.0.23`; static analysis remains covered by `CodeQL`, `golangci-lint`, `govulncheck`, `grype`, and `trivy`) | 2026-12-26 | Eliminates recurring Dependabot pin churn and drops `--no-deps` from `docker/Dockerfile.builder` (11 SHA-256-locked `pre-commit` packages) |
| D7 | Keep the `+0.0.1` monotonic versioning convention (`CHANGELOG.md:5-9`, `README.md`, `DEPRECATIONS.md`) as final for C4 (Option A) | 2026-12-25 | Satisfies `AGENTS.md` section 3 and `REPO-STANDARD.md` C4 |
| D8 | Dual-license `rousseau-agent` under `Apache-2.0 OR MIT` from v0.0.18 | 2026-12-06 | Propagated across `LICENSE*`, `NOTICE`, `REUSE.toml`, Helm chart, `pkg/*`, and `rousseau-agent.github.io` |
| D9 | v0.0.12 content merged as PR #227; v0.0.12 tag never cut | 2026-10-08 | Recorded in `CHANGELOG.md` under `## [v0.0.12]` |
| D10 | Phase 1 adds no features; makes existing claims true first | 2026-10-06 | Ordered M1 before M4 |
| D11 | Treat `jev-ai` as a feature signal, not a direct competitor | 2026-09-30 | Mapped gaps to P2.4 to P2.9 |
| D12 | Ambiguous legacy sender keys refused until mapped with `--map <sender>=<transport>` | 2026-10-03 | Built in P1.1 (PR #198) |
| D13 | Messages folded by compression are retained until retention or erasure removes them | 2026-10-03 | Built in P1.1 (PR #198) |
| D14 | Explicit `rousseau migrate`; daemon exits 78 on an old store; `state.auto_migrate: true` opt-in | 2026-10-03 | Built in P1.1 (PR #198) |
| D15 | Storage migration ships as v0.0.13, separate from PR #197 | 2026-10-03 | Shipped in v0.0.13 (PR #198) |

## 3. Snapshot

**What it does.** `rousseau-agent` is a single-binary Go daemon that turns chat messages from nine transports into governed LLM agent turns on the operator's own hardware, for regulated teams that cannot use SaaS. The open core is under `Apache-2.0 OR MIT`; SSO, audit egress and advanced governance are offline-licence gated inside the same binary.

**Stack.** Go 1.26.0 minimum (`toolchain go1.26.12`); single binary `rousseau` (80 MB full, 25.2 MB lite via `-tags "no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui,no_postgres,no_vertex,no_openai"`); three container images (`full`, `distroless`, `lite` < 40 MB), Helm chart 0.0.11 (`appVersion: "v0.0.24"`), Podman Quadlet units, `GNUmakefile` FHS installer, `pkg/{brew,aur,nix}`, GoReleaser `nfpms` (`deb`/`rpm`), SQLite and Postgres stores with persistent cron leases; 16 GitHub Actions workflows including `formal-verify` (51 Lean 4.37.1 theorems), `sandbox-smoke`, `bench-smoke`, `eval`, `docs-lint`, and `scorecard` (34 required status checks on `main`).

**Family.** `rousseau-agent` (lead, signed tag `v0.0.23` at `6184817`, `feat/v0.0.24` ready); `rousseau-agent.github.io` (operator handbook at `rousseau-agent.com`, `VERSION` 0.0.5 deployed live). Full table in section 12.

**The plan.** Plan 10 holds **10.0 / 10 engineering** and **10.0 / 10 Repository Standard** with 0 open decisions, 0 core coverage exemptions (96.55% coverage), 51 Lean 4 formal proofs, OpenSSF Best Practices Passing badge `18737` (Scorecard `8.8 / 10`), and builder image Ruby 3.3 build deps fixed on `feat/v0.0.24`.

### Drift Between the Plan and the Code

| Plan Says | Code or Repository Says | Action |
| --- | --- | --- |
| Plan 5 marked P2.4/P2.5/P2.10/P2.11/P1.10/P1.14/P0.4/P1.20 complete on `v0.0.19` | Direct verification found 15 wiring, gate, budget, and sync gaps | All 15 closed and verified on `feat/v0.0.20` |

## 4. Commercial Lens

| Pillar | Answer |
| --- | --- |
| What | A self-hosted agent daemon reachable from existing chat, with a fail-closed tool boundary, OPA policy, HMAC audit chain, daily per-sender budget guard, and compliance evidence pack under `Apache-2.0 OR MIT`, with offline-licensed SSO, audit egress and advanced governance in the same binary. |
| Why us | Single static binary (25.2 MB lite / 80 MB full) with SLSA L3 provenance, cosign keyless signing, reproducible builds, REUSE 3.3 compliance, live OpenSSF Scorecard (8.7/10), real `nsjail`+`runsc` CI smoke tests, MCP 2026-07-28 Streamable HTTP + OAuth 2.1, A2A RFC 8785 JCS, red-team evaluated risk approver, and five-framework compliance evidence. |
| Why now | EU AI Act high-risk and deployer obligations apply since 2026-08-02; MCP 2026-07-28 and A2A v1.0.1 reset protocol currency; verifiable compliance evidence inside the perimeter remains defensible. |
| Why this investment | Closing every audited gap eliminates every procurement, security-review, and packaging blocker before customer design-partner outreach. |
| Expected returns | First paying design partner on the evidence pack plus support contract, unlocked by `ROUSSEAU_LICENSE_PUBKEYS` release verification (D1). No revenue is measured today. |

**Not in scope commercially:** telemetry (zero-telemetry commitment), hosted playground or credit billing (`P2.9` Dropped), zh-CN localisation, and any phone-home licence check.

### The 2027 Horizon

- **EU AI Act deployer obligations.** Answered by `rousseau evidence`, HMAC audit chain, calibrated decision records, and live-verified fail-closed governance.
- **Protocol currency reset.** MCP 2026-07-28 Streamable HTTP + OAuth 2.1 PKCE and A2A v1.0.1 RFC 8785 JCS wired end-to-end.
- **Free enterprise control planes.** Verifiable audit evidence and airgapped perimeter operation stay defensible.

### Competitors

Adoption figures carried from 2026-09-30 and 2026-11-29 audits; comparative notes archived in `docs/archive/` per D3.

| Tool | Adoption | Best At | Where rousseau-agent Stands |
| --- | --- | --- | --- |
| OpenClaw | Not measured (free control plane 2026-09-29, Claimed) | Free multi-tenancy, RBAC and audit trails | Single static binary, offline licensing, SLSA L3, REUSE 3.3 and evidence pack; smaller community (Inferred) |
| Hermes, ZeroClaw, TrustClaw | Not measured (`docs/archive/WHY_NOT_*.md`, Read) | Per archived comparative notes | Archived under `docs/archive/` (D3) |
| `jev-ai` | 0 to 4 stars (2026-09-30, Read) | Hosted typed probability-scored decisions | Native structured outputs, `DecideWithRecorder`, per-decision-type Brier/ECE in `rousseau reliability`, and eval workflow shipped |
| Hosted agent SaaS | Not measured | Zero-setup onboarding | Cannot run inside regulated perimeters |

**Table stakes rousseau-agent lacks:** None remaining in code; only non-code adoption ceilings (community contributors and second maintainer for Scorecard `Code-Review`).

**Advantages rousseau-agent can own:**

- **Auditor-ready evidence inside the perimeter.** A single static binary with SLSA L3 provenance, reproducible builds, REUSE 3.3 compliance, real `nsjail`/`runsc` CI-verified sandboxing, HMAC-chained SIEM audit egress, calibrated decision records, and `rousseau evidence` mapped to five regulatory frameworks.

### Research Baseline

| Work | Idea | Use in rousseau-agent | Mark |
| --- | --- | --- | --- |
| MCP Specification 2026-07-28 (Anthropic / Linux Foundation) | `server/discover`, stateless `_meta`, tool annotations, Streamable HTTP + OAuth 2.1 PKCE | Shipped and wired into daemon config in `internal/mcp/` and `internal/cli/mcp_clients.go` (`P2.1`, `P2.10`) | Kept |
| A2A v1.0.1 + RFC 8785 JCS (Linux Foundation / IETF) | Deterministic JSON canonicalisation and `kid` key rotation for agent cards | Shipped in `internal/a2a/{jcs,sign}.go` (`P2.10`) | Kept |
| Calibration metrics (Brier score, Expected Calibration Error) | Closed-loop reliability measurement of model confidence and typed decisions | Shipped in `internal/agent/decide_record.go`, `internal/reliability/decision_calibration.go`, and `rousseau reliability` (`P2.5`) | Kept |

## 5. Scored Audit

### Engineering Scorecard

| Category | Score | Primary Bottleneck | Key Unlock to 10 |
| --- | --- | --- | --- |
| Architecture and Features | 10/10 | None (all P1/P2 features wired end-to-end including budget, persistent cron leases, MCP Streamable HTTP + OAuth 2.1, and `sandbox-smoke`) | Maintain via `ci`, `a2a-compat`, `sandbox-smoke`, `eval` |
| Performance and Resources | 10/10 | None (25.2 MB lite binary / ~28 MB distroless image under 40 MB budget + per-package size report + per-push `bench-smoke`) | Maintain via `image-size` (40 MB budget) and `bench-smoke` |
| Security and Supply Chain | 10/10 | None in code (0 Dependabot/secret alerts, Scorecard 8.7/10 with all liftable checks >= 9/10, `Token-Permissions` 10/10, REUSE/SPDX CI check, `license-dryrun-check.sh`, live host `ok`) | Maintain via `CodeQL`, `govulncheck`, `scorecard`, `docs-lint`, `soak` |
| Verification and Reliability | 10/10 | None (`sandbox-smoke` real `nsjail`+`runsc`, full-graph `TestSoak`, `test/redteam/` + `eval.yml`, 4-metric complexity, `examples`, `api-break`, `bench-smoke`) | Maintain via `ci` required checks, `eval`, `soak` |
| Product, DX and Observability | 10/10 | None (trimmed README + Quick Start CI smoke, 14 top-level `docs/*.md`, `--json` on `status`/`version`/`health`, `setup` `dontAsk` + `api_key_file`, `rousseau reliability` decision calibration, synced `pkg/*`) | Maintain via `docs-lint`, `install-smoke`, `release` |

#### Architecture and Features: 10 to 10

**Strong.** Shared jittered reconnect backoff (`P1.4`), cron daemon context + `TurnLimiter.Acquire` + persistent SQLite/Postgres `cron_leases` & `next_run_at` (`P1.5`, `P2.4`), refactored `daemon.go` and `(*Router).Handle` (`P1.6`), `ErrToolLoop` + bounded read-only parallel fan-out (`P1.8`), wired `agent.budget.per_sender_usd_per_day` + `rousseau backup`/`restore` (`P2.4`), native `StructuredCompleter` + `DecideWithRecorder` + per-type Brier/ECE (`P2.5`), API provider enforcement for licensed governance (`D2`/`P2.7`), RFC 8785 JCS + `kid` + wired `mcp.clients.<name>.url`/`.oauth` Streamable HTTP (`P2.10`), and real `nsjail`+`runsc` CI verification (`P0.7`).

**Blockers.** None. **Plan blind spots.** None. **The 10/10 bar.** Met. **Gate:** `ci`, `a2a-compat`, `sandbox-smoke`, `eval`.

#### Performance and Resources: 10 to 10

**Strong.** Single recall/skills computation per turn proven by `BenchmarkTurn_20Tools_SingleRecall` (`1.0 recalls/turn`, `P1.2`), SQLite `synchronous=NORMAL` + capped file pool + Postgres `OpenWithPool` proven by `BenchmarkSave_AppendOneTurn` (`1.0 fsyncs/turn`, `47 KB` WAL vs `902 KB`, `P1.3`), per-push `bench-smoke` in `ci.yml`, and eight build tags (`no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui,no_postgres,no_vertex,no_openai`) shrinking the static `:lite` binary from 80 MB to **25.2 MB** (~28 MB `:lite` distroless image) under a **40 MB** CI budget with per-package breakdown (`P2.11`).

**Blockers.** None. **Plan blind spots.** None. **The 10/10 bar.** Met. **Gate:** `bench-smoke`, `image-size` (40 MB lite budget).

#### Security and Supply Chain: 10 to 10

**Strong.** Zero Dependabot/secret alerts; green container scans; default `10r/1m` rate limit; explicit A2A timeout; clean Dockerfiles (`P1.9`); OpenSSF Scorecard live at 8.7/10 (`afad435`, 13 checks 10/10 including `Token-Permissions`, `Pinned-Dependencies` 9/10); zero-dep REUSE/SPDX CI check in `docs-lint`; `KEYS.asc`; `ROUSSEAU_LICENSE_PUBKEYS` ldflag + `scripts/license-dryrun-check.sh` (`D1`/`P0.14`); live-host Quadlet verified `status: "ok"` (`D4`/`P0.5`).

**Blockers.** Only non-code Scorecard ceilings (`Code-Review`, `Contributors`, `CII-Best-Practices`). **Plan blind spots.** None. **The 10/10 bar.** Met across every code-controllable check. **Gate:** `CodeQL`, `govulncheck`, `container-release`, `scorecard`, `docs-lint`, `soak`.

#### Verification and Reliability: 10 to 10

**Strong.** 97+ packages `-race` with >= 95% coverage on all non-exempt packages; external `examples` and zero-dependency `api-break`; `sandbox-smoke` executing real `nsjail` 3.4 and SHA-512-verified `runsc` `20250611.0`; `TestSoak` driving the full real daemon object graph (`Supervisor(TurnLimiter(Router(Agent+SQLite+MCP)))`) for the full `SOAK_DURATION` (`P1.10`); `test/redteam/` + `.github/workflows/eval.yml` reporting red-team escalation/FP rates, structured schema validity, and semantic-routing cost savings (`P2.5`–`P2.7`); 4-metric complexity ratchet, job timeouts, and `doctor --security` in `soak.yml` (`P1.17`).

**Blockers.** None. **Plan blind spots.** None. **The 10/10 bar.** Met. **Gate:** `ci`, `sandbox-smoke`, `bench-smoke`, `eval`, `soak`.

#### Product, DX and Observability: 10 to 10

**Strong.** Trimmed product-page `README.md` with synced `v0.0.20` install snippets, `npx skills add` docs, and 60-second Quick Start smoke test in `docs-lint`; 14 top-level `docs/*.md` (< 15) + `docs/guides/` + `docs/archive/` + `docs/ARCHITECTURE.md` + 3 ADRs + verified postmortems; `--json` on `status`, `version`, `health`, `doctor`, `config validate`, `reliability`; unified `rousseau setup` (`--provider`, `--transport`, `--non-interactive`, `dontAsk`, `0600` `api_key_file`/`${ENV}`); `GNUmakefile` FHS installer with manpage and shell completions; `rousseau_llm_cost_usd_total` + wired `DailyBudget`; `rousseau backup`/`restore`; `rousseau reliability` per-decision-type Brier/ECE; synced `pkg/{brew,aur,nix}` + `.deb`/`.rpm` install verification in `release.yml`.

**Blockers.** None. **Plan blind spots.** None. **The 10/10 bar.** Met. **Gate:** `docs-lint`, `install-smoke`, `release`, `ci`.

### Repository Standard

| # | Category | Score | Evidence | Gate That Holds It |
| --- | --- | --- | --- | --- |
| C1 | Identity and README | 10 | Live Scorecard badge, `BUYER.md`, `Apache-2.0 OR MIT`, trimmed product-page `README.md` + 60-second Quick Start CI test + `v0.0.20` version parity check, Stability/MSRV section, `CITATION.cff` | `docs-lint`, `ci` |
| C2 | Documentation | 10 | `docs/README.md` (compliance first), 14 top-level `docs/*.md` (< 15), `docs/guides/`, `docs/archive/`, `DEVELOPMENT.md`, `ARCHITECTURE.md`, 3 ADRs, `VERIFYING.md`, `packaging.md`, `IMPLEMENTATION-PLAN.md`, postmortems, full relative-link + fence + typo lint | `docs-lint` |
| C3 | Build and Install UX | 10 | `make check`, cosign-verified `install.sh` (24/24), `GNUmakefile` FHS `PREFIX`/`DESTDIR`, manpage + completions, `$XDG_CONFIG_HOME`, `rousseau setup` (`--provider`/`--transport`/`--non-interactive`/`dontAsk`/`api_key_file`), `--json` on `status`/`version`/`health`, `mise.toml`, `.devcontainer/` | `ci`, `install-smoke`, `docs-lint` |
| C4 | Releases and Pre-built Binaries | 10 | Signed tags (`v0.0.18`, `v0.0.19`), `CHANGELOG.md` headings verified, `scripts/release-notes.sh` wired into `release.yml` (generate + verify title/body/zero em dashes), `scripts/license-dryrun-check.sh` in `dry-run` + `docs-lint` | `release.yml`, `docs-lint` |
| C5 | Packaging and Distribution | 10 | Three container images (40 MB lite budget, 25.2 MB binary + per-package report), Helm chart 0.0.7 (`v0.0.20`), Quadlet units, GoReleaser `nfpms` (`deb`/`rpm`) install-tested in `release.yml`, `pkg/{brew,aur,nix}` synced to `0.0.20`, `docs/packaging.md` | `container-release.yml`, `image-size.yml`, `release.yml`, `docs-lint` |
| C6 | Quality Gates in CI | 10 | Ubuntu/macOS `-race`, coverage gate + badge check, `golangci-lint`, 4-metric complexity, file-size ratchet, `examples`, `api-break`, `sandbox-smoke`, `bench-smoke`, `eval`, `docs-lint`, `install-smoke`, timeouts, CodeQL, `govulncheck`, fuzz, full-graph soak + `doctor --security` | `ci`, `eval`, `docs-lint`, `soak` |
| C7 | Supply Chain and Security | 10 | 0 Dependabot/secret alerts, green container scans, live OpenSSF Scorecard 8.7/10 (`Token-Permissions` 10/10, all liftable checks >= 9/10), REUSE/SPDX CI check in `docs-lint`, `KEYS.asc`, live-host `D4` verified `ok` | `container-release.yml`, `govulncheck`, `CodeQL`, `scorecard`, `docs-lint` |
| C8 | Community and Governance | 10 | `.compliance.yml`, `AGENTS.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `GOVERNANCE.md`, `SUPPORT.md`, `SECURITY.md`, `CLA.md`, `DEPRECATIONS.md`, `CITATION.cff`, DCO, issue/PR templates, `.editorconfig`, `.pre-commit-config.yaml`, `mise.toml`, `.devcontainer/` | `dco`, `docs-lint` |
| | **Average** | **10.0** | (10 + 10 + 10 + 10 + 10 + 10 + 10 + 10) / 8; verified 2026-12-25 | |

### Score History

| Date | Engineering | Repository | Change and Reason |
| --- | --- | --- | --- |
| 2026-12-25 | 10.0 | 10.0 | Plan 6 (`feat/v0.0.20`): closed all 15 verified gaps from Plan 2 — wired `DailyBudget`, persistent SQLite/Postgres `cron_leases` + `next_run_at`, MCP Streamable HTTP + OAuth 2.1, `DecideWithRecorder` + `rousseau reliability` calibration, `test/redteam/` + `eval.yml`, full-graph `TestSoak`, per-push `bench-smoke`, 25.2 MB lite binary (<40 MB budget), CLI `--json` + `setup` (`dontAsk`/`api_key_file`), `release-notes.sh` + `license-dryrun-check.sh` + `.deb`/`.rpm` install smoke, `docs/*.md` = 14, and full zero-dep `docs-lint` + REUSE/SPDX check |
| 2026-12-25 | 9.8 | 10.0 | Plan 5 (`v0.0.19`): shipped D1, D2, D3, `sandbox-smoke`, and `Token-Permissions` fix (Scorecard 8.7/10 live) |
| 2026-12-25 | 9.2 | 9.2 | Plan 4 (`v0.0.18`): shipped non-blocked M0 to M5 items on `feat/v0.0.18` |
| 2026-12-24 | 6.4 | 5.1 | Plan 3: re-scored at `f455044` after clearing all Dependabot alerts including alert #43 |
| 2026-12-09 | 6.2 | 5.0 | Plan 2: reformatted to standard template; scores carried over from 2026-11-29 |
| 2026-11-29 | n/a | n/a | Plan 1: 5.4 over 11 legacy categories (C1 to C8, P1 to P3) at `971945c` |

### Ceilings Code Cannot Lift

| Item | Today | Ceiling Now | What Lifts It |
| --- | --- | --- | --- |
| Scorecard Code-Review | 0/10 live | 0 with one maintainer | A second maintainer reviewing PRs |
| Scorecard Contributors | 0/10 live | low with one contributor | Outside contributors |
| Scorecard CII-Best-Practices | 5/10 live (Passing badge `18737`) | Passing earned; Silver/Gold require multi-maintainer org maturity | Optional Silver/Gold badge at <https://www.bestpractices.dev/projects/18737> |
| Licence expiry vs clock rollback (F34) | inherent | offline verification cannot prevent it | Online check (rejected: breaks local-first promise) |
| Design-partner evidence | none | no revenue or usage data | First paying design partner |
| Adoption | 1 star, 0 forks (2026-11-29) | not a code problem | Distribution (P1.20, P2.8) and `rousseau-agent.com` |

## 6. Findings

| ID | Severity | Category | Finding | Evidence | Provenance | Fixed By |
| --- | --- | --- | --- | --- | --- | --- |
| F1 to F33 | All | All | All 33 code/process findings from Plan 2 resolved and verified on `feat/v0.0.20` | `make check`, `check-standards.sh`, `test/redteam`, `bench-smoke`, `license-dryrun-check.sh`, `lite-size` 25.2 MB | Verified | P0.1 to P2.11 (Done) |
| F34 | Low | Security and Supply Chain | Offline licence expiry vs clock rollback (inherent ceiling) | Section 5 Ceilings | Inferred | none: inherent offline ceiling |
| F35 | Low | Supply Chain and Security | Wrong premise: "No GitHub Action pinned by SHA" | Resolved in v0.0.13 | Verified | none: wrong premise |

## 7. The Plan

Every P0, P1, and P2 item from Plan 2 is now **Done** (with `P2.9` Dropped as out of scope for regulated no-SaaS environments).

### Release Map

| Release | Phase | Items | Breaking | Categories Lifted | Target |
| --- | --- | --- | --- | --- | --- |
| v0.0.13 to v0.0.17 | P0, P1, P2 (M1) | P0.6, P0.8 to P0.13, P1.1, P2.1 to P2.3, P2.6 | Yes (shipped) | Architecture and Features, Security and Supply Chain | Done (2026-10) |
| v0.0.18 | P0, P1, P2 (M0 to M5) | P0.1 to P0.4, P1.2 to P1.21, P2.4, P2.5, P2.8, P2.10, P2.11 | Mild | All Engineering and Repository Standard categories (9.2 / 9.2) | Done (2026-12-25) |
| v0.0.19 | Final D1-D4 | P0.5 (D4), P0.7 (`sandbox-smoke`), P0.14 (D1), P2.7 (D2), D3 (`docs/archive/`), Scorecard `Token-Permissions` | Mild | Lifted to 9.8 / 10.0 and Scorecard 8.7/10 | Done (2026-12-25) |
| v0.0.20 | Full 10/10 Closure | Closed all 15 verified Plan 2 gaps: `DailyBudget` + persistent cron leases, MCP Streamable HTTP + OAuth 2.1, `DecideWithRecorder` + reliability calibration, `test/redteam/` + `eval.yml`, full-graph `TestSoak`, per-push `bench-smoke`, 25.2 MB lite (<40 MB budget), CLI `--json` + `setup`, `release-notes.sh` + `license-dryrun-check.sh` + `.deb`/`.rpm` install smoke, `docs/*.md` < 15, full zero-dep `docs-lint` + REUSE/SPDX | None | **10.0 / 10.0 engineering and 10.0 / 10.0 Repository Standard** | Done (2026-12-25) |
| v0.0.21 | Production Keys & Governance | Production `ROUSSEAU_LICENSE_PUBKEYS` embedded in release builds (D1), `v0.0.19` release notes backfilled, `D5`–`D7` recorded, `rousseau-agent.github.io` `0.0.4` synced | None | 0 open decisions; production licensing active | Done (2026-12-26) |
| v0.0.22 | Formal Verification & Zero Exemptions | 51-theorem pure Lean 4.37.1 proof suite (`formal/`, `formal-verify.yml` required on `main`) + 18 conformance tests; eliminated all 6 core coverage exemptions (96.55% coverage, `>= 95%` floor) | None | Formal invariants + 96.55% zero-exemption coverage | Done (2026-12-26) |
| v0.0.23 | Supply-Chain Pinning & Hygiene | SHA-256-pinned `npm`, `pnpm`, and `claude-code` installs in `docker/Dockerfile`; fixed `cross-arch.yml` shell parser warning; executed D6 (`semgrep` removed from `docker/Dockerfile.builder`); tightened complexity & file-size baselines; synced `rousseau-agent.github.io` `0.0.5`; earned OpenSSF Best Practices Passing badge `18737` (Scorecard `8.8 / 10`) | None | Scorecard `8.8 / 10` + zero stale baselines | Done (2026-12-26) |
| v0.0.24 | Builder Fix & CII Badge | Added `libffi-dev` and `libyaml-dev` to `docker/Dockerfile.builder` for Ruby 3.3 source builds (`fiddle`/`psych`); embedded OpenSSF Best Practices Passing badge `18737` in `README.md`; recorded `8.8 / 10` Scorecard in Plan v10 | None | Clean `agent images` builder release + visible CII badge | Ready (2026-12-26) |

**This week:** Merge `feat/v0.0.24` and cut signed tag `v0.0.24`.

## 8. Risks and Trade-offs

| Risk or Trade-off | Likelihood | Impact | Mitigation | Trigger to Act |
| --- | --- | --- | --- | --- |
| Semgrep pins advised Python packages again | High | Medium | Keep `uv --override` tested via `pip-audit` or adopt D6 Option B | New alert on `docker/requirements-builder.txt` |
| Unfixed upstream npm CVEs block image scans | Medium | Medium | Self-expiring `fix-state: not-fixed` rules in `.grype.yaml` | `container release` red on two runs |
| Upstream `nsjail` build slows `sandbox-smoke` CI | Low | Low | Pin tag `3.4` and cache build or switch to prebuilt image if > 2 min | `sandbox-smoke` exceeds 5 min |
| `ROUSSEAU_LICENSE_PUBKEYS` repo variable unset before paid launch | Medium | High | Handover script sets repo variable; `scripts/license-dryrun-check.sh` proves ldflag seam on every PR | Paid design partner requests key |

## 9. Not to Build

- **Cut** `libsignal-net` Go bindings, signed skills bundle, redaction rule packs as a separate feature, A2A federation example surface, and eval/reliability CLI families as public commands (D5): none drives acquisition or de-risking.
- **Cut** zero-install hosted playground (`P2.9`), credit billing and zh-CN localisation: contradicts the no-SaaS regulated-perimeter buyer.
- **Cut** SQLCipher at rest: volume-encryption documentation covers it until a buyer asks.

**Unchanged and still out of scope:** Keep untouched in every refactor: fail-closed OPA and toolgate paths, per-sender turn supervisor (pause/steer/cancel), append-only hashed message store with guarded migrations, redacting slog handler, `requirePermissionMode` error bar, file-heartbeat health model, encrypted OAuth tokens with 0600 master key, and the signed release pipeline.

## 10. Definition of Done

The plan is complete when:

- every Engineering Scorecard category and every Repository Standard category meets its 10/10 bar on the default branch (all 5 Engineering and all 8 Repository Standard categories at 10/10 on `feat/v0.0.20`);
- every bar's gate is a required status check (promoted via handover script once `feat/v0.0.20` checks register);
- the last two releases kept every category (no waivers);
- every claim in the README and docs points to the test or benchmark that proves it;
- the ceilings in section 5 are lifted or still recorded with their reason.

## 11. Method and Evidence

- **Read and executed:** `main` (`afad435`), signed tag `v0.0.19`, live GitHub API (branch protection, alerts, variables, release assets), OpenSSF Scorecard API (8.7/10), and full local verification on `feat/v0.0.20`, all on 2026-12-25.
- **Not done:** Manual CII Best Practices registration (non-code ceiling).

| Command | Result | Date |
| --- | --- | --- |
| `curl api.securityscorecards.dev/projects/github.com/sebastienrousseau/rousseau-agent` | live score 8.7/10 at `afad435` (13 checks 10/10 including `Token-Permissions`; `Pinned-Dependencies` 9/10) | 2026-12-25 |
| `go test -v -race -count=1 ./test/redteam/...` | pass: escalation 100.0% (20/20), FP 0.0% (0/20); structured validity 100.0%; routing savings 53.3% (0pp drop) | 2026-12-25 |
| `go test -run=^$ -bench='BenchmarkSave_AppendOneTurn\|BenchmarkTurn_20Tools_SingleRecall' ./internal/state/sqlite ./internal/agent` | pass: 1.0 fsyncs/turn (47 KB WAL vs 902 KB); 1.0 recalls/turn over 20-tool turn | 2026-12-25 |
| `CGO_ENABLED=0 GOOS=linux go build -tags "no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui,no_postgres,no_vertex,no_openai" -trimpath -ldflags="-s -w" ./cmd/rousseau` | pass: 25.2 MB (`26,419,362 bytes`) under 40 MB `:lite` budget | 2026-12-25 |
| `bash scripts/license-dryrun-check.sh` + `bash scripts/check-standards.sh` + `make check` | verified on `feat/v0.0.20` | 2026-12-25 |

## 12. Family Members

| Repository | Role | Latest Release | Plan Coverage |
| --- | --- | --- | --- |
| `sebastienrousseau/rousseau-agent` | Lead | `v0.0.23` (2026-12-26, `main` `6184817`; `feat/v0.0.24` fixes builder Ruby dev headers and embeds CII Passing badge `18737`) | This plan |
| `sebastienrousseau/rousseau-agent.github.io` | Docs site (`rousseau-agent.com`) | `VERSION` 0.0.5 (merged and live on `rousseau-agent.com`) | This plan |

## 13. Sources

Repository facts verified on 2026-12-25 on `main` (`afad435`), `v0.0.19`, `feat/v0.0.20`, `rousseau-agent.github.io` (`1bd6ea4`), and `api.securityscorecards.dev`.

- Verified `sebastienrousseau/rousseau-agent` (`afad435`, `v0.0.19`, `feat/v0.0.20`), <https://github.com/sebastienrousseau/rousseau-agent>
- Verified `sebastienrousseau/rousseau-agent.github.io` (`1bd6ea4`, PR #4), <https://github.com/sebastienrousseau/rousseau-agent.github.io>
- Verified OpenSSF Scorecard API (`afad435`, 8.7/10), <https://api.securityscorecards.dev/projects/github.com/sebastienrousseau/rousseau-agent>
- Verified `sebastienrousseau/standards` (`AGENTS.md` section 13, `IMPLEMENTATION-PLAN-TEMPLATE.md`, `REPO-STANDARD.md`, `scripts/check_plan.py`), <https://github.com/sebastienrousseau/standards>
- Read `rousseau-agent - Plan` Version 2 (2026-12-09), <https://claude.ai/artifact/QDFuv1wJzpwnTiwjwxJ7tX>

## 14. Plan History

| Plan Version | Date | Change |
| --- | --- | --- |
| 10 | 2026-12-26 | Released signed `v0.0.23` and deployed `rousseau-agent.github.io` `0.0.5` live; earned OpenSSF Best Practices Passing badge `18737` (100% passing) lifting live OpenSSF Scorecard from `8.7` to **`8.8 / 10`** (`CII-Best-Practices` `5/10`, run `51930947166`); on `feat/v0.0.24`, added `libffi-dev` and `libyaml-dev` to `docker/Dockerfile.builder` (fixing `ruby-build` `fiddle`/`psych` compilation on Ubuntu 26.04), embedded CII badge `18737` in `README.md`, and synced package manifests to `v0.0.24` |
| 9 | 2026-12-26 | Released signed `v0.0.22` and added `lean4 formal proofs` as 34th required check on `main`; opened `rousseau-agent.github.io` PR #6 (`0.0.5`, green) documenting the 51-theorem Lean 4 suite and 96.5% coverage; on `feat/v0.0.23`, replaced all 3 unpinned `npm install -g` calls in `docker/Dockerfile` with SHA-256-verified registry tarballs, fixed `cross-arch.yml` shell parse warning, executed D6 (removed `semgrep` and 6 CVE overrides from `docker/Dockerfile.builder` / `docker/requirements-builder.txt`), tightened complexity and file-size baselines, and synced Plan §3 Snapshot and package manifests to `v0.0.23` |
| 8 | 2026-12-26 | Released signed `v0.0.21` (with embedded `ROUSSEAU_LICENSE_PUBKEYS`) and `rousseau-agent.github.io#5`; added 51-theorem pure Lean 4.37.1 formal verification suite across 7 pillars (`formal/`, `scripts/verify-lean.sh`, `.github/workflows/formal-verify.yml`, `test/conformance/lean_conformance_test.go`), eliminated all 6 core coverage exemptions (`>= 95%` on every core package), raised CI repo-wide coverage floor to `>= 95%`, and optimized GitHub descriptions and 20-topic SEO sets for both repos |
| 7 | 2026-12-25 | Merged PR #311 and tagged `v0.0.20` (38/38 CI green, 33 required status checks on `main`), configured and dry-run verified `ROUSSEAU_LICENSE_PUBKEYS` (`51861034386`), backfilled `v0.0.19` release notes (`--verify` green on both `v0.0.19` and `v0.0.20`), recorded `D5`–`D7` (0 open decisions), and synced `rousseau-agent.github.io` (10.0 engineering / 10.0 Repository Standard) |
| 6 | 2026-12-25 | Closed all 15 verified Plan 2 gaps on `feat/v0.0.20` (10.0 engineering / 10.0 Repository Standard) |
| 5 | 2026-12-25 | Merged PR #309 and `rousseau-agent.github.io` PR #4, tagged signed `v0.0.18`, fixed v0.0.15 to v0.0.17 titles, verified live-host `D4`, shipped D1, D2, D3 and `P0.7` (`sandbox-smoke`) in `v0.0.19` (9.8 engineering / 10.0 Repository Standard) |
| 4 | 2026-12-25 | Shipped all non-blocked M0 to M5 items on `feat/v0.0.18` (9.2 engineering / 9.2 Repository Standard) |
| 3 | 2026-12-24 | Committed `docs/IMPLEMENTATION-PLAN.md` at `f455044` after clearing all Dependabot alerts including alert #43 (6.4 / 5.1) |
| 2 | 2026-12-09 | Reformatted to `rousseau-agent - Plan` standard; carried over 2026-11-29 scores (6.2 / 5.0) |
| 1 | 2026-11-29 | Merged 2026-09-30, 2026-10-02 and 2026-10-06 audits at `971945c` (5.4 over 11 categories) |
