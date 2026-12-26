#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT
#
# Verify the Lean 4 formal verification suite under formal/:
#   1. Reject any `sorry`, `admit`, or custom `axiom` outside comments.
#   2. Build all 7 pillars with `lake build` and fail on any warning or error.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$REPO_ROOT"

python3 - <<'PY'
import pathlib, re, sys

block_re = re.compile(r"/-.*?-/", re.S)
line_re = re.compile(r"--[^\n]*")
forbid_re = re.compile(r"\b(sorry|admit|axiom)\b")

bad = []
files = sorted(pathlib.Path("formal").rglob("*.lean"))
if not files:
    print("verify-lean: FAIL — no .lean files found under formal/", file=sys.stderr)
    sys.exit(1)

for path in files:
    if ".lake" in path.parts:
        continue
    src = path.read_text(encoding="utf-8")
    stripped = line_re.sub("", block_re.sub("", src))
    for m in forbid_re.finditer(stripped):
        bad.append(f"{path}: forbidden token '{m.group(1)}'")

if bad:
    for msg in bad:
        print(f"verify-lean: FAIL — {msg}", file=sys.stderr)
    sys.exit(1)

print(f"verify-lean: 0 sorry/admit/axiom across {len(files)} Lean 4 files")
PY

cd formal
out="$(lake build 2>&1)"
printf '%s\n' "$out"
if printf '%s\n' "$out" | grep -qiE "warning:|declaration uses 'sorry'"; then
    echo "verify-lean: FAIL — warnings detected in lake build output" >&2
    exit 1
fi
echo "verify-lean: PASS"
