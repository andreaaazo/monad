<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of space tokens, 2026-12-25

- Skill: /implementa
- Commit: `53358a89` in the worktree `.claude/worktrees/space-tokens`, over the default branch at `bc0afe2f`, which the critics read. The one commit of the worktree takes its place: it holds the fixes of their findings, and stands over the default branch at `4974c4e6`, with the weights of the pairs (#303) and the contract of a result (#306, #311).
- Answers: increment 2 of `.ai-docs/reports/designs/2026-12-24-values-in-the-style-sheet.md`, with findings 5, 6 and 9 of its review, `.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md`. It is the third increment of the signed plan, `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3.md`.

Words used here: a *length* is a token of the space, 15 lengths and one style of line. A *view* is one choice of `theme`, `context`, `medium` and `motion`. A *fault* is a small change made on purpose, to see whether a test fails.

## Agreed

- `feat(armorer): add the tokens of space and shape`, whole: the signed tokens; `Width: "window.wide"` and the two lists of `cmd/generate`, from `source/space.diff` of the review, whose two pieces were laid by hand as `.ai-docs/code/tokens.md` said.
- Level: full. The names of tokens are published, and a run that makes the fixes of a review has at least the level of that review.
- Started by the session `manager-sessioni-claude`, on the user's delegation. Three questions were asked together, and it chose the recommended answer to each, on the same delegation:

| Asked | Recommended | Answer |
| --- | --- | --- |
| The order with the styles of the type, which touch the same files | whoever is ready first enters first, and the second merges; the weights of the pairs enter before both | as recommended |
| `tokens/extensions.schema.json`, which ADR 0123 asks for and the design of this increment does not name | it comes here with the one member `media` and its tests, in the form of the type's | as recommended, with the form agreed with the session of the type |
| The lines of `internal/css` for a narrow window with no width, a case that nobody has now | they go here | as recommended, with a test that keeps the refusal |

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The 16 tokens, as signed: `space`, `narrow` and `product` are the signed files byte for byte; `sheet`, `slide` and `cover` gain the signed groups alone (critics A and B, compared) | `tokens/space.tokens.json`, `tokens/context/product.tokens.json`, `tokens/medium/*.tokens.json`, `tokens/armorer.resolver.json` | `TestTokensAreTheSignedOnes`; each value, unit, name, list and description changed or taken out alone: 285 faults, all seen |
| 2 | Done. The 13 lengths in the style sheet, and the width of a narrow window from `window.wide` | `cmd/generate/main.go`, `tokens/generated/armorer.css` | the pinned browser reads each property that is no colour in 123 combinations, at 1199 and 1200 px and on paper: 59 faults in the lines of the sheet, all seen |
| 3 | Done. What each generated file leaves out: `window.seam` and `window.stack` of the sheet, the space whole of the views | `cmd/generate/main.go` | `TestRunLeavesOutTheLengthsThatAFileHasNoUseFor`: each word gone, narrower and wider, red |
| 4 | Done. The refusal of a narrow window with no width, in fewer lines | `internal/css/values.go`, `css.go` | `TestWriteRefusesANarrowWindowWithNoWidth`: the condition turned, loosened or gone, and the order of the faults, red |
| 5 | Done. The schema of `$extensions`, closed, with the one member `media` | `tokens/extensions.schema.json` | `tokens/extensions_test.go`: each of its 25 keywords and entries taken out, and a medium more, red |
| 6 | Done. What the words promise: distances in lines, the text inside its margins at 75 rem, on A4 and at `window.seam`, the three widths in order | `tokens/space_test.go` | nine values changed together with their row of the table: all seen |
| 7 | Done. The words for who builds, with findings 5, 6 and 9 of the review | `README.md`, `CHANGELOG.md` | the names, numbers, lists and selectors: 28 faults of the rules, 89 of the names |
| 8 | Done. The docs of each path, `CLAUDE.md` with `AGENTS.md` | `.ai-docs/` | read against the code by both critics |

What differs from the draft `source/space.diff`:

- The words of the first lines of `README.md` and of the changelog name the space, and `README.md` has a section of its own for a web page.
- The example of a product stands inside the query of a wide window, as finding 5 asks, and the browser draws it.
- After the critics, `README.md` says also: `screen` in a query on a width; the margin of paper on `@page` alone; where a value of a product goes with no attribute, and how far it reaches.

Doors: the names of the tokens, of the properties and of the member `media` are one-way from 1.0.0, all signed. Nothing is released, so today each is two-way.

## Mutation trial

A subagent in its own copy, with the faults of the author unread. Six faults, six survived. Each was planted again here.

| # | Fault | Now |
| --- | --- | --- |
| M1 | `README.md`: "From 56 rem" for "Under 56 rem" | caught by `TestReadmeGivesTheWidthsOfAWindow`, which reads the side too |
| M2 | the rule of a product on `section[data-context="product"]`: nothing on `<html>` | caught by `TestReadmeRulesHoldUnderTheseConditionsAlone`, which lists the selectors with an attribute too |
| M3 | `--space-part` and `--space-group` swapped in their row | caught by `TestReadmeGivesTheDistancesFromHalfALineToFour` |
| M4 | "Only a window uses `page.*`" | the sentence names the media now, and `TestTheMediaOfAPageAreNamed` compares them with the tokens |
| M5 | the description of `edge.active` names `edge.rest` for `edge.gap` | survives, as words: `.ai-docs/code/tokens/tests.md` names it among what no test holds |
| M6 | `README.md` names `target.size` | caught by `TestReadmeNamesTokensThatAreThere` |

### The faults, seeded by script

`source/faults.py`, each alone in a copy, with the generated files written again; the results are in `source/faults.txt`:

| Faults | Runs | Seen | Not seen |
| --- | --- | --- | --- |
| the tokens: a value, a unit, a name, a list, the words, a token | 285 | 285 | 0 |
| a value with its row of the table | 9 | 9 | 0 |
| the lines of the style sheet | 59 | 59 | 0 |
| the code | 31 | 31 | 0 |
| the schema | 26 | 26 | 0 |
| the resolver document, and a file not named | 7 | 7 | 0 |
| the rules, numbers and names that `README.md` gives | 28 | 27 | 1 |
| each name in `README.md` and in `CHANGELOG.md`, gone or misspelt | 89 | 81 | 8 |

The nine that no test sees are words. Eight take out a name where it stands a second time in the same text: a sentence says less, and nothing false. One, "`page.*` is good for", is a harmless rewording, and should be green. The two runs with no fault are green too, as they must be. Of the 285, the generator itself stops on 8, and a test on 277.

- The first run of the names found by itself the gaps that critic B reports as B3: 20 names could go or be misspelt with every test green.
- The faults of the tokens, of the sheet, of the schema and of the document ran before the last tests were added and before the merge with #303, which touches none of what they change.
- Every program on the machine closed twice while they ran, for a fault of another session with no limit on its memory. From then on each run has a cap of 4 GB and 120 seconds. What had no result ran again; no fault of this work met the cap.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, for who writes tokens or links the style sheet. Nothing is deployed. A page that already links the sheet draws as before: the sheet declares the 13 properties, and no rule of it reads them.
- After it, from `armorer/`: `task test:unit` and `task generate:check`.
- The signal to go back: `task generate:check` red on the default branch with no token changed, or a page whose margins change with no property read.
- **The styles of the type come after it**, and merge `tokens/extensions.schema.json`, whose form is agreed with that session.

## Checks

- The fast checks, over the default branch at `a9add2ac`: every part exits 0, with the strict lint, the formats, the licences and the generated files in line. The run stopped twice first: on the format of one line of `tokens/testdata/browser/page.js`, fixed; and on the check of the hosts of `monados`, which asks more than the 4 GB that the runs of this session had. That one and the check of the secrets then ran by their own scripts with no cap, both green.
- Over the default branch at `4974c4e6`, which changes `armorer/` alone: the same checks again, each by its script, but for the ones of `monados` and of `monad-yamlfmt`: exit 0.
- The unit tests there, `task test:unit`: ten packages green, the browser test included. `./tokens` takes 5 to 8 s.
- The title `feat(armorer): add the tokens of space and shape`: accepted by `task lint:title`.
- Only CI shows: the tests of every module of the repository together.

## Verified

- **Figma**, read on 2026-12-25 with no change made: nothing there goes against the docs of the space.
- **On paper**, in the pinned browser, a page of two columns on A4: the text is 395 px wide, the signed measure, with `@page { margin: 48px; }` and no margin of the page, and 343 px with the margin of the browser and `--page-margin` together. With `@media (width < 56rem)` and no `screen` the page prints folded; with it, in two columns.
- **A value of a product**, at 1440 px: `--page-names` on `:root` reaches a page with no attribute and not a section of Product; `--space-next` on Product reaches a section of Evidence inside it. At 1000 px none of them holds.
- Tools: Go 1.27.5, golangci-lint 2.16.0, `chrome-headless-shell` 159.0.8154.112, Python 3.14 and ruff 0.17.8, all from the machine.

Not verified:

- A sheet of real paper, a second browser, a reader with a larger text size.
- The draft of the data over the space: nobody has tried it. The next work does.
- The rules of `README.md` for a button and a field still write 1 px, 2 px and dashed by hand, and not the properties of the edges: `.ai-docs/topics/design/space.md` has it among its open points.

## Way back

`git revert` of the one commit, while no product reads the 13 properties and no later work writes in `medium/narrow.tokens.json`. After that, fix forward.

## Independent critique

- Level: full, because the names of tokens are published, and the review it answers was full.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist.
- Count A: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 184,105 tokens, 13.4 minutes.
- Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 215,842 tokens, 36.5 minutes, with two stops of the machine inside.
- Trials: M1 to M6, above. Count M: 6 faults, 6 survived; 5 now caught, 1 named among what no test holds. Cost: 186,241 tokens, 22.4 minutes, with the same stops.

### Brief

Each is whole in `2026-12-25-implementation-space-tokens/critique.md`.

### Reply

Each is whole in the same file.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, blocking, fixed: the compiled file is out, and the commit that held it was never pushed. The scripts run with `PYTHONDONTWRITEBYTECODE=1` | `git ls-files '*.pyc'` listed it in `53358a89`, and lists nothing now; the licence check of "Checks" passes | `bar:` no line covers a file that a tool leaves beside a script. The case is this commit. Question 2 of "To decide" |
| A2 | Accepted, important, fixed: `README.md` asks for `screen` before the width, and says why | printed again: folded without it, two columns with it | `held:` `.claude/skills/revisiona/checklist.md`, "Design system": "on the medium as it comes by default". It held in earlier reports too: question 1 of "To decide" |
| A3 | Accepted, important, fixed: three sentences say where the value goes with no attribute, and how far each reaches | drawn again at 1440 and 1000 px: "Verified" | `held:` the same file: "A limit that a design accepts, and that whoever uses the system can meet, is written in the doc they read". As A2 |
| A4 | Accepted, important, fixed: "With no list the token names no limit here: its description, or the one of its group, may say one" | read: `window.*`, `motion.*`, `layout.*` and `mark.*` have no list, and none is for every medium | `held:` `.ai-docs/decisions/0078-each-medium-is-one-file-of-tokens-and-the-node-keeps-one-name.md`: "A measure says its media by the files that hold it" |
| A5 | Accepted, important, fixed: a line of `README.md`, whose 48 px a test compares with the sheet | printed again: 395 and 343 px | `held:` as A2 |
| A6 | Accepted, minor, fixed: the properties change by themselves, and a page that reads none draws as before | read: no rule of the sheet reads them | |
| A7 | Accepted, minor, fixed: the name stands in quotes, so an empty one shows | `internal/css/values_test.go`, the whole message | |
| A8 | Accepted, minor, fixed, both lines | read | |
| B1 | Accepted, blocking, as A1 | as A1 | as A1 |
| B2 | Accepted, important, fixed: the sum at `window.seam`, with the measure of a wide window, and the three widths in order | 55.125 of 56 rem today. The names at 30 rem, the seam at 40 and at 80, the stack at 56, each with its row: green before, red now | `held:` `.ai-docs/decisions/0087-the-widths-at-which-a-page-changes-form-are-three-tokens.md`, "Confirmation". The author had read it, and wrote "there is no sum". The next rung, a test, is here |
| B3 | Accepted, important, fixed: five tests read the names, the media, the member, the table by its rows, and what the changelog names; two sentences of the changelog that said the values again are gone | each fault planted again: red, but for words, which `.ai-docs/code/tokens/tests.md` names | `held:` `.claude/skills/implementa/SKILL.md`: "a test holds what it takes from the data or from the code", both ways. The script of the author found the same gaps, after the critics had started |
| B4 | Accepted, important, fixed: the test reads the sentence, stops when it is not there, and compares both ways | Product at 33 rem with its row: green before, red now | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "A test that compares a text with the data goes both ways" |
| B5 | Accepted, important, fixed with A3. No case of it in the browser test: the sentence gives no rule to copy, and the browser drew it once here | as A3 | as A3 |
| B6 | Accepted, minor, fixed: the unit of the margin, and `page.widest` over the same sum | both with their row: red now | |
| B7 | Accepted, minor, fixed in the docs that the two ADRs point to, since the body of an ADR does not change on the default branch | `.ai-docs/code/tokens.md`, `.ai-docs/code/internal/css.md` | |
| B8 | Accepted, minor, fixed: a third case with both faults | the sections before the blocks: green before, red now | |
| B9 | Accepted, minor, fixed, the three sentences | read | |

### To decide

Asked together of the session `manager-sessioni-claude`, which answers on the user's delegation:

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | A line in `.claude/skills/implementa/SKILL.md`, "Write and prove", after "A sentence that tells a reader what to do": "- Such a sentence is tried as its reader follows it: on a page with no attribute, in a section with one, and printed. A limit met there is written beside it." It would have caught A2, A3 and A5; the two lines of the checklist that say it already had a `held:` in at least four earlier reports | add it | accepted as it is, not yet applied: it goes with the one work on the skills, not in this pull request |
| 2 | A line `__pycache__/` in the `.gitignore` of the root, for A1 | leave it to a work of its own, since it reaches the whole repository | as recommended: the manager session puts it in the next work that touches the root. Until then the scripts run with `PYTHONDONTWRITEBYTECODE=1` |
| 3 | The words of `README.md` on the margin of paper, which nobody signed (A5) | keep them | as recommended. They join what the user confirms before 1.0.0 |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-25:

- The design and its review, with `source/space.diff`; the signed report of the space, its token files and `source/src/page.css`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`, `.ai-docs/skills/learning.md`; ADRs 0039, 0053, 0078, 0083 to 0092 and 0120 to 0126.
- `cmd/generate`, `internal/css`, `internal/dtcg`, the tests of `tokens/` and the doc of each path, at `bc0afe2f` and at `a9add2ac`.
- The format, Design Tokens 2025.10, and the CSS of a query and of a page: the sources of the design, not read again.
