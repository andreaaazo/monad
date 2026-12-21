<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0042. The tooling of the monorepo checks the program of the disks slice; the line of ADR 0039 means no other slice adapted

- Status: Accepted
- Date: 2026-12-20
- Area: `modules/disks`
- Decided by: user

## Context

ADR 0039 says that the increments of the server's disks "touch only `modules/disks/`".
The design `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server-3.md` gives
the slice a program in Go, `monad-disks`, whose lint and tests must run in the fast
checks and the unit tests (principle 14), wired in `Taskfile.yml`, `scripts/test/unit`
and the scope of Renovate, outside the slice. This ADR wins on that line of 0039. Asked
how to proceed, the user chose "Go, e collego i controlli (Recommended)" on 2026-12-20.

## Drivers

1. Verifiable, principle 14: what the PC and CI run is the same, and a program is linted
   and unit-tested.
2. Modular, principle 1: no other slice adapted to the server before its spec.

## Options

| Option | Verifiable | Modular |
| --- | --- | --- |
| Status quo: the line read as written | no Go program can be checked | yes |
| Go, the tooling wired outside the slice | lint and `go test` on the PC and in CI | yes: tooling, no slice |
| Bash inside the slice | shellcheck, no unit level | yes |
| Go, not wired | tests only in its Nix build, in CI | yes |

## Decision

- Chosen: Go, wired. ADR 0039's line reads "no other slice adapted to the server"; the
  tooling of the monorepo may change to check the slice's program.
- Why it wins: on driver 1, with driver 2 kept.
- Details: the design above, choice 6.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Bash | driver 1 | Bash rejected for the installer, with no types (`claude_docs/code/installer.md`) | the program had no decision to test |
| Go, not wired | driver 1 | principle 14 | never |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The wiring misses the new module | the fast checks list it | `task --dir .. check` lints it |

## Confirmation

- `task --dir .. check` and `task --dir .. test:unit` run the program's lint and tests.

## Critique

- `claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server-4.md`: no
  finding against the wiring; finding 11 asks the plan to name it whole, with the
  outputs that build the program and the time of the CI job.

## Consequences

- Increment B touches `Taskfile.yml`, `scripts/test/unit` and the Renovate scope.

## Revisit when

- The monorepo checks every Go module without a list.
