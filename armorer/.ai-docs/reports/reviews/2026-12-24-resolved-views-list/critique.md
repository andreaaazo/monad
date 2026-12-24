<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the resolved views as a list, 2026-12-24: the critics' briefs and replies

A part of `.ai-docs/reports/reviews/2026-12-24-resolved-views-list.md`. It holds, word for word, what each critic was given and what it returned; only the home folder is written `~`. The verdicts are in the report.

## Brief A

You review a change of code before it ships. Find what is wrong. Each finding with evidence anyone can rerun. For the fidelity of its docs: read the doc of each path first, write down what it says the change does, then find where the code does otherwise.

Work in `~/Dev/monad/.claude/worktrees/token-views/armorer`, at commit `e0a20500`. All paths below are relative to it.

**The work**, one commit: `git show e0a20500 -- . ':!.ai-docs/reports' ':!tokens/generated'`. Read each file it touches whole, and the generated `tokens/generated/armorer.views.json` by `jq`. The commits under it are other works, already reviewed: the measures of a slide, a cover and a sheet came in with `7d11303d`. Do not review those, but the way this change meets them is yours.

**What was agreed**
- The design: `.ai-docs/reports/designs/2026-12-24-resolved-views-list.md`, and the decision `.ai-docs/decisions/0117-the-resolved-views-are-a-list-one-for-each-choice-with-its-input-and-tokens.md`.
- What was decided on that design after it was written, and wins on it:
  1. The measures of the canvases, `layout.*` and `mark.*`, are left out by one filter for the style sheet and the views, on `sheet`, `slide` and `cover` alone, named; a measure in a window must stop both files. The views hold a slide and a cover; the style sheet does not draw them.
  2. ADR 0117 names all that must come before 1.0.0.
  3. Where the system forces its colours, a program takes them on a screen; on a sheet it takes those of the file.
  4. The user has not yet confirmed the names and the rule of the sheet, which become one-way at 1.0.0: this is written as owed, and holds nothing back today.
  5. "On a sheet, always light" is said in the resolver document too, and a test holds it; every sentence that tells a reader what to do is held by a test.

**The bar**, each read whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md` ("Scale of gravity", and your sections below), the ADRs in force of the area: 0011, 0012, 0038, 0040, 0048, 0053, 0054, 0065, 0078, 0113, 0117.

**Your sections of the checklist**: Reversibility and blast radius; Configuration and composition; State and data; Start and storage; Deployment and update; Design system. Another critic reads the others.

**Read also** the code this change stands on: `internal/dtcg/permutations.go`, `internal/css/`, `scripts/generate`, `tokens/armorer.resolver.json`, `tokens/medium/`, `tokens/tokens_test.go`; and the docs, `.ai-docs/code/`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`.

**Not to open**, since they hold what the author concluded and already tried: `.ai-docs/reports/reviews/2026-12-24-implementation-resolved-views-list*`, `.ai-docs/reports/reviews/2026-12-24-design-resolved-views-list*`, `.ai-docs/reports/designs/2026-12-24-resolved-views-list/source/`.

**Rules**
- Read only. Write nothing in the working tree. No `WebFetch`, no long test, nothing over two minutes, no `rm -rf`. Never open anything of `Myndex/SAPC-APCA` or `apca-w3`.
- A clone at that commit is yours alone, to change as you like: `~/.claude/jobs/3c1752ee/tmp/rev2/a/repo/armorer`. Run Go there only so: `~/.claude/jobs/3c1752ee/tmp/rev2/go.sh a test -buildvcs=false ./... </dev/null` (a few seconds, the browser test included), or `~/.claude/jobs/3c1752ee/tmp/rev2/go.sh a run -buildvcs=false ./cmd/generate tokens generated/armorer.views.json </dev/null`.
- Sources as `.ai-docs/sources.md` says, at the pinned version, only the lines you need.

Return the shape that your own instructions give, in English.

## Reply A

- Given: commit `e0a20500` in `~/Dev/monad/.claude/worktrees/token-views/armorer`, the design, ADR 0117, five later decisions, the bar, and a clone to change. Not given: the author's report, its fault list and the two reviews; I did not open them. The brief states no verdict of the author.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash alone, with no web search. All mutations ran in the clone, which is clean again.

No blocking finding. Two are important, five minor. `S` below stands for `~/.claude/jobs/3c1752ee/tmp/rev2/go.sh`, run on clone `a`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The rule for forced colours is not held whole, against what was agreed ("every sentence that tells a reader what to do is held by a test").** The test holds the sentence in two pieces and skips the words between them, "colours". Those words say what the reader forces. Changed to "where the reader forces the dark theme of the system, take those, and none of the file", every test passes. A program that obeys it drops Armorer's dark theme for every reader on a dark system. `.ai-docs/code/internal/views.md` ("The tests") says this rule is held "word for word", so nobody will look. Likely cause: `misspell` with `locale: US` in `../tools/checks/config/go/golangci.yml` refuses "colours" in Go. The same file already avoids that with `Colou?rs` in `readmeOfTheViews`. Fix: match the whole sentence with a regular expression in that form. | important | `tokens/views_test.go`, `TestReadmeTellsAProgramWhatTheFileCannot`: `"- On a screen, where the reader forces the"`, then `"of the system, take those, and none of the file. …"`. Rerun in the clone: `sed -i 's/reader forces the colours of the system, take/reader forces the dark theme of the system, take/' README.md`, then `S a test -count=1 -buildvcs=false ./tokens ./cmd/...` gives `ok` twice. | reproduced (cause inferred) | a test that fails on that change |
| 2 | **`cmd.md` says a guard exists that the code does not have.** It says the rest goes to `internal/css` and `internal/views`, "which refuse by name what has no form: a new medium, and what is no colour in a window". `internal/views` refuses no medium. With `narrow` in the document, the style sheet stops, but the views are written with `narrow` in them. `views.md` says the opposite of `cmd.md`: the package names no medium. What really stops it is the order of `scripts/generate` (the style sheet first) and the schema tests. The day `internal/css` learns `narrow`, `task generate` writes it into the published file with no refusal, and whoever trusted `cmd.md` expects one. Fix: say that only `internal/css` refuses a medium, and that for the views the tests of the schema do. | important (minor if you count it only as a fact of `.ai-docs/`; I weigh it up because it claims a refusal) | `.ai-docs/code/cmd.md`, "What the generated files leave out is named here". Rerun: `sed -i 's/"wide": \[\]/"narrow": [], "wide": []/' tokens/armorer.resolver.json`. `S a run … generated/armorer.css` gives `medium narrow: neither wide nor sheet: uneven views`. `S a run … generated/armorer.views.json` succeeds, with 30 views, 6 of them `narrow`. | reproduced | a refusal of `narrow` by `internal/views` |
| 3 | **The recipe for bringing the measures into the views breaks the style sheet.** `views.md` ("Open points") says each group "comes in with its form in the schema, and its name then leaves `isLeftOut` of `cmd/generate`". `isLeftOut` is the one filter of both outputs, so taking `layout.` and `mark.` out of it stops `armorer.css` too. The step also omits the writer: `internal/views` needs a form, not only the schema. One filter is right today, as agreed. The doc must say that it splits, or that the style sheet needs its form first. | minor | `cmd/generate/main.go`, `isLeftOut` called in `resolveRoles`, read by `deriveSheet` and `deriveViews`. With the measures no longer left out: `write the style sheet: layout.canvas.height holds a value that is no color`, and the views refuse it too. | reproduced | the style sheet written after that step |
| 4 | **`tests.md` says a test holds the colours of a canvas in the words of `medium`; it does not.** The test asks only for the suffix ` of a window. On a sheet, always light: …`. "slide or cover, a canvas of one size, never in the colours of a window" passes. The values are safe: `TestCanvasesKeepTheColorsOfTheScreen` holds them. Only the sentence and the doc are wrong. | minor | `tokens/views_test.go`, `TestReadersOfTheTokensAreToldTheThemeOfASheet`; `.ai-docs/code/tokens/tests.md`, "`medium` but its end, the colours of a canvas and the theme of a sheet". Rerun: `sed -i 's/in the colours of a window. On/never in the colours of a window. On/' tokens/armorer.resolver.json`, then the tests: `ok`. | reproduced | a test that fails on it |
| 5 | **In the resolver document the rule of the sheet is not where a reader of `theme` looks.** `theme` still says "the choice of the reader, then the preference of the system, then light", with no exception. The exception stands only under `medium`. The design itself put the sentence "at the member `theme` itself, not in a note above it" (Pre-mortem 1) so that nobody prints a dark sheet. The schema and `README.md` do that; this document does not. What was agreed is met to the letter, since the rule is in the document. Fix: add "On a sheet, always light." to `theme`. | minor | `tokens/armorer.resolver.json`, the descriptions of `modifiers.theme` and `modifiers.medium` | verified | the exception written at `theme` |
| 6 | **What is owed before 1.0.0 is not where 1.0.0 is decided.** ADR 0117 names it all, as agreed. But ADR 0011 says the first consumer is named in "System" of `design.md`, and that this moves the version. "Version" there does not mention the yes of the user on `input`, `tokens` and the sheet, nor `narrow`, `motion` and the first type. This commit also takes the only point on the outputs out of its "Open points". Whoever moves the version can pass a one-way door with that yes still missing. Fix: one line in "Open points" that points to ADR 0117. The ADR is stale too: "today 12, 24 once `slide` and `cover` enter", while the file has 24. | minor | `grep -rn '1\.0\.0' .ai-docs/topics .ai-docs/code .ai-docs/overview.md`: only `views.md` lists them. `.ai-docs/topics/design.md`, "Version" and "Open points"; ADR 0117, "Context". `jq '.views\|length' tokens/generated/armorer.views.json` gives 24. | verified | a line in `design.md` that names them |
| 7 | **Three small faults in what people read.** (a) When only the order differs, the test says "the file has 24 views, not the 24 choices of the document in their order": it names no input, against principle 5. (b) `README.md` says the limits on size or weight of text are in the descriptions of `tokens/theme/` and `tokens/context/`; the only file of `context/` states none. (c) The forced-colours rule speaks of "a screen" and "a sheet". The PDF of a slide or cover, which takes `slide` or `cover`, is neither, so a program that exports one while the system forces colours has no answer. | minor | (a) reverse `views` in the generated file, run `./tokens`: `views_test.go:48`. (b) `tokens/context/brand.tokens.json`, two descriptions. (c) `README.md`, "Colours outside a web page". | (a) reproduced, (b) verified, (c) inferred: a decision on exported slides would settle it | (b) a size or weight in that file; (c) a line of `README.md` on that PDF |

- Runner-up: `contains`, one entry in the schema for each choice. It is the only form that lets a reader outside this repository detect a file cut short, or an input given twice with other colours; the chosen schema takes both. The reason given against it is that each medium adds entries. But the enums, the sentences, `README.md` and the test are already edited by hand for each medium, so the added cost is lines, not a new kind of work. It still loses today: no outside reader exists, and our tests compare the file with the document. The first product that vendors the file should reopen it.

Right as it is:
- The file has 24 views, 31 roles in each, one for each choice. A slide and a cover equal the window in every theme and context, by digest of `tokens`.
- Brand on a sheet has the same colours in both themes, so "Brand has one look in both themes" is true.
- One filter serves both outputs, on `sheet`, `slide` and `cover` by name. A measure in a window stops both, with tests on each.
- The style sheet leaves out `slide` and `cover` alone. A mutation that also leaves out `narrow` is caught by `TestRunRefusesFaultsAndWritesNothing`.
- The sentences for `theme`, `context` and `medium` are the same, whole, in the schema and in `README.md`, tied by a test to the default and the values of the document.
- The rule for forced colours, as written, is what was decided: the system's on a screen, the file's on a sheet.
- Reversibility: no consumer and no release, so a revert loses nothing. ADR 0117 and `views.md` name each later addition that is a major version, and the ADR says the user's yes is owed.
- State, start and deployment: no kept data, no service, no step of start. The file is rewritten whole, and a test and `task generate:check` keep it in line.
- `CHANGELOG.md` describes the new shape correctly under "Added". No six-view file was released, so no "Changed" line is due.
- One increment: the writer, the schema, the tests and the section of `README.md` do not stand apart.
- Every package passes in the clone at `e0a20500`, the browser test included.

## Brief B

You review a change of code before it ships. Find what is wrong. Each finding with evidence anyone can rerun. For the fidelity of its docs: read the doc of each path first, write down what it says the change does, then find where the code does otherwise.

Work in `~/Dev/monad/.claude/worktrees/token-views/armorer`, at commit `e0a20500`. All paths below are relative to it.

**The work**, one commit: `git show e0a20500 -- . ':!.ai-docs/reports' ':!tokens/generated'`. Read each file it touches whole, and the generated `tokens/generated/armorer.views.json` by `jq`. The commits under it are other works, already reviewed: the measures of a slide, a cover and a sheet came in with `7d11303d`. Do not review those, but the way this change meets them is yours.

**What was agreed**
- The design: `.ai-docs/reports/designs/2026-12-24-resolved-views-list.md`, and the decision `.ai-docs/decisions/0117-the-resolved-views-are-a-list-one-for-each-choice-with-its-input-and-tokens.md`.
- What was decided on that design after it was written, and wins on it:
  1. The measures of the canvases, `layout.*` and `mark.*`, are left out by one filter for the style sheet and the views, on `sheet`, `slide` and `cover` alone, named; a measure in a window must stop both files. The views hold a slide and a cover; the style sheet does not draw them.
  2. ADR 0117 names all that must come before 1.0.0.
  3. Where the system forces its colours, a program takes them on a screen; on a sheet it takes those of the file.
  4. The user has not yet confirmed the names and the rule of the sheet, which become one-way at 1.0.0: this is written as owed, and holds nothing back today.
  5. "On a sheet, always light" is said in the resolver document too, and a test holds it; every sentence that tells a reader what to do is held by a test.

**The bar**, each read whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md` ("Scale of gravity", and your sections below), the ADRs in force of the area: 0011, 0012, 0038, 0040, 0048, 0053, 0054, 0065, 0078, 0113, 0117.

**Your sections of the checklist**: Services; Security; Dependencies and cost; Tests; What is seen. Another critic reads the others.

**Read also** the code this change stands on: `internal/dtcg/permutations.go`, `internal/css/`, `scripts/generate`, `tokens/armorer.resolver.json`, `tokens/medium/`, `tokens/tokens_test.go`; and the docs, `.ai-docs/code/`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`.

**Not to open**, since they hold what the author concluded and already tried: `.ai-docs/reports/reviews/2026-12-24-implementation-resolved-views-list*`, `.ai-docs/reports/reviews/2026-12-24-design-resolved-views-list*`, `.ai-docs/reports/designs/2026-12-24-resolved-views-list/source/`.

**Rules**
- Read only. Write nothing in the working tree. No `WebFetch`, no long test, nothing over two minutes, no `rm -rf`. Never open anything of `Myndex/SAPC-APCA` or `apca-w3`.
- A clone at that commit is yours alone, to change as you like: `~/.claude/jobs/3c1752ee/tmp/rev2/b/repo/armorer`. Run Go there only so: `~/.claude/jobs/3c1752ee/tmp/rev2/go.sh b test -buildvcs=false ./... </dev/null` (a few seconds, the browser test included), or `~/.claude/jobs/3c1752ee/tmp/rev2/go.sh b run -buildvcs=false ./cmd/generate tokens generated/armorer.views.json </dev/null`.
- Sources as `.ai-docs/sources.md` says, at the pinned version, only the lines you need.

Return the shape that your own instructions give, in English.

## Reply B

- Given: commit `e0a20500`, the design, ADR 0117, the five later decisions, the bar, and a clone at that commit. Not given, and not opened: the implementation and design reviews of this work, and the design's `source/`. The brief did not state the author's conclusion. The commit's `--stat` showed me that a `faults.py` exists; I did not open it.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

No blocking finding. The code and the generated file are right wherever I attacked them. The weak part is what holds the words of `README.md`, plus some docs that say more than the code does.

I ran 25 one-line changes in the clone, each restored afterwards. "Alive" means every test I ran stayed green: `cmd`, `internal` and `tokens` for the first batch, `cmd` and `tokens` for the last two in `README.md`. The clone and the working tree are clean.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The forced-colours rule can be reversed with every test green.** Decision 5 says a test holds every sentence that tells a reader what to do. The test holds this one as two fragments and leaves out the object between them ("colours"). `misspell` runs with `locale: US` (`../tools/checks/config/go/golangci.yml:322`), which may be why; that reason is my inference. In practice, a later edit can make a program ignore the forced colours of its reader, and nothing fails. Fix: match the whole sentence, for example with `colou?rs` as `readmeOfTheViews` already does, and anchor it from its bullet to the next one. | important | `tokens/views_test.go`, `TestReadmeTellsAProgramWhatTheFileCannot`, the entries "- On a screen, where the reader forces the" and "of the system, take those, …". Alive: "forces the size of the text and not the colours of the system, take those, …". Alive: adding "On a slide, take those of the system." after the rule. | reproduced | a test that fails on either change |
| 2 | **The pointer to "On paper" is held, but what it points to is not.** The new section sends a program to `[On paper](#on-paper)` for the sign and words of a state, and for the proof of a Brand page. The heading can be renamed, which breaks the link. The proof instruction can be deleted. The rule on signs can be reversed. The link test skips anchors on purpose (`[^)#]+`). `.ai-docs/code/tokens/tests.md`, "What no test holds", does not list the proof, the heading, or the sentence on the sign and the words. | important | Alive: `### On paper` to `### In print`. Alive: "Print a proof of a Brand page before a print run." removed. Alive: "Their sign and their words say which state it is." to "Their colour says which state it is." | reproduced | a test that resolves the anchor and holds those two sentences, or their rows in "What no test holds" |
| 3 | **`views.md` claims more than the tests do.** It says that what a reader is told is held "word for word", including "each component" and "what `README.md` alone says". That is false for the two rows of the colour table and for "The file holds the colours alone". The next author will trust this line. | minor | `.ai-docs/code/internal/views.md`, "The tests". Alive: "The exact colour, in OKLCH" to "The exact opposite, in OKLCH"; "The same colour in sRGB" to "The same grey in sRGB"; "The file holds the colours alone" to "The file holds the measures alone"; "Its `views` are a list." to "Its `views` are an object, by theme." | reproduced | those changes failing a test |
| 4 | **`cmd.md` says `internal/views` refuses a new medium. It does not.** The doc says the rest goes to `internal/css` and `internal/views`, "which refuse by name what has no form: a new medium, and what is no colour in a window". With `narrow` added, the views are written whole (30 views, exit 0); only the style sheet refuses it. `task generate` still stops, because the script makes the style sheet first, and nine tests fail. So the net holds, but not where the doc puts it. The sentence is older than this commit, which edited the same section and removed the filter on the medium. | minor | Add `"narrow": []` to `medium` in the clone, then `go run ./cmd/generate tokens generated/armorer.views.json`: exit 0. The same for `generated/armorer.css`: "medium narrow: neither wide nor sheet: uneven views". | reproduced | `internal/views` returning an error for that document |
| 5 | **The forced-colours rule says nothing of the PDF of a slide or a cover.** It speaks of "a screen" and "a sheet". This change makes `slide` and `cover` views of their own, "their PDF too", so an exported deck is neither. A program on a high-contrast desktop could export a deck in the system's palette, against ADR 0054, which keeps the PDF in the colours of the screen. Decision 3 has the same gap, so the wording is a question for whoever decides. For example: "On a sheet, or in a PDF, take those of the file." | minor | `README.md`, "Colours outside a web page", first bullet after the tables, read beside the `medium` row and ADR 0054 | inferred | a sentence, or a decision, that covers a slide's PDF under forced colours |
| 6 | **ADR 0117 is stale on its own number.** It says "today 12, 24 once `slide` and `cover` enter", and lists `slide` and `cover` among the values that must still come before 1.0.0. Both came in with `7d11303d`, and the file has 24 views. | minor | ADR 0117, "Context" and "Consequences"; `jq '.views \| length' tokens/generated/armorer.views.json` gives 24 | verified | — |
| 7 | **`README.md` sends the reader to a folder that does not hold what it promises.** It says the descriptions in `tokens/theme/` and `tokens/context/` give the size or weight limits of a role. The two descriptions in `tokens/context/brand.tokens.json` speak only of the ground. The test holds this wrong pointer in place. | minor | `grep -n escription tokens/context/brand.tokens.json`: lines 7 and 13, neither with a size or a weight | verified | a limit of size or weight in that folder |
| 8 | **`tests.md` says a test holds "the colours of a canvas" in the description of `medium`.** The test holds only the ending, " of a window. On a sheet, always light: …". | minor | Alive: "in the colours of a window." to "never in the colours of a window." in `tokens/armorer.resolver.json` | reproduced | that change failing a test |

- Runner-up: a schema that names every choice (`contains`, one for each). It is the only option that lets a program outside this repository detect a file cut short, or two views with one input and other colours. The chosen schema accepts both, as `views.md` admits. The strongest case for it is that the contract is written for outside readers, who do not run our Go tests. It loses because no such reader exists yet, it grows with each medium, and a program that searches by the whole `input` finds nothing and stops. I would choose the same today, and look again with the first consumer.

- Right as it is:
  - **Values:** 24 views of 31 roles each, with one set of names. On a sheet `color.state.error` has the ink of the text; on a slide and a cover it has the colour of a window, as ADRs 0048 and 0054 ask. The tests compare every role with literals.
  - **Generated file:** `TestGeneratedFilesAreInLine` passes, and the whole suite is green in the clone.
  - **Decision 1, the filter:** it is one function for both files, with the three media named. Widening it to every medium, widening it for `layout.*` alone, dropping `cover` from it, and writing it as "not wide" were each caught.
  - **Decision 2:** ADR 0117 names the new values, `motion` and the first token that is no colour as due before 1.0.0.
  - **Decision 3:** the text of `README.md` says what was decided. Findings 1 and 5 are about its test and its reach.
  - **Decision 4:** ADR 0117, "Consequences", says that the user has not confirmed the names and the rule of the sheet, and that this is owed before 1.0.0.
  - **Decision 5, the resolver document:** it says "On a sheet, always light", and changing that to "any theme" fails `TestReadersOfTheTokensAreToldTheThemeOfASheet`.
  - **The three sentences on which view to take:** held whole in the schema and in `README.md`, and tied to the values of the document.
  - **The writer:** a repeated input, a token that is no colour or has no value, and a colour just outside sRGB are each refused, with the whole message tested. No path skips a token in silence.
  - **A new medium:** it cannot enter unseen; `narrow` fails nine tests.
  - **Services and Security:** no service, port, privilege, secret or outside input is added.
  - **Dependencies and cost:** no new module. The generated file is 153,027 bytes, and the tests of `tokens` take about 0.4 s.
  - **What is seen:** nothing drawn changes, and this commit does not touch the style sheet. No render is owed.
