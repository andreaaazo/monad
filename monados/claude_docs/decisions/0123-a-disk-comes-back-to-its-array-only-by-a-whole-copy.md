<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0123. A disk comes back to its array only by a whole copy, with --add-spare

- Status: Accepted (0231)
- Date: 2026-12-25
- Area: `modules/disks`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

`claude_docs/reports/designs/2026-12-25-the-halves-of-the-disks-of-a-server.md` brings a disk back "by
`--re-add`, or a full copy", trusts each number below `raid_disks`, and takes a cut copy for empty.
All three lose data: this ADR wins.

## Drivers

1. Resilient: no write lost in silence.
2. Fail loud (principle 11).
3. A disk comes back alone.

## Options

Random stories, judged by a test blind to the rule.

| Option | No write lost | Fails loud | Comes back alone |
| --- | --- | --- | --- |
| Status quo: `--re-add` | no: `degraded` 0, 65536 sectors differ (VM) | no | most |
| **A. Always `--add-spare`** | yes: 7000000 stories | yes: it stays out | 0 to 5% fewer than B |
| B. Mark every block in the bitmap, then `--re-add` | 748 stories of 700000 lose a write | no: without the marks, the copy is false | most |

## Decision

- Chosen: A. The rule answers `--add-spare`, or why the disk stays out.
- It trusts the numbers 0 and 1, as md gives the others again; for a spare, any. A spare may start as whole
  with no copy: **the rule holds only with a start that names no spare to mdadm**.
- Details: `claude_docs/code/modules/disks/return.md`.

## Accepted losses

Read in the source, not tried; the user confirms both before the first server.

- **The last writes**: a disk dies, the power goes within milliseconds, then the dead disk works again and
  starts without the other. Lost: the writes under way, or in its cache. A UPS removes it.
- **With three disks or more, an unfinished copy**: md turns it back into a spare, its source dies, a stale
  disk starts, and gives a number that the spare lists to another. Lost: the last trace of the newer writes.
  Trusting 0 and 1 only would shut a spare out for good after two replacements.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1, 2 | the VM: md forgets what a disk lacks once its place is taken | md kept it |
| Trust 0 only | 3 | up to 39% fewer come back | the start could not be mended |
| B | 1, 2 | seeds 93, 747: a place taken unmarks | "Revisit when" |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The start names a spare | it reads each role | `test-disks-arrays`, to come |
| A new mdadm numbers otherwise | a VM test, with the unit | a hope until then |

## Confirmation

- `halves_test.go`, `stories_test.go`.

## Critique

- A cut copy may hold the only new writes. Accepted: it comes back only beside a disk that it lists.

## Consequences

- **Disks with nothing of their own wait**, 8 to 31% with two disks, 29 to 58% with more: the disk they ran
  with is out, or has a number above 1 (a return, a `replace`), or the array grew.

## Revisit when

- Disks wait too often. B, with the marks read back, lost nothing in 700000 stories; its VM had two places.
