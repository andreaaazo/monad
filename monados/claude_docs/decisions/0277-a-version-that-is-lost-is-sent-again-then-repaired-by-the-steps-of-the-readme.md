<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0277. A version that is lost is sent again, then repaired, by the steps of the README

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/nix`, `modules/health`
- Decided by: the manager session, on the user's delegation

## Context

- ADR 0208 says of a version that is not whole: the unit "names `--repair`, which needs a network". This one wins on that
  line. `--repair` exits 0 and mends nothing once Nix does not know the path, and fails for one that the server built, once
  its recipe is collected (trials).
- Since the weekly cleanup waits for the unit, a fault that is not mended fills the disk.

## Drivers

1. Resilient (design characteristics): each step ends the fault it is for.
2. Transparent: who enters reads what is lost, and that nothing is deleted.
3. Essential (principle 10).

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | no (trials) | no: one message for each state | yes |
| The commands in the message | as the steps, until one is wrong: a server keeps its text | past the width of a terminal (trial) | more code |
| **The names in the message, the steps in `README.md`** | yes, in a scratch store | yes | yes |

## Decision

- The unit names each version lost, once, on a line of its own, or says that the database does not read, and sends to
  `README.md`, "A Version That Is Not Whole".
- There: the version sent again, `--repair`, a restart; an older one given up. With no database, the system is written
  again while the server is off: on one that runs, Nix deletes each path in use before it puts it back (`addToStore`).
- The greeting says under each failed unit what it is for.
- It loses a link to open.
- Details: `claude_docs/code/modules/nix/leftovers.md`.

## Rejected

| Option | Loses on | Evidence |
| --- | --- | --- |
| To ask again at each switch | 1: it ends in error, and `nh os switch` stops before the profile | `nixos.rs`, read |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A step that does not work on a real server | each is that of an update or a repair already tested | the two together: not tried |

## Confirmation

- `test:host`; `testFindsInTheReadmeWhatMendsAVersionThatIsNotWhole`.

## Critique

- Two critics. The strongest: the database moved away under a running server lets Nix take glibc away for a moment, and a
  collection would delete the system. Accepted: the repair of the installer, with the server off.

## Consequences

- A lost version in the start menu stays there until the next update.
