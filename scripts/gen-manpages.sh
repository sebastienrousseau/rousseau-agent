#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT
#
# Generate rousseau.1 from the compiled binary's own --help output so the
# manpage never drifts from CLI definitions (REPO-STANDARD.md C3).
set -euo pipefail

BIN="${1:-bin/rousseau}"
OUT_DIR="${2:-/tmp}"

if [ ! -x "$BIN" ]; then
  echo "gen-manpages: binary not executable: $BIN" >&2
  exit 1
fi

mkdir -p "$OUT_DIR"
VERSION="$("$BIN" version 2>/dev/null | head -n 1 || echo "rousseau")"
DATE="$(date -u +%Y-%m-%d)"
HELP_TEXT="$("$BIN" --help 2>&1)"

{
  printf '.TH ROUSSEAU 1 "%s" "%s" "User Commands"\n' "$DATE" "$VERSION"
  printf '.SH NAME\nrousseau \\- self-hosted governed AI agent daemon\n'
  printf '.SH SYNOPSIS\n.B rousseau\n[\\fIcommand\\fR] [\\fIflags\\fR]\n'
  printf '.SH DESCRIPTION\n.nf\n'
  printf '%s\n' "$HELP_TEXT" | sed 's/\\/\\\\/g; s/^\./\\\&./'
  printf '.fi\n'
  printf '.SH SEE ALSO\nhttps://rousseau-agent.com\n'
} > "$OUT_DIR/rousseau.1"

echo "gen-manpages: wrote $OUT_DIR/rousseau.1"
