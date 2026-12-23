<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-contrast, 2026-12-23

- Skill: /revisiona
- Commit: `7e9e277` in the worktree `.claude/worktrees/contrast`.
- Reviews: `.ai-docs/reports/designs/2026-12-23-contrast.md`, with ADR 0034 and the doc changes of the same commit.

## Verdict

- **Ready with fixes.** No finding is blocking. Six are important, each with its fix and the check that proves it.
- The formula, the table and the signed measures are right: two critics checked them against the two sources, and one rewrote the formula on its own. What is weak is what the check says when its input is incomplete, and the plan of the one-way door.
- Level: full, as the design it reads: there is a one-way door. This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist. Lc is the number the formula gives. A pair is a role on a ground. "The trial" is the author's scratch code. "Tried" means that the fix was written in a copy of it and run.

Where each one is fixed:

| Work | Findings |
| --- | --- |
| Increment 1, the formula | 4, 6, 11 |
| Increment 2, the pairs | 1, 2, 4, 5, 8, 13 |
| Increment 3, the orders | 2, 12, 13 |
| Done in this run | 3, 9, 10 |
| None: a correction of the design | 7 |

1. **The check drops pairs in silence when its input leaves out a theme or a context** (Choice 1; Choice 5, "Risk").
   - The resolver fills a missing modifier with its default: an empty input is light with evidence. `Measure` compares `when` with the input as given, so the default never matches.
   - An empty input, or `{"theme": "light"}`, measures 85 pairs in place of 87. The two missing are those of `color.mark.ring`, and there is no error (principle 11). The provenance of increment 5 would be written without them.
   - Fix: `Measure` refuses, by name, an input that lacks a modifier some `when` names. Its doc says that the tokens are those the resolver gives for the same input.
   - Not chosen: `Measure` resolves the tokens itself. The seeded faults change a token in memory, and need to pass their own.
   - An unknown context and a dark input on light tokens also pass `Measure`. The resolver refuses the first, for whoever gives both the same input; the second is a wrong call, which the doc names.
   - Check: a test with an empty input and with each modifier left out. Tried: each is refused, and the full input still gives 87.
   - Important. Reproduced. Found by critics A and B.

2. **A file of rules with a member missing makes pairs pass** (Choices 1, 4 and 7).
   - With no `nontext`, the least contrast is 0: a role with Lc 0 on its ground "holds". With no `least`, two equal colours are "apart". `null` and a rule with no `on` give no pair and no error. An unknown `use` is judged as text.
   - Only the schema refuses these, and only the tests of `tokens/` run the schema. The closest part does refuse: `Read` of `internal/ramp/rule.go` stops on each missing path.
   - Fix: `ReadPairs` and `ReadConstraints` refuse by name a missing or null `nontext`, `least`, `on` or list, an unknown `use`, and an order of fewer than two tokens. The trial's test that accepts `{"$schema": ""}` changes with them.
   - Check: one case for each. Tried on ten files: each is refused, and the signed files still pass.
   - Important. Reproduced. Found by the author of the review and critic B.

3. **The one-way door had no backup, only two hashes** ("Doors and blast radius").
   - "Both sources saved by their SHA-256": a hash recognises a copy, and restores none. The copies were in the temporary folder of a job. ARC's page has no version, and says that it "may change, move, antecede, or be deleted with or without notice". The 14 and 16 px rows still have to be read from it.
   - **To decide,** asked on 2026-12-23: where is the copy kept? Recommended: in `~/.local/share/armorer/`, beside the other references. The user chose it.
   - Done: both files are in `~/.local/share/armorer/research/2026-12-23-contrast-sources/`, and `.ai-docs/sources.md` names the place. Their SHA-256 are those of the design.
   - Important. Verified. Found by the author and critics A and B.

4. **The test before the push fails on the code that was tried, and no increment runs it** (G5; "Doors and blast radius").
   - It must show "only the address of the document". On the trial it shows two lines: the package comment also quotes a title, "The Base APCA Math".
   - That title is in neither source: the document is called "LaTeX of the APCA-W3 Base Formula". The author wrote it from memory: the record of the session has it first in that comment, and in no file read before. No forbidden file is involved, but it breaks principle 15.
   - The Plan never names the test, and the design does not say why it leaves out `.ai-docs/`. The reason: the docs must name the library to forbid it.
   - Fix: the comment holds only the address and the day it was read. Increments 1 and 2 run two searches in `armorer/` before their commit, and their reports give the output:
     - `git grep -n -i -e apca -e sapc -- . ':!.ai-docs' ':!.claude'` prints one line, the address in `internal/contrast/contrast.go`;
     - `git grep -l -E '2126729|7151522|0?721750' -- . ':!*.md'`, the coefficients of luminance, `.ai-docs/` included, prints that file alone.
   - Check: tried on the trial with the comment corrected: one line, and one file. Today both print nothing.
   - Important. Reproduced. Found by the author and critics A and B.

5. **"Here the size decides" is true of half the cases** (Choice 3).
   - ARC allows at most Lc 90 above 36 px. A rule gives the smallest size a text has, so the limit applies only when that size is above 36. `color.text.primary` is declared from 18 px and measures 96.8 and 102.8 in light. A title of 40 px in it breaks the level Gold, and every test passes. "Up to 36 px" is only in the words of a `why`.
   - Fix: the sentence of Choice 3 goes into `.ai-docs/code/internal/contrast.md` corrected, and the case into its "What no test holds". It closes with the foundations of the type, which bring the first real sizes: each is measured at its own size.
   - Not chosen: a largest size in each rule now. Nothing uses a size yet, so nothing could compare it.
   - The test that settles it: `color.text.primary` declared at 40 px is refused. Tried: it holds at 36, and is refused at 40.
   - Important for critic A, minor for critic B. Reproduced. Found by critics A and B.

6. **After the first change of a colour, the signed table is a copy of what the code prints** ("What no test holds").
   - The 261 values are independent: another program gave them. Nobody may run that program again (ADR 0034), so a new value would come from the code under test. `.ai-docs/code/internal/oklch.md` already has the rule: "To add a row, run that code again, never this one."
   - Fix: `.ai-docs/code/internal/contrast.md` says that a new expected value comes from a second calculation, written from the document outside the Go code, and that the report of the change holds it. Both the critic and the design's `Plan` wrote one in Python, and both gave 261 of 261.
   - Check: in the review of a change that moves a literal, its report shows that calculation. No test can hold it.
   - Important. Inferred. Found by critic B.

7. **The design says that old scripts "hold code of the library", and they do not** ("Sources", the repository).
   - The sentence was written from the names of the files. 22 scripts of older reports import the package from outside the repository. None holds a coefficient of the formula, a definition of its functions, or the package itself. Searched by printing file names only: no script was opened.
   - So "nothing of theirs enters the repository", in ADR 0034, stands. The scripts stay as they are, photos of their date.
   - Fix: none in the code. This finding corrects the sentence.
   - Minor. Verified. Found by critic A, who had read the sentence as true; see "Rebuttal".

8. **Two rules of the table are Armorer's, not ARC's, and the design does not say so** (Choice 3).
   - The page has two marks with no number: one asks for a larger or heavier font, the other allows text that is no content. At weight 200 the cells of 18, 21 and 24 px have the second mark, and the design refuses them for `spot` too.
   - The most of Lc 90 above 36 px is written for body and fluent text. The design gives it to `spot` too.
   - Both are stricter, and no signed pair meets them. They matter for the sizes under 18 px, where more cells have the second mark.
   - Fix: both are named in `.ai-docs/code/internal/contrast.md`, and the second copy of the table in the test keeps the two marks of the page.
   - Minor. Verified. Found by the author and critics A and B.

9. **What already fails for the foundations of the type was only in the design** ("Pre-mortem").
   - At 16 px and weight 500, which ADR 0031 allows, four uses need Lc 75 and miss it: `state.error` 70.8, `state.warning` 72.0, `state.success` 71.2, and `text.inverse` on `action.destructive.pressed` 73.8. They hold at weight 600.
   - Done: the open point of `.ai-docs/topics/design.md` on the sizes of the text now names the design, this review, and findings 5 and 9.
   - Minor for critic B; the author had judged it important, but nothing reads those sizes yet. Reproduced. Found by the author and critic B.

10. **`craft.md` settled a legal question that the ADR leaves open.**
    - "So the two points above do not bind it": the design and ADR 0034 say that this is not verified.
    - Done: `.ai-docs/craft.md` says that the user accepted the risk and that nothing settles the question. ADR 0034 now also quotes the document's own words, "for web-based content": Armorer also covers printed pages.
    - Minor. Verified. Found by the author and critics A and B.

11. **One reason of Choice 2 does not hold.**
    - "The document takes channels from 0 to 255" does not ask for whole numbers: it says "Range: 0.0-255.0". Bytes still win, because the signed values were measured on them: 201 of 261 move without the rounding.
    - Fix: `.ai-docs/code/internal/contrast.md` gives that reason alone.
    - Minor. Verified. Found by critic A.

12. **The token source, in progress, now tests some of the same orders** (Choice 7, Plan 3).
    - `TestRolesKeepTheOrderTheirDescriptionsSay` compares the series and the states of `action.primary` by lightness. `constraints.json` will hold the same roles, and the plan does not say which one stays (principle 9).
    - Fix: increment 3 takes out of that test the pairs its constraints hold, and keeps the others. For each pair it takes out, the fault is seeded and the constraint refuses it.
    - Minor. Verified on work that is not merged. Found by critic A.

13. **"What no test holds" is short by three lines.**
    - A rule written twice is green. So is a `why` that no longer says anything. The first can be refused by the reader, by name; the second stays for the review, and the doc says so.
    - The table of the tests lists "a description on every member" of the schemas. The trial has no such test: with the description of `size` deleted, all is green. It was checked by a script, once.
    - Fix: increments 2 and 3 write that test for their schema, and see it fail first.
    - Minor. Reproduced. Found by the author.

## Doors

- **One-way: publishing the formula and the rows of the table from 18 px.** Approved by the user (ADR 0034). Its migration plan holds. Its backup now exists (finding 3). Its test needs finding 4 before the first push of increment 1.
- Every other change is two-way: 0.x, no consumer, no stored data.

## Since the last review

None: this design had no review before.

## Checks

Not applicable: no code changed.

## Independent critique

- Level: full, because the change holds a one-way door.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 10 findings, the first of 9 split in two: 9 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 167,526 tokens with the rebuttal, 4.1 minutes.
- Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 183,436 tokens, 4.2 minutes.
- Author: 11 notes, written before the first reply arrived. Finding 13 is the author's alone. Four notes were dropped, since nothing breaks: no word on the changelog, the folder of the two files, the origin of two seeded values, and no check of the colour as a screen shows it.
- The briefs, the replies and the rebuttal, word for word: `.ai-docs/reports/reviews/2026-12-23-design-contrast/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1a, the repository holds files of the library | Rejected | four searches that print names only: no coefficient, no `sapc`, no definition of its functions; 22 scripts import it | |
| A1b, the design says so, and its search leaves out `.ai-docs/` | Accepted: findings 4 and 7 | the design, "Sources" and G5, read | `held:` `.claude/skills/progetta/SKILL.md`, "Evidence before opinion": "Each claim says how sure it is" |
| A2 | Accepted: finding 1 | rerun: 87 pairs, then 85 for an empty input, a partial one and an unknown theme; with the fix, the first two are refused | `held:` `.ai-docs/principles.md`, principle 11. The fourth review with this class: next rung, the line below |
| A3 | Accepted: finding 5 | own run at 36 and 40 px | `work:` |
| A4 | Accepted: finding 3; the user chose | the design, read; the hashes of the copies, computed | `held:` `.ai-docs/principles.md`, principle 17: "a backup of what it can lose" |
| A5 | Accepted: finding 4 | the search rerun on the trial: two lines, then one with the fix | `held:` `.ai-docs/principles.md`, principle 15 |
| A6 | Accepted: finding 8 | the page's table and its legend, read | |
| A7 | Accepted: finding 10 | `.ai-docs/craft.md` and ADR 0034, read | |
| A8 | Accepted: finding 11 | the document, line 54 | |
| A9 | Accepted: finding 12 | the two tests compared | |
| B1 | Accepted: finding 1 | as A2 | as A2 |
| B2 | Accepted: finding 2 | own trial, before the reply; the fix tried on ten files | as A2 |
| B3 | Accepted: finding 6 | `.ai-docs/code/internal/oklch.md`, line 28; ADR 0034 | `held:` `.ai-docs/code/internal/oklch.md`, "The tests" |
| B4 | Accepted: finding 3; the user chose | as A4 | as A4 |
| B5 | Accepted: finding 4 | the title is in neither source; the record of the session has it first in the author's own comment | as A5 |
| B6 | Accepted: finding 5 | as A3 | |
| B7 | Accepted: finding 9 | the design's own table; the open points, read | |
| B8 | Accepted: finding 10 | as A7 | |
| B9 | Accepted: finding 8 | as A6 | |

One proposal, asked of the user on 2026-12-23, and added to `.claude/skills/progetta/SKILL.md`:

| Where | The line | What it would have caught |
| --- | --- | --- |
| "Give its tests" | "A function that reads a file or takes an input is also tried with each member left out, and with an empty and a partial input: each is refused by name, or the design says why not." | findings 1 and 2. Earlier ones of the class: `.ai-docs/reports/reviews/2026-12-22-changes.md`, A2 and B4; `.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`, B1; `.ai-docs/reports/reviews/2026-12-23-design-token-source.md`, B6 |

No case of `.ai-docs/evals/` for it: they test the two reviews, and this review caught both faults.

### Rebuttal

A1a went back to critic A, with its evidence. It ran the searches again, added two of its own, and withdrew it.

## Sources

All read on 2026-12-23.

- The design, ADR 0034 and the doc changes at `7e9e277`; ADRs 0011 and 0031; the engine; the design of the token source and its review; `internal/ramp/rule.go`, `internal/dtcg/dtcg.go`, `.ai-docs/code/internal/oklch.md`.
- The formula: `documentation/APCA-W3-LaTeX.md` of `Myndex/SAPC-APCA` at `40da6ee29cbe`, from the saved copy. The table and the levels: ARC's page, from the saved copy. Nothing else of that repository or of `apca-w3` was opened.
- The trial of the design, copied: Go 1.27.5 through mise. 24 changes of a use were run on it, all caught; three other faults, all green (finding 13); then the fixes of findings 1, 2 and 4.
- The token source in progress, in its own worktree, not merged: its test and its docs, read only.

Not verified:

- The increments as such: the trial used the token files in progress.
- The strict lint on the fixes tried.
- What the 22 scripts do: they were searched by name, never opened. A copy of ARC's table in one of them would not show in these searches.
- Whether the terms of the library, or the notice of the document, reach a formula written again: a legal question.
