<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the data step role, 2026-12-24, the fixes

- Skill: `/implementa`
- Commit: written on `59f59903`, which brings the default branch at `4628cd79` into the worktree `.claude/worktrees/data-step-role`
- Review: `.ai-docs/reports/reviews/2026-12-24-data-step-role.md`, "ready with fixes": its findings 1, 2 and 3
- Part: `2026-12-24-implementation-data-step-role-2/critique.md`, the brief and the reply of the mutation trial

## Agreed

- The three fixes of the review, one important and two minor. Its findings 4 to 7 were closed there.
- Level: full, as the review whose findings it fixes.
- The code is `source/fixes.diff` of the review, but for two words of finding 2, below.

## Points

A *run* is one execution of a measurement; a *level*, the median or the mean that stands for some runs; the *step*, the line from one level to another; the *short step*, the one drawn when a difference is too small. A *canvas* is a slide, a cover or a composed page of A4.

| # | Done | Where | Door | Proof |
| --- | --- | --- | --- | --- |
| 1, the short step is for a web page alone | yes, word for word | `tokens/theme/light.tokens.json`, `dark.tokens.json`; `.ai-docs/topics/design/data.md`, "System" | one-way from 1.0.0 | a test holds the two themes to the same words; what they say, a review. Read against the signed drawing of each medium, by the trial and by the author |
| 2, the reason of the gap | yes, with two words changed | `tokens/constraints.json` | two-way | words: a review reads them. The least is still 14 |
| 3, `inkOn` names the row that is missing | yes, word for word | `tokens/contrast_test.go` | two-way | with a state signed on a ground that has no row for the ink of the text, the old code panics and the new one says "no row of text.primary on surface.highlight" |

- **The words of the role now:** "The step from one level to another where the difference holds, and, on a web page, the short one that stops at what the rule asks and the line of a level that no run holds. A level is the median or the mean of the runs it stands for."
- **The migration of the one-way door:** a line of the changelog until 1.0.0, which has the name already, since no release carried the role; then an alias marked `$deprecated` (ADR 0011).
- **Finding 3 comes from #261,** not from this work. It is mended here because this work mended the same fault beside it.
- **The style sheet does not change:** `task generate` was run, and wrote the same bytes.

Docs, beside the sentence agreed:

- `.ai-docs/code/tokens/tests.md`: a ground with no row of the ink is said by its name;
- `.ai-docs/code/tokens.md`, "The constraints": no test reads the words of a `why`. The trial found that the doc said it of the pairs alone.

### Where it differs from what was agreed

- The review had agreed "The step is seen apart from the runs it joins". It is now **"The step is seen apart from its runs, and never melts into them."**
- The step joins two levels, not runs. On a canvas it stands on the axis and touches no run; on a web page the short one leaves the first group and stops before the second. "Its runs" is what ADR 0105 and the docs already say.
- Decided by the session `manager-sessioni-claude`, on the user's delegation: "To decide".

## Mutation trial

A subagent, on its own copies: six faults, and the case of finding 3 with the guard and without it.

| Fault | Result |
| --- | --- |
| the old words of the role, in dark alone | caught |
| "on a web page" taken off the short step, in both themes | survived: a review reads the words |
| "and never melts" → "and melts", in the reason of the gap | survived: a review reads the words, and the doc now says so |
| the gap measured on the raised surface | caught |
| `inkOn` gives the ink of dark for that of Brand | caught |
| the guard of `inkOn` taken out | survived: no signed row reaches it today |
| the case of finding 3, with the guard; then without it | six views name the row; a panic, and one view of twelve reports |

By the author, each in a copy of its own:

- **Seven faults of `inkOn`, all caught:** the guard one place short, and turned round; the ground not compared; another ink; light and dark swapped; dark for Brand; and, with the case of finding 3, the guard that lets −1 through.
- **The faults of before, on the final code:** the 48 of the review of the design and the 28 of the first implementation give the same result, 42 and 24 caught. "Role missing in both, with no guard" names other tests at each run, as its report says. One of the 28, "guard: one place short", needs a longer text to find its place, now that two lookups have the same guard: run so from a copy of the script.

## Surface

None.

## Rollout

- By the merge. No release, no deployment, no product; nothing draws the step yet, so nothing seen changes, and no render or crit is due.
- The checks of the owner, in `armorer/`, each run here:
  - `task test:unit` passes;
  - `jq -r '.color.data.step."$description"' tokens/theme/light.tokens.json tokens/theme/dark.tokens.json` gives the words above, twice;
  - `git grep -c -e '--color-data-step' -- tokens/generated/armorer.css` says 2.
- Signal to go back: one of the three, or CI red on the default branch for these files.
- The default branch is already in the worktree. The canvases are not in it: whoever comes second joins the two, by "Rollout" of the first report.

## Checks

- The fast checks and the unit tests pass, on the final form.
- Only CI can show: the same on its own machine, and the unit tests of the whole repository.

## Verified

- The words of the role in each medium. A web page, and one that is printed: `print-1.png` of the third round of the foundations shows the short step. A slide, a cover and a page of A4: `source/canvas/shape.py` draws a step only where the result holds, and every level in structure.
- The Figma file was read whole, but for the old Brand Book, in the first implementation of this same work. These fixes take nothing from it.

Not verified:

- The step on a page of the product: nothing draws it yet.
- How near the step can come to its runs before they melt, between Lc 0 and 14.5: nobody has looked.

## Way back

Revert the commit. Nothing reads the role.

## Independent critique

- Level: full, as the review whose findings it fixes.
- Critic: none in this run: this work is the fixes of a review "ready with fixes", which no second review follows.
- Trials: one mutation trial, six faults and every changed sentence. Cost: 183,938 tokens, 3.6 minutes.

### Verdicts

The reply gives no gravity; the one here is the author's.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| f2, a test for "on a web page" | Rejected, minor | run again: it passes. `tests.md` leaves the meaning of a role to a review, and a test on three words would hold those and no other | |
| f3, no doc says that this `why` is not read | Accepted, minor, fixed in `code/tokens.md` | run again: it passes | |
| f6, split the lookup to test the guard | Rejected, minor | run again: it passes. With the case of finding 3 the lack of the guard is a panic: the test fails with it and without it, and only what it says changes | |
| "The runs it joins" is false | Accepted, minor, fixed | `print-1.png` looked at; `shape.py` read: the step stands on the axis | |
| "What no test holds, all of it words" does not cover the guard | Rejected, minor | that list is of what the tests leave open in the tokens and in `README.md`, not in the tests | |

### To decide

- **The reason of the gap.** Recommended: "its runs". Offered beside it: the words agreed. **"The step is seen apart from its runs, and never melts into them",** decided on 2026-12-24 by the session `manager-sessioni-claude`, on the user's delegation.

Nothing new is proposed for the skills. The line of the checklist in "Proposal" of the first report still waits for the user's yes.

## Sources

Read on 2026-12-24:

- The review and its `source/fixes.diff`; ADRs 0011, 0105 and 0106; the third round of the foundations of the data, with `print-1.png` and `source/canvas/shape.py`; the docs of the paths, at `59f59903`.
- Tools: Go 1.27.5 and Chrome headless shell 159.0.8154.112, as pinned; the linters of `task --dir .. check`; Python and `jq` of the machine.
