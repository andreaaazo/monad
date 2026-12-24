<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the resolved views, 2026-12-24: the critics

A part of `.ai-docs/reports/reviews/2026-12-24-resolved-views.md`. It holds, word for word, the briefs and the replies of the two critics. The verdicts are in the report.

## Brief A

You are critic A. Find what is wrong. Each finding with evidence anyone can rerun.

The work: the second output of Armorer, a design system written in Go: a JSON file, generated from its colour tokens, that gives every colour role resolved in each of the six views (theme light or dark, context evidence, product or brand), in OKLCH and in HEX, for a program that reads no CSS; with its schema, written by hand, the package that writes it, its tests, and the section of the README that a reader follows. It is one commit, `482665a`, against the point where its branch left `main` (`213b7f1`), not yet merged. No product reads the file yet; the version is 0.x.

- The diff, without the reports: /home/andreaaazo/.claude/jobs/3c1752ee/tmp/rev/work.diff (3383 lines, 1642 of them the generated file).
- The working tree, read only for you: /home/andreaaazo/Dev/monad/.claude/worktrees/token-views (the project is its folder `armorer/`).
- Your scratch copy, the only place where you may write: /home/andreaaazo/.claude/jobs/3c1752ee/tmp/rev/a/ (`repo/` is a plain export of the commit, `tmp/` is free). Run Go there with `/home/andreaaazo/.claude/jobs/3c1752ee/tmp/rev/go.sh a <arguments of go>`, for example `go.sh a test ./...` (about a second), or `go.sh a run ./cmd/generate tokens generated/armorer.views.json`, which prints the file.

Read first, whole, in `armorer/`: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/sources.md`. Then your half of the bar, in `.claude/skills/revisiona/checklist.md`: "Scale of gravity", and the sections "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update" and "Design system". Another critic has the other sections: leave them.

What was asked, and what binds the work: the increment 2 of `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md` (the JSON; the CSS, increment 1, is merged), finding 8 of its review, `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`, and the ADRs in force of the area, by `.ai-docs/decisions/README.md`: 0008 to 0013, 0018, 0020, 0022 to 0025, 0035, 0038 to 0040. What an ADR marks "the user decided" is not a defect: name the better practice if there is one, and do not count it.

Then judge the change by those sections, and the fidelity of its docs: read the doc of each path first (`.ai-docs/code/internal/views.md`, `.ai-docs/code/internal/oklch.md`, `.ai-docs/code/cmd.md`, `.ai-docs/code/tokens.md`, `.ai-docs/code/scripts.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`), write for yourself what it says the change does, then find where the code does otherwise. Do the same with `README.md`, its first lines and "Colours outside a web page", with the words of `tokens/armorer.views.schema.json`, and with `CHANGELOG.md`: the author of a program will follow them word for word, so be that author, and write in your scratch a small reader that uses only what they say, for each case a program meets (a chosen theme, none, a print, each context). Look also at what happens when this branch meets the last commits of `origin/main` (`git log HEAD..origin/main`).

Do not open the report of `/implementa` of this work (`.ai-docs/reports/reviews/2026-12-24-implementation-resolved-views.md` and its folder) before your findings are written: it holds the verdicts of the author. After that you may, to drop what it already settles with evidence; say which.

Rules: no `WebFetch`; a source is read at its origin with `curl` or `gh`, by `.ai-docs/sources.md`; no command longer than about a minute; nothing written in the working tree; no git command that changes anything there, `git merge-tree` included; stop only what you started; never read `../assets/`, old sessions or `~/.cache/armorer-research`; put no name, address or detail of the user in any request.

Return in English, in the shape your definition gives: at most 12 findings, the most serious first, each with its gravity by the scale of the checklist. If a point is right, one line.

## Reply A

- Given: the diff, the working tree (read only), a scratch export of `482665a`, and the bar (principles, sources, my half of the checklist, the design, finding 8 of its review, the ADRs). Not given: any verdict of the author. I opened the `/implementa` report only after my findings were formed.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback.
- Result: no blocking finding, two important, two minor. The data and the generator hold. What is weak is what a reader of the file is told.

Paths are under `/home/andreaaazo/Dev/monad/.claude/worktrees/token-views/armorer/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The schema gives the rule for choosing the theme and leaves out paper.** It says "The theme is the choice of the reader, then the preference of the system, then light", as if that were the whole rule. `README.md` adds "On paper, always light", which the user decided (ADR 0040). A program written from the contract alone prints a chosen dark in dark: `#F0EDF1` ink on `#121319`. If its printer drops grounds, that is pale ink on white. Nothing fails. `.ai-docs/code/internal/views.md` says "the schema and `README.md` say the order instead", but they do not say the same order. Fix: add "On paper, always light." to that description. | important: published words outside `.ai-docs/` out of line with `README.md` and a decision of the user, and the failure is silent | `tokens/armorer.views.schema.json:97`. `grep -n -i 'paper\|print' tokens/armorer.views.schema.json` finds nothing. `README.md`, "Colours outside a web page", first bullet. My small reader, dark chosen, evidence: with the README rule it prints `#15161C` on `#F3F1F4`; without it, `#F0EDF1` on `#121319`. | verified; the pale ink on white is inferred from ADR 0040, "Context" | a line in the schema that sends the reader to the paper rule |
| 2 | **No test holds the paper rule for this file.** `TestReadersOfTheViewsAreToldTheDefaults` holds only the order "then light" and the default context. I changed "On paper, always light" to "always dark", then removed the sentence. Every test stayed green both times. The browser test proves paper for the CSS only, and here the sentence is the whole mechanism. `.ai-docs/code/tokens.md` does not list it under "What no test holds" either. Fix: the same test asks for the paper sentence in both `README.md` and the schema. That also proves the fix of finding 1. | important: a test missing at the level that would catch it, for words that select a whole view | In the scratch copy: `sed -i 's/  paper, always light\./  paper, always dark./' README.md`, then `go.sh a test -count=1 ./...`: no failure. With the sentence removed: nine packages `ok`. | reproduced | a test that fails on either edit |
| 3 | **"Colours outside a web page" does not carry over the rules that are not about CSS.** An author who is told to read this section does not learn the following. (a) A role has limits of use: `color.text.display` is for text over 36 px, `color.text.secondary` for weight 500 or more, `color.text.inverse` for a fill. These are in the descriptions of `tokens/theme/*.tokens.json`. The JSON leaves descriptions out on purpose, but the section does not say where to find them. (b) Forced colours of the platform are honoured (ADR 0018); `README.md` says so only for CSS. (c) A Brand page keeps its ground on paper and needs a proof before a print run; that is only under the web section. (d) Whether a PDF read on screen counts as "paper". `.ai-docs/topics/design.md` supports "PDF in A4, on screen and printed", and a PDF tool is a likely reader of this file. Fix: one bullet that links the descriptions, and one for PDF, forced colours and Brand on paper. | minor: no product reads the file yet, and nothing said is false | `README.md`, that section against "In forced colours" and "On paper"; `tokens/theme/light.tokens.json`, `$description`; `.ai-docs/topics/design.md:46-47` | verified that the text is absent; its effect on a product is inferred | a sentence in the section that sends the reader to those rules |
| 4 | **`views.Write` lets a repeated choice overwrite in silence, and accepts empty input.** Its doc justifies `ErrInput` with "two views would have one place, and the last would win in silence". Two permutations with the same input do exactly that: the later colour replaced the first, with a nil error. No permutations give `"views": {}`, and a view with no tokens gives `{}`, also with no error. The real command does not reach this today: the document yields six distinct choices, and the schema and value tests would refuse an empty file. Fix: refuse a repeated choice, or add it to "Open points", which today names only unequal roles. | minor | `internal/views/views.go`, `descend` and `fill`. A temporary test in the scratch copy, since removed: `Write(nil)`; `Write` of the same `day`/`cave` input twice, where `a.ground` went from `#030306` to `#FFFFFF`; `Write` with `Tokens = nil`. The error was `<nil>` in all three. | reproduced | a caller contract, written in the doc, that inputs are distinct and not empty |

- After the author's report: it settles none of the four. Its trial fixed the wrong default theme and context (M1, M5), rated important there. Findings 1 and 2 are the same class, one sentence further on. It also states that no real program has read the file, so I do not count that.

- Runner-up: a list of views, each with its `input` (`{theme, context}`) and its roles.
  - It takes a third modifier without changing the depth of every lookup. It could also carry a medium such as paper as data, where today that rule lives in prose, which is where finding 1 went wrong.
  - It loses on the design's own criterion, one lookup with no search, and the version is 0.x. The choice stands, but should be asked again before the first persistent consumer, as ADR 0038 says.

- Right as it is:
  - **Reader:** written from `README.md` alone, for chosen, system and none, on screen and on paper, in each context (54 cases), it gets a legible pair each time. Brand is the same in both themes, and product equals evidence, as the docs say.
  - **Completeness:** six views of 30 roles, no primitive and no `$root` in a name.
  - **Generated file:** the test that compares it byte for byte with its sources passes. The neutrals come first in the script, and a test holds that order. The file says that it is generated (ADR 0024).
  - **Counts in the docs:** 1,642 lines, 48 schema faults, 14 keywords and 35 HEX hold. 33 of the HEX are in the signed matrix; the two it lacks are brand colours.
  - **Finding 8 of the design review:** the faults are now written in `tokens/views_test.go`, and each one is refused.
  - **HEX for Qt:** at tag v6.12.1, `QColor::fromString` takes only `#` digits or a name. Six digits avoid the alpha order.
  - **Layers:** `internal/views` names no role, theme or context of Armorer. `resolveRoles` is the one filter for both outputs, so they cannot hold different roles.
  - **Door:** two-way. It is 0.x with no reader, one commit reverts it, and the CSS does not depend on it. The new shape has its line in the changelog.
  - **State, start and storage:** the change keeps no data and has no service or deployment.
  - **Meeting `origin/main`:** its two commits (`e3921b4`, `6998090`) touch only `monados/` and the monados lines of `REUSE.toml`. This branch touches only `armorer/`, so no file is shared, and the `armorer/tokens/generated/**` licence line is untouched. I compared file lists and ran no merge.

- Not checked: the lint and `generate:check` through their tasks, the author's keyword-by-keyword trial of the validator, and the 35 HEX on a canvas. My scratch copy is restored, apart from my reader in `/home/andreaaazo/.claude/jobs/3c1752ee/tmp/rev/a/tmp/reader.py`. I wrote nothing in the working tree.

## Brief B

You are critic B. Find what is wrong. Each finding with evidence anyone can rerun.

The work: the second output of Armorer, a design system written in Go: a JSON file, generated from its colour tokens, that gives every colour role resolved in each of the six views (theme light or dark, context evidence, product or brand), in OKLCH and in HEX, for a program that reads no CSS; with its schema, written by hand, the package that writes it, its tests, and the section of the README that a reader follows. It is one commit, `482665a`, against the point where its branch left `main` (`213b7f1`), not yet merged. No product reads the file yet; the version is 0.x.

- The diff, without the reports: /home/andreaaazo/.claude/jobs/3c1752ee/tmp/rev/work.diff (3383 lines, 1642 of them the generated file).
- The working tree, read only for you: /home/andreaaazo/Dev/monad/.claude/worktrees/token-views (the project is its folder `armorer/`).
- Your scratch copy, the only place where you may write: /home/andreaaazo/.claude/jobs/3c1752ee/tmp/rev/b/ (`repo/` is a plain export of the commit, `tmp/` is free). Run Go there with `/home/andreaaazo/.claude/jobs/3c1752ee/tmp/rev/go.sh b <arguments of go>`, for example `go.sh b test ./...` (about a second), or `go.sh b run ./cmd/generate tokens generated/armorer.views.json`, which prints the file. After a change to what writes it, write that output over `tokens/generated/armorer.views.json` in your copy, or the check of the generated file fails first and hides the rest.

Read first, whole, in `armorer/`: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/sources.md`. Then your half of the bar, in `.claude/skills/revisiona/checklist.md`: "Scale of gravity", and the sections "Services", "Security", "Dependencies and cost", "Tests" and "What is seen". Another critic has the other sections: leave them.

What was asked, and what binds the work: the increment 2 of `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md` (the JSON; the CSS, increment 1, is merged), finding 8 of its review, `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`, and the ADRs in force of the area, by `.ai-docs/decisions/README.md`: 0018, 0022 to 0025, 0034, 0035, 0038, 0039. What an ADR marks "the user decided" is not a defect: name the better practice if there is one, and do not count it.

Then judge the change by those sections. Points to try, not to trust:
- each test: which one fails when a line of the code, of `scripts/generate`, of the schema or of the README section is reverted or changed, narrower and wider; is an expected value written as a literal, or read from what the code reads; which condition does its fixture not meet; does each name of a test say what it proves;
- the values: whether each colour of the file is the signed one, by a source that is not the code of the project, and whether a real program outside Go takes the file and its HEX (use what the machine has; install nothing);
- the validator of the tests as the judge of the schema: whether another reading of draft-07 gives the same answers, by the text of the standard;
- what the change costs in CI and to a developer, and what a failure of the generated file says to do;
- the lint directives added, and the reason each one gives.

Do not open the report of `/implementa` of this work (`.ai-docs/reports/reviews/2026-12-24-implementation-resolved-views.md` and its folder) before your findings are written: it holds the verdicts of the author. After that you may, to drop what it already settles with evidence; say which.

Rules: no `WebFetch`; a source is read at its origin with `curl` or `gh`, by `.ai-docs/sources.md`; no command longer than about a minute; nothing written in the working tree; no git command that changes anything there, `git merge-tree` included; stop only what you started; never read `../assets/`, old sessions or `~/.cache/armorer-research`; put no name, address or detail of the user in any request.

Return in English, in the shape your definition gives: at most 12 findings, the most serious first, each with its gravity by the scale of the checklist. If a point is right, one line.

## Reply B

- Given: commit `482665a` (diff, read-only tree, scratch copy `b/`), `CLAUDE.md`, the principles, the sources doc, my half of the checklist, the design with finding 8 of its review, and the ADRs of the brief. Not given: the other critic's sections, and any reader of the file, since none exists. I read the `/implementa` report only after my findings were formed.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

**No blocking or important finding. Five minor ones.** I could not break the values, the schema or the wiring.

The Go mutations below ran in `/home/andreaaazo/.claude/jobs/3c1752ee/tmp/rev/b/repo/armorer`. Each was alone, with the views file generated again, then `go.sh b test ./cmd/... ./internal/... ./tokens/`. `mut.py` in `b/tmp/` repeats them.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Most of the new README section can become wrong with every test green.** Two rules and the lookup are held; the member table, the paper rule and the links are not. If a member is later renamed in the code, the schema and the tests, `README.md` still teaches the old name. A native reader then looks up a member that is not there. The text is correct today, so I call it minor. "A test missing at the level that would catch it" could be read as important. Fix: in `TestReadmeLooksUpColorsThatTheViewsHold`, compare the member names in the README table with those of `definitions.color`, and check that the two links of the section open a file. | minor | Green: `components` -> `values` with the order turned to "hue, chroma, lightness"; `hex` -> `rgb`; "On paper, always light" -> "always dark"; "unless the work is a product or carries the brand" -> "unless you want another"; each link of the section -> `tokens/gone.json`. `../tools/checks/scripts/` and `config/` have no Markdown folder, so I found no other check that would see a dead link. Red, so held: removing the reader's choice from the order of the theme. | reproduced for the Go tests; the shared checks were read, not run | a test or a step of `task check` that fails on one of these edits |
| 2 | **`TestViewsSchemaSaysWhatEachComponentIs` says more than it proves.** It compares only the first two words of each description. The unit and the direction, which a converter needs, are free. A reader told "radians" gets every hue wrong. Fix: compare the three descriptions whole, as literals. | minor | `tokens/views_test.go`: `strings.HasPrefix(got, want)` with "The lightness", "The chroma", "The hue". Green: "The hue, in degrees." -> "in radians."; "from black to white" -> "from white to black". For `hex`, "each rounded to 8 bits" -> "each exact" is green too. | reproduced | a test that fails on "radians" |
| 3 | **The edge case "the most of each number" is not the most for chroma.** The schema gives chroma no maximum, and the case stops at 0.5. The schema can therefore gain a limit it never decided, unseen. The limit on the length of a role name is open in the same way. Fix: try a chroma well above any display, such as 5, under a name that says chroma has no maximum, and a role name with one part more. | minor | Green with `"maximum": 0.5` added to the chroma. Green with the pattern of the names narrowed to `^color(\.[a-z0-9]+){1,4}$`. Python `jsonschema` takes a chroma of 5 with the schema as committed. | reproduced | a test that fails with `"maximum": 0.5` |
| 4 | **The section for native programs is silent on forced colours.** The web section has a part on them, and ADR 0018 (the user decided) honours them. The new section tells a Qt program to take the reader's theme, then the system's, then light, and then a colour. Followed to the letter, it paints fixed HEX over a high-contrast palette the reader asked for. Fix: one bullet, "Where the reader forces the colours of the system, use the system's palette, not these", or an open point in the docs. | minor: no product exists | `README.md`, "Colours outside a web page", four bullets; compare "In forced colours" in the same file; ADR 0018, "forced colours honoured". | verified for the omission; inferred for the effect | a line for native programs elsewhere in `README.md`, or a decision that leaves it to the first product |
| 5 | **`.ai-docs/code/tokens.md` does not name what findings 1 and 2 leave open.** It says "What a reader is told is held too" and lists what is held. Its list "What no test holds, all of it words" does not mention the member table, the paper rule, the links or the units. The next reviewer will trust that these are covered. Fix: close findings 1 and 2, or add these to that list. | minor | `.ai-docs/code/tokens.md`, the `views_test.go` bullet and the list "What no test holds", against the green runs above. | verified | a line of that list that names them |

- **Runner-up:** six DTCG files, one for each view. A standard format needs no private schema to maintain, and existing token tools read it with no new code. The Color module already has `hex`, so Qt would lose nothing. ADR 0038 rejects it because each reader would have to handle groups, `$type` and `$root`. With no reader yet, that cost is assumed and not measured. The chosen form still wins for the stated reader: my Qt program found a colour with plain object lookups and no resolver. The ADR already names when to reconsider: a first reader that is a DTCG tool.

**Right as it is:**

- **Values, by another conversion:** I recomputed the 180 HEX in Python with Ottosson's direct OKLab matrices, not the CSS Color 4 path of the code. 180 of 180 are equal. The nearest channel is 0.0115 of a byte from a rounding edge, as the docs say.
- **Values, by the signed source:** the signed `matrix.json` of 2026-12-20 covers all 180 pairs of view and role, with no difference.
- **A real program outside Go:** a C++ program on the machine's Qt 6.10.2 read the file with `QJsonDocument`. `QColor::fromString` took 180 of 180 HEX, opaque and unchanged, and refused `oklch(…)`. This settles the report's "Qt was read, not run", on 6.10.2 and not on 6.12.1.
- **The validator as judge:** Python `jsonschema` 4.19.2, in Draft 7 mode, takes the file and refuses the same 48 faults. It differs only on a HEX or a name that ends in a newline, because Python's `$` also matches before a final newline. The file has no such text.
- **Coverage of the schema:** in Python I took away each of its 55 constraints alone. Seven removals were seen by none of the 48 faults:
  - three `properties` under a closed object, and the root's, where the real file itself is then refused;
  - the `$ref` of `brand` and of `evidence`, which `TestViewsSchemaDescribesEveryMember` holds by its literal list;
  - the root `type`, which the whole-file text case holds.
- **Finding 8 of the review:** all 31 faults it lists are in the test, with values just past each edge.
- **Code and script:** faults in the gamut refusal, the count of modifiers, the `.$root` suffix, the final newline, the order of the levels, the primitives filter, the rounding, the capitals, the schema address, the description and the script's list each turned a test red. The one survivor is the message of the `Canonicalize` error, which the docs already name as unreachable.
- **Expected values:** the 35 HEX and the OKLCH table are literals, never read from the code under test.
- **Failure of the generated file:** `generate --check` shows a one-line diff for one wrong digit, exits 1 and says "run task generate in armorer/". A missing file gives the same message. A colour outside sRGB exits 65 and names the role and the view. The style sheet is already rewritten by then, as the usage text says.
- **Cost:** `generate --check` takes 0.31 s warm for the three files, and the tests of `tokens/` about half a second. No job, tool or dependency is added.
- **Lint directives:** golangci-lint 2.16.0 with the repository's configuration gives 0 issues on the packages changed, and it refuses an unused directive. With the directives removed from the four files I tried, the rules they name fire. The reasons given are true.
- **Services and security:** no process, port, secret, permission or input from outside is added.
- **What is seen:** nothing drawn changes, so no render is owed.

**Dropped after reading the `/implementa` report,** as settled there: the unreachable `Canonicalize` message, and a lightness limit loosened to 1.00005.

**Not verified:** the fast checks as a whole (`task check`), the run in CI, and whether an editor opens the schema by its relative address.

The scratch copy is back to the commit in the folders I changed, and the working tree is untouched.
