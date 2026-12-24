<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of one ink in print, 2026-12-24

- Skill: `/implementa`
- Commit: 6dc9730
- Review: `.ai-docs/reports/reviews/2026-12-24-one-ink-in-print.md`, "ready with fixes": its findings 1 to 7
- Part: `2026-12-24-implementation-one-ink-in-print-3/critique.md`, the brief and the reply of the mutation trial

## Agreed

- The seven fixes of the review: four important, three minor. They change what `README.md` gives to copy, and the tests that hold it. The style sheet does not change.
- Level: full, as the review whose findings it fixes.
- The text agreed was not enough. Followed to the letter it broke two promises, so four things were added to its words: see "Added to the text agreed".

## Points

*The part*: a piece of a page with a ground and an ink of its own, the `.part` of `README.md`. *A layer*: a group of rules in CSS; a rule outside every layer wins over one inside. All doors are two-way.

| # | Done | Where | Proof |
| --- | --- | --- | --- |
| 1, the part keeps its ground | yes | `README.md`, the block `.part`; `CHANGELOG.md` | the browser test wants `exact` on paper. Seen to fail on the block of before |
| 2, a dark part sets its states | yes, and wider | `README.md`, "On paper" | words: a review reads them. Printed: `source/print.py` |
| 3, a state of the product wins | yes, by the layer `armorer.paper` | `README.md`, both rules | the browser test: a second part sets its own error, and a product sets one on `:root` beside the lines of a PDF. Seen to fail on the rules of before |
| 4, half of a test cannot vanish | yes | `tokens/browser_test.go`, `checkEachWay` | it wants 24 combinations that differ, 12 of them in `@layer app`. Seen to fail with half of them written twice |
| 5, the advice for a PDF | yes, and clearer | `README.md` | a test holds the layer, the places and the lines to the words. Seen to fail before them |
| 6, "on a sheet" | yes, word for word | `README.md`, "Foundations" | words |
| 7, the conditions of the rules | yes | `tokens/sheet_test.go`, `TestReadmeRulesHoldUnderTheseConditionsAlone` | seen to fail on the block of before, and on one for colour printers alone |

### Added to the text agreed

| What the text agreed did | Now | Why it is not a new choice |
| --- | --- | --- |
| It said "after the link" of the lines of a PDF alone. With the rule of the part before the link, those lines do nothing: `armorer.paper` becomes the weakest layer | "After the link, this rule…", held by a test | it completes finding 3 |
| It asked the part for its four states "beside" its ink. Who did so printed them in colour, and the four lines of the rule never acted | the states go inside `@media screen`; in the document of the slides, for every medium | one ink on a printed page is the choice of the user (ADR 0050), and so are the colours of a slide (ADR 0054) |
| It named the ink `--color-text-primary` alone. Without `color`, the plain words stay dark on the kept navy | the part sets `color` too | it completes finding 2 |
| "The four lines that hold `light-dark()`": 29 lines hold it | "the lines of the four states that hold `light-dark()`" | it completes finding 5 |

Docs: `.ai-docs/code/tokens.md`, `.ai-docs/code/internal/css.md`.

### What is seen

![Four prints with the grounds left out: a page by the text agreed and by the text of now, then slides by the text agreed and by the text of now](2026-12-24-implementation-one-ink-in-print-3/printed.png)

Each picture holds a page, a navy part and a Brand section. From the left: a page by the text agreed, its part in colour; a page by the text of now, one ink. Then slides by the text agreed, with the rule before the link: only the part keeps its colours; slides by the text of now: all keep them. The part prints the same with its grounds asked for. Made by `source/print.py`, twice, with the same bytes. The script of the review, run on the text as agreed, gave the picture of the review, byte for byte.

## Mutation trial

A subagent, on its own copy: 6 main faults, then variants, faults in the tests, and the promises of `README.md` printed. Those that matter are in `source/faults.py` with mine: 45, and a control. 38 are seen.

| Fault | First result | Now |
| --- | --- | --- |
| The warning left out of the rule, or in another ink | survived: the fixture as the review wrote it set the warning itself. Found by my faults too, before the reply | caught: the state of the product moved to a second part |
| `!important` on a state, which takes the colour of the product away | survived | caught: a new test holds the four lines of `README.md` to those of the sheet |
| The rule of the part before the link | survived | caught, in the words and in the browser |
| No ground kept; colour printers alone; the PDF without Brand; the print rule out of its layer | caught | caught |

The 7 that no test sees: 6 are words, and `.ai-docs/code/tokens.md` says that a review reads them. The last is a rule written for `.part:not([data-theme])`, which skips a part with a theme.

## Surface

None.

## Rollout

- It takes effect at the merge. No version is released, and no product links the sheet.
- After the merge: `task test:unit`. Signal to go back: that test red.

## Checks

- The fast checks, the unit tests and the title of the commit pass. The first run of the fast checks stopped on the form of the new tests, 5 lines: fixed.
- Only CI can show: the same checks on its own machine.

## Verified

- Done: all that is above, in Chrome headless shell 159.0.8154.112. The order of the layers was read again in CSS Cascade 5.
- Not done: Firefox and Safari, real paper.
- Found, and not agreed: a section with a theme, a `.button` or a `.field` inside such a part draws a light ground under the light ink of the part. It is so on a screen already. It is an open point of `.ai-docs/code/internal/css.md`.
- Finding 9 of the review, the merge with the default branch, is for `/consegna`.

## Way back

Revert the commit. Nothing is left behind.

## Independent critique

- Level: full, as the review whose findings it fixes.
- Critic: none in this run: this work is the fixes of a review "ready with fixes", which no second review follows.
- Trials: one mutation trial. Cost: 175,933 tokens, 11.5 minutes.

### Verdicts

The letters are those of the reply; the gravity is the author's where the reply gives none.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| Faults 3 and 4 of its table, with their variants | Accepted, important, fixed | seeded again: each caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests" |
| A | Accepted, important, fixed | printed again: `source/print.py` | `held:` the same file, "Design system": a rule to copy is tried beside the others |
| B | Accepted, important, fixed in words | printed again | `held:` the same line |
| C | Accepted, important, fixed in words. The reply leaves it to the user, who had already decided it: ADRs 0050 and 0054 | printed again | `held:` the same line |
| D | Accepted, minor, not fixed: outside what was agreed | its page looked at | none owed |
| E | Accepted, minor, fixed in words | counted: 29 lines | none owed |
| F | Rejected, minor | it needs a part that sets no state, which `README.md` no longer asks for | none |
| The claim that a rule of print out of its layer passed without the count | Accepted: the sentence is gone from `.ai-docs/code/tokens.md`. Another test sees that fault now | seeded again, with no count: caught | none owed |
| A rule that a part with a theme misses | Rejected, minor | nobody writes it by mistake in one class | none |

Nothing is left to decide, and nothing is proposed for the skills.

## Sources

- The review and its scripts; ADRs 0040, 0050, 0053 and 0054, at 6dc9730.
- [CSS Cascading and Inheritance Level 5](https://www.w3.org/TR/2022/CR-css-cascade-5-20220113/), 13 January 2022, "Layer Ordering", read on 2026-12-24.
- Tools: Go 1.27.5 and Chrome headless shell, the pinned ones, through mise; the linters of `task --dir .. check`; Poppler and Pillow of the machine, for the prints.
