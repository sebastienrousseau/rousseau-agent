#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT
#
# Verify docs/compatibility.md documents every public package exported by
# `go list ./pkg/...` so the compatibility contract cannot drift silently.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DOC="$REPO_ROOT/docs/compatibility.md"
MOD="github.com/sebastienrousseau/rousseau-agent/"

missing=0
count=0
while IFS= read -r pkg; do
  rel="${pkg#"$MOD"}"
  count=$((count + 1))
  if ! grep -qF "\`$rel\`" "$DOC"; then
    echo "compat-doc: missing package \`$rel\` in docs/compatibility.md" >&2
    missing=$((missing + 1))
  fi
done < <(cd "$REPO_ROOT" && go list ./pkg/...)

if [ "$missing" -ne 0 ]; then
  echo "compat-doc: FAIL ($missing of $count pkg/ packages undocumented)" >&2
  exit 1
fi
echo "compat-doc: OK ($count/$count pkg/ packages documented in docs/compatibility.md)"
