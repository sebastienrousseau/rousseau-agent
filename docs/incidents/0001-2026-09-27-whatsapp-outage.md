<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# Incident 0001: WhatsApp Bridge Unavailability (2026-09-27 to 2026-09-30)

- **Date:** 2026-09-27 to 2026-09-30
- **Severity:** High (availability)
- **Status:** Resolved
- **Regulatory notification required:** No (no unauthorised data access or
  data loss; availability interruption on a single operator instance).

## Summary

Between 2026-09-27 and 2026-09-30, the WhatsApp daemon lost connectivity
and failed to surface an unhealthy state promptly, delaying operator
recovery.

## Root Cause

1. Container liveness relied on an always-200 `/healthz` endpoint rather
   than a transport-backed readiness check and container `HEALTHCHECK`.
2. In-flight turns and keepalive state were not reflected in a
   filesystem heartbeat checked by the container supervisor.

## Remediation

- Added `/readyz` on the metrics listener tied to transport link state
  and wired Kubernetes readiness probes plus container `HEALTHCHECK`
  (`rousseau health <transport>`) in PR #207 (`v0.0.13`).
- Tightened `rousseau-agent-claude-creds.path` to watch only
  `.credentials.json` so unrelated host Claude CLI writes stopped
  restarting active WhatsApp turns.

## Prevention

- Readiness transitions to HTTP 503 on stale heartbeats are covered by
  automated tests in `internal/health` and `internal/observability`.
