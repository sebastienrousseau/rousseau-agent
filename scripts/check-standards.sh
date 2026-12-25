#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT
#
# Repository standards and documentation gate (P1.11, P1.12, P1.17, P1.19):
#   1. Presence of required repository-standard files (C2, C3, C7, C8)
#   2. CHANGELOG.md top-level ## [v0.0.N] heading check (P0.3)
#   3. docs/compatibility.md parity with `go list ./pkg/...` (P1.19)
#   4. Zero developer-home /home/seb paths in docker/ (F24)
#   5. Explicit timeout-minutes on every job in .github/workflows/*.yml (F31)
#   6. Intra-docs relative Markdown link integrity check (C2)
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$REPO_ROOT"

fail=0

required_files=(
  .compliance.yml
  AGENTS.md
  CHANGELOG.md
  CITATION.cff
  CLA.md
  CODE_OF_CONDUCT.md
  CONTRIBUTING.md
  DEPRECATIONS.md
  DEVELOPMENT.md
  GNUmakefile
  GOVERNANCE.md
  KEYS.asc
  LICENSE-APACHE
  LICENSE-MIT
  Makefile
  NOTICE
  README.md
  REUSE.toml
  SECURITY.md
  SUPPORT.md
  .editorconfig
  .pre-commit-config.yaml
  mise.toml
  .devcontainer/devcontainer.json
  docs/README.md
  docs/ARCHITECTURE.md
  docs/IMPLEMENTATION-PLAN.md
  docs/VERIFYING.md
  docs/packaging.md
  docs/adr/0001-storage-schema-v2.md
  docs/adr/0002-tool-boundary-and-sandboxing.md
  docs/adr/0003-dual-apache-mit-and-offline-license-seam.md
  docs/incidents/0001-2026-09-27-whatsapp-outage.md
  docs/incidents/0002-2026-10-13-reconnect-failure.md
  pkg/brew/rousseau-agent.rb
  pkg/aur/PKGBUILD
  pkg/nix/flake.nix
  pkg/VERIFY.md
)

for f in "${required_files[@]}"; do
  if [ ! -f "$f" ]; then
    echo "standards: MISSING $f" >&2
    fail=1
  fi
done

# 2. CHANGELOG heading shape: no nested ### v0.0.N headings
if grep -qE '^### v0\.' CHANGELOG.md; then
  echo "standards: FAIL CHANGELOG.md still nests ### v0.x headings under Unreleased" >&2
  fail=1
fi
for tag in v0.0.18 v0.0.17 v0.0.16 v0.0.15 v0.0.14 v0.0.13 v0.0.12 v0.0.1; do
  if ! grep -qF "## [$tag]" CHANGELOG.md; then
    echo "standards: FAIL CHANGELOG.md missing ## [$tag]" >&2
    fail=1
  fi
done

# 3. pkg/ compatibility parity
bash scripts/compat-doc.sh || fail=1

# 4. No hardcoded /home/seb in docker/
if grep -rn "/home/seb" docker/ >/dev/null 2>&1; then
  echo "standards: FAIL found /home/seb reference in docker/" >&2
  fail=1
fi

# 5. Every non-reusable workflow job defines timeout-minutes
python3 - <<'PY' || fail=1
import pathlib, re, sys

bad = []
for wf in sorted(pathlib.Path(".github/workflows").glob("*.yml")):
    lines = wf.read_text(encoding="utf-8").splitlines()
    in_jobs = False
    job = None
    has_timeout = False
    is_reusable = False
    def flush():
        if job and not has_timeout and not is_reusable:
            bad.append(f"{wf}: job '{job}' missing timeout-minutes")
    for line in lines:
        if re.match(r"^jobs:\s*$", line):
            in_jobs = True
            continue
        if in_jobs and re.match(r"^[A-Za-z0-9_-]+:", line):
            flush()
            in_jobs = False
            job = None
            continue
        if not in_jobs:
            continue
        m = re.match(r"^  ([A-Za-z0-9_-]+):\s*$", line)
        if m:
            flush()
            job = m.group(1)
            has_timeout = False
            is_reusable = False
            continue
        if job:
            if re.match(r"^    timeout-minutes:", line):
                has_timeout = True
            if re.match(r"^    uses:", line):
                is_reusable = True
    flush()

if bad:
    for msg in bad:
        print(f"standards: FAIL {msg}", file=sys.stderr)
    sys.exit(1)
print("standards: workflow timeout-minutes OK")
PY

# 6. Local relative link check on docs/README.md and root docs
python3 - <<'PY' || fail=1
import pathlib, re, sys

link_re = re.compile(r"\[[^\]]+\]\(([^)#\s]+)(?:#[^)]*)?\)")
checked = [
    pathlib.Path("docs/README.md"),
    pathlib.Path("docs/ARCHITECTURE.md"),
    pathlib.Path("docs/VERIFYING.md"),
    pathlib.Path("docs/packaging.md"),
    pathlib.Path("docs/incidents/README.md"),
    pathlib.Path("GOVERNANCE.md"),
    pathlib.Path("SUPPORT.md"),
]
broken = []
for src in checked:
    if not src.is_file():
        continue
    text = src.read_text(encoding="utf-8")
    for target in link_re.findall(text):
        if target.startswith(("http://", "https://", "mailto:")):
            continue
        resolved = (src.parent / target).resolve()
        if not resolved.exists():
            broken.append(f"{src}: broken link '{target}'")

if broken:
    for msg in broken:
        print(f"standards: FAIL {msg}", file=sys.stderr)
    sys.exit(1)
print(f"standards: relative links OK ({len(checked)} files checked)")
PY

if [ "$fail" -ne 0 ]; then
  exit 1
fi
echo "standards: ALL CHECKS PASSED"
