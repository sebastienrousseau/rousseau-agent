<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# ADR-0003: Dual Apache-2.0 OR MIT Licensing and Offline Licence Seam

- **Status:** Accepted (shipped in PR #286, `c8f1e8d`)
- **Date:** 2026-12-06
- **Decisions:** D8

## Context

Releases `v0.0.4` through `v0.0.17` used `FSL-1.1-Apache-2.0`. Maintainer
policy aligns portfolio repositories under dual `Apache-2.0 OR MIT` while
keeping enterprise features (SSO, SIEM audit egress, advanced governance)
behind an offline-verified licence seam inside the same static binary.

## Decision

1. Dual-license `rousseau-agent` under `Apache-2.0 OR MIT` starting from
   `v0.0.18` (prior tags `v0.0.4` to `v0.0.17` remain under their original
   FSL terms; `v0.0.1` to `v0.0.3` remain `Apache-2.0 OR MIT`).
2. Keep `internal/license` strictly offline (Ed25519 signature verification
   with zero network calls and fail-closed fallback to the free core).

## Consequences

- Downstream Linux distributions, packagers, and regulated buyers receive
  unencumbered OSI-approved dual licensing (`Apache-2.0 OR MIT`) with no
  telemetry or phone-home licence checks.
- Enterprise buyers unlock paid features via signed offline licence keys
  verified locally by `rousseau doctor`.
