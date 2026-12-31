<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0185. A workstation keeps `~/.ssh` of the home, and only the user opens it

- Status: Accepted
- Date: 2026-12-31
- Area: `roles`, `modules/persistence`
- Decided by: user

## Context

- A reboot empties the home but for the directories the user names. The keys that `ssh-keygen` makes on a PC went with
  it: the steps of a server had two commands against it.
- The user decided, 2026-12-31: a workstation keeps `~/.ssh`, at mode `0700`; a server never does. Accepted with it: what
  an intruder writes there stays too.
- What is left to choose is how a kept directory gets its mode.

## Drivers

1. Secure (principle 16): the smallest permission, whatever made the folder.
2. Essential (principle 10): the least schema for one present use.

## Options

| Option | 1. Secure | 2. Essential |
| --- | --- | --- |
| Status quo: a link typed after each reboot | as `ssh-keygen` made it | nothing in the code, two commands by hand |
| `~/.ssh` in `directories` | no: `0755`, impermanence's default (pinned source) | one line |
| A second list, `private` | `0700`, set at each boot | one option, one value |
| A mode for each directory, as impermanence has | any mode, a wrong one too | a field for one use, and each reader of the list changes |
| Every kept directory at `0700` | yes | no option, but it undoes the modes the user chose |

## Decision

- Chosen: `monad.persistence.users.<name>.private`, which the role workstation alone fills, with `.ssh`.
- The mode is written once, in the line of `systemd-tmpfiles` that already gives the owner: it holds for a folder that
  the installation, a switch or the user made.
- Why it wins: driver 1 over `directories`, driver 2 over a mode for each. It loses on driver 2 to `directories`,
  accepted: one option buys the mode.
- Details: `claude_docs/code/modules/persistence.md`, `claude_docs/code/modules/users.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | the choice of the user | the steps of a server | the user wanted no key on a PC |
| In `directories` | driver 1 | `defaultPerms` of impermanence | the `0700` of the home were guard enough |
| A mode for each | driver 2 | `directories` has four readers | a second mode were needed |
| All at `0700` | driver 2 | the VM test keeps a `0750` | no folder were shared |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| An intruder with the rights of the user leaves a `ProxyCommand` in `~/.ssh/config`, run at each `ssh` | none: accepted by the user | none |
| A server gets the folder | only the role fills the list | the unit test of the three roles |

## Confirmation

- `testKeepsTheSshFolderOnAWorkstationAlone` and `testKeepsAPrivateDirectoryThatTheUserAloneOpens`; the VM test
  `persistence`: the file and the mode after a reboot that follows a `chmod 755`.

## Critique

- The strongest objection: impermanence has a mode, and its example gives `.ssh` `0700`. Rejected: it holds only for a
  folder that impermanence makes.

## Consequences

- The way back leaves the folder on `@home`, out of sight: nothing is lost.
- The switch that brings this hides under the mount what `~/.ssh` holds then (`mount.8`), and fails on a link: no real
  workstation exists.
