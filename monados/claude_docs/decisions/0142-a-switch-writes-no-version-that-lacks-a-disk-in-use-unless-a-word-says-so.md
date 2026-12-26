<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0142. A switch writes no version that lacks a disk in use, unless a word says so

- Status: Accepted
- Date: 2026-12-26
- Area: `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- A version from before a `join` starts without the disk, and its data stay unmounted (VM).
- `nh os rollback` wrote such a version at once, as the way back by hand (ADR 0078).
- The conditions of the delegate: never stop the guard, nor the start menu; only what a person types, before it
  is written; one word lets it through; so do disks that do not read, with a warning.

## Drivers

1. The data stay in use: Resilient, a design characteristic.
2. The way back stays open: a broken version is worse than an unmounted set.
3. Essential (principle 10).

## Options

| Option | 1. Data in use | 2. Way back | 3. Essential |
| --- | --- | --- | --- |
| Status quo: a warning at the `join` | no: read months before | open | nothing |
| **A. `monad-boot confirm`, of the version that started, refuses** | yes, for each write | open, by one word | a command in each slice, one file in `/run` |
| B. A check of the chosen version before each switch (`preSwitchChecks`) | not by a version with no such check | shut for `nh os test` too | one line |
| C. The start menu hides such a version | yes | shut, when the newest does not start | GRUB reads the disks |

## Decision

- Chosen: A. `confirm` asks `monad-disks missing-from` which disks in use the version to write does not declare,
  and exits 65 with their names.
- In use: a set holds it now, and the version that started, the one that runs or one written since declares it: no
  other disk is open.
- The word, `sudo monad-boot without <disk>...`, serves one write, until a restart. Other checks stay.
- `nh os boot --install-bootloader` checks nothing.
- It wins on driver 1 over the status quo and B, on 2 over C, and loses on 3, accepted.
- Details: `claude_docs/code/modules/boot/confirm.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1 | `disks-grown`, the version before | no disk were ever added |
| B | 1 | `$1` runs its own checks (`pre-switch-check.nix`) | each version shipped the check |
| C | 2 | the first condition | a start never failed |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The newer one is broken, and the refusal keeps it | the word, whole in the message | `TestTheWordServesOneVersion`, `update-running` |
| The disks do not read | a warning, then it goes on | `TestDisksThatDoNotReadStopNoVersion` |
| A dead disk still in the server counts as in use | the message: take it out | none |

## Confirmation

- `disks_test.go`, `missing_test.go`; `update-running`, with one disk fewer.

## Critique

- "A server started from an older entry writes that version unasked": true, and kept (the delegate decided): no
  set holds the disk then.

## Consequences

- To go back past a new disk takes one more command.

## Revisit when

- A test of a version gets its own slot (increment 4).
