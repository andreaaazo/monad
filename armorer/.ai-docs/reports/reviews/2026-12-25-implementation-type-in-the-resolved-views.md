<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the type in the resolved views, 2026-12-25

- Skill: /implementa
- Commit: `d4bb6a58` in the worktree `.claude/worktrees/type-resolved-views`, over `debb0a9b`, with this change on it. `d4bb6a58` holds the first half of this same run, which stopped there.
- Answers: increment 1 of `.ai-docs/reports/designs/2026-12-25-type-in-the-resolved-views.md`, with the fixes of its review, `.ai-docs/reports/reviews/2026-12-25-design-type-in-the-resolved-views.md`, "ready with fixes".

Words used here. *The views*: `tokens/generated/armorer.views.json`, the file for a program that reads no CSS. *A fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*. *The styles*: the work of the worktree `type-style-sheet`, which gives a page its faces and enters the default branch first.

## Agreed

- Increment 1, the only one: each view holds the styles of the text, beside its colours. Built from the corrected draft, `1-views.diff` of the review, with fixes 1, 2, 3, 4, 5, 8, 9 and 10. Findings 6, 7, 11 and 12 were closed before.
- Two lines more for `README.md`, asked by the review of the faces: that the JSON file already does both steps of a program by itself, and that `Inter Variable` is for a program that loads the files, not for a page.
- Level: full. It publishes names that are one-way from 1.0.0, and it makes the fixes of a review at the full level.
- Started by the manager session, `manager-sessioni-claude`, on the user's delegation. The exception to ADR 0011 stays a proposal, not in force.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. A style is one flat object: the five members of the format, `ink`, and four more where the token has them | `internal/views/views.go` | `TestWriteGivesTheWholeFile`, `TestWriteRefusesAStyleThatItCannotSay`, `TestWriteLooksForAnInkInItsOwnViewAlone`, `TestWriteNamesTheFirstOfTwoStylesWithNoInk` |
| 2 | Done. The styles leave the list of what the views leave out, and each face has the name inside its file | `cmd/generate/main.go` | `TestRunNamesEachFaceAsItsFileDoes`, `TestRunRefusesFaultsAndWritesNothing` |
| 3 | Done. The schema says the form of a style, and what a toolkit leaves out, member by member (fixes 1, 2, 3 and 10) | `tokens/armorer.views.schema.json`, `tokens/extensions.schema.json` | the six `TestViewsSchema…` that are new, `TestAProgramIsTold…` |
| 4 | Done. `README.md` tells a program what to do with each member, the file of Barlow and the WOFF2 of Pango (fixes 4, 5 and 8) | `README.md`, `CHANGELOG.md` | the `TestReadme…` and `TestChangelog…` that are new |
| 5 | Done. The two lines of the review of the faces. The second does not name `fonts/fonts.css` yet, which this branch does not have: "Rollout" has its last words | `README.md` | `TestReadmeTellsWhoTakesWhichNameOfAFace` |
| 6 | Done. The generated file: 30 views with 13 styles, 14 on a cover, 366,688 bytes. The colours are the same, member by member | `tokens/generated/armorer.views.json` | `TestGeneratedFilesAreInLine`, `TestViewsHoldTheSignedColorsAndStylesAlone` |
| 7 | Done. The docs of each path | `.ai-docs/`: the overview, `code/`, `topics/design.md` and its part on the type, ADR 0135 | read against the code |

What differs from the draft: the two lines of point 5, `calt` named in the row of `ligatures` (M6), and 15 more tests, 13 of which tie a sentence or a list to the data. The two schemas, the changelog and the code that is no test are the draft, line by line. The change adds 1,086 lines by hand, 780 of them in tests, and takes out 104.

Doors: the flat form, the ten names, the ink by name, the two units, the family of two names and the meaning of a `rem` are one-way from 1.0.0, and the user confirms them before it (ADR 0135). `Inter Variable`, the words, the tests and the code are two-way.

**Each new test was seen to fail.** `source/reverts.py` puts each file back alone, as it was before the work, and `source/reverts.txt` has its outcome; the seeded faults below do the rest. Of the seven files, six make tests fail and `views.go` stops the build of its two packages; none of the 23 tests that the change adds is left without a failure.

## Mutation trial

A subagent with an empty context, in its own copy, with the faults of the author unread. **Six faults, one seen, five survived. The five are accepted, and closed here.**

| # | Fault | Now |
| --- | --- | --- |
| M1 | the weight of a style written as a whole number | caught by `TestWriteGivesTheWholeFile`: the fixture has a weight of 450.5 |
| M2 | `$extensions` left out where the views of less motion are compared, so an ink that only they change would vanish | caught by `TestRunRefusesLessMotionThatChangesMore`, "the ink of a style" |
| M3 | the ink looked up among the colours of every view written so far | caught by `TestWriteLooksForAnInkInItsOwnViewAlone`, which is new |
| M4 | the text of a slide in `rem`, with the views generated again | seen from the start: `TestViewsHoldTheSignedColorsAndStylesAlone` |
| M5 | a schema that takes no spacing above 0 | caught by `TestViewsSchemaTakesTheEdgesOfAStyle`, "a large and loose style" |
| M6 | `liga` and `calt` change place in `README.md`, where "the second" said which one joins the signs of JetBrains Mono | the sentence names `calt` now, so the order says nothing, and a test counts both mentions. That it is `calt` is true of the file, whose features were read, and no test reads it there: `.ai-docs/code/tokens/unheld.md` |

M1, M2, M3 and M5 were seeded again here, one by one, and a test fails for each.

Faults seeded here, by `source/faults.py`, which lists them from the difference and seeds each alone, each value with a near one narrower and wider; the outcome of each is in `source/faults.txt`. **627 faults on the final tests, 574 caught, 53 survived.** Every fault in the Go code is caught (132, of which 37 do not build), every one in the schema of the tokens (20) and in the changelog (34).

| Survivors | What they are |
| --- | --- |
| 19 of 290 in the schema of the views | words alone: the names 16 and 1 of OpenType, the 400 that a toolkit may draw, "half" and "below 0" of a line, "never", "not" |
| 34 of 151 in `README.md` | what Qt and GTK did in the trials (12, 15, 34, 3 and 10 px, 6.10, 98304, GTK 3 and 4), "below 0", a link or a name taken out whole, the head of the table |

`.ai-docs/code/tokens/unheld.md` names them, and `/revisiona` reads them.

What the survivors of the first round gave, before the second:

- the kinds of a face: one more in the list of the schema passed. `TestViewsSchemaTakesTheKindsOfTheFacesAlone` holds them now;
- a weight at 0.95 or 1000.05, and one between two whole numbers: two edges came nearer, and one was added;
- a name such as `type.claim-2`: refused now by a case of its own;
- the sum of a line in the schema, and the two widths of a window in the changelog: worked out again by a test each;
- `input`, `tokens` and the names of the systems in `README.md`: `TestReadmeNamesWhatAProgramMeets`.

**The old check and the new one, on the same 31 faults** of the names, the colours, the inputs and the file: the schema of `debb0a9b` refuses all 31, and so does the new one. The case "a group with almost the name of type" is gone from the command, since `type.` is no longer left out there: a length under `types.` is refused by its type, and a style by the schema. The writer refused every value that is no colour, a style too: that is the change.

## Surface

None: nothing listens, runs or trusts more than before.

## Rollout

- It reaches its users with the merge: no package is published, and a program takes the file from the repository. One that reads the colours by name finds them where they were; one that walks all of `tokens` and takes each for a colour breaks, and none is known.
- After it, from `armorer/`: `task generate:check` ends with no difference shown, and `jq '.views[0].tokens["type.body"]' tokens/generated/armorer.views.json` prints a style with its `ink`. Both ran here.
- The signal to go back: a program that cannot read the file, or CI red on the default branch.

**It enters after the styles.** Tried here in a scratch copy, with this change merged into `a4325ecd`, the last commit of that branch: the views and the style sheet come out with the same bytes, and the tests of the three packages pass, but those of the browser, which did not run. `README.md`, the register of the ADRs and five docs of `.ai-docs/` meet in a conflict, and each keeps both texts but for the two places below. On that day:

- `README.md`, the item "A program that finds a font…" is the one of the styles, with one sentence more after "the name inside its files": "The JSON file does both by itself." It takes the place of the two sentences of this branch.
- `README.md`, row `fontFamily`: "a page takes `Inter`, the name in [`fonts/fonts.css`](fonts/fonts.css)." The name `@font-face` then leaves the list of `TestReadmeNamesWhatAProgramMeets`.
- The docs keep both texts, and `.ai-docs/code/tokens/tests.md` passes its 300 lines: a part of it moves to a file of its own.
- `task generate`, which finds nothing to write, and the checks again.

## Checks

- **The checks and the unit tests of Armorer:** `task check` and `task test:unit`, the browser among them, green on the final tree.
- **The fast checks of "Commands", on the whole repository:** green, the new files among them: formats, lints, licences and the generated files.
- `task check` was red five times before: 13 findings of the linter on the new tests, then 2, 3, 1 and 2, on functions too complex, long lines and an answer not checked. Each was fixed in the test, and no rule was silenced.
- Two of our own runs met their limit of 120 seconds under the load of the machine, and were cut: the reverts, and the preparation of the last eleven faults. Both scripts now go on where they were, and both ran to the end.
- Only CI shows: the tests of every module of the repository together. The title of the pull request, `feat(armorer): give a program the styles of the text`, is for `/consegna` to check.

## Verified

- **What `README.md` says, followed in Qt 6.10.2 against the pinned browser,** by `source/compare.sh` of the review on the file of this change: 79 styles in six views, the widths within 2.1 px and 1.0 %, the lines equal, the baselines within 0.3 px. The numbers of the review, unchanged.
- The scale of GTK 3.24.52: `gtk-xft-dpi` reads 98304 at a scale of 1, with no settings daemon too.
- The style sheet, `tokens/generated/armorer.css`, has the bytes of `debb0a9b`. No page and no program reads the views, so nothing seen changes, and there is no render.
- The Figma file, read only: nothing there says how a style reaches a program, and the five cards of the colours match.
- The default branch, at `c1f4b426`: three commits more than the base, none of Armorer, and it merges with no conflict.
- Tools: Go 1.27.5 and golangci-lint by `mise`, Python 3 and `systemd-run` of the machine.

Not verified:

- GTK 4, KDE, Windows and macOS, and a real program: none reads the file.
- The name inside the files of Inter by a test: the standard library of Go reads no WOFF2. It was read with `fc-scan`, and `.ai-docs/code/fonts.md` says when to read it again.

## Way back

`git revert` of the commit, alone: nothing reads the styles.

## Independent critique

- Level: full, as the review whose fixes it makes: "a published token or component interface added".
- No critic ran here: at this level the two of `/revisiona` read the change.
- Trials: M1 to M6, above. Count M: 6 faults, 5 survived, 5 accepted: 4 now caught, 1 made harmless and named. Cost: 189,670 tokens, 17.6 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-25-implementation-type-in-the-resolved-views/trial.md`.

## Sources

Read or run on 2026-12-25:

- The design and its review, with the corrected draft; ADRs 0011, 0024, 0117, 0120, 0123 and 0135; the principles and the checklist.
- The branch of the styles at `6e103c4c`, then at `a4325ecd`.
- Go 1.27.5, `encoding/json/v2` and `errors.AsType`, by `go doc`. `github.com/google/jsonschema-go` v0.4.4.
- Qt 6.10.2 and GTK 3.24.52 of the machine; the pinned browser, chrome-headless-shell 159.0.8154.112.
