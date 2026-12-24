<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Critique of the design of the reader of a line, 2026-12-24

The brief and the reply of the critic, word for word. The verdicts are in
`.ai-docs/reports/designs/2026-12-24-stroke-style-reader.md`. The draft and the scratch
repositories it names were of this run and are not kept.

The decisions of this work had the numbers 0033 to 0046 when this was written. They shipped as 0079 to 0092, in the same order.

## Brief

You are the independent critic of a design, before any code is written in the repository. Find what is wrong. Each finding with evidence anyone can rerun. The question of a design: does it do what was asked, no less and no more?

The request, as the user gave it: `/progetta .ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3.md 1`, which is to design increment 1 of that report: "**The reader learns a line.** `strokeStyle` by its eight names; its object form is refused by name. `internal/dtcg/tokens.go`, `value.go`, `read.go`, `read_test.go`, and `testdata/dtcg-2025.10.expected.json`, where 19 cases of the official suite change: 8 taken, 1 refused as a wrong value, 10 still not read. 5 files." The form (which line, on which state) is signed by the user and is not in question.

The work, whole:
- the draft of the design: /home/andreaaazo/.claude/jobs/f1d95a91/tmp/prog/draft.md
- its prototype, the difference to build: /home/andreaaazo/.claude/jobs/f1d95a91/tmp/prog/stroke.diff

The bar. Read these first, from the root of the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape (some are newer on the default branch: read them with `git show "origin/main:armorer/<path>"`):
- `.ai-docs/principles.md`, and `.claude/skills/revisiona/checklist.md`, both on origin/main;
- ADR 0023 in `.ai-docs/decisions/`, and the doc `.ai-docs/code/internal/dtcg.md`, both on origin/main;
- the design it builds on, with its prototype, on the branch `worktree-type-foundations-landscape`: `armorer/.ai-docs/reports/designs/2026-12-24-type-token-reader.md` and the folder of the same name, `source/reader.diff`;
- the plan it answers: section "Plan" of the report in the request, and its trial `source/plan/1-reader.patch`.

Scratch repositories where you can run things (Go 1.27.5; each is a git repository, outside the working tree). Copy one to a folder of your own before you change it:
- /home/andreaaazo/.claude/jobs/f1d95a91/tmp/go4 : the default branch, the reader of the type, then this increment (`git log --oneline`);
- /home/andreaaazo/.claude/jobs/f1d95a91/tmp/go5 : "one ink in print" as built, the reader of the type joined to the style sheet, then this increment.
Run the tests with `G4=<your copy> /home/andreaaazo/.claude/jobs/f1d95a91/tmp/g4.sh test ./internal/dtcg`, and the lint with `. /home/andreaaazo/.claude/jobs/f1d95a91/tmp/env.sh; CONF=<your copy>/tools/checks/config/go/golangci.yml G4=<your copy> /home/andreaaazo/.claude/jobs/f1d95a91/tmp/g4.sh lint`. In these copies `python3` is refused by mise: use `/usr/bin/python3 -I`.

The text of the format, at the commit the project pins: /home/andreaaazo/.claude/jobs/f1d95a91/tmp/spec/composite-types.md, "Stroke style"; the official schema in `tokens/testdata/dtcg-2025.10/format.json` of a scratch copy.

Your limits: no `WebFetch`; no long test (no browser suite, no `task test`; the commands above take seconds); nothing written in the working tree or in the scratch repositories named above, only in a copy of your own under /home/andreaaazo/.claude/jobs/f1d95a91/tmp/critic-stroke/; never open the code, the tests or the data of `apca-w3` or `SAPC-APCA`; no push, no commit in the real repository.

Return your findings numbered, the gravest first, each with its gravity by the "Scale of gravity" of the checklist, how sure it is (verified, reproduced, inferred), its evidence as a command and what it printed or a path and line, and its fix. Say also which claims of the draft you reran and held. Then the strongest case for a runner-up the draft rejected. If you find nothing of a gravity, say so.

## Reply

- I was given the draft, its prototype, the plan it answers, the bar, and scratch repositories. I was not given the author's verdict or the critique of this draft. I ran no browser test, no `task test` and no `task verify`.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch and Read were not used.

**Blocking: none. Important: 2. Minor: 5.** The prototype does what was asked, and I found no wrong behaviour in it. The findings are about the reasoning, one missing test, and evidence that does not hold as written.

All my copies are in `/home/andreaaazo/.claude/jobs/f1d95a91/tmp/critic-stroke/`, called `$C` below. `T` is its parent. `REPORT` is the folder `/home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape/armorer/.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Choice 2 rejects the eight constants on two reasons that do not hold, and never names principle 3** ("The strictest type: an enumeration over a string"). (a) The draft says "eight names, of which the code uses none". The reader's own list would use all eight, exactly as `[]Unit{Pixel, Rem}` does. The draft accepts that same use for `Pixel` and `Rem`. (b) It claims consistency with "the 18 words of the weight". Those words are listed only to be refused as `Unsupported` and never become a value. The only closed set of texts in this package that does become a value is `Unit`, and it has exported constants. So the chosen form departs from the nearest pattern (principle 13). In practice, increments 2 and 3 write `dtcg.StrokeStyle("dashed")` by hand, and a slip such as `"dahsed"` compiles. **Fix:** take the constants, or keep the text and rewrite the row with the true reasons, naming principle 3 and `Unit`. | important | `read.go`: `readAlias` refuses `weightWords()`; `readDimension` has `case !slices.Contains([]Unit{Pixel, Rem}, Unit(text))`. `value.go` declares `Pixel Unit = "px"`. I built the option in `$C/const`: tests `ok`, lint `0 issues.`, 15 insertions and 5 deletions over the prototype. Handwritten uses: `REPORT/source/plan/2-generator.patch:548` and `3-tokens.patch:728`. | reproduced | another closed set of the package kept as a value without constants, or a rule of the project against exported names used only inside their package |
| 2 | **Half of G3 has no test.** G3 says a line "never stands for another type", seen in "one test". `TestResolveGivesTheLineThatAnotherNames` only shows line to line. No test has a line that names a size, or a size that names a line. The code is right today, through the generic rule of the type's reader. But an exemption for lines, in either direction, passes every test. **Fix:** two rows beside the other `TypeMismatch` cases in `read_test.go`: a `strokeStyle` naming a dimension ("size is a dimension"), and a dimension naming a line ("line is a strokeStyle"). Correct the G3 row and the "Tests" table. | important | `/usr/bin/python3 -I $C/mut.py $C/mut $T` printed `ALIVE resolve.go` twice: once with `start.kind != typeStrokeStyle &&` added to the condition in `follow`, once with `next.token.Value.kind() != typeStrokeStyle &&`. My probe confirms the present behaviour: `TypeMismatch ... at b: a is a strokeStyle` and `... at b: a is a dimension`. | reproduced | a test of the diff that fails on either change |
| 3 | **"Increments 2 and 3 ... apply and all tests pass" is false on the base the draft names just before it**, "one ink in print" as built. With the documented `git apply --unidiff-zero`, both patches apply without a word, but at the wrong lines, and `css.go` has a syntax error. With `patch -p1`, the hunks land and `internal/css` still does not compile. The claim holds only on the older print of the third round (`go6`). This increment is not affected, but a reader would take the next step as proven on the real code. **Fix:** name the base, and say that increment 2 must be adapted to the print as built, whose views now hold a `role` and not a token. | minor | On a copy of `go5` with `patch -p1`: `internal/css/lengths.go:158:79: cannot use token (variable of struct type dtcg.Token) as role value in argument to sameColor`; `internal/css` and `cmd/generate` `[build failed]`. On a copy of `go6`, whose `read.go` is the prototype's: all packages `ok`. | reproduced | both patches building on `go5` as they are |
| 4 | **The source of the signed line is wrong.** "Goals" cites ADR 0042 for `edge.off` being `dashed`. That ADR is about the media of `page.*` and says nothing of a line. **Fix:** cite `REPORT/source/tokens/space.tokens.json` (`off`, with that exact description) and `.ai-docs/topics/design.md`, "`edge.off` dashed". | minor | `grep -rniE "dashed\|dashes\|edge\." armorer/.ai-docs/decisions` gives no line of 0042 and no `edge.off`. | verified | a line of ADR 0042 that states it |
| 5 | **Taking eight names when one is used departs from the written rule of the subset, and the draft does not say so.** ADR 0023: "accepts the subset Armorer uses ... each unused feature as unsupported, by its name". `dtcg.md`: `Unsupported` is "whatever is valid DTCG and no file of ours uses". Seven of the eight names are exactly that. The user asked for eight, so the choice stands. But "No ADR: ADR 0023 already has the subset" passes over it, the `dashed`-alone row does not name the rule it would satisfy, and the doc plan leaves that sentence false. **Fix:** say it in Choice 1, and add to the plan of `dtcg.md` why the eight enter together: one closed list, asked by the user. | minor | `git show origin/main:armorer/.ai-docs/code/internal/dtcg.md`, "The subset"; ADR 0023, "Decision". | verified | a text of the bar that already lets a type's whole list in |
| 6 | **The one surviving mutation is excused by a reason that is not true.** "No list of examples can see every word", but the official schema is a finite list, already in the repository, and one test can compare `strokeWords()` with it. The stated safety net, `TestOfficialSchemasTakeEachFile`, sees a ninth word only if a token file uses it, and only after increment 3. **Fix:** either accept the gap plainly ("an extra word is not seen until a file uses it"), or add the comparison in the tests of `tokens/`, where the schema lives. I would accept the gap: the list is eight fixed words. | minor | `$C/mut.py`: `ALIVE read.go '"inset", "dash",\n'`. The `strokeStyle` enum in `armorer/tokens/testdata/dtcg-2025.10/format.json` lists the eight words. | reproduced | the mutation failing a test today |
| 7 | **The row on the plan's trial reads as if its code took `none`.** "Three faults passed its tests: the word `none` ..." It did not: `none` is not in the trial's `strokeWords()`, and its `readAlias` refuses any other text as `InvalidValue`. The first two were faults planted by the author that the trial's tests missed, while the third, the line of `valueKinds`, is really in its code. **Fix:** "two planted faults passed its tests: ...; and it holds a line of `valueKinds` that nothing reads". | minor | `REPORT/source/plan/1-reader.patch`, hunks at `readAlias`, `strokeWords` and `valueKinds`. | verified | the trial accepting `"none"` |

**Runner-up: the eight constants of Choice 2.**
- They are the enumeration principle 3 asks for, and they follow `Unit`, the only like case in the package.
- The reader's list uses all eight, so none is speculative.
- The compiler then sees a misspelt name in the generator of increment 2 and the signed table of increment 3, both of which write the word by hand today.
- They cost ten net lines, and both lint and tests pass.
- The honest case against them: Go still lets any text become a `StrokeStyle`, and seven of the exported names have no reader outside the package.

**Right as it is: claims I reran, and held**
- **Request:** 5 files, eight names taken, the object refused by name; no more and no less in the code. `stroke.diff` is the same difference as in `go4`, apart from the scratch glue in `internal/css` and the tests of `tokens/`.
- **Format:** the eight words, their order and the object form match "Stroke style" and the official schema. The object of the test is valid; the trial's was not (`minItems: 1`).
- **Suite:** 19 rows change: 8 accepted, 1 `InvalidValue`, 10 still unsupported (9 as an object, 1 for `number`). Each agrees with the purpose of its fixture. Counts are 60 of 147 and 19 of 103, so 87 outside the subset.
- **G1:** with the plan's tokens laid over, 30 views of 81 tokens, each with `edge.off` = `dashed`.
- **G2:** 20,000 texts of my own near the eight names (no braces in mine): 0 differences from the list. `null`, `true`, `1`, `[]`, `{}`, each member alone, `"{}"` and `"{dashed"` are each refused by name. An escaped `"\u0064ashed"` is read as `dashed`, rightly. A type with no value is a group.
- **G4:** the two generated files are the same bytes on both bases, and the tests pass on both, those of the browser left out.
- **Lint:** `go5` gives 0 issues. `go4` gives 5, all in the scratch glue of `internal/css` and `tokens/`, none in `internal/dtcg`. The draft reports only the second base, so it should add these five.
- **Choice 3:** the trial of the plan reaches complexity 13 and one case in `readValue` reaches 11, both refused by the lint. The chosen form passes at +28 lines. I also tried a function that finds the alias itself: it is refused by `ireturn`, so I have no simpler form to offer.
- **Mutations:** of my 13, 10 are seen. The 3 alive are findings 2 and 6.
- **`Write`** refuses a line, as stated. The style sheet on `go5` refuses a token that is no colour, so pre-mortem 2 cannot happen there in silence.
- **Choice 4, doors and rollout:** I found no fault. An internal package, undone by one revert, and the order after the type's reader is right.

Not rerun: the author's exact set of 35 mutations, texts with braces around them in bulk, and the size of the split of `readValue` (+45, −10).

By the scale of the checklist this is "ready with fixes": findings 1 and 2, each with its fix above. Nothing was written in the working tree or in the named scratch repositories.
