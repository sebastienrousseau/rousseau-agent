<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# Formal Verification Suite (Lean 4)

Machine-checked specifications and proofs for `rousseau-agent` written in
pure **Lean 4.37.1** (`leanprover/lean4:v4.37.1`) using **zero external
dependencies** (no Mathlib, zero `sorry`, zero `admit`, zero custom
`axiom` declarations).

Every theorem is paired with runtime Go conformance tests in
[`test/conformance/lean_conformance_test.go`](../test/conformance/lean_conformance_test.go)
that verify the production Go packages preserve the exact formally proved
invariants.

## Running Locally

```sh
make verify-lean
```

This checks for forbidden `sorry` / `admit` / `axiom` declarations and
builds the entire proof library with `cd formal && lake build`.

## Verification Pillars (51 Theorems)

| Pillar | Module | Go Packages Covered | Theorems |
| --- | --- | --- | --- |
| **Functionalities** | [`RousseauFormal/Functionalities.lean`](RousseauFormal/Functionalities.lean) | `internal/senderkey`, `internal/state/sqlite`, `internal/agent` | 8 |
| **Speed** | [`RousseauFormal/Speed.lean`](RousseauFormal/Speed.lean) | `internal/agent`, `internal/state/sqlite`, `internal/state/postgres` | 5 |
| **Performance** | [`RousseauFormal/Performance.lean`](RousseauFormal/Performance.lean) | `internal/agent`, `internal/state/postgres`, `docker/` | 6 |
| **Resilience** | [`RousseauFormal/Resilience.lean`](RousseauFormal/Resilience.lean) | `internal/transport`, `internal/resilience` | 8 |
| **Stability** | [`RousseauFormal/Stability.lean`](RousseauFormal/Stability.lean) | `internal/agent`, `internal/transport`, `internal/state/{sqlite,postgres}` | 6 |
| **Security** | [`RousseauFormal/Security.lean`](RousseauFormal/Security.lean) | `internal/agent/{risk,opa,rbac}`, `internal/cost`, `internal/fsguard`, `internal/observability`, `internal/license` | 12 |
| **Efficiency** | [`RousseauFormal/Efficiency.lean`](RousseauFormal/Efficiency.lean) | `internal/ratelimit`, `internal/agent` | 6 |

## Proved Properties by Pillar

### 1. Functionalities (`RousseauFormal/Functionalities.lean`)
- `senderKey_cross_transport_isolated` — distinct transports never collide on sender keys.
- `senderKey_injective` — equal sender keys imply identical transport and raw ID.
- `compress_preserves_all_history` — D13 compression never drops persisted messages.
- `append_monotonic_length` & `append_preserves_prefix` — schema-v2 store is strictly append-only.
- `migrate_roundtrip` — v1 to v2 to v1 migration preserves exact message order and contents.
- `validDecision_bounded_confidence` & `yesNoDecision_only_yes_or_no` — `agent.Decide` output contract.

### 2. Speed (`RousseauFormal/Speed.lean`)
- `single_recall_per_nonempty_turn` & `single_recall_strictly_faster` — O(1) memory recall per turn regardless of tool iterations.
- `wal_v2_strictly_less_than_v1`, `totalWritesV2_linear`, `totalWritesV2_le_totalWritesV1` — O(1) per-turn WAL append vs O(N) legacy rewrite; linear O(T) vs quadratic O(T^2) cumulative I/O.

### 3. Performance (`RousseauFormal/Performance.lean`)
- `parallel_tools_bounded_by_cap` & `parallel_tools_bounded_by_pending` — parallel tool fan-out strictly bounded.
- `normalizePool_invariants` — PostgreSQL pool config guarantees `maxOpen >= 1` and `maxIdle <= maxOpen`.
- `v2_fsyncs_strictly_better` & `cumulative_fsync_savings` — 1 fsync/turn vs 3 legacy fsyncs/turn.
- `build_tags_reduce_size` — `:lite` build tag strictly decreases or preserves binary size.

### 4. Resilience (`RousseauFormal/Resilience.lean`)
- `backoff_monotonic` & `backoff_bounds` — reconnect schedule `[5s, 15s, 30s, 60s]` is monotonic and bounded.
- `jitter_stays_within_bounds` — symmetric +/-25% jitter stays within `[75%, 125%]`.
- `breaker_open_rejects_before_cooldown`, `breaker_trips_at_threshold`, `breaker_halfopen_failure_reopens`, `breaker_success_resets` — circuit breaker safety and liveness.
- `retry_terminates_bounded` — retry loop terminates within `maxAttempts`.

### 5. Stability (`RousseauFormal/Stability.lean`)
- `loopGuard_trips_after_limit` & `loopGuard_allows_within_limit` — agent loop halting guarantee.
- `turnLimiter_preserves_bound` & `turnLimiter_acquire_release_roundtrip` — global turn concurrency cap and leak-free semaphore round-trip.
- `cronLease_mutual_exclusion` & `cronLease_reacquirable_after_expiry` — HA cron single-fire safety and expiry liveness.

### 6. Security (`RousseauFormal/Security.lean`)
- `riskApprove_never_overrides_inner_deny`, `riskApprove_failClosed_on_error`, `chainApprove_deny_absorbs` — fail-closed approver chain dominance.
- `budget_denies_at_or_above_limit` & `budget_resets_at_midnight` — daily USD budget hard cap and UTC day rollover.
- `fsGuard_outside_root_denied` & `fsGuard_deny_monotonic` — workspace root confinement and deny-list monotonicity.
- `auditChain_honest_verifies` & `auditChain_tamper_detected` — HMAC audit chain completeness and tamper-evidence.
- `governance_requires_api_provider_by_default` — D2 governance provider guard.
- `license_failClosed_without_keys`, `license_failClosed_when_expired`, `license_failClosed_bad_sig` — D1 offline Ed25519 licence verification fails closed to OSS.

### 7. Efficiency (`RousseauFormal/Efficiency.lean`)
- `tokenBucket_refill_bounded`, `tokenBucket_empty_rejects`, `tokenBucket_burst_le_tokens`, `tokenBucket_burst_le_cap` — token-bucket rate-limiter conservation and burst ceiling.
- `tool_output_never_exceeds_cap` — `max_tool_output_bytes` hard truncation ceiling.
- `compression_bounds_active_window` — active context window bounded by `keepRecent`.
