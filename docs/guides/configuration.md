<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# Configuration Reference

Configuration resolves in the order **flag, then environment, then file,
then default**. The file lives at `$XDG_CONFIG_HOME/rousseau/config.yaml`
(defaulting to `~/.config/rousseau/config.yaml`); `--config` overrides the
path. Every string value supports `${VAR}` environment expansion (unset
variables fail fast with exit code `78`).

## Representative `config.yaml`

```yaml
# Default "claudecli" shells out to the claude CLI and inherits its auth.
# Licensed enterprise governance (RBAC, OPA, MultiParty) requires an API
# provider such as anthropic, openai, bedrock, vertex, or router.
provider: claudecli

anthropic:
  api_key_file: ~/.config/rousseau/anthropic_api_key # or ${ANTHROPIC_API_KEY}
  model: claude-sonnet-4-6
  max_tokens: 4096

claudecli:
  binary: claude
  model: sonnet
  permission_mode: dontAsk

agent:
  max_iterations: 32
  session_idle_timeout: 12h
  turn_timeout: 30m
  tool_timeout: 10m
  max_concurrent_turns: 4
  max_identical_tool_calls: 3
  parallel_tools: 4
  budget:
    per_sender_usd_per_day: 5.00
  skills_dir: ~/.local/share/rousseau/skills

state:
  driver: sqlite # or postgres
  path: ~/.local/share/rousseau/sessions.db
  postgres:
    max_open_conns: 16
    max_idle_conns: 4
    conn_max_lifetime: 30m

ratelimit:
  default: 10r/1m

mcp:
  clients:
    github:
      command: npx
      args: ['-y', '@modelcontextprotocol/server-github']
      env:
        GITHUB_PERSONAL_ACCESS_TOKEN: ${GITHUB_TOKEN}
    hosted_docs:
      url: https://mcp.example.internal/rpc
      oauth:
        token_file: /etc/rousseau/mcp-token

hooks:
  pre_tool_use:
    - name: audit-bash
      command: /etc/rousseau/hooks/check-bash.sh
      timeout_seconds: 5
      fail_closed: true
  post_turn:
    - name: cost-audit
      command: /etc/rousseau/hooks/log-cost.sh

media:
  audio:
    backend: whisper-cpp # whisper-cpp | openai-api | "" (disabled)
    model_file: /models/ggml-base.en.bin
    language: en
    timeout_seconds: 60
```

## Hook Protocol

Hook scripts receive JSON on stdin:
`{"event":"pre_tool_use","session_id":"...","tool_name":"bash","input":{...}}`
and return a verdict on stdout:
`{"decision":"allow|deny|modify","reason":"...","modified":{...}}`.

Hooks fail open by default so a buggy script cannot deadlock the daemon;
the approver chain (which always fails closed) is the security control.
Set `fail_closed: true` on any hook that enforces policy. Rewritten inputs
from `modify` pass back through the approver, and any deny wins.
