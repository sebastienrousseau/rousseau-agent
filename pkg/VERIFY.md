<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# Verifying Packaged Artifacts

Every packaged release (`.tar.gz`, `.zip`, `.deb`, `.rpm`, Homebrew, AUR,
Nix) builds from signed Git tags verified against [`KEYS.asc`](../KEYS.asc)
and attaches cosign signatures plus SLSA L3 provenance.

See [`docs/VERIFYING.md`](../docs/VERIFYING.md) for the complete
step-by-step verification commands and [`docs/packaging.md`](../docs/packaging.md)
for offline maintainer build instructions.
