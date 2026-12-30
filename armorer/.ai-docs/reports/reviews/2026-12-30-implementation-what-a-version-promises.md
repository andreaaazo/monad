<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of what a version promises, 2026-12-30

- Skill: /implementa
- Commit: `feat(armorer): keep an old name for one major version`, on the branch `worktree-what-a-version-promises`, over `266a5ab5`. 999 lines of code and tests, and the docs.
- Answers: increment 1 of `.ai-docs/reports/designs/2026-12-30-what-a-version-promises.md` (ADR 0162). Increments 2 and 3 are not begun: the second waits for the user in person, the third comes with the first release after 1.0.0 (the manager session, 2026-12-30).
- The critique, word for word: `critique.md` in the folder beside this file. The scripts: its `source/`.

An *old name* is the name that a token had before a rename. From 1.0.0 it keeps working for one major version. A *fault* is a small change made on purpose, to see whether a test fails.

## Agreed

- The generator takes an old name, `{"$value": "{new}", "$deprecated": "Use {new}."}`, and the style sheet and the views go on giving it. No name is old today, so no generated file changes.
- Level: full, because it changes a published interface and holds a one-way door (`.ai-docs/critique.md`). `/implementa` stops at this level on a design that no `/revisiona` has read, and none has: the manager session asked to build it all the same, on the user's delegation, and that the critics of `/revisiona` read the design and the code together, here.
- Settled before, by the manager session on the user's delegation: `deprecated` is optional at the root of the views and absent when nothing is old; an old name for the three roles that the sheet draws with is refused; no comment in the CSS.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The reader takes an old name, and refuses each other `$deprecated`, `$extensions` beside it, and an alias of it, whole or as a part | `internal/dtcg/{tokens,dtcg,read,resolve}.go` | two-way until 1.0.0 | `TestLoadRefusesTokenFileByItsFault` (9 rows), `TestResolveGivesAnOldNameTheValueOfTheNewOne`, `TestResolveRefusesAnAliasOfAnOldName` |
| 2 | Done. The style sheet writes the old name beside the new one, and refuses the one that it draws with and the one that would vanish | `internal/css/{old,css}.go` | two-way until 1.0.0 | `TestWriteReadsTheNewNameInAnOldOne`, `TestWriteGivesAnOldStyleTheRulesOfTheNewOne`, `TestWriteRefusesAnOldNameThatThePageCannotFollow`, `TestWriteRefusesAnOldNameForEachRoleThatTheSheetReads` |
| 3 | Done. The views give the old name what the new one holds, and `deprecated` once, at the root | `internal/views/views.go`, `tokens/armorer.views.schema.json` | **one-way with 1.0.0**: a closed schema takes no member later. It enters before, and is absent today | `TestWriteGivesAnOldNameWhatTheNewOneGives`, `TestWriteRefusesAnOldNameWithNothingInItsPlace`, `TestViewsSchemaTakesOldNames`, 5 rows of `TestViewsSchemaRefusesEachFault` |
| 4 | Done. The command asks that an old name stands wherever the new one does, and leaves it out of the list of the roles | `cmd/generate/main.go` | two-way | `TestRunRefusesAnOldNameThatIsNoAliasInEachView`, `TestRunListsTheRolesInTheirThreeLooks` |
| 5 | Done. Each name of today is tried as an old one, on a copy of the tokens | `cmd/generate/old_test.go` | two-way | red with no old line, with no old class and with a line that reads another property |
| 6 | Done. The changelog and the helpers of the tests know an old name | `tokens/{changelog,tokens}_test.go`, `docs/docs_test.go` | two-way | `TestNewestReleaseSaysWhichNamesStand`; the day of the first old name, below |
| 7 | Done. What a product must know | `docs/web.md`, `docs/program.md`, `CHANGELOG.md` | two-way | `TestThePageOfAProgramTellsWhatTheFileCannot`, `TestThePageAndTheChangelogNameEachMemberOfAColor`; the words of `docs/web.md`, no test |
| 8 | Done. The docs of the paths, and how a name changes | `.ai-docs/code/tokens/old-names.md`, new, and seven more; ADR 0162 | two-way | read |

**Not of the design, and added:**

- The generator refuses an old name with characters that the sheet cannot hold; one whose new name is not in the view; one that would vanish from the sheet; words with a second name in braces; `$extensions` beside an old name. Each was a silent loss, and each is tried.
- `docs/web.md` has a paragraph. The design left it to increment 2, and the bar asks for a limit in the doc that its reader reads, in the same change.
- **From which version an old name lasts:** the first words said "when a name changes, the old one stays". That is false until 1.0.0, so all three texts say "From version 1.0.0".

**Of the design, and wrong:** five tests learn an old name, it says. They are nine: ADR 0162 and the design were written on a trial with fewer kinds of names. `old-names.md` has the nine. The three files of the draft that this worktree was bringing in line with the new names are not in the commit: the code replaces them.

## The faults

- **`source/faults.py` lists them from the diff,** each value, condition, message and statement of the new code changed alone into a near one, and runs the tests of the five packages of code: 210 faults, 194 red, 6 that do not build, 10 green. The three of the six that change what the code does were made by hand, and are red. Of the ten, two showed a weak test, now firm: names whose groups start with one letter, and the order of the names in a refusal. Seven are in the error of filling the template, which nothing can cause, as before this work. One adds a letter to the marks that a name loses at its start, which changes no name of ours.
- **The mutation trial,** by a subagent, six faults of another kind, on what the docs promise. All six survived. Each has a test now, and each was planted again:

| # | Fault | Then | Now |
| --- | --- | --- | --- |
| M1 | an alias of an old name refused when whole, and not as a part of a style or a transition | survived | `TestResolveRefusesAnAliasOfAnOldName` |
| M2 | the old class put in by plain replacement: `.type-body` inside `.type-body-small` | survived | `TestWriteGivesAnOldStyleTheRulesOfTheNewOne` |
| M3 | `deprecated` read from the first view alone | survived | `TestWriteGivesAnOldNameWhatTheNewOneGives` |
| M4 | the command does not look at the groups that the sheet leaves out, as `motion.*` | survived | `TestRunRefusesAnOldNameThatIsNoAliasInEachView` |
| M5 | the schema takes an old name of two parts alone | survived | `TestViewsSchemaTakesOldNames` |
| M6 | a name both under "Deprecated" and "Added" counts as in use | survived | `TestNewestReleaseSaysWhichNamesStand` |

- **The day of the first old name,** in a copy: `source/first_names.py` adds one to each of the eleven groups and one of a `$root`, writes the generated files and the changelog. Nine tests of those that need no browser fail, the ones that `old-names.md` names. The same with `color.border.control.$root` moved to `color.edge.control`: the rehearsal of point 5 stays green.
- **In the pinned browser,** `source/prove.py`, on the built code, and again after the fixes: eight names changed, 14 sections, three widths, screen and paper, 16 computed properties each. **0 of 8640 elements differ from today, with a page that reads the old names, and with one that sets them too.** With the old names taken out of the sections on purpose, 36 differ.
- **The option that the design rejected by reasoning alone,** the old name with a copy of the value, drawn in the same page: the same where one name is used. Where a page sets the new name and reads the old one, 234 differ, and 36 with the chosen form.
- **A name set to the other one,** `--new: var(--old)` on `:root`: both are lost, in the browser.

## Surface

None: nothing listens, runs with a privilege or keeps data.

## Rollout

- Nothing is deployed and no version is published. The generated files are byte for byte those of before, and no product meets an old name today.
- What shows that it works after the push: the checks of main, green. The signal to go back: `task generate` changes a file, or a test of `tokens/` fails on a name in use.

## Checks

- `task test:unit`, over `266a5ab5`: 15 packages, green, with the tests in the pinned browser. `task generate:check` is in the next.
- `task --dir .. check`, `lint:commits` on the whole history, the parity of `CLAUDE.md` and `AGENTS.md`, and `git diff --check`: green.
- Left to CI: nothing of this work alone. It runs the same on the commit in main.

## Verified

- Each point of the table, by the tests and the faults above.
- **Not verified:** the first real rename, with its pages and its pictures. The tests that open a browser, on a copy with old names. What the sync to Figma does with one: it does not exist.
- No test holds: the words of `docs/web.md`, of the changelog and of the schema on what an old name is (`.ai-docs/code/tokens/unheld.md`); when an old name must go, which comes with increment 3.

## Way back

Revert the commit. No token has an old name, so no file and no product changes.

## Independent critique

- Level: full, because it changes a published interface and holds a one-way door.
- Critic: `.claude/agents/critic.md`, twice, each with one half of the checklist: A the doors, the interface and the design system; B the code, the tests and what is seen. Both read the design, ADR 0162 and the commit.
- Count A: 14 findings: 14 accepted, 0 rejected, 0 to decide. Cost: 156,242 tokens, 4.9 minutes.
- Count B: 10 findings: 10 accepted, 0 rejected, 0 to decide. Cost: 184,578 tokens, 10.4 minutes.
- Trials: M, six faults, six survivors, six tests: "The faults". Cost: 161,167 tokens, 8.6 minutes.
- The briefs and the replies, word for word: `critique.md` in the folder beside this file. Nothing was rejected, so there is no rebuttal. No critic read the fixes.

### Verdicts

Each evidence was run again in a copy.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, important: a limit, written in ADR 0162 and in `old-names.md` with its way, a plain alias until the next major version. The generator cannot tell a role retired from a role renamed. The user sees it with the three final names | `color.state.info` over `color.text.primary`: refused, as it says | `work:` the colour of an ink is shared by nine roles or more |
| A2 | Accepted, important, fixed: the rehearsal looks at the `$root` too | `color.border.control.$root` renamed: green | `held:` `.claude/skills/implementa/SKILL.md`, "with each state its input can hold" |
| A3 | Accepted, important, fixed: it counts each old line and class by its name, before it takes them out | red on three faults of the sheet | `held:` `.claude/skills/implementa/SKILL.md`, "every new test is seen to fail without the change it covers" |
| A4 | Accepted, important, fixed: "the views hold no old name", in the schema and in `docs/program.md` | an old `page.widest`: the views are the same bytes | `held:` `.claude/skills/revisiona/checklist.md`, "A limit that a design accepts" |
| A5 | Accepted, important: a consequence in ADR 0162, for the list when it enters `README.md`. The token tells its reader which one to take, and an alias has no `$extensions` of its target anywhere here | `.ai-docs/code/internal/dtcg.md`, "Aliases and their types" | `held:` the same line |
| A6 | Accepted, important, fixed: ADR 0162 names ADR 0038 beside ADR 0011. The user must see it with the list | ADR 0038, "Context" and "Decided by" | `held:` `.claude/skills/progetta/SKILL.md`, "Each word the design makes true" |
| A7 | Accepted, important, an open point: "Revisit when" of ADR 0162, and `old-names.md`. No sync exists to decide it on | ADR 0012, "Confirmation" | `held:` the same line |
| A8 | Accepted, important, fixed: the proof ran on the built code, twice, and is kept here with its script. ADR 0162 and step 6 of `old-names.md` ask for it again at the first rename | 0 of 8640, and 36 with a fault | `work:` the run came after the commit that the critics read |
| A9 | Accepted, minor, fixed: step 5 says that the tables and the pages change too | the step | |
| A10 | Accepted, minor, fixed: step 2 shows the form of a `$root` | the step | |
| A11 | Accepted, minor, fixed with B2 | `ErrLost` | |
| A12 | Accepted, minor, fixed with B3 | the row of the reader | |
| A13 | Accepted, minor, fixed: a paragraph of `docs/web.md` | the page | |
| A14 | Accepted, minor, fixed: the option is in ADR 0162, drawn in the browser | 234 against 36 | |
| B1 | Accepted, important, fixed: it is A3 | the same three faults | `held:` as A3 |
| B2 | Accepted, important, fixed: `ErrLost`, unless both names are of one group, as two widths | the test, red with no check | `held:` `.ai-docs/principles.md`, 11 |
| B3 | Accepted, important, fixed: the words hold one name in braces, the right one | the row, red with no count | `held:` `.claude/skills/implementa/SKILL.md`, "narrower and wider" |
| B4 | Accepted, important, fixed: it is A2 | the same rename | `held:` as A2 |
| B5 | Accepted, important, fixed: it is A8. The script here lays no draft | `source/prove.py` | `work:` as A8 |
| B6 | Accepted, minor, fixed: nine tests, two of them for a motion | `source/first_names.py` | |
| B7 | Accepted, minor, fixed: the whole sheet is written once with no old name, and read | `TestWriteRefusesAnOldNameForEachRoleThatTheSheetReads` | |
| B8 | Accepted, minor, fixed: refused by the reader | the row, red with no check | |
| B9 | Accepted, minor, fixed: step 1 says who sees a pair | the step | |
| B10 | Accepted, minor, fixed: `docs/web.md` says it | the browser: both lost | |

The runner-up of A, the copy of the value, was drawn: it loses more. The one of B, one block on the root and on each section, stays rejected by the 144 of the design, and its one merit, that no old name can miss, is now `ErrLost`.

No proposal for a bar: each lesson is held by a line that was there, and was not followed.

## Sources

Read on 2026-12-30: `DTCG` 2025.10, "Deprecated" and "Alias", from the official schemas and the suite in `internal/dtcg/testdata/`; the code and the ADRs at `12066d59`; chrome-headless-shell 159.0.8154.112, the pinned browser. Go 1.27.5 and golangci-lint, by the locks of the repository.
