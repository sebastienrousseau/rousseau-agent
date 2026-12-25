#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT
#
# End-to-end release-binary licence verification (P0.14 / C4):
# generates an ephemeral Ed25519 keypair + signed enterprise token,
# builds rousseau with ROUSSEAU_LICENSE_PUBKEYS injected via -ldflags,
# and verifies `rousseau doctor --json` validates the licence cleanly.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$REPO_ROOT"

TMPDIR_WORK="$(mktemp -d)"
trap 'rm -rf "$TMPDIR_WORK"' EXIT

cat > "${TMPDIR_WORK}/gen.go" <<'EOF'
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

func main() {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	payload, err := json.Marshal(map[string]any{
		"sub":      "release-dryrun-test",
		"tier":     "enterprise",
		"features": []string{"sso", "audit_egress", "governance_advanced"},
		"iat":      time.Now().Add(-time.Minute).UTC().Unix(),
		"exp":      time.Now().Add(24 * time.Hour).UTC().Unix(),
	})
	if err != nil {
		panic(err)
	}
	sig := ed25519.Sign(priv, payload)
	tok := base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(sig)
	fmt.Printf("PUB=%s\nTOK=%s\n", base64.StdEncoding.EncodeToString(pub), tok)
}
EOF

eval "$(go run "${TMPDIR_WORK}/gen.go")"
go build -trimpath \
  -ldflags="-s -w -X github.com/sebastienrousseau/rousseau-agent/internal/license.RawKeys=${PUB}" \
  -o "${TMPDIR_WORK}/rousseau-bin" ./cmd/rousseau

ROUSSEAU_LICENSE_KEY="${TOK}" XDG_CONFIG_HOME="${TMPDIR_WORK}/xdg" \
  "${TMPDIR_WORK}/rousseau-bin" doctor --json > "${TMPDIR_WORK}/doctor.json" 2>"${TMPDIR_WORK}/doctor.err" || true

if [ ! -s "${TMPDIR_WORK}/doctor.json" ]; then
  echo "FAIL: doctor --json produced empty stdout; stderr:" >&2
  cat "${TMPDIR_WORK}/doctor.err" >&2
  exit 1
fi

python3 - "${TMPDIR_WORK}/doctor.json" <<'PY'
import json, pathlib, sys
raw = pathlib.Path(sys.argv[1]).read_text(encoding="utf-8")
if "no verification keys embedded" in raw:
    print("FAIL: binary still reports 'no verification keys embedded'", file=sys.stderr)
    sys.exit(1)
rep = json.loads(raw)
checks = {c.get("name"): c for c in rep.get("checks", [])}
tier = checks.get("identity.license.tier", {})
if tier.get("detail") != "enterprise":
    print(f"FAIL: expected identity.license.tier=enterprise, got {tier}", file=sys.stderr)
    sys.exit(1)
print(f"OK: release binary validated signed enterprise licence ({tier.get('detail')})")
PY
