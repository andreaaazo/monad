<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0147. A restart tries a new version once, from every disk, and the next one goes back

- Status: Accepted
- Date: 2026-12-26
- Area: `modules/boot`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- ADR 0078 confirms a version twice: running, and after its restart. The guard (0096) covers the
  first alone: one that did not start stayed.
- It wins on a line of 0096, "a flag on one disk that GRUB erases first": that disk can die, or come
  back old. During a trial alone it wins on 0112, which stops a panic after the unlock.

## Drivers

1. Resilient: with nobody there, the server ends on a version that started.
2. One truth on the disks (principle 9).
3. Essential (principle 10).

## Options

| Option | 1. Resilient | 2. One truth | 3. Essential |
| --- | --- | --- | --- |
| Status quo: one confirmation | what does not start stays | yes | nothing |
| A flag on one disk | lost with it | yes | one write |
| The trial on every disk, its word on each | any disk left tries it, or knows | a word for each copy | a loop in GRUB |
| A count of starts | several failed starts | a number | arithmetic GRUB 2.14 lacks |

## Decision

- Chosen: `monados/trial/`, signed as a slot, with the next serial; in it `tried`, a block of GRUB's
  environment, the only file not signed.
- GRUB starts the trial when its serial is above every slot and no copy says `tried=1`. First it
  writes that on each copy, and reads it back: a disk that does not take it starts no trial.
- The trial carries the guard of the version before, and names it (`monad.base=`): the guard keeps
  that one, and counts from the kernel's start.
- During a trial a panic restarts, once: then 0112 as it is.
- The second confirmation, by the rule of the first, writes it for good and removes the trial. A
  higher serial voids one on a disk that was out.
- It wins on driver 1, and loses on 3, for some 40 lines of GRUB.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| A flag on one disk | driver 1 | that disk dies in the trial | a server had one disk |
| A count of starts | driver 3 | `grub-core/commands` | one start proved little |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Who writes the partition changes `tried` | it allows or stops one signed trial | Secure Boot, by hand |
| A good version that nobody confirms leaves at a power cut | who enters reads it | `update-restarted` |

## Confirmation

- `test-seal`; `update-restarted`: a trial left, in panic, stuck, whose disk dies, confirmed.

## Critique

- The server calls settled a trial still open, or dead. Right: `stays` now reads the guard and who
  waits, and a write for good drops every root.

## Consequences

- An update of a server is four steps, each ending with the command of the next.
- Only the start comes back, never the data, which the version before may not read.

## Revisit when

- The disks get snapshots before an update.
