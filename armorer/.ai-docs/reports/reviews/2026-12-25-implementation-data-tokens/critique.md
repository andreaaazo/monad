<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of data tokens, 2026-12-25

A part of `.ai-docs/reports/reviews/2026-12-25-implementation-data-tokens.md`: the briefs and the
replies, word for word. Its verdicts are there.

## Critic A, the first half of the checklist

### Brief A

````text
You are critic A of a code change in the project Armorer, the design system in the folder `armorer/` of the repository at /home/andreaaazo/Dev/monad/.claude/worktrees/space-tokens (a git worktree, branch `worktree-data-measures`). Work from /home/andreaaazo/Dev/monad/.claude/worktrees/space-tokens/armorer. Paths below are relative to it.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK. The commit `da93478b` ("add the measures of a result"), over `cff92532`: read it with `git show da93478b -- .` and read each new file whole. It adds 9 tokens `data.*` (the line of a run and the space to the next, the same where runs are many, the line of zero, the step, the heights of a drawing and of a row, the gap of two groups) and gives `mark.node` and `mark.ring` a value in a window, with the values that a sheet, a slide and a cover change; what each generated file leaves out, in `cmd/generate/main.go`; a dash in a name and the refusal of two paths for one custom property, in `internal/css/css.go`; tests; `README.md`, `CHANGELOG.md` and the docs. Read files from the commit (`git show da93478b:armorer/<path>`) if the working tree has moved on.

WHAT WAS AGREED. Increment 2, "The measures of the data and of the node", of `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`, whose names, values and lists of media the user signed: the token files in its `source/src/tokens/`, the table in `.ai-docs/reports/systems/2026-12-24-data-foundations-2.md`, "Tokens". How they enter the generated files was designed in `.ai-docs/reports/designs/2026-12-24-values-in-the-style-sheet.md` and its review `.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md`, findings 6, 7 and 8, with the draft `source/data.diff`. Decided by the manager session on the user's delegation, and not reopened without new evidence: `mark.node` and `mark.ring` have one text on every medium (the data and the canvases had signed two); the signed descriptions, which stood on groups, are split between the tokens with no new fact; `data.run-small.thickness` has words of its own on a cover (ADR 0106). Signed by the user: charts are quiet, series are apart and never over each other, no colour of a category until a signed chart asks (ADR 0131). A rule of the project: a test holds the names, values, lists, links and selectors that a sentence takes from the data or the code, both ways, and no test copies the words of a sentence. Does the change do what was agreed, no less and no more?

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.claude/skills/revisiona/checklist.md`, `README.md` ("Design characteristics").

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for the gravity of each finding; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0065, 0072, 0078, 0088, 0103 to 0109, 0113, 0117, 0120 to 0123 and 0131); and these sections of the checklist, the first half by its table "The two halves": "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system". Another critic has the other half; do not spend time there.

THE FIDELITY OF THE DOCS TOO: read the doc of each path first (`.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/cmd.md`, `.ai-docs/code/internal/css.md`, `.ai-docs/code/internal/views.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`, `.ai-docs/topics/design/data.md`, `.ai-docs/topics/design/composition.md`, `README.md`, `CHANGELOG.md`), write what it says the change does, then find where the code or the data does otherwise, and which doc of the project the change made false and left alone. `README.md`, `CHANGELOG.md` and the descriptions of the tokens are what a product reads: is each sentence true, for a reader who has nothing else, and does it hold when that reader follows it on a page with no attribute, in a section with one, in a narrow window, in forced colours and printed?

RULES, by words: no `WebFetch`; no long test; nothing written in the working tree, no commit, no git command that changes state. Never read `../assets/`, never open Figma, and never write a link or a key of a Figma file. Try things in your own scratch copy: `/home/andreaaazo/.claude/jobs/7e94699d/tmp/critA` is empty and yours; in it make `monad/armorer` with `cmd internal scripts tokens results fonts go.mod go.sum mise.toml CHANGELOG.md README.md`, and `monad/monados/docs/benchmarks/boot.md` from the worktree. In a scratch copy run `. /home/andreaaazo/.claude/jobs/7e94699d/tmp/env` first: it puts the pinned Go and browser on the PATH. EVERY command that runs a test, a build, a browser or a script of faults starts with a cap of memory and of time, command by command: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <command>`, with `-timeout 60s` for `go test`; an exit of 137 or 124 is a fault seen, not a run to repeat. One such command at a time: the computer is shared. `go test ./cmd/generate ./internal/css ./tokens` is enough (about 15 s); add `-skip Browser` when the browser has nothing to say. After a fault in the tokens, write `tokens/generated/armorer.css` and `tokens/generated/armorer.views.json` again with `go run ./cmd/generate tokens generated/armorer.css > file`, through a temporary file, or the check of the generated files is all you see. Do not read the other files of that tmp folder, nor `.ai-docs/reports/reviews/2026-12-25-implementation-data-tokens/`: it holds the faults of the author.

REPLY, in English, as your final message: each finding numbered A1, A2, …, the most serious first, with its gravity, its `file:line`, what breaks and for whom, the evidence with the exact command and output, how sure you are (verified, reproduced, inferred), and the smallest fix. No finding for its own sake: where the work holds, say so in one line. End with what you tried that found nothing, and what you could not verify.
````

### Reply A

````text
- **Given:** brief A, for commit `da93478b` over `cff92532` (HEAD is `da93478b`, tree clean), with the bar, the agreement and the first half of the checklist. **Not given:** the author's report. I did not open the author's folder of faults. The brief says some points are decided, such as one text for the node on every medium. I took those as constraints, not as proof that the text is right.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.

**Verdict: ready with fixes.** Nothing is blocking. The values, names, media lists and code are what was agreed. The faults are in what a product reads, which is mostly `README.md`.

Paths are relative to `/home/andreaaazo/Dev/monad/.claude/worktrees/space-tokens/armorer`. The trial page is `/home/andreaaazo/.claude/jobs/7e94699d/tmp/critA/t/p.html`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **In forced colours, a chart drawn from the new section loses its step and its line of zero.** | important | `README.md:198-222`, `343-350`; trial 1 | reproduced | a sentence in `README.md` that gives the step and the zero an ink, or says to draw them as borders |
| A2 | **On a composed A4 page, `README.md` gives two widths for the line between two levels.** | important | `README.md:42-55`; `tokens/medium/sheet.tokens.json:123`, `:189`; `data.md`, "Direction" | verified | a line in `README.md` that says which one a composed A4 page takes |
| A3 | **The opening of `README.md` was left behind.** | important, by the words of the scale ("a doc outside `.ai-docs/` out of line"); small in practice | `README.md:14-17` | verified | the opening naming the measures of a result |
| A4 | **The node comes out at 22 px, not 18, when drawn as a border on a page with no `box-sizing`.** | minor | `README.md:219-222`, `346`, `348`; trials 1 and 2 | reproduced | `README.md` asking for `box-sizing: border-box` |
| A5 | **The table of `README.md` says less than the descriptions of the tokens.** | minor | `README.md:343-350` beside `tokens/data.tokens.json` | verified | those facts in that section |
| A6 | **Two project docs are now false or incomplete, and were left alone.** | minor | `.ai-docs/topics/design/composition.md:126`; `.ai-docs/topics/design.md:244` | verified | n/a |
| A7 | **The words of `mark.ring` are loose in dark and in Brand.** | minor | `tokens/mark.tokens.json`, the three files of `tokens/medium/`; `tokens/theme/dark.tokens.json:91`; `tokens/contrast.json` | verified on the data; the reader's confusion is inferred | a dark view where the ring, and not the violet, is what must be seen against the page |

**A1. Forced colours**
- The section tells a product to draw a run, a step, a zero and a node. The forced-colours block of the same `README.md` gives an ink to `.bar` and an edge to `.node`, and to nothing else in a chart.
- It does say that the browser "takes away every ground of yours", but it never names the step or the zero.
- A reader with forced colours sees the runs and the node, without the line that shows the difference and without the zero the runs stand on. Nothing reports it.
- `data.md`, "Open points", already knows this ("As a ground it is lost too") and leaves it to the canvases. That note is internal. The checklist asks for such a limit "in the doc they read, in the same change", and this is the change that publishes the thickness.
- Trial 1: each mark was drawn with its tokens as a `background-color`, with the forced-colours rules of `README.md` for `.bar` and `.node` copied after them. Command, after sourcing `env`, from `critA`: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 60 nice chrome-headless-shell --no-sandbox --user-data-dir=$PWD/t/prof --blink-settings=inForcedColors=true --window-size=1200,900 --dump-dom file://$PWD/t/p.html`

```
forced=true
run  200x6 bg=rgb(0, 0, 0)       page=rgb(255, 255, 255)
step 200x2 bg=rgb(255, 255, 255) page=rgb(255, 255, 255)
zero 200x1 bg=rgb(255, 255, 255) page=rgb(255, 255, 255)
node 22x22 bg=rgba(0, 65, 198, 0.8)
```

- The screenshot shows one black bar and the node, and nothing else.
- Smallest fix: one bullet in the new section, "Draw the step and the line of zero as borders: in forced colours a ground is taken away". Or add both to the `CanvasText` rule, with its line in the changelog.

**A2. Composed A4**
- `README.md:42-47` counts "a page of A4" among the canvases, and makes the line between the two levels four times `mark.tie`: 4 px on a sheet.
- `README.md:50-55` gives `data.step.thickness` to `sheet`, 1.778 px, and says only that "a slide and a cover take these from their composition".
- `data.md` counts "a composed sheet" as a canvas, where the composition draws the step. The token's own description agrees: "On a canvas it is the step of the composition".
- So whoever composes an A4 page from `README.md` can draw the step at less than half its width.
- Smallest fix: "A slide, a cover and a page of A4 composed whole take the step from their composition". `README.md` already draws this distinction for `layout.margin`.

**A3. Opening**
- It lists what the tokens are: colours, distances and edges, the measures of slides, covers and A4 pages, and motion. It then says the style sheet holds "the colours, the distances and the edges".
- The measures of a drawn result are missing from both lists, although `armorer.css` now has 11 properties for them. The previous commit, `cff92532`, did update this paragraph for its own group.
- Smallest fix: add "the measures of a drawn result" to both sentences.

**A4. Node size**
- `README.md` says that the ring is inside the node and is `--mark-ring` wide. It never says that a border needs `box-sizing: border-box`.
- The colour token asks for the ring "as an edge", which leads a reader to `width: var(--mark-node); border: var(--mark-ring) solid …`.
- That gives `node 22x22` with no forced colours too. Trial 2, the same page with `*{box-sizing:border-box}`, gives `18x18`.
- A ring drawn as an inset shadow is 18 px, but forced colours remove it. The `border` that the `.node` rule then adds would make it grow (inferred).
- The `.node` rule also writes `2px` where `--mark-ring` now exists.
- Smallest fix: add "with `box-sizing: border-box`" to the bullet at line 348. If the rule itself changes, it needs its line in the changelog.

**A5. Facts missing from the table**
- The step is given only "where the difference holds". The token also draws the short step, which stops at what the rule asks.
- `--data-plot-height` omits that it grows line by line, up to three times, when the words do not fit. A reader may treat it as fixed.
- The scale is "the line of zero, and those of a grid", but the colour bullet names only zero. `color.border.structure` covers both.
- Smallest fix: a few words in each row, or a link to `tokens/data.tokens.json`, as the section on space does for its own file.

**A6. Docs left alone**
- `composition.md:126` says "The style sheet leaves out a slide, a cover and the measures of a sheet". It now writes the node and the ring of a sheet: `--mark-node: 12px` under `@media print`. `cmd.md` and `tokens.md` say it right.
- `design.md:244` lists what is in `tokens/` as the colours, the measures of a canvas and the motion. The measures of a result are missing. The space already was.

**A7. Words of the ring**
- "The width of the ring around the node, which keeps it seen on any ground" now stands on every medium.
- The colour of the ring says "ink on paper, the ground itself on dark". There, `contrast.json` measures the node against the page and asks nothing of the ring ("On dark the ground is the ring").
- The words are signed and the single text is decided, so I do not ask to reopen that. This is evidence for the open point in `data.md`, where the user confirms them. The canvases' old text, "The width of the ring around the node.", is true everywhere.

**Runner-up: keep the canvases' two texts for `mark.node` and `mark.ring`.** Its best case is A7: the shorter text about the ring makes no claim that depends on the theme. The strongest case against it is that one name with two meanings breaks principle 9. A single text can still be the shorter one.

**Right as it is**
- Every value, unit and media list matches the signed `source/src/tokens/` and the table of the second round, on all media. I read them side by side.
- Splitting the group descriptions adds no new fact. The words of `data.run-small.thickness` on a cover follow ADR 0106.
- Review finding 6 is answered: the media are in the signed table and compared in every view. Finding 7 is answered: `narrow` stands and keeps the values of `wide`. Finding 8 is answered: the message, the edge cases of the dash, and two paths for one property, across views too.
- `ErrProperty` is an improvement on `data.diff`: it compares paths across all views, not inside one.
- `isLeftOut` narrows `mark.` to `mark.tie` on the three canvases. A canvas-only mark added later stops the style sheet instead of vanishing.
- "No context changes one", "a narrow window keeps the values of a wide one" and "paper has its own" are true of `armorer.css`. `--mark-ring` and `--data-scale-thickness` are equal on paper, so they are rightly not repeated.
- ADR 0131 is respected: no colour of a category, and no series drawn over another.
- The error for a page measure asked on a slide is not built. `data.md` says so and gives the reason: the user put direct requests with the first code that asks by name (ADR 0076). Not a finding.
- Door: two-way. Nothing is released and no product reads `data.*`. A revert loses nothing.
- `go test -timeout 60s ./cmd/generate ./internal/css ./tokens` in the scratch copy: all three `ok`, with the browser tests and the generated files.

**Tried, and found nothing**
- A text of another size in Product, which would make "a third of the text" false: all text that is read has one size in every context.
- Whether the rule on `print-color-adjust` covers these marks on paper: it names "a mark, a bar".

**Not verified**
- Real paper, a browser other than the pinned Chromium, and the real forced-colours mode of a system. I used the Blink setting.
- `data.md` points to `.ai-docs/reports/reviews/2026-12-25-implementation-data-tokens.md`, which is not in the commit. I take it as still to be written. If it does not ship with this work, that link is broken.
- I planted no faults of my own in the tokens. The strength of the tests belongs to the other critic.
````

## Critic B, the second half of the checklist

### Brief B

````text
You are critic B of a code change in the project Armorer, the design system in the folder `armorer/` of the repository at /home/andreaaazo/Dev/monad/.claude/worktrees/space-tokens (a git worktree, branch `worktree-data-measures`). Work from /home/andreaaazo/Dev/monad/.claude/worktrees/space-tokens/armorer. Paths below are relative to it.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK. The commit `da93478b` ("add the measures of a result"), over `cff92532`: read it with `git show da93478b -- .` and read each new file whole. It adds 9 tokens `data.*` (the line of a run and the space to the next, the same where runs are many, the line of zero, the step, the heights of a drawing and of a row, the gap of two groups) and gives `mark.node` and `mark.ring` a value in a window, with the values that a sheet, a slide and a cover change; what each generated file leaves out, in `cmd/generate/main.go`; a dash in a name and the refusal of two paths for one custom property, in `internal/css/css.go`; tests; `README.md`, `CHANGELOG.md` and the docs. Read files from the commit (`git show da93478b:armorer/<path>`) if the working tree has moved on.

WHAT WAS AGREED. Increment 2, "The measures of the data and of the node", of `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`, whose names, values and lists of media the user signed: the token files in its `source/src/tokens/`, the table in `.ai-docs/reports/systems/2026-12-24-data-foundations-2.md`, "Tokens". How they enter the generated files was designed in `.ai-docs/reports/designs/2026-12-24-values-in-the-style-sheet.md` and its review `.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md`, findings 6, 7 and 8, with the draft `source/data.diff`. Decided by the manager session on the user's delegation, and not reopened without new evidence: `mark.node` and `mark.ring` have one text on every medium (the data and the canvases had signed two); the signed descriptions, which stood on groups, are split between the tokens with no new fact; `data.run-small.thickness` has words of its own on a cover (ADR 0106). Signed by the user: charts are quiet, series are apart and never over each other, no colour of a category until a signed chart asks (ADR 0131). A rule of the project: a test holds the names, values, lists, links and selectors that a sentence takes from the data or the code, both ways, and no test copies the words of a sentence. Does the change do what was agreed, no less and no more?

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.claude/skills/revisiona/checklist.md`, `README.md` ("Design characteristics").

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for the gravity of each finding; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0039, 0078, 0105, 0106, 0113, 0120 to 0123); and these sections of the checklist, the second half by its table "The two halves": "Services", "Security", "Dependencies and cost", "Tests", "What is seen". Another critic has the other half; do not spend time there. The tests are your main ground: `tokens/data_test.go`, `tokens/space_test.go`, `tokens/tokens_test.go`, `tokens/sheet_test.go`, `tokens/browser_test.go`, `cmd/generate/main_test.go`, `internal/css/css_test.go`, `internal/css/values_test.go`. Which wrong value, name, medium, context, condition or sentence passes them all? What did a removed or changed test see before that nothing sees now (three were: a mark in a window among the views, a path with a dash, a value with a dash)? Can a new test pass with the thing it reads missing? Can the new refusal of two paths miss a case, or refuse a right one, in some order of the views and of the tokens?

THE FIDELITY OF THE DOCS TOO: read `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/tokens.md`, `.ai-docs/code/cmd.md` and `.ai-docs/code/internal/css.md`, write what each says the tests see, then find where they do not.

RULES, by words: no `WebFetch`; no long test; nothing written in the working tree, no commit, no git command that changes state. Never read `../assets/`, never open Figma, and never write a link or a key of a Figma file. Try things in your own scratch copy: `/home/andreaaazo/.claude/jobs/7e94699d/tmp/critB` is empty and yours; in it make `monad/armorer` with `cmd internal scripts tokens results fonts go.mod go.sum mise.toml CHANGELOG.md README.md`, and `monad/monados/docs/benchmarks/boot.md` from the worktree. In a scratch copy run `. /home/andreaaazo/.claude/jobs/7e94699d/tmp/env` first: it puts the pinned Go and browser on the PATH. EVERY command that runs a test, a build, a browser or a script of faults starts with a cap of memory and of time, command by command: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <command>`, with `-timeout 60s` for `go test`; an exit of 137 or 124 is a fault seen, not a run to repeat. One such command at a time: the computer is shared. `go test ./cmd/generate ./internal/css ./tokens` is enough (about 15 s); add `-skip Browser` when the browser has nothing to say. After a fault in the tokens, write `tokens/generated/armorer.css` and `tokens/generated/armorer.views.json` again with `go run ./cmd/generate tokens generated/armorer.css > file`, through a temporary file, or the check of the generated files is all you see. Do not read the other files of that tmp folder, nor `.ai-docs/reports/reviews/2026-12-25-implementation-data-tokens/`: it holds the faults of the author.

REPLY, in English, as your final message: each finding numbered B1, B2, …, the most serious first, with its gravity, its `file:line`, what breaks and for whom, the evidence with the exact command and output, how sure you are (verified, reproduced, inferred), and the smallest fix. No finding for its own sake: where the work holds, say so in one line. End with what you tried that found nothing, and what you could not verify.
````

### Reply B

````text
- **Given:** brief B: commit `da93478b` over `cff92532`, the files to judge it by, and half of the checklist (Services, Security, Dependencies and cost, Tests, What is seen). It gave no verdict of the author. I did not open the folder with the author's faults.
- **Tools in this run:** Read, Bash, WebSearch (not used), SubagentHandback.

**Result: no blocking finding, two important, five minor.** Names, values and media lists equal the signed token files (I diffed all five). What is wrong is one stale paragraph, tests that hold less than their doc says, and one refusal deferred.

**How to rerun:** `/home/andreaaazo/.claude/jobs/7e94699d/tmp/critB/try.sh <fault> [gen] [full]`. It makes a fresh copy, applies the fault from `faults.py` beside it, and regenerates both files with `gen`. It then runs `go test ./cmd/generate ./internal/css ./tokens` under the memory and time cap. `full` includes the browser test; without it, `-skip Browser`. The unfaulted baseline is green, browser included.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | The opening of `README.md` does not know this change | important | `README.md:14-18` | verified | a sentence there that names the measures |
| B2 | The grammar takes a colour word, a medium or a theme before `-small` | important | `tokens/tokens_test.go:911,916` | reproduced | a test that refuses `data.violet-small.gap` |
| B3 | The test of "a third of the text" takes runs that are not a third, and not whole pixels | minor | `tokens/data_test.go:26` | reproduced | a test that stops `slide11` or `cover18` |
| B4 | The new relation tests ignore the unit | minor | `tokens/data_test.go:26,39,52,67` | reproduced | a test that stops `units` |
| B5 | New sentences that take names and facts from the data have no test, and are not listed as untested | minor | `README.md:47-48,351-352`, `CHANGELOG.md:46` | reproduced | a test that stops `readmetie` or `readmenarrow` |
| B6 | ADR 0113 puts the refusal on a slide in this increment; it is absent, and the ADR still promises it | minor | ADR 0113 line 57, `data.md:80` | verified | a decision that moves it |
| B7 | Three small holes in what the tests hold | minor | below | reproduced | a test that stops each |

**B1, important: the opening of `README.md` is out of line.**
- It lists the design tokens as colours, distances and edges, canvas measures and motion. It then says "A style sheet of the colours, the distances and the edges … are generated from them".
- Since this commit the sheet also publishes 11 properties of a drawn result, and `tokens/` holds 9 new `data.*` tokens. The section at the end of the same README says so, so the file contradicts itself.
- It misleads whoever reads the first screen to learn what the file gives. By the scale, a doc outside `.ai-docs/` out of line is important.
- The same omission is in `.ai-docs/code/tokens.md:38`, the row of `generated/armorer.css` ("the roles, the distances, the edges and the place of the text").
- **Fix:** add "the measures of a drawn result" to both README sentences and to that row.

**B2, important: the dash opened a way past the grammar.**
- `isRoleName` splits a name on `.` alone, then looks for hues, themes, contexts and media among the parts. With `data\.[a-z]+(-small)?`, the part `violet-small` is no longer `violet`.
- `try.sh grammar` adds three names to the refused list. Output:
```
--- FAIL: TestRoleNamesFollowTheGrammar
    tokens_test.go:353: data.violet-small.gap is taken
    tokens_test.go:353: data.sheet-small.gap is taken
    tokens_test.go:353: data.dark-small.height is taken
```
- End to end, `try.sh rename gen full` renames the real `data.run-small` to `data.violet-small` in the tokens, their rows, the README and the changelog. All three packages are `ok`, browser included.
- `.ai-docs/code/tokens/tests.md:27-29` says a name "holds no colour word" and "No name holds a theme, a context, a medium". That is false for this new form. Names become a one-way door at 1.0.0.
- The new refused list has `data.violet.gap` and `data.sheet.gap`, but neither with the suffix.
- **Fix:** split with `strings.FieldsFunc` on `.` and `-`, and add the three names to the refused list.

**B3, minor: `TestARunIsAThirdOfTheText` is looser than its doc.**
- `tests.md:82-83` says "a third of the text of each medium, in whole pixels on a slide and a cover, where 56 px give 18". The test accepts anything from 0 to under 1 px below a third, and never asks for a whole pixel.
- `try.sh slide11 gen full`: a slide run of 11.4 px, gap 3.8, small 7.6 and 1.9, with their rows. All `ok`. A third of 36 is exactly 12.
- `try.sh cover18 gen`: a cover run of 18.6 px, gap 6.2, small gap 3.1, with their rows. All `ok`.
- Changing the value alone is caught by the signed table. This test exists for a value changed together with its row, and there it lets the change through.
- **Fix:** on a slide and a cover, ask for `run.Value == math.Floor(text.size/3)`.

**B4, minor: the four relation tests of a result compare `.Value` and never `.Unit`.**
- `try.sh units gen full` turns six measures of a sheet from px to rem, with their rows. All `ok`, browser included.
- The style sheet then prints `--data-plot-height: 200rem` and `--data-run-thickness: 5.333rem`, 16 times too large on paper.
- `TestAPageHoldsItsWidestText` and `TestAWindowStacksThenFoldsThenIsNarrow` do compare units, so the pattern exists.
- `TestASmallRunOnACoverIsUnderHalfARun` is also weak when its token is missing from the cover. The window's 0.25 rem comes through, and 0.25 is under 9 (by reading; the signed table catches that case).
- **Fix:** compare the unit with the one of `data.run.thickness`, or of `space.next` for the heights.

**B5, minor: sentences that break the rule "a test holds the names and lists a sentence takes from the data".**
- `try.sh readmetie`: the README says a window has "`mark.node` and `mark.tie` alone", and the changelog "`mark.tie` alone". All `ok`. Both are false.
- `try.sh readmenarrow`: the README says "A narrow window has values of its own. Paper keeps those of a wide one. Product changes `--data-plot-height`". All `ok`. All three are false.
- `TestReadmeNamesTheLengthThatAContextChanges` covers the section on space only.
- The list "What no test holds" in `tests.md` names neither sentence, so a review is not told to read them.
- **Fix:** one test compares the names after "In a window there are" with the `mark.*` of `wide`, in both files. Another derives from `marks()` that narrow equals wide. Or add both to that list.

**B6, minor: a refusal agreed for this increment is deferred, and the ADR is not in line.**
- ADR 0113, "Confirmation", asks for "the test that asks a slide for `data.plot.height` and gets an error by name, with the increment 'The measures'". This is that increment, and the test is absent.
- On a slide and on a cover the four tokens of a page resolve to the window's value, 14rem for the plot. That is the silent value the ADR was written against.
- `data.md:75-81` says so honestly, and defers it to the canvases by ADR 0076. But 0076 is about a token that is missing from a view. Here the token is present with a wrong value, so "not found" would not catch it.
- **Fix:** put it under "Open points" of `data.md` with that difference, and have whoever decided ADR 0113 confirm the move. No code reads these tokens on a slide today, hence minor.

**B7, minor: three small holes, each with every test green.**
- `try.sh tie`: `"mark.tie"` cut to `"mark.ti"` in `cmd/generate/main.go:188`. The "almost" cases of `TestRunLeavesOutTheLengthsThatAFileHasNoUseFor` cover no word of the canvas list, so a later `mark.tile` on paper alone would vanish unseen. **Fix:** one more case, on paper.
- `try.sh nocheckvalue`: `checkProperties` made to skip line styles. The refusal is tried on colours and a length only. **Fix:** one case with a line style.
- `try.sh sheetscale gen`: `data.scale.thickness` removed from the file of the sheet. It takes the 1 px of the window, so a later change of the window would move paper silently. `TestEachCanvasWritesItsOwnMeasures` protects the canvas measures from exactly this, `mark.ring` of a sheet included. **Fix:** give that test the `data.*` a medium must write.

**Runner-up, the strongest case for the option not chosen**
- Name it `data.small.*`, or `data.run.small.*`, with no dash. `internal/css` would keep its one-to-one map from path to property, so `ErrProperty` and its state across views would not exist, and B2 could not happen.
- It loses because the user signed `data.run-small`. I do not ask to reopen it.

**Right as it is: tried, and could not break**
- **Signed work:** values, units, media lists and names equal the signed files. The descriptions differ only as the brief says was decided.
- **The refusal of two paths:** one map runs over all views, so the order of views and of tokens does not matter. Colour against colour, colour against length, and a collision only in the last view are all tested. The one right case it would refuse is a token `window-wide` beside `window.wide`, which becomes no property (by reading). No such token exists.
- **The three tests removed or changed:**
  - Dash: single inner dashes are taken; leading, trailing and doubled ones are refused, each with its case.
  - A mark among the views: now left out on purpose, with a case for `mark.` and one for `marks.`.
  - A node on paper alone still stops the sheet. Putting the wide `"mark."` back on canvases fails two tests (`try.sh tieviews`).
- **Lists of a page alone:** `TestTheMeasuresOfAResultOnAPageAloneAreNamed` goes both ways by reading, and fails when the list is missing.
- **Counts in the docs:** the 24 lengths of `tests.md` are right (13 of the space, 9 of the data, 2 marks).
- **Services, Security, Dependencies and cost:** no service, port, secret, input from outside or new module.
- **What is seen:** nothing draws with these properties yet, so no render is due. The browser test reads each value on wide, narrow and paper.

**Not verified**
- `task check`, the linters and the licence check: not run.
- The measures drawn in a real chart: nothing draws one.
- A tidy-up note: `faults.py`, `try.sh` and the copy `t/` stay in my scratch folder. Nothing was written in the working tree.

Files behind the findings, under `/home/andreaaazo/Dev/monad/.claude/worktrees/space-tokens/armorer/`:
- `README.md`, `CHANGELOG.md`
- `tokens/data_test.go`, `tokens/tokens_test.go`, `tokens/space_test.go`
- `cmd/generate/main.go`, `cmd/generate/main_test.go`, `internal/css/css.go`
- `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/topics/design/data.md`
````

## Critic C, ADR 0132 alone

### Brief C

````text
Judge one decision, and nothing else: ADR 0132 of the project Armorer, before it reaches the default branch, where the body of an ADR can no longer change.

Where: the git worktree /home/andreaaazo/Dev/monad/.claude/worktrees/space-tokens, folder armorer/. Read it at commit 0534ace3 (`git show 0534ace3:armorer/<path>`), since the branch may be rebased while you read. The file is `.ai-docs/decisions/0132-the-code-that-draws-a-canvas-refuses-the-measures-of-a-page-and-no-reader-does-before-it.md`. The places that repeat it: "Open points" of `.ai-docs/topics/design/data.md`, "Canvases" of `.ai-docs/topics/design/composition.md`, "The result" of `.ai-docs/code/tokens.md`, its line in `.ai-docs/decisions/README.md`.

Two questions:
1. Does it hold? Check each fact it states against the code, the tokens (`tokens/data.tokens.json`, `tokens/space.tokens.json`, `tokens/medium/*.tokens.json`, `tokens/context/*.tokens.json`, the resolver document), `cmd/generate`, `internal/dtcg`, `internal/css`, `internal/views`, `README.md`, and the ADRs it names: 0065, 0076, 0077, 0083, 0088, 0105, 0113. Look for a token that its rule would wrongly refuse or wrongly let pass on a slide, a cover, or a page of A4 composed whole, and for a contradiction with an ADR in force that it does not declare.
2. Can the engineer who later writes the code that draws a canvas act on it with no other explanation: what to read, when to stop, with which error, what to take in place of what is refused, and which tests to write?

The bar: `.ai-docs/principles.md`, `.ai-docs/README.md` (what an ADR must hold), the ADRs in force, `.ai-docs/critique.md` for the form of a finding.

Limits: change nothing in the worktree and create no file there (PYTHONDONTWRITEBYTECODE=1 for Python); scratch files only in /home/andreaaazo/.claude/jobs/7e94699d/tmp/critic0132. Do not read `../assets/`, do not use Figma, do not search the web: everything needed is in the repo. No long test. A command that may not finish, or that plants a fault, starts with `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120`. Do not start other agents.

Give back at most six findings, the worst first, each with: what is wrong, the evidence with file and line or the command to rerun, how bad it is for the one who acts on it, and the exact words you would write instead. Say plainly which facts you checked and found true. If it holds, say so: no finding invented to fill the list.
````

### Reply C

````text
- Given: ADR 0132 at commit 0534ace3, the four places that repeat it, the bar, and read access to the worktree. Not given: the design of the canvas code (none exists), and any verdict of the author. I ignored what the ADR's own "Critique" says of itself. Nothing in the worktree was changed; its HEAD is still 0534ace3 and `git status` is clean.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

**Verdict.** The rule itself (refuse a token whose list names `wide`) holds. No listed token is wrongly refused on a slide, a cover or a composed A4 page. But the text must not merge as it is. Finding 1 replaces a measure with the wrong one, against ADR 0072, which is in force. Finding 2 gives an instruction that lets the refused value through in CSS.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **What to take in place of `data.group.gap` is wrong, and contradicts ADR 0072 without saying so.** | blocking | below | verified, and computed | an ADR after 0072 that parts two groups of runs by `space.next` |
| 2 | **"Leaves these out and does not stop" does not work for a style sheet.** On a slide inside a page the value is inherited. On `sheet` it would take the values away from printed pages. | important | below | verified in the files; inheritance inferred from CSS, not rendered | a render where a `data-medium="slide"` section, with nothing written for it, gives no `--data-plot-height` |
| 3 | **Two of the four refused measures get no replacement:** `data.plot.height` and `data.row.height`. The first is the ADR's own example. | important | below | verified | a line of ADR 0132, or of `composition.md` "Canvases", that says how high the drawing is |
| 4 | **The three tests leave half of the decision unproved.** | important | below | verified | a test in the list that fails when each clause below is removed |
| 5 | **"`cmd/generate` … asks for no name" is false.** | minor | below | verified | `Sheet` not looking up `Width`, `Ground` and `Ink` by path |
| 6 | **"No silent value: yes" is too strong.** Window tokens with no list pass on every canvas. | minor | below | reproduced | a list on `window.*` or `target.least` |

### 1. The gap between two groups (blocking)

- ADR 0132, "Decision", says "the gap between two groups is `space.next`, or `space.within` on a cover (ADR 0077)", as what replaces the refused measure.
- The refused token is `data.group.gap`: "What parts two groups **of runs**. The step stands in its middle" (`tokens/data.tokens.json`).
- ADR 0077 is about other groups. Its Context, line 16, says "two groups **of the label**", which are lines of text.
- For runs, ADR 0072, Accepted, line 37, says: "two groups [of runs] part by **one empty lane**".
- The signed source does exactly that. In `.ai-docs/reports/systems/2026-12-24-composition-of-media-3/source/shape.py:348-351`: `lane = (thing + cut) / (n1 + n2 + 1)`, and the second group starts at `(n1 + 1) * lane`. In `tokens.py:27-28` of the same folder, `space.next` and `space.within` are "Two groups of a label".
- The gap in the drawing therefore depends on the number of runs and is no token. I computed it from that formula:

| Canvas | 5 + 5 runs | 10 + 10 runs | What ADR 0132 gives |
| --- | --- | --- | --- |
| Slide | 101.1 px | 54.9 px | 56 px |
| Cover | 36.5 px | 20.6 px | 35 px |
| A4 | 28.8 px | 16.0 px | 25 px |

- **For the one who acts:** they draw the groups at the wrong distance, and the lanes no longer fill `layout.thing`. `composition.md:118` does not save them: it also says "the gap between two groups" without "of the label", and the word "lane" is not in that file.
- **Write instead** (joined with finding 3):

> What a canvas takes in their place comes from its composition: the step is four times `mark.tie` (ADR 0065); two groups of runs part by one empty lane, which is computed and is no token (ADR 0072). `space.next`, or `space.within` on a cover, parts the groups of the label, which are text (ADR 0077), and never two groups of runs.

- In `composition.md:118` write "The gap between two groups **of the label**", and add "two groups of runs part by one empty lane (ADR 0072)".

### 2. "Leaves these out" (important)

- **A slide inside a page.** ADR 0121 and `composition.md`, "What that increment takes over", plan `data-medium` for "a slide inside a page". `tokens/generated/armorer.css:120-135` declares `--data-plot-height: 14rem`, `--data-step-thickness` and `--page-margin` for the page, and custom properties inherit. A writer that only leaves them out of the slide's rule gives that slide 14rem, the silent value of driver 1. `composition.md:136-138` already has the tried answer, `initial`; the ADR says something else and does not name it.
- **A page of A4.** The writer knows only the medium `sheet`, for the composed page and for the page that flows. "Leaves these out" on `sheet` would remove `--page-margin: 48px`, `--data-plot-height: 200px` and the others from `@media print` (`armorer.css:166-177`), which flowing pages need. The ADR does not say that this bullet stops at slide and cover.
- **For the one who acts:** following the ADR to the letter brings back the fault it exists to stop, with no error.
- **Write instead:**

> Code that writes every token of a medium, as a style sheet, asks for none by name and does not stop. For a slide and a cover it writes no value of these, and where the canvas can stand inside a page it sets each to `initial`, or the value of the page is inherited. For `sheet` it keeps writing them, since a page that flows takes them: a page composed whole is told apart by the code that draws it, never by the medium.

### 3. No replacement for the two heights (important)

- The ADR says "What a canvas takes in their place comes from its composition", then lists the step and the gap only. `README.md:55-58` and `code/tokens.md` promise the same for all four, and also explain only the step.
- `composition.md`, "Canvases", does not give the height either. It exists only in a report's source, `build.py:257` and `:281-287`: the canvas, less its two margins, and on A4 less the title and the gaps, divided among the findings. Then `slot_of` takes off the cap of the claim.
- **For the one who acts:** the error stops them on `data.plot.height` and nothing says what to do next.
- **Write, after the words of finding 1:**

> The drawing has no height of its own: it takes what the canvas leaves, `layout.canvas.height` less two `layout.margin` and the height of the claim, and on a page of A4 less the title and the `space.part` between findings too, shared equally among the findings. No canvas draws a row of a table, so nothing replaces `data.row.height`.

- The last sentence is inferred: I found no table in the signed pieces that I read. The author should confirm it.

### 4. The tests (important)

"Confirmation" lists a slide and a composed A4 page that ask for `data.plot.height`, and a slide that asks for `data.run.thickness`. Not covered:

- **"A token whose list lacks the medium of the canvas is refused too".** No real token can prove it: all eight lists are the same and name `wide` (I dumped 3 contexts × 5 media). Without a planted token the clause can be deleted and every test stays green.
- **A cover, and any `page.*`,** though "Consequences" claims them.
- **The canvas in the message.** "Decision" asks that the error name the token *and the canvas*; "Confirmation" checks only "its name". For A4 the name must say composed page, since `sheet` alone would read as a contradiction of the list.
- **The missing token.** ADR 0076 gives that refusal to the same code (the user decided). ADR 0132 mentions it in "Context" and leaves it out of both "Decision" and the tests.
- **The style sheet bullet** of finding 2 has no test.

**Write instead:**

> None until a canvas is drawn. Then these tests:
> - on a slide, a cover and a composed page of A4, each of the eight tokens with a list stops, and the error holds the path of the token and the name of the canvas;
> - a planted token whose list is `cover` alone stops on a slide and passes on a cover;
> - `data.run.thickness`, which has no list, gives 12 px on a slide and 5.333 on a composed page of A4;
> - `type.claim.unclear` on a slide, which has no such token, stops with another error, that it is missing (ADR 0076);
> - a slide inside a page gets no value for the eight from the style sheet, and a printed page keeps them.

### 5. A false fact in "Rejected" (minor)

- `cmd/generate/main.go`, `deriveSheet`, passes `Width: "window.wide"`, `Ground: "color.surface.page"` and `Ink: "color.text.primary"`. `internal/css` looks each up by name (`css.go:162`, `values.go:155-168`) and refuses a missing one by name: `cmd/generate/main_test.go:133`, "on wide: no color.surface.page".
- The conclusion survives, since none of these is asked for on a canvas. But the body is fixed once merged, and the sentence hides the one existing pattern for this error.
- **Write instead:**

> on 2026-12-25 `cmd/generate` is the one reader of the document that is no test. It asks for three names, `window.wide`, `color.surface.page` and `color.text.primary`, for a window and for paper, and for none on a slide or a cover

### 6. Tokens with no list (minor)

- On a slide and on a cover `window.seam` (56rem), `window.stack` (23rem), `window.wide` (75rem) and `target.least` (2.75rem) keep the value of a window, have no list and pass. `motion.*` passes too, though `README.md:77-78` says a slide and a cover never move.
- `tokens/extensions.schema.json`, on `media`, already warns: "With no list the token names no limit here: its description, or the one of its group, may say one." The ADR drops that warning.
- Little harm: no composition would ask for them. But the chosen option's plain "yes" claims more than the rule does.
- **Add to "Risks":**

> | A token with no list that is for a window alone, as `window.*` and `target.least`, passes on a canvas with its value in rem | its words, or those of its group, say what it is for | none: a hope |

**Runner-up: the search by name, now.** Its best case is that the rule is about ten lines over `Token.Extensions`, which the reader already returns. Tested today against the eight real tokens, it would turn two "hope" rows into proofs, and a second reader could not forget it. It still loses: nothing calls it, which principle 10 refuses, and its signature would have to guess how a composed page is told from a flowing one, which no design has settled. The choice is right.

**Checked and true:**

- The four `data.*` measures list `wide`, `narrow` and `sheet`. The list is in `$extensions` under `io.github.andreaaazo.armorer`, and it stays after resolving in every medium, also where `sheet` overrides the value.
- Exactly eight tokens have a list, all the same one: the four and `page.margin`, `.measure`, `.names`, `.widest`. The compositions I read take none of them.
- On a slide and on a cover the four resolve to the values of a window: 14 rem for the plot, 0.125 rem for the step.
- On `sheet` the step is 1.778 px, and four times `mark.tie` is 4 px. `data.run.thickness` is 12 px on a slide and has no list.
- No token is an alias of a `data.*` or `page.*` token, so none escapes the rule that way today.
- The style sheet draws no slide and no cover (`isUndrawn`), and the views leave `data.`, `mark.` and `page.` out (`isLeftOut`).
- Refusing by the medium alone would pass a composed A4 page: right, and a good catch.
- The quoted "Confirmation" of ADR 0113, and finding 18 of the crit with 0.125 rem on a slide, are as cited. ADR 0113 points back to 0132 in its "Details" line, which is allowed to change.
- `TestTheMediaOfAPageAreNamed`, `TestTheMeasuresOfAResultOnAPageAloneAreNamed` and `TestTokensAreTheSignedOnes` exist and pass; I ran them in a scratch copy.
- ADRs 0065, 0076, 0083, 0088 and 0105: no contradiction found. ADR 0077 is cited for the wrong groups (finding 1). The one undeclared contradiction is with 0072, and finding 2 leaves the ADR out of line with the `initial` of `composition.md`.
- The register line, `data.md` "Open points" and `code/tokens.md` "The result" repeat the rule faithfully.

**Before the merge:** "Critique" says "No critic has read it", which is no longer true. It must name this critique and how finding 1 ended.

**To rerun the values:** the dump is `/home/andreaaazo/.claude/jobs/7e94699d/tmp/critic0132/dump.txt`, made by `cmd/dump/main.go` in the same scratch folder.
````

## The mutation trial

### Brief M

````text
A mutation trial of a code change in the project Armorer, the design system in the folder `armorer/` of the git worktree /home/andreaaazo/Dev/monad/.claude/worktrees/space-tokens. You change nothing there: read it, and work in your own scratch copy.

Read first, in /home/andreaaazo/Dev/monad/.claude/worktrees/space-tokens/armorer: `CLAUDE.md`, then `git show da93478b -- .` (the change: the measures of a drawn result as tokens, `mark.node` and `mark.ring` in a window, a dash in a name and the refusal of two paths for one property in the writer of the style sheet, what each generated file leaves out, tests, README.md, CHANGELOG.md), `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/cmd.md` and `.ai-docs/code/internal/css.md`.

RULES, by words: no `WebFetch`; no long test; nothing written in the working tree, no commit, no git command that changes state. Never read `../assets/`, never open Figma, and never write a link or a key of a Figma file. Try things in your own scratch copy: `/home/andreaaazo/.claude/jobs/7e94699d/tmp/trial` is empty and yours; in it make `monad/armorer` with `cmd internal scripts tokens results fonts go.mod go.sum mise.toml CHANGELOG.md README.md`, and `monad/monados/docs/benchmarks/boot.md` from the worktree. In a scratch copy run `. /home/andreaaazo/.claude/jobs/7e94699d/tmp/env` first: it puts the pinned Go and browser on the PATH. EVERY command that runs a test, a build, a browser or a script of faults starts with a cap of memory and of time, command by command: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <command>`, with `-timeout 60s` for `go test`; an exit of 137 or 124 is a fault seen, not a run to repeat. One such command at a time: the computer is shared. `go test ./cmd/generate ./internal/css ./tokens` is enough (about 15 s); add `-skip Browser` when the browser has nothing to say. After a fault in the tokens, write `tokens/generated/armorer.css` and `tokens/generated/armorer.views.json` again with `go run ./cmd/generate tokens generated/armorer.css > file`, through a temporary file, or the check of the generated files is all you see. Do not read the other files of that tmp folder, nor `.ai-docs/reports/reviews/2026-12-25-implementation-data-tokens/`: it holds the faults of the author.

Run the tests once with no fault first: a test that fails there does not count.

The trial: make four to six small faults in the change, one at a time, each put back before the next: a value changed, a condition inverted, an element left out, a list or an order changed, a sentence of README.md, of CHANGELOG.md or of a description that turns a rule round. Choose those that you think the tests would miss, where a wrong tokens, style sheet or text would reach a product, and not those that a glance says are held.

Reply, in English: a table with, for each fault, M1 to M6, the file and the exact change, why you chose it, and either the names of the tests that failed or "survived"; for a survivor, what would reach a product and the smallest test that would see it. Then the command you ran and its last lines for each survivor. End with what you could not try.
````

### Reply M

````text
# Mutation trial of `da93478b`: six faults, six survivors

All six faults passed every test of the commit, the browser test included. With no fault all three packages pass. A control fault (`data.run.thickness` on a slide, 12 to 13 px) fails `TestARunIsAThirdOfTheText`, `TestMarksOfAResultAreThirdsOfARun` and `TestTokensAreTheSignedOnes`, so the harness does see faults.

**The worktree changed while I worked.** At 06:57:36 four test files there were edited, not by me: `cmd/generate/main_test.go`, `internal/css/values_test.go`, `tokens/data_test.go`, `tokens/tokens_test.go`. I ran the six faults again on a copy of those tests, with `-skip Browser`. **M2, M5 and M6 are now caught; M1, M3 and M4 still survive.**

| | File and exact change | Why I chose it | Tests of `da93478b` | Edited tests |
| --- | --- | --- | --- | --- |
| **M1** | `internal/css/css.go`, `checkProperties`: `paths[name] = token.Path` runs only if `token.Value.(dtcg.Color)` holds | The refusal is tested on two colours and on a colour with a value, never on two values. Two values is the case that dashes make possible | survived | **survived** |
| **M2** | `README.md`, "Foundations": "In a window there are `mark.node` and `mark.ring` alone" → `mark.node` and `mark.tie` | A list taken from the data. `TestReadmeNamesTokensThatAreThere` also accepts the names of a slide | survived | `TestTheMarksOfAWindowAreNamed` |
| **M3** | `README.md`, "Foundations": `` [`tokens/data.tokens.json`](tokens/data.tokens.json) `` → target `tokens/space.tokens.json` | The link test only asks that the target exists | survived | **survived** |
| **M4** | `README.md`, "The measures of a result in a web page": "A narrow window keeps the values of a wide one. Paper has its own, … No context changes one." → "A narrow window and paper have values of their own, … A context changes `--data-row-height` alone, in product." | `TestReadmeNamesTheLengthThatAContextChanges` reads the section on the space alone | survived | **survived** |
| **M5** | `CHANGELOG.md`, measures of a canvas: back to the sentence before the change, "and none in a window. The style sheet and the views do not hold them yet:" | The likeliest real slip: a stale sentence | survived | `TestTheMarksOfAWindowAreNamed` |
| **M6** | `tokens/medium/sheet.tokens.json`: `data.scale.thickness` left out, generated files written again (they come out identical) | Equal to the value of a window, so the table cannot tell. `TestEachCanvasWritesItsOwnMeasures` read only the seven measures of a canvas | survived | `TestEachCanvasWritesItsOwnMeasures` |

## What would reach a product, and the smallest test
I wrote each test below in scratch. All pass with no fault, and each fails on its own fault.

- **M1: a wrong style sheet, in silence.**
  - I planted `data.run.small.gap` = 9rem beside `data.run-small.gap`. The correct writer stops: "data.run-small.gap and data.run.small.gap give --data-run-small-gap: two paths for one property".
  - With M1 the command succeeds and writes only `--data-run-small-gap: 9rem`. The signed 0.0625rem is gone, and so is the 1px of paper.
  - The new case "a color and a line for one property" does not see it, since the first path there is still a colour.
  - Test, one more case in `TestWriteRefusesAValueWithNoForm`:
    ```go
    {
        name: "two values for one property", want: ErrProperty,
        says:   "b.gap and b-gap give --b-gap: two paths for one property",
        change: repath(5, "b-gap"),
    },
    ```
- **M2 and M5: wrong text.** With M2 a product looks for a `mark.tie` that no window has. With M5 it reads that the node and ring are not in the style sheet, and copies the numbers. The edited tests now hold both; mine was nearly the same.
- **M3: a wrong link.** A reader who follows `tokens/data.tokens.json` lands on the space tokens. Test, in `TestReadmeLinksToWhatIsThere`: for each match of `` \[`([^`]+)`\]\(([^)]+)\) `` the two groups must be equal. All such links in `README.md` comply today.
- **M4: a wrong rule.**
  - A product would expect another row height in Product, or in a narrow window.
  - Test: let `TestReadmeNamesTheLengthThatAContextChanges` read the whole `README.md` and join every match, not only the one in the space section. It then says "--page-names in product, --data-row-height in product".
  - It sees that wording alone. The half about a narrow window, or the rule turned round in other words, still passes.
  - If you keep "words get no test", `.ai-docs/code/tokens/tests.md` should list this sentence. Its list of what no test holds "of a result" does not.
- **M6: nothing today, a silent drift later.** With the line of a window moved to 2px, the correct sheet keeps `1px` on paper. With M6 the line under `@media print` disappears and paper follows to 2px. The edited test holds it.

## Command and last lines of each survivor
Same command for all, in `/home/andreaaazo/.claude/jobs/7e94699d/tmp/trial/monad/armorer`, exit 0 each time:

`systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice go test -count=1 -timeout 60s ./cmd/generate ./internal/css ./tokens`

Every run printed three lines, `ok github.com/andreaaazo/monad/armorer/<package> <time>`:

| | `cmd/generate` | `internal/css` | `tokens` |
| --- | --- | --- | --- |
| M1 | ok 0.082s | ok 0.231s | ok 14.690s |
| M2 | ok 0.248s | ok 0.507s | ok 17.865s |
| M3 | ok 0.175s | ok 0.501s | ok 18.085s |
| M4 | ok 0.274s | ok 0.556s | ok 17.313s |
| M5 | ok 0.156s | ok 0.398s | ok 17.516s |
| M6 | ok 0.143s | ok 0.253s | ok 18.509s |

On the edited tests, same command plus `-skip Browser`:

| | `cmd/generate` | `internal/css` | `tokens` |
| --- | --- | --- | --- |
| M1 | ok 0.131s | ok 0.282s | ok 12.225s |
| M3 | ok 0.158s | ok 0.266s | ok 11.921s |
| M4 | ok 0.195s | ok 0.316s | ok 9.966s |

No run ended in 137 or 124.

## What I could not try, or left out
- **The fast checks** (`task check`: linters, licences, formats). They cover the whole repository and are not in the scratch copy, so I don't know if a linter would object to M1 or to my tests.
- **The edited tests with the browser.** I ran them without it. They may also have changed since my copy.
- **Two rows swapped in the `README.md` table of a result**, as `--data-step-thickness` with `--data-scale-thickness`. From reading, the test compares names and not uses, so I expect it to survive. `tests.md` does not list it.
- **Faults that `tests.md` already gives to a review**: the words of the measures, the colour of each mark, and `data.scale.thickness` or the node and ring of a window changed with their row.

One thing seen while reading, not a fault I planted: `README.md` never names `tokens/mark.tokens.json`, where the node and ring of a window are.

I wrote nothing in the worktree and ran no git command that changes state. My copies are in `/home/andreaaazo/.claude/jobs/7e94699d/tmp/trial`: `keep/` has my tests, `clean/` the commit, and `nowkeep/` the commit with the edited tests.
````
