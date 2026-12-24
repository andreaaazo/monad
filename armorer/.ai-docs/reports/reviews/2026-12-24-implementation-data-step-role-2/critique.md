<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the data step role, 2026-12-24, the fixes: the trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-data-step-role-2.md`. It holds, word for word, the brief and the reply of the mutation trial, but for the paths of the machine and the level of the headings: `<worktree>` is the worktree of the work, `<trial>` a scratch folder, `<pinned>` the program that runs a command with the pinned Go and browser. The verdicts are in the report.

## Brief M

You run a mutation trial on a change that is not committed yet. You change nothing in the working tree.

The work: the uncommitted diff of the git worktree `<worktree>` (`git diff HEAD` there; the same text is in `<trial>/change.diff`, 124 lines). It changes the words of one colour role in both themes, the reason of one least gap, a lookup in a helper of the tests, and two docs. It answers findings 1, 2 and 3 of `armorer/.ai-docs/reports/reviews/2026-12-24-data-step-role.md`: read those three findings alone, for what was asked.

Read first, in `armorer/` of that worktree: CLAUDE.md, .ai-docs/principles.md (principle 4), "Tests" and "Design system" of .claude/skills/revisiona/checklist.md, .ai-docs/code/tokens/tests.md, .ai-docs/topics/design/data.md, ADRs .ai-docs/decisions/0105-*.md and 0106-*.md, then the diff.

Do:

1. Copy `armorer/` of the worktree whole (`cp -a`) into new folders under `<trial>/`. Work only there; one fresh copy, or one restored and checked, for each fault.
2. Make four to six small faults, one at a time, in what the diff touches: a value changed, a condition inverted, an element left out. Choose those you think most likely to happen in real use and least likely to be seen, in the data, in the changed tests and in what the changed tests read. After a fault in the data, write the generated files again as `task generate` does (`go run ./cmd/generate tokens generated/neutral.tokens.json`, then `generated/armorer.css`, each printed to standard output).
3. For each, run the unit tests: `<pinned> go -C <your copy> test -count=1 ./tokens ./cmd/generate ./internal/...` (`pinned` runs a command with the pinned Go and browser). Run one control with no fault first: it must pass. Run copies at the same time, at most four, so that the whole takes about a minute.
4. Then compare each sentence that the diff changes, in the words of the role, in the reason of the gap and in .ai-docs/, with the ADRs, the code and the signed drawings of `.ai-docs/reports/systems/2026-12-24-data-foundations-3/` (`source/src/data.css`, `source/canvas/system.css`, `source/canvas/shape.py`), in each medium: a web page, a web page that is printed, a slide, a cover, a composed page of A4.

Return, in under 500 words: a table with each fault (file, the exact edit), the tests that failed or "survived"; for each survivor, whether a test at this level could catch it, and which; then each sentence that is wrong, with the command that shows it. Evidence that anyone can rerun, no opinion. No WebFetch, no long test, nothing written outside your folder, no git command that writes. Never open the code, tests or data of `apca-w3` or `SAPC-APCA`, nor `../assets/` of the repository.

## Reply M

The control passes, and both generated files are in line. Of 6 faults, 3 were caught and 3 survived. One changed sentence is wrong: the reason of the gap. The worktree is unchanged (`git diff HEAD` still equals `change.diff`).

To rerun, in `<trial>/`: `./trial.sh f1` (to `f6`, `p1`, `p2`). It needs no folder of that name. Edits are in `edit.py`, results in `<name>.log`. I deleted the copies.

#### Faults

| | File | Edit | Result |
| --- | --- | --- | --- |
| f1 | `theme/dark.tokens.json` | the old words put back, in dark only | `TestRolesMeanTheSameInBothThemes` |
| f2 | both themes | "and, on a web page, the short one" → "the short one" | **survived** |
| f3 | `constraints.json` | "and never melts" → "and melts" | **survived** |
| f4 | `constraints.json` | `on` of the step: `surface.page` → `surface.raised` | `TestGapsAreTheSignedOnes`, 12 views |
| f5 | `contrast_test.go`, `inkOn` | third result `.brand` → `.dark` | `TestPairsAreTheSignedOnes`, the 2 Brand sheets |
| f6 | `contrast_test.go`, `inkOn` | `if place < 0 {…}` removed | **survived** |

**Check of finding 3**, with its row on `surface.highlight` added:
- **p1, guard in place:** the 6 sheet views say "no row of text.primary on surface.highlight". There is no panic.
- **p2, guard removed:** `index out of range [-1]`, and only 1 of the 12 views reports.

#### Could a test at this level catch the survivors?

- **f2: yes.** A test could ask that the description has "on a web page" before "the short one". `TestSetsAndModifiersAreDescribed` already does this for "then light". `tests.md` leaves the meaning of a role to a review.
- **f3: only by a literal copy of the `why`.** `tests.md` never mentions `why` (`grep -n why` finds nothing), and `tokens.md:79` says "No test reads its words" for `contrast.json` alone.
- **f6: yes, if the lookup is split from `t`.** For example, a function that returns the row and a bool, asked for `surface.highlight`, wants false. Today no signed row reaches the guard.

#### Sentences

**Wrong: `constraints.json`, "The step is seen apart from the runs it joins…"**. These are the exact words that finding 2 decided.

- **Slide, cover, A4:** the step touches no run. It stands on the axis, between the lines of the levels. `python3 -I px.py` gives:

  | Drawing | Last run ends at | Step columns |
  | --- | --- | --- |
  | `slide-holds.png` | 1147 | 1180–1187 |
  | `sheet-two.png` | 345 | 362–365 |
  | `cover-holds.png` | 421 | 470–481 |

- **Web page, also printed:** the short step leaves the first group and ends in a cap, before the second. `print-1.png` shows it, and so does `grep -n 'class="cap"' source/src/figure.mjs`. The text of that same page says "a step joins the two medians".
- The role's own words say "from one level to another". So "joins" is true only of a step that holds, on a web page. ADR 0105 limits this gap to "On the page"; the `why` names no medium.

**True, each checked:**

- **The words of the role:**
  - Web page: `node src/src/held.mjs` finds a step only where the result holds and a short step only where it is "too little" (70 and 7 drawn, no mismatch; 11 cases that the drawing refuses were skipped).
  - Printed page: `print-1.png` shows the short step.
  - Slide and cover: `px.py` finds no step in `slide-too-little.png` and `cover-unclear.png`.
  - Slide, cover and A4: `shape.py:274` draws a step only `if holds`.
- **`data.md`, the new item:** a canvas draws every level in structure (`shape.py:273`, `system.css` `.tie, .level`). ADR 0105 line 42 names no medium for the short step.
- **`tests.md`, the new sentence:** shown by p1 and f5.

**Beside the diff:** the unchanged line of `tests.md`, "What no test holds, all of it words", does not cover f6. That guard is code, and no test holds it.
