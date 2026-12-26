<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0150. A server says who it is on its screen, and asks the state of its disks at each login

- Status: Accepted
- Date: 2026-12-26
- Area: `modules/disks`, `modules/ssh`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- The owner compares the identity of a new server and finds its address on its screen alone, and has to
  learn that a disk died: the second death takes the data.
- Four slices speak at the same login: the confirmation of a version, the halves of a disk, the clock of
  the scrubs, the state of the disks. Two can ask for a restart.

## Drivers

1. What is said is true now: an old "whole" hides a dead disk.
2. Nobody who has not entered learns more than SSH needs (security).
3. A login never waits long, nor fails, for a disk.
4. One command to copy at a time.

## Options

| Option | True now | Before the login | Login | One command |
| --- | --- | --- | --- | --- |
| Status quo: the owner runs the commands | yes, if they do | nothing | no wait | no order |
| `users.motd`, with all the texts | no, text of the build | nothing | no wait | read before `monad-boot stays` |
| `Banner` of sshd | as written | all of it | no wait | no order |
| A file that a timer writes, with its time | as of its last run | nothing | no wait | yes |
| **Ask the programs at each login, facts on the screen** | yes, or `not known` | identity, addresses, cards, on the screen alone | 6 seconds at worst | yes |

## Decision

- The five rules of `claude_docs/code/modules/login.md`: the screen, the command, the disks, the facts,
  and one owner for each line.
- Why it wins: on 1 over the file, on 2 over the banner, on 4 over the first two. It loses on 3, for a
  few seconds, when a disk does not answer.

## Rejected

- The file of a timer, on 1. It would win if a status took longer than a login can wait.
- `users.motd`, on 1 and 4. The banner, on 2. The status quo: a dead disk stays unseen.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A mute disk holds the login | two seconds each, a pipe of its own | `test-disks-greeting`, programs that hang or do not stop; a real mute disk is not tried |
| `whole` said of what was not read | any answer but the two known ones is `not known` | the same test |
| An address or the identity in the banner | none set | `testShowsWhoTheMachineIsOnItsScreenAlone`, and the VM test of `ssh` |
| A restart asked by a disk loses the version that waits | it comes after the command above | the same test |

## Confirmation

- The tests above, and `disks-scrubbed`, with a disk out.

## Critique

- Of both critics: the file of a timer, with its time, never delays a login and says its age. Rejected:
  a disk that died since would still read whole.

## Consequences

- A slice with a new warning puts it into the status of its program, never into a new line.
