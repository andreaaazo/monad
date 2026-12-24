<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of resolved-views-list, 2026-12-24

- Skill: /revisiona
- Commit: `e0a20500` in the worktree `.claude/worktrees/token-views`; the default branch read at `ba4051f2` (#257).
- Reviews: `e0a20500` alone. The commit under it, `7d11303d`, brings the measures of the canvases, which have their own review.
- **The author of the code and the reviewer are the same session.** So the judgement rests on two critics with an empty context. They got the code, the design, what was decided on it and the bar; never the conclusions of the author, nor the faults already tried. Every finding of theirs is here, with the answer of the author beside it.

## Verdict

- **Ready with fixes.** No finding is blocking. Three are important, each with its fix and the check that proves it.
- The code, the schema and every value hold. What is weak is what a program is told in `README.md`: one rule could be reversed with every test green, and none said what to take where no reader is there.
- Level: full, because a published interface of tokens changes. This is the first review of this code.

## Findings

Words used here: a *view* is one choice of `theme`, `context` and `medium` with every role resolved. *Forced colours* are those that a system imposes on every program, as in high contrast. A *fault* is a small change made on purpose, to see whether a test fails. The *fixes* are `source/fixes.diff` of this review; they apply on the commit of this report, with `git apply` from the root of the repository.

With the fixes, the unit tests and the lint are green. The 28 faults of `source/faults.py`, those of the critics among them, are all caught. So are the 134 faults of the implementation that still apply; the other three change words that the fixes rewrite.

1. **The rule for forced colours can say the opposite with every test green** (`tokens/views_test.go`, `TestReadmeTellsAProgramWhatTheFileCannot`).
   - The test holds the sentence in two pieces, and skips "colours" between them. "Where the reader forces the dark theme of the system" passes, and so does "the size of the text and not the colours". A program that followed either would take from its reader what they need to read. A rule added after the sentence passes too.
   - The author cut the sentence because the spelling check refuses "colour" in Go. The report of the implementation says that no fault survives in "each sentence a reader is told": that was wrong, since its faults changed only words that a test already read.
   - Fix: the section is read in one spelling, by a pattern the file already used for its title, and the test holds whole paragraphs. Not one pattern for each sentence: what stands between two of them would stay free.
   - Check: the six faults named `forced` fail `TestReadmeTellsAProgramWhatTheFileCannot`.
   - Important. Reproduced. Found by critics A and B.

2. **The section sends to "On paper", and nothing holds what is there** (`README.md`, "Colours outside a web page").
   - A program is sent there for the sign and the words of a state, and for the proof of a Brand page. The title can change, and the link breaks. The proof can go. "Their colour says which state it is" passes. `.ai-docs/code/tokens/tests.md` does not list the last two among what no test holds.
   - Fix: `TestReadmeOfPaperSaysWhatTheViewsSendTo` finds the title, and holds the three sentences.
   - Check: the five faults named `paper` fail it.
   - Important. Reproduced. Found by critic B.

3. **A slide or a cover written to a file takes what the machine prefers** (`README.md`, the row of `theme` and the line on forced colours; `tokens/armorer.views.schema.json`, `theme`).
   - The rule was: the choice of the reader, then the preference of the system, then light. Who writes the image of a cover has no reader there. So the same cover is dark or light by the machine that makes it, and on a machine in high contrast it takes the palette of that machine. ADR 0054 wants the PDF of a slide to look as its screen, and no ADR said which theme it takes. Brand is safe from the theme: it has one look.
   - **Asked, and decided (option 1a, the one recommended) by the manager session on the user's delegation:** the theme is the choice of who makes the work, or else light, and the colours are always those of the views. It holds where a program writes a file. A slide shown on a screen has a reader, whose theme and forced colours stay. The user confirms it before 1.0.0, with `input`, `tokens` and the sheet. Refused: only the forced colours (1b), since the theme would still follow the machine; an open point until the pieces are drawn (1c).
   - The coming work on the step of a chart (`396dbe93`) leaves open how a slide draws it under forced colours. This does not close that point, and does not contradict it.
   - Fix: the sentence of `theme`, the same in the schema and in `README.md`, and the line on forced colours. ADR 0117 has the decision, written in this run.
   - Check: the faults named `theme`, and the one named `forced: a file takes the system`, fail.
   - Important: the result changes from one machine to another, in silence. Verified on the text; that a program does so is inferred, since none exists. The theme was found by the author, the forced colours by critics A and B, who gave it as minor.

4. **`README.md` says too little of what a role is for, and names a folder that does not say it** (`README.md`, "Some roles are for one size or weight of text alone").
   - The file drops the descriptions, and they say more than sizes: a raised ground is never under body text, and highlighted text takes `color.text.inverse`. The only file of `tokens/context/` names no size and no weight.
   - Fix: "What each role is for is in its description, in `tokens/theme/`, and not in this file. Some are for one size or weight of text alone."
   - Minor. Verified. The missing uses were found by the author, the folder by critics A and B.

5. **The resolver document does not say the rule of the sheet where one reads of the theme** (`tokens/armorer.resolver.json`, `theme`).
   - It stands under `medium` alone. Fix: "On a sheet, always light." at the end of `theme`, held by the test of `medium`.
   - Minor. Verified. Found by critic A.

6. **Four more sentences of the section are free** (`README.md`, the table of a colour and the lines around it).
   - "The exact opposite, in OKLCH", "the same grey in sRGB", "the file holds the measures alone" and "its `views` are an object, by theme" all pass. `.ai-docs/code/internal/views.md` says that all this is held word for word.
   - Fix: the paragraphs of finding 1 hold them, and the doc says how.
   - Minor. Reproduced. Found by critic B.

7. **`tests.md` says that a test holds the colours of a canvas in the words of `medium`** (`tokens/views_test.go`, `TestReadersOfTheTokensAreToldTheThemeOfASheet`).
   - "Never in the colours of a window" passes. The values are safe: `TestCanvasesKeepTheColorsOfTheScreen` holds them. Fix: the test reads the sentence from the slide on.
   - Minor. Reproduced. Found by critics A and B.

8. **A test says "the file has 24 views, not the 24 choices of the document in their order"** (`tokens/views_test.go`, `TestViewsAreEveryChoiceOfTheDocument`).
   - With two views swapped it names neither. Fix: it names each place, what is there and what should be.
   - Minor. Reproduced. Found by critic A.

9. **The changelog says that the style sheet does not hold the measures of a canvas, and not that the views do not either** (`CHANGELOG.md`, the measures).
   - Fix: "The style sheet and the views do not hold them yet".
   - Minor. Verified. Found by the author.

Done in this run, since they are facts of `.ai-docs/` that the code proved wrong; all minor:

10. **`cmd.md` said that both writers refuse a new medium.** Only `internal/css` does. With `narrow` in the document the views are written, 30 of them, and the tests of `tokens/` stop it. Reproduced. Found by critics A and B; A gave it as important.
11. **`views.md` said how a measure enters the views, and the step stops the style sheet**, since the filter is one. It says now that the two forms enter together, or the filter splits. Reproduced. Found by critic A.
12. **ADR 0117 said "today 12", and still listed `slide` and `cover` as to come**; and nothing in `.ai-docs/topics/design.md`, where the version is decided, named what is owed before 1.0.0. Both corrected. Verified. The first was found by critics A and B, the second by critic A.
13. **`composition.md` named the style sheet alone as what leaves out the measures.** Verified. Found by the author.

What the author tried and found right:

- A resolver and a conversion to HEX written apart, in Python: 24 views, 744 values, none different.
- The branches that enter first, the step (`396dbe93`) and the reader of a transition (`bdd92ecd`), merged into a clone: `task generate` gives 32 roles in each view by itself, the style sheet is the one of the merge, and every test is green. Conflicts: `CHANGELOG.md` and four docs, `code/tokens.md`, `code/tokens/tests.md`, `topics/design/data.md`, `topics/icons.md`.
- A colour that a slide alone changes: nine tests of `tokens/` fail.

## Doors

- **`input`, `tokens`, the theme of a sheet and the theme and colours of a file: one-way from 1.0.0**, since a program will rely on them. Today they are two-way: nothing is released, and no product reads the file. The plan is in ADR 0117, "Consequences": what must enter before, and the yes of the user, still owed. "Open points" of `.ai-docs/topics/design.md` points to it now.
- All the rest is a two-way door. Blast radius: this module, and nothing deployed.

## Since the last review

- `.ai-docs/reports/reviews/2026-12-24-design-resolved-views-list.md`, nine findings on the design: eight are fixed. The fourth, "the tests hold fewer words than the design says", came back here as findings 1, 2 and 6.
- `.ai-docs/reports/reviews/2026-12-24-resolved-views.md`, seven findings on the first six views: all fixed, by the list or by its tests. Its fourth, "the rest of the section can go wrong with every test green", is of the same class.

## Checks

- `task check`: 0 issues, and the generated files are in line. `task test:unit`: nine packages green, the browser test included. The checks of the whole repository, `task --dir .. check`: green, run again on the commit of this report.
- Tools: Go 1.27.5, golangci-lint 2.16.0, `jq`, Python 3 and git, on clones outside the working tree.

## Independent critique

- Level: full, because a published interface of tokens changes.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 7 findings: 6 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn. Cost: 148,125 tokens, 2.6 minutes.
- Count B: 8 findings: 7 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn. Cost: 185,868 tokens, 2.6 minutes.
- Author: the theme of finding 3, the uses of finding 4, and findings 9 and 13 were written down before any reply.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-24-resolved-views-list/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | rerun: green with the sentence reversed; with the fixes, red | `held:` `.claude/skills/implementa/SKILL.md`, "The same for each sentence that tells a reader what to do". The line was there and did not catch it, so the next rung is asked: the proposal below |
| A2 | Accepted: finding 10, as minor | rerun: 30 views, six of them `narrow`, and the style sheet refuses. No gravity above minor fits: `task generate` stops and nine tests fail, so only a fact of `.ai-docs/` was wrong | `held:` `.claude/skills/revisiona/checklist.md`, which asks a review for the docs that no longer say what the code does |
| A3 | Accepted: finding 11 | rerun: both files refuse `layout.canvas.height` | |
| A4 | Accepted: finding 7 | rerun: green; with the fixes, red | |
| A5 | Accepted: finding 5 | the two descriptions, read | |
| A6 | Accepted: finding 12 | `grep` of 1.0.0 in the docs, and the ADR, read | |
| A7 | (a) accepted: finding 8. (b) accepted: finding 4. (c) to decide, answered: finding 3 | (a) rerun, the message is as it says; (b) and (c) the files, read | |
| B1 | Accepted: finding 1 | both changes rerun: green; with the fixes, red | as A1 |
| B2 | Accepted: finding 2 | the three changes rerun: green; with the fixes, red | as A1: a sentence that sends to another is held where it sends too |
| B3 | Accepted: finding 6 | the four changes rerun: green; with the fixes, red | |
| B4 | Accepted: finding 10 | as A2 | |
| B5 | To decide, answered: finding 3 | ADR 0054 and the line, read | |
| B6 | Accepted: finding 12 | the ADR, read; `jq` gives 24 | |
| B7 | Accepted: finding 4 | the descriptions of `tokens/context/brand.tokens.json`, read | |
| B8 | Accepted: finding 7 | as A4 | |

**Proposal, waiting for the yes of the user**, as the manager session asked; it holds nothing back. In `.claude/skills/implementa/SKILL.md`, at the end of the line "The same for each sentence that tells a reader what to do":

> Its test reads it whole, in one piece, and reads what it sends to: a word between two pieces changes unseen.

It would have caught findings 1, 2 and 6. No case of an evaluation goes beside it: `/implementa` has none.

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-24:

- The project at `e0a20500`: `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, the design, ADRs 0011, 0012, 0038, 0040, 0048, 0053, 0054, 0065, 0078, 0113 and 0117, `cmd/generate/`, `internal/views/`, `tokens/`, `README.md`, `CHANGELOG.md` and the docs of each path.
- The two branches that enter first, at `396dbe93` and `bdd92ecd`; `origin/main` at `ba4051f2`.
- `tools/checks/config/go/golangci.yml`, `misspell` with `locale: US`.

Not verified:

- That a program follows the words: none reads the file yet.
- The merge with `main` as it will be: the clone joined the branches as they are today.
- The tests of every module of the repository together: only CI runs them.
