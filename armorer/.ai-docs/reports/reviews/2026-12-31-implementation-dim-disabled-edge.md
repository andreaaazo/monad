<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the dim edge of what does not answer, 2026-12-31

- Skill: `/implementa`
- Commit: over `aeaff519`; the change is the commit that brings this report.
- Answers: the second piece of `.ai-docs/reports/designs/2026-12-30-line-colours.md`, with findings 5, 6, 7, 13, 14 and 15 of `.ai-docs/reports/reviews/2026-12-30-design-line-colours.md`.

Words used here. *Lc*: the contrast of a colour on its ground, by APCA; 0 is none, and about 106 is ink on white. A *pair*: a colour with the grounds it may stand on and the contrast it needs there. A *fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Agreed

- The edge of a control that does not answer is dimmer than every edge that does. The review of the design held this piece back, since ADR 0006, of the user, asks 45 of every shape: **the user said yes on 2026-12-31, with the advice of the review**, so from Lc 30 to 40, and not from 25 as the design had it. In dark and in Brand the step is then `neutral.60`, and not `neutral.58`.
- **Not agreed: that a line needs its contrast on one side alone.** The start of this work gave it as decided by the user; the list the user answered has two exceptions, this edge and the words behind a dialog. The session `manager-sessioni-claude` said so on the same day, and the rule was taken back: ADR 0164 is proposed, and waits for the user. No value and no drawing had come from it.
- The first piece of the design, the words of the lines and `color.border.layer.front`, is in main since 2026-12-30.
- Level: full, by `.ai-docs/critique.md`: a published token is added.
- Started by the session `manager-sessioni-claude` for the user, who took in person the choice on this edge.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The role `color.border.control.disabled`: `neutral.77` in light, `neutral.60` in dark and Brand | `tokens/theme/`, `tokens/generated/` | two-way until 1.0.0, then one-way (ADR 0011) | `TestTokensAreTheSignedOnes`, `TestPairsAreTheSignedOnes` |
| 2 | Done. A use of a pair, `dim`, with a least and a most: 30 and 40, on the page and on the raised ground | `tokens/contrast.json`, its schema, `internal/contrast/` | the same | `TestReadPairsRefusesWhatWouldLetPairsPass`, `TestMeasureKeepsWhatIsDimBetweenItsLimits`, `TestContrastSchemaRefusesEachFault`; four seeded faults more in `TestSeededFaultsAreRefused` |
| 3 | Done. The rule of a disabled button and field takes the role | `docs/web.md` | two-way | `TestTheRulesOfTheWebPageDrawTheseLinesAlone`, the browser test in forced colours |
| 4 | Done. The pages say which edge, and its limits; `docs/colour.md` names the lines that fall short of 45 on one side, as no rule | `docs/colour.md`, `docs/space.md`, `docs/web.md`, `CHANGELOG.md` | two-way | `TestThePageOfColorGivesItsLimits`, `TestThePageOfColorTakesEachEdgeByItsUse`, `TestThePageOfSpaceTakesEachNameByItsUse`, `TestReadersOfTheStylesAreToldTheirNumbers`; the words, in `.ai-docs/code/tokens/unheld.md` |
| 5 | Done. ADR 0154 accepted, and named by ADR 0006; ADR 0164 new, proposed; and the docs of each path | `.ai-docs/` | none | read |

**The findings of the review of the design:** 5, answered by the user; 6, `docs/colour.md` names the dashed edge with its two tokens; 7, drawn below; 13, the changelog no longer says that the disabled edge draws the same; 14, `.ai-docs/code/internal/contrast.md` names the use; 15, a `dim` that starts at 0 and one over 100 are refused by the schema.

| Edge, Lc | Light | Dark | Brand |
| --- | --- | --- | --- |
| disabled, on the page | 32.6 | 34.1 | 34.8 |
| disabled, on the raised ground | 38.6 | 32.8 | 32.8 |
| live, the dimmer of the two grounds | 58.9 | 49.1 | 49.8 |

## Mutation trial

By a subagent, letter M, over this change and the veil of the next commit, three faults each. Those of this change:

| # | Fault | Result |
| --- | --- | --- |
| M1 | `docs/colour.md` gives what does not answer the edge of a live control | survived; closed: `TestThePageOfColorTakesEachEdgeByItsUse`, new |
| M2 | the schema no longer says what `dim` is | survived; closed: `TestContrastSchemaSaysWhatEachUseIs`, new |
| M3 | `ReadPairs` refuses a most equal to `nontext`, and no longer one over it | survived; closed: one case more in `TestReadPairsRefusesWhatWouldLetPairsPass` |

M2 and M3 were planted again on the final code, and each test fails for its reason; for M1 a near fault was, the edge of what is pressed. The brief and the reply, word for word: `mutation.md`, in the folder beside this report. Cost: 138,437 tokens, 7.4 minutes.

## The faults

`source/faults.py`, beside this report, plants each fault alone in a copy and runs the tests that can see it. It comes from the design, with the limits of today. **41 faults, 40 caught; a copy with none is green.**

| What | Faults | Caught by |
| --- | --- | --- |
| The code: each condition and each limit of `dim`, its error, its place among the uses | 12 | the tests of `internal/contrast` |
| The data: each limit one up and one down, no `dim`, the edge as another shape, as a live edge, at the step the design had, one step louder | 10 | the page of colour for the limits; the signed rows, the pairs and the browser for the values |
| A value changed with its signed row | 2 | `TestPairsHold` |
| The schema, the grammar of the names, the descriptions | 6 | the test of each |
| The words that take something from the data: `docs/web.md`, `docs/colour.md`, `docs/space.md`, `CHANGELOG.md`, and the test of the page of space | 11 | 10, by the test of each page |

**What the faults found, mended here:** `docs/colour.md` could say of another edge that it is the dim one, and nothing failed. The test of its limits now asks it of the one role that `tokens/contrast.json` makes `dim`. **One sentence stays unheld,** and `.ai-docs/code/tokens/unheld.md` names it: that the lines which fall short of 45 on one side are no rule to draw others by. Without those words, it passes. The faults of `docs/colour.md` were planted again on its last words.

## What is seen

Drawn by `source/edge.mjs` with the rules of `docs/web.md`, before and after, in the pinned browser, and laid out by `source/board.py`; each picture was looked at. `disabled-edge-before-and-after.png` is at scale 1, `disabled-edge-before-and-after-scale-2.png` at scale 2.

- In light, dark and Brand, on the page and on the raised ground, the edge of what does not answer goes behind the live one beside it. Its words, and the tick of a choice, keep their ink.
- In forced colours nothing changes: edge, words and tick have the grey of the system.
- On paper the edge goes from 66.8 to 40.6, over its most by 0.6, since the white of a sheet is lighter than any ground of ours. `docs/web.md` says so.
- The mark of a choice has no rule yet: the script draws it from the tokens.

## Surface

None: data, words, tests and one rule of CSS that a page copies.

## Rollout

- With the next version of the package. A page that copied the rule of a disabled control keeps the louder edge until it copies the new one.
- After it, from `armorer/`: `task generate:check` shows no difference, and `task test:unit` is green.
- The signal to go back: CI red on the default branch, or a reader who does not see that a disabled field is there.

## Checks

- **`task check` and `task test:unit` of `armorer/`, on the last code:** green, 0 issues of Go, the generated files in line, its fifteen packages, those that open the browser among them.
- **`lint:commits` on the whole history and the title of each commit:** green. The numbers of the ADRs, each once; `CLAUDE.md` and `AGENTS.md` alike.
- **This commit alone,** in a copy: the tests of `tokens`, `docs`, `internal/contrast` and `cmd/generate`, and the generated files, green.
- **`task check` of the whole repository:** green, over the two commits with the fixes of the review. After it the rule of one side was taken back, in words, in one string of a test and in two descriptions of a schema, and main moved: the first two lines above ran again on that, and the whole was left to the push.
- **Left to the push and to CI:** `task check`, the unit tests and the verify of the whole repository.

## Verified

- The contrast of each edge, by the code of the package and by the signed rows.
- What the drafts say of what does not answer: ADR 0154 quotes them.
- The Figma file, read only, on the same day: its five cards of colour and the texts of Brand Foundations. Nothing there speaks of the edge of a disabled control.

Not verified: anything with people, as whether a field so dim is found; Firefox and Safari; a scale other than 1 and 2; a real theme of forced colours.

## Way back

`git revert` of the commit, after the one of the veil, which is laid over it.

## Independent critique

- Level: full, because a published token is added.
- The critics of this change are those of its review, "ready with fixes", and of its crit, "ready", over the two commits together. **The fixes of the review that touch this change are in this commit:** its findings 2, 3, 4, 6, 11, 15 and 16, with part of 5 and of 13. The reports: `.ai-docs/reports/reviews/2026-12-31-dim-disabled-edge-and-veil.md` and `.ai-docs/reports/crits/2026-12-31-dim-disabled-edge-and-veil.md`. The mutation trial is above.

## Sources

Read or run on 2026-12-31:

- The design and its review, named above; ADRs 0006, 0142, 0146, 0148, 0154; the principles and the checklist; the docs of each path.
- WCAG 3, Editor's Draft of 9 December 2026, 2.3.5.1, and WCAG 2.2, 1.4.11, as ADR 0154 quotes them.
- Tools, as pinned: Go 1.27.5, Chrome Headless Shell 159.0.8154.112. Node, Python 3 with Pillow and `pdftoppm`, from the machine.
