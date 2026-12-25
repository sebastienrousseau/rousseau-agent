<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# AGENTS.md

`rousseau-agent` is a single-binary, self-hosted Go AI agent daemon for
regulated environments. It turns messages from nine chat transports into
governed LLM agent turns with fail-closed sandboxing, OPA policy, an
HMAC-chained audit log, MCP/A2A protocol support and a compliance
evidence pack.

Global portfolio standards in `~/Code/AGENTS.md` apply in full; where
this file is stricter or more specific, this file wins.

## Rules

1. **Branching and versioning.** Versions increment strictly by `+0.0.1`
   (`v0.0.17` -> `v0.0.18`). Work lands on `feat/v<next-version>` via
   one active release PR into `main`. Fold Dependabot and hygiene PRs
   into the active release branch and close superseded PRs with a link.
2. **Commits.** Every commit MUST be SSH-signed (`commit.gpgsign=true`)
   and carry the human's `Signed-off-by:` trailer (`git commit -s`).
   Agents add `Assisted-by: <agent>:<model> [<tools>]`.
3. **Zero new dependencies by default.** Do not add third-party Go
   modules, Python packages, container base images, or CI actions
   without explicit human approval of that named dependency.
4. **Complexity and file-size ratchets.** New or modified functions must
   stay within cyclomatic <= 10, cognitive <= 15, Halstead difficulty
   <= 30, and <= 60 lines; non-test files <= 500 lines. Never edit
   `.complexity-baseline.txt` or `.file-size-baseline.txt` to absorb a
   regression.
5. **Merge authority.** Never merge into `main` or push release tags
   without explicit user instruction (hygiene-only Dependabot folds
   under `~/Code/AGENTS.md` section 0 are the sole exception).

## Single Validation Gate

Run this before declaring any change complete:

```sh
make check
```

`make check` runs `go vet`, `scripts/depcheck.sh`, `scripts/install_test.sh`,
`golangci-lint`, `scripts/complexity-gate.sh`, `scripts/file-size-gate.sh`,
`go test -race -count=1 ./...`, and `govulncheck ./...`. When touching
`docs/IMPLEMENTATION-PLAN.md` or standard files, also run
`bash scripts/check-standards.sh`.

## Keep Untouched in Refactors

Do not weaken or silently alter:

- fail-closed OPA, approver, and toolgate paths (`internal/agent/opa`,
  `internal/toolgate`);
- per-sender turn supervisor (`pause`, `steer`, `cancel`);
- append-only hashed schema-v2 message store and guarded `rousseau migrate`;
- redacting `slog` handler (`internal/observability/redact`);
- `requirePermissionMode` and unsandboxed-bash refusal bars;
- file-heartbeat `/readyz` health model;
- encrypted OAuth token store (0600 master key) and HMAC audit chain;
- signed GoReleaser + cosign + SLSA L3 release pipeline.
