<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# More lines of the skills whose fault came back, 2027-01-01

- Skill: none; the session `manager-monados` asked for it.
- Commit read: `748e6f5d`.

## Summary

- The manager had said yes to 40 lines since 2026-12-31, by the delegation of ADR 0218. They were measured as the user had
  measured those before: a line goes in once its fault came back in two works, read at their source.
- 26 have two cases: 25 are written, in 22 places, and one is a case to seed. One was there already, one is dropped, 12 wait.
- Each line with its cases, and each that waits: `source/2027-01-01-more-lines-whose-fault-came-back/lines.md`.

## How a line was judged

- As in `2026-12-31-lines-whose-fault-came-back.md`. A pull request still open counts as a source, and is marked.
- A case that only its cure shows, or whose class a reader infers, does not count: its line waits.
- No line that was in a bar is taken out or made weaker: that is the user's alone (`claude_docs/skills/learning.md`).

## What was joined

| Lines | Where | What is lost |
| --- | --- | --- |
| a restored copy undoes a revocation (2); a revocation is tried with who has not heard (15) | the checklist, "Security", one line | nothing |
| what another wrote is hostile until a yes (32); a value of one stops no work of another (38) | the same, one line | nothing |
| a fact that more kinds share (37) | the line on the kind of machine | nothing |
| a line to type is typed by a test (23) | `/implementa`, the line on a step run around the code | nothing |
| the parts left out of a check (21); the linters and the tests of the whole tree (40) | `/implementa`, the line that runs the checks | nothing |

- Two were widened to hold both of their cases: what a unit gives (22) names what it may write too, and what a machine still asks of the
  network (1) names a pinned source beside an address.

## The weight

| File | Words before | Words after |
| --- | --- | --- |
| the checklist | 2998 | 3504 |
| `/implementa` | 1822 | 1908 |
| `/progetta` | 2644 | 2699 |
| `/perf-analizza` | 3151 | 3191 |

- No file has a budget of words for these. The checklist is at 299 lines, under the 300 of a doc.

## What is not proved

- No line was seen to catch its fault: `/revisiona eval` has no case yet. The cases of each line are its seeds.
- Many cases are of `modules/folder/`, written in two days: of a revocation (2, 15), of what root hands over (19), of what others
  write (32, 38). A line may say more of that part than of software.

## To decide

- The 12 lines that wait: the manager session, which decides them.

## Independent critique

PENDING

## Sources

- The reports, ADRs, commits and pull requests that the table names, read on 2027-01-01 with git and `gh` 2.108.0.
- Not verified: no trial was run again.
