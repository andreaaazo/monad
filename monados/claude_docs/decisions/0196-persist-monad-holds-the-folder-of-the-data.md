<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0196. On a workstation `/persist/monad` holds the folder of the data, and no copy of the code

- Status: Accepted
- Supersedes: 0161
- Date: 2026-12-31
- Area: `installer`, `modules/nix`
- Decided by: user, relayed by the session `manager-monados` ("Si, ci stanno i dati"); what the ISO holds by that session, on the
  user's delegation

## Context

- The user had put the repository in `/persist/monad`: the installer wrote the host's files there, to be committed, and its last
  screen tied the copy to GitHub by five commands, with ADR 0161 for the files that the archives leave out.
- With ADR 0194 nothing is committed.

## Drivers

1. Essential (principle 10).
2. Single source of truth (principle 9): one folder of the data.
3. Reversible (principle 17): the format of the disks stays.

## Options

| Option | Essential | One source | Reversible |
| --- | --- | --- | --- |
| Status quo: the code there | 64 MiB, and steps with no use | the folder needs another place | same disks |
| **The folder there** | the copy, its Git and its steps go | yes | same subvolume |
| Both, the folder in `/persist/nodes` | both | yes | a new folder to keep |

## Decision

- Chosen: `/persist/monad` of a workstation is the folder, `0700`, of its person; a server gets its own host alone, for the `scp`
  that brings it to the PC.
- The ISO is built from the folder. `iso` holds the people and no host, `iso-<host>` that host too, so the whole is in clear on
  the PC alone: a new PC takes the rest from the encrypted copy, after its first login.
- A workstation updates by `nh os switch --update`, from the lock of that folder, so from releases alone, as the user wanted when
  they refused the folder of the repository. A server names no flake.
- It wins on two lines of 0159: the copy on the machine, and what the person writes back. The limit of 64 MiB stays, on the source in the
  ISO.
- Why it wins: driver 1 over both others.
- Details: `claude_docs/code/modules/nix.md`, `claude_docs/code/installer.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | nothing on a machine reads the code there | each owner wrote code on each machine |
| Both | driver 1 | two places to explain | the same |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A step on the screen names a file of the code there | each such text names the page of the release | unit test of `modules/disks` |
| Two workstations drift apart | none: one device writes | a hope |

## Confirmation

- `iso` and `installer-workstation`: what `/persist/monad` holds.

## Critique

- The first draft put the whole folder in clear on the ISO's stick, which its owner is told to keep: blocking. Accepted: the people,
  and one host at most.

## Consequences

- Who writes code clones it where they like.

## Revisit when

- A second workstation exists.
