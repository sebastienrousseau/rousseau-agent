#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT
#
# Generate or audit GitHub release notes for rousseau-agent against the
# global release invariants (AGENTS.md section 3 / REPO-STANDARD.md C4):
#   - Title: "rousseau-agent <VERSION>" (no leading 'v')
#   - Zero em dashes (U+2014) in title or body
#   - Sections: Highlights, What's Changed, Checksums, Full Changelog
set -euo pipefail

PROJECT="rousseau-agent"
REPO="sebastienrousseau/rousseau-agent"

usage() {
  cat <<'EOF'
Usage:
  scripts/release-notes.sh --verify <tag>
  scripts/release-notes.sh --generate <tag> <prev-tag> <checksums-file> <highlights-file>
EOF
  exit 2
}

verify_release() {
  local tag="$1"
  local version="${tag#v}"
  local expected_title="${PROJECT} ${version}"
  local json name body

  json="$(gh release view "$tag" -R "$REPO" --json name,body)"
  name="$(printf '%s' "$json" | jq -r '.name')"
  body="$(printf '%s' "$json" | jq -r '.body')"

  local failed=0
  if [ "$name" != "$expected_title" ]; then
    echo "FAIL: release title is '$name', expected '$expected_title'" >&2
    failed=1
  fi
  if printf '%s\n%s' "$name" "$body" | grep -q $'\xe2\x80\x94'; then
    echo "FAIL: release title or body contains an em dash (U+2014)" >&2
    failed=1
  fi
  for heading in "## Highlights" "## What's Changed" "## Checksums" "**Full Changelog**:"; do
    if ! printf '%s' "$body" | grep -qF "$heading"; then
      echo "FAIL: release body missing required section '$heading'" >&2
      failed=1
    fi
  done
  if [ "$failed" -ne 0 ]; then
    exit 1
  fi
  echo "OK: release $tag matches global release invariants ($expected_title)"
}

generate_notes() {
  local tag="$1"
  local prev="$2"
  local checksums="$3"
  local highlights="$4"

  local changes
  changes="$(gh api -X POST "repos/${REPO}/releases/generate-notes" \
    -f tag_name="$tag" -f previous_tag_name="$prev" --jq '.body' \
    | sed -n '/^## What'\''s Changed/,/^\*\*Full Changelog\*\*/p' \
    | sed '$d' \
    | sed 's/—/-/g')"

  printf '## Highlights ⭐️\n\n'
  sed 's/—/-/g' "$highlights"
  printf '\n%s\n\n## Checksums\n\nSHA-256 of every asset attached to this release:\n\n```text\n' "$changes"
  cat "$checksums"
  printf '```\n\n**Full Changelog**: https://github.com/%s/compare/%s...%s\n' "$REPO" "$prev" "$tag"
}

[ $# -ge 2 ] || usage
case "$1" in
  --verify)
    [ $# -eq 2 ] || usage
    verify_release "$2"
    ;;
  --generate)
    [ $# -eq 5 ] || usage
    generate_notes "$2" "$3" "$4" "$5"
    ;;
  *)
    usage
    ;;
esac
