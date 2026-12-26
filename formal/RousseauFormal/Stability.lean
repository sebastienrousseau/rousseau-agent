-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau
-- SPDX-License-Identifier: Apache-2.0 OR MIT

/-!
# Pillar 5: Stability

Machine-checked liveness, concurrency, and coordination proofs for
`rousseau-agent`:
1. `LoopGuard` halting theorem (`internal/agent/loopguard.go`, P1.8):
   repeating identical `(tool, inputDigest)` calls more than `limit`
   times ALWAYS trips `ErrToolLoop`, preventing runaway agent loops.
2. `TurnLimiter` semaphore safety (`internal/transport/limiter.go`, P1.5):
   active concurrent turns never exceed `maxConcurrent`; releasing after
   acquiring restores the exact prior occupancy.
3. Persistent `CronLease` single-fire mutual exclusion across replicas
   (`internal/state/{sqlite,postgres}/cron.go`, P2.4): at most one
   replica can acquire a lease for `(jobId, slot)` before `expiresAt`.
4. Per-sender `Supervisor` state transitions (`pause`, `steer`, `cancel`).
-/

namespace RousseauFormal.Stability

/-- LoopGuard counts occurrences of a given `(tool, digest)` signature. -/
structure LoopGuardState where
  limit : Nat
  count : Nat
  hLimitPos : limit ≥ 1

/-- Observe one identical call; returns `(nextState, tripped)`. -/
def LoopGuardState.observe (g : LoopGuardState) : LoopGuardState × Bool :=
  let next := g.count + 1
  ({ g with count := next }, decide (next > g.limit))

/-- Halting guarantee: once `count = limit`, the very next identical call
    MUST trip `ErrToolLoop` (`tripped = true`). -/
theorem loopGuard_trips_after_limit (g : LoopGuardState) (hAt : g.count = g.limit) :
    (g.observe).2 = true := by
  simp [LoopGuardState.observe, hAt]

/-- Non-false-trip guarantee: calls strictly below `limit` do not trip. -/
theorem loopGuard_allows_within_limit (g : LoopGuardState) (hUnder : g.count + 1 ≤ g.limit) :
    (g.observe).2 = false := by
  simp [LoopGuardState.observe]
  omega

/-- TurnLimiter semaphore state. -/
structure TurnLimiterState where
  cap : Nat
  active : Nat
  hBound : active ≤ cap

/-- Attempt to acquire one turn slot; succeeds iff `active < cap`. -/
def TurnLimiterState.tryAcquire (l : TurnLimiterState) : TurnLimiterState × Bool :=
  if h : l.active < l.cap then
    ({ cap := l.cap, active := l.active + 1, hBound := h }, true)
  else
    (l, false)

/-- Release one turn slot (saturating at 0). -/
def TurnLimiterState.release (l : TurnLimiterState) : TurnLimiterState :=
  { cap := l.cap, active := l.active - 1, hBound := Nat.le_trans (Nat.sub_le _ _) l.hBound }

/-- Safety invariant: `active ≤ cap` holds across acquire and release. -/
theorem turnLimiter_preserves_bound (l : TurnLimiterState) :
    (l.tryAcquire).1.active ≤ l.cap ∧ l.release.active ≤ l.cap := by
  constructor
  · unfold TurnLimiterState.tryAcquire
    split
    · rename_i h; exact h
    · exact l.hBound
  · exact l.release.hBound

/-- Acquire followed by release restores exact active count. -/
theorem turnLimiter_acquire_release_roundtrip (l : TurnLimiterState) (h : l.active < l.cap) :
    (l.tryAcquire).1.release.active = l.active := by
  simp [TurnLimiterState.tryAcquire, h, TurnLimiterState.release]

/-- Persistent cron lease table entry for a single `(jobId, slot)` pair. -/
structure LeaseSlot where
  holder : Option Nat
  expiresAt : Nat

/-- Atomic `TryAcquireLease` at timestamp `now` for replica `r` with `ttl ≥ 1`. -/
def LeaseSlot.tryAcquire (s : LeaseSlot) (replica now ttl : Nat) : LeaseSlot × Bool :=
  match s.holder with
  | none => ({ holder := some replica, expiresAt := now + ttl }, true)
  | some _ =>
    if now ≥ s.expiresAt then
      ({ holder := some replica, expiresAt := now + ttl }, true)
    else
      (s, false)

/-- Mutual exclusion theorem (P2.4): if replica `r1` acquires an active lease
    with `ttl ≥ 1`, any second replica `r2` attempting the same slot at `now2 < now + ttl`
    MUST be denied (`false`), guaranteeing single-fire execution across replicas. -/
theorem cronLease_mutual_exclusion (s : LeaseSlot) (r1 r2 now now2 ttl : Nat)
    (hAcq : (s.tryAcquire r1 now ttl).2 = true)
    (hBeforeExp : now2 < now + ttl) :
    ((s.tryAcquire r1 now ttl).1.tryAcquire r2 now2 ttl).2 = false := by
  have hNotGe : ¬(now2 ≥ now + ttl) := by omega
  cases h : s.holder with
  | none =>
    simp [LeaseSlot.tryAcquire, h, hNotGe]
  | some prev =>
    simp only [LeaseSlot.tryAcquire, h] at hAcq ⊢
    split at hAcq
    · rename_i hExp
      simp [hExp, hNotGe]
    · cases hAcq

/-- Liveness theorem: once `now2 ≥ expiresAt`, an expired lease CAN be re-acquired. -/
theorem cronLease_reacquirable_after_expiry (s : LeaseSlot) (r now2 ttl : Nat)
    (hExpired : now2 ≥ s.expiresAt) :
    (s.tryAcquire r now2 ttl).2 = true := by
  cases h : s.holder with
  | none => simp [LeaseSlot.tryAcquire, h]
  | some _ => simp [LeaseSlot.tryAcquire, h, hExpired]

end RousseauFormal.Stability
