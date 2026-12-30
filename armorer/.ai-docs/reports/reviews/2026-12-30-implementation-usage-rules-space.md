<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of usage-rules-space, 2026-12-30

- Skill: /implementa
- Commit: `docs(armorer): give the space and the shape a page of their own`, on the branch `worktree-usage-rules-space-and-shape`, over `c4573cae`. Written over `6afbff24`, and brought there with one conflict, in the words of `.ai-docs/code/docs.md`, where the facts of both sides stay.
- Answers: increment 7 of `.ai-docs/reports/plans/2026-12-25-usage-rules.md`, the last one, with no design of its own: `/progetta` found the form decided by ADR 0141 and by the three pages before it, and the manager session agreed.
- The critique: `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-space/critique.md`. The script: `source/` beside it.

A *fault* is a small change made on purpose, to see whether a test fails: *red* says that one does, *green* that none does. S1 to S34, C14, K21, X18 and X19 are the names of the rules in `.ai-docs/reports/plans/2026-12-25-usage-rules/rules.md`.

## Agreed

- The rules on space and shape go to a new page, `docs/space.md`, short, for who draws. No token, name, value or generated file changes; `cover`, `sheet`, `slide` and the examples of `docs/web.md` are not touched.
- Level: normal, because words change a meaning and each door is two-way. One critic.
- The session `manager-sessioni-claude` started the run and answered, on the user's delegation, on 2026-12-30. Each answer is the option that was recommended:

| # | Question | Answer |
| --- | --- | --- |
| 1 | How far does the page go? | what who draws decides. What a component will need stays inside |
| 2 | ADRs 0146 and 0143 contradict ADR 0006 on a dim edge and on a veil. What goes out? | "dashed, with no ground, and dashes say nothing else". Nothing on how dim, nor on the veil: both wait for the user |
| 3 | C14, "a state has no ground of its own", against ADR 0142 | C14 falls, and S20 goes out. The plan gave C14 to the user, by ADR 0080, which does not hold it: the manager tells the user |
| 4 | When is a line drawn between two groups: ADR 0080 or 0145? | ADR 0080 is the user's and comes first: space parts. Then the two cases in which a line is added |
| 5 | Does K21, the groups of a label, go out? | one line of the page, and its open point closes |
| 6 | Where do X18 and X19 go? | one density, X18, on the page with 44 and 36. X19 stays inside |
| 7 | The words that `docs/web.md` and `README.md` say again | shortened, with a link |
| 8 | After the critique: a line for the bar of `/implementa` ("The proposal", below) | the manager puts it to the user word for word; the commit does not wait |
| 9 | After the critique: two items of one line, a line apart or half? The description of `space.next` and ADR 0085 differ | the description stands, as built; the point stays open for the user |

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The page: how far apart; a line, a frame, a corner; what a control shows; what is in front; what stands where; rows and tables | `docs/space.md` | two-way until 1.0.0 | nine tests of `tokens/space_page_test.go`, eight of them red with no page, and the ninth, on a sheet, red by its two faults |
| 2 | Done. A row of `README.md` leads there, and `docs/program.md` and `docs/web.md` link to it | `README.md`, `docs/program.md`, `docs/web.md`, `CHANGELOG.md` | two-way | `TestTheReadmeLeadsToEachPage` and `TestPagesLinkToWhatIsThere`, by the faults |
| 3 | Done. The words said twice are gone: eight places of `docs/web.md` and three of `README.md` leave the list `waits`. What a table to compare does is on the new page alone | `docs/web.md`, `README.md`, `docs/home_test.go` | two-way | `TestARuleStandsInOnePlace`, with the old words put back: red |
| 4 | Done. The docs of the paths, the two open points closed, and the Map | `.ai-docs/code/docs.md`, `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/{tests,unheld}.md`, `.ai-docs/topics/design/space.md`, `CLAUDE.md`, `AGENTS.md` | two-way | read; the two files of the Map are the same bytes |

**What of the plan does not enter:** S5, S12, S19, S24, S25 and S26, which the foundations changed (ADRs 0142, 0143, 0150 and 0160). S1, S10, S16, S18, S27 and S28 say something else now, and the page and the descriptions follow the ADRs in force. T6 waits for the user.

**Each rule read against each medium.** What a control shows and what is in front are of a window, that of a program too, and the page says so over each part. A cover parts two texts in Inter by two lines, and the groups of its label by half; a sheet has four lines over a result; on a canvas composed whole its own page places each part.

**Each clause of the decisions, where it is.** Beside what the page says:

| ADR | In a description, or in another page | Inside, until a component |
| --- | --- | --- |
| 0142 | what a pressed fill draws, the line of a round mark, the node: the roles and `edge.attention` | the forms in forced colours; the 5 px between the ring and a word |
| 0143 | the lines round a dialog: `docs/motion.md`; the ink of a layer and of the line under its title: `docs/colour.md` and its role | the head of a menu, how a long one is cut, a dialog with no "Close", the focus after a removal, what was typed and Escape. The veil waits for the user |
| 0145, 0160 | the columns of a page that proves, the margin, the widths: `docs/web.md` | the 63.5 rem of a list with its pane |
| 0146 | the ink of the words: its role | a button that waits. The dim edge waits for the user |
| 0147 | a table of words, and where one folds: `docs/web.md` | the head that stays in sight, "Sort by", the order of the columns, where a number ends, the arrow that opens a list |
| 0149 | - | the row that stays under the finger, and the words while a list is read |

No ADR: ADR 0141 holds the structure, and no choice here is dear to undo.

## The faults

`source/faults.py` plants one fault at a time in a copy: 137 changes with the one that changes nothing, 109 red and 28 green.

- **Written by hand,** 32 in `source/faults.tsv`, 16 red: a distance of a token and of a cover, the edges out of step, the gap in each of the three pages to copy, an edge or a task left out, a rule on one token, the words of a description, the row of the page, a false count and another face. The rules turned round in words are green: `.ai-docs/code/tokens/unheld.md` names each, and a review reads them.
- **Listed from the diff,** each number, count, name and link of the lines that a page gained, changed into a near one. Green are the year of the licence; the words of a link that name another page, whose target is held; the 36 rem; the two examples of a title; "one line" and "half a line" with no token beside them; and the four lines of alignment.
- **Each two names in a row of the page, swapped:** 20, all red.
- Two holes were closed after the critic: a false count in the table of the three tasks, which no test read, and a title over paragraphs in another face.

## Surface

None: nothing listens, runs or keeps data.

## Rollout

- It reaches its readers with the push to the default branch: no version is published.
- After it, the owner opens `README.md` on the forge, follows "any of them, to place its parts and draw their edges", and from there one link of each kind: a part of `docs/web.md`, a part of `docs/colour.md`, `tokens/space.tokens.json`.
- The signal to go back: a rule of the page that a signed decision or an example of the package contradicts.
- **The rules of ADRs 0142 to 0151 and 0160 become public before the user signs them:** the manager session decided them on the user's delegation. Until 1.0.0 a revert takes them back.

## Checks

- Of the fast checks, on the final tree: `task check` of Armorer, with Go by golangci-lint 2.16.0 and the generated files in line; Python, JSON, TOML and the licences; the commit messages of the whole history; the parity of `CLAUDE.md` and `AGENTS.md`; the whitespace. All pass.
- The unit tests of `docs/` and of `tokens/`, whole, in parts of under two minutes, on the tree over `c4573cae`: all pass.
- Not run here: the check of the whole repository and the unit tests of the other packages, which the manager session runs on what it pushes, and CI after it.

## Verified

- Each sentence of the page against its ADR in force, by the author and by the critic, and the seven that were wrong read again after their fix.
- That two texts ask one line in Inter and two in Literata, and on a cover two in Inter: worked out by the test from the sizes, the lines and 250% of the single line, in every view.
- The Figma file, read only, on 2026-12-30, before this run: Brand Foundations and Color Specification. Nothing there contradicts the page. After a restart the session had no more the connector, so nothing was read again.
- The page, again, beside `docs/cover.md`, `docs/sheet.md` and `docs/slide.md` as `c4573cae` leaves them: the space between the groups of a label and the four lines over a result of a sheet are the same there, and no rule of the page is false for them.
- **Not seen:** the page as the forge draws it; any component drawn by these rules, since none is built. Not tried: anything with people.
- **The page is longer than the two before it,** about 1,400 words for 1,170: it holds the nine subjects of answer 1.

## Way back

Revert the commit. `README.md` and `docs/web.md` say their words twice again, and the list `waits` expects them.

## Independent critique

- Level: normal, because words change a meaning, by a two-way door.
- Critic: `.claude/agents/critic.md`.
- Count: 13 findings: 13 accepted, 0 rejected, 0 to decide. Cost: 141,398 tokens, 3.6 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-space/critique.md`. Nothing was rejected, so there is no rebuttal. The critic did not read the fixes.

### Verdicts

Each evidence was read again at its source.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important, fixed: the filled button of a confirmation is `color.action.destructive.pressed`, and a test holds the two names | ADR 0142, "the first button pressed" | `held:` `.claude/skills/implementa/SKILL.md`, "A rule written in two places is whole in both". The class came back from the run of the motion, so the next rung is the proposal below |
| 2 | Accepted, important, fixed: an item on the ring, outside a control and inside a row, a tab or an entry | ADR 0142, "the ring of the focus"; the rule `.filled:focus-visible` of `docs/web.md` | `held:` the same |
| 3 | Accepted, important, fixed: the table that does not fit starts at the margin, with a link | ADR 0160, "that line of ADR 0145 stands"; "A claim beside its proof" of `docs/web.md` | `held:` the same |
| 4 | Accepted, important, fixed: "a table of figures", and a link for one of words | ADR 0147, "Context"; ADR 0098, "Decision" | `held:` the same |
| 5 | Accepted, important, fixed: a control with no line gets one, and a filled button inside | ADR 0142, "the pointer" | `held:` the same |
| 6 | Accepted, important, fixed: what is true of the whole list, and where the proof goes with no room | ADR 0149, "Decision" and "Rejected" | `held:` the same |
| 7 | Accepted, important, fixed: "inside a row, over and under its words", and `--target-least` is back | the description of `space.read-row`; `td, th` of the page to copy | `held:` the same: a text made shorter is that rule in its second place |
| 8 | Accepted, minor, fixed: a page by the widths of its window, a part by its own | ADR 0160, "Context" | |
| 9 | Accepted, minor, fixed: "at least 44 px" | the description of `target.least` | |
| 10 | Accepted, minor, fixed: a line in `CHANGELOG.md` | the lines on `docs/type.md` and `docs/motion.md` | |
| 11 | Accepted, minor, fixed: a link for the node and for the contexts, no frame of a cover, the exception said by what it is, and what the four lines are | the page, read again | |
| 12 | Accepted, minor, an open point by answer 9 | ADR 0085, "Risks"; the description of `space.next` | |
| 13 | Accepted, minor, fixed: seven sentences, and S1 and S16 in the list | the test; `homes.psv` | |

The critic's runner-up, a page with no controls and no layers until a component exists, was weighed: answer 1 asks for both.

### The proposal

For `.claude/skills/implementa/SKILL.md`, "Write and prove", after "A rule written in two places is whole in both". It waits for the yes of the user, and the manager session carries it (answer 8):

> - A rule that leaves `.ai-docs/` for a page is read beside the "Decision" of its ADR, clause by clause:
>   the report has a row for each clause, on the page, in a description, or left inside and why.

It would have caught findings 1, 2, 3, 5 and 6: each is a clause that the page left out and nobody named. The table of "Points" is the first made so, after the critique. No case of an evaluation is seeded: the skill is not run by one.

## Sources

Read or run on 2026-12-30:

- The plan, its `rules.md` and `homes.psv`; ADRs 0077, 0079 to 0092, 0098, 0141 to 0151, 0160; `.ai-docs/topics/design/space.md`; the third design of the rules of space and shape; `docs/`, `tokens/`, and their docs.
- Go 1.27.5 and golangci-lint 2.16.0, which the project pins.
