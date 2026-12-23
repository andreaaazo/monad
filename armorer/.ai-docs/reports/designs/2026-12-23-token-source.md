<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the token source, 2026-12-23

- Skill: /progetta
- Commit: `c306a34`
- Designs: increment 3 of `.ai-docs/reports/systems/2026-12-21-colour-engine.md`, called "the engine" here.
- Replaces: the second pull request of `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md` ("design -2"), and answers the findings its reviews left to this increment.

## Summary

- The signed colours enter `armorer/tokens/` as DTCG files: 13 primitives and the roles by hand, the 22 neutrals in a file that a command derives from the neutral rule and from the steps the roles name. A check in the fast checks keeps that file in line.
- The mechanism goes in the packages that exist (`internal/dtcg`, `internal/ramp`), the wiring in `armorer/cmd/generate/`, the tests of the decisions beside the data.
- Two pull requests: the mechanism, then the data. Level: full.

## Goals

A token is a named design value. A primitive holds a colour; a role (`color.text.primary`) says what a colour is for, and names a primitive by an alias. DTCG is the Design Tokens format, 2025.10. A resolver document lists the token files and the contexts that choose among them.

The problem: the reader and the generator exist, but no file of the system holds a colour. The signed values live only in a report.

| Goal | Met when |
| --- | --- |
| G1. `tokens/` gives the signed colours | 35 primitives and 30 roles equal a literal table, on each of the six combinations of theme and context |
| G2. The neutrals are derived, never copied (principle 9) | `task generate:check` fails when the file, the rule, an end or a named step changes alone |
| G3. Every file is valid DTCG 2025.10 | the official schemas and our reader accept each; each refuses an unknown member |
| G4. The defaults are `light` and `evidence` (ADR 0025) | a literal of the modifiers, and an empty input equal to that pair |
| G5. No name enters without its changelog line (ADR 0011) | a test finds each role in `CHANGELOG.md` |

The request, part by part:

| Part | Holds | What the design does |
| --- | --- | --- |
| "The decisions" | yes, but not byte for byte the signed files, as design -2 asked: the neutrals leave `primitive.tokens.json`, and ADR 0025 rewrites the description of `theme` | the signed values and roles, unchanged |
| "The generated set in the resolver document" | yes | second source of the set `primitive` |
| "The data tests" | yes | Tests, below |
| "The changelog" | yes | Choice 6 |
| One pull request | no: the mechanism is green and reverted alone | two |
| Descriptions cleaned in increment 5 | no: ADR 0024, in force, says "No hand-written description carries a measure", and all 8 chromatic ones carry one | cleaned here (the user decided, "To decide") |

Asked of the user: one question, in "To decide".

## Non-goals

- **Contrast and constraints as checks:** increment 4. Until then no check computes contrast from the tokens. The table of pins holds the values that the signed report measured with 0 failing pairs of 261.
- **Provenance, resolved views, CSS, Figma:** increments 5 and later.
- **A published package, a version number:** ADRs 0011 and 0012 say when.
- **A second generated ramp:** the command writes one file. ADR 0024 names what would ask for another.

## Choices

Drivers, in order of weight: 1. exact to the signed form; 2. one source for each fact (principle 9); 3. a failure caught early, and saying what to do (principles 11 and 14); 4. essential (principle 10).

Every trial ran in a scratch clone on 2026-12-23, with Go 1.27.5 and the tools the repository pins. There the root `task check` and the unit tests of Armorer pass.

### 1. What the generator reads

It needs the two ends and every step a role names, and must not read the file it replaces.

| Option | One source | Fails early | Essential |
| --- | --- | --- | --- |
| Status quo: `dtcg.Load` | yes | no: it opens the generated file, so it stops when that is absent and reads its own output (`internal/dtcg/open.go`) | nothing new |
| The resolver document, less the file being written: `dtcg.Declared(dir, document, except)` (chosen) | yes: a new context is read at once | yes: refuses when the document does not name the file | one function |
| `Files` and `Read` exported apart (`Plan`) | yes | the caller must check that the document names the file | two functions, the folder opened once per file |
| A list of files in the rule | no: a forgotten context loses its steps | no | one member |
| Every `*.tokens.json` on disk | yes | no | discovery by folder, against principle 6 |

- **Why it wins:** the document is already the list of the files, and one call opens the folder once through `os.Root`.
- **The runner-up,** `Files` and `Read`, would win when a second reader needs one file alone, as provenance may.
- **Risk:** the generator reads its own output. Proof: a test gives the same bytes with that file present, broken and absent. Removing the exclusion fails it.
- **Confirmation:** that test.

### 2. Where the steps are derived

| Option | One source | Fails early | Essential |
| --- | --- | --- | --- |
| Status quo: the caller of `ramp` does it | yes | in the command only | no package holds the refusals |
| `ramp.Generate(rule, tokens)`, tokens in and tokens out (chosen) | yes | yes, by name | one function in the package that owns the rule |
| A package `internal/generation` that also reads the files (`Plan`) | yes | yes | one more package with one caller |
| All in `cmd/generate` | yes | yes | mixes the mechanism with the names of our files (principle 12) |

- **It refuses,** each by name: an end that is not exactly one token with a colour of its own; a step whose name is not a plain integer (`033`, `mid`, `33.hover`); no step at all, which is a mistyped group.
- **Why an alias as an end is refused:** read alone it has colour 0, 0, 0, so the ramp would be wrong in silence.
- **`internal/ramp` no longer takes "colors and steps, never paths":** `New` and `At` still do; `Generate` reads the paths that the rule already holds.
- **The runner-up** would win when a second rule shares the collecting of the steps.
- **`cmd/generate` only wires,** and is tested without a process: its `run` takes the arguments and the output.
- **Confirmation:** a test for each refusal.

### 3. The rule names its group

- **Drivers:** 2, then 3.

| Option | One source | Fails early |
| --- | --- | --- |
| Status quo: the rule says nothing | — | the generator cannot know which aliases are its steps |
| `"group": "primitive.neutral"`, required, with the pattern of `from` (chosen) | yes | the schema and `ramp.Read` refuse it absent |
| A constant in the code | yes | names a token of ours in the mechanism (principle 12) |
| From the name of the rule file | yes | implicit (principle 6) |

- **Risk:** a wrong group finds no step. Proof: tried, it stops with "no token names a step".
- **Confirmation:** the faults of the schema: absent, a number, in braces, a role, the whole tier, a final dot.

### 4. How the file is written, and kept in line

| Option | In line | Says what to do | Essential |
| --- | --- | --- | --- |
| Status quo: none | — | — | principle 14 asks for a task and a check |
| `cmd/generate` prints; `scripts/generate [--check]` writes or shows the difference (chosen) | yes, in the fast checks | a diff, then "run task generate in armorer/" | the shape of `../monados/scripts/docs` and `../tools/maps/scripts/docs` |
| The command writes and compares | yes | no diff | a flag, and writing to test |
| A Go test alone | in the unit tests only | the test's message | no script, but principle 14 names "the fast checks" |
| `go generate` | no check | hides the command | — |

- **A failed run never touches the file:** the script derives into a temporary folder first.
- **The runner-up,** the Go test, saves about 190 lines of script. It would win if principle 14 took a test for a check task.
- **The bytes:** `dtcg.Write` builds the file, puts it in the canonical form of RFC 8785 (`jsontext.Value.Canonicalize`) with an indent, and reads it back with our own reader.
  - `json.Marshal` with `Deterministic` alone is rejected: its doc excludes "different source or toolchain version" (`go doc encoding/json/v2.Deterministic`), so an update of Go could change the bytes.
  - Reading it back closes an open point of `internal/ramp`: a hue that rounds to 360 is refused.
- **Biome skips the file.** It would be a second owner (`../monados/claude_docs/topics/ci/checks.md`). The runner-up, leaving it under Biome, passes today and breaks when Biome changes its style.
- **Licence:** `../REUSE.toml`, as `../CONTRIBUTING.md` asks of a generated file.
- **Risk:** two branches name new steps and conflict in the file. Mitigation: the message says to run the task, which rewrites it whole.
- **Cost:** 0.15 s with a warm cache; 2.9 s with empty caches and no network, on the user's machine. It downloads no module. In CI: not measured.
- **Confirmation:** tried with one changed digit and with the file absent: exit 1 with the diff; the task then writes it, and the check passes.

### 5. How the files are validated

ADR 0023 decided that the official schemas validate the files in a test. What stays open is where the schemas come from.

| Option | Exact | Fails early | Essential |
| --- | --- | --- | --- |
| Status quo: our reader alone | leaves out ADR 0023 | — | nothing |
| The two published files, copied byte for byte (chosen) | the ones each `$schema` names | in the unit tests, with no network | 127,248 bytes |
| Built from `schemas/` of `design-tokens/community-group` at our pinned commit | the source of the published ones; whether the bytes are equal was not tried | the same | Node, tsx and the packages of its `package.json` |
| Downloaded by the test | what is served that day | breaks with the network (principle 5) | nothing in the repository |

- **Where:** `tokens/testdata/dtcg-2025.10/`, named as the folder of the test suite, so one pattern keeps Biome out of both.
- **Both checks stay:** the schemas accept an alias to nothing, which the reader refuses; the reader is our own reading of the format, which the schemas check.
- **A test holds their SHA-256;** the docs name the test and copy no hash (finding 26).
- **Licence:** the W3C 3-clause BSD, as "test suites and other software" (`LICENSE.md` at the pinned commit). That a schema is software is inferred.
- **Risk:** a lax update of the validator. Proof: an unknown member is refused in each file.
- **Confirmation:** the test of the files and the test of the hashes.

### 6. The changelog

| Option | Holds ADR 0011 | Essential |
| --- | --- | --- |
| Status quo: none | no | — |
| `CHANGELOG.md` by hand, with each role by name, and a test that finds them (chosen) | a role added or renamed without its line fails | one test |
| The same, for the 35 primitives too (`Plan`) | more, but no product reads a primitive (its group says so) | 35 names more |
| By hand, no test | the first review's finding 1 comes back at the first rename | nothing |

- **Edition: Keep a Changelog 1.1.0.** 2.0.0 is written and dated 2026-06-07, but the site still serves 1.1.0 as the default and calls 2.0.0 a preview (its home page and `config.rb`, read on 2026-12-23). The format is the same in both, so the change will be one link.
- **Risk:** a removed role, or a changed value or meaning, passes with no line. No test can tell; the checklist of `/revisiona` asks for it.
- **Confirmation:** the test.

### 7. The descriptions

- **By hand:** the five brand ones lose their last, derived sentence ("Aliased only by…"), and Signal Violet its "(Figma, Color Specification)", which is provenance. The roles stay as signed: their Lc and px are requirements, not measures.
- **The chromatic group** gains "Muted hues for states and structure, each quieter than Signal Violet.", and its steps:

| Step | Description |
| --- | --- |
| `27.42` | Red, deep enough to fill under light text. |
| `27.47` | Red ink for a light surface. |
| `27.84` | Red for a dark surface: ink, or a fill under dark text. |
| `80.45` | Amber ink for a light surface. |
| `80.84` | Amber ink for a dark surface. |
| `150.45` | Green ink for a light surface. |
| `150.84` | Green ink for a dark surface. |
| `274.72` | The hue of Flux Blue, for lines on a dark surface. |

- **`theme`,** for ADR 0025: "The appearance: the choice of the reader, then the preference of the system, then light, a technical fallback only."
- **Generated:** the file says "Generated by task generate from rules/neutral.json and the steps that the roles name: never edited by hand."; a step, "Step 16 of primitive.neutral, between primitive.brand.void and primitive.brand.paper."
- The options are in "To decide". **Rejected:** as signed until increment 5, against ADR 0024 for two increments; naming the roles that use each step (`Plan`), false as soon as a role moves.
- **Risk:** a measure comes back. Proof: a test refuses a digit or a `%` in the description of a primitive written by hand.
- **Confirmation:** that test. The wording itself is held by none.

### 8. Two pull requests

| Option | Reverted alone | Essential |
| --- | --- | --- |
| The mechanism, then the data (chosen) | yes, in reverse order | the mechanism has no caller for one pull request, as the reader and the ramp had none |
| One | the packages, the data, the schemas and the wiring together | one review |
| The data first, neutrals copied by hand | yes | 22 values copied, against G2 |

- **Tried:** the first alone passes Armorer's checks and unit tests, with 502 lines added.
- The second adds about 5,500: 4,093 are the schemas and the generated file.
- **Confirmation:** the CI of each.

## Conflicts

- **One source against a test that can fail:** the table repeats values that the files hold (principle 9). The test wins: an assertion compares with a literal, never with what it checks.
- **Essential against a visible difference:** the script costs more lines than a Go test. Principle 14 wins.

## Pre-mortem

1. **A role takes a new step, and nobody regenerates.** `generate:check` shows the difference and the command to run; the tests name the step that is missing. Tried.
2. **An update of Go or Biome changes the bytes, and Renovate stops.** Changed: RFC 8785 fixes the form, and Biome skips the file.
3. **Someone edits a pin and its row in the table together, with no decision.** No test can tell. The doc of `tokens/` will say that the table is signed, and that a change goes through `/sistema-progetta`.

## Doors and blast radius

| Choice | Door | Blast radius |
| --- | --- | --- |
| 5, the two schemas in a public repository | one-way: a push cannot be taken back | the repository; no deployment |
| All the others | two-way: 0.x, and no product reads a token (ADR 0011) | the root `task check` of every pull request, through `generate:check`, the two JSON scripts and `../REUSE.toml` |

The one-way door, approved by the user twice (ADR 0023):

- **Migration plan:** copy the two files, compare their SHA-256 with the test, run the licence check, then push.
- **Backup:** none needed: nothing is lost.
- **Test before the push:** the hashes, and the licence check of the root `task check`. Both pass in the trial.

What tells the owner: the job Checks or Test of CI, red on the pull request.

## Surface

| System | Entry | Need | Threat | Test |
| --- | --- | --- | --- | --- |
| the developer's machine and CI | `cmd/generate`, run by `go run` | G2 | it reads outside `tokens/` | `os.Root` refuses a token file that is a link out of the folder, already tested; the rule has a fixed name; the command only prints |
| the public repository | two files of the W3C group | G3 | altered bytes | the SHA-256 test |

No dependency, permission, port or key. The validator is there since increment 2; Renovate merges its updates by itself after 7 days and the required checks (finding 18), and the seeded faults are what guards a change of behaviour.

## Data and code

One deployment, none yet. Data: the token files, the resolver document, the rule. Code: how a file is read, derived and written. The names of our files stand only in `cmd/generate` and in its script.

## Tests

All run on the user's machine and in CI. No long test.

| Test | Level | Confirms |
| --- | --- | --- |
| The generated file equals what the rule gives | static, `task generate:check` in `task check` | Choice 4 |
| Exact map of the 35 primitives and the 30 roles, alias and colour, on the six combinations; nothing more, nothing less; each described and inside sRGB | unit | G1; findings 3 and "six points" 4 |
| The rule, with the ends and steps read from the files, gives the 22 signed neutrals | unit | G1, G2 |
| The modifiers, their order, contexts and defaults as a literal; empty input = `light` with `evidence` | unit | G4 |
| A chromatic name is the rounded hue, then a step whose hundredth is L exactly (findings 10 and 12) | unit | ADR 0009 |
| The grammar as a closed expression, `.$root` removed (finding 11). Refused: `color.state.error.pressed.hover`, `color.surface.raised.selected`, `color.data.series.one`, `color.hue.violet` | unit | ADRs 0009, 0013 |
| Each file valid under the official schema its `$schema` names, and refused with one unknown member; each token file on disk is in the list | unit | Choice 5 |
| The SHA-256 of the two schemas | unit | Choice 5 |
| No digit or `%` in the description of a primitive written by hand | unit | Choice 7 |
| Each role in the changelog | unit | Choice 6 |
| `Declared`: each file as it is, a path twice when two files declare it, the exception never opened, and refused when not named | unit | Choice 1 |
| `Write`: a literal file; a hue of 360 refused | unit | Choice 4 |
| `Generate`: each step once, sorted; each refusal, just past its edge | unit | Choice 2 |
| The rule and its schema, with `group` | unit | Choice 3 |
| `cmd/generate`: the same output with its file present, broken and absent; wrong arguments; no rule; an output that cannot be written | unit | Choices 1 and 4 |

- **Trial:** 41 changes, each alone in a copy, against the tests and the check. 38 are caught.
- **No test holds** the three others, all of them words: the description of a primitive, that of the chromatic group, that of `theme`. A review reads them.
- **`evidence` as the default** is held by the literal alone: it resolves as `product` does today.
- **Dropped from design -2:** its separate test of who may use a brand colour. The exact map already says it for all 30 roles.

The findings left to this increment:

| # | Answer |
| --- | --- |
| 1 | Choice 6 |
| 3, 10, 11, 12; "six points" 4 | the tests above |
| 16 | done in increment 2: the `depguard` rule covers `cmd/` too |
| 17 | Choice 4, "Cost" |
| 18 | "Surface" |
| 19 | Choice 5: built at the same commit is weighed there |
| 21 | ADR 0023 has the triggers |
| 23 | a Go test, as ADR 0023 decided; the reader and the schemas are two witnesses |
| 25 | the plan, `README.md` |
| 26 | Choice 5 |

## Plan

1. **The mechanism,** `feat(armorer): derive the steps of a ramp as design tokens`.
   - `internal/dtcg/`: `Declared` in `dtcg.go` and `open.go`; `Write` in `write.go`; their tests.
   - `internal/ramp/`: `Group` in `rule.go`; `Generate` in `generate.go`; their tests.
   - `tokens/rules/neutral.json` and its schema: `group`; its faults and its description in `tokens/neutral_test.go`.
   - Docs: `.ai-docs/code/internal/dtcg.md`, `.ai-docs/code/internal/ramp.md`, `.ai-docs/code/tokens.md`.
2. **The data,** `feat(armorer): add the colour tokens`.
   - `tokens/`, each file with its `.license` but the generated one: `armorer.resolver.json`, with `generated/neutral.tokens.json` as second source of `primitive`; `primitive.tokens.json`, with no neutral; `theme/light.tokens.json`, `theme/dark.tokens.json` and `context/brand.tokens.json`, as signed.
   - `cmd/generate/`, `scripts/generate`, `Taskfile.yml` (`generate`, `generate:check`, the second in `check`), `tokens/generated/neutral.tokens.json`.
   - `tokens/testdata/dtcg-2025.10/`; `tokens/tokens_test.go`; in `tokens/neutral_test.go` the 22 literals move to the one map, and the ends come from the files.
   - `CHANGELOG.md`.
   - `README.md`: the introduction no longer says that Armorer only documents the foundations; one line under "Foundations" on `tokens/`; item 3 of "What comes next" keeps contrast and state coverage.
   - `../REUSE.toml`: the generated folder and the schemas. `../tools/checks/scripts/json/fmt` and `lint`: both skipped.
   - `../CONTRIBUTING.md`, "When a Check Fails", row Checks: `task generate` in `armorer/`.
   - Docs: `.ai-docs/code/tokens.md`, `.ai-docs/code/scripts.md`, a new `.ai-docs/code/cmd.md`; `.ai-docs/code/internal/ramp.md` (its two open points close); `.ai-docs/overview.md` ("generated file", "builds nothing yet"); `.ai-docs/sources.md` (the schemas); `.ai-docs/topics/design.md` ("System", and the open point); the skip list in `../monados/claude_docs/topics/ci/checks.md`; "What Armorer is" and the Map in `CLAUDE.md` and `AGENTS.md`.

No new ADR: 0023, 0024 and 0025 hold the decisions. If a second change needs the first undone, revert 2 before 1.

## Rollout

- **How it takes effect:** at the merge, in the checks. No release, no version, no reader: nothing old and new coexist.
- **After each merge:** the gate of CI on `main`. After the second, `task --dir armorer generate:check` and `task --dir armorer test:unit`; both only read.
- **Signal to go back:** the gate red on `main` for a cause in these files. Revert the pull request.

## To decide

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| How do the descriptions of the 13 primitives written by hand enter? a) clean now, with the words of Choice 7; b) clean now, the chromatic ones naming the roles they serve; c) as signed, cleaned in increment 5 | a: ADR 0024 is in force, and a primitive that names its roles becomes false when a role moves | a, on 2026-12-23 |

The one-way door of Choice 5 was approved on 2026-12-21, twice (ADR 0023), and is not asked again.

## Independent design

`Plan` designed the same change with no file written, so none of its Go was run. It agrees on the resolver document as the list, `group` in the rule, a command that prints with a script that compares, the second source of `primitive`, both validations, clean descriptions now, no new ADR, and two pull requests.

| Where it differs | Outcome |
| --- | --- |
| Bytes that do not depend on the version of Go | adopted: verified in `go doc`. It writes token by token; `Canonicalize` gives the same guarantee in one call |
| The generated file out of Biome | adopted |
| An end declared by exactly one file | adopted: a theme may override a primitive, and the first found would win in silence |
| No file on disk that the document does not name; every token inside sRGB; no digit in a description | adopted |
| Each path in the changelog | adopted for the roles only: Choice 6 |
| Keep a Changelog 2.0.0 | not adopted: still a preview |
| A package `internal/generation`, because a command cannot be tested without a process | not adopted: `run` takes its arguments and its output, and the trial tests it |
| `Files`, `Read` and `Encode` | not adopted: Choice 1 |
| The command in the second pull request, the packages in the first | the same |
| Descriptions that name the roles | not adopted: the user's answer |

## Independent critique

- Level: full, because the change adds a published token interface and holds a one-way door.
- No critic ran: at this level the two critics of `/revisiona` read the design.
- Plan: 7 options the author did not have; 6 adopted, 1 in part. Cost: 284,756 tokens, 9.2 minutes.

## Sources

All read on 2026-12-23.

- **The repository** at `c306a34`: `internal/dtcg`, `internal/ramp`, `internal/oklch`, `tokens/`, the root `Taskfile.yml`, `REUSE.toml`, `CONTRIBUTING.md`, `.github/workflows/ci.yml`, `tools/checks/scripts/json/`, `monados/scripts/docs`, `tools/maps/scripts/docs`.
- **The signed files:** `.ai-docs/reports/systems/2026-12-21-colour-foundations/source/tokens/`; the role table of `.ai-docs/reports/systems/2026-12-20-colour-foundations-3.md`.
- **Figma,** Personal Brand → Main: Color Specification, Visual Alignment, Strategic Foundations. The five colour cards equal `.ai-docs/topics/colour.md`.
- **DTCG 2025.10:** `format.json` and `resolver.json` as served under `https://www.designtokens.org/schemas/2025.10/`; `schemas/` and `LICENSE.md` of `design-tokens/community-group` at `882ebd6716ab`, still its latest commit.
- **Go 1.27.5,** `go doc`: `encoding/json/v2.Deterministic`, `encoding/json/jsontext` (`Float`, `WithIndent`, `Value.Canonicalize`); `go help run`.
- **`github.com/google/jsonschema-go`** v0.4.4, the latest.
- **Keep a Changelog:** the home page, 1.1.0, 2.0.0, and `config.rb` of `olivierlacan/keep-a-changelog`.

Not verified:

- The time that `generate:check` adds in CI, and the bytes on a machine that is not amd64.
- That a schema counts as "other software" for the licence: inferred.
- The changes to `README.md`, `../CONTRIBUTING.md` and the docs, which the trial left out.
- The Figma frames Visual Exploration, Typography and UI Kit: not opened, since the change does not touch them.
