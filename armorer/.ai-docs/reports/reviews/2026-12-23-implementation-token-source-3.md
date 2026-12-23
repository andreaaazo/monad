<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the token source, increment 3, 2026-12-23

- Skill: /implementa
- Commit: written on `ef248d1`, in the worktree `.claude/worktrees/official-schemas`; the default branch, read again at the end, is the same commit.
- Implements: `.ai-docs/reports/designs/2026-12-23-token-source.md`, the third pull request that finding 11 of its review, `.ai-docs/reports/reviews/2026-12-23-design-token-source.md`, "ready with fixes", takes out of the second.

## Agreed

- `test(armorer): validate the tokens with the official schemas`: the two schemas of DTCG 2025.10, their two tests, their licence, the pattern that keeps Biome out of them, and `.ai-docs/sources.md`.
- Level: full. Files of others enter a public repository, a one-way door that the user approved twice (ADR 0023); and the run makes a fix of a review at the full level.
- The command was started from `monados/`, whose `/implementa` was loaded. The path exists only in Armorer, so Armorer's rules hold: its report, its worktree, its docs. From the loaded skill come the two critics in this run, beside the mutation trial.

## Points

| Point | State | Files | Door |
| --- | --- | --- | --- |
| The two schemas, byte for byte as served | done | `tokens/testdata/dtcg-2025.10/format.json`, `resolver.json` | one-way, approved |
| The digest of each, and no other file in the folder | done | `tokens/schemas_test.go`, `TestOfficialSchemasAreTheOnesPublished` | two-way |
| Each file is held to the schema it names | done | the same, `TestOfficialSchemasTakeEachFile` | two-way |
| An unknown flag is refused in every object but one that holds a `$ref` | done | the same, `TestOfficialSchemasTakeAnUnknownFlagOnlyBesideAReference` | two-way |
| Nine faults refused and one edge taken (B1) | done, beyond the design | the same, `TestOfficialSchemasTakeTheEdgeAndRefuseEachFault` | two-way |
| Each file types its own colors (M1) | done, beyond the design | `tokens/tokens_test.go`, `TestEachFileTypesItsColors` | two-way |
| Their licence, the W3C 3-clause BSD | done | `../REUSE.toml` | two-way |
| Biome skips them | done | `../tools/checks/scripts/json/fmt`, `lint` | two-way |
| The docs | done | `.ai-docs/code/tokens.md`, `.ai-docs/overview.md`, `.ai-docs/sources.md`, `.ai-docs/topics/design.md`, the Map of `CLAUDE.md` and `AGENTS.md`, `../monados/claude_docs/topics/ci/checks.md` | two-way |
| The two answers of "To decide" | done | `.claude/skills/revisiona/checklist.md`; ADR 0035, `.ai-docs/code/scripts.md` | two-way |

199 lines added and 23 removed in the tests, and 3,842 lines of schemas that nobody here wrote. No token, value or description changes, so the changelog has no new line.

Where it differs from the design:

- **"One unknown member is refused"** became: one in every object of every file. The objects that hold a `$ref` take it, by the schemas themselves, and the test says so.
- **The table of faults** is new. The design trusts "the seeded faults" to guard an update of the validator, and one unknown member did not: see B1.
- `tokens/tokens_test.go` shares its walk and its reading of a file with the new tests: `objectsOf` and `readFile`, with no assertion dropped.

The proof of the tests:

- Before the schemas were in the folder, the first three tests were red: no such file.
- **Faults in the schemas, the data, the helpers and the conditions,** one at a time in a scratch copy: 35, of which 30 caught. The five that stay green: the document taken out of the list of either test, the assertion of either test switched off, and M5 below. The first four remove a check from the tests themselves, which no test sees.
- **The validator, one keyword off at a time,** in a copy of v0.4.4: 24 trials for the 21 keywords that reach our files, `items`, `oneOf` and `properties` each in two ways, all caught. Before the table, eight stayed green: `enum`, `not`, both forms of `items`, `minItems`, `maxItems`, `minProperties`, and `oneOf` that takes two matches.
- Two keywords are not held: `format`, which that validator never applies, and `additionalItems`, which only an easing curve uses.
- **The checks of the repository, before the wiring:** the JSON format check refused both schemas, and the licence check found neither licence nor holder. After it both pass. The lint of the JSON passes either way, so nothing holds its skip: it is kept equal to the one of the format on purpose.

## Mutation trial

A subagent, on its own copy. Each survivor was run again here.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | dark no longer types its colors | survived | caught, `TestEachFileTypesItsColors` |
| M2 | the shared walk stops at tokens | survived | caught, `TestOfficialSchemasTakeTheEdgeAndRefuseEachFault` |
| M3 | the unknown member is not taken back | caught | caught |
| M4 | a file names no schema | caught, by the new tests alone | caught |
| M5 | dark is laid over light | survived | survives: no color changes, and a role then left out of dark is caught by `TestTokensAreTheSignedOnes` |
| M6 | the unknown member loses its `$` | survived | the same fault to the schemas: both names are unknown to them |

R1, its one false promise, is B2.

## Surface

- None: no command, dependency, port, secret or permission. `github.com/google/jsonschema-go` was already in `go.mod`, for tests only.

## Rollout

- It takes effect at the merge, in the unit tests and in the job Checks. Nothing is deployed.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: the gate of CI red on `main` for a cause in these files.

## Checks

- The fast checks, on the final work: exit 0.
- The unit tests, `task test:unit`: exit 0, five packages.
- The title `test(armorer): validate the tokens with the official schemas`: accepted by `task lint:title`.
- Only CI shows: the root `task test:unit`, with every module in it, and the job Checks on a clean machine.

## Verified

- The bytes: SHA-256 `32e93b78…2915f` and `a5acd143…da977`, those of the design, downloaded again here and by both critics.
- The licence: `LICENSE.md` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`, which gives "Test Suites and Other Software" the W3C 3-clause BSD. That a schema is software is our reading.
- The origin: `schemas/scripts/bundle.ts` at the same commit writes the served files from `schemas/src/2025.10/`.
- The brand in Figma, read today: the color cards are those of `.ai-docs/topics/colour.md`.

Not verified:

- The changes made after the critics read the work (the table, the test of the types, the docs, ADR 0035): no critic read them. The trials above did run on them.
- That the served files come from that commit: the site names none.

Open:

- The ADR of To decide 2 was written as 0033. Two others were merged first, on the same day, so it is 0035. Other worktrees hold numbers of their own: each takes the next free one when it is merged.

## Way back

- Revert the commit: nothing reads the schemas but the tests. The files stay in the history of a public repository, which is why the door is one-way.

## Independent critique

- Level: full, see "Agreed".
- Critic: two at once, each with one half of the checklist. A: 0 blocking, 0 important, 2 minor. B: 0 blocking, 1 important, 3 minor. All 6 accepted.
- Trial: 6 faults, 4 survived: 2 now caught, 2 explained; 1 remark, accepted.
- Cost: A 110,760 tokens, 2.8 minutes; B 125,621, 3.0; the trial 129,767, 3.8.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-23-implementation-token-source-3/critique.md`.

### Verdicts

| # | Gravity | Verdict | Evidence | Lesson |
| --- | --- | --- | --- | --- |
| A1 | minor | Accepted, fixed with B1 | `enum` off: green, then red | `bar:` the line of To decide 1 |
| A2 | minor | Accepted, fixed | the three rows, read | `work:` |
| B1 | important | Accepted, fixed | each keyword run again here: green, then red. The table also catches the `oneOf` that B left as not proved | `bar:` the line of To decide 1 |
| B2, R1 | minor | Accepted, fixed: the test says "flag", and the doc names the three open maps | the pattern `^.+$` of `sets`, `modifiers` and `contexts` | `work:` |
| B3 | minor | Accepted, fixed in the doc | the message names no token | `work:` |
| B4 | minor | Accepted, by To decide 2 | the 14 files with a test, all with the directive | `work:` an ADR that the code never followed |
| M1 | | Accepted, fixed | run again: green, then red | `work:` |
| M2 | | Accepted, fixed | the same | `held:` `.claude/skills/revisiona/checklist.md`, "Tests" |
| M5 | | Accepted, left | run again, alone and with a role left out | `work:` |
| M6 | | Not a fault | both names are unknown to the schemas | |

### To decide

| # | Question | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| 1 | Add to "Tests" of the checklist: "A test that trusts a tool as its judge, as a validator whose updates merge by themselves, is run once with each rule it relies on switched off in a copy of that tool: a rule that can go with every test green gets a fault of its own."? | "Aggiungila". Written in `.claude/skills/revisiona/checklist.md`, and applied here. No case in `.ai-docs/evals/` yet: it holds none, nor the commit they start from |
| 2 | ADR 0022 asks for a doc comment on each test function the lint asks for, and every test file of Armorer silences that rule. Which one holds? | "Test esentati". ADR 0035 changes that line alone, and the code stays as it is |

### Rebuttal

- None: nothing was rejected.

## Sources

All read on 2026-12-23.

- The design, its review, ADRs 0022 and 0023, at `ef248d1`.
- The schemas, `https://www.designtokens.org/schemas/2025.10/format.json` and `resolver.json`.
- `design-tokens/community-group` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`: `LICENSE.md`, `schemas/README.md`, `schemas/scripts/bundle.ts`.
- `github.com/google/jsonschema-go` v0.4.4, `jsonschema/validate.go`, in the module cache.
- The Figma file *Personal Brand → Main*, Brand Foundations and Color Specification.
- Go 1.27.5, golangci-lint 2.16.0, and the other pinned tools of the repository, run in the worktree and in scratch copies.
