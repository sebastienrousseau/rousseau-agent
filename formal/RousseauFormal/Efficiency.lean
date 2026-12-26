-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau
-- SPDX-License-Identifier: Apache-2.0 OR MIT

/-!
# Pillar 7: Efficiency

Machine-checked resource-conservation and bounded-memory proofs for
`rousseau-agent`:
1. Token-bucket rate limiter (`internal/ratelimit`, P1.9):
   token count never exceeds bucket capacity `cap`, taking a token when
   empty is rejected, and `k` instantaneous burst calls allow at most `cap`.
2. Tool-output byte cap (`agent.max_tool_output_bytes`, P0.13):
   truncated tool output never exceeds the configured byte cap.
3. Session compression window bound (`internal/agent/compressor.go`):
   retained active tail never exceeds `keepRecent` after compression.
-/

namespace RousseauFormal.Efficiency

/-- Discrete token bucket (`internal/ratelimit`). -/
structure TokenBucket where
  cap : Nat
  tokens : Nat
  hLeCap : tokens ≤ cap

/-- Refill `delta` tokens, clamped at `cap`. -/
def TokenBucket.refill (b : TokenBucket) (delta : Nat) : TokenBucket :=
  { cap := b.cap
    tokens := Nat.min b.cap (b.tokens + delta)
    hLeCap := Nat.min_le_left _ _ }

/-- Consume 1 token if available. -/
def TokenBucket.allow (b : TokenBucket) : TokenBucket × Bool :=
  if b.tokens > 0 then
    ({ cap := b.cap, tokens := b.tokens - 1, hLeCap := Nat.le_trans (Nat.sub_le _ _) b.hLeCap }, true)
  else
    (b, false)

/-- Capacity conservation: refill never exceeds `cap`. -/
theorem tokenBucket_refill_bounded (b : TokenBucket) (delta : Nat) :
    (b.refill delta).tokens ≤ b.cap :=
  (b.refill delta).hLeCap

/-- Empty bucket strictly rejects requests until refilled. -/
theorem tokenBucket_empty_rejects (b : TokenBucket) (hEmpty : b.tokens = 0) :
    (b.allow).2 = false := by
  simp [TokenBucket.allow, hEmpty]

/-- Count how many instantaneous (zero-refill) requests out of `n` are allowed. -/
def burstAllowed (b : TokenBucket) : Nat → Nat
  | 0 => 0
  | n + 1 =>
    let (b', ok) := b.allow
    (if ok then 1 else 0) + burstAllowed b' n

/-- Burst conservation theorem (P1.9): across any number of instantaneous
    requests `n`, a token bucket allows at most `b.tokens` (hence `≤ b.cap`). -/
theorem tokenBucket_burst_le_tokens (b : TokenBucket) (n : Nat) :
    burstAllowed b n ≤ b.tokens := by
  induction n generalizing b with
  | zero => exact Nat.zero_le _
  | succ k ih =>
    simp only [burstAllowed]
    by_cases h : b.tokens > 0
    · simp only [TokenBucket.allow, h, ↓reduceIte]
      have hsub := ih { cap := b.cap, tokens := b.tokens - 1, hLeCap := Nat.le_trans (Nat.sub_le _ _) b.hLeCap }
      dsimp at hsub
      omega
    · simp only [TokenBucket.allow, h, ↓reduceIte, Bool.false_eq_true]
      have hsub := ih b
      omega

theorem tokenBucket_burst_le_cap (b : TokenBucket) (n : Nat) :
    burstAllowed b n ≤ b.cap :=
  Nat.le_trans (tokenBucket_burst_le_tokens b n) b.hLeCap

/-- Tool output truncation bound (`agent.max_tool_output_bytes`, P0.13). -/
def truncatedLen (rawLen cap : Nat) : Nat := Nat.min rawLen cap

theorem tool_output_never_exceeds_cap (rawLen cap : Nat) :
    truncatedLen rawLen cap ≤ cap :=
  Nat.min_le_right rawLen cap

/-- Active prompt window length after compressing to `keepRecent` messages. -/
def postCompressWindow (totalMsgs keepRecent : Nat) : Nat :=
  Nat.min totalMsgs keepRecent

theorem compression_bounds_active_window (totalMsgs keepRecent : Nat) :
    postCompressWindow totalMsgs keepRecent ≤ keepRecent :=
  Nat.min_le_right totalMsgs keepRecent

end RousseauFormal.Efficiency
