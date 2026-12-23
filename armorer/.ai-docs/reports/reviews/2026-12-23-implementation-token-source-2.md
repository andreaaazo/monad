<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the token source, increment 2, 2026-12-23

- Skill: /implementa
- Commit: written on `bf58af6`, in the worktree `.claude/worktrees/colour-tokens`; the default branch read at `ad134cd`.
- Implements: `.ai-docs/reports/designs/2026-12-23-token-source.md`, pull request 2 of its Plan, with findings 1 to 8, 10, 12, 13 and 15 of its review, `.ai-docs/reports/reviews/2026-12-23-design-token-source.md`, "ready with fixes".

## Agreed

- The data: the signed colours enter `tokens/` as design tokens, a command derives the neutral steps, a check holds the generated file in line, and each change to a token has its line in a changelog.
- Not here: the official schemas, which finding 11 gives to a third pull request. Findings 9 and 14 were in the first.
- Level: full. A published token interface is added, and a run that makes the fixes of a review has at least the level of that review (`.ai-docs/critique.md`).

## Points

| Point | State | Files | Door |
| --- | --- | --- | --- |
| The tokens: 13 primitives by hand, 22 neutral steps generated, 30 roles, in light, in dark and in Brand | done | `tokens/armorer.resolver.json`, `primitive.tokens.json`, `theme/`, `context/`, `generated/` | two-way: 0.x, and no product reads them |
| The command and its script | done | `cmd/generate/`, `scripts/generate`, `Taskfile.yml` | two-way |
| The root knows the generated file | done | `../REUSE.toml`, `../tools/checks/scripts/json/fmt` and `lint`, `../CONTRIBUTING.md`, `../monados/claude_docs/topics/ci/checks.md` | two-way |
| Finding 1: a brand colour serves only the roles its card names | done | `TestBrandColorsServeOnlyTheRolesTheirCardsName` | two-way |
| Finding 2: the changelog, held both ways, and what its test does not see | done | `CHANGELOG.md`, `TestChangelogNamesTheRoles`, `.ai-docs/code/tokens.md` | two-way |
| Finding 3: the grammar of the names, with no colour word | done | `TestRoleNamesFollowTheGrammar` | two-way |
| Finding 4: a role means the same in both themes | done | `TestRolesMeanTheSameInBothThemes` | two-way |
| Finding 5: sets and modifiers are described, light comes last | done | `TestSetsAndModifiersAreDescribed` | two-way |
| Finding 6: no measure in a primitive written by hand | done | `TestPrimitivesWrittenByHandCarryNoMeasure` | two-way |
| Finding 7: the changelog says what the descriptions hold | done | `CHANGELOG.md` | two-way |
| Finding 8: Signal Violet loses its origin in Figma too, as the user answered | done | `tokens/primitive.tokens.json` | two-way |
| Finding 10: the lines of docs the plan forgot | done | `CLAUDE.md`, `AGENTS.md`, `README.md`, `.ai-docs/code/tokens.md`, `.ai-docs/topics/design.md` | two-way |
| Findings 12, 13 and 15: the reasons in the docs | done | `.ai-docs/code/tokens.md`, `scripts.md` | two-way |
| The docs | done | `.ai-docs/code/tokens.md`, `cmd.md`, `scripts.md`, `internal/`, `.ai-docs/overview.md`, `.ai-docs/topics/`, `CLAUDE.md`, `AGENTS.md`, `README.md` | two-way |

951 lines of tests added, 806 of data, 342 of code, scripts, configuration and documents for people. No decision needs a new ADR: 0023, 0024 and 0025 hold them.

Where it differs from the design:

- **`color.text.display`** says "on the page: held there at or under Lc 90" (To decide 1). The two theme files are otherwise byte for byte the signed ones.
- **The test of the grammar** refuses `color.hue.control` in place of `color.hue.violet`: the second is refused for its colour word too, so it proved nothing of the category.
- **Tests the design does not name,** each from the mutation trial or from To decide 2: the ring and its ground, the order of the roles, the chromatic steps against the brand, the roles that descriptions name, the kind of each file, the exit status of `main`, the generated file in line. The last one stands beside the check of the script, which principle 14 asks for, and does not replace it.

The proof of the tests:

- Before the generated file existed, eight tests of `tokens/` were red.
- Each value, alias, condition, message and error was changed alone, in scratch copies: 155 faults, 150 caught. A 156th change, a role removed and logged as removed, is right and passes. The five that no test sees are words:

| Survivor | Why it stays |
| --- | --- |
| the document has no description | no reader depends on it |
| the group of the chromatic steps has none | a role and a primitive must have one, a group may not |
| a role changes meaning in both themes | only a reader can tell: it stays for the review |
| a measure written in words | a test refuses digits and `%` |
| the words of the usage of the command | the test compares the message with the constant that holds it |

- The relations between tokens, each value changed together with its row of the signed table: 11 faults, 11 caught.
- **The script, by hand:** one digit changed gives exit 1, the difference and the task to run; `--check` writes nothing; with no rule it exits 65 and the file stays; an unknown option gives 64; from another folder it works; with empty caches and no network it passes in 3.9 s and downloads no module.

## Mutation trial

A subagent, on its own copy. Each fault was run again here, before and after the new tests.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | the dark page moves with its row, the ring of the node stays | survived | caught, `TestRingIsTheGroundOnDarkAndInkOnPaper` |
| M2 | a role is renamed, a description keeps the old name | survived | caught, `TestDescriptionsNameRolesThatExist` |
| M3 | the command fails with exit status 0 | survived; the script then wrote an empty file | caught, `TestMainFailsWhenRunFails` |
| M4 | the check of the script never fails, on a stale file | survived | caught, `TestGeneratedFileIsInLine`: the stale file is seen without the script |
| M5 | a role is declared beside the primitives, hidden by each theme | survived | caught, `TestEachFileHoldsItsOwnKind` |
| M6 | the changelog removes a role that stands | survived | caught, `TestChangelogNamesTheRoles` |
| M7 | the series is reversed in dark, with its rows | survived | caught, `TestRolesKeepTheOrderTheirDescriptionsSay` |

Its three remarks:

- **R1.** The changelog said that no description of a primitive carries a measure, but a neutral step is named by its lightness. It now says which ones, and what a neutral step says.
- **R2.** `color.text.display` promised Lc 90 or less, and is Lc 91.4 on the raised surface in light. To decide 1.
- **R3.** The changelog said that every primitive gives a role its colour, but Resonance Ember serves none. It now says "the primitives under the roles". The same idea in the description of `primitive.tokens.json`, "semantic tokens alias them", stays: it says how the two kinds relate, not that each one is used.

## Surface

- `cmd/generate`, run by `go run` on a developer's machine and in the job Checks. Need: to derive the steps. It reads one folder through `os.DirFS` and `os.Root`, prints, and writes no file; a link that leaves the folder was refused in the trial of the script. No dependency, port, secret or permission.

## Rollout

- It takes effect at the merge, in the checks. Nothing is deployed, no product reads a token, and nothing old and new coexist.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: the gate of CI red on `main` for a cause in these files.

## Checks

- The fast checks, on the final work: exit 0.
- The unit tests, `task test:unit`: exit 0, five packages.
- The title `feat(armorer): add the colour tokens`: accepted by `task lint:title`.
- Only CI shows: the root `task test:unit`, with every module in it, and the time of `generate:check` in the job Checks.

## Verified

- The table of the tests against the signed one, by a script: 30 roles in light, dark and Brand, 35 primitives.
- The brand in Figma, read today: the five colour cards are those of `.ai-docs/topics/colour.md`.
- Lc 91.4 of R2, computed again with the formula and the two colours of the reply.
- The work merges with the default branch at `ad134cd` with no conflict (`git merge-tree`).

Not verified:

- The contrast of the tokens, by a check: increment 4 of the engine. The values are those of the signed report.
- The files against the official schemas: the third pull request.

## Way back

- Revert the commit: nothing reads the tokens. The first pull request can stay.

## Independent critique

- Level: full, because a published token interface is added, and it makes the fixes of a review at the full level.
- Critic: none in this run; at the full level the critics are those of `/revisiona`, which read the design. This run makes the fixes of a review "ready with fixes", so no second review follows.
- Trials: one mutation trial, 7 faults: 7 survived, all accepted and now caught; 3 remarks, 3 accepted. Cost: 128,403 tokens, 4.9 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-23-implementation-token-source-2/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, fixed | run again: survived, then caught | `bar:` the line of To decide 2 |
| M2 | Accepted, fixed | the same | `bar:` the same line |
| M3 | Accepted, fixed | the same; the script wrote 0 bytes and exited 0 | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": which test fails when the change is reverted |
| M4 | Accepted, fixed | the same | `held:` the same line |
| M5 | Accepted, fixed | the same | `work:` the reader refuses a path that two sets declare, not one that a set and a modifier declare |
| M6 | Accepted, fixed | the same | `work:` a test that read the names one way only |
| M7 | Accepted, fixed | the same | `bar:` the line of To decide 2 |
| R1 | Accepted, fixed | the description of step 16, read | `work:` |
| R2 | Accepted, by To decide 1 | 91.39, computed again | `bar:` the line of To decide 2 |
| R3 | Accepted, fixed in the changelog | no role names the accent | `work:` |

### To decide

| # | Question | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| 1 | `color.text.display` promises Lc 90 or less, true on the page (85.4 in light) and false on the raised surface (91.4). Say "on the page", or leave the words as signed? | "Dire «sulla pagina»". No value changes, and the signed rule already tests that role on the page alone. The limit is an open point of `.ai-docs/code/tokens.md` |
| 2 | Add to "Design system" of the checklist: "A relation that a description promises between tokens (the same as another, the strongest of a group, another role by its name) is compared by a test of its own: a table of the values changes with the value."? | "Aggiungerla". Written in `.claude/skills/revisiona/checklist.md`, and applied here to each relation the descriptions promise. No case in `.ai-docs/evals/` yet: it holds none, nor the commit they start from |

### Rebuttal

- None: nothing was rejected.

## Sources

All read on 2026-12-23.

- The design, its review, ADRs 0009, 0011, 0013, 0023, 0024 and 0025, at `bf58af6`.
- The signed files and tables: `.ai-docs/reports/systems/2026-12-21-colour-foundations.md` and `2026-12-20-colour-foundations-3.md`.
- Keep a Changelog, `https://keepachangelog.com`: 1.1.0 is the default, 2.0.0 a preview.
- The Figma file *Personal Brand → Main*, Brand Foundations and Color Specification.
- Go 1.27.5, golangci-lint, mise, Task and the other pinned tools of the repository, run in the worktree and in scratch copies.
