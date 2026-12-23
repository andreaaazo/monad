<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0066. A release of monadOS holds no file, and an ISO is built from `stable`

- Status: Accepted
- Date: 2026-12-23
- Area: `release`
- Decided by: user

## Context

- The ISO passes the 2 GiB of a file of a GitHub release (ADR 0064), so `stable` stops, and no
  machine gets an update.
- The user: the release keeps its tag, its notes and `stable`; CI still builds and tries the
  ISO, of any size; a private server will hold it, later. Where it comes from until then:
  "Costruita da stable (Recommended)".
- The design: `claude_docs/reports/designs/2026-12-23-the-release-without-the-iso.md`.

## Drivers

1. Resilient: no limit stops the updates, and a person can still get an ISO.
2. Verifiable: what a person starts is what CI tried.
3. Secure, principle 16: no permission without a need.
4. Essential, principle 10.

Constraint: no file in the release.

## Options

Where an ISO comes from:

| Option | 1. Resilient | 2. Verifiable | 3. Secure | 4. Essential |
| --- | --- | --- | --- | --- |
| Status quo: in the release | stops at 2 GiB (`about-releases.md`) | attested, the very file | two writes in ISO, a read in Publish | an upload each merge |
| Built from `stable` with Nix | any version, 16 minutes on a runner | the same recipe (evaluated), a new build | none | one command |
| The artifact of the run | gone after 14 days | attested, the very file | two writes in ISO | an upload each merge |
| An image on ghcr.io | any version | attested | a write of packages | a client more |

## Decision

- Chosen: built from `github:andreaaazo/monad/stable?dir=monados#iso`. CI keeps and signs none;
  the job ISO only runs `test:iso`.
- Why it wins: drivers 3 and 4, and any version on 1. It loses on 1 without a PC with Nix,
  accepted by the user: older releases keep their ISO.
- Invariant 7 of ADR 0023 stays: GitHub signs the tag and its commit (`gh release verify`), also
  with no file (tried on `actions/attest` v4.2.2). The attestation also tied the commit to
  `main`: `choose` now takes only the runs of a push.
- Details: `claude_docs/topics/release.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | about 97 MiB too many (ADR 0064) | the ISO shrank for good |
| The artifact | drivers 3, 4 | `monados.yml` | no PC had Nix |
| ghcr.io | driver 4 | inferred | no server came |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| No PC with Nix for a repair | the steps say to keep the stick | a hope |
| The ISO fills the runner, with no size shown before | none | the job ISO fails |
| The job ISO goes, and nobody tries the installer | a rule of `tools/maps` on the whole job | seen red on four breaches |

## Confirmation

- That rule; `release:publish` on the immutable releases.

## Critique

- Two critics, in the design: `choose` took the runs of a fork whose branch is `main`; accepted.

## Consequences

- ADR 0065 is deprecated once the job ISO reads no size.
- An immutable release takes no file later.

## Revisit when

- The private server exists.
