<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the styles of the text, 2026-12-25

- Skill: /implementa
- Commit: `412d52b8` of the default branch, the tokens of the space and the shape, with this change on it in the worktree `.claude/worktrees/type-tokens`. The critics read it on `5ec5192e`, increment 2 before its merge, and no critic read the merge with the space: "The merge with the space" says what it changed, and the faults were seeded again on it.
- Answers: increment 3 of `.ai-docs/reports/designs/2026-12-24-type-tokens.md`, and findings 3, 5, 6, 7, 10 and 11 of its review, `.ai-docs/reports/reviews/2026-12-25-design-type-tokens.md`, "ready with fixes".

Words used here: a *style* is one token with the face, the weight, the size, the line and the spacing of a text. A *view* is one choice of theme, context, medium and motion. *Lc* is the contrast of APCA: each size and weight has a least and, over 36 px, a most. A *fault* is a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Agreed

- Increment 3 of the design, "add the styles of the text": fourteen styles, with a value in each medium. The draft is `styles.diff` of the review.
- Level: full. It publishes names, a one-way door from 1.0.0, and it makes the fixes of a review at the full level.
- Started by the manager session, `manager-sessioni-claude`, on the user's delegation, with: `color.text.disabled` in `type.label`, the test of the 28 px, the weights of the styles against those of the pairs, every fill measured on a sheet with 73.8 as the only miss, and under 1000 lines of code and tests.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The styles, one file for a wide window and a whole token wherever a medium or a context changes one | `tokens/type.tokens.json`, `tokens/context/`, `tokens/medium/`, `tokens/primitive.tokens.json`, `tokens/armorer.resolver.json` | every member of every style changed alone: a test fails for each ("Mutation trial") |
| 2 | Done. What the format has no member for, in `$extensions`, closed by a schema of ours | `tokens/extensions.schema.json` | the tests of `extensions_test.go`, each with its fault |
| 3 | Done, findings 3 and 5. Each style is measured at its own size and weight, in every ink it may take, on every ground, in the 60 views | `tokens/type_test.go`, `internal/contrast/least.go`, which gains the row of 16 px | `TestTextHasTheContrastOfItsSize`: one miss, expected at 73.8. `TestTextStaysLegibleWhileItIsSelected` |
| 4 | Done, finding 6. `type.label` may take `color.text.disabled` | the words of `type.label` in four files | `TestDescriptionsNameEachInkOfTheirStyle`, `TestEachInkOfATextHasAStyle` |
| 5 | Done. The weights of the styles and those of the pairs cannot part | `tokens/type_test.go`, `contrast_test.go` | `TestPairsHaveTheWeightsOfTheStyles`; the label at another weight fails it |
| 6 | Done. The farthest line of the motion starts one line of the text away | `tokens/motion_test.go` | the start at 27: `TestTheFarthestLineStartsOneLineOfTheTextAway` fails |
| 7 | Done, finding 7. The generator leaves the styles out by name | `cmd/generate/main.go` | four cases of `TestRunRefusesFaultsAndWritesNothing`, two for a group whose name is almost `type` |
| 8 | Done, findings 10 and 11. What a reader is told | `README.md`, `CHANGELOG.md` | the names and the numbers, each changed alone ("Mutation trial") |
| 9 | Done. The docs of each path | `.ai-docs/`, `CLAUDE.md`, `AGENTS.md` | read by both critics |

What differs from the draft: the fixes of the critique, and the merge with the motion, with the shorter test suite of the default branch and with the space. The styles add 924 lines of Go, tests included, and take 25 away; no generated file changes.

### The merge with the space

Both works wrote in 20 files. Each kept what it says, and where the two meet this changed:

- `tokens/extensions.schema.json` has one schema with six members, `media` of the space and the five of the styles, and `CHANGELOG.md` one line for them. `TestChangelogNamesEachMemberOfTheExtensions` holds the names, and fails with one left out and with one more.
- **A line of the text is `space.next`,** 28, 56, 70 and 25 px: `README.md` says that the distances are counted in lines of the text, and nothing tied the two files. `TestDistancesAreCountedInLinesOfTheText` does, in every view, and fails when either side moves alone with its signed rows.
- The style sheet has the width of a narrow window now, `window.wide`, so it waits only for a form of its own for a style.
- `.ai-docs/code/tokens/tests.md` went over 300 lines: what no test holds is in `.ai-docs/code/tokens/unheld.md`.
- The draft of the data was laid over the two (tried): `.ai-docs/code/tokens.md`, "The lines of each work", says where it stops.

Doors: the names `type.*`, the five members `ink`, `figures`, `ligatures`, `trim` and `wrap`, and the ink that `type.label` gains become one-way at 1.0.0. Nothing is released today, so a revert is enough. All the rest is two-way.

**What the user confirms before 1.0.0,** since the delegation does not cover it:

- the names `type.*` and `narrow`, and the five members, whose schema also needs a version of its own;
- `color.text.disabled` in `type.label`, one ink more than their ADR 0102 lists;
- 73.8 for 75, the label of a destructive fill on a sheet in Brand (ADR 0126);
- 93.4 for a most of 90, the text over 36 px on white paper.

## Mutation trial

A subagent, in its own copy, with the faults of the author unread. **Six faults, six survived.** Each was seeded again here on the final tree.

| # | Fault | Now |
| --- | --- | --- |
| M1 | an ink whose last part is empty, `color.text.` | caught by `TestExtensionsSchemaRefusesEachFault` |
| M2 | the title of a narrow window left out with its signed row | caught by `TestReadersAreToldWhereATitleIsLarger`, which asks every view |
| M3 | a title of 30 px on a line of 24, with its signed row | caught by `TestLinesLeaveRoomToRead`: no text is taller than its line |
| M4 | the document says that the title is larger on a slide too | caught by the test of M2 |
| M5 | the styles left out by their kind and not by their name | caught by `TestRunRefusesFaultsAndWritesNothing`, with a style in a group of another name |
| M6 | the words of `tabular` and `proportional` swapped in the schema | left: it is the meaning of a word, and the doc of the tests names it among what no test holds |

Faults seeded here by `source/faults.py`, on the final tree:

- **Words**, each name, number and chosen word of what is told to a reader: 187 caught of 233. The 46 left are 31 in `README.md`, 13 in `CHANGELOG.md` and the 40 px of `type.claim.unclear`, up and down. Each is a word that says how much, which or not, or a right name put in the place of another; `.ai-docs/code/tokens/unheld.md` names them.
- **Code**, the generator, the row of 16 px, the resolver document and the schema: 75 caught of 75.
- **The line of the text**, moved on one side alone together with its signed rows, in `type.*` or in `space.*`: 8 caught of 8, and three of them by `TestDistancesAreCountedInLinesOfTheText` alone.
- **The next two ran whole before the merge with the space, and in part again on it:** a quarter of the rules, 103 caught of 109, the 6 left all of the pairs; and a tenth of the members, 139 caught of 139.
- **Rules**, a value that is wrong together with its signed row: 405 caught of 428. Of the 23 left, 18 change a rule of the pairs, and `TestPairsAreTheSignedOnes`, which the script leaves out, catches each of them alone. The other 5 are a value moved inside its limits: `type.claim.unclear` at 111 and at 113 px, and the line of a label in three media. The doc of the tests names both.
- **Members**, each member of each style alone, up, down and taken away: 1385 caught of 1385.
- Each command ran under a cap of 4 GB and 120 seconds, written in the script; none reached it.

**A first count of the words was false, and is not used:** 206 caught of 206. The copies lacked a file of `monados/` that `README.md` links to, so the test of the links was red on every fault. The script now copies what is linked, and stops unless the copy passes whole.

To run it again, from `armorer/`, with `RUN` a program that runs a command in a folder with the pinned tools: `python3 -I faults.py . SCRATCH RUN words`, then `rules`, `code` and `members`.

## Surface

None: nothing listens, runs or trusts more than before.

## Rollout

- It takes effect at the merge, for who reads the tokens as data. The style sheet and the resolved views do not hold the styles yet.
- After it, from `armorer/`: `task test:unit`, and `task generate:check`, which finds nothing to write.
- The signal to go back: CI red on the default branch.

## Checks

- `task --dir .. verify`, which is the fast checks, the commits, the locks and the unit tests of every module, the browser test among them: green on the merge with the space. After it only this report and `.ai-docs/code/tokens/unheld.md` changed.
- The title `feat(armorer): add the styles of the text`: accepted by `task lint:title`.

## Verified

- **A page printed without its grounds keeps its text,** as the manager session asked to check. Tried by hand on 2026-12-25: seven pages with the style sheet, printed to PDF by the pinned Chrome, 159.0.8154.112, on a dark system, with the grounds off (`Page.printToPDF`, `printBackground: false`), then drawn with `pdftoppm`, looked at, and their colours read:

  | Page | What the PDF shows | Lc of the text, over 36 px, secondary |
  | --- | --- | --- |
  | dark, chosen, in Product, or of the system | the colours of the light one, on white | 104.8, 93.4, 93.4 |
  | Brand, whole or as a section of a light or a dark page | its black ground stays | 96.7, 86.5, 78.5 |
  | Brand with `print-color-adjust` taken away, to see the fault | no ground, and grey words on white | 53.4, 61.8, 67.6 |

  The last row corrects what this report said first, that Brand would fall to 7.6: that is its ink on white as it is written, and Chrome darkens the words of a page it prints with no ground. `browser_test.go` holds the colours of the first two rows in 117 combinations, as computed values and not in the PDF. What stays is the risk that ADR 0040 accepted: another browser may ignore the request of Brand, and none was tried.
- On white paper, in light: the text 104.8, the text over 36 px 93.4, the hint of a field 77.8. Measured here with `internal/contrast`.
- The two files of Inter call the family "Inter Variable", read with `fc-scan` 2.17.1. The other three have the name of their token.
- Every value was compared by critic A with the signed files: one number moved, the line of a heading on a sheet, by a decision.
- Nothing seen changes, so there is no render.
- Tools: Go 1.27.5, golangci-lint 2.16.0, ruff and Python 3, all from the machine.

Not verified:

- That a program falls back to another face when it looks for "Inter" among the installed fonts: inferred, by both critics.
- A sheet really printed, and any browser but the pinned one.
- How the styles look: they are drawn by nothing until the style sheet holds them.

## Way back

`git revert` of the commit, alone, until the style sheet stands on it.

## Independent critique

- Level: full, since it publishes names that are a one-way door from 1.0.0.
- Critic: `.claude/agents/critic.md`, two, each with its half of the checklist.
- Count A: 8 findings: 7 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn after the rebuttal. Cost: 212,497 tokens, 3.9 minutes.
- Count B: 5 findings: 4 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn after the rebuttal. Cost: 180,657 tokens, 6.2 minutes.
- Trials: M1 to M6, above. Count M: 6 faults, 6 survived, 5 now caught, 1 left. Cost: 181,950 tokens, 8.4 minutes.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-implementation-styles-of-the-text/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | To decide, answered: the question 1 below | ADR 0053: a printed page is the `sheet` | `work:` today a printed page keeps its own size, since the style sheet holds no style, and ADR 0126 took that for the rule |
| A2 | Accepted, fixed: `README.md` names the two folders and the resolver document | `TestReadersOfTheStylesAreToldTheirNames` fails when one of them is another | `work:` the first tokens whose sizes `README.md` gives with no generated file to send to |
| A3 | Accepted, fixed in `README.md` and in `.ai-docs/code/fonts.md` | `fc-scan` on the two files | `held:` `.claude/skills/revisiona/checklist.md`: "A limit that a design accepts, and that whoever uses the system can meet, is written in the doc they read". The next rung is the proposal below |
| A4 | Accepted, fixed: both limits in `README.md`, with their numbers | `TestReadersOfTheStylesAreToldTheirNumbers` works each out again from the colours | `held:` the same line of `.claude/skills/revisiona/checklist.md` |
| A5 | Accepted, fixed: 21/25 in the table, and the list of what changed from the signed files | 21 × 1.1905 | |
| A6 | Accepted, fixed: `type.claim.2` alone may say what a slide decides | ADR 0069; Choice 7 of the design had it for all three | |
| A7 | Accepted, fixed in increment 2, before ADR 0126 reached the default branch: its Confirmation now holds with the styles and without | the ADR, in the pull request of increment 2 | |
| A8 | Accepted, fixed: "What comes next" asks no more for the hierarchy of the type | `README.md` | |
| B1 | To decide, answered: the question 2 below | measured again: 93.4 on white, 85.4 on the ground of a page | `held:` the same line of `.claude/skills/revisiona/checklist.md` |
| B2 | Accepted, fixed: the test compares the names that the paragraph sends to with the files that hold a style. The links have a test of their own | the four edits seeded again: each caught | `held:` `.claude/skills/implementa/SKILL.md`: "Replace each with a near one too". The script put only names that do not exist; it now puts others that do |
| B3 | Accepted: named in the doc of the tests, among what no test holds | the meaning of a sentence is for a review, by the rule on the words | |
| B4 | Accepted, with A3 | the same | |
| B5 | Accepted for ADR 0126, with A7. ADRs 0123 and 0124 stay as they are: they are on the default branch, where only the status and the `Details:` line change, and they say "with the increment that brings them", which stays true | `.ai-docs/README.md`, on the ADRs | |

**To decide**, both asked to the manager session on 2026-12-25, which answered on the user's delegation. Both wait for the user before 1.0.0.

| # | Question | Answer |
| --- | --- | --- |
| 1 | ADR 0126 says that a web page that is printed keeps 18 px, while ADR 0053 and `README.md` make it a `sheet`, with 16. Correct ADR 0126, or give a printed page a size of its own? | Correct ADR 0126, in increment 2 and with a commit apart. The miss stays accepted |
| 2 | On white paper the text over 36 px has 93.4 for a most of 90. Accept it, or ask for a lighter ink on a sheet? | Accepted: written with its number in `README.md`, "On paper", and in the open points of the type, with a test that measures it |

**A line for a skill, accepted** by the manager session on 2026-12-25, on the user's delegation, for one work that changes the skills together. No skill changed here. The class came back three times here (A3, A4, B1) and once in increment 2, though the bar has its line. For `.claude/skills/implementa/SKILL.md`, "Write and prove", before the critics are launched:

> List each limit that the work accepts, from its ADRs, its open points and the misses its tests expect, with the line of `README.md` that tells it: one with no line is written there.

No case of `.ai-docs/evals/` goes with it: it is a line of `/implementa`, which has none. The line that increment 1 proposed for `/progetta` waits too.

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-25:

- The design, its review and their `source/`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`, `.ai-docs/README.md`, ADRs 0031, 0040, 0053, 0069, 0076, 0090, 0093, 0097, 0102, 0120 and 0122 to 0126.
- The signed tokens of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`.
- `internal/contrast`, `cmd/generate`, `tokens/` and the doc of each path, at `5ec5192e`.
- The table of ARC, as `.ai-docs/sources.md` pins it: its row of 16 px.
- The font files of `fonts/`, as their projects published them.
