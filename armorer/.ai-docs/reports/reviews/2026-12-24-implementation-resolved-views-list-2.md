<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of resolved-views-list, 2026-12-24

- Skill: /implementa
- Commit: `29c40cf3` in the worktree `.claude/worktrees/token-views`, with this change on it.
- Answers: `.ai-docs/reports/reviews/2026-12-24-resolved-views-list.md`, findings 1 to 9.

## Agreed

- The nine findings of the review, with its `source/fixes.diff`, applied as it is on `29c40cf3`. The default branch is not merged here: the manager session asked for it at `/consegna`, once the works that come first are in it.
- Level: full, since a run that makes the fixes of a review has at least the level of that review.

Words used here: a *view* is one choice of `theme`, `context` and `medium` with every role resolved. A *fault* is a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Points

All nine are done. Each new test was seen to fail on the old words, or, where the words did not change, on a fault.

| # | What changed | Files | Proof |
| --- | --- | --- | --- |
| 1 | The rule for forced colours is held whole | `tokens/views_test.go` | seven faults, `forced`: all caught |
| 2 | The title "On paper" and the sentences that the section sends to are held | `tokens/views_test.go` | six faults, `paper`, and M2: all caught |
| 3 | A slide or a cover written to a file takes the theme of who makes it, or else light, and the colours of the views; one shown on a screen has a reader | `README.md`, `tokens/armorer.views.schema.json` | the new tests fail on the old words; eight faults, `theme`, and two of the `forced`: all caught |
| 4 | What each role is for is in its description, in `tokens/theme/`, and not in the views | `README.md` | the new test fails on the old words; three faults, `role`: all caught |
| 5 | "On a sheet, always light." at `theme` in the resolver document | `tokens/armorer.resolver.json` | the new test fails on the old words; two faults: caught |
| 6 | The table of a colour and the lines around it are held | `tokens/views_test.go`, `.ai-docs/code/internal/views.md` | four faults, `colour` and `file`: all caught |
| 7 | The words of `medium` on a slide and a cover are held | `tokens/views_test.go`, `.ai-docs/code/tokens/tests.md` | four faults, `resolver`: all caught |
| 8 | With a view out of its place, the test names the place, what is there and what should be | `tokens/views_test.go` | two views swapped, one less, one with another input: caught |
| 9 | The changelog says that neither the style sheet nor the views hold the measures of a canvas | `CHANGELOG.md` | no test: "What no test holds" of `tests.md` names it, and a review reads it |

What differs from `fixes.diff`:

- **The section of `README.md` is compared whole, sentence by sentence.** The fixes held whole paragraphs, and the trial below still wrote a line after the last one. This is the third time that words left free are found here, after the review of the design and that of the code: pieces, however long, leave something beside them. The three rows on which view to take are held by their own test, tied to the document. A fourth row, or one of them twice, fails.
- **Every description of the schema of the views is held**, six more than before, and `medium` and `theme` of the resolver document are held whole. So `tests.md` no longer lists them among what no test holds.
- "Not in this file" became "not in the views": in `README.md` it could be read as `README.md` itself.

Doors: all two-way today, since nothing is released and no product reads the file. The rule of finding 3 is one-way from 1.0.0. ADR 0117 has it, with what must come before and the yes of the user, still owed.

## Mutation trial

A subagent, on its own copy, with the faults of the review unread: six faults, one caught, five survived. Each was seeded again here, on the tests as they are now.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | a last line in the section: "for a slide that is saved as one, take sheet" | survived | caught: `TestReadmeTellsAProgramWhatTheFileCannot` |
| M2 | on paper, "the sign and the words beside it, or leave a gap" | survived | caught: `TestReadmeOfPaperSaysWhatTheViewsSendTo` |
| M3 | in the schema, at `input`: "A member left out takes its default." | survived | caught: `TestViewsSchemaSaysHowAViewIsFound` |
| M4 | in the resolver document: "The appearance of a window" | survived | caught: `TestReadersOfTheTokensAreToldTheThemeOfASheet` |
| M5 | in the changelog: "The style sheet does not hold them yet, the views do" | survived | no test, on purpose: the changelog tells what changed, and a review reads it. The same fact is held where a program reads it, in the schema and in `README.md` |
| M6 | the media of two views swapped, their colours left in place | caught | caught: four tests |

Faults seeded here:

- `source/faults.py`: 55, with the 28 of the review and M1 to M6. Two survive, M5 and the same sentence of the changelog cut short.
- The faults of the first implementation, on the new tests: 134, none survives. Three more change words that finding 3 and finding 4 rewrote; faults of the list above take their place.

## Surface

None: no system runs anything new, and nothing listens, trusts or keeps more than before. The generated files keep their bytes.

## Rollout

- Nothing is deployed or released. The change reaches who reads the repository once it is merged; the changelog has its line under "Unreleased".
- After it: the jobs of the pull request, which run the same checks and tests.
- To go back: a revert. No signal to watch, since no product reads the file.

## Checks

- `task --dir .. check`, the whole repository: green, the lint with 0 issues and the generated files in line.
- `task test:unit`: nine packages green, the browser test included.
- Only CI shows: the tests of every module of the repository together.

## Verified

- The new tests with the works that enter first, the colour of the step (`396dbe93`) and the reader of a transition (`bdd92ecd`), joined in a clone: 24 views, 32 roles in each, every test green.
- Go 1.27.5, golangci-lint 2.16.0, ruff, `jq` and Python 3, all from the machine.

Not verified:

- That a program follows the words: none reads the file yet.
- The merge with the default branch as it will be. `CHANGELOG.md` and `.ai-docs/code/tokens/tests.md` will conflict with the work of the step.

## Way back

`git revert` of this commit alone: it changes words and tests, no value, and leaves the list of the views as it was.

## Independent critique

- Level: full, as the review whose findings it fixes.
- Critic: none in this run. The two of the review read the code, and its fixes need no new review (ADR 0016).
- Trials: M1 to M6, above. Count: 6 faults: 1 caught, 5 survived; 4 now have a test, 1 is left to a review. Cost: 104,127 tokens, 2.2 minutes.

**The proposal of the review, made stronger by the trial, still waits for the yes of the user.** In `.claude/skills/implementa/SKILL.md`, at the end of the line "The same for each sentence that tells a reader what to do":

> Its test compares the whole section, never pieces of it, and the sentences it sends to: a word between two pieces, or a line after the last, changes unseen.

It would have caught findings 1, 2 and 6 of the review, and M1 to M4.

## Sources

Read on 2026-12-24:

- The review and its `source/`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`, ADRs 0016, 0054 and 0117.
- `README.md`, `CHANGELOG.md`, `tokens/views_test.go`, `tokens/sheet_test.go`, the two descriptions of `tokens/armorer.resolver.json`, the schema of the views, and the docs of each path, at `29c40cf3`.
- `origin/main` at `760cdc5a`, only to see that the works that come first are not in it yet.
