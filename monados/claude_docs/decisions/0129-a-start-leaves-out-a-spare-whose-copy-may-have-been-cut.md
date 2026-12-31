<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0129. A start leaves out a spare whose copy may have been cut

- Status: Accepted (0231)
- Date: 2026-12-26
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- md turns a disk back into a spare when the source of its copy fails. It may hold the only copy of the
  last writes.
- ADR 0123 accepts to write over it, "read in the source, not tried". In a VM a start does it with nobody
  there. This ADR wins on that line.

## Drivers

1. What the server does alone is more careful than what a person commands.
2. A disk comes back alone.

## Options

Stories of `cut_test.go`, full of cut copies, on 3 to 5 disks: losses in 100000, counted on 500000.

| Option | Loses the only copy | Comes back alone |
| --- | --- | --- |
| Status quo: every spare | 53 | most |
| Its bitmap alone, blind one look in four | 20 | 12% fewer |
| The places it lists, alone | 13 | 21% fewer |
| **Both** | 7 | 24% fewer |

## Decision

- Chosen: both. Besides ADR 0123, a spare comes back only when it lists no free place (`R`, a disk being
  replaced, is taken: VM), and its bitmap has every chunk marked, as `--add-spare` writes it: md writes its
  own once the disk has a place.
- Any other stays out. The journal says why, then to connect the missing disks or put a new one, and last the
  command that erases it; none when its bitmap fails to read.
- Details: `claude_docs/code/modules/disks/return.md`.

## What is known

- **Seen in a VM** (mdadm 4.6, Linux 6.18.68): a spare that never had a place lists `AA`, with 63 chunks of
  63 marked; a cut copy `A.`, with 1. Each sign can fail:
  - the bitmap says 63 of 63 too on an array just made, or where every chunk was written while a disk was out;
  - a person adds another disk after the cut: it takes the place, and the old one lists `AA`.
- **What is left**, for the user to sign before the first server: both fail at once, and a start erases the
  only copy of a write (VM). In 100000 stories 7 do, 13 if the bitmap is always blind. This is a model, not
  the risk of a server: a third of its stories meet a cut copy at a start, and one in 4900 of these loses.
  Nor does it count who runs the command by hand.

## Rejected

- Status quo, on 1: a start erases such a copy (VM).
- One sign alone, on 1: each was seen to fail (VM). It would win if md kept cut copies apart.

## Risks

- A new mdadm prints other words: the spare stays out, and `disks-spares` fails.
- A person runs the command first: the journal gives it last, a hope.

## Confirmation

- `return_test.go`, with the words of mdadm; `cut_test.go`; `disks-spares`.

## Critique

- The first model never let a cut copy list `AA`, and lost nothing. Accepted: these numbers.

## Consequences

- Some wait for a person needlessly: a spare when the server stopped before its copy began, or when the last
  source of another failed (`A.`); a new disk when the power went as its `replace` began (VM).

## Revisit when

- mdadm or the kernel says that a copy was cut.
