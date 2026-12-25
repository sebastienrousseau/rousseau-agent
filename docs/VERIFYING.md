<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# Verifying Releases, Commits and Tags

Every commit, annotated release tag, release archive checksum and
container image published by `rousseau-agent` is cryptographically signed.

## 1. Verify Git Commits and Release Tags (`KEYS.asc`)

The maintainer's SSH signing keys are published in [`KEYS.asc`](../KEYS.asc)
in git's `allowed_signers` format.

```sh
git config --local gpg.format ssh
git config --local gpg.ssh.allowedSignersFile KEYS.asc
git verify-tag v0.0.18
git log --show-signature -n 5
```

## 2. Verify Release Checksums with Cosign (Keyless OIDC)

Every GitHub release attaches `checksums.txt`, `checksums.txt.sig` and
`checksums.txt.pem` signed via Sigstore Fulcio and Rekor.

```sh
TAG=v0.0.18
cosign verify-blob \
  --certificate checksums.txt.pem \
  --signature checksums.txt.sig \
  --certificate-identity "https://github.com/sebastienrousseau/rousseau-agent/.github/workflows/release.yml@refs/tags/${TAG}" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com" \
  checksums.txt

sha256sum --ignore-missing -c checksums.txt
```

## 3. Verify SLSA Level 3 Provenance

```sh
TAG=v0.0.18
slsa-verifier verify-artifact \
  --provenance-path multiple.intoto.jsonl \
  --source-uri github.com/sebastienrousseau/rousseau-agent \
  --source-tag "${TAG}" \
  "rousseau-agent_${TAG#v}_linux_amd64.tar.gz"
```

## 4. Verify Container Images

```sh
cosign verify \
  --certificate-identity-regexp '^https://github\.com/sebastienrousseau/rousseau-agent/\.github/workflows/container-release\.yml@' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' \
  ghcr.io/sebastienrousseau/rousseau-agent:latest
```
