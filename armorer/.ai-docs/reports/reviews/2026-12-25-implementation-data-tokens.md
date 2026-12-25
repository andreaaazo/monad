<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of data tokens, 2026-12-25

- Skill: /implementa
- Commit: `da93478b`, in the worktree `.claude/worktrees/space-tokens`, which the critics read, over the space tokens, which entered `main` meanwhile (#314, `412d52b8`). The one commit of the branch `worktree-data-measures` takes its place, and holds the fixes of their findings.
- Answers: increment 2 of `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`, with findings 6, 7 and 8 of `.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md`.

Words used here: a *run* is one execution of a measurement, drawn as a line; the *step* joins two levels; the *node* is the violet mark on what holds. A *view* is one choice of `theme`, `context`, `medium` and `motion`. A *fault* is a small change made on purpose, to see whether a test fails.

## Agreed

- "The measures of the data and of the node": the signed tokens, one file for each medium, the resolver, and the list of media held to the document.
- Level: full. The names of tokens are published.
- Started by the session `manager-sessioni-claude`, on the user's delegation. One question was asked before the critique, and three after it ("To decide"):

| Asked | Recommended | Answer |
| --- | --- | --- |
| `mark.node` and `mark.ring` have two signed texts each, those of the canvases and those of the data | one text on every medium, with the test that holds it | as recommended, by the manager session on the user's delegation; the words of the ring changed after the critique, question 1 of "To decide" |

Signed words, old and new:

| Token | On a canvas, signed | In a window, signed | Now, everywhere |
| --- | --- | --- | --- |
| `mark.node` | The node that closes a claim that holds, its ring included. | The node where a result holds, its ring included. | The node where a result holds, its ring included. |
| `mark.ring` | The width of the ring around the node. | The ring that keeps the node seen on any ground. | The width of the ring around the node. |

**For the user, before 1.0.0:** the words "that keeps the node seen on any ground" leave the ring, because in dark and in Brand the ring has the colour of the ground itself: there it is the violet that is seen (A7). `color.mark.ring` still says what the ring is on each ground.

The signed descriptions of the data stood on groups, and a test asks one for each token. Split, with no new fact:

| Signed, on the group | Now, on its tokens |
| --- | --- |
| `data.run`: The line of one run: a third of the text thick, and a third of itself from the next. | `.thickness`: The line of one run: a third of the text thick. `.gap`: What parts one run from the next: a third of the line of a run. |
| `data.run-small`: The line of a run where runs are many, or in a row of a table: two thirds of the line of a chart. | `.thickness`: the same words. `.gap`: What parts one small run from the next. On a cover `.thickness` is 8 px of 18, the exception of ADR 0106: The line of a run where runs are many: under half the line of a chart, or ten runs would be dots on a phone. |

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. Nine tokens `data.*`, and the node and its ring in a window, with the values of a sheet, a slide and a cover | `tokens/data.tokens.json`, `tokens/mark.tokens.json`, `tokens/medium/`, `tokens/armorer.resolver.json` | `TestTokensAreTheSignedOnes`, in each of the 60 views; every value, unit, name and list changed alone, red |
| 2 | Done. 11 properties in the style sheet; the views leave the data and the marks out, a canvas its tie | `cmd/generate/main.go`, `tokens/generated/armorer.css` | `TestRunLeavesOutTheLengthsThatAFileHasNoUseFor`, `TestRunRefusesFaultsAndWritesNothing`, the browser test |
| 3 | Done. Finding 8 of the review: a dash in a name, and two paths for one property refused by name, over every view | `internal/css/css.go` | `TestWriteRefusesAValueWithNoForm`, `TestWriteRefusesWhatTheSheetCannotSay` |
| 4 | Done. Finding 6: the four measures of a page alone list their media, held to the document | `tokens/data.tokens.json`, `medium/sheet.tokens.json`, `tokens/data_test.go` | the list in the signed table; `TestTheMeasuresOfAResultOnAPageAloneAreNamed`, both ways |
| 5 | Done. Finding 7: `narrow` keeps the values of a window, and stays in the lists | `tokens/data_test.go` | the signed table |
| 6 | Done. What the words promise: thirds, lines, the small run of a cover, each with its unit | `tokens/data_test.go` | 25 of 27 values changed together with their row, red; the other two are below |
| 7 | Done. The words for who builds | `README.md`, `CHANGELOG.md` | 76 of 80 faults of names, lists and links, red; the other four are below |
| 8 | Done. The docs of each path, `CLAUDE.md` with `AGENTS.md`, ADR 0132 | `.ai-docs/` | read against the code by both critics, and the ADR, which came after them, by a third |
| 9 | Not done here, by ADR 0132: a slide that asks for `data.plot.height` gets an error by name | the increment of the canvases | among the open points of `.ai-docs/topics/design/data.md` |

What differs from the draft `source/data.diff`: the two pieces of `cmd/generate` no longer applied over the space, and were laid by hand; two paths are compared across every view, not inside one; `narrow` stays out of `isUndrawn`, and the case "a medium with no form" is not there, as agreed.

Doors: the names are one-way from 1.0.0, all signed. Nothing is released, so today each is two-way.

## Mutation trial

A subagent in its own copy, with the faults of the author unread. Six faults, six survived on `da93478b`. Each was planted again here.

| # | Fault | Now |
| --- | --- | --- |
| M1 | `checkProperties` keeps the path of a colour alone: two lengths for one property, and the signed 0.0625rem goes in silence | caught by the case "two values for one property" |
| M2 | `README.md` gives a window `mark.tie` for `mark.ring` | caught by `TestTheMarksOfAWindowAreNamed` |
| M3 | the link of `tokens/data.tokens.json` goes to the file of the space | caught by `TestReadmeLinksToThePathsThatItShows` |
| M4 | "A context changes `--data-row-height` alone, in product" | caught by `TestReadmeNamesTheLengthThatAContextChanges`, which reads the whole text now. The half on a narrow window is words: `.ai-docs/code/tokens/unheld.md` names it |
| M5 | the changelog goes back to "and none in a window" | caught by `TestTheMarksOfAWindowAreNamed` |
| M6 | `data.scale.thickness` left out of the file of a sheet | caught by `TestEachCanvasWritesItsOwnMeasures`. The script of the author had found it too |

### The faults, seeded by script

`source/faults.py`, over the script of the space, each alone in a copy, with the generated files written again; the results are in `source/faults.txt`:

| Faults | Runs | Seen | Not seen |
| --- | --- | --- | --- |
| the tokens: a value, a unit, a name, a list, the words, a token | 290 | 290 | 0 |
| a value with its row of the table | 27 | 25 | 2 |
| the lines of the style sheet | 40 | 40 | 0 |
| the code | 41 | 41 | 0 |
| the resolver document, and a file not named | 4 | 4 | 0 |
| the names, the lists and a link in `README.md` and in `CHANGELOG.md` | 80 | 76 | 4 |

Not seen: the node and the ring of a window changed with their row, which nothing in the data ties to another value, and which `.ai-docs/code/tokens/unheld.md` names; and four of words. Three take out a name where it stands a second time, or as a group: a sentence says less, and nothing false. The fourth, "Each context changes one" for "No context changes one", is false, and the same doc names it for a review. The runs with no fault are green, as they must be.

- The script found by itself what M6 and B7 say of the scale of a sheet, and one more after the critics: a line whose property another length takes. Each has its case now.
- The faults of the code and of the texts ran over the ten families (#323) too. The others ran over the styles of the text (#319), before the families, which touch none of what these faults change.
- One more gap, of an earlier work, is closed here: `data-theme` or `data-context` spelt wrong in the two texts, in the table that a product copies too, passed every test. `TestTheTextsNameTheAttributesOfTheSheet` holds them to the style sheet, both ways, and four faults of it were red.

The faults of the critics, planted again on the final tests: 11 of 13 red. The two that stay green change only words, "A narrow window has values of its own" and "in no window, the line of a run", and `.ai-docs/code/tokens/unheld.md` leaves them to a review.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, for who writes tokens or links the style sheet. Nothing is deployed. A page that already links the sheet draws as before: no rule of the sheet reads the 11 properties.
- After it, from `armorer/`: `task test:unit` and `task generate:check`.
- The signal to go back: `task generate:check` red on the default branch with no token changed.
- **Two works entered between the critique and this report,** the styles of the text (#319) and the ten families (#323). Each conflict was of two lines side by side, and both stay. `TestARunIsAThirdOfTheText` reads the text from `type.body` now, instead of its five numbers.

## Checks

- Over the default branch at `1d644d06`, with the styles of the text and the ten families: `go test ./...` in ten packages, the browser test included, green; `./tokens` takes 20 s on a busy computer.
- There too the fast checks, each by its script: the strict lint, the formats of Go, JSON, JavaScript, Python, Bash, TOML, YAML and Nix, the workflows, the licences, the generated files and the maps of the docs: exit 0.
- Only CI shows: the tests of every module of the repository together, the lock files and the check of the secrets.

## Verified

- **Forced colours**, in the pinned browser with that setting: the step and the line of zero drawn as grounds have the colour of the page, white on white; drawn as borders they are black, 2 px and 1 px.
- **The node**, with its ring as a border: 22 px with no `box-sizing`, 18 px with `border-box`.
- Tools: Go 1.27.5, golangci-lint 2.16.0, `chrome-headless-shell` 159.0.8154.112, Python 3.14 and ruff 0.17.8, all from the machine.

Not verified:

- A sheet of real paper, a second browser, the forced colours of a real system.
- The measures in a drawn chart: nothing in Armorer draws one yet, so there is no render before and after.
- ADR 0132 after its last fixes: the manager session and a third critic read it, and its author alone has read what changed for their findings.
- Figma was not read for this increment. Two hours earlier, for the space, the same session had read the structure and the names of Brand Foundations and Color Specification, and looked at three of their parts, not at each frame. Nothing here draws, and the values are the signed ones.

## Way back

`git revert` of the one commit, while no product reads the 11 properties. After that, fix forward.

## Independent critique

- Level: full, because the names of tokens are published, and the review it answers was full.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist, and then a third on ADR 0132 alone.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 147,591 tokens, 3.1 minutes.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 179,484 tokens, 7.6 minutes.
- Trials: M1 to M6, above. Count M: 6 faults, 6 survived; 6 now caught. Cost: 179,093 tokens, 10.7 minutes.

### Brief

Each is whole in `2026-12-25-implementation-data-tokens/critique.md`.

### Reply

Each is whole in the same file.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, important, fixed: `README.md` says to draw the step, the line of zero and a grid as borders, and why | drawn again: "Verified" | `held:` `.claude/skills/revisiona/checklist.md`: "A limit that a design accepts, and that whoever uses the system can meet, is written in the doc they read". It held in the work before this one too: question 3 of "To decide" |
| A2 | Accepted, important, fixed: a page of A4 composed whole takes the step from its composition, four ties wide | read: `mark.tie` is 1 px on a sheet, so 4 px, beside the 1.778 px of a page that flows | `held:` `.claude/skills/implementa/SKILL.md`: "A rule written in two places is whole in both" |
| A3 | Accepted, important, fixed: both sentences of the opening name the measures of a drawn result | read | `held:` `CLAUDE.md`: "Then search the path in `.ai-docs/` and `.claude/` for each file that names it", which the author did there and not in `README.md` |
| A4 | Accepted, minor, fixed: `box-sizing: border-box`, and the rule in forced colours reads `--mark-ring` for its 2 px | drawn again: 22 and 18 px | |
| A5 | Accepted, minor, fixed: the short step, the plot that grows, the grid, and the links to the two files | read | |
| A6 | Accepted, minor, fixed, both docs, and the row of the style sheet in `.ai-docs/code/tokens.md` | read | |
| A7 | Accepted, minor, fixed by question 1 of "To decide": one text on every medium, true in each theme | `tokens/theme/dark.tokens.json`: the ring there is "the ground itself" | |
| B1 | Accepted, important, as A3 | as A3 | as A3 |
| B2 | Accepted, important, fixed: a name is split at a dash too | `data.violet-small.gap`, `data.sheet-small.gap` and `data.dark-small.height` were taken, and are refused now | `held:` `.claude/skills/implementa/SKILL.md`: "Replace each with a near one too, narrower and wider". The author did it for the names of the style sheet, not for the grammar of the tokens |
| B3 | Accepted, minor, fixed: the exact third, and 18 px on a cover | 11.4 px on a slide and 18.6 on a cover, each with its row: green before, red now | |
| B4 | Accepted, minor, fixed: each relation compares the unit | six measures of a sheet in rem, with their rows: three tests red now | |
| B5 | Accepted, minor, fixed: the marks of a window have a test, both ways; the sentence on a narrow window is named among what no test holds | `mark.tie` in both texts: green before, red now | |
| B6 | Accepted, minor, by question 2 of "To decide": ADR 0132 | read: `cmd/generate` is the one reader that is no test, and asks for no name on a slide or a cover. A third critic then read the ADR alone, with six findings, all accepted: its "Critique" lists them | |
| B7 | Accepted, minor, fixed: three cases | `mark.ti`, the line styles left out of the comparison, the scale of a sheet: green before, red now | |

### To decide

Asked of the session `manager-sessioni-claude`, which answers on the user's delegation:

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | The words of `mark.ring`, after A7: the short text of the canvases, or the one that joins both | the short one | as recommended: "The width of the ring around the node." on every medium. The user confirms it before 1.0.0, with the words that leave |
| 2 | The error by name on a slide, which ADR 0113 puts in this increment (B6): with the first code that reads the tokens of a canvas, or a search by name now, that nobody calls | with the canvases | as recommended, by an ADR that wins on that line: ADR 0132 |
| 3 | The line for `.claude/skills/implementa/SKILL.md` accepted in the work before this one, "Such a sentence is tried as its reader follows it: on a page with no attribute, in a section with one, and printed", gains "in forced colours" before "and printed". It would have caught A1 | add it | accepted, not yet applied: it goes with the one work on the skills |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-25:

- `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md` and `-2.md`, with the token files in `source/src/tokens/`; the design of the values in the style sheet and its review, with `source/data.diff`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`, `.ai-docs/skills/learning.md`; ADRs 0011, 0065, 0072, 0076, 0078, 0088, 0103 to 0109, 0113, 0117, 0120 to 0123 and 0131.
- `cmd/generate`, `internal/css`, `internal/dtcg`, the tests of `tokens/` and the doc of each path, at `412d52b8`, and what changed in them up to `1d644d06`.
- The format, Design Tokens 2025.10, and the CSS of forced colours: the sources of the design, not read again.
