-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau
-- SPDX-License-Identifier: Apache-2.0 OR MIT

/-!
# Pillar 2: Speed

Machine-checked algorithmic complexity & latency-bound proofs for
`rousseau-agent`:
1. Single-recall-per-turn invariant (`prepareTurnPrompt`, P1.2): a turn
   with `k` tool-use iterations executes at most 1 recall query (exactly 1
   for `k ≥ 1`), compared to `k` queries in the uncached design.
2. Append-only WAL write complexity (`P1.1`): appending 1 turn to an
   `N`-message session writes `O(1)` messages instead of `O(N+1)`.
-/

namespace RousseauFormal.Speed

/-- Model of `prepareTurnPrompt`: recall executes only on iteration `0`
    (unless steered), reusing the cached prompt on iterations `1..k-1`. -/
def recallCallsForTurn : Nat → Nat
  | 0 => 0
  | _ + 1 => 1

/-- Uncached legacy design queried recall on every model round-trip. -/
def legacyRecallCallsForTurn (iterations : Nat) : Nat := iterations

/-- P1.2 theorem: for any multi-tool turn (`k ≥ 1`, e.g. `k = 20`),
    exactly 1 recall query runs. -/
theorem single_recall_per_nonempty_turn (k : Nat) (hk : k ≥ 1) :
    recallCallsForTurn k = 1 := by
  cases k with
  | zero => cases hk
  | succ _ => rfl

/-- For every turn with `k ≥ 2` tool round-trips, cached recall strictly
    outperforms the legacy per-iteration design. -/
theorem single_recall_strictly_faster (k : Nat) (hk : k ≥ 2) :
    recallCallsForTurn k < legacyRecallCallsForTurn k := by
  cases k with
  | zero => omega
  | succ n =>
    simp [recallCallsForTurn, legacyRecallCallsForTurn]
    omega

/-- WAL write cost in messages for appending 1 message to an `N`-message session:
    v2 writes 1 row; v1 rewrote all `N + 1` messages as a single JSON blob. -/
def walWritesV2 (_existingMsgs : Nat) : Nat := 1
def walWritesV1 (existingMsgs : Nat) : Nat := existingMsgs + 1

/-- For any non-empty session (`N ≥ 1`), v2 append writes strictly fewer
    messages than v1 whole-session rewrite. -/
theorem wal_v2_strictly_less_than_v1 (n : Nat) (hn : n ≥ 1) :
    walWritesV2 n < walWritesV1 n := by
  simp [walWritesV2, walWritesV1]
  omega

/-- Over `T` sequential turns starting from an empty session, v2 writes `T`
    messages total (`O(T)`), whereas v1 writes `T*(T+1)/2` (`O(T²)`). -/
def totalWritesV2 : Nat → Nat
  | 0 => 0
  | t + 1 => totalWritesV2 t + walWritesV2 t

def totalWritesV1 : Nat → Nat
  | 0 => 0
  | t + 1 => totalWritesV1 t + walWritesV1 t

theorem totalWritesV2_linear (t : Nat) : totalWritesV2 t = t := by
  induction t with
  | zero => rfl
  | succ k ih => simp [totalWritesV2, walWritesV2, ih]

theorem totalWritesV2_le_totalWritesV1 (t : Nat) :
    totalWritesV2 t ≤ totalWritesV1 t := by
  induction t with
  | zero => simp [totalWritesV2, totalWritesV1]
  | succ k ih =>
    simp [totalWritesV2, totalWritesV1, walWritesV2, walWritesV1]
    omega

end RousseauFormal.Speed
