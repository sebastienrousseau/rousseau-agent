#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT
#
# Compile every public pkg/ example from an isolated temporary Go module
# outside this repository. Go forbids external modules from importing
# internal/ packages, so this catches any regression in public examples.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

GO_VERSION="$(awk '/^go / {print $2; exit}' "$REPO_ROOT/go.mod")"
count=0

# Public pkg/-only examples that must compile from outside the repository.
public_examples=(
  embed-agent
  embed-integrations
  embed-recall
  embed-subagent
)

for name in "${public_examples[@]}"; do
  ex="$REPO_ROOT/examples/$name"
  mod_dir="$TMP_DIR/$name"
  mkdir -p "$mod_dir"
  cp "$ex"/*.go "$mod_dir/"
  cat > "$mod_dir/go.mod" <<EOF
module example.com/$name

go $GO_VERSION

require github.com/sebastienrousseau/rousseau-agent v0.0.0

replace github.com/sebastienrousseau/rousseau-agent => $REPO_ROOT
EOF
  (cd "$mod_dir" && go mod tidy >/dev/null 2>&1 && go build -buildvcs=false .)
  echo "ok   examples/$name"
  count=$((count + 1))
done

echo "examples-check: $count public pkg/ examples built cleanly outside the repository"
