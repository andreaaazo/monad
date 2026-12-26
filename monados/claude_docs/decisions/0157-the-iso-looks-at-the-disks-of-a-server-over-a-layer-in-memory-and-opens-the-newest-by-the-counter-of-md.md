<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0157. The ISO looks at the disks of a server over a layer in memory, and opens the newest by the counter of md

- Status: Accepted
- Date: 2026-12-26
- Area: `installer/program`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- `installer enroll`, and the opening and the repair after it, start from a server with a disk dead or
  left behind. A wrong disk opened for real writes on the only good copy, or makes a second half.

## Drivers

1. Nothing is written on a disk before the owner reads which ones are used.
2. The copy that was written last is used, or the owner says so.
3. The least code that a server does not run too.

## Options

| Option | Writes before the screen | Knows the newest |
| --- | --- | --- |
| `mdadm --assemble --run`, as the start does | yes | md picks, and may take a half |
| Open with `--readonly` | none, if each program keeps it | yes, but the journals are not replayed |
| `monad-disks` of the server | none | yes, but it needs a server that runs |
| **A snapshot of `dmsetup` in memory, then `mdadm --examine`** | none | yes, as the server would find it |

## Decision

- The rules of `claude_docs/code/installer/program/internal/installation/opened.md`: events alone tell the
  newest, since a clock without its battery says any date, and what they cannot tell is asked.
- It loses on 3, a second reader of md: `monad-disks` would win if it took its layout from the labels.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A disk that does not read, or is not here, held the newest copy | asked before a disk is opened | `TestEnrollTellsWhatItUsesAndAsksWhenAnotherMayHoldMore` |
| A trim reaches a disk that the server opens without discards | `nodiscard` on each mount | `TestEnrollLooksOnMemoryThenOpensTheServerThatWasWrittenLast` |

## Confirmation

- The tests above and those of `internal/mirror`; `installer-cut-start`, on a real server.

## Critique

- Of both critics: a lone copy that counts another as present is not proven the newest. Accepted: it asks.
