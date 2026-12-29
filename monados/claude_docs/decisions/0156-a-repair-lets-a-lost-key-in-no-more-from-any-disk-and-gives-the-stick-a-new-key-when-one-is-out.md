<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0156. A repair lets a lost key in no more from any disk, and gives the stick a new key when one is out

- Status: Accepted
- Date: 2026-12-29
- Area: `installer/program`, `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- A PC is lost with its SSH key. A new version refuses that key, yet each older one still lets it in: from the menu, and from
  a disk that is out, which starts alone with the key on the stick.

## Drivers

1. No start lets the lost key in without the owner knowing.
2. No step leaves a server that opens with nothing the owner has.
3. The fewest parts (principle 10).

## Options

For the versions on the disks:

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | no | yes | none |
| The store drops them | a disk that comes back is `foreign`, and keeps its menu | yes | a delete |
| **A floor: no version below a serial stays on a disk in line** | yes, on one that comes back too | yes: after the read back | a file, a step of the seal |

For a disk that is out:

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| A. The screen says so | the owner must remember | yes | none |
| B. New Secure Boot keys | yes | a firmware that refuses them starts nothing | many |
| **C. A new key on the stick, or A without the stick** | yes, but for a copy of the older stick | yes: the old key leaves last | four writes |

## Decision

- The floor, and C. B loses on 2; C at every repair, on 3: good copies of the stick would die for nothing.
- The passphrase is proved before the first write. Then the new version, read back; the new key, added; the stick, written and
  read back; only then every key but these two is dropped.
- A cut leaves the passphrase, and the next run writes the stick again, whatever it holds.
- With no key out, or each disk here, the stick is not touched. Out is each disk not in use, but one that reads as a spare.
- Details: `claude_docs/code/modules/boot/retire.md`,
  `claude_docs/code/installer/program/internal/installation/repair.md`.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A cut in the four writes | the order | `TestRepairCutWhileItWritesTheKeysEndsOnTheNextRun` |
| Half a key on the stick | the next run | `TestRepairWritesAgainAStickThatHoldsHalfAKey` |
| The passphrase changed after the disk went out | the screen says that the older paper opens it | `TestRepairNamesEachDiskThatIsOut` |
| The disk that was out ran last, and wins the first start | the turn goes past it | `test-seal` |

## Confirmation

- `installer-repair`: the old key is refused from each disk.

## Critique

- A spare that is away may hold the system, and was not told. Accepted, blocking: every disk of the server counts.

## Consequences

- A copy of the stick, or a key added by hand, opens the disks in use no more. A copy of the older stick, or the older paper,
  still opens the disk that is out, and lets the lost key in: the screen says so.
