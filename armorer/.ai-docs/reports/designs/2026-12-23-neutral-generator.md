<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the neutral generator, 2026-12-23

- Skill: /progetta
- Commit: `10edb65`
- Designs: increment 2 of `.ai-docs/reports/systems/2026-12-21-colour-engine.md`, called "the engine" here.
- Changes: the validator that `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md` ("design -2") planned for increment 3 (Choice 6).

## Summary

- Two small Go packages in `armorer/internal/`: `oklch` tells whether sRGB can show a color; `ramp` gives the color of each step of a ramp between two colors, by a rule. The neutral rule is data, `armorer/tokens/rules/neutral.json`, with its JSON Schema.
- Tested against the 22 signed neutrals, written as literals. No file is generated yet: which steps to write is said by the roles, which enter in increment 3.
- One pull request. Every door is two-way. Level: normal.

## Goals

OKLCH describes a color by lightness (L), chroma (C, how vivid) and hue (H, in degrees). The gamut is the set of colors a screen space, here sRGB, can show. An anchor is one of the two brand colors the neutrals run between: Void (dark) and Paper (light).

The problem: the 22 neutrals come from a signed rule, but the rule exists only in a prototype of a report. Until code computes it, each neutral is a number copied by hand (ADR 0024).

| Goal | Met when |
| --- | --- |
| G1. The rule gives the signed neutrals exactly | the 22 steps equal a literal table, component by component |
| G2. The rule is data, and a wrong rule is refused | the file is valid under its schema; each seeded fault is refused |
| G3. A color outside sRGB fails, never clipped (ADR 0018) | the check changes its answer between two colors just inside and just past 1e-9; a step outside fails by name |
| G4. The same result on every machine (principle 5) | one unrounded value equals its literal, which the plain expression misses: Choice 3 |

The request, part by part:

| Part | Holds | What the design does |
| --- | --- | --- |
| Color maths, gamut, the generator, the rule and its schema; rows 1, 2 and 4 of the tests | yes | built here |
| `tokens/generated/neutral.tokens.json`, its generate and check tasks; row 3 (generated files in line) | not here: the generator writes the steps the roles reference, and the roles enter in increment 3 (`.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md`, "For the next increments") | moved to increment 3, with the roles |
| `"hue": "linear"` in the engine's excerpt | no: a setting with one possible value sets nothing (principle 10); the excerpt leaves its names to this design | left out; the schema's description says hue runs straight |
| References in braces, `{primitive.brand.void}` | no: the signed `contrast.json`, the other file of ours that names tokens, writes plain paths | plain paths |

No question was asked before the options: the docs settle the border, and the engine leaves the names here. The one asked after the critique is in "To decide".

## Non-goals

- **The generated file, the command that writes it, its tasks and its check; the resolver document; the changelog:** increment 3. Nothing a product reads changes here.
- **Collecting the steps from the roles, and reading the anchors from their file:** increment 3 (Choice 1).
- **Encoding to HEX, APCA:** increment 4, the first to need them. The largest chroma of a step: increment 5.
- **Any other ramp:** ADR 0024 defers it, with its trigger. `ramp` names no token because that is the rule of `internal/`, not to serve a second one.

## Choices

Drivers, in order of weight: 1. exact to the signed form; 2. the same on every machine; 3. essential (principle 10); 4. a failure caught at the lowest level (principle 4).

All trials ran in a scratch copy, with Go 1.27.5 and the shared lint, on 2026-12-23.

### 1. Where the anchors come from until increment 3

| Option | Exact | Essential | Lowest level |
| --- | --- | --- | --- |
| Status quo: the prototype in the report | yes | nothing built | outside the repository |
| The generator takes the two colors from its caller; here the caller is the test, with the literals of the Figma cards (chosen) | yes | nothing to undo later | unit |
| This increment and the next as one pull request | yes | the first real caller at once, but the generator, the official schemas, the roles, the changelog and the generated file to read and revert together | unit |
| `primitive.tokens.json` enters now, with the anchors | yes | brings the official schemas, the changelog and descriptions that ADR 0024 wants free of measures: most of increment 3 | unit |
| The anchors as numbers in the rule file | yes | a second copy of two immutable values (principle 9) | unit |

- **Why it wins:** a function of the rule and two colors is what the engine signed (Choice F), and increment 3 only changes who calls it.
- **The runner-up** is one pull request with increment 3 (the critic's): until then only tests call the packages, and the rule's two paths name tokens that do not exist yet. It loses on size: a small pure function is easier to review and revert alone. It would win if increment 3 needed another shape of it; until then the test asserts the two paths as literals.
- **Risk:** the literals drift from Figma. The five cards were read on 2026-12-23 and equal `.ai-docs/topics/colour.md`; the cards call them immutable.
- **Confirmation:** the test of the 22 values.

### 2. The packages

| Option | Essential | Consistent with ADR 0023 |
| --- | --- | --- |
| `internal/oklch` and `internal/ramp` (chosen) | two packages, about 220 lines in the trial | yes: mechanism, naming no token |
| One package | one, but increment 4 (APCA) needs the conversion and not the ramp | yes |
| Inside `internal/dtcg` | none | no: that package reads a format |

- **Surface:** `oklch.InSRGB(color)`; `ramp.Read(content)` decodes a rule; `ramp.New(rule, from, to)` refuses a rule that makes no sense between those two colors; `(*Ramp).At(step)` gives one color. They reuse `dtcg.Color`; `dtcg` imports neither.
- **What `ramp` refuses:**
  - an unknown or repeated member;
  - a path that is absent, `null` or empty; for every other member of the rule, the zero that an absent or `null` one becomes is refused below. `$schema` alone is left to the schema: it serves editors;
  - decimals outside 1 to 9;
  - a peak not strictly between the two ends, which also refuses swapped ends, or not more vivid than both;
  - a step not between the two ends (today 11 to 99 pass), or outside sRGB.
- **Confirmation:** the import rule of Choice 6, and review.

### 3. Arithmetic

Go may join a product and a sum in one operation (fused multiply-add, FMA), which rounds once and can change the last digit; an explicit `float64(…)` around the product forbids it (Go specification, "Floating-point operators"). Reproduced: the interpolation compiles to one FMA on arm64 and on amd64 v3, to none on amd64 v1, where CI runs.

| Option | Exact | Same everywhere | Essential | Lowest level |
| --- | --- | --- | --- | --- |
| `math.FMA` for the one product and sum (chosen) | 22 of 22; equal to exact arithmetic on all 89 steps from 11 to 99 | yes: "computed with only one rounding" (`go doc math.FMA`) | one call of the standard library | unit: on amd64 v1 the plain expression gives another last digit at step 51, and the test fails |
| `float64(…)` around the product | the same | yes, by the specification | one word | none: on amd64 v1 its loss changes nothing, and `mise.toml` empties `GOAMD64`, so the project's tasks never run v3. Its reason could not stand beside it either (ADR 0022) |
| The plain expression, trusting the rounding to hide it | the same today: the nearest tie is 5.9e-07 away in chroma (step 30) and 6.7e-05 in hue (step 95) | only for today's numbers | nothing | none |
| `math/big.Rat`, exact fractions | 22 of 22, and every tie as on paper | yes, by construction | each number turned to text and back, and method calls for each operator | unit |

- **Why it wins:** the code says what it computes, on every machine, and a test holds it.
- **The runner-up,** `big.Rat`, is the only one exact on a tie. On 1,480 ties made on purpose, `math.FMA` rounds 1,162 as on paper and the plain expression 1,257. The signed rule has none, and its values are literals in a test. It would win if a rule met a tie.
- **Risk:** someone writes the plain expression back. Proof: the test above, run with that fault.
- `oklch` needs none of this: only a yes or no leaves it, and FMA moves a channel by about 1e-16 against a tolerance of 1e-9.

### 4. From OKLCH to sRGB

| Option | Correct | Essential |
| --- | --- | --- |
| The sample code of CSS Color 4, copied as constants (chosen) | the standard the CSS of increment 6 will be read by; Signal Violet's blue is 0.999999993741, inside | three matrices |
| Ottosson's direct matrix, as the prototype | Signal Violet's blue is 0.999999996351, inside; the standard recalculated it for one white and 64 bits | one matrix fewer |
| `go-colorful` v1.5.0, 2026-12-21 | now uses the CSS Color 4 matrices, but its own check allows 1e-12, not the signed 1e-9 | a dependency for three products |

- **Why it wins:** one published standard for the engine and the browser. The two matrices agree: on the 35 signed primitives no HEX and no answer on the gamut differs, and no channel by more than 9.8e-09.
- **What changed since the engine:** it refused `go-colorful` because v1.4.1 put Signal Violet outside sRGB. v1.5.0 fixes its matrices, so that reason is gone; the dependency still costs more than it saves.
- **The check is written so that a color that is not a number is refused:** the first trial, `channel < -t || channel > 1+t`, accepted it.
- **Confirmation:** linear channels of the five brand colors within 1e-12 of what the standard's own JavaScript gives, run in Node.

### 5. The rule file and its schema

```json
{
  "$schema": "./neutral.schema.json",
  "from": "primitive.brand.void",
  "peak": { "chroma": 0.019, "lightness": 0.4 },
  "round": { "chroma": 4, "hue": 2 },
  "to": "primitive.brand.paper"
}
```

- **A JSON Schema, draft-07,** as the signed `contrast.json` and the official DTCG schemas; VS Code supports draft 4 to 7 fully, later ones in part. Every object refuses unknown members, every member is required and described.
- **Rejected:** a Go type as the only schema: the user asked for the file (ADR 0024), and an editor cannot read a Go type.
- **Two checks, two questions:** the schema checks the file alone; `ramp` checks the rule against its two colors, which a schema cannot see. The paths and the range of the decimals are in both, since `ramp` cannot count on a schema that only the tests read.
- **Not yet:** the name of the group the steps are written under. It enters with the writer.
- **Confirmation:** the tests of the schema, its faults and its descriptions.

### 6. The validator, one increment earlier

| Option | Correct | Essential | Risk |
| --- | --- | --- | --- |
| None | row 1 of the engine's tests asks for it | — | — |
| `github.com/google/jsonschema-go` v0.4.4 in the tests (chosen) | refuses all 14 seeded faults; accepts the rule, the four signed token files and the resolver document, the last five under the official schemas | no other module in the build; go-cmp only in its own tests; MIT | before v1: a release may change behaviour |
| `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3, planned by design -2 | the same | brings `golang.org/x/text` v0.14.0; Apache-2.0 | a stable major; that `x/text` is older than the fixes of GO-2026-5970 (v0.39.0) and GO-2026-6629 (v0.41.0), neither in a package the tests would build |
| A command-line validator in `../tools/checks` | not verified offline | no Go dependency | ADR 0023 places validation in a test |

- **Why it wins:** the same answers with one module instead of two. Design -2 chose the other for its stable major; the seeded faults, run on every update, are what guards a change of behaviour here.
- **The runner-up** would win if `jsonschema-go` broke twice in a year, or could not read a schema we need.
- **Only the tests import it.** A strict `depguard` rule on `**/armorer/**`, tests excluded, allows only `$gostd` and Armorer's module. Reproduced with golangci-lint 2.16.0: a seeded import fails in code and passes in a test; `encoding/json/v2` counts as `$gostd`; monad-yamlfmt gains no finding.

## Conflicts

- **Essential against the engine's plan:** the plan asked for the generated file now. Essential wins: a file of 22 steps with no role to ask for them would list them by hand.
- **Fewer modules against a stable major:** fewer wins, because the validator only runs in tests.

## Pre-mortem

1. **Increment 3 cannot use the package as it is.** Its steps, anchors and group name come from files this increment does not read. Changed: the package takes colors and steps, never paths, so only the caller changes.
2. **Someone tunes the rule and the 22 values move without a decision.** The literal table fails, and it is a table of signed values: changing it is a change of form, `/sistema-progetta`.
3. **An update of the validator turns lax and the schema test passes on anything.** Changed: every seeded fault must be refused, and each checks first that its edit changed the file.

## Doors and blast radius

- Every choice is a two-way door: no name or value is published, nothing imports the packages but their tests.
- Reaches: the module of Armorer and the shared lint configuration. If the lint rule were wrong, the Go lint of the monorepo would fail in CI, by name.

## Surface

| System | Entry | Need | Threat | Test |
| --- | --- | --- | --- | --- |
| the developer's machine and CI | `github.com/google/jsonschema-go` v0.4.4, run by `go test` | G2 | a harmful release: Renovate merges updates by itself after 7 days and the required checks | `go.sum` and the checksum database keep the bytes, not the intent; the `depguard` rule keeps it out of what ships |

## Data and code

One deployment, none yet. Data: `tokens/rules/neutral.json`. Code: the shape of the ramp (straight, peak, straight).

## Tests

All run in `task test:unit` on the user's machine and in CI, under a second in the trial; the lint in `task check`.

| Test | Level | Confirms |
| --- | --- | --- |
| The five brand colors in linear sRGB, within 1e-12 of the standard's own code | unit | Choice 4 |
| The edge of the gamut. Upper: Signal Violet passes; its L and H with C 0.1769019976 pass (9.93e-10 over), with 0.1769019977 fail (1.45e-09). Lower: L 0.5, H 150, C 0.1376985854 passes (−9.44e-10), 0.1376985855 fails (−1.03e-09). Black and white pass; not-a-number fails | unit | G3 |
| A ramp of the test's own, with round numbers: both ends, the peak, one step on each side; one step past each end fails; a peak too vivid for sRGB fails; an end with hue 60.25 rounds to 60.3 | unit | Choice 2 |
| The hue at step 51 before rounding is 292.58845049893483 | unit | Choice 3, G4 |
| Each refusal of `ramp`, at its edge and just past it; the peak against each end being the more vivid; each path absent and `null` | unit | G2 |
| The 22 signed neutrals from the rule file, and its two paths, as literals | unit | G1 |
| The rule file valid under its schema. Refused: each member absent, of the wrong type, and just past each of its edges; an unknown member in each object; a path in braces or outside the primitives | unit | G2 |
| Each member of the schema has a description | unit | principle 3 |
| No third-party import outside the tests | static | Choice 6 |

- **Trial:** each value and condition of the trial changed or deleted alone, 92 changes, and these tests run on each. 90 fail a test. The other two cannot change a result: `<` for `<=` at the peak, where both sides give its chroma, and at the tolerance, which no color meets exactly.
- The earlier rounds, the critic's among them, found what was missing, now in the table: `peak` and `round` not required, eight of the nine types of the schema, the darker end as the more vivid, the direction of a tie.
- **Against the design:** the shared lint finds 11 issues in the trial's code, seven of them its maintainability index, which `internal/dtcg` silences with a reason. The trial is not the code.

## Plan

1. **The neutral rule and its generator.** One pull request.
   - `armorer/internal/oklch/`, `armorer/internal/ramp/`: Choices 2 to 4, with their tests.
   - `armorer/tokens/rules/neutral.json`, `neutral.schema.json`, each with its `.license`: Choice 5.
   - `armorer/tokens/neutral_test.go`: the 22 values, the schema, its faults and descriptions.
   - `armorer/go.mod`, `go.sum`; `tools/checks/config/go/golangci.yml`: Choice 6.
   - Docs: `.ai-docs/code/internal/oklch.md`, `ramp.md` and `.ai-docs/code/tokens.md`; `.ai-docs/overview.md` (the parts, and "no dependency" is no longer true); `.ai-docs/sources.md` (where the validator and CSS Color 4 are read); the Map and "What Armorer is" of `CLAUDE.md` and `AGENTS.md`; the open point in `.ai-docs/topics/design.md`.
   - No ADR: ADR 0023 has the validator in the tests, ADR 0024 the generator.

For increment 3: it reads the anchors by the two paths of the rule, collects the steps from the roles, adds the group name to the rule, and writes the file with its tasks and check. Design -2's Choice 6 changes validator, and its `depguard` rule exists already.

## Rollout

No release and no reader: merged, it runs only in tests. Check: `task test:unit` and `task --dir .. check`. Rollback: revert the pull request.

## To decide

No one-way door, and no finding left open. One proposal for a skill:

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| A line in "Give its tests" of `/progetta`: "For each value and condition the design writes, name the test that fails when it is changed or deleted. Try it in a scratch copy; one that no test holds is said in the report." It would have caught findings 2 and 3 of the critic. No case of `.ai-docs/evals/` can hold it: they test the two reviews only | add it | added |

## Independent critique

- Level: normal, because every door is two-way and the change reaches the pipeline (the shared lint, the module's tests).
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 157,533 tokens, 2.5 minutes.

### Brief

You are given the draft of a design, whole, to attack before it is written in the repository. Find what is wrong. Each finding with evidence anyone can rerun. For a design: does it do what was asked, no less and no more?

**The work:** the draft `/home/andreaaazo/.claude/jobs/ecddc477/tmp/draft-for-critic.md`. It designs a change of Armorer, the subfolder `armorer/` of the repository at `/home/andreaaazo/Dev/monad/.claude/worktrees/neutral-generator` (work from there; it is a git worktree at commit `10edb65`, and nothing of the change is in it yet). The sections "Independent critique" and "To decide" are not in the draft yet: they come after you.

**The request, as the user gave it:** `/progetta .ai-docs/reports/systems/2026-12-21-colour-engine.md 2`, that is, design increment 2 of the Plan of that report: "Colour maths, gamut and the neutral generator: `tokens/rules/neutral.json` and its schema, `tokens/generated/neutral.tokens.json`, its generate and check tasks, and the tests of rows 1 to 4." The rows are the first four of the table in the report's section on tests. The user gave no other goal.

**Read first, whole, in this order** (paths from `armorer/`): `CLAUDE.md`; `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`; `.ai-docs/sources.md`; `.claude/skills/progetta/SKILL.md` (what a design must hold); "An argued choice" and "Reports" of `.ai-docs/README.md`; the ADRs in force of the area, 0009, 0011, 0013, 0018, 0020, 0022, 0023, 0024 and 0025 in `.ai-docs/decisions/`; the report of the request; `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md` and `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md`; the open points of `.ai-docs/topics/design.md`; `internal/dtcg/`; `../tools/checks/config/go/golangci.yml`.

**The bar:** `.ai-docs/principles.md`, the checklist with its "Scale of gravity", and those ADRs.

**The trials the draft cites**, so that you can rerun them; they are not the code to ship, and their style is not under review:
- `/home/andreaaazo/.claude/jobs/ecddc477/tmp/scratch/armorer/`: the packages `internal/oklch` and `internal/ramp`, `tokens/rules/`, `tokens/neutral_test.go`, in a clone of the repository. `tools/checks/config/go/golangci.yml` of that clone has the lint rule.
- `/home/andreaaazo/.claude/jobs/ecddc477/tmp/mutate.py` and `mutate2.py`: the single changes. `trial_test.go.txt`: the comparison with exact arithmetic. `fuse/`: the fused instructions. `val/`: the two validators. `src/spec2.mjs`: the sample code of CSS Color 4. `trial/maths.py`: the two sets of matrices.

**Rules, by words:** no `WebFetch`; read sources at their origin with `curl` or `gh`, read-only. No test longer than a minute. Write nothing in the working tree of the repository, and change nothing in the folders of the trials above: a trial of your own goes in a new folder of yours under `/home/andreaaazo/.claude/jobs/ecddc477/tmp/critic/`. Set `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/ecddc477/tmp` to run the pinned Go there. Never raise your privileges. Never put the user's name, email or project in a request to an outside service.

Answer in the shape of your own instructions, in English.

### Reply

- Given: the draft design, the request, the bar and the trials. Not given: "Independent critique" and "To decide". I did not reopen Figma, run on arm64, or rerun the 14-fault comparison of the two validators. This reply runs past 400 words, to keep every important finding.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Choice 3 keeps `float64(…)` alive with "The comment beside it says why it is there", but Armorer's Go allows no such comment; the reason belongs in the doc of `ramp`, and the guard in a test (finding 2). | blocking: it breaks a decision of the user | ADR 0022, Decision: "no other comment is written, inside a function or beside a line"; principle 7 | verified | an ADR that allows an explanatory comment beside a line |
| 2 | "**No test can see it**" is false, so G4 ships with no check although one is possible: assert the unrounded interpolation, and run that test with `GOAMD64=v3`. | important: a missing test, and a silent failure | In a copy I dropped the conversion and tested `between` before rounding, steps 11 to 99, on hue 273.81 to 314.81. `GOAMD64=v1 go test` passes; `GOAMD64=v3 go test` fails with "2 steps differ in the last digit", the first at step 51. With the conversion both pass. Code: `/home/andreaaazo/.claude/jobs/ecddc477/tmp/critic/w/armorer/internal/ramp/fma_test.go` | reproduced | the same run passing on v3 without the conversion |
| 3 | The schema's types are almost untested in the trial, and "What no test holds" does not say so. The Tests table promises "of the wrong form refused", but the plan names no wrong-type fault for each member. | important: a schema that loses a type stays green | I deleted each `"type"` of `neutral.schema.json` in turn and ran `go test ./tokens`: 8 of 9 deletions survive, and only `round.hue` is caught. `mutate.py` never deletes a `type`. Script: `/home/andreaaazo/.claude/jobs/ecddc477/tmp/critic/mt.py` | reproduced | a wrong-type fault for each member and each object, with all 9 deletions failing |
| 4 | A "peak" below both ends is accepted by the schema and by `ramp.New`, though the schema calls it "the point of the ramp with the most chroma"; G2 says a wrong rule is refused. | important: only the table of the 22 values stops it, not the validation | With the real anchors and peak chroma 0.001, `New` returns no error and step 40 gets chroma 0.001, below Void's 0.0087 | reproduced | a refusal of a peak not above both ends, tested at its edge |
| 5 | `ramp.Read` accepts a rule whose `from` and `to` are missing or `null`, and any `$schema`. Choice 5 says `ramp` cannot count on a schema only the tests read, yet applies that to the decimals alone. | important: a missing fact becomes an empty path (principle 11), which increment 3 inherits | `{"from":null,"to":null,…}` passes `Read` and `New`, and gives colors. `internal/dtcg/decode.go`, `refuseNull`, already refuses null for this reason | reproduced | a refusal in `Read`, or the design naming increment 3 as the place that refuses it, with its test |
| 6 | The docs of the plan omit `.ai-docs/sources.md`, which must say where the new module is read, and `CLAUDE.md` with `AGENTS.md`, whose Map has no `tokens/`. | minor | `sources.md`, "The pinned versions"; `CLAUDE.md`, "Map"; design -2 listed "`.ai-docs/sources.md`, the validator" | verified | those files in the plan |
| 7 | The "77 single changes" cannot be rerun as cited: the gamut check was rewritten for not-a-number after the script was written. | minor | `mutate.py` stops with `AssertionError: channel < -gamutTolerance \|\|`. Adapted to the present code, it gives 71 failed, 4 survived and 1 not compiled, with no new kind of survivor | reproduced | the script running on the present trial |

No finding was left out.

- **Runner-up:** build this together with increment 3, an option Choice 1 never lists.
  - Until then nothing but tests calls `oklch` and `ramp`, the rule's two paths name tokens that do not exist, and the anchors are literals in a test.
  - One pull request would bring the first real caller, the generated file and its check, and would settle finding 5 where the paths are read.
  - It loses on size: increment 3 already brings the schemas, roles and changelog, and a small pure function is easier to review and revert alone. The design should say so.
- **Right as it is:**
  - **Scope:** moving the generated file, its tasks and row 3 to increment 3 follows the open point of `.ai-docs/topics/design.md`; it is not a silent cut.
  - **Values:** the 22 literals equal the signed `primitive.tokens.json`, and the trial gives all 22.
  - **Standard:** CSS Color 4 is the draft of 17 December 2026, and the matrix rows I searched for match it.
  - **Gamut:** removing either bound of the tolerance fails a test.
  - **Lint:** the trial's code has 11 issues, seven of them `maintidx`, as stated; `unconvert` does not flag the conversion.
  - **Validator:** versions, dates and dependencies match proxy.golang.org, and both advisories match vuln.go.dev. No ADR names the validator design -2 chose, so changing it reopens none.
  - **`go-colorful`:** the v1.5.0 changelog confirms the new matrices and the 1e-12 tolerance.
  - **Level and doors:** normal and two-way hold, since nothing is published.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: `math.FMA` says by its name what the comment would have said | ADR 0022, Decision, read again | `held:` `.ai-docs/decisions/0022-in-armorer-go-a-doc-comment-is-the-description-principle-7-allows.md` |
| 2 | Accepted, with another fix: a run on v3 would not hold it, since `mise.toml` empties `GOAMD64` (asked for v3 through mise, `go env` says v1). With `math.FMA` an ordinary unit test does | rerun without mise: v1 passes, v3 fails at step 51. The plain expression in place of `math.FMA`, on v1: the test fails | `held:` `.ai-docs/README.md`, "An argued choice": a risk has the test that proves its mitigation. "To decide" |
| 3 | Accepted: a wrong type for each member and each object | rerun: 8 of 9 survive; with the faults added, none | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": which test fails. It came back: "To decide" |
| 4 | Accepted: the peak is more vivid than both ends | rerun: step 40 at chroma 0.001; refused now, tested at the edge against each end | `work:` what a peak is |
| 5 | Accepted for the paths; `$schema` stays with the schema, and Choice 2 says so | rerun: `null` passes `Read` and `New`; refused now | `held:` `.ai-docs/principles.md`, principle 11. The class came back (B6 of the review of the mechanism design); the next rung, a test, is in "Tests" |
| 6 | Accepted: both in the plan | `sources.md`, "The pinned versions"; the Map | minor |
| 7 | Accepted: the script follows the trial, and the count is new | 92 changes, 90 fail | minor |

### Rebuttal

- None: no finding was rejected.

## Sources

- The engine; design -2; the mechanism design; ADRs 0018, 0022, 0023, 0024; `internal/dtcg`; the signed sources in `.ai-docs/reports/systems/2026-12-21-colour-foundations/source/`; at `10edb65`.
- Figma, read on 2026-12-23: Color Specification, Strategic Foundations, Visual Alignment.
- CSS Color 4, Candidate Recommendation Draft of 2026-12-17, sample code; Ottosson, "A perceptual color space for image processing", updated 2021-01-25.
- Go 1.27.5: its specification, `go doc math.FMA`, `math/big`, `encoding/json/v2`.
- `jsonschema-go` v0.4.4 (2026-12-08), `jsonschema/v6` v6.0.3 (2026-06-28), `go-colorful` v1.5.0 with its changelog: from proxy.golang.org. GO-2026-5970 and GO-2026-6629: vuln.go.dev. VS Code's JSON page: its repository.

Not verified: the time of the new module in CI; the tests on an arm64 machine (only the compiled instructions were read).
