<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0144. A start uses the half of its version, and a choice by hand lasts one start

- Status: Accepted
- Date: 2026-12-26
- Area: `modules/disks`, `modules/boot`
- Decided by: Claude, approved by the manager session, delegated by the user

## Context

When the disks of a server ran apart, mdadm starts the half with the highest counter, and GRUB the version with the
highest serial: they may be two halves, and the start stops. The other half needed disks unplugged.
The design (`claude_docs/reports/designs/2026-12-25-the-halves-of-the-disks-of-a-server.md`) held that a choice in
the menu would not last: false, a reduced array adds one to its counter at each burst of writes (`md.c:2898`, 6.18).

## Drivers

1. No loss: nothing written on the half left out, no file that disappears unseen.
2. The server starts, whatever this code does.
3. The same half at each start with nobody there.

## Options

| Option | No loss | It starts | The same half |
| --- | --- | --- | --- |
| Status quo: mdadm alone | 340 of 990000 starts join two halves of 3 disks (model) | no, when GRUB took the other version | the highest counter, by chance |
| A word of GRUB and a program | yes | yes, mdadm behind it | no: an hour by hand may win |
| The same, and an empty file on the disks chosen | yes | yes | not once the other dies, then returns |
| The same, and a number on them | yes | yes | yes, while the clock holds |

## Decision

- The word, the program and the number.
- GRUB names the disks that hold its version and the one a person chose. The program chooses among those, then
  among all; when it fails, mdadm does.
- The system that started writes `monados/turn` on its own start partitions: its time, when a disk is away; below
  zero, when a person chose it, until `keep`. GRUB takes the highest.
- Details: `claude_docs/code/modules/disks/choice.md`, `claude_docs/code/modules/boot/turn.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1, 2 | the model | servers had one disk |
| No file | 3 | `md.c:2898` | md counted no such write |
| An empty file | 3 | `test-seal`, the disk that died | a dead disk never came back |
| The rule in Bash | 1 | random stories found two holes in the draft in Go | it were one comparison |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The program breaks, hangs or lies | 5 seconds, the unit's checks, mdadm | `test-disks-arrays` |
| The number is not written | the status says it | `test-seal` |
| A clock that lost the time, in both halves | one past the highest; a mark the status reads | `test-seal`, `boot-halves` |
| A restart before it is written | none: the other half is in the menu | none, a limit |

## Confirmation

- `test-disks-arrays`, `test-seal`, `choose_test.go`; `boot-halves` and `disks-halves` in CI.

## Critique

- Both critics: a number that only loses its sign fails at the second disk that dies. Accepted: it became a time.

## Consequences

- No server in use before the status names the half that runs.

## Revisit when

- GRUB can read which half ran last.
