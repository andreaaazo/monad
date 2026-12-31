<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the veil behind a dialog, over the main of today, 2026-12-31

- Skill: `/implementa`
- Commit: over the commit of the dim edge, which is over `aeaff519`; the change is the commit that brings this report.
- Answers: `.ai-docs/reports/reviews/2026-12-30-implementation-veil-behind-a-dialog.md`, whose work waited for the yes of the user and ships here with it.

Words used here. The *veil*: the translucent colour over the page behind a dialog. *Alpha*: how much of what is behind it a colour covers; 1 is all. *Lc*: the contrast of a word on its ground, by APCA. A *fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Agreed

- **The user said yes on 2026-12-31:** the words behind an open dialog may go under the level Gold of ARC, since nothing there can be used. ADR 0158 is accepted.
- The veil as it was built on 2026-12-30, with the same three values. This run lays it over the main of today, which moved under it, and writes the yes.
- Level: full, by `.ai-docs/critique.md`: a published token is added.
- Started by the session `manager-sessioni-claude` for the user.
- **Laid again over what came into main after it,** where the user had decided that no word ever fades (ADR 0168). The veil keeps to it: the words behind a dialog keep their ink, and what covers them has none. The page of space and the title of ADR 0158 said "fade" of those words, and say "recede" now, as `docs/web.md` and ADR 0143 did. No value, rule or drawing changed.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The role, the limit, the rule of a page and the one of paper, the list of the roles: as in the report of 2026-12-30 | the same | two-way until 1.0.0, then one-way (ADR 0011) | the same tests, run again |
| 2 | Done. **Main had a rule of its own since,** `dialog::backdrop { background-color: transparent; }`, which took the black of the browser away while the veil waited. The veil takes its place, there and in the sentence of `docs/motion.md` that led to it | `docs/web.md`, `docs/motion.md`, `CHANGELOG.md`, `tokens/browser_test.go`, `tokens/sheet_test.go` | two-way | the two browser tests, `TestTheRulesOfTheWebPageHoldUnderTheseConditionsAlone` |
| 3 | Done. `docs/colour.md` now gives four limits, 45, 30, 40 and the 30 behind a dialog, and one test wants the four in that order | `docs/colour.md`, `docs/docs_test.go` | two-way | `TestThePageOfColorGivesItsLimits`, `TestEveryWordBehindADialogRecedes` |
| 4 | Done. ADR 0158 accepted, named by ADR 0006; the question to the user goes out of the open points. The docs of the tests passed 300 lines, so those of the contrast and of the gaps have a file of their own, `.ai-docs/code/tokens/contrast.md` | `.ai-docs/` | none | read |

## Mutation trial

By a subagent, letter M, over this change and the edge of the commit before, three faults each. Those of this change:

| # | Fault | Result |
| --- | --- | --- |
| M4 | `docs/colour.md` says that the main text stays strong behind a dialog | survived; closed: `TestEveryWordBehindADialogRecedes` holds those words too |
| M5 | `docs/web.md` says that a dialog opened in another way has the same veil | survived; closed: `TestTheRulesOfTheWebPageHoldUnderTheseConditionsAlone` holds the sentence |
| M6 | the changelog names `dialog::backdrop`, the wider selector | survived; closed: `TestChangelogNamesSelectorsOfTheWebPage`, new |

Each was planted again on the final code, and its test fails. The brief and the reply, word for word: `mutation.md`, in the folder of the report of the edge.

## The faults

`source/faults.py`, beside this report: the 83 faults of 2026-12-30, two of them with the words of today, planted again over this main. **82 caught, and the same one survives:** the line of the veil taken out of the list of a test. A copy with none is green. They ran before the fixes of the review, which touch words and one filter.

## What is seen

Drawn again by `dialog.mjs` of the first report with the rules of today, in the pinned browser, at scale 1: 21 cases, each looked at. **The Lc read from the pixels are the ones of 2026-12-30, to the last figure:**

| Words, Lc | Light | Dark | Brand |
| --- | --- | --- | --- |
| before the dialog: on the page, in a field, on a filled button | 96.8, 102.8, 104.7 | 96.0, 94.7, 95.0 | 96.7, 94.7, 95.0 |
| behind it, with the veil of the browser alone | 82.7, 87.9, 88.2 | 80.5, 79.6, 80.8 | 81.1, 79.6, 80.8 |
| behind it, with the veil | 24.6, 25.8, 29.1 | 24.4, 23.9, 26.5 | 26.3, 25.8, 28.4 |

- `in-light-and-in-dark.png`: before, under the veil of the browser, under ours, now with the dim edge of the disabled button on the page.
- The other cases differ from the pictures of the first report in that edge alone: in Brand, over a section of another theme, from inside one, in forced colours, a popover, on paper, and in a dark theme that the browser imposes.

## Surface

None: data, words, tests and two rules of CSS that a page copies.

## Rollout

- With the next version of the package. A page that copied `dialog::backdrop` from the main of yesterday keeps no veil until it copies the new rules.
- After it, from `armorer/`: `task generate:check` shows no difference, and `task test:unit` is green.
- The signal to go back: CI red on the default branch, or a reader who cannot tell which page a question is about.

## Checks

- **`task check` and `task test:unit` of `armorer/`, on the last code:** green, 0 issues of Go, the generated files in line, its fifteen packages, those that open the browser among them.
- **`lint:commits` on the whole history and the title of each commit:** green. The numbers of the ADRs, each once; `CLAUDE.md` and `AGENTS.md` alike.
- **`task check` of the whole repository:** green, over the two commits with the fixes of the review. After it the rule of one side was taken back, in words, in one string of a test and in two descriptions of a schema, and main moved: the first two lines above ran again on that, and the whole was left to the push.
- **Left to the push and to CI:** `task check`, the unit tests and the verify of the whole repository.

## Verified

- The first version of each browser with `:modal`, and what the drafts say of the words behind a dialog: read on 2026-12-30, in the report of that day, and not again.
- The Figma file, read only, on the same day: nothing there speaks of a dialog, of an overlay or of a transparency.

Not verified: anything with people, and so whether the strength is right; Firefox and Safari; a dialog over a dialog, whose two veils add up; a scale other than 1; a real theme of forced colours.

## Way back

`git revert` of the commit, alone. It brings back the rule that takes the black of the browser away, and ADR 0143 then loses its line on the veil. No component of Armorer reads the role.

## Independent critique

- Level: full, because a published token is added.
- The critics of this change are those of its first report, and those of the review, "ready with fixes", and of the crit, "ready", over the two commits together. **The fixes of the review that touch this change are in this commit:** its findings 1, 8, 9, 10, 12 and 14, with part of 5 and of 13. The reports: `.ai-docs/reports/reviews/2026-12-31-dim-disabled-edge-and-veil.md` and `.ai-docs/reports/crits/2026-12-31-dim-disabled-edge-and-veil.md`. The mutation trial is above.

## Sources

Read or run on 2026-12-31:

- The first report and its critique; ADRs 0006, 0143, 0146, 0151 and 0158; the principles and the checklist; the docs of each path.
- Tools, as pinned: Go 1.27.5, Chrome Headless Shell 159.0.8154.112. Node, Python 3 with Pillow and `pdftoppm`, from the machine.
