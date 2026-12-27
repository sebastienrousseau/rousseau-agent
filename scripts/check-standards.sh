#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT
#
# Repository standards, documentation, link, version, and REUSE gate:
#   1. Presence of required repository-standard files (C2, C3, C7, C8)
#   2. CHANGELOG.md top-level ## [v0.0.N] heading check (P0.3)
#   3. docs/compatibility.md parity with `go list ./pkg/...` (P1.19)
#   4. Zero developer-home /home/seb paths in docker/ (F24)
#   5. Explicit timeout-minutes on every non-reusable job in .github/workflows/*.yml (F31)
#   6. Top-level docs/*.md count < 15 and reachability from docs/README.md (P1.13)
#   7. Version parity across Chart.yaml, README.md, pkg/brew, pkg/aur, pkg/nix (C1, C5)
#   8. Full intra-repo relative Markdown link integrity check across active docs (C2)
#   9. Zero-dep Markdown lint (balanced fences) and common typo check (P1.12)
#  10. Zero-dep REUSE / SPDX coverage check against REUSE.toml (C7, P1.16)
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
  docs/guides/configuration.md
  docs/adr/0001-storage-schema-v2.md
  docs/adr/0002-tool-boundary-and-sandboxing.md
  docs/adr/0003-dual-apache-mit-and-offline-license-seam.md
  docs/incidents/0001-2026-09-27-whatsapp-outage.md
  docs/incidents/0002-2026-10-13-reconnect-failure.md
  pkg/brew/rousseau-agent.rb
  pkg/aur/PKGBUILD
  pkg/nix/flake.nix
  pkg/VERIFY.md
  scripts/license-dryrun-check.sh
  scripts/release-notes.sh
  scripts/verify-lean.sh
  formal/README.md
  formal/RousseauFormal.lean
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
for tag in v0.0.25 v0.0.24 v0.0.23 v0.0.22 v0.0.21 v0.0.20 v0.0.19 v0.0.18 v0.0.17 v0.0.16 v0.0.15 v0.0.14 v0.0.13 v0.0.12 v0.0.1; do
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

# 6. Top-level docs/*.md < 15 and reachability from docs/README.md
docs_count="$(ls docs/*.md | wc -l)"
if [ "$docs_count" -ge 15 ]; then
  echo "standards: FAIL top-level docs/*.md count is $docs_count (must be < 15)" >&2
  fail=1
else
  echo "standards: top-level docs/*.md count OK ($docs_count < 15)"
fi
for f in docs/*.md docs/guides/*.md; do
  rel="${f#docs/}"
  [ "$rel" = "README.md" ] && continue
  if ! grep -qF "$rel" docs/README.md; then
    echo "standards: FAIL docs/$rel not linked from docs/README.md" >&2
    fail=1
  fi
done

# 7. Version parity across Chart.yaml, README.md, and pkg/{brew,aur,nix}
app_tag="$(sed -n 's/^appVersion:[[:space:]]*"\{0,1\}\([^"]*\)"\{0,1\}[[:space:]]*$/\1/p' deploy/helm/rousseau-agent/Chart.yaml)"
app_ver="${app_tag#v}"
if ! grep -qF "VERSION=${app_tag}" README.md; then
  echo "standards: FAIL README.md VERSION snippet does not match Chart.yaml appVersion (${app_tag})" >&2
  fail=1
fi
if ! grep -qF "tags/${app_tag}.tar.gz" pkg/brew/rousseau-agent.rb; then
  echo "standards: FAIL pkg/brew/rousseau-agent.rb does not match ${app_tag}" >&2
  fail=1
fi
if ! grep -qF "pkgver=${app_ver}" pkg/aur/PKGBUILD; then
  echo "standards: FAIL pkg/aur/PKGBUILD does not match ${app_ver}" >&2
  fail=1
fi
if ! grep -qF "version = \"${app_ver}\"" pkg/nix/flake.nix; then
  echo "standards: FAIL pkg/nix/flake.nix does not match ${app_ver}" >&2
  fail=1
fi
echo "standards: release version parity OK (${app_tag})"

# 8 & 9. Full active Markdown relative link check, fence balance, and typo lint
python3 - <<'PY' || fail=1
import pathlib, re, sys

link_re = re.compile(r"!?\[[^\]]+\]\(([^)#\s]+)(?:#[^)]*)?\)")
typos = {
    "teh": "the", "recieve": "receive", "seperate": "separate",
    "occured": "occurred", "definately": "definitely", "untill": "until",
    "enviroment": "environment", "accomodate": "accommodate",
    "independant": "independent", "neccessary": "necessary",
}
typo_re = re.compile(r"\b(" + "|".join(typos.keys()) + r")\b", re.I)

md_files = []
for p in sorted(pathlib.Path(".").rglob("*.md")):
    s = p.as_posix()
    if any(part.startswith(".") for part in p.parts):
        continue
    if s.startswith("docs/archive/") or s.startswith("vendor/"):
        continue
    md_files.append(p)

broken = []
lint_errs = []
for src in md_files:
    lines = src.read_text(encoding="utf-8").splitlines()
    in_fence = False
    fence_char = None
    for idx, line in enumerate(lines, 1):
        stripped = line.lstrip()
        if stripped.startswith("```") or stripped.startswith("~~~"):
            ch = stripped[:3]
            if not in_fence:
                in_fence = True
                fence_char = ch
            elif ch == fence_char:
                in_fence = False
                fence_char = None
            continue
        if in_fence:
            continue
        # Strip inline code before link/typo checks
        plain = re.sub(r"`[^`]*`", "", line)
        for target in link_re.findall(plain):
            if target.startswith(("http://", "https://", "mailto:", "file://", "#")):
                continue
            resolved = (src.parent / target).resolve()
            if not resolved.exists():
                broken.append(f"{src}:{idx}: broken relative link '{target}'")
        for m in typo_re.finditer(plain):
            word = m.group(1)
            lint_errs.append(f"{src}:{idx}: typo '{word}' (did you mean '{typos[word.lower()]}'?)")
    if in_fence:
        lint_errs.append(f"{src}: unclosed fenced code block")

if broken or lint_errs:
    for msg in broken + lint_errs:
        print(f"standards: FAIL {msg}", file=sys.stderr)
    sys.exit(1)
print(f"standards: markdown links, fences & typos OK ({len(md_files)} files checked)")
PY

# 10. Zero-dep REUSE / SPDX coverage check against REUSE.toml
python3 - <<'PY' || fail=1
import fnmatch, pathlib, subprocess, sys, tomllib

reuse = tomllib.loads(pathlib.Path("REUSE.toml").read_text(encoding="utf-8"))
covered_globs = []
for ann in reuse.get("annotations", []):
    paths = ann.get("path", [])
    if isinstance(paths, str):
        paths = [paths]
    covered_globs.extend(paths)

def match_reuse(rel: str) -> bool:
    for pat in covered_globs:
        if pat.endswith("/**"):
            if rel.startswith(pat[:-3] + "/") or rel == pat[:-3]:
                return True
        if "**" in pat:
            # Handle patterns like **/*.go or docs/**/*.md
            p = pathlib.PurePosixPath(rel)
            if p.match(pat):
                return True
        if fnmatch.fnmatch(rel, pat):
            return True
    return False

tracked = subprocess.check_output(["git", "ls-files"], text=True).splitlines()
uncovered = []
for rel in tracked:
    if rel.startswith(("LICENSES/", "LICENSE")) or match_reuse(rel):
        continue
    p = pathlib.Path(rel)
    if not p.is_file():
        continue
    head = p.read_bytes()[:2048].decode("utf-8", errors="ignore")
    if "SPDX-License-Identifier:" not in head:
        uncovered.append(rel)

if uncovered:
    for rel in uncovered[:20]:
        print(f"standards: FAIL REUSE/SPDX missing for {rel}", file=sys.stderr)
    sys.exit(1)
print(f"standards: REUSE/SPDX coverage OK ({len(tracked)} tracked files)")
PY

if [ "$fail" -ne 0 ]; then
  exit 1
fi
echo "standards: ALL CHECKS PASSED"
