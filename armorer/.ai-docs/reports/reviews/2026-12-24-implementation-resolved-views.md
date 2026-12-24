<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the resolved views, 2026-12-24

- Skill: /implementa
- Commit: written on `213b7f1`, in the worktree `.claude/worktrees/token-views`.
- Answers: `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`, "ready with fixes", finding 8.

## Agreed

- Increment 2 of `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md`, the JSON, with finding 8 of its review: the list of the faults that prove the schema. Increment 1, the CSS, is on `main` (#243).
- Level: full. It adds a published token interface, and a run that fixes the findings of a review has at least its level (`.ai-docs/critique.md`).

## Points

Every point is a two-way door: the version is 0.x, and no product reads the file.

| # | State | What changed | Proof |
| --- | --- | --- | --- |
| 1. The schema, first | done | `tokens/armorer.views.schema.json` and its licence: the proposal of the design, with a description for each component and for the names | it takes the file and five edges. Each of its constraints taken away alone: a test fails |
| 2. Finding 8 | done | `tokens/views_test.go`: the 31 faults of the review and 17 more, each one change of the real file | 48 of 48 refused |
| 3. The HEX | done, in another form | `internal/oklch/oklch.go`: `RGB.Hex()` | the cards, black and white; leading zeros, order and capitals changed alone: caught |
| 4. The writer | done | `internal/views/`: `File{Schema, Description, Levels}`, `Write`, `ErrGamut`, `ErrInput` | a literal file with invented names, in two orders; five refusals with their whole message |
| 5. The wiring | done | `cmd/generate/`, `scripts/generate`, `Taskfile.yml`: a third name; the reading of the roles is one function for both outputs | the tests of the command; a digit and an indent changed by hand: `generate:check` stops |
| 6. The file | done | `tokens/generated/armorer.views.json`, 1,642 lines, 36 kB | 180 values against literals, OKLCH and HEX, and no role more or less |
| 7. The words | done | `README.md`, "Colours outside a web page"; `CHANGELOG.md` | the defaults and the example are held by tests, below |

Docs: a new `.ai-docs/code/internal/views.md`; those of `tokens/`, `cmd/`, `scripts/` and `internal/oklch/`; `.ai-docs/overview.md`, `.ai-docs/topics/design.md`, `CLAUDE.md` and `AGENTS.md`. No new decision, so no new ADR: 0038 holds this one.

Where it differs from the design:

- **No `internal/oklch/hex.go`.** The design gave `Hex(dtcg.Color) (string, error)`, with `ErrGamut`. The work on the contrast has since added `ToRGB(color) (RGB, bool)`, which refuses a colour outside sRGB and leaves its name to the caller. So `Hex` is a method of `RGB`, and `ErrGamut` is in `internal/views`, which knows the role and the view.
- **The changelog also takes the shape of the files.** Its first lines spoke of tokens and CSS rules alone, and the design counts on a line there when the shape changes.

The proof of the tests:

- Without the code, each new test failed: the packages did not compile, then the file was missing.
- 177 faults, each alone in a scratch copy: in the code, in the script, in the JSON, in the schema, with near values. Those in the code were tried twice, the second time with the file generated again and the literal tests of the packages left out. 168 were caught. The other nine:
  - seven only in that second run: the literal tests hold them;
  - the message of an error of `Canonicalize`, which nothing can cause today;
  - a lightness up to 1.00005, since the test tries 1.0001.
- The 14 keywords that the schema uses, each switched off alone in a copy of the validator: a test fails for each.

## Mutation trial

A subagent, on its own copy: 17 rows of faults, then nine weakened tests. No fault that changed a colour, a role or a view passed. Each survivor was run again here, with the file generated again.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | the schema says "then dark", or "The context is product" | survived | caught |
| M2 | the words of the lightness and of the chroma swapped in the schema | survived | caught |
| M3 | the address of the schema wrong in the command and in the schema | survived | caught |
| M4 | a channel rounded to four or five decimals, then to a byte | survived | caught, by two greys |
| M5 | `README.md` names another default context, or looks up a role that is not there | survived | caught |
| T2 | `views()`, the list that the tests read, loses dark Brand | survived | caught |
| T1 | the test of the values no longer looks for a role more | survived | no test: it takes a check out of the test itself |
| T3 | the test of the generated files leaves out the views | survived | the fast checks see it: an indent changed by hand stops `generate:check` |
| T4 | `refuses` returns before its table | survived | no test: as T1 |

The five other weakenings: two are caught, and three are of the kind of T1.

It worked out the 180 HEX again from their components, with a conversion of its own: none differs.

## Surface

- None: no dependency, port, secret, permission or step of CI.

## Rollout

- It takes effect at the merge, in the checks. Nothing is deployed, and no product reads the file.
- After the merge: `task --dir armorer generate:check` and `task --dir armorer test:unit`. Both only read.
- Signal to go back: the gate of CI red on `main` for these files.

## Checks

- The fast checks: exit 0. A first run failed on the form of the new tests, and was mended.
- The unit tests, `task test:unit`: exit 0, nine packages, about a second.
- The title `feat(armorer): write the resolved views of the colour roles`: accepted by `task lint:title`.
- Only CI shows: the same checks on its runner, and the verify of the whole repository.

## Verified

- The Figma file, read again: the five colour cards equal `.ai-docs/topics/colour.md`.
- The 35 HEX, from two sources apart from our code: the signed matrix, with the cards for the two colours it lacks, and the pixels of a canvas in the pinned browser. 35 of 35 equal.
- `hex` in the Color module of DTCG 2025.10; what `QColor::fromString` takes in Qt 6.12.1; `Canonicalize` in Go 1.27.5; the keywords in the validator.

Not verified:

- No program outside the tests has read the file: none exists. Qt was read, not run.
- Whether an editor opens the schema by its address: the test only follows the path.

## Way back

- Revert the commit. Nothing reads the file, and the style sheet does not depend on it.

## Independent critique

- Level: full, because it adds a published token interface, and answers a review at the full level.
- Critic: none in this run. `/revisiona` follows, with its two critics.
- Trials: one mutation trial, 17 rows of faults and nine weakened tests. Of its nine holes in the table, 6 accepted and mended, 3 rejected. Cost: 152,070 tokens; 2 minutes after it was resumed, and the part before was not measured.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-24-implementation-resolved-views/critique.md`. There M5 has no number: it is under "Anything else".

### Verdicts

The reply gives no gravity; the one here is the author's.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1, M5 | Accepted, important, fixed: a reader that follows wrong words takes a whole wrong view | run again: caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": which test fails when the change is reverted. The class came back; the next rung, a test, is here |
| M2, M3, T2 | Accepted, minor, fixed | the same | `work:` |
| M4 | Accepted, minor, fixed; the doc of `internal/oklch` said that the signed neutral saw it, and it sees three decimals alone | the two greys worked out by hand: 19.50009 and 21.507 | `work:` |
| T1, T4 | Rejected, minor | each takes a check out of the test itself: the review reads it | — |
| T3 | Rejected, minor | `scripts/generate --check` stops, with exit 1 | — |

### To decide

- None, and no proposal.

### Rebuttal

- None: nothing of gravity blocking or important was rejected.

## Sources

All read on 2026-12-24.

- The design and its review, ADRs 0038 and 0039, and the lines of ADR 0024 on the provenance, at `213b7f1`; the Figma file *Personal Brand → Main*, its Brand Foundations and its colour cards.
- Design Tokens Community Group, Color module 2025.10, at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`: `technical-reports/color/color-type.md`.
- Qt at the tag 6.12.1: `qtbase/src/gui/painting/qcolor.cpp`.
- `github.com/google/jsonschema-go` v0.4.4: `jsonschema/validate.go`.
- Go 1.27.5, Chrome headless shell 159.0.8154.112, golangci-lint, Biome and the other pinned tools of the repository, run in the worktree and in scratch copies.
