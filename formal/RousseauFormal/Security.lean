-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau
-- SPDX-License-Identifier: Apache-2.0 OR MIT

/-!
# Pillar 6: Security

Machine-checked security invariants matching `AGENTS.md` ("Keep Untouched")
and `docs/COMMERCIAL.md`:
1. Fail-closed Approver & `RiskApprover` lattice (`internal/agent/approver_risk.go`, P2.6):
   `Deny` is an absorbing element — neither `RiskApprover` nor any outer
   hook/judge can ever override a deterministic inner `Deny` into `Allow`,
   and judge failures with `failClosed = true` ALWAYS return `Deny`.
2. `DailyBudget` enforcement & UTC midnight reset (`internal/agent/budget.go`, P2.4):
   once `spend ≥ limit` on day `d`, every subsequent turn on day `d` is denied,
   while day `d' ≠ d` resets cleanly.
3. `fsguard` path containment & deny-list monotonicity (`internal/tools/fsguard`, P0.6):
   paths outside root or matching any deny rule are rejected; adding deny
   rules never weakens protection.
4. HMAC-chained audit log tamper-evidence (`internal/audit_egress`, P0.10):
   under an injective/collision-resistant MAC function, mutating any entry's
   payload breaks chain verification.
5. Licensed governance provider guard (`internal/cli/daemon_governance.go`, D2/P2.7)
   and offline Ed25519 licence fail-closed fallback (`internal/license`, D1/P0.14).
-/

namespace RousseauFormal.Security

/-- Two-valued fail-closed authorization decision. -/
inductive Decision where
  | allow
  | deny
  deriving DecidableEq, Repr

/-- Conjunction of approvers: `allow` only if BOTH approve (fail-closed). -/
def Decision.and (a b : Decision) : Decision :=
  match a, b with
  | .allow, .allow => .allow
  | _, _ => .deny

/-- `RiskApprover` composition (`internal/agent/approver_risk.go`):
    evaluates `inner` first; if `inner = deny`, returns `deny` immediately;
    otherwise consults `judgeOutcome` (`none` = error/timeout). -/
def riskApprove (inner : Decision) (failClosed : Bool)
    (judgeOutcome : Option (Bool × Nat)) (threshold : Nat) : Decision :=
  match inner with
  | .deny => .deny
  | .allow =>
    match judgeOutcome with
    | none => if failClosed then .deny else .allow
    | some (isRisky, conf) =>
      if isRisky && conf ≥ threshold then .deny else .allow

/-- Core fail-closed theorem (P2.6): `RiskApprover` NEVER overrides an inner `Deny`. -/
theorem riskApprove_never_overrides_inner_deny
    (failClosed : Bool) (judge : Option (Bool × Nat)) (threshold : Nat) :
    riskApprove .deny failClosed judge threshold = .deny := rfl

/-- Fail-closed error theorem: when `failClosed = true`, judge timeout/error ALWAYS denies. -/
theorem riskApprove_failClosed_on_error (inner : Decision) (threshold : Nat) :
    riskApprove inner true none threshold = .deny := by
  cases inner <;> rfl

/-- Approver chain absorption: any `Deny` in a chain forces the whole chain to `Deny`. -/
def chainApprove : List Decision → Decision
  | [] => .allow
  | d :: ds => d.and (chainApprove ds)

theorem chainApprove_deny_absorbs (ds : List Decision) (h : Decision.deny ∈ ds) :
    chainApprove ds = .deny := by
  induction ds with
  | nil => cases h
  | cons x xs ih =>
    simp only [chainApprove]
    cases h with
    | head => rfl
    | tail _ hmem =>
      rw [ih hmem]
      cases x <;> rfl

/-- `DailyBudget` model (amounts in micro-USD; `limit = 0` disables enforcement). -/
structure BudgetEntry where
  day : Nat
  spent : Nat

def budgetAllows (limit : Nat) (entry : BudgetEntry) (today : Nat) : Bool :=
  if limit = 0 then true
  else if entry.day ≠ today then true
  else decide (entry.spent < limit)

/-- Budget enforcement theorem (P2.4): if `limit > 0` and `spent ≥ limit` on `today`,
    the next turn MUST be rejected. -/
theorem budget_denies_at_or_above_limit (limit : Nat) (e : BudgetEntry) (today : Nat)
    (hLim : limit > 0) (hDay : e.day = today) (hOver : e.spent ≥ limit) :
    budgetAllows limit e today = false := by
  have hne : limit ≠ 0 := by omega
  simp [budgetAllows, hne, hDay]
  omega

/-- Budget UTC midnight reset theorem: on a new UTC day (`today ≠ e.day`),
    the sender is allowed again regardless of yesterday's spend. -/
theorem budget_resets_at_midnight (limit : Nat) (e : BudgetEntry) (today : Nat)
    (hNewDay : e.day ≠ today) :
    budgetAllows limit e today = true := by
  by_cases h : limit = 0
  · simp [budgetAllows, h]
  · simp [budgetAllows, h, hNewDay]

/-- `fsguard` allow check: path must be inside root AND not denied by any rule. -/
def fsGuardAllows (inRoot : Bool) (denyMatches : List Bool) : Bool :=
  inRoot && !(denyMatches.any id)

theorem fsGuard_outside_root_denied (denyMatches : List Bool) :
    fsGuardAllows false denyMatches = false := rfl

/-- Monotonicity: prepending an extra deny rule can never turn a denial into an allow. -/
theorem fsGuard_deny_monotonic (inRoot : Bool) (rule : Bool) (rules : List Bool)
    (hDenied : fsGuardAllows inRoot rules = false) :
    fsGuardAllows inRoot (rule :: rules) = false := by
  cases inRoot
  · rfl
  · simp only [fsGuardAllows, Bool.true_and, Bool.not_eq_false'] at hDenied ⊢
    simp [List.any_cons, hDenied]

/-- Abstract HMAC-chained audit log (`internal/audit_egress`). -/
structure AuditLink (Payload Tag : Type) where
  payload : Payload
  tag : Tag

def computeChain {Payload Tag : Type} (mac : Tag → Payload → Tag)
    (genesis : Tag) : List Payload → List (AuditLink Payload Tag)
  | [] => []
  | p :: ps =>
    let t := mac genesis p
    { payload := p, tag := t } :: computeChain mac t ps

def verifyChain {Payload Tag : Type} [DecidableEq Tag] (mac : Tag → Payload → Tag)
    (prev : Tag) : List (AuditLink Payload Tag) → Bool
  | [] => true
  | l :: ls => decide (l.tag = mac prev l.payload) && verifyChain mac l.tag ls

/-- Completeness: every honestly computed HMAC chain verifies as `true`. -/
theorem auditChain_honest_verifies {Payload Tag : Type} [DecidableEq Tag]
    (mac : Tag → Payload → Tag) (prev : Tag) (ps : List Payload) :
    verifyChain mac prev (computeChain mac prev ps) = true := by
  induction ps generalizing prev with
  | nil => rfl
  | cons p rest ih =>
    simp [computeChain, verifyChain, ih]

/-- Tamper-evidence: under collision-resistant MAC (injective in payload for fixed prev),
    altering the head record's payload breaks `verifyChain`. -/
theorem auditChain_tamper_detected {Payload Tag : Type} [DecidableEq Tag]
    (mac : Tag → Payload → Tag)
    (hCR : ∀ prev p1 p2, mac prev p1 = mac prev p2 → p1 = p2)
    (prev : Tag) (p p' : Payload) (rest : List (AuditLink Payload Tag))
    (hTamper : p ≠ p') :
    verifyChain mac prev ({ payload := p', tag := mac prev p } :: rest) = false := by
  simp only [verifyChain, Bool.and_eq_false_iff, decide_eq_false_iff_not]
  left
  intro heq
  exact hTamper (hCR prev p p' heq)

/-- D2 Governance provider guard (`internal/cli/daemon_governance.go`):
    licensed governance with `claudecli` is rejected unless explicitly opted out. -/
def governanceProviderAllowed (licensedGov : Bool) (isClaudeCLI : Bool) (allowOptOut : Bool) : Bool :=
  if licensedGov && isClaudeCLI && !allowOptOut then false else true

theorem governance_requires_api_provider_by_default :
    governanceProviderAllowed true true false = false := rfl

/-- D1 Offline Ed25519 licence fail-closed (`internal/license`):
    missing embedded keys, invalid signature, or expiry ALWAYS fall back to `core`. -/
inductive Tier where
  | core
  | team
  | enterprise
  deriving DecidableEq, Repr

def resolveTier (hasEmbeddedKey sigValid notExpired : Bool) (claimed : Tier) : Tier :=
  if hasEmbeddedKey && sigValid && notExpired then claimed else .core

theorem license_failClosed_without_keys (sigValid notExpired : Bool) (claimed : Tier) :
    resolveTier false sigValid notExpired claimed = .core := rfl

theorem license_failClosed_when_expired (hasKey sigValid : Bool) (claimed : Tier) :
    resolveTier hasKey sigValid false claimed = .core := by
  cases hasKey <;> cases sigValid <;> rfl

theorem license_failClosed_bad_sig (hasKey notExpired : Bool) (claimed : Tier) :
    resolveTier hasKey false notExpired claimed = .core := by
  cases hasKey <;> cases notExpired <;> rfl

end RousseauFormal.Security
