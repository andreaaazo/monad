<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the neutral generator, 2026-12-23

- Skill: /implementa
- Commit: `118ba91`, in the worktree `.claude/worktrees/neutral-generator`. The default branch has moved by three commits since, none in `armorer/` or `../tools/`.

## Agreed

- `.ai-docs/reports/designs/2026-12-23-neutral-generator.md`, its one increment, with no change. It is increment 2 of `.ai-docs/reports/systems/2026-12-21-colour-engine.md`, less the generated file, which the design moved to increment 3.
- Level: normal. Every door is two-way, and the change reaches the pipeline: the shared lint and the unit tests.

## Points

| Point | Done | Files | Door |
| --- | --- | --- | --- |
| The rule and its schema (Choice 5) | yes | `tokens/rules/neutral.json`, `tokens/rules/neutral.schema.json`, their `.license` | two-way |
| The gamut (Choice 4) | yes | `internal/oklch/oklch.go` | two-way |
| The generator, with `math.FMA` (Choices 1 to 3) | yes | `internal/ramp/ramp.go`, `internal/ramp/rule.go` | two-way |
| The validator, in the tests only (Choice 6) | yes | `go.mod`, `go.sum`, `../tools/checks/config/go/golangci.yml` | two-way |
| The docs | yes | `.ai-docs/code/tokens.md`, `.ai-docs/code/internal/oklch.md` and `ramp.md`; `.ai-docs/overview.md`, `.ai-docs/sources.md`, `.ai-docs/topics/design.md`; `CLAUDE.md` and `AGENTS.md` | two-way |

Where the code differs from the design's words:
- the two ends are `start` and `end` in the code, since the lint refuses a parameter named `to`; the rule file keeps `from` and `to`;
- `Read` says which path is missing (finding 2 of the critic).

**The proof of each test.** The tests came before the code, and failed without it. Then, in scratch copies, each value, condition and message of the code, of the rule and of the schema was changed or deleted alone, 138 faults, with the tests run on each. 135 fail a test:

| Test | Holds |
| --- | --- |
| `TestLinearSRGBGivesTheValuesOfTheStandard`, `TestInSRGBAtTheEdgeOfTheGamut` | each number of the three matrices, the cube, the angle, the tolerance on both sides, a color that is not a number |
| `TestAtRunsStraightToThePeakAndDown`, `TestAtRoundsHalfAwayFromZero`, `TestBetweenRoundsOnce` | the two straight runs, the direction of a tie, `math.FMA` against the plain expression |
| `TestAtRefusesStepPastTheEnds`, `TestAtRefusesColorOutsideSRGB`, the four `TestNew…`, the three `TestRead…`, `TestRefusalsNameTheFault` | each refusal, at its edge and just past it, and what its message names |
| `TestNeutralRuleGivesTheSignedSteps` | each value of the rule, and its two paths |
| `TestNeutralSchemaTakesTheRule`, `TestNeutralSchemaTakesItsEdges`, `TestNeutralSchemaRefusesEachFault`, `TestNeutralSchemaDescribesEveryMember` | each keyword of the schema, on each member |

- **Three faults that no test sees,** since they change no result: `<` for `<=` at the peak, where both sides give its chroma, and at each limit of the gamut, which no color meets exactly.
- `TestNewRefusesSwappedEnds` fails on no single fault, because two conditions refuse swapped ends. With both removed it fails.
- **Faults in the tests themselves, found while they were written and fixed:** the test of the descriptions counted the two members named `chroma` as one; the same test did not see a new member with no description; no test took a digit in the path `to`.
- **Static checks, seeded in a clone:** an import of the validator in `internal/ramp` is refused by the new `depguard` rule, and is not without it; `neutral.json` without its `.license` fails the licence check.

## Surface

| System | Entry | Need | Threat | Test |
| --- | --- | --- | --- | --- |
| the developer's machine and CI | `github.com/google/jsonschema-go` v0.4.4, run by `go test` | the rule checked against its schema | a harmful release: Renovate merges updates by itself, after 7 days and the required checks | `go.sum` and the checksum database keep the bytes, not the intent; the `depguard` rule keeps it out of the code that is not a test |

## Rollout

- No release and no reader: once merged, it runs only in the tests.
- What the owner runs after the merge: `task test:unit` in `armorer/`, and `task --dir .. check`.
- The signal to roll back: a red lint in another Go module, by the rule named `armorer`. Neither the lint of `../tools/monad-yamlfmt` here, nor the critic's in a folder named `armorer`, shows one.

## Checks

- The fast checks: passed, on the final change.
- The unit tests: the four packages passed, in under a second.
- Only CI can show: the time the new module adds to its jobs, and the first update of the module by Renovate.

## Verified

- The 22 signed neutrals equal, component by component; the two ends as on the Figma cards, read on 2026-12-23.
- `jsonschema-go` v0.4.4 is still the latest release, on proxy.golang.org.
- `math.FMA`: `go doc`, and the plain expression failing its test on amd64.

Not verified:
- the tests run on an arm64 machine;
- the design cites ADR 0018 for "never clipped", and so did the docs of this change. No ADR in force says it: it is Choice F of the engine. The docs say so now; the design is a photo of its date.

## Way back

Revert the pull request. Nothing else reads what it adds, and nothing is kept.

## Independent critique

- Level: normal, by "Agreed".
- Critic: `.claude/agents/critic.md`.
- Count: 3 findings: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 121,642 tokens, 2.1 minutes.

### Brief

You are given a change of code, whole, with its docs, to attack before it ships. Find what is wrong. Each finding with evidence anyone can rerun. The fidelity of its docs too: read the doc of each path first, write down what it says the change does, then find where the code does otherwise.

**The work:** the changes not yet committed in the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/neutral-generator`, on top of commit `118ba91`: `git diff` there shows them all, the new files included. They are in Armorer, the subfolder `armorer/`, and in `tools/checks/config/go/golangci.yml`.

**What was agreed:** the design `armorer/.ai-docs/reports/designs/2026-12-23-neutral-generator.md`, its one increment. The user asked to implement it, and gave no change to it. Say where the code does less, more or otherwise.

**Read first, whole** (paths from `armorer/`): `CLAUDE.md`; `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`; `.ai-docs/sources.md`; the design; the docs of the paths, `.ai-docs/code/internal/oklch.md`, `.ai-docs/code/internal/ramp.md`, `.ai-docs/code/tokens.md`, `.ai-docs/code/scripts.md`, `.ai-docs/overview.md`; the ADRs in force of the area, 0018, 0020, 0022, 0023, 0024, 0026 and 0027 in `.ai-docs/decisions/`; the existing package `internal/dtcg/` with its doc, whose patterns the new code should follow.

**The bar:** `.ai-docs/principles.md`, the checklist whole, with its "Scale of gravity", and those ADRs.

**How to run things:** the unit tests are `task test:unit` from `armorer/`, about a second. The lint is `tools/checks/scripts/go/lint armorer` from the root of the worktree. The signed values are in `armorer/.ai-docs/reports/systems/2026-12-21-colour-foundations/source/tokens/primitive.tokens.json`.

**Rules, by words:** no `WebFetch`; read sources at their origin with `curl` or `gh`, read-only. No test longer than a minute, and not the whole `task check`. Write nothing in the working tree of the repository: try a change to the code in a copy, in a new folder of yours under `/home/andreaaazo/.claude/jobs/ecddc477/tmp/critic2/`, with `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/ecddc477/tmp` set so that the pinned Go runs there. Never raise your privileges. Never put the user's name, email or project in a request to an outside service.

Answer in the shape of your own instructions, in English.

### Reply

- Given: the uncommitted change on `118ba91` (22 files), its design, its docs and the bar. Not given: any verdict of the author. The design holds an earlier critique with its verdicts; I did not judge by them. Not checked: Figma, a real arm64 run, the whole `task check`, the JSON formatter.
- Tools: Read, Bash, WebSearch, SubagentHandback (Read and WebSearch not used).

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | No test holds that an out-of-gamut refusal names its step, though G3 says "a step outside fails by name"; a refusal naming the wrong step, or none, stays green. | important: a test missing at the level that would catch it | In `internal/ramp/ramp.go`, `refuse(ErrGamut, step)` changed to `refuse(ErrGamut, 0)`, then to a bare `ErrGamut`: `go test ./internal/oklch ./internal/ramp ./tokens` passes both times. `TestRefusalsNameTheFault` covers peak, decimals and step only, and `TestAtRefusesColorOutsideSRGB` uses only `errors.Is`. | reproduced | a test that fails on either change |
| 2 | `ErrPath` does not say whether `from` or `to` is missing, while principle 5 asks that a message say what failed and where, and the `New` and `At` refusals carry a detail. | minor | `internal/ramp/rule.go`, `return nil, ErrPath`; `Read({"from":"a"})` gives only "ramp: rule without the path of an end" | reproduced | a message that names the member |
| 3 | Two docs cite ADRs that do not hold the claim: `ramp.md` gives ADR 0018 for "never brought back inside", and `oklch.md` gives ADR 0024 for the 1e-9 tolerance. | minor: a reader who follows the link finds no reason | `grep -niE "clip\|gamut\|1e-9\|tolerance"` finds nothing in either ADR. Both facts are in Choice F of `.ai-docs/reports/systems/2026-12-21-colour-engine.md`; `topics/design.md:55` has the no-clipping rule, citing ADR 0010, now superseded. | verified | a line of ADR 0018 or 0024 that says it |

- **Fix for 1:** add a row to `TestRefusalsNameTheFault` that expects `ErrGamut.Error() + ": 50"`.
- **Runner-up:** ship this together with increment 3. Only tests call the two packages, the rule's paths name tokens that do not exist yet, and the anchors are literals in a test. One pull request would prove the interface with a real caller. It loses on size, as the design says, and nothing I ran shows the interface to be wrong.
- **Right as it is:**
  - **Scope:** the code does the design's one increment; I found nothing agreed that is missing, and nothing extra.
  - **Signed values:** the 22 literals and both anchors equal the signed `primitive.tokens.json`. With the real rule, every step from 11 to 99 is accepted.
  - **Standard:** the three matrices equal the sample code of the CSS Color 4 draft of 2026-12-17, fetched from w3.org. My Node run of that maths matches the five expected rows within 1e-12.
  - **Arithmetic:** `math.FMA` covers the only product and sum that reaches a step's value; replacing the division by 100 with `* 0.01` fails a test.
  - **Schema:** a misspelt `maximum` and another draft each fail a test.
  - **Lint rule:** a seeded `jsonschema-go` import in non-test code is refused by `armorer`. `tools/monad-yamlfmt` stays at 0 issues, even in a checkout under a folder named `armorer`.
  - **Known limits:** the hue that can round to 360 and the missing caller are open points in `ramp.md`.
  - **Checks:** `task test:unit` passes in 0.4 s, the Armorer lint gives 0 issues, `CLAUDE.md` equals `AGENTS.md`, and `git diff HEAD --check` is clean.
  - **Doors:** two-way; nothing is published and no kept data changes.

No finding was left out. My trials are in `/home/andreaaazo/.claude/jobs/ecddc477/tmp/critic2/`; I changed nothing in the working tree.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, fixed: the message is in `TestRefusalsNameTheFault`. The author's own faults had changed the kind of that refusal, never its step | rerun: both changes pass the tests before, and fail them after | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": which test fails. It came back, so the proposal below |
| 2 | Accepted, fixed: the refusal names the member | the message read again; two rows of the same test | minor |
| 3 | Accepted, fixed: the docs name Choice F and the topic | the search run again: nothing in either ADR. The topic itself cited ADR 0010, superseded: fixed too | minor |

- **The proposal,** for "Write and prove" of `/implementa`: "Then the other way round: change or delete alone each value, condition and message of the code written, in a scratch copy, and see a test fail; one that no test holds goes into the report." It is the twin of the line added to `/progetta` with the design. No case of `.ai-docs/evals/` can hold it: they test the two reviews only. Recommendation: add it. Answer of the user: added.

### Rebuttal

- None: no finding was rejected.

## Sources

- The design, the engine and its signed `primitive.tokens.json`; ADRs 0018, 0022, 0023, 0024; `internal/dtcg`; at `118ba91`.
- `github.com/google/jsonschema-go` v0.4.4, 2026-12-08: proxy.golang.org, on 2026-12-23.
- CSS Color 4, Candidate Recommendation Draft of 2026-12-17: its sample code, on 2026-12-23.
- Go 1.27.5: `go doc` of `math.FMA`, `math.Pow10`, `encoding/json/v2`. golangci-lint 2.16.0, Biome 2.6.11 and REUSE 6.3.0, through the tasks of the repository.
