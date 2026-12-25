#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT
#
# api-compat-check.sh — verify that no exported symbol in ./pkg/...
# was removed or had its signature changed since the last release tag.
# Uses only git and the Go standard toolchain (zero third-party tools).
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

BASE_REF="${1:-$(git describe --tags --abbrev=0 2>/dev/null || true)}"
if [ -z "$BASE_REF" ]; then
    echo "api-compat-check: no prior git tag found; skipping baseline comparison"
    exit 0
fi

tmp="$(mktemp -d)"
cleanup() {
    git worktree remove --force "$tmp/base" >/dev/null 2>&1 || true
    rm -rf "$tmp"
}
trap cleanup EXIT

extract_api() {
    local dir="$1"
    local out="$2"
    (
        cd "$dir"
        for pkg in $(go list ./pkg/... 2>/dev/null | sort); do
            go doc -short "$pkg" 2>/dev/null \
                | grep -E '^(const|func|type|var) ' \
                | sed "s|^|${pkg}: |"
        done
    ) | sort > "$out"
}

git worktree add --detach --quiet "$tmp/base" "$BASE_REF"
extract_api "$tmp/base" "$tmp/base.api"
extract_api "$PWD" "$tmp/head.api"

removed="$(comm -23 "$tmp/base.api" "$tmp/head.api")"
added_count="$(comm -13 "$tmp/base.api" "$tmp/head.api" | wc -l | tr -d ' ')"

if [ -n "$removed" ]; then
    echo "api-compat-check: FAIL — exported ./pkg/... symbols removed or changed since $BASE_REF:" >&2
    printf '%s\n' "$removed" >&2
    exit 1
fi

echo "api-compat-check: OK (0 breaking changes vs $BASE_REF; +$added_count new exported symbols)"
