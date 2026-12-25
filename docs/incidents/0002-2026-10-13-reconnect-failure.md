<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# Incident 0002: WhatsApp Silent Reconnect Failure (2026-10-13)

- **Date:** 2026-10-13
- **Severity:** High (availability)
- **Status:** Resolved (fixed in `v0.0.16`, PR #246)
- **Regulatory notification required:** No (availability-only; no data
  exfiltration or integrity impact).

## Summary

On 2026-10-13, a transient DNS timeout caused the WhatsApp bridge's
single reconnect dial attempt to fail after three missed keepalives. The
daemon stopped attempting reconnects while continuing to report a
healthy status, leaving it silent for two days.

## Root Cause

1. After dropping a dead socket on three missed keepalives, the bridge
   performed only one dial attempt; when that dial failed, no keepalive
   loop remained to trigger subsequent reconnects.
2. The session state remained marked connected during the failed dial, so
   `rousseau health whatsapp` continued returning healthy and Quadlet's
   `HealthOnFailure=kill` never triggered.

## Remediation

- Shipped in `v0.0.16` (PR #246): extracted keepalive logic into
  `internal/transport/whatsapp/keepalive.go`, added persistent reconnect
  retries (5 s, 15 s, 30 s, then every 60 s) until dial succeeds or the
  client stops, and marked the session disconnected until WhatsApp
  confirms the new connection.
- Extended shared jittered reconnect backoff (`internal/transport/backoff.go`)
  to Slack, Discord, Telegram and Matrix in `v0.0.18`.

## Prevention

- Reconnect retry and unhealthy-during-disconnect behaviour are covered
  by automated tests in `internal/transport/whatsapp/` and
  `internal/transport/backoff_test.go`.
