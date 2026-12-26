<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0118. A disk counts as blank only once both its ends were read

- Status: Accepted
- Date: 2026-12-25
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- `join`, `replace` and disko write on what `wipefs`, `blkid`, `isLuks` or `mdadm --examine`
  call blank, and one unreadable sector makes them say so of a full disk (trial): a second
  format, by hand, could erase what the docs promised to keep.

## Drivers

1. Resilient, with no silent fallback (principle 11): not read is never blank.
2. Minimal (principle 10): one rule, in one place.
3. Native before a workaround (principle 8).

## Options

| Option | Not read is never blank | One place | Native |
| --- | --- | --- | --- |
| Status quo | no (trial) | nothing | yes |
| Our commands on a server only | disko still formats (`luks.nix:208`, `btrfs.nix:154`) | in Go | no |
| Trust the exit code of the tools | `wipefs` exits 0, `isLuks` 1 for both (trial) | each call | yes |
| Read the whole disk | yes | one | no |
| Read both ends of each disk, once | not in a partition | one | no |
| **That, then of each place before its choice** | yes, for all these tools read | one | no, in the hooks of disko |

## Decision

1. `monad-disk-readable` reads the first and the last 8 MiB of a device, past the page cache, in
   60 seconds at most, the opening included; any failure stops the command.
2. A format reads every declared disk before it writes the first, then each place before the
   choice of disko on it, on both layouts. `join` and `replace` read the disk, and a leg open
   out of its array.
3. The message says how to use such a disk on purpose, by zeros over it; never for one in use.

- It wins on driver 1 and loses on 3, accepted: the fault is upstream, in util-linux and in disko.
- Details: `claude_docs/code/modules/disks/unread.md`.

## Rejected

- The first three and the fifth lose on driver 1; they win if disko and the tools tell an
  error from blank.
- The whole disk takes hours at each `join` (inferred); it wins if a bad middle passes for blank.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A later tool reads past 8 MiB | twice what they read today | a hope |
| A new place goes without it | a test walks both layouts | `testReadsEachPlaceBeforeItFormatsIt` |
| A read hangs in the kernel | `timeout --signal=KILL` leaves it | `disks-joined`, a suspended device |
| An install stops on a disk it erased | the message gives the command | `disks-joined`: the disk joins after it |

## Confirmation

- `test-disk-readable`, the unit tests of the slice and of `monad-disks`, `disks-joined`.

## Critique

- Strongest objection, of both critics: disko writes the first disk before it reads the second,
  and an install erases before any hook, so "nothing was written" was false. Accepted: every
  disk is read first, and a format says "not formatted". An install still erases first: disko
  has no hook before it, and the owner asked.

## Consequences

- A format stops on one bad disk of many.

## Revisit when

- disko or util-linux tells a read error from a blank disk.
