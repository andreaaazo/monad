<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0135. No message says to take out a disk that another set uses

- Status: Accepted
- Date: 2026-12-26
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

A disk of a server has a part in up to three sets. One array may leave it out while another set keeps its files on it.
ADR 0129 has the journal say, for a spare that stays out, to connect the missing disks "or put a new one": on a spare
that holds the large data too, this takes a disk in use out. This decision wins on that line.

## Decision

- The journal and `monad-disks status` offer a new disk in the place of one that stays out only when:
  - every part of the disk is set aside, or it has a single part;
  - or, once it gave no answer, no set uses it now, and its sets miss no other disk: else it may hold the only copy.
- Otherwise they do not name a new disk; for one set aside, the status says to leave it in, and for which sets.
- Details: `claude_docs/code/modules/disks/status.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Always offer a new disk (0129) | safety: a set in use loses a copy | unit test, with the large data on that disk | a disk had one part |
| Never offer it | a half would stay for good | `status.md`, step 3 | a command erased one leg |

## Confirmation

- `TestStatusNamesEachFault`, `TestReturnAddsASpareOnlyByTheWordOfAWholeDisk`: a case for each branch.

## Critique

- "A mute disk that is dead, but still counts as in use, never gets a new one": rejected. Its btrfs goes on with one
  copy until the next start, which finds it closed: the status then offers a new disk (unit test).
- "A mute disk may hold the only copy of a closed btrfs": accepted; the last line of the second case.

## Consequences

- With a half in one set and files of another on its disk, no step ends it yet: the open points of `status.md`.
