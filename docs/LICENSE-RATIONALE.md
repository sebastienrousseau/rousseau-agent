# Licensing

**Status: from v0.0.18, rousseau-agent is dual-licensed under the
[Apache License, Version 2.0](../LICENSE-APACHE) or the
[MIT License](../LICENSE-MIT), at your option.**

`SPDX-License-Identifier: Apache-2.0 OR MIT`

## Current state (from v0.0.18)

- **Core:** Apache-2.0 OR MIT. `LICENSE-APACHE` and `LICENSE-MIT`
  hold the two texts; `LICENSE` is a copy of the Apache-2.0 text.
  [`NOTICE`](../NOTICE) carries the attribution that Apache-2.0
  section 4(d) asks redistributions to keep.
- **Copyright:** Sebastien Rousseau.
- **Contributions:** Developer Certificate of Origin (DCO), a
  `Signed-off-by:` trailer on every commit, enforced in CI by
  `.github/workflows/dco.yml`. See [`CLA.md`](../CLA.md).
- **Enterprise Edition surfaces** (SSO, audit egress, RBAC + OPA)
  stay runtime-gated by an offline Ed25519-signed licence key, in the
  same binary as the Community Edition. The source licence change
  does not change that design. See [`COMMERCIAL.md`](./COMMERCIAL.md).

## Why

The maintainer chose to align rousseau-agent's licensing with his
other projects that are dual-licensed Apache-2.0 OR MIT.

## History

| Versions | Licence |
| --- | --- |
| v0.0.1 to v0.0.3 | Apache-2.0 OR MIT |
| v0.0.4 to v0.0.17 | Functional Source License, Version 1.1, Apache 2.0 Future License (FSL-1.1-Apache-2.0) |
| v0.0.18 onward | Apache-2.0 OR MIT |

Releases v0.0.4 to v0.0.17 were published under
FSL-1.1-Apache-2.0 and remain under those terms; the `LICENSE` file
at each of those tags holds the text. The move to Apache-2.0 OR MIT
applies from v0.0.18 forward. The analysis that led to the FSL
adoption on 2026-09-06 is in this file's history (commit `34cca49`).

Before the change, the commit history was checked for contributors
whose consent the relicence would need: every commit since the FSL
adoption is by the maintainer, by Dependabot (dependency version
bumps), or by an AI coding assistant working for the maintainer.
