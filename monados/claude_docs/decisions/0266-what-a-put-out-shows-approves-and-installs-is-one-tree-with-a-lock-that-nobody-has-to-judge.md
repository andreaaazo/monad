<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0266. What a put-out shows, approves and installs is one tree, with a lock that nobody has to judge

- Status: Accepted
- Date: 2027-01-01
- Area: `modules/folder`
- Decided by: the session `manager-monados`, by delegation

## Context

- By ADR 0240 what the owner looked at, mended and built were three readings of the folder. This wins on its line by which the servers get what
  the folder makes.

## Drivers

1. Secure (principle 16): after a yes nothing of who had the device reaches a server or a secret.
2. Essential (principle 10): what the owner judges and types, on a bad day.
3. Resilient: typed again, or offline, it ends the work.

## Options

| Option | Secure | Essential | Resilient |
| --- | --- | --- | --- |
| Status quo | each step reads the folder again | a lock to judge | yes |
| **One tree that the program makes** | one thing to get right | yes, or numbers | the same tree again |
| The folder of before, whole | yes | no question | work is lost |

For the lock: shown, nobody judges a hash, and GitHub serves any pull request's commit under our name; `nix flake update monad` on the lock of now
keeps another input as written there (trial); on the one of before, only the release moves `stable`.

## Decision

- Chosen: one tree, its lock made on the one of before. It wins on driver 1; with no network the release of before comes back, and the
  screen says so.
- Details: `claude_docs/code/modules/folder/tree.md`.

| Case | What the tree does |
| --- | --- |
| A lock with the right name and another commit | it is made again |
| A file wanted as it was | its number brings it back, without a key that went |
| A name that a look leaves out | the list is of trees |
| A server elsewhere since the day | both addresses are shown; the steps by hand |
| A change after the yes | the build is of a copy |
| A key that went, in any file | the evaluated users of each server are asked |
| Never | what the device wrote is listed too |

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| One more check at each step | driver 1: each left the next door | the steps were two |
| The last shared change, for a day | driver 2: a mend by hand waits there for `nh os switch` | nobody mended |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The newest release reaches each server that day | one at a time, on trial | `update-remote` |
| Nix calls an old answer the newest | a home of its own | Go test |

## Confirmation

- `TestEachRoadOutOfAPutOut`, in `test:unit`; `folder-put-out`, in virtual machines.

## Critique

- Two critics, 5 and 6 findings, 3 blocking, all taken. The strongest: a key went by what it was, so a thief could write the owner's own there.
  Now the folder of before says whose it is.

## Consequences

- Each answer evaluates the machines again: seconds.

## Revisit when

- The history itself says what of a device counts.
