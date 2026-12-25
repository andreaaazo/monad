<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the weights of the pairs, 2026-12-25

- Skill: /implementa
- Commit: `bdd7415d` in the worktree `.claude/worktrees/type-tokens`, with this change on it. It holds the default branch at `a1f75564`, the motion.
- Answers: increment 2 of `.ai-docs/reports/designs/2026-12-24-type-tokens.md`, and finding 4 of its review, `.ai-docs/reports/reviews/2026-12-25-design-type-tokens.md`, "ready with fixes".

Words used here: a *pair* is an ink on a ground. *Lc* is the contrast that ARC asks for, by the size and the weight of a text. A *fault* is a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Agreed

- Increment 2 of the design, "hold each ink at the weights of the text": the inverse on a fill is measured at 500, and each colour of a state at 500 and at 600. It ships alone, as finding 4 asks. The draft is `pairs.diff` of the review.
- Level: full. It makes the fixes of a review at the full level.
- Started by the manager session, `manager-sessioni-claude`, on the user's delegation: the default branch merged first, no test of the 28 px here, a test holds names and numbers and never a paragraph, under 1000 lines.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. 43 rules for 39, byte for byte the draft | `tokens/contrast.json` | with the old rules `TestPairsAreTheSignedOnes` fails in every view, and `TestSeededFaultsAreRefused` |
| 2 | Done. 107 signed rows for 95, and three seeded faults that hold the weights: 69.99 for 70, 59.77 for 60, 69.87 for 70 | `tokens/contrast_test.go` | the rule of the error at 500, at 600, and of the inverse at 500, each taken away with its rows: a seeded fault fails |
| 3 | Done, added by the answer to A2. Five inks say their lightest weight, as `color.text.secondary` did | `tokens/theme/light.tokens.json`, `dark.tokens.json`, `CHANGELOG.md` | `TestDescriptionsSayTheLightestWeightOfTheirText` fails on the old words, in each view that has them |
| 4 | Done. Four tests of the reader and of the measure made stricter, for M3 to M6 | `internal/contrast/pairs_test.go`, `contrast_test.go` | each fault seeded again here: its test fails |
| 5 | Done. The limit of the destructive fill, written with its numbers | ADR 0126, `.ai-docs/topics/design/type.md` | the four fills measured on every sheet, in a scratch copy |
| 6 | Done. The docs of each path, and what increment 3 takes from here | `.ai-docs/code/`, `.ai-docs/topics/design/type.md` | read by both critics; `styles.diff` laid over the result stops on the 16 pieces the doc names |

What differs from the draft: points 3 to 5, and the seeded faults of point 2. No colour and no generated file changes.

Doors: all two-way. Only tests read `contrast.json`, and a description changes nothing that is drawn.

## Mutation trial

A subagent, in its own copy, with the faults of the author unread. **Six faults, one seen, five survived.**

| # | Fault | Now |
| --- | --- | --- |
| M1 | the rule of the error at 500 for two themes by name | seen from the start, by accident: the test of the schema takes the first rule with a `when` as its shape |
| M2 | two rules change place | left: the pairs measured are the same, and the order has no meaning |
| M3 | a contrast rounded to two decimals before it is judged | caught by `TestPairHoldsFromItsLeastToItsMost`, at 44.999 and 90.001 |
| M4 | a repeated pair looked for two places back only | caught by `TestMeasureRefusesEachFaultByName`, with a rule written again after others |
| M5 | red alone tells the lighter color | caught by `TestLcComparesTheLuminanceAndNotOneChannel`, with green on red, −48.2 |
| M6 | the name of a member taken in any case | caught by `TestReadPairsRefusesWhatIsNoFileOfPairs`, with `Weight` |

Faults seeded here:

- **The rules: 217 caught of 226,** by `source/faults.py`, which lists them from the difference of the two files. The nine that survive are the words of `why`, which no test reads, and the doc says so.
- **The words of the weights: 76 caught of 76,** each changed alone, with a second weight after the right one and a weight on an ink that needs none.
- **A rule taken away together with its rows:** seen for every `text` at 500, and for the error at 600. Not seen for the other three states at 600, nor for the disabled ink; `.ai-docs/code/tokens/tests.md` names them.

To run the first again, from `armorer/`, with `OLD` the `contrast.json` of `bdd7415d`, `TESTS` the program that `go test -c ./tokens` writes and `SCRATCH` a new empty folder: `python3 -I faults.py OLD tokens SCRATCH TESTS`.

## Surface

None: nothing listens, runs or trusts more than before.

## Rollout

- It takes effect at the merge, for who writes tokens and for who reads their descriptions.
- After it, from `armorer/`: `task test:unit`, and `task generate:check`, which finds nothing to write (both run here).
- The signal to go back: CI red on the default branch.

For increment 3, the styles, `.ai-docs/code/tokens.md` says in "The lines of each work" what the draft lacks: `type` in the names that a description may hold, the test that ties the two files of weights, the test of the 28 px, and the fills of a sheet measured by ADR 0126.

## Checks

- The fast checks and the unit tests, the browser test among them: green on the final tree.
- **They were red twice before.** First on the format of `source/faults.py`. Then the linter refused the new test as too complex, and two tests as copies of each other: the first was split, and a case of the second replaced by the stricter one.
- The title `feat(armorer): hold each ink at the weights of the text`: accepted by `task lint:title`.
- Only CI shows: the tests of every module of the repository together.

## Verified

- 43 rules, 107 rows, 60 views, 6300 measures, 105 in each view: counted here and by critic B.
- The error on the pressed surface in light is the tightest, 70.8 for 70. Its lightness holds at 0.475, 70.19, and not at 0.476, 69.99.
- Nothing seen changes, so there is no render.
- The Figma file, read only: the colour specification and the foundations of the brand say nothing of the weight of a state colour, and nothing that contradicts it.
- Tools: Go 1.27.5, golangci-lint 2.16.0, ruff and Python 3, all from the machine.

Not verified:

- The size of 16 px on a sheet: its row of the table comes with the styles, so the 75 of ADR 0126 is read in ADR 0124 and in the design.
- The default branch gained two changes of `monados` during the run, and none of Armorer. `/consegna` merges them.
- The cleaning of the tests, in another worktree and not committed, takes `TestContrastSchemaTakesTheRules` out of the same file: the second to ship merges.

## Way back

`git revert` of the commit, alone, until the styles stand on it.

## Independent critique

- Level: full, as the review whose fix it makes.
- Critic: `.claude/agents/critic.md`, two, each with its half of the checklist. B read a second time what came after the first findings, ADR 0126 among it.
- Count A: 5 findings: 3 accepted, 0 rejected, 2 to decide, both answered; 0 withdrawn after the rebuttal. Cost: 163,181 tokens, 4.7 minutes.
- Count B: 12 findings: 11 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn after the rebuttal. Cost: 103,596 tokens and 2.6 minutes, then 136,895 and 2.0.
- Trials: M1 to M6, above. Count M: 6 faults, 5 survived, 4 now caught, 1 left. Cost: 126,607 tokens, 5.3 minutes.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-implementation-weights-of-the-pairs/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, fixed: `tokens.md` says that `namesIn` gains `type`, and that no test sees it forgotten | the regular expression of `namesIn`, read again | `work:` the motion moved the expression after the draft was written |
| A2 | To decide, answered: the question 1 below | the numbers at 400, measured again | `held:` `.claude/skills/revisiona/checklist.md`: "A limit that a design accepts, and that whoever uses the system can meet, is written in the doc they read". The next rung is taken here: a test holds the words |
| A3 | To decide, answered: the question 2 below | the draft of the styles overwrites the weight of the rule | |
| A4 | Accepted, fixed, with B1: a second seeded error, at 59.77 for 60 | the rule at 600 taken away: it fails now | |
| A5 | Accepted, fixed: both lines say that the 16 px never enter `contrast.json` | ADR 0124, "Rejected" | |
| B1 | Accepted, with A4 | the same | |
| B2 | Accepted: a seeded fault for the inverse, and the words of the inks for all four | each rule at 500 taken away: a test fails | |
| B3 | To decide, answered: the question 3 below | the words of `color.action.destructive.pressed` | |
| B4 | Accepted, fixed: the sentence speaks of the inverse and of the states alone | ADR 0124 on the placeholder | |
| B5 | Accepted, fixed: the changelog and the token say that highlighted text keeps its own weight | the rule of the highlight, `body` at 400 | `work:` the inverse alone has two uses with two weights |
| B6 | Accepted, the decision changed: every fill is measured on a sheet, and one is expected to miss | measured on each sheet: 95.0, 85.6 and 78.3 hold for 75, 73.8 does not | `work:` the line of ADR 0124 that was completed left out three fills for the miss of one |
| B7 | Accepted, with B6: the miss is expected at 73.8, as a number | the signed row in Brand | |
| B8 | Accepted, fixed: the ADR names the four pairs | the same measure: Brand in both themes, Evidence and Product in dark | |
| B9 | Accepted, fixed in both docs; the words of the disabled ink come with the yes of the user on `type.label` | its rule taken away with its rows: every test passes | |
| B10 | Accepted, fixed: the test compares every weight in the words | both trials: caught now | |
| B11 | Accepted, fixed: six by the user, and a seventh that came later | ADR 0034 | |
| B12 | Accepted, fixed: ADR 0126 and `type.md` send the miss to the user, before 1.0.0 | ADR 0006 | |

**To decide**, each asked to the manager session on 2026-12-25, which answered on the user's delegation. ADR 0124 is on the default branch and stays as it is, by its rule.

| # | Question | Answer |
| --- | --- | --- |
| 1 | Who reads the tokens is not told that a word in the colour of a state, or a label on a fill, needs weight 500. Write it now, or with the styles? | Now, in the same words as `color.text.secondary`: an error that someone writes at 400, since nobody said the weight, is a real fault |
| 2 | The weights of `contrast.json` and those of the styles can part with every test green. A test, or a line in the doc? | The test in increment 3, and the open point in the doc until then |
| 3 | On a sheet of A4 in Brand, printed with a confirmation open, the label of the destructive fill has 73.8 for 75. Accept it? | Accepted, written with its numbers. What the rule does not let ADR 0124 correct goes in the doc of its area and in a new ADR |

After the third answer, B6 made the new ADR stricter than what was asked: the two other fills of a sheet are measured, not left out.

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-25:

- The design, its review and their `source/`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`, `.ai-docs/README.md`, ADRs 0006, 0034, 0048, 0102, 0122, 0124 and 0125.
- `internal/contrast`, `tokens/` and the doc of each path, at `bdd7415d`.
- The table of ARC, as `internal/contrast/least.go` holds it, pinned by `.ai-docs/sources.md`: no value of it changes.
- The report of the cleaning of the tests, at `73ca3c75`, and its worktree, as plain files.
