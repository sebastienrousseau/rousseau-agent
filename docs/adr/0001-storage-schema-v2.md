<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# ADR-0001: Append-Only Schema v2 and Transport-Namespaced Sender Keys

- **Status:** Accepted (shipped in PR #198, v0.0.13)
- **Date:** 2026-10-03
- **Decisions:** D12, D13, D14, D15

## Context

Schema v1 stored every session as one rewritten JSON blob and keyed senders
with bare identifiers. Every reply rewrote hundreds of kilobytes to the WAL,
and bare sender IDs risked cross-transport collisions (Signal/iMessage,
Email/iMessage, Telegram/Discord) affecting `/find` and GDPR erasure scope.

## Decision

1. Store messages append-only in `session_messages` (one row per message,
   written once, with per-message FTS5 indexing) and keep compression
   summaries as the view head without deleting retained rows until
   retention or erasure runs (D13).
2. Namespace sender keys as `<transport>:<id>` and refuse ambiguous legacy
   keys during migration until resolved with `--map <sender>=<transport>`
   (D12).
3. Require explicit `rousseau migrate` (creating a `VACUUM INTO` backup
   first, supporting `--dry-run` and `--down`), exiting with code 78 on
   unmigrated stores unless `state.auto_migrate: true` is set (D14, D15).

## Consequences

- Write amplification on long sessions dropped dramatically (~44 KB vs
  ~913 KB WAL on a 350-message turn).
- Operators upgrading from v1 run one reversible command; SQLite and
  PostgreSQL share the same contract suite (`internal/state/storetest`).
