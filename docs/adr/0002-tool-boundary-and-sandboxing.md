<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# ADR-0002: Fail-Closed Tool Boundary and Sandboxing

- **Status:** Accepted (shipped in PR #207 and v0.0.13)
- **Date:** 2026-10-06
- **Decisions:** D10

## Context

An agent daemon reachable from chat transports executes tools on the
operator's machine. Unrestricted file tools, inherited daemon secrets in
subprocess environments, or silent fallback to unsandboxed `bash` would
expose host credentials and break regulated-environment trust boundaries.

## Decision

1. Confine built-in file tools (`read`, `write`, `edit`, `grep`) with
   `os.Root`, a workspace root default, and a symlink-resolved deny list
   covering daemon config/state, `~/.ssh`, `~/.gnupg`, `~/.aws`,
   `~/.kube`, `~/.docker`, `~/.claude`, `/proc`, `/sys`, `/dev`.
2. Scrub subprocess environments for `bash`, sandbox backends (`nsjail`,
   `gVisor`), and MCP clients to a minimal allowlist (`PATH`, `HOME`,
   locale, `TERM`, scratch dir), with explicit operator passthrough lists.
3. Refuse to start unattended daemons with unsandboxed `bash` unless
   `tools.bash.sandbox.allow_unsandboxed: true` is explicitly configured.
4. Canonicalise tool JSON inputs once before approver, hooks, and tool
   execution so policy matchers and tools see identical bytes.

## Consequences

- Misconfigured daemons fail closed at startup with exit code 78 instead
  of silently executing uncontained commands.
- Existing deployments opting out of a kernel sandbox must declare that
  choice explicitly in config or environment variables.
