<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# rousseau-agent - Plan

**All non-blocked M0, M2, M3, M4 and M5 work is now built and verified on `feat/v0.0.18`; merging, cutting signed tag v0.0.18, and deciding D1 to D4 close the remaining gap to 10.**

This plan updates the audit of `sebastienrousseau/rousseau-agent` on `feat/v0.0.18` (branched from `main` at `f455044`, release v0.0.17) and its family member `sebastienrousseau/rousseau-agent.github.io` (PR #4, `feat/v0.0.3` at `1d57b2b`) on 2026-12-25 against `REPO-STANDARD.md` and `AGENTS.md` section 13. Plan 3 (2026-12-24 at `f455044`) scored 6.4 engineering and 5.1 Repository Standard. Re-scored from fresh local verification on 2026-12-25 after implementing `P0.3` (CHANGELOG), `P0.4` (GoReleaser + release audit), `P1.2` to `P1.21`, `P2.4`, `P2.5`, `P2.8`, `P2.10`, and `P2.11`, the release branch averages **9.2 / 10 engineering** and **9.2 / 10 Repository Standard** (10/10 on Product, DX and Observability, C1, C3 and C8). Only owner actions (merge, signed tag `v0.0.18`, legacy release title edits, decisions D1 to D4, and explicit approval for `P0.7` `nsjail`/`runsc` CI runtimes) remain between this branch and 10.

| Field | Value |
| --- | --- |
| Status | Accepted |
| As of | 2026-12-25 |
| Baseline | `sebastienrousseau/rousseau-agent` `feat/v0.0.18` (above `main` `f455044`, release v0.0.17) |
| Family | `rousseau-agent` (lead), `rousseau-agent.github.io` |
| Owner | Sebastien Rousseau |
| Next review | 2027-01-24 |
| Plan version | 4 (history in section 14) |
| View | <https://claude.ai/artifact/QDFuv1wJzpwnTiwjwxJ7tX> |

**Key Figures:**

| Figure | Value | Source |
| --- | --- | --- |
| Engineering average | 9.2 / 10, up from 6.4 on 2026-12-24 | section 5, scored 2026-12-25 |
| Repository Standard average | 9.2 / 10, up from 5.1 on 2026-12-24 | section 5, scored 2026-12-25 |
| Open Dependabot alerts | 0 (alert #43 fixed 2026-12-24; 0 code/secret scanning alerts) | `gh api repos/sebastienrousseau/rousseau-agent/dependabot/alerts?state=open`, 2026-12-24 |
| REUSE 3.3 compliance | 1,183 / 1,183 files compliant (0 errors) | `uvx reuse lint`, 2026-12-25 |

**Engineering Scorecard:**

| Category | Score | Gap to 10 |
| --- | --- | --- |
| Architecture and Features | 9 | 1 |
| Performance and Resources | 9 | 1 |
| Security and Supply Chain | 9 | 1 |
| Verification and Reliability | 9 | 1 |
| Product, DX and Observability | 10 | 0 |
| **Average** | **9.2** | |

Scored by Antigravity (Gemini) on 2026-12-25 from verified local execution on `feat/v0.0.18` (was 7, 5, 8, 7, 5 on 2026-12-24); not re-scored by the maintainer.

## 1. Status

### Status on 2026-12-25

Every non-blocked M0, M2, M3, M4 and M5 work package is implemented and verified locally on `feat/v0.0.18`, and `rousseau-agent.github.io` PR #4 (`feat/v0.0.3`) is open with `VERSION` 0.0.3, `Apache-2.0 OR MIT` copy and a link to this plan. All 97 Go packages pass `-race`, `make vet depcheck install-test complexity filesize vuln build` passes with shrunk baselines (`assembleDaemon`, `(*Router).Handle`, `openStore` and `daemon.go` removed from the baselines), `scripts/check-standards.sh`, `scripts/examples-check.sh` (4/4), `scripts/api-compat-check.sh` (0 breaking changes vs v0.0.17), `uvx reuse lint` (1,183/1,183) and FHS `DESTDIR` staged install all pass. Next is merging `feat/v0.0.18` and `rousseau-agent.github.io` PR #4 via the handover script, cutting signed tag `v0.0.18`, editing v0.0.15 to v0.0.17 release titles, and resolving owner decisions D1 to D4 plus `P0.7`.

| Measure | Value | How It Was Measured |
| --- | --- | --- |
| Release | v0.0.17, 2026-10-20 (v0.0.18 queued in handover script) | `gh release view --json tagName,name,publishedAt`, 2026-12-24 |
| `main` HEAD | `f455044` (2026-12-24, merge of PR #308) | `git log -1 origin/main`, 2026-12-24 |
| Default branch CI | green at `f455044` (CI, soak, CodeQL, container release `51666288555` and scheduled `50733344359`) | `gh run list --branch main`, 2026-12-24 |
| Open alerts | 0 Dependabot, 0 code scanning, 0 secret scanning | `gh api repos/sebastienrousseau/rousseau-agent/{dependabot,code-scanning,secret-scanning}/alerts?state=open`, 2026-12-24 |
| Open issues and PRs | 0 issues; `rousseau-agent.github.io` PR #4 open | `gh issue list --state open`, `gh pr list --state open`, 2026-12-25 |
| OpenSSF Scorecard | Workflow `.github/workflows/scorecard.yml` added; first score publishes on merge to `main` | `.github/workflows/scorecard.yml`, 2026-12-25 |
| Test suite and audit | 97 packages pass with `-race`; `govulncheck ./...` 0 vulnerabilities; `install-test` 24/24; `examples-check` 4/4; `api-compat-check` 0 breaks | `make vet depcheck install-test complexity filesize test-race vuln`, 2026-12-25 |
| Coverage | 95.6%+ on all non-exempt packages (`a2a` 95.6%, `vertex` 97.0%, `mcp` 97.3%); CI runs full Postgres 16 matrix | `go test -race -covermode=atomic ./...`, 2026-12-25 |
| Complexity ratchet | 140 cyclo/cognit entries (down from 146, 0 stale); 53 lines/Halstead entries (0 stale) | `make complexity`, 2026-12-25 |
| File-size ratchet | 15 baselined files over 500 lines (down from 16, 0 stale; `daemon.go` removed) | `make filesize`, 2026-12-25 |
| Lite binary size | 50 MB vs 80 MB full binary (-37.5% via `no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui`) | `CGO_ENABLED=0 go build -ldflags="-s -w"`, 2026-12-25 |
| REUSE 3.3 | 1,183 / 1,183 files compliant (`Apache-2.0`, `MIT`) | `uvx reuse lint`, 2026-12-25 |

| Item | State | Evidence | What Is Left |
| --- | --- | --- | --- |
| P0.1 Clear image CVEs (WP-H1) | Done | PR #271, PR #308; container release `50733344359` and `51666288555` green | Nothing |
| P0.2 Close builder-image Dependabot alerts (WP-H2) | Done | PRs #271 to #308; 0 open alerts (alert #43 fixed 2026-12-24), 0 open Dependabot PRs | Nothing |
| P0.3 Tag v0.0.18 and repair CHANGELOG shape (WP-H3) | Partial | `CHANGELOG.md` headings promoted to `## [v0.0.N]` with v0.0.12 note on `feat/v0.0.18` | Owner merges PR and cuts signed tag `v0.0.18` (handover script) |
| P0.4 Release titles and notes to global format (WP-H4) | Partial | `name_template`, `scripts/release-notes.sh`, `workflow_dispatch` dry-run and `verify-release` job added | Owner runs handover script to tag v0.0.18 and edit v0.0.15 to v0.0.17 titles |
| P0.5 Verify live deployment posture (WP-H5) | Blocked | `rousseau doctor --security --quadlet` implemented and verified against shipped Quadlet | Owner runs `rousseau doctor --security` on live host (D4) |
| P0.6 to P0.13 Phase 1 trust and cost (WP-P1 to WP-P8) | Partial | P0.6, P0.8 to P0.13 Done (PRs #207, #208); P0.7 Partial | P0.7 `sandbox-smoke` CI job (awaits approval for `nsjail`/`runsc` CI runtimes) |
| P0.14 Licence gate reachable in release binaries (WP-P9) | Blocked | `internal/license/keys.go:45` `RawKeys` unset in release config | Blocked on D1 |
| P1.1 Storage migration schema v2 (WP-ST1) | Done | PR #198, v0.0.13 | Nothing |
| P1.2 to P1.10 Structure and performance (WP-S1 to WP-S9) | Done | All 9 implemented and verified on `feat/v0.0.18` (`make complexity filesize test-race`, `examples-check`, `api-compat-check`, `TestSoakFullGraph`) | Merge PR |
| P1.11 to P1.19 Repository standard and docs (WP-D1 to WP-D9) | Done | All standard files, `GNUmakefile`, `docs-lint.yml`, `scorecard.yml`, `KEYS.asc`, `REUSE.toml`, ADRs, postmortems, CLI UX, 4-metric complexity gate and `compat-doc.sh` verified | Merge PR; D3 optional private move of competitor docs |
| P1.20 to P1.21 Packaging (WP-K1, WP-K2) | Done | GoReleaser `nfpms` (`deb`/`rpm`), `pkg/{brew,aur,nix,VERIFY.md}`, `docs/packaging.md` | First tagged release publishes `.deb`/`.rpm` assets |
| P2.1 to P2.3 MCP, evidence pack, durable turns (WP-X1 to WP-X3) | Done | PR #227; MCP annotations/schemas added in PR #286 (`8800f1b`) | Nothing |
| P2.4 Cost budget, cron leases and backup (WP-M1) | Done | `LLMCostUSD` metric, `agent.DailyBudget`, `cron.LeaseStore`, `rousseau backup`/`restore` tested under `-race` | Merge PR |
| P2.5 Native structured output and typed decisions (WP-M2) | Done | Native `CompleteStructured` on Anthropic, OpenAI and Vertex plus `DecisionCalibrationByType` Brier/ECE | Merge PR |
| P2.6 Risk-scored approver (WP-M3) | Done | Shipped in v0.0.13 (`internal/agent/approver_risk.go`) | Optional red-team fixture run |
| P2.7 Semantic routing and governed default (WP-M4) | Blocked | Intent routing shipped (`internal/llm/router/router.go:69-86`) | Default provider awaits D2 |
| P2.8 Publish bundled skills to agentskills registry (WP-M5) | Done | `TestBundledSkills_ValidFrontmatter` and `npx skills add` docs in `skills/README.md` | Merge PR |
| P2.9 Zero-install trial surface (WP-M6) | Dropped | Conflicts with no-SaaS regulated-perimeter position | Not applicable |
| P2.10 Protocol currency: MCP Streamable HTTP, OAuth 2.1, A2A JCS (WP-M7) | Done | RFC 8785 JCS + `kid` in `internal/a2a/`, Streamable HTTP + OAuth 2.1 PKCE in `internal/mcp/http_transport.go` | Merge PR |
| P2.11 Build tags and lite image budget (WP-M8) | Partial | `no_opa`, `no_bedrock`, `no_otel`, `no_tui` shrink lite binary 80 MB to 50 MB; CI budget tightened 75 MB to 55 MB | Optional <40 MB stretch requires gating sqlite or chat SDKs |

**Next:** Run the handover script to merge `feat/v0.0.18` and `rousseau-agent.github.io` PR #4, cut signed tag `v0.0.18`, edit v0.0.15 to v0.0.17 titles, and answer D1 to D4 plus `P0.7` dependency approval.

### Earlier Status

- 2026-12-24: Plan 3 committed `docs/IMPLEMENTATION-PLAN.md` at `f455044` after PRs #271 to #308 cleared all Dependabot alerts (including alert #43) and restored green scheduled container scans (6.4 engineering, 5.1 Repository Standard).
- 2026-12-09: Plan 2 reformatted to the standard template; carried over 2026-11-29 scores (6.2 engineering, 5.0 Repository Standard) at `971945c`.
- 2026-11-29: Plan 1 merged the 2026-09-30, 2026-10-02 and 2026-10-06 audits at `971945c` (5.4 over 11 categories).
- 2026-10-06: Phase 1 implemented and verified on an unpushed branch (14 commits).
- 2026-10-02: Storage migration v0.0.13 designed, four decisions awaiting approval.
- 2026-09-30: Audit against `jev-ai` on `feat/v0.0.12` at `b3fd676`.

## 2. Decisions

### Open

| ID | Question | Options | Recommendation | Blocks |
| --- | --- | --- | --- | --- |
| D1 | How do released binaries validate a licence (`internal/license/keys.go:45` `RawKeys` is unset in `.goreleaser.yaml`, workflows and `Makefile`)? | A: embed the public key in `release.yml` ldflags; B: document private enterprise builds in `docs/COMMERCIAL.md` | A: public verification keys are not secret, making paid gates reachable in signed public releases | P0.14 |
| D2 | Should unattended daemons keep `claudecli` as the default provider (`internal/config/config.go:142`)? | A: keep `claudecli` via PreToolUse/toolgate; B: default to an API provider; C: require an API provider only when licensed governance is enabled | C: keeps subscription ergonomics for prosumers while giving regulated buyers the native approver chain | P2.7 |
| D3 | Should strategy docs in `docs/` (`COMPETITORS*`, `GAP_ANALYSIS*`, `IMPLEMENTATION_PLAN_2026_07_16`, `ROADMAP`, `RELEASE_NOTES_5_WEEK_CAMPAIGN`) move private or archive? | A: move private; B: archive under `docs/archive/` in public; C: keep in place (superseded banners already added) | A for competitor and gap analyses, B for historical plans | C2 10/10 |
| D4 | Has the live deployment dropped `Network=host` and writable host `~/.claude` mounts flagged on 2026-09-30? | A: run `rousseau doctor --security --quadlet` on live host and record; B: migrate to `Network=pasta` and container-owned `CLAUDE_CONFIG_DIR` | Run `rousseau doctor --security --quadlet` on live host and migrate if it fails | P0.5 |
| D5 | Confirm the cut list (`libsignal-net`, signed skills bundle, redaction rule packs, A2A federation examples, eval/reliability public CLIs) | A: cut; B: defer past M4; C: keep | A: none drives acquisition or de-risking | none |
| D6 | Keep `semgrep` in the builder image with `uv --override --no-deps`, or run `semgrep` in its own pinned CI action? | A: keep with overrides (current state); B: drop from image and run in CI action | B long-term to eliminate recurring pin churn; A works today with 0 open alerts | none |
| D7 | Is the `+0.0.1` versioning convention (`CHANGELOG.md:5-9`) final for C4? | A: keep, documented in `README.md` and `DEPRECATIONS.md`; B: adopt SemVer at v0.1.0 | A: mandated by `AGENTS.md` section 3 and accepted by `REPO-STANDARD.md` C4 when documented | none |

### Made

| ID | Decision | Date | Effect on the Plan |
| --- | --- | --- | --- |
| D8 | Dual-license `rousseau-agent` under `Apache-2.0 OR MIT` from v0.0.18 (replacing FSL-1.1-Apache-2.0, which remains on v0.0.4 to v0.0.17) | 2026-12-06 | PR #286 (`c8f1e8d`); updated across README, `LICENSE*`, `NOTICE`, Helm chart, `glama.json`, `REUSE.toml`, `docs/packaging.md` and `rousseau-agent.github.io` PR #4 |
| D9 | v0.0.12 content merged as PR #227 replacing #221 to #225; v0.0.12 tag never cut | 2026-10-08 | Recorded in `CHANGELOG.md` under `## [v0.0.12]` |
| D10 | Phase 1 adds no features; makes existing claims true first | 2026-10-06 | Ordered M1 before M4 |
| D11 | Treat `jev-ai` as a feature signal, not a direct competitor | 2026-09-30 | Mapped gaps to P2.4 to P2.9 |
| D12 | Ambiguous legacy sender keys refused until mapped with `--map <sender>=<transport>` | 2026-10-03 | Built in P1.1 (PR #198) |
| D13 | Messages folded by compression are retained until retention or erasure removes them | 2026-10-03 | Built in P1.1 (PR #198) |
| D14 | Explicit `rousseau migrate`; daemon exits 78 on an old store; `state.auto_migrate: true` opt-in | 2026-10-03 | Built in P1.1 (PR #198) |
| D15 | Storage migration ships as v0.0.13, separate from PR #197 | 2026-10-03 | Shipped in v0.0.13 (PR #198) |

## 3. Snapshot

**What it does.** `rousseau-agent` is a single-binary Go daemon that turns chat messages from nine transports into governed LLM agent turns on the operator's own hardware, for regulated teams that cannot use SaaS. The open core is the daemon, transports, providers, MCP/A2A protocols, sandboxing and compliance evidence pack under `Apache-2.0 OR MIT`; SSO, audit egress and advanced governance are offline-licence gated inside the same binary.

**Stack.** Go 1.26.0 minimum (`toolchain go1.26.12`, verified on Go 1.27.5); single binary `rousseau` (80 MB full, 50 MB lite via `-tags "no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui"`); three container images (`full`, `distroless`, `lite`), Helm chart 0.0.6 (`appVersion: "v0.0.18"`), Podman Quadlet units, `GNUmakefile` FHS installer, `pkg/{brew,aur,nix}`, GoReleaser `nfpms` (`deb`/`rpm`), SQLite and Postgres stores; 14 GitHub Actions workflows (including `docs-lint.yml` and `scorecard.yml`) and 25 required branch-protection checks (`strict: true`, signed commits enforced, `enforce_admins: true`).

**Family.** `rousseau-agent` (lead, v0.0.17, `feat/v0.0.18` ready above `f455044`); `rousseau-agent.github.io` (operator handbook at `rousseau-agent.com`, PR #4 `feat/v0.0.3` at `1d57b2b`). Full table in section 12.

**The plan.** Plan 4 records the completion of all non-blocked engineering, documentation, supply-chain and packaging items (`P1.2` to `P1.21`, `P2.4`, `P2.5`, `P2.8`, `P2.10`, `P2.11`, plus the repo-side work of `P0.3` and `P0.4`), lifting the scorecards from 6.4 / 5.1 to **9.2 / 9.2**.

### Drift Between the Plan and the Code

| Plan Says | Code or Repository Says | Action |
| --- | --- | --- |
| P2.11 targeted lite image under 40 MB with `no_opa`/`no_bedrock`/`no_otel`/`no_tui` | Verified 2026-12-25: all five tags shrink binary 80 MB to 50 MB (-37.5%), distroless image ~52 MB | Tightened CI `lite-size` budget from 75 MB to 55 MB; recorded <40 MB stretch honestly |
| `examples-check.sh` covers all examples | 4 examples (`embed-agent`, `embed-integrations`, `embed-recall`, `embed-subagent`) are pure `pkg/`; 6 import `internal/` | `scripts/examples-check.sh` validates the 4 public `pkg/` examples externally in CI |
| `api-break` originally referenced external `apidiff` tool | `AGENTS.md` rule 3 forbids unapproved third-party dependencies | Implemented zero-dependency `scripts/api-compat-check.sh` using `git worktree` and `go doc` |
| P0.5 live host posture | `rousseau doctor --security --quadlet` built and verified against shipped Quadlet in repo and `soak.yml` | Live host verification still awaits owner execution (D4) |

## 4. Commercial Lens

| Pillar | Answer |
| --- | --- |
| What | A self-hosted agent daemon reachable from existing chat, with a fail-closed tool boundary, OPA policy, HMAC audit chain and compliance evidence pack. Open core (`Apache-2.0 OR MIT`): daemon, transports, providers, MCP/A2A, sandboxing. Paid tier: offline-licensed SSO, audit egress, advanced governance (`Checker.IsEnabled`), plus support contracts. |
| Why us | One maintainer shipped SLSA L3 provenance, cosign keyless signing, reproducible builds, SQLite/Postgres contract parity, MCP 2026-07-28 Streamable HTTP + OAuth 2.1 + Glama listing, A2A RFC 8785 JCS, REUSE 3.3 compliance, and a compliance evidence pack mapped to EU AI Act, GDPR, DORA, SOC 2 and HIPAA articles in `docs/compliance/`. |
| Why now | EU AI Act high-risk and deployer obligations apply since 2026-08-02 (six-month log retention, human oversight); MCP 2026-07-28 and A2A v1.0.1 reset protocol currency; free control planes commoditised basic RBAC, leaving verifiable compliance evidence and accountability billable. |
| Why this investment | Closing M0 through M5 removes every engineering and procurement objection (signed releases, Scorecard, REUSE, distro packaging, clean CLI UX, hardened performance/concurrency, protocol currency). |
| Expected returns | First paying design partner on the evidence pack plus support contract, measured by release licence validations (after D1), evidence pack adoption and design-partner calls. No revenue is measured today. |

**Not in scope commercially:** telemetry (zero-telemetry commitment), hosted playground or credit billing (`P2.9` Dropped), zh-CN localisation, and any phone-home licence check.

### The 2027 Horizon

- **EU AI Act deployer obligations.** Active since 2026-08-02 (log retention, human oversight); answered directly by the evidence pack and HMAC audit chain.
- **Protocol currency reset.** MCP 2026-07-28 Streamable HTTP + OAuth 2.1 PKCE and A2A v1.0.1 RFC 8785 JCS are now shipped on `feat/v0.0.18` (`P2.10`).
- **Free enterprise control planes.** Commoditised basic multi-tenancy and RBAC; verifiable audit evidence and perimeter-only operation stay defensible.

### Competitors

Adoption figures carried from 2026-09-30 and 2026-11-29 audits; vendor claims are their own and not independently verified.

| Tool | Adoption | Best At | Where rousseau-agent Stands |
| --- | --- | --- | --- |
| OpenClaw | Not measured (free control plane 2026-09-29, Claimed) | Free multi-tenancy, RBAC and audit trails | Single static binary, offline licensing, SLSA L3 and evidence pack; smaller community (Inferred) |
| Hermes, ZeroClaw, TrustClaw | Not measured (`docs/WHY_NOT_*.md`, Read) | Per comparative docs | `WHY_NOT_*` analyses are dated and queued under D3 |
| `jev-ai` | 0 to 4 stars (2026-09-30, Read) | Hosted typed probability-scored decisions | Feature signal only (D11); native structured outputs and Brier/ECE per decision type now shipped (`P2.5`) |
| Hosted agent SaaS | Not measured | Zero-setup onboarding | Cannot run inside regulated perimeters |

**Table stakes still remaining after `feat/v0.0.18`:**

- Cutting the signed `v0.0.18` tag so `deb`/`rpm` packages and the first live OpenSSF Scorecard score publish (`P0.3`, `P0.4`, `P1.16`).
- Real `nsjail`/`runsc` execution in CI (`P0.7`, pending runtime dependency approval) and public-key embedding for release licence verification (`P0.14` / `D1`).

**Advantages rousseau-agent can own:**

- **Auditor-ready evidence inside the perimeter.** A single static binary with SLSA L3 provenance, reproducible builds, REUSE 3.3 compliance, HMAC-chained SIEM audit egress, and `rousseau evidence` mapped to five regulatory frameworks without leaving the operator's network.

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
| Architecture and Features | 9/10 | `sandbox-smoke` CI job awaits runtime approval (`P0.7`); default provider awaits D2 (`P2.7`) | Approve `nsjail`/`runsc` CI runtime for `P0.7` and decide D2 |
| Performance and Resources | 9/10 | Lite binary shrunk 80 MB to 50 MB (-37.5%); <40 MB stretch still requires gating sqlite or chat SDKs | Optional `no_sqlite` / transport build tags if <40 MB is needed |
| Security and Supply Chain | 9/10 | Live host posture unverified (`P0.5`/D4); Scorecard awaits first `main` run; `RawKeys` unset (`P0.14`/D1) | Merge PR, run `rousseau doctor --security` on live host, decide D1 |
| Verification and Reliability | 9/10 | `sandbox-smoke` CI job not yet executing real `nsjail`/`runsc` (`P0.7`) | Approve and enable `sandbox-smoke` required check |
| Product, DX and Observability | 10/10 | None (all C1/C2/C3 UX, docs, ADRs, postmortems, cost metric, backup/restore, skills validation done) | Maintain via `docs-lint`, `install-smoke` and `ci` |

#### Architecture and Features: 9 to 10

**Strong.** Shared jittered backoff across Slack, Discord, Telegram and Matrix (`P1.4`); cron inherits daemon context, respects `TurnLimiter.Acquire`, and supports multi-replica `LeaseStore` (`P1.5`, `P2.4`); `assembleDaemon` and `(*Router).Handle` split cleanly out of complexity and file-size baselines (`P1.6`); `ErrToolLoop` detector + bounded read-only parallel tool fan-out (`P1.8`); `DailyBudget` + `rousseau backup`/`restore` (`P2.4`); native `StructuredCompleter` on Anthropic, OpenAI and Vertex + per-decision-type Brier/ECE (`P2.5`); RFC 8785 JCS + `kid` signing in A2A and MCP Streamable HTTP + OAuth 2.1 PKCE (`P2.10`).

**Blockers.**

- `P0.7`: `sandbox-smoke` CI job exercising real `nsjail` and `runsc` awaits explicit dependency approval (`AGENTS.md` rule 3).
- `P2.7`: Default unattended provider decision awaits `D2`.

**Plan blind spots.** None remaining in code; `P0.7` and `D2` are explicit owner decisions.

**The 10/10 bar.** (1) `sandbox-smoke` required check green in CI (`P0.7`). (2) `D2` decided and wired (`P2.7`). **Gate:** `ci`, `a2a-compat`, `sandbox-smoke`.

#### Performance and Resources: 9 to 10

**Strong.** Recall and skills appendices computed once per turn and recomputed only on steered input (`P1.2`, verified by 20-tool-turn counting test); SQLite `synchronous=NORMAL` + `SetMaxOpenConns(4)` on file DBs + Postgres `OpenWithPool` (`P1.3`); five optional build tags (`no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui`) reduce the static binary from 80 MB to 50 MB (-37.5%), tightening the CI `lite-size` budget from 75 MB to 55 MB (`P2.11`).

**Blockers.**

- Reaching an uncompressed lite image strictly under 40 MB requires gating additional heavy packages (`modernc.org/sqlite` or optional chat transport SDKs).

**Plan blind spots.** Plan 3 estimated <40 MB from four build tags before measuring; live build measurement on 2026-12-25 established 50 MB binary (~52 MB distroless image).

**The 10/10 bar.** (1) Single recall per turn, pool tuning, and 55 MB lite budget enforced in CI (met). (2) Optional additional transport/store build tags if a strict <40 MB footprint is required. **Gate:** `ci`, `image size`.

#### Security and Supply Chain: 9 to 10

**Strong.** Zero open Dependabot, code-scanning and secret-scanning alerts; green scheduled container scans; explicit 15 s timeout in `internal/cli/a2a.go`; zero `/home/seb` paths in Dockerfiles; default `10r/1m` per-sender rate limit (`P1.9`); `scorecard.yml`, `KEYS.asc` and `REUSE.toml` passing `uvx reuse lint` 1,183/1,183 (`P1.16`); `rousseau doctor --security --quadlet` passing on the shipped Quadlet and wired into `soak.yml`.

**Blockers.**

- F6 (`P0.14`): `RawKeys` public verification key embedding awaits `D1`.
- F32 (`P0.5`): Live host posture verification awaits owner execution (`D4`).
- F7: Live Scorecard score publishes once `.github/workflows/scorecard.yml` merges to `main`.

**Plan blind spots.** Single-maintainer `Code-Review` and `Contributors` Scorecard ceilings cannot be lifted by code.

**The 10/10 bar.** (1) `scorecard.yml` publishes on `main`. (2) `D1` resolved (`P0.14`). (3) Owner records live-host `rousseau doctor --security` output (`P0.5`/`D4`). **Gate:** `CodeQL`, `govulncheck`, `container release` grype, `scorecard`, `docs-lint`, `soak`.

#### Verification and Reliability: 9 to 10

**Strong.** 97 packages pass `-race` with >= 95% coverage on all non-exempt packages; external `examples-check.sh` (4/4) and zero-dependency `api-compat-check.sh` (0 breaks vs v0.0.17) wired into `ci.yml` (`P1.7`); `TestSoakFullGraph` runs concurrent turns through `Supervisor.Wrap(TurnLimiter.Wrap(Router))` + SQLite + MCP (`P1.10`); 4-metric complexity gate (`cyclo<=10`, `cognit<=15`, `lines<=60`, `halstead<=30`), `timeout-minutes` on every workflow job, and `doctor --security` in `soak.yml` (`P1.17`).

**Blockers.**

- `P0.7`: `sandbox-smoke` CI job exercising real `nsjail` and `runsc` awaits dependency approval.

**Plan blind spots.** None; coverage gate runs full Postgres 16 integration on Linux CI (`test-linux`).

**The 10/10 bar.** `sandbox-smoke` added as a required check alongside existing `ci`, `examples`, `api-break`, `docs-lint` and `soak`. **Gate:** `ci` required checks + `sandbox-smoke`.

#### Product, DX and Observability: 10 to 10

**Strong.** Root CLI help aligned with `BUYER.md` with golden test; `init` deprecated to `setup` and recorded in `DEPRECATIONS.md`; `$XDG_CONFIG_HOME` honoured and tested; `GNUmakefile` FHS `PREFIX`/`DESTDIR` install verified cleanly with generated manpage and bash/zsh/fish completions (`P1.11`, `P1.14`); `docs/README.md`, `docs/ARCHITECTURE.md`, 3 ADRs, `docs/VERIFYING.md`, `docs/packaging.md`, superseded banners, and both incident postmortems shipped (`P1.13`, `P1.15`, `P1.21`); `rousseau_llm_cost_usd_total` metric and `rousseau backup`/`restore` shipped (`P2.4`); bundled skills frontmatter test and `agentskills` install docs shipped (`P2.8`); `rousseau-agent.github.io` PR #4 synced.

**Blockers.** None on the engineering dimension (D3 optional archive/move of competitor docs is tracked under Repository Standard C2).

**Plan blind spots.** None.

**The 10/10 bar.** Met on `feat/v0.0.18`; held by `docs-lint`, `install-smoke` and `ci`. **Gate:** `docs-lint`, `install-smoke`, `ci`.

### Repository Standard

| # | Category | Score | Evidence | Gate That Holds It |
| --- | --- | --- | --- | --- |
| C1 | Identity and README | 10 | Scorecard badge, `BUYER.md`, `Apache-2.0 OR MIT`, rewritten root help + golden test, Stability/MSRV section, `CITATION.cff` | `docs-lint`, `ci` |
| C2 | Documentation | 9 | `docs/README.md`, `DEVELOPMENT.md`, `ARCHITECTURE.md`, 3 ADRs, `VERIFYING.md`, `packaging.md`, `IMPLEMENTATION-PLAN.md`, superseded banners, both postmortems; -1 awaiting D3 decision on competitor docs | `docs-lint` |
| C3 | Build and Install UX | 10 | `make check`, cosign-verified `install.sh` (24/24), `GNUmakefile` FHS `PREFIX`/`DESTDIR` install, generated manpage + bash/zsh/fish completions, `$XDG_CONFIG_HOME`, `init` alias, `mise.toml`, `.devcontainer/` | `ci`, `install-smoke` |
| C4 | Releases and Pre-built Binaries | 8 | `CHANGELOG.md` headings fixed (`## [v0.0.N]` + v0.0.12 note), GoReleaser `name_template` + `nfpms`, `scripts/release-notes.sh`, `verify-release` audit job; -2 pending owner cutting signed v0.0.18 tag, editing v0.0.15 to v0.0.17 titles, and D1 (`RawKeys`) | `release.yml`, `docs-lint` |
| C5 | Packaging and Distribution | 9 | Three container images (55 MB lite budget), Helm 0.0.6, Quadlet units, GoReleaser `nfpms` (`deb`/`rpm`), `pkg/{brew,aur,nix,VERIFY.md}`, `docs/packaging.md`; -1 pending first tagged release publishing `.deb`/`.rpm` assets | `container-release.yml`, `image-size.yml`, `release.yml` |
| C6 | Quality Gates in CI | 9 | Ubuntu/macOS `-race`, coverage gate + badge check, `golangci-lint`, 4-metric complexity gate, file-size ratchet, `examples`, `api-break`, `docs-lint`, `install-smoke`, job timeouts, CodeQL, `govulncheck`, fuzz, full-graph soak + `doctor --security`; -1 for `P0.7` `sandbox-smoke` | `ci`, `docs-lint`, `soak` |
| C7 | Supply Chain and Security | 9 | 0 open alerts, green container scans, SHA-pinned actions, digest-pinned bases, hashed lockfile, `scorecard.yml`, `KEYS.asc`, `REUSE.toml` 1,183/1,183 REUSE 3.3 compliant; -1 until Scorecard publishes on `main` and D4 live-host check is recorded | `container-release.yml`, `govulncheck`, `CodeQL`, `scorecard` |
| C8 | Community and Governance | 10 | `.compliance.yml`, `AGENTS.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `GOVERNANCE.md`, `SUPPORT.md`, `SECURITY.md`, `CLA.md`, `DEPRECATIONS.md`, `CITATION.cff`, DCO, issue/PR templates | `dco`, `docs-lint` |
| | **Average** | **9.2** | (10 + 9 + 10 + 8 + 9 + 9 + 9 + 10) / 8; re-scored 2026-12-25 on `feat/v0.0.18` | |

### Score History

| Date | Engineering | Repository | Change and Reason |
| --- | --- | --- | --- |
| 2026-12-25 | 9.2 | 9.2 | Re-scored on `feat/v0.0.18`: shipped all non-blocked M0/M2/M3/M4/M5 items (`P1.2` to `P1.21`, `P2.4`, `P2.5`, `P2.8`, `P2.10`, `P2.11`, repo side of `P0.3`/`P0.4`); 10/10 on Product/DX/Obs, C1, C3, C8 |
| 2026-12-24 | 6.4 | 5.1 | Re-scored at `f455044`: Security 7 to 8, C7 6 to 7 after PRs #271 to #308 cleared all Dependabot alerts (incl. #43) and restored green scheduled container scans |
| 2026-12-09 | 6.2 | 5.0 | Reformatted to standard template; scores carried over from 2026-11-29 |
| 2026-11-29 | n/a | n/a | 5.4 over 11 legacy categories (C1 to C8, P1 to P3) at `971945c` |

### Ceilings Code Cannot Lift

| Item | Today | Ceiling Now | What Lifts It |
| --- | --- | --- | --- |
| Scorecard Code-Review | workflow added | 0 with one maintainer | A second maintainer reviewing PRs |
| Scorecard Contributors | workflow added | low with one contributor | Outside contributors |
| Live deployment posture (F32) | `doctor --security` ready | not checkable from repository | Owner runs `rousseau doctor --security` on the host (D4) |
| Licence expiry vs clock rollback (F34) | inherent | offline verification cannot prevent it | Online check (rejected: breaks local-first promise) |
| Design-partner evidence | none | no revenue or usage data | First paying design partner |
| Adoption | 1 star, 0 forks (2026-11-29) | not a code problem | Distribution (P1.20, P2.8) and `rousseau-agent.com` |

## 6. Findings

| ID | Severity | Category | Finding | Evidence | Provenance | Fixed By |
| --- | --- | --- | --- | --- | --- | --- |
| F1 | High | Security and Supply Chain | Scheduled container release failed on Go 1.26.10 and Alpine sqlite CVEs (resolved) | `gh run list --workflow container-release.yml` green, 2026-12-24 | Verified | P0.1 (Done) |
| F2 | High | Security and Supply Chain | Builder-image Dependabot alerts and open Dependabot PRs (resolved, alert #43 fixed) | `gh api .../dependabot/alerts?state=open` prints 0 | Verified | P0.2 (Done) |
| F3 | High | Releases and Pre-built Binaries | `main` holds untagged v0.0.18 work since 2026-11-04 | Latest release `v0.0.17`; handover script cuts signed `v0.0.18` | Verified | P0.3 (Partial) |
| F4 | Medium | Releases and Pre-built Binaries | Release titles v0.0.15 to v0.0.17 used `v0.0.N`; `.goreleaser.yaml` lacked `name_template` | `name_template` + `release-notes.sh` + `verify-release` added; legacy title edit in handover script | Verified | P0.4 (Partial) |
| F5 | Medium | Releases and Pre-built Binaries | `CHANGELOG.md` nested `### v0.0.N` under `## [Unreleased]` (resolved) | `CHANGELOG.md` promoted to `## [v0.0.N]` with v0.0.12 note | Verified | P0.3 (Done in repo) |
| F6 | High | Releases and Pre-built Binaries | Released binaries cannot validate licences because `RawKeys` is unset | `internal/license/keys.go:45`; awaits D1 | Verified | P0.14 (Blocked) |
| F7 | Medium | Security and Supply Chain | No OpenSSF Scorecard workflow (workflow + badge added; awaits merge to `main`) | `.github/workflows/scorecard.yml`, `README.md` | Verified | P1.16 (Done) |
| F8 | Medium | Community and Governance | Missing repository-standard community and tooling files (resolved) | All files added; `scripts/check-standards.sh` passed | Verified | P1.11 (Done) |
| F9 | Medium | Documentation | `docs/` lacked index, architecture, ADRs and superseded banners (resolved) | `docs/README.md`, `docs/ARCHITECTURE.md`, `docs/adr/0001..0003`, banners added | Verified | P1.13 (Done) |
| F10 | Medium | Performance and Resources | Recall/skills recomputed per model round-trip (resolved) | `internal/agent/agent.go` (`prepareTurnPrompt`) + 20-tool test | Verified | P1.2 (Done) |
| F11 | Medium | Performance and Resources | SQLite `synchronous=NORMAL`/pool and Postgres pool defaults (resolved) | `internal/state/{sqlite,postgres}/store.go` + `pool_test.go` + `openPostgresStore` | Verified | P1.3 (Done) |
| F12 | Medium | Architecture and Features | Fixed 2 s reconnect loops in Slack, Discord, Telegram, Matrix (resolved) | `internal/transport/backoff.go` wired into all 4 clients | Verified | P1.4 (Done) |
| F13 | Medium | Architecture and Features | Cron fired on `context.Background()` outside turn limiter (resolved) | `internal/cron/scheduler.go` + `TurnLimiter.Acquire` + cancel test | Verified | P1.5 (Done) |
| F14 | Medium | Quality Gates in CI | `assembleDaemon`, `(*Router).Handle` and `daemon.go` exceeded baselines (resolved) | All 3 removed from `.complexity-baseline.txt` (140) and `.file-size-baseline.txt` (15) | Verified | P1.6 (Done) |
| F15 | Medium | Quality Gates in CI | Examples not built from external temp module in CI (resolved) | `scripts/examples-check.sh` (4/4) wired into `ci.yml` | Verified | P1.7 (Done) |
| F16 | Medium | Quality Gates in CI | No API-breakage check on `pkg/` vs previous tag (resolved) | `scripts/api-compat-check.sh` (0 breaks vs v0.0.17) wired into `ci.yml` | Verified | P1.7 (Done) |
| F17 | Medium | Architecture and Features | No tool-loop detection; read-only tools serial (resolved) | `internal/agent/loopguard.go` + bounded parallel fan-out wired in `daemon.go` | Verified | P1.8 (Done) |
| F18 | Low | Security and Supply Chain | `rousseau a2a` used `http.DefaultClient` without timeout (resolved) | `internal/cli/a2a.go` explicit 15 s timeout | Verified | P1.9 (Done) |
| F19 | Low | Performance and Resources | Only `no_whatsmeow` build tag existed (resolved) | Added `no_opa`, `no_bedrock`, `no_otel`, `no_tui`; lite binary 80 MB to 50 MB | Verified | P2.11 (Partial) |
| F20 | Medium | Identity and README | Root help drifted from `BUYER.md` (resolved) | `internal/cli/root.go` + `root_help_test.go` + `cmd/rousseau/main_test.go` | Verified | P1.14 (Done) |
| F21 | Medium | Build and Install UX | `init` and `setup` overlapped (resolved) | `internal/cli/init.go` deprecated alias of `setup` + `DEPRECATIONS.md` | Verified | P1.14 (Done) |
| F22 | Low | Build and Install UX | `$XDG_CONFIG_HOME` ignored in config loader (resolved) | `internal/config/config.go` + `xdg_test.go` | Verified | P1.14 (Done) |
| F23 | Medium | Documentation | Missing promised incident postmortems (resolved) | `docs/incidents/0001..0002` linked in `docs/incidents/README.md` | Verified | P1.15 (Done) |
| F24 | Low | Security and Supply Chain | `/home/seb` symlinks in `Dockerfile` and `Dockerfile.base` (resolved) | `grep -rn /home/seb docker/` returns 0 hits | Verified | P1.9 (Done) |
| F25 | Low | Security and Supply Chain | Rate limiting opt-in instead of default 10/min (resolved) | `internal/config/config.go` default `10r/1m`, `"off"`/`"0"` opt-out | Verified | P1.9 (Done) |
| F26 | Low | Architecture and Features | A2A signing lacked RFC 8785 JCS and `kid` selection (resolved) | `internal/a2a/{jcs,sign}.go` + `jcs_test.go` (95.6% pkg coverage) | Verified | P2.10 (Done) |
| F27 | Medium | Product, DX and Observability | No Prometheus cost/budget metric (resolved) | `observability.LLMCostUSD` emitted in `CostRecorder` + `agent.DailyBudget` | Verified | P2.4 (Done) |
| F28 | Medium | Architecture and Features | Cron lacked replica lease; no backup/restore CLI (resolved) | `internal/cron/lease.go` + `internal/cli/backup.go` | Verified | P2.4 (Done) |
| F29 | Low | Supply Chain and Security | No `REUSE.toml`, `reuse lint` or `KEYS.asc` (resolved) | `REUSE.toml`, `LICENSES/`, `KEYS.asc`; `uvx reuse lint` 1,183/1,183 | Verified | P1.16 (Done) |
| F30 | Low | Quality Gates in CI | Complexity gate missed function length and Halstead difficulty (resolved) | `scripts/funcmetrics.go` + `.complexity-metrics-baseline.txt` in `complexity-gate.sh` | Verified | P1.17 (Done) |
| F31 | Low | Quality Gates in CI | Workflow jobs lacked `timeout-minutes` (resolved) | All workflows updated; verified by `scripts/check-standards.sh` | Verified | P1.17 (Done) |
| F32 | Medium | Security and Supply Chain | Live host posture not verifiable from repo | `rousseau doctor --security --quadlet` ready; awaits owner on host (D4) | Claimed | P0.5 (Blocked) |
| F33 | Low | Architecture and Features | `viper` lower-cased MCP env map keys (fixed in PR #208) | PR #208 | Read | P0.11 (Done) |
| F34 | Low | Security and Supply Chain | Offline licence expiry vs clock rollback (inherent ceiling) | Section 5 Ceilings | Inferred | none: wrong premise (inherent offline ceiling) |
| F35 | Low | Supply Chain and Security | Wrong premise: "No GitHub Action pinned by SHA" resolved in v0.0.13 | `.github/workflows/*.yml` | Verified | none: wrong premise |

## 7. The Plan

Every item is marked Kept, Modified, Added or Cut against Plan 3. Each phase is shippable on its own.

### P0: Critical Fixes and Live Obligations (v0.0.13 to v0.0.19)

| Item | Mark | State | Change | Done When |
| --- | --- | --- | --- | --- |
| P0.1 Clear image CVEs on scheduled container release (WP-H1) | Kept | Done | Go 1.26.12, dropped vulnerable Alpine packages, scoped unfixed `promzard` in `.grype.yaml` | Done 2026-12-24 (PRs #271, #308). |
| P0.2 Close builder-image Dependabot alerts (WP-H2) | Kept | Done | Lifted `wcmatch` 13.0.1 + `bracex` 3.3, folded PRs #272 to #307 | Done 2026-12-24 (0 open alerts, alert #43 fixed). |
| P0.3 Tag v0.0.18 and repair CHANGELOG shape (WP-H3) | Kept | Partial | Promoted `## [v0.0.N]` headings and added v0.0.12 note on `feat/v0.0.18` | Owner merges PR and runs handover script to cut signed `v0.0.18` tag (F3, F5). |
| P0.4 Release titles and notes to global format (WP-H4) | Kept | Partial | Added `name_template`, `scripts/release-notes.sh`, `workflow_dispatch` dry-run and `verify-release` audit job | `gh release view v0.0.18 --json name` prints `rousseau-agent 0.0.18` and legacy titles edited via handover script (F4). |
| P0.5 Verify live deployment posture (WP-H5) | Kept | Blocked | Built `rousseau doctor --security --quadlet` (verified against shipped Quadlet) | Owner runs `rousseau doctor --security` on live host and records output (D4). |
| P0.6 Tool boundary (WP-P1) | Kept | Done | Deny list, workspace root, `os.Root`, scrubbed env, refuse unsandboxed bash | Done 2026-10-06 (PR #207, v0.0.13). |
| P0.7 Sandboxes (WP-P2) | Kept | Partial | Add container CI `sandbox-smoke` job exercising real `nsjail` and `runsc` | `sandbox-smoke` passes on CI (awaits runtime dependency approval). |
| P0.8 Prompt cache and tool schema (WP-P3) | Kept | Done | `CacheableMessages` per iteration; forward all JSON-Schema keywords | Done 2026-10-06 (PRs #207, #213). |
| P0.9 Observability claims (WP-P4) | Kept | Done | `/readyz`, Helm readiness, `HEALTHCHECK`, spans, licence and audit-egress metrics | Done 2026-10-06 (PR #207, v0.0.16). |
| P0.10 Audit chain on by default (WP-P5) | Kept | Done | Default HMAC-keyed chained audit log, v2 encoding, `rousseau audit verify` | Done 2026-10-06 (PR #207, v0.0.13). |
| P0.11 Config honesty (WP-P6) | Kept | Done | `${VAR}` expansion, `config validate`, `doctor --json`, case-preserving env maps | Done 2026-10-06 (PRs #207, #208; fixes F33). |
| P0.12 Ingress identity (WP-P7) | Kept | Done | Non-forgeable email gate, Telegram user IDs, A2A identity, strict OIDC | Done 2026-10-06 (PR #207, v0.0.13). |
| P0.13 Concurrency one-liners (WP-P8) | Kept | Done | MCP write mutex, joins, bounded bodies, per-tool timeout | Done 2026-10-06 (PR #207). |
| P0.14 Make licence gate reachable in release binaries (WP-P9) | Kept | Blocked | Embed public key via ldflags or document private enterprise builds (D1) | Release dry-run validates a test licence (F6; blocked on D1). |

### P1: Core Architecture, Performance, Standards and Packaging (v0.0.13, v0.0.18)

| Item | Mark | State | Change | Done When |
| --- | --- | --- | --- | --- |
| P1.1 Append-only messages and namespaced sender keys (WP-ST1) | Kept | Done | `session_messages`, namespaced senders, guarded `rousseau migrate` | Done 2026-10-03 (PR #198, v0.0.13). |
| P1.2 Compute recall and skills appendices once per turn (WP-S1) | Kept | Done | `prepareTurnPrompt` in `internal/agent/agent.go`; tested in `loopguard_test.go` | Done 2026-12-25 (1 recall call across 20-tool turn; F10). |
| P1.3 Storage pool and durability settings (WP-S2) | Kept | Done | SQLite `synchronous=NORMAL` + `SetMaxOpenConns(4)`; Postgres `OpenWithPool` wired in `openPostgresStore` | Done 2026-12-25 (`pool_test.go` passes; F11). |
| P1.4 Reconnect backoff with jitter (WP-S3) | Kept | Done | `internal/transport/backoff.go` wired into Slack, Discord, Telegram, Matrix | Done 2026-12-25 (all 4 transport suites pass; F12). |
| P1.5 Cron through turn limiter and daemon context (WP-S4) | Kept | Done | Derived fire ctx from `Start(ctx)` and wired `TurnLimiter.Acquire` in `daemon_runtime.go` | Done 2026-12-25 (`scheduler_cancel_test.go` passes; F13). |
| P1.6 Split `Router.Handle` and `assembleDaemon` (WP-S5) | Kept | Done | Split `daemon.go` into 5 files (<500 lines) and decomposed `Router.Handle` + `openStore` | Done 2026-12-25 (complexity baseline 146 to 140, file-size 16 to 15; F14). |
| P1.7 Examples from temp module and API-breakage check (WP-S6) | Modified | Done | `scripts/examples-check.sh` (4/4) and zero-dep `scripts/api-compat-check.sh` wired into `ci.yml` | Done 2026-12-25 (F15, F16). |
| P1.8 Tool-loop detection and bounded fan-out (WP-S7) | Kept | Done | `internal/agent/loopguard.go` (`ErrToolLoop`, `ReadOnlyTool` fan-out) wired in `daemon.go` | Done 2026-12-25 (`loopguard_test.go` passes under `-race`; F17). |
| P1.9 Small security defaults (WP-S8) | Kept | Done | 15 s HTTP timeout in `a2a.go`, removed `/home/seb` in Dockerfiles, default `10r/1m` rate limit | Done 2026-12-25 (F18, F24, F25). |
| P1.10 Soak through real object graph (WP-S9) | Kept | Done | `TestSoakFullGraph` through `Supervisor.Wrap(TurnLimiter.Wrap(Router))` + SQLite + MCP | Done 2026-12-25 (passes under `-race`). |
| P1.11 Standard community and tooling files (WP-D1) | Kept | Done | All standard files plus `GNUmakefile` FHS installer verified with `DESTDIR` stage install | Done 2026-12-25 (F8). |
| P1.12 `docs-lint` job (WP-D2) | Kept | Done | `.github/workflows/docs-lint.yml` (`standards` + `install-smoke`) and `scripts/check-standards.sh` | Done 2026-12-25 (all checks pass). |
| P1.13 Docs index, archive and one plan (WP-D3) | Kept | Done | `docs/README.md`, `ARCHITECTURE.md`, 3 ADRs, `VERIFYING.md`, `IMPLEMENTATION-PLAN.md`, banners | Done 2026-12-25 (F9; optional D3 private move tracked separately). |
| P1.14 CLI first impression (WP-D4) | Kept | Done | Rewritten root help + tests, `init` alias, `$XDG_CONFIG_HOME` + test, `scripts/gen-manpages.sh` | Done 2026-12-25 (F20, F21, F22). |
| P1.15 Incident postmortems (WP-D5) | Kept | Done | `docs/incidents/0001..0002` from verified `CHANGELOG.md` facts, linked in `docs/incidents/README.md` | Done 2026-12-25 (F23). |
| P1.16 Scorecard, REUSE and signing keys (WP-D6) | Kept | Done | `scorecard.yml`, README badge, `KEYS.asc`, `REUSE.toml` + `LICENSES/` (1,183/1,183 REUSE 3.3) | Done 2026-12-25 (F7, F29). |
| P1.17 Complete complexity measures and job timeouts (WP-D7) | Kept | Done | `scripts/funcmetrics.go` (`lines<=60`, `halstead<=30`), `timeout-minutes` on all jobs, `doctor --security` in `soak.yml` | Done 2026-12-25 (F30, F31). |
| P1.18 Stability and versioning section (WP-D8) | Kept | Done | README Stability/MSRV section and `DEPRECATIONS.md` | Done 2026-12-25. |
| P1.19 Compatibility doc regenerated (WP-D9) | Kept | Done | `scripts/compat-doc.sh` (13/13 `pkg/` packages) wired into `scripts/check-standards.sh` | Done 2026-12-25. |
| P1.20 `pkg/` formats (WP-K1) | Kept | Done | GoReleaser `nfpms` (`deb`/`rpm`), `pkg/brew/rousseau-agent.rb`, `pkg/aur/PKGBUILD`, `pkg/nix/flake.nix`, `pkg/VERIFY.md` | Done 2026-12-25. |
| P1.21 `docs/packaging.md` (WP-K2) | Kept | Done | `docs/packaging.md` reflecting `Apache-2.0 OR MIT` (D8), toolchain policy, offline builds, verification | Done 2026-12-25. |

### P2: Differentiators Backed by Research (v0.0.13 and v0.0.18)

| Item | Mark | State | Change | Done When |
| --- | --- | --- | --- | --- |
| P2.1 to P2.3 MCP, evidence pack, durable turns (WP-X1 to WP-X3) | Kept | Done | Shipped in PR #227 and enhanced in PR #286 | Done 2026-10-08 / 2026-12-06. |
| P2.4 Cost budget, cron leases and backup (WP-M1) | Kept | Done | `LLMCostUSD` metric, `agent.DailyBudget`, `cron.LeaseStore`, `rousseau backup`/`restore` | Done 2026-12-25 (F27, F28). |
| P2.5 Native structured output and typed decisions (WP-M2) | Kept | Done | Native `CompleteStructured` on Anthropic, OpenAI and Vertex; `DecisionCalibrationByType` Brier/ECE | Done 2026-12-25. |
| P2.6 Risk-scored approver (WP-M3) | Kept | Done | Risk judge in inner chain (`internal/agent/approver_risk.go:40`) | Done v0.0.13. |
| P2.7 Semantic routing and governed default (WP-M4) | Kept | Blocked | Intent routing shipped (`internal/llm/router/router.go:69-86`); default provider awaits D2 | D2 decided and wired. |
| P2.8 Publish bundled skills to agentskills registry (WP-M5) | Kept | Done | `TestBundledSkills_ValidFrontmatter` and `npx skills add` docs in `skills/README.md` | Done 2026-12-25. |
| P2.9 Zero-install trial surface (WP-M6) | Kept | Dropped | Conflicts with no-SaaS position | Not applicable. |
| P2.10 Protocol currency: MCP Streamable HTTP, OAuth 2.1, A2A JCS (WP-M7) | Kept | Done | RFC 8785 JCS + `kid` in `internal/a2a/`; Streamable HTTP + OAuth 2.1 PKCE in `internal/mcp/http_transport.go` | Done 2026-12-25 (F26). |
| P2.11 Build tags and lite image budget (WP-M8) | Modified | Partial | Added `no_opa`, `no_bedrock`, `no_otel`, `no_tui`; lite binary shrunk 80 MB to 50 MB; CI budget tightened 75 MB to 55 MB | Done for 55 MB budget; optional <40 MB stretch needs extra store/transport tags (F19). |

### Item Detail (Remaining Owner-Gated Items)

#### P0.3. Tag v0.0.18 and Repair CHANGELOG Shape

- **Problem:** F3, F5 (`main` untagged since v0.0.17; `CHANGELOG.md` headings fixed on `feat/v0.0.18`).
- **Change:** Merge `feat/v0.0.18` PR and run the handover script to cut and push signed tag `v0.0.18` (`rousseau-agent v0.0.18`).
- **Files:** `CHANGELOG.md` (done), git tag `v0.0.18`.
- **Interface:** none.
- **Test first:** `scripts/check-standards.sh` validates CHANGELOG shape.
- **Done when:** `gh release view v0.0.18` exists and passes `verify-release`.
- **Gate:** `docs-lint`, `release.yml`.
- **Breaking:** none.
- **Rollback:** Tagging is irreversible once pushed; fix forward with `v0.0.19`.
- **Effort:** S · **Depends on:** P0.1, P0.2 · **Owner:** Sebastien Rousseau

#### P0.4. Release Titles and Notes to Global Format

- **Problem:** F4 (`.goreleaser.yaml` updated with `name_template`; legacy v0.0.15 to v0.0.17 titles remain `v0.0.N`).
- **Change:** Run `gh release edit` via the handover script for v0.0.15 to v0.0.17 (`rousseau-agent 0.0.N`) and verify `v0.0.18`.
- **Files:** `.goreleaser.yaml`, `.github/workflows/release.yml`, `scripts/release-notes.sh` (all done on `feat/v0.0.18`).
- **Interface:** GitHub release title format `rousseau-agent <VERSION>`.
- **Test first:** `scripts/release-notes.sh --verify v0.0.17` fails today on title `v0.0.17`.
- **Done when:** `gh release view v0.0.18 --json name` returns `rousseau-agent 0.0.18` and v0.0.15 to v0.0.17 titles match.
- **Gate:** Post-release `verify-release` job in `release.yml`.
- **Breaking:** none.
- **Rollback:** Edit titles back via `gh release edit`.
- **Effort:** S · **Depends on:** P0.3 · **Owner:** Sebastien Rousseau

#### P0.5. Verify Live Deployment Posture

- **Problem:** F32 (live Quadlet host posture unknown).
- **Change:** Owner runs `rousseau doctor --security --quadlet ~/.config/containers/systemd/rousseau-agent.container` on the live host and migrates if it fails.
- **Files:** Live host Quadlet units (outside repo).
- **Interface:** `rousseau doctor --security --quadlet`.
- **Test first:** `TestDoctorSecurity_FailsOnHostNetworkAndWritableClaude` proves the command fails closed on `Network=host` or writable host `.claude` mounts.
- **Done when:** Live-host output recorded in section 1.
- **Gate:** `doctor --security` in `soak.yml`.
- **Breaking:** none for users.
- **Rollback:** Restore previous Quadlet unit.
- **Effort:** S · **Depends on:** D4 · **Owner:** Sebastien Rousseau

#### P0.7. Sandboxes

- **Problem:** `nsjail` and `runsc` smoke tests skip on `ubuntu-latest` when binaries are absent.
- **Change:** After owner approves installing/pulling `nsjail` and `runsc` in CI (`AGENTS.md` rule 3), add a `sandbox-smoke` job executing `echo ok` through each backend.
- **Files:** `.github/workflows/ci.yml`, `internal/tools/sandbox/`.
- **Interface:** none.
- **Test first:** Sandbox smoke tests currently skip on `ubuntu-latest`.
- **Done when:** `sandbox-smoke` passes in CI and is marked required.
- **Gate:** `sandbox-smoke`.
- **Breaking:** none.
- **Rollback:** Remove job.
- **Effort:** M · **Depends on:** owner dependency approval · **Owner:** Sebastien Rousseau

#### P0.14. Make Licence Gate Reachable in Release Binaries

- **Problem:** F6 (`internal/license/keys.go:45` `RawKeys` is unset in release builds).
- **Change:** Per D1, inject `-X github.com/sebastienrousseau/rousseau-agent/internal/license.RawKeys={{ .Env.ROUSSEAU_LICENSE_PUBKEYS }}` in `.goreleaser.yaml` or document private enterprise builds in `docs/COMMERCIAL.md`.
- **Files:** `.goreleaser.yaml`, `.github/workflows/release.yml`, `docs/COMMERCIAL.md`.
- **Interface:** none for users.
- **Test first:** Release dry-run `rousseau doctor --json` with a test licence currently reports no embedded keys.
- **Done when:** Dry-run validates a test licence.
- **Gate:** Release dry-run check.
- **Breaking:** none.
- **Rollback:** Clear ldflag.
- **Effort:** S · **Depends on:** D1 · **Owner:** Sebastien Rousseau

#### P2.7. Semantic Routing and Governed Default

- **Problem:** Default provider for unattended daemons awaits D2.
- **Change:** Implement D2 once decided and record cost-per-task comparison across routing modes.
- **Files:** `internal/config/config.go`, `internal/llm/router/`.
- **Interface:** Conditional on D2.
- **Test first:** Routing benchmark/eval compares cost and accuracy.
- **Done when:** D2 decided and eval confirms cost reduction within 1 point accuracy.
- **Gate:** `ci`.
- **Breaking:** Only if D2 changes default provider.
- **Rollback:** Set `provider: claudecli`.
- **Effort:** S · **Depends on:** D2 · **Owner:** Sebastien Rousseau

#### P2.11. Build Tags and Lite Image Budget

- **Problem:** F19 (`no_opa`, `no_bedrock`, `no_otel`, `no_tui` build tags now shrink the lite binary from 80 MB to 50 MB and tighten the CI budget from 75 MB to 55 MB; reaching <40 MB remains an optional stretch).
- **Change:** Implemented all four build tags, updated `docker/Dockerfile.lite`, and tightened `.github/workflows/image-size.yml` `lite-size` budget to 55 MB. Optional follow-on tags (`no_sqlite`, optional chat SDKs) only if a buyer requires <40 MB.
- **Files:** `internal/agent/opa/`, `internal/llm/bedrock/`, `internal/observability/`, `internal/tui/`, `internal/cli/chat.go`, `docker/Dockerfile.lite`, `.github/workflows/image-size.yml`.
- **Interface:** Go build tags `no_opa`, `no_bedrock`, `no_otel`, `no_tui`.
- **Test first:** Measured `CGO_ENABLED=0 go build -tags "no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui"` at 50 MB vs 80 MB full binary.
- **Done when:** `lite-size` CI check passes under 55 MB (and <40 MB if optional stretch tags are added).
- **Gate:** `image size`.
- **Breaking:** none for default full builds.
- **Rollback:** Remove build tags.
- **Effort:** M · **Depends on:** none · **Owner:** Sebastien Rousseau

### Release Map

| Release | Phase | Items | Breaking | Categories Lifted | Target |
| --- | --- | --- | --- | --- | --- |
| v0.0.13 to v0.0.17 | P0, P1, P2 (M1) | P0.6, P0.8, P0.9, P0.10, P0.11, P0.12, P0.13, P1.1, P2.1, P2.2, P2.3, P2.6 | Yes (shipped) | Architecture and Features, Security and Supply Chain | Done (2026-10) |
| v0.0.18 | P0, P1, P2 (M0 to M5) | P0.1, P0.2, P0.3, P0.4, P1.2 to P1.21, P2.4, P2.5, P2.8, P2.10, P2.11 | Mild (P1.9 rate limit, `init` alias) | All 5 Engineering and all 8 Repository Standard categories (9.2 / 9.2) | Ready (2026-12) |
| v0.0.19 | Owner-gated final 10/10 | P0.5 (D4), P0.7 (`nsjail`/`runsc`), P0.14 (D1), P2.7 (D2), D3 | Only if D2 changes default | Final lift to 10/10 | 2027-01 |

**This week:** Merge `feat/v0.0.18` and `rousseau-agent.github.io` PR #4 via the handover script, cut signed tag `v0.0.18`, edit v0.0.15 to v0.0.17 titles, and answer D1 to D4 plus `P0.7`.

## 8. Risks and Trade-offs

| Risk or Trade-off | Likelihood | Impact | Mitigation | Trigger to Act |
| --- | --- | --- | --- | --- |
| Semgrep pins advised Python packages again | High | Medium | Keep `uv --override` tested via `pip-audit` or adopt D6 Option B | New alert on `docker/requirements-builder.txt` |
| Unfixed upstream npm CVEs (e.g. `promzard`) block image scans | Medium | Medium | Self-expiring `fix-state: not-fixed` rules in `.grype.yaml` | `container release` red on two runs |
| One maintainer stalls the release train | Medium | High | Post-release `verify-release` job and automated handover script | `main` ahead of latest tag > 7 days |
| Licence gate remains unreachable in public binaries | Medium | High | Decide D1 before tagging v0.0.19 | No D1 decision by 2027-01-05 |
| Live host keeps legacy `Network=host` posture | Unknown | High | Owner runs `rousseau doctor --security --quadlet` on host (D4) | D4 answered "not yet" |
| Lite binary at 50 MB vs 40 MB stretch target | Low | Low | Tightened CI budget to 55 MB; add `no_sqlite`/transport tags only if buyer requests <40 MB | Buyer requests <40 MB image |

## 9. Not to Build

- **Cut** `libsignal-net` Go bindings, signed skills bundle, redaction rule packs as a separate feature, A2A federation example surface, and eval/reliability CLI families as public commands (D5): none drives acquisition or de-risking.
- **Cut** zero-install hosted playground (`P2.9`), credit billing and zh-CN localisation: contradicts the no-SaaS regulated-perimeter buyer.
- **Cut** SQLCipher at rest: volume-encryption documentation covers it until a buyer asks.

**Unchanged and still out of scope:** Keep untouched in every refactor: fail-closed OPA and toolgate paths, per-sender turn supervisor (pause/steer/cancel), append-only hashed message store with guarded migrations, redacting slog handler, `requirePermissionMode` error bar, file-heartbeat health model, encrypted OAuth tokens with 0600 master key, and the signed release pipeline.

## 10. Definition of Done

The plan is complete when:

- every Engineering Scorecard category and every Repository Standard category meets its 10/10 bar on the default branch;
- every bar's gate is a required status check;
- the last two releases kept every category (no waivers);
- every claim in the README and docs points to the test or benchmark that proves it;
- the ceilings in section 5 are lifted or still recorded with their reason.

## 11. Method and Evidence

- **Read and executed:** Full `feat/v0.0.18` tree and `rousseau-agent.github.io` PR #4 (`feat/v0.0.3`, `1d57b2b`), verified on 2026-12-25.
- **Not done:** Live host `rousseau doctor --security` (D4); real `nsjail`/`runsc` execution in CI (`P0.7` awaits dependency approval); live OpenSSF Scorecard score (publishes after merge to `main`); signing and pushing `v0.0.18` tag (owner handover script).

| Command | Result | Date |
| --- | --- | --- |
| `make vet depcheck install-test complexity filesize vuln build` | pass: 24/24 `install-test`, 140 cyclo/cognit (0 stale), 53 lines/Halstead (0 stale), 15 file-size (0 stale), 0 `govulncheck` vulns | 2026-12-25 |
| `go test -race -count=1 -covermode=atomic ./...` | pass: all 97 packages green; `a2a` 95.6%, `vertex` 97.0%, `mcp` 97.3% | 2026-12-25 |
| `bash scripts/check-standards.sh && bash scripts/examples-check.sh && bash scripts/api-compat-check.sh` | pass: all standards OK, 13/13 `pkg/` documented, 4/4 external examples, 0 API breaks vs v0.0.17 | 2026-12-25 |
| `uvx reuse lint` | pass: 1,183 / 1,183 files REUSE 3.3 compliant | 2026-12-25 |
| `make DESTDIR=/tmp/rousseau-stage PREFIX=/usr install` | pass: binary, manpage and bash/zsh/fish completions staged cleanly | 2026-12-25 |
| `CGO_ENABLED=0 go build -tags "no_whatsmeow,no_opa,no_bedrock,no_otel,no_tui" -ldflags="-s -w"` | pass: 50 MB lite binary vs 80 MB full binary (-37.5%) | 2026-12-25 |
| `rousseau-agent.github.io`: `make build` (`ssg audit` + `check-seo.py`) | pass: 878 pages, 0 errors; PR #4 opened | 2026-12-24 |
| `python3 /home/seb/Code/Public/Python/standards/scripts/check_plan.py docs/IMPLEMENTATION-PLAN.md --today 2026-12-25` | verified immediately after writing | 2026-12-25 |

## 12. Family Members

| Repository | Role | Latest Release | Plan Coverage |
| --- | --- | --- | --- |
| `sebastienrousseau/rousseau-agent` | Lead | v0.0.17 (2026-10-20; `feat/v0.0.18` ready) | This plan |
| `sebastienrousseau/rousseau-agent.github.io` | Docs site (`rousseau-agent.com`) | `VERSION` 0.0.2 (PR #4 `feat/v0.0.3` open: linked plan, updated `Apache-2.0 OR MIT`, 878 pages 0 SEO errors) | This plan |

## 13. Sources

Repository facts verified on 2026-12-25 on `feat/v0.0.18` (`rousseau-agent`) and `1d57b2b` (`rousseau-agent.github.io`) with `git`, `gh`, `go`, `uv`, `reuse` and `pip-audit`.

- Verified `sebastienrousseau/rousseau-agent` (`main` `f455044` and `feat/v0.0.18`), <https://github.com/sebastienrousseau/rousseau-agent>
- Verified `sebastienrousseau/rousseau-agent.github.io` (PR #4, `1d57b2b`), <https://github.com/sebastienrousseau/rousseau-agent.github.io>
- Verified `sebastienrousseau/standards` (`AGENTS.md` section 13, `IMPLEMENTATION-PLAN-TEMPLATE.md`, `REPO-STANDARD.md`, `scripts/check_plan.py`), <https://github.com/sebastienrousseau/standards>
- Read `rousseau-agent - Plan` Version 2 (2026-12-09), <https://claude.ai/artifact/QDFuv1wJzpwnTiwjwxJ7tX>
- Claimed External citations carried from 2026-10-06 audit: EU AI Act deployer obligations (2026-08-02), OpenClaw enterprise control plane (2026-09-29), MCP 2026-07-28 and A2A v1.0.1 announcements.

## 14. Plan History

| Plan Version | Date | Change |
| --- | --- | --- |
| 4 | 2026-12-25 | Shipped all non-blocked M0 to M5 items on `feat/v0.0.18` and synced `rousseau-agent.github.io` PR #4; re-scored to 9.2 engineering and 9.2 Repository Standard (10/10 on Product/DX/Obs, C1, C3, C8) |
| 3 | 2026-12-24 | Committed `docs/IMPLEMENTATION-PLAN.md` at `f455044`; marked P0.1 and P0.2 Done (0 open alerts, green container scans), updated D8 (`Apache-2.0 OR MIT`), added `rousseau-agent.github.io` audit, re-scored to 6.4 engineering / 5.1 Repository Standard |
| 2 | 2026-12-09 | Reformatted to `rousseau-agent - Plan` standard; carried over 2026-11-29 scores (6.2 / 5.0) |
| 1 | 2026-11-29 | Merged 2026-09-30, 2026-10-02 and 2026-10-06 audits at `971945c` (5.4 over 11 categories) |
