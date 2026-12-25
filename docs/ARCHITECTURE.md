<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# Architecture

`rousseau-agent` compiles to a single static Go binary (`cmd/rousseau`,
`CGO_ENABLED=0`) that bridges chat transports to governed LLM agent turns
against local or remote tools, backed by SQLite (default) or PostgreSQL.

## Package Boundaries

```text
cmd/rousseau/           CLI entry point
pkg/                    Public embedding facades (stability-guaranteed; see docs/compatibility.md)
internal/
  model/                Shared value types (Message, Session, Content, ToolUse)
  agent/                Turn loop, loop guard, parallel read-only tools, compression, recall,
                        structured output, typed decisions, OPA, RBAC, approval, hooks, subagents
  llm/                  Providers (anthropic, openai, bedrock, vertex, claudecli, router)
  transport/            Router, Supervisor (pause/steer/cancel), jittered Backoff, and 9 transports
                        (whatsapp, slack, discord, telegram, matrix, signal, imessage, sms, email)
  state/                Schema-v2 append-only SQLite (modernc.org/sqlite) & PostgreSQL (pgx/v5)
  tools/                Registry, os.Root-confined built-ins, sandboxes (nsjail/gVisor),
                        native integrations (google, github, slack, linear, stripe, composio)
  mcp/                  MCP 2026-07-28 stdio server & client (with fallback to 2024-11-05)
  a2a/                  Agent-to-Agent protocol server, client, card signing & artifact fetch
  auth/                 OIDC SSO directory, SCIM 2.0 service provider, encrypted OAuth vault
  license/              Offline Ed25519 open-core licence verification (no phone-home)
  observability/        Prometheus metrics, /readyz, OTel traces, redacting slog, HMAC audit egress
  cron/                 Scheduled prompt runner bound to daemon context and turn limiter
  cli/                  Cobra commands, setup wizard, doctor, evidence pack, migrate
```

## Key Invariants

1. **Dependency direction (`scripts/depcheck.sh`):** providers (`internal/llm/*`)
   and stores (`internal/state/*`) import `internal/model`, never `internal/agent`.
2. **Fail-closed tool boundary:** file tools use `os.Root` and a symlink-resolved
   deny list; subprocesses scrub environment variables; unattended daemons refuse
   unsandboxed `bash` unless explicitly opted in.
3. **One turn loop:** both streaming and non-streaming turns share `Agent.turnWithStats`,
   computing recall/skills appendices once per turn (recomputed only on steered
   input), applying prompt-cache markers, enforcing per-tool timeouts, and stopping
   identical tool-call loops via `loopGuard`.
4. **Tamper-evident audit and evidence:** audit egress is HMAC-chained by default
   with a `0600` key; `rousseau evidence` emits a single secret-free JSON artefact
   mapped to `docs/compliance/`.
5. **Offline open-core seam:** `internal/license` verifies Ed25519 tokens locally
   with zero network calls; expired or missing keys fail closed to the free core.

## Architecture Decision Records

- [ADR-0001: Append-Only Schema v2 and Namespaced Sender Keys](adr/0001-storage-schema-v2.md)
- [ADR-0002: Fail-Closed Tool Boundary and Sandboxing](adr/0002-tool-boundary-and-sandboxing.md)
- [ADR-0003: Dual Apache-2.0 OR MIT Licensing and Offline Licence Seam](adr/0003-dual-apache-mit-and-offline-license-seam.md)
