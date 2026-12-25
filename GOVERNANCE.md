<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau -->
<!-- SPDX-License-Identifier: Apache-2.0 OR MIT -->

# Governance

Sebastien Rousseau maintains `rousseau-agent`. Anyone may propose a
change by issue or pull request.

- **Decisions** are made in pull requests and recorded in
  [docs/IMPLEMENTATION-PLAN.md](docs/IMPLEMENTATION-PLAN.md). Changes
  that will be questioned later get an ADR in [docs/adr/](docs/adr/).
- **Merging** into `main` and tagging releases are the maintainer's
  responsibility. Agents prepare branches, signed commits and pull
  requests under [AGENTS.md](AGENTS.md), attributed with `Assisted-by:`.
- **Conduct** is governed by [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Roles and Responsibilities

| Role | Who | Responsibilities |
| :--- | :--- | :--- |
| Maintainer | Sebastien Rousseau ([@sebastienrousseau](https://github.com/sebastienrousseau)) | Reviews and merges pull requests; signs and tags releases; answers issues and security reports ([SECURITY.md](SECURITY.md)); keeps open alerts and issues at zero. |
| Contributor | Anyone | Proposes changes by issue or pull request under [CONTRIBUTING.md](CONTRIBUTING.md) and the DCO ([CLA.md](CLA.md)). |
| Agent | AI assistants working for the maintainer | Prepare branches, commits and pull requests under [AGENTS.md](AGENTS.md); never merge or tag outside standing hygiene policy. |

## Continuity

The project currently has one maintainer (bus factor 1). When a second
maintainer joins, they receive GitHub `maintain` access, a
`.github/CODEOWNERS` entry, their SSH signing key in [KEYS.asc](KEYS.asc),
and co-maintainer access to release packaging channels, and branch
protection moves to require one approving review.
