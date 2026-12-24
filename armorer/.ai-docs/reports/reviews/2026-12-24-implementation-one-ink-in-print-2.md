<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of one ink in print, 2026-12-24

- Skill: `/implementa`
- Commit: 14b8d57
- Crit: `.ai-docs/reports/crits/2026-12-24-one-ink-in-print.md`, "ready with fixes": its findings 1 to 6
- Part: `2026-12-24-implementation-one-ink-in-print-2/critique.md`, the brief and the reply of the mutation trial

## Agreed

- The six fixes of the crit: two important, four minor. All are words of `README.md`, of the changelog and of one description, and one block of CSS. The style sheet does not change.
- Level: full, as the crit whose findings it fixes.

## Points

| # | Done | Where | Proof |
| --- | --- | --- | --- |
| 1, a PDF is a print | yes | `README.md`, "On paper"; `CHANGELOG.md` | the browser test holds the two places to the words, and prints the rule in 24 combinations: every role as on the screen. Seen to fail before the sentence |
| 2, a dot, a bar or a line | yes, word for word | `README.md` | words: a review reads them |
| 3, a colour of the product in dark | yes, and wider: any role that changes with the theme, since an ink set for dark alone prints pale too | `README.md` | the browser test gives the error two values with `light-dark()`, and wants the light one on paper, the dark one in Brand |
| 4, a part with an ink of its own | yes | the block `.part` of `README.md`; `CHANGELOG.md` | the browser test draws it, on screen, on paper and in forced colours. Seen to fail before the block |
| 5, who reads the tokens alone | yes | "Foundations" of `README.md`; the description of `medium` | words |
| 6, the description of `medium` | yes, with no backticks, as the other descriptions | `tokens/armorer.resolver.json` | words |

- Added beyond the words of the crit, since the trial showed that two of its sentences collide: a product leaves its own states out of the two rules it copies, and leaves `.part` out of a PDF that keeps the colours.
- Door: two-way. No name and no value changes, and no version is released.
- Docs: `.ai-docs/code/tokens.md`, `.ai-docs/code/internal/css.md`.

### What is seen

![A page by the README of before, of now, as a PDF that keeps the colours, and on the screen](2026-12-24-implementation-one-ink-in-print-2/part.png)

From the left: printed by the `README.md` of before, by that of now, as a PDF that keeps the colours, on the screen. The words on the navy part can be read, and the colour of a product in a chosen dark is no longer pale.

![A product with an error of its own: rules copied whole, then by the README of now](2026-12-24-implementation-one-ink-in-print-2/own.png)

A product whose error is blue, and pink in the navy part. From the left: a page with the rule of `.part` copied whole, then without the state it sets; a PDF with both rules copied whole, then by the words of now; the screen. Copied whole, the rules take the colours of the product away.

Made by `source/print.py`, twice, with the same bytes.

## Mutation trial

A subagent, on its own copy: 8 main faults, then variants, and the promises of `README.md` tried in the browser. Its faults that change what prints are in `source/faults.py`, with mine: 40, and a control. 29 are seen, all by the browser test. The 11 left are words, and `.ai-docs/code/tokens.md` says that only a review reads them.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | `.part` reaches its children alone | survived | caught: the edge of the part |
| M2 | `.part` reaches all that is inside | survived | caught: an error of the product inside it |
| M3 | the PDF rule on every context | survived | caught: the two places are a literal |
| M4 | Brand prints the colour of its ink, not the ink | the literal alone | caught by the browser |
| M5, M8 | print outside its layer; information left out | caught | caught |
| M6, M7 | two weaker fixtures | survived | survive: see "Verdicts" |

## Surface

None.

## Rollout

- It takes effect at the merge. No version is released, and no product links the sheet.
- After the merge: `task test:unit`. Signal to go back: that test red.

## Checks

- The fast checks, the unit tests and the title of the commit pass.
- Only CI can show: the same checks on its own machine.

## Verified

- Done: all that is above, in Chrome headless shell 159.0.8154.112.
- Not done: Safari, Firefox, real paper, a second size of paper.
- Found, and not agreed: on the screen the states of a dark part keep the colours of the theme, as dark green on navy. `README.md` does not say that such a part sets its states too. It is an open point of `.ai-docs/code/internal/css.md`.

## Way back

Revert the commit. Nothing is left behind.

## Independent critique

- Level: full, as the crit whose findings it fixes.
- Critic: none in this run: the two critics of `/revisiona` follow.
- Trials: one mutation trial. Cost: 155,766 tokens, 7.8 minutes.

### Verdicts

The reply gives no gravity; the one here is the author's. P is a promise of `README.md` that did not hold.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| P1, P2, P3 | Accepted, important, fixed in words | the page of P1 looked at; P1 and P2 printed again, before and after: `own.png` | `held:` `.claude/skills/revisiona/checklist.md`, "Configuration and composition": one setting defined in two places, which one wins |
| P4 | Accepted, minor, fixed in words: finding 3 now speaks of any role | read | none owed |
| M1, M2, M3, M4 | Accepted, minor, fixed | seeded again: each caught | none owed |
| M6, M7 | Rejected | each weakens a fixture, not the code; the faults they would hide are caught with the fixtures as they are | none |
| A tool that prints with the medium `screen` | Rejected, minor | it asks the browser for the screen, and gets it | none |

Nothing is left to decide, and nothing is proposed for the skills.

## Sources

- The crit and its renders; ADRs 0040, 0048, 0050, 0053 and 0054, at 14b8d57.
- Tools: Go and Chrome headless shell, the pinned ones, through mise; the linters of `task --dir .. check`; Poppler and Pillow of the machine, for the renders.
