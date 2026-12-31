<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0234. The owner's folder keeps a signed history beside it, and a change leaves a device once its machine keeps it

- Status: Accepted
- Date: 2026-12-31
- Area: `modules/folder`, `flake-modules`
- Decided by: user, a history in Git of their own ("la cartella diventa un archivio Git solo tuo", 19:32 UTC); its form and the moment a
  change leaves by the session `manager-monados`, by delegation

## Context

- The user refused that two PCs do not stay alike, and wants every advantage of the public repository, and better.
- It wins on these lines:
  - 0194: "a folder, no Git repository", and "the data on one device";
  - 0195: the whole on a stick "and on no server". The user chose "Solo i suoi file + chiavetta" at 16:25 UTC, before this was on the
    table, then "la trasportano senza poterla leggere" at 19:32: a server may carry it sealed;
  - 0196: "Two workstations drift apart: none: one device writes".
- The design: `claude_docs/reports/designs/2026-12-31-the-folder-kept-alike.md`.

## Drivers

1. Resilient: nothing lost, and a way back.
2. Private and secure (principle 16).
3. Essential (principle 10), and no new step for the owner.

## Options

| Option | Resilient | Private and secure | Essential |
| --- | --- | --- | --- |
| Status quo: no history | no way back | yes | nothing |
| **Git beside the folder, signed** | yes (trial, cut at each step) | who signed is known | Git is there |
| Git inside it | yes | the store gets it whole, for every user (trial) | the same |
| jj 0.48 | the same | the same | a program over Git |
| Syncthing | a clash is a second file | no signature; untrusted devices are "beta" | a daemon |

| When a change leaves | Resilient | Essential |
| --- | --- | --- |
| At a commit by hand | yes | a step each time |
| After a minute of quiet | half an edit and a release not tried travel | no step |
| **When this machine keeps it, or it changes nothing for this one** | they stay (trial) | `nh os switch`, typed anyway |

## Decision

- Chosen: as in bold. SHA-256; `refs/monad/folder` for the others, the branch `folder` for the owner.
- Why it wins: driver 1 over no history and over the quiet, 2 over Git inside, 3 over jj and a commit by hand.
- Details: `claude_docs/code/modules/folder.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Git inside | driver 2 | `path.cc` of Nix 2.35.6 | `path:` left `.git` out |
| jj, Syncthing | driver 3 | their docs | many wrote at once |
| A minute of quiet | driver 1 | `sshKeys = { }`, saved before typing, evaluates | edits were never cut short |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A secret enters the history for good | refused before Git reads it | Go test, each form |
| A cut leaves Git locked | the first look after a start | Go test |
| The owner forgets the switch | a notice says what waits | Go test |
| Another version of `devices/<name>.json` | refused by name, the folder stays | Go test |

## Confirmation

- `test-monad-folder`, in `test:unit`.

## Critique

- PENDING

## Consequences

- One-way: the format of the history and of `devices/<name>.json`. The folder stays plain files: another format loses the history at most.

## Revisit when

- Edits for another machine, which leave after two looks, surprise the owner.
