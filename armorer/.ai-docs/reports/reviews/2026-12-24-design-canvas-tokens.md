<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-canvas-tokens, 2026-12-24

- Skill: /revisiona
- Commit: `41cba76` in the worktree `.claude/worktrees/level-references`; the default branch read at `7c5d827`, one ink in print at `e8f9f5a`.
- Reviews: `.ai-docs/reports/designs/2026-12-24-canvas-tokens.md` with its `source/`, ADR 0078, and the changes of the same commit to `.ai-docs/topics/design.md` and `/sistema-progetta`.

## Verdict

- **Ready with fixes.** No finding is blocking. Eight are important, each with its fix and the check that proves it.
- The 21 values, the files and the order hold: three readers rebuilt them. What is weak is what the design says of its neighbours, and three guards that let a value go in silence.
- Level: full, as the design it reads: published names of tokens are added, one-way from 1.0.0. This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist. Words used here:

- A *medium* is what a view is read on: `wide` (a window), `sheet`, `slide`, `cover`. A *view* is one choice of theme, context and medium.
- A *measure* is one of the seven signed lengths of a canvas.
- The *generator* is `cmd/generate`, which writes the style sheet from the tokens.
- *The draft* is the code of the design's three patches. A line number of code is one of the draft.
- *One ink* is the branch `worktree-one-ink-in-print`, which the design builds on.

`source/fixes.diff`, beside this report, holds the code and the texts of the fixes. To build it: `git archive e8f9f5a armorer`, then with `patch -p1`, in order, `reader.diff` of the type, `join.diff`, `canvases.diff`, `fixes.diff`. Two pieces of `canvases.diff` are refused there (finding 17), and `fixes.diff` brings them. All tests pass, the linter has 0 issues, and the style sheet keeps the bytes of one ink.

1. **The generator drops a measure of a window in silence** (`cmd/generate/main.go:144`, Choice 5).
   - It leaves out every `layout.` and `mark.` token, on every medium. ADR 0078 says the data language gives `mark.node` a value in a window. That day the style sheet lacks it and nothing says so.
   - The table of Choice 5 says "no silent value: yes" for this option, and refuses another option for this very fault.
   - Fix: leave the measures out on the sheet alone. Slides and covers are left out whole already. The bytes are the same today, and a node in a window stops the generator: `mark.node holds a dtcg.Dimension: no color`.
   - Not a list of the seven names: `mark.node` in a window would still go. Not `internal/css`, which would learn what a canvas is before it draws one.
   - Check: a node of 1.125rem in a file for `wide`. Green before, red after. Tried.
   - Important. Reproduced. Found by critics A and B.

2. **A new test refuses the signed tokens of the space** (`tokens/tokens_test.go:246`; the design, line 223: "The space: nothing changes").
   - With the signed space files laid over the draft, seven tests fail and the generator stops. Six are right: each asks for a row or a name. One is wrong: `TestMeasuresMeanTheSameOnEachCanvas` reads every length, and the space describes `space.next` in another way on a cover, on purpose.
   - Fix: that test reads the seven signed measures alone. And the plan says what each later work changes: its rows in the signed table, the grammar, what each file may hold, its lines in the changelog, and what the generator does with its group.
   - Check: with the space laid over, that test passes and the six others still ask for their row. Tried.
   - Important. Reproduced. Found by the author of the review.

3. **Three lines of the base become false, and the plan names none** (design, line 215).
   - One ink says that the generator refuses `slide`. It says so in main's ADR 0054, "Risks", and in `.ai-docs/code/tokens.md:36`. `.ai-docs/code/internal/css.md:48` adds: "the increment that brings `slide` changes this rule", the rule that prints every PDF in one ink.
   - This design brings `slide` as a choice of the tokens and rightly leaves the rule alone, since the style sheet draws no slide yet. As written, those lines ask this increment for a change it does not make, and they promise a refusal that is gone.
   - Fix: the plan names the three lines. They say: `slide` and `cover` are choices of the tokens; the generator leaves them out; the rule changes with the increment that gives the canvases their style sheet, with the test of a PDF. Until then `README.md` tells a product how to keep the colours.
   - Check: no line of `.ai-docs/` says any more that the generator refuses `slide` or `cover`. The review of the code reads it.
   - Important. Verified. Found by critic A, on the ADR; the two docs by the author of the review.

4. **A canvas can lose a measure that a window also has** (ADR 0078, "Risks").
   - The data language keeps `mark.node` and `mark.ring` in a file that every medium reads. A sheet that then loses its own ring takes that one: 2 px for 2 px, and no test sees it. The design had tried only the node of a slide, whose value differs.
   - Fix: a test that the file of each canvas holds all seven measures itself. It holds wherever the data puts the value of a window, so ADR 0078 need not choose that place.
   - Check: `TestEachCanvasWritesItsOwnMeasures`: `mark.ring is not in the file of the sheet`. Tried.
   - Important. Reproduced. Found by critic A.

5. **The way back for `slide` and `cover` does not exist** (design, line 161).
   - The design gives these two choices the same way back as the tokens, an alias marked `$deprecated`. In DTCG 2025.10 a token and a group take that mark. A choice of a modifier is only a list of files, and the modifier takes `contexts`, `default`, `description` and `$extensions`.
   - Fix: for one major version the old name and the new one read the same file, and the notice is in the description of `medium` and in the changelog. Tried with a second name for `slide`: the same 72 tokens. The generator refuses the second name until it is taught, so that rename teaches it. A test proves both names before 1.0.0.
   - To decide: which way back? **The user, 2026-12-24: two names over one file**, as recommended, against no way back. Written in ADR 0078.
   - Important. Verified on the official schema, and reproduced. Found by critic A.

6. **The views that the tests read are a list nothing compares** (`tokens/tokens_test.go:854`).
   - Goals G1 and G5 rest on `views()`, written by hand. Without `cover` in it every test is green, even with a cover 360 px high. The type adds `narrow` next, and nothing would ask for it there.
   - Fix: a test that each view of the document is in the list. Not a list made from the document: a medium lost there would then be lost in both.
   - Check: `TestEveryViewOfTheDocumentIsRead`, red without `cover`. Tried.
   - Important. Reproduced. Found by critic B.

7. **Two published names can leave the changelog unseen** (`tokens/tokens_test.go:646`, goal G5).
   - The test reads names of tokens. The choices `slide` and `cover`, one-way from 1.0.0, are none: their whole entry can go, and all is green.
   - Fix: a test that each choice stands in the changelog between backticks. The two entries on `medium`, of which the first still lists two choices, become one.
   - Check: `TestChangelogNamesTheChoices`, red without them. Tried.
   - Important. Reproduced. Found by critic B.

8. **A token asked for by name is not refused** (Choice 4, line 109; goal G3).
   - The request, and ADR 0076, say that a token some views lack is named when it is asked for elsewhere. The draft does so only when another token points to it. Code that looks for `layout.thing` in a window gets an empty token and no error.
   - No code asks by name today, so leaving it out is sound (principle 10). Saying that the promise is kept is not.
   - Fix: goal G3 is read as "a token that points to one its view lacks". The direct request, with its test, goes to increment 2 of the composition, whose generator is the first that asks by name.
   - To decide: with the first that asks, or now? **The user, 2026-12-24: with the first that asks**, as recommended. Written in ADR 0076 and in `.ai-docs/topics/design.md`.
   - Check: in increment 2, a slide that asks for `type.claim.unclear` is refused with the name and the view.
   - Important. Reproduced. Found by critic B.

9. **The file of a medium may have any name** (`tokens/tokens_test.go:478`). A slide read from `medium/deck.tokens.json` passes, and ADR 0078 fixes the path. Fix: `TestEachMediumIsOneFile` compares it. Tried. Minor. Reproduced. Found by critics A and B.

10. **The resolver document still says it holds colours** (`tokens/armorer.resolver.json`). Its name is "Armorer colour" and its description "The colour tokens of Armorer". Fix: "Armorer", and "The tokens of Armorer". No test and no output reads the two. Minor. Verified. Found by critic A.

11. **Four docs are not in the plan.** Minor. Verified. The first found by critic A, the others by the author of the review.
    - `.ai-docs/code/internal/contrast.md:79` says "the twelve views"; there are 24.
    - `internal/dtcg/error.go:43` and `.ai-docs/code/internal/dtcg.md:44` say every refusal is an `*Error`. That of `Permutations` now holds one inside.
    - "Foundations" of `README.md` does not say that measures exist, nor that the style sheet lacks them.
    - The function `isCanvas` leaves the sheet out, while the docs call the sheet a canvas. A name such as `isUndrawn` says what it means.

12. **Two neighbours are missing from "For the others".** Fix: a line in the plan for each. Minor. Verified on the files; what a merge does is inferred. The first found by critic A, the second by the author of the review.
    - The JSON of the views, on the branch `worktree-token-views`: it reads the same views, takes only colours and knows no medium. Whichever ships second decides whether canvases and measures are in it.
    - The motion, signed on `main` after the design: its choice `motion` is signed as the last of the resolver document, as `medium` is. `.ai-docs/topics/design/motion.md` says that no token is in both, and that the second to be built says which goes last. The views double or more, and the test of finding 6 asks for them.

13. **The test of the refusal has one modifier** (`internal/dtcg/permutations_test.go:78`). A message that names the theme and forgets the medium passes. Fix: a second case with theme and medium, `map[medium:slide theme:light]`. Tried. Minor. Reproduced. Found by critic B.

14. **Two of three heights follow from something** (design, line 140). A slide is 16 by 9, and A4 at 96 px to the inch is 793.7 by 1122.5, so 794 by 1123. Fix: a test on both, which closes the one fault the design let through. The height of a cover, 630, follows from nothing and stays for the review. Tried. Minor. Reproduced. Found by critic B.

15. **A description may name a measure that does not exist** (`tokens/tokens_test.go:420`). The test looks for `color.` alone. Fix: for `layout.` and `mark.` too. Tried. Not caught, and left to the review: the texts of `node` and `ring` swapped in all three files, and a description of `medium` that forgets the slide. Minor. Reproduced. Found by critic B.

16. **Two sentences of the report are ahead of their proof.** The 58 faults did not hold "each entry of the generator's list": `primitive.`, and `cover`, `slide` or `layout.` alone, were never tried. Critic B tried the four, and all are caught. And the sums take 29 lines, not 35. Nothing to fix in the code. Minor. Verified. Found by critic B and by the author of the review.

17. **The base moved after the design.** One ink has a new commit, `e8f9f5a`, which rewrote the line on `medium` in the changelog and its description in the resolver document. `canvases.diff` no longer applies to those two texts; all the rest does. `fixes.diff` holds both, joined. And `main` has given the number 0055 to an ADR on motion: `/consegna` renumbers this one, and the docs of the increment cite the new number. Minor. Reproduced. Found by the author of the review.

## Doors

- **One-way from 1.0.0: the seven names of the measures.** Signed (ADR 0065). Their plan holds: an alias marked `$deprecated`, which the reader must learn before 1.0.0, as the design says.
- **One-way from 1.0.0: the choices `slide` and `cover`.** Signed. Their plan was wrong, and is now that of finding 5, chosen by the user.
- Every other change is two-way: 0.x, no reader, no release.

## Since the last review

This design had none. Of the same files, `.ai-docs/reports/reviews/2026-12-23-design-token-source.md`:

| # | State |
| --- | --- |
| 2, the changelog is read both ways | holds for tokens; its class is back for the choices: finding 7 |
| 3, a hue word in a role | holds, on every view |

Since the design, on the neighbouring branches:

- One ink: finding 17. Its code is the same as at `7706f22`.
- The data language is committed, and its second crit says "ready with fixes". Its ADR 0043 gives the node 1.125rem in a window and 12 px on a sheet, ring included: it agrees with ADR 0078.
- The space took a decision on what is pressed, and its files of tokens are the same. `main` signed the motion: finding 12. The type did not move.

## Checks

Not applicable: no code changed. On the scratch copy with the fixes, the 58 faults of the design are all caught, the height of the slide too, and 13 of the 16 of critic B. The three others are two of finding 15, and a generator that names a medium or a group before it exists.

## Independent critique

- Level: full, because the design adds published names of tokens and holds a one-way door.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 8 findings: 7 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn. Cost: 136,290 tokens, 3.5 minutes.
- Count B: 9 findings, the eighth in two parts: 8 accepted, 1 rejected, 1 to decide, answered; 0 withdrawn. Cost: 132,838 tokens, 4.3 minutes.
- Author: 6 notes, written before the first reply arrived; one needed no fix, since the design already answers it. Finding 17 came after both replies.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-24-design-canvas-tokens/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | rerun: a node of 1.125rem in `wide`, exit 0 and the same bytes; with the fix, it stops | `held:` `.claude/skills/revisiona/checklist.md`, "Configuration and composition": "a definition dropped without a word" |
| A2 | Accepted: finding 3 | ADR 0054 of `main`, "Risks", and the two docs, read; with the data alone the generator still says `medium cover: neither wide nor sheet` | `bar:` the first line below |
| A3 | Accepted: finding 4 | rerun: the same two tests fail with the ring of the sheet and without it; with the fix, a third names it | `held:` the checklist, "Tests": "A fixture never gives the value that the fault would give". Not the first of its class: the next rung is a test, and the fix is one |
| A4 | To decide, answered: finding 5 | `resolver.json` of the official schemas, `contexts`; two names over one file, tried | `held:` `.ai-docs/principles.md`, principle 15 |
| A5 | Accepted: finding 9 | rerun: green; with the fix, red | |
| A6 | Accepted: finding 10 | the file, read; tests green with the new words | |
| A7 | Accepted: findings 7 and 11 | the two files, read | |
| A8 | Accepted: finding 12 | `cmd/generate/main.go` and `internal/views/views.go` of that branch, read | |
| B1 | Accepted: finding 1 | as A1 | as A1 |
| B2 | To decide, answered: finding 8 | `Resolve` is called by `Permutations` alone; ADR 0076, "Risks", read | `held:` `.claude/skills/progetta/SKILL.md`, "for each of its parts, whether it holds" |
| B3 | Accepted: finding 6 | rerun: both faults green; with the fix, red | `held:` the checklist, "Tests": "it runs on each value of the settings that gate what it checks". Not the first of its class: the next rung is a test, and the fix is one |
| B4 | Accepted: finding 7 | rerun: green; with the fix, red | `held:` `.claude/skills/progetta/SKILL.md`, "For each value and condition the design writes, name the test that fails". The same: the fix is a test |
| B5 | Accepted: finding 9 | as A5 | |
| B6 | Accepted: finding 13 | rerun: green; with the fix, red | |
| B7 | Accepted: finding 14 | the arithmetic, run again; the design's missed fault is now caught | |
| B8a | Accepted: finding 15 | rerun: both green; with the fix, the first is red | |
| B8b, the words "four times as wide" | Rejected | ADR 0065, line 38, asks that the thick part have no token, and it has none; the words are in the signed files, and `TestMeasuresOfEachCanvasAddUp` holds the four | |
| B9 | Accepted: finding 16 | `source/faults.py`, lines 202 to 217 | |

Two proposals, asked of the user on 2026-12-24. Both added to `.claude/skills/progetta/SKILL.md`:

| Where | The line | What it would have caught |
| --- | --- | --- |
| Phase 2 | "Each word the design makes true (a name added, a choice now accepted, a refusal taken away) is searched in the docs and the ADRs of the base it builds on: each line it makes false is in the plan." | finding 3 |
| Phase 4, "Give its tests" | "What the design says another work can leave as it is was tried: the signed data of that work laid over the draft, and each test that fails named, with what that work changes." | finding 2, which no line of the bar covered |

No case of `.ai-docs/evals/` for either: they test the two reviews, and this review caught both faults.

### Rebuttal

None: the one finding rejected is minor.

## Sources

All read on 2026-12-24.

- The design, its three files of `source/`, ADRs 0065, 0076 and 0078, and the report of the third round of the composition, at `41cba76`.
- One ink at `7706f22`, `14b8d57` and `e8f9f5a`; `main` at `0179696` and `7c5d827`, with its ADRs 0053 and 0054.
- The type at `8640ecf`; the space at `b5a4357` and `80e0b4b`; the data at `8d613fb` and `5b99d01`; the JSON of the views at `8382a8a`.
- DTCG 2025.10: the official schemas the project keeps in `tokens/testdata/dtcg-2025.10/`; by critic A, the text of the resolver module at `882ebd6`.
- The draft and the fixes run in a scratch copy: Go of `mise.toml` through mise, golangci-lint 2.16.0 with the configuration of `main`.

Not verified:

- The tests in a browser: they run in CI. The style sheet they read has the same bytes.
- The changes to the docs: the plan lists them, and none is written yet.
- What the reader of the type is once built: its patch is the draft of a design.
- The Figma file was not read again in this run: no finding is a choice of form.
