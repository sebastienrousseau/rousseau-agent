-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau
-- SPDX-License-Identifier: Apache-2.0 OR MIT

/-!
# Pillar 1: Functionalities

Formal models and machine-checked proofs for core `rousseau-agent`
functional contracts:
1. Transport-namespaced sender key isolation (`internal/senderkey`, P1.1)
2. Append-only schema-v2 message store & compression preservation (`internal/state/sqlite`, D13)
3. Typed `Decide` enum membership & confidence bounds (`internal/agent/decide.go`, P2.5)
4. Schema-v2 migration round-trip fidelity (`internal/cli/migrate.go`, P1.1)
-/

namespace RousseauFormal.Functionalities

/-- Canonical transport-namespaced sender key `<transport>:<id>`. -/
structure SenderKey where
  transport : String
  rawId : String
  deriving DecidableEq, Repr

/-- Cross-transport isolation: distinct transports never collide, even
    when raw sender identifiers (e.g. phone numbers or usernames) match. -/
theorem senderKey_cross_transport_isolated
    (t1 t2 id1 id2 : String) (h : t1 ≠ t2) :
    SenderKey.mk t1 id1 ≠ SenderKey.mk t2 id2 := by
  intro heq
  cases heq
  exact h rfl

/-- Injectivity of sender-key construction within a transport. -/
theorem senderKey_injective (k1 k2 : SenderKey)
    (ht : k1.transport = k2.transport) (hi : k1.rawId = k2.rawId) :
    k1 = k2 := by
  cases k1; cases k2
  simp at ht hi
  subst ht; subst hi
  rfl

/-- Append-only schema-v2 session view: `history` is never shortened by
    appending or compressing; `viewHead` tracks the active prompt window. -/
structure SessionStoreV2 (Msg : Type) where
  history : List Msg
  viewHead : Nat
  hValid : viewHead ≤ history.length

/-- Append a single message to the immutable log. -/
def SessionStoreV2.append {Msg : Type} (s : SessionStoreV2 Msg) (m : Msg) : SessionStoreV2 Msg :=
  { history := s.history ++ [m]
    viewHead := s.viewHead
    hValid := Nat.le_trans s.hValid (by simp) }

/-- Compression advances `viewHead` (folding older messages out of the prompt
    window) while preserving every historical message for retention/GDPR audit (D13). -/
def SessionStoreV2.compress {Msg : Type} (s : SessionStoreV2 Msg) (newHead : Nat)
    (hBound : newHead ≤ s.history.length) : SessionStoreV2 Msg :=
  { history := s.history
    viewHead := newHead
    hValid := hBound }

/-- D13 invariant: compression loses zero messages from the append-only store. -/
theorem compress_preserves_all_history {Msg : Type}
    (s : SessionStoreV2 Msg) (newHead : Nat) (h : newHead ≤ s.history.length) :
    (s.compress newHead h).history = s.history := rfl

/-- Append strictly grows the stored log by 1 and preserves all prior messages as a prefix. -/
theorem append_monotonic_length {Msg : Type} (s : SessionStoreV2 Msg) (m : Msg) :
    (s.append m).history.length = s.history.length + 1 := by
  simp [SessionStoreV2.append]

theorem append_preserves_prefix {Msg : Type} (s : SessionStoreV2 Msg) (m : Msg) :
    List.IsPrefix s.history (s.append m).history := by
  exact ⟨[m], rfl⟩

/-- Schema-v1 -> v2 -> v1 (`rousseau migrate --down`) lossless round-trip on messages. -/
def migrateUp {Msg : Type} (v1 : List Msg) : SessionStoreV2 Msg :=
  { history := v1, viewHead := 0, hValid := Nat.zero_le _ }

def migrateDown {Msg : Type} (v2 : SessionStoreV2 Msg) : List Msg :=
  v2.history

theorem migrate_roundtrip {Msg : Type} (v1 : List Msg) :
    migrateDown (migrateUp v1) = v1 := rfl

/-- Validated `Decide` output (confidence scaled to integer basis points `0..10000`
    representing `[0.0, 1.0]`). -/
structure ValidDecision where
  options : List String
  answer : String
  confidenceBps : Nat
  hNonEmpty : options.length ≥ 2
  hMember : answer ∈ options
  hConfBound : confidenceBps ≤ 10000

/-- Every accepted `Decide` verdict has a valid index into `options` and bounded confidence. -/
theorem validDecision_bounded_confidence (d : ValidDecision) :
    0 ≤ d.confidenceBps ∧ d.confidenceBps ≤ 10000 :=
  ⟨Nat.zero_le _, d.hConfBound⟩

/-- Yes/No decision constructor enforces binary enum membership. -/
def mkYesNoDecision (ans : String) (conf : Nat)
    (hAns : ans = "yes" ∨ ans = "no") (hConf : conf ≤ 10000) : ValidDecision :=
  { options := ["yes", "no"]
    answer := ans
    confidenceBps := conf
    hNonEmpty := by decide
    hMember := by
      cases hAns with
      | inl h => subst h; simp
      | inr h => subst h; simp
    hConfBound := hConf }

theorem yesNoDecision_only_yes_or_no (ans : String) (conf : Nat)
    (hAns : ans = "yes" ∨ ans = "no") (hConf : conf ≤ 10000) :
    (mkYesNoDecision ans conf hAns hConf).answer = "yes" ∨
    (mkYesNoDecision ans conf hAns hConf).answer = "no" := hAns

end RousseauFormal.Functionalities
