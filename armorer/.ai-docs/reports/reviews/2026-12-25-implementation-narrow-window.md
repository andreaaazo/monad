<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the narrow window, 2026-12-25

- Skill: /implementa
- Commit: `bfa9f0ee` in the worktree `.claude/worktrees/type-tokens`, with this change on it. It holds the default branch at `6559d93b`.
- Answers: increment 1 of `.ai-docs/reports/designs/2026-12-24-type-tokens.md`, and findings 1, 2, 8, 9 and 12 of its review, `.ai-docs/reports/reviews/2026-12-25-design-type-tokens.md`, "ready with fixes".

Words used here: a *view* is one choice of `theme`, `context` and `medium`. The *writer* is `internal/css`, which writes the style sheet. A *fault* is a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Agreed

- Increment 1 of the design: `medium` gains `narrow`, a window under 75 rem, with no file and the colours of `wide`. The draft is the corrected `narrow.diff` of the review.
- Level: full. A run that makes the fixes of a review has at least its level, and a published name is a one-way door from 1.0.0.
- Started by the manager session, `manager-sessioni-claude`, on the user's delegation: this increment alone, nothing more than the plan says, and the critics that the level asks for.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. `narrow` in the document and in the two schemas; the views are 30, for 24 | `tokens/armorer.resolver.json`, `armorer.views.schema.json`, `contrast.schema.json`, `generated/armorer.views.json` | on the old data, 21 tests of `tokens/` fail. The six new views equal those of `wide`, and the 24 old ones keep their tokens |
| 2 | Done, findings 1 and 2. The writer takes a narrow window with no width, and refuses by name the first value that it changes | `internal/css/values.go`, `css.go` | on the old code three tests of the writer fail, and `TestRunRefusesFaultsAndWritesNothing`. Three proofs pass there too, since they hold what the old code did already, and only their fault shows them: M2, M4 and M6. Each of the eight narrow views is tried alone, with a length, a line and a colour |
| 3 | Done. The generator gives `Narrow` and no `Width` | `cmd/generate/main.go` | `TestGeneratedFilesAreInLine` and seven new cases of `TestRunRefusesFaultsAndWritesNothing`. `armorer.css` keeps its bytes |
| 4 | Done. The words for a reader, and the line under "Changed" | `README.md`, `CHANGELOG.md` | each word of the row `medium`, of the schema and of the document taken away alone: a test fails |
| 5 | Done. Each line of a doc that became false | `.ai-docs/code/`, `.ai-docs/topics/`, ADR 0122 | read by both critics, and the drafts laid over the result |

What differs from the draft, each found by a trial:

- **`takeWidth` also asks for `Narrow`.** The draft looked at `Width` alone, so a sheet with a `Width` and no `Narrow` lost that length, or was refused. The old writer and the new one were run on the same 72 fillings of `Sheet`: they differ in four, those of a narrow window with no width. No code fills it so today.
- **`isUndrawn` stays as it was.** The draft rewrote its line and changed nothing.
- **The words changed after the critics** (B1, B3, B6), and the tests have seven proofs more than the draft: M1 to M6, and the headings of the changelog (B2).

Doors: `narrow`, and the new meaning of `wide`, become one-way at 1.0.0. Nothing is released today, so a revert is enough. The user's own yes is due before 1.0.0, and the delegation does not cover it. All the rest is two-way.

## Mutation trial

A subagent, in its own copy, with the faults of the author unread. **Six faults, six survived.** Each was seeded again here, and each has its proof now.

| # | Fault | Now caught by |
| --- | --- | --- |
| M1 | a document with no `narrow` gives a sheet and no error | the case "no narrow window" |
| M2 | a layout in a narrow window left out of the views, unseen | the case "a layout in a window among the views" |
| M3 | the refusal for lengths and not for lines | `TestWriteAsksAWidthForWhatANarrowWindowChanges`, with a line |
| M4 | with no `Narrow`, the length of `Width` asked to be one on paper too | `TestWriteKeepsTheLengthOfAWidthWithNoNarrowWindow`, with another one on paper |
| M5 | another fault named first | `TestWriteNamesTheFirstValueWithNoWidthBeforeAContextThatFollows` |
| M6 | the same colour, taken from another token in a narrow window | a case of `TestWriteRefusesAValueWithNoForm` |

Faults seeded here by `source/faults.py`, which lists them from the diff, with M1 to M6, their near ones and those of critic B:

- **The code: 72 caught of 72.** Nine more do not build. Before the subagent, 57 of 58: the message could name the last value and not the first.
- **The words: 298 caught of 415,** each word alone, and each number one more and one less. The 117 that survive are all of `CHANGELOG.md`: what it says of `medium` beside where `narrow` starts. `.ai-docs/code/tokens/tests.md` names them.

To run them again, from `armorer/`, with `RUN` a program that runs a command in a folder with the pinned tools: `python3 -I faults.py . bfa9f0ee SCRATCH RUN code`, then `words`.

## Surface

None: no system runs anything new, and nothing listens, trusts or keeps more than before.

## Rollout

- It takes effect at the merge, for who writes tokens. Nobody loads the files yet.
- After it, from `armorer/`: `task generate:check`; and `grep -c '"medium": "narrow"' tokens/generated/armorer.views.json` gives 6 (both run here).
- The signal to go back: CI red on the default branch, or the space and the data that cannot stand on it.

**For the works that wait,** each tried over the final code; `.ai-docs/code/tokens.md` says what to do, in "The lines of each work" and "The tests that stop":

| Work | Where its draft stops | Tests that stop |
| --- | --- | --- |
| The space, 3 | `space.diff`: the literal of `css.Sheet`. `Width` is added by hand | 10 |
| The data, 2 | `data.diff`: the case "a medium with no form", to skip. One more line applies and is wrong: `narrow` in `isUndrawn` | 12 |
| The motion, 3 | its draft: five pieces in four files | those of its draft, but four cases with one word |
| The type, 2 and 3 | nowhere: `pairs.diff`, then `styles.diff`, and every test passes | 1, then 9, all mended by the drafts |

The motion is already code in its own branch, at `dab4f744`. A merge of it with this change, tried in a copy, stops in seven files: `CHANGELOG.md`, `cmd/generate/main.go`, `tokens/tokens_test.go` and four of `.ai-docs/`. The second to ship resolves them, and keeps `narrow`.

## Checks

- The fast checks and the unit tests, the browser test among them: green on the final tree.
- **The first run of the fast checks was red,** on the format of `source/faults.py`, and was read as green for some minutes, since the command printed its own status last. Mended, and run again.
- The title `feat(armorer): name the narrow window`: accepted by `task lint:title` in the review of the design.
- Only CI shows: the tests of every module of the repository together.

## Verified

- The generated files, made again, are those of the tree; `armorer.css` and the neutrals have the bytes of the default branch. The views go from 157,723 to 197,100 bytes.
- Nothing seen changes, so there is no render.
- Tools: Go 1.27.5, golangci-lint 2.16.0, ruff and Python 3, all from the machine.

Not verified:

- The default branch gained `8abaad91` during the run, docs of `monados` alone. `/consegna` merges it.
- What a program that reads no CSS calls the size of the text of the system, on each platform: no product exists.

## Way back

`git revert` of the commit, alone, until the space, the data or the styles stand on it.

## Independent critique

- Level: full, as the review whose findings it fixes.
- Critic: `.claude/agents/critic.md`, two, each with its half of the checklist.
- Count A: 3 findings: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 170,806 tokens, 3.6 minutes.
- Count B: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 126,244 tokens, 2.7 minutes.
- Trials: M1 to M6, above. Count M: 6 faults, 6 survived, 6 now caught. Cost: 163,315 tokens, 4.4 minutes.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-implementation-narrow-window/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, `tokens.md` says 12 | the data laid over the final code: 9 tests of `tokens/`, 1 of `cmd/generate`, 2 of `internal/css`. The count of the author left the last package out | |
| A2 | Accepted, `tokens.md` names the five pieces | `git apply --reject` of the draft of the motion, run again: the same five | |
| A3 | Accepted, with B4: `css.md` says that a length of 0 or less is still refused | `readValues`, read again | |
| B1 | Accepted, fixed: 75 rem is "75 times the size of the text of the browser or of the system, which is 1200 CSS pixels where that size is 16", in `README.md` and in the schema | `TestReadersOfTheViewsAreToldEachChoice` holds every word. Where the text of the system is 13 the edge is 975: that is what the rem is for, since the widths follow the text size of the reader (ADR 0087, the user decided) | `bar:` the line below |
| B2 | Accepted, fixed: the test reads each entry that says where `narrow` starts, with its heading, and there are two | the three edits, and one more, seeded: each caught | |
| B3 | Accepted, fixed: the document and the changelog say that a slide and a cover stay so in a window of any width | the word of the document is held; that of the changelog is among those that no test holds | |
| B4 | Accepted, with A3 | the same | |
| B5 | Accepted, fixed: the two comments say that the value is refused | read again beside `blocks` | |
| B6 | Accepted, fixed: "in a wide window" | `TestReadmeTellsAProgramWhatTheFileCannot` holds it | |

**A line for a skill, waiting for the yes of the user.** The delegation does not cover it, and nothing in a skill changed. For `.claude/skills/progetta/SKILL.md`, Phase 4, after "one that no test holds is said in the report.":

> A value given to a reader in a unit that the reader may not have says what one of it is worth there.

It would have caught B1, which the design wrote and its review let pass. No case of `.ai-docs/evals/` goes with it: it is a line of `/progetta`, which has none.

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-25:

- The design, its review and their `source/`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`, `.ai-docs/skills/learning.md`, ADRs 0053, 0087, 0117, 0120, 0121 and 0122.
- `internal/css`, `internal/views`, `cmd/generate`, the tests of `tokens/` and the doc of each path, at `bfa9f0ee`.
- The kept drafts of the space and of the data; the draft of the motion and its branch at `dab4f744`, as plain files and in a copy.
- The Figma file, its list of pages, read only, on 2026-12-24: the same pages as the inventory of `.ai-docs/topics/design.md`. Its two pages of the brand were read whole that same day, for the review of the design. No colour, value or role changes here.
