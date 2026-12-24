<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the reader of a line, 2026-12-24

- Skill: /implementa
- Commit: written on `main` at `123ed705`, in the worktree `.claude/worktrees/stroke-style-reader`.
- Implements: `.ai-docs/reports/designs/2026-12-24-stroke-style-reader.md`, its one increment.

## Agreed

- `internal/dtcg` reads one more type of the format, `strokeStyle`, as one of its eight names. The form with an object is refused by name.
- Level: normal. Every door is two-way, and the change reaches only the pipeline.
- The run was started by the session `manager-sessioni-claude`, to which the user gave the answers of this work.

## Points

Every door is two-way.

| Point | State | Files |
| --- | --- | --- |
| The 19 rows of the official suite, from the purpose of each fixture | done | `internal/dtcg/testdata/dtcg-2025.10.expected.json` |
| The type, its eight constants, the function that reads it and its case in `readToken` | done | `internal/dtcg/`: `value.go`, `tokens.go`, `read.go` |
| The tests: a line, an alias between two lines, the two mismatches of type, eleven refusals | done | `internal/dtcg/read_test.go` |
| The docs | done | `.ai-docs/code/internal/dtcg.md`, `.ai-docs/topics/design/space.md` |

Read again at the pinned commit of the format, and still true: the eight names and their order, the two forms, and "Fallbacks", which speaks of a tool "displaying or exporting" a line.

Where it differs from the draft of the design:

- The comment of `Value` was written again by the reader of the type, so that part of the draft did not apply. It keeps the sentence of today.
- Four refusals more: `"dashed "`, `"{two"`, `{}` and `1`. Without the first and the third, two of the faults below passed.
- The alias test has four lines with three values, so an alias that ends on the wrong token fails.
- The line "still to be read" stands in `.ai-docs/topics/design/space.md`, no more in `design.md`.

The proof of the tests:

| Trial, in scratch copies | Result |
| --- | --- |
| The rows alone, on the old code | 19 fixtures red, those 19 |
| The new tests, on the old code | do not build: `undefined: Dashed` |
| 93 faults, one at a time: each name, constant, condition, kind, path, detail and case, wider and narrower, and the two halves of the type rule | 92 seen |

- The one not seen adds a ninth name, `dash`, to the list. The design accepted it. Once a file of tokens uses the word, `TestOfficialSchemasTakeEachFile` is red: tried.

## Surface

None: no command, dependency, port, secret or permission.

## Rollout

- It takes effect at the merge. No token, no generated file and no published name changes, so the changelog has no line.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: a valid file of ours is refused.
- Whoever joins tokens of the space to the style sheet writes the line there: `internal/css` refuses each token that is no colour, by name.

## Checks

- The fast checks, whole, on the code and its tests: exit 0. After the fix of the critique and this report, each of their parts again, run at the same time on the root of the repository: exit 0, `generate:check`, the strict lint and the licences among them.
- The unit tests, `task test:unit`: exit 0, eight packages.
- The title `feat(armorer): read how a line is drawn`: accepted by `task lint:title`.
- Only CI shows: the root `task test:unit`, with every module in it.

## Verified

- G1, the signed line resolves: the signed files of the space, laid over the tokens of today, give `edge.off` = `dashed` in 30 views of 30. The old reader refuses them: `Unsupported in space.tokens.json at edge.off: strokeStyle`.
- G2, the eight names and nothing else: 20,000 texts near them, 7,174 taken, 3,762 aliases, 9,064 refused as `InvalidValue`, with no difference from the list of the official schema. Of the suite, 60 of 147 invalid fixtures end on their own fault and 19 of 103 valid ones are read.
- G3, a line never stands for another type: the two mismatches, each broken and seen.
- G4, nothing else changes: the generated files keep their bytes, and no test of before was changed but the 19 rows.
- What the old reader refused and the new one takes: the eight names, and an alias to a line. Nothing else.
- In `readValue` a case for the line gives complexity 11 where the lint allows 10: tried, with its tests green.
- Figma: Brand Foundations and Color Specification were read before writing. The connection does not give the title of the file, so it was recognised by the IDs of its pages and frames, the same as in `.ai-docs/topics/design.md` (decided by the manager session, delegated by the user).

Not verified:

- Two resolutions of one document at the same time, as before.

## Way back

- Revert the commit, while no file of `tokens/` holds a line and nothing reads `StrokeStyle`.

## Independent critique

- Level: normal, because every door is two-way and the change reaches only the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 1 finding: 1 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 114,145 tokens, 2 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-24-implementation-stroke-style-reader/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, the doc written again | rerun: no file of `tokens/` has a `strokeStyle`; `space.md`, "none is in `tokens/` yet" | |

The runner-up it names, `readValue` split in two, is Choice 3 of the design; the doc says which work makes it.

### Rebuttal

- None: no finding was rejected.

## Sources

All read on 2026-12-24.

- The design, its draft `source/stroke.diff`, and ADRs 0017 and 0023.
- Design Tokens Community Group, format 2025.10: `composite-types.md`, "Stroke style" and its "Fallbacks", of `design-tokens/community-group` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`, as a raw file with `curl`. The official suite and the official schema, as the repository holds them.
- The signed tokens of the space: `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3/source/tokens/`.
- Go 1.27.5, golangci-lint 2.16.0, mise and Task, the pinned tools of the repository.
