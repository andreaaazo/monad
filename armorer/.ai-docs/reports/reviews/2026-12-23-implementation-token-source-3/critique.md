<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the token source, increment 3, 2026-12-23: the critique and the trial

A part of `.ai-docs/reports/reviews/2026-12-23-implementation-token-source-3.md`. It holds, word for word, the briefs and the replies of the two critics and of the mutation trial. The verdicts are in the report.

## Brief A

Find what is wrong. Each finding with evidence anyone can rerun.

The work: the uncommitted change in the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/official-schemas`, on its commit `ef248d1`. Read it whole with `git -C <worktree> status --short` and `git -C <worktree> diff`; new files are untracked, so read `armorer/tokens/schemas_test.go` whole, and of the two JSON files in `armorer/tokens/testdata/dtcg-2025.10/` what you need.

What was agreed: `armorer/.ai-docs/reports/designs/2026-12-23-token-source.md`, its Choice 5, its section "Doors and blast radius" and the lines of "Tests" on the official schemas, as changed by finding 11 of `armorer/.ai-docs/reports/reviews/2026-12-23-design-token-source.md`: a third pull request, `test(armorer): validate the tokens with the official schemas`, with the schemas, their two tests, their licence, the pattern that keeps Biome out of them, and `.ai-docs/sources.md`. The first two pull requests are merged. Does the change do what was agreed, no less and no more?

Your bar, in this order, all under `armorer/` of the worktree: `CLAUDE.md`; `.ai-docs/principles.md`, whole; `.claude/skills/revisiona/checklist.md`, its "Scale of gravity" and its first half, the sections "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update" and "Design system"; the ADRs in force 0002, 0008, 0011, 0023 and 0024 in `.ai-docs/decisions/`. For the files under `monados/`, `monados/CLAUDE.md` too.

Check the fidelity of the docs as well: read first the doc of each path (`armorer/.ai-docs/code/tokens.md`, `armorer/.ai-docs/overview.md`, `armorer/.ai-docs/sources.md`, `armorer/.ai-docs/topics/design.md`, `monados/claude_docs/topics/ci/checks.md`), write down what it says the change does, then find where the code does otherwise, and any doc that names what changed and was left as it was.

You may run, on a scratch copy of your own under `/home/andreaaazo/.claude/jobs/b2dfedfd/tmp/critic-a/`, the unit tests: in the copy of `armorer/`, `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/b2dfedfd/tmp/critic-a scripts/test`. No `WebFetch`, no long test, no root `task check`, nothing written in the working tree, no commit.

Number the findings A1, A2, ..., each with its gravity by the scale, how sure it is (verified, reproduced or inferred), its evidence, and the fix. List last what you tried to break and could not. Keep the reply under 900 words.

## Reply A

- Given: the uncommitted change on `ef248d1`, its design and review, the bar, the ADRs and the docs. Not given: the author's trials or verdict.
- Tools: Read, Bash, WebSearch, SubagentHandback. I ran only on a scratch copy. I did not run the root `task check`, the whole `reuse lint`, or Biome itself.

**Result: no blocking or important finding, and two minor ones.** The change does what finding 11 agreed. The refactor in `tokens_test.go` (`objectsOf`, `readFile`) goes beyond that list, but the new tests need it.

| # | Finding | Gravity | Evidence | Sure | Fix | Refuted by |
| --- | --- | --- | --- | --- | --- | --- |
| A1 | If the validator stops applying `enum`, every test in `tokens/` stays green. The official schemas use `enum` for `$type`, and a validator update merges by itself. So `.ai-docs/code/tokens.md` ("an update may change what it does: the faults are what shows it") and "Surface" of the design promise more than the tests hold. The harm is small, because our reader also checks the types. | minor | See "Rerun of A1". | reproduced | Add one seeded fault: a real file with `$type` set to `colour` must be refused by its official schema. Or narrow the sentence in the doc. | a test in `tokens/` that goes red with `enum` disabled |
| A2 | Two maps leave out the third-party schemas. The `tokens/` rows of the Map (`CLAUDE.md`, `AGENTS.md`) and of "The Go module" (`.ai-docs/overview.md`) list only our own data and tests. The Map does name the official suite in the `internal/dtcg/` row. The overview mentions the schemas only in its bullet on the root. | minor | Read those rows; the diff touches neither `CLAUDE.md` nor `AGENTS.md`. | verified | Add "and the official schemas they are held to" to the rows, the same in `CLAUDE.md` and `AGENTS.md`. | a rule that the Map omits test data |

**Rerun of A1**
- Copy `jsonschema-go@v0.4.4` and point `go.mod` at the copy with `go mod edit -replace`.
- In `jsonschema/validate.go`, change `if schema.Enum != nil {` to `if false {`.
- `go test -vet=off -count=1 ./tokens` gives `ok`.
- With that change, `primitive.tokens.json` with `$type: "colour"` is accepted by `format.json`. With the real validator it is refused.
- `"enum"` appears on 7 lines of each official schema and on none of `rules/neutral.schema.json`, so the neutral faults cannot catch it.
- I disabled ten other checks one at a time: `$ref`, closed objects, `type`, `const`, `minimum`, `maximum`, `pattern`, `oneOf` with no match, `if`, `required`. Each turned at least one test red.

**Runner-up:** build the schemas from `schemas/` at the pinned commit. That would tie the bytes to a commit, where the served address has none. It loses on needing Node, pnpm and tsx, and the digests already pin what was served.

**Tried and could not break**
- **Bytes:** I downloaded both files again from `https://www.designtokens.org/schemas/2025.10/`. Their SHA-256 values equal the literals in the test.
- **Origin:** `schemas/README.md` at `882ebd6716ab` says the bundle is written to `www/public/schemas/`, as `.ai-docs/sources.md` claims.
- **Licence:** `LICENSE.md` at that commit gives "Test Suites and Other Software" the W3C 3-clause BSD. The doc says that counting a schema as software is our reading. `reuse lint-file` passes on both schemas and on `schemas_test.go`, and `reuse spdx` shows the right licence and holder.
- **One-way door:** ADR 0023 records the user's approval, twice. The plan and the digest test exist, and it ships alone. The licence check of the root `task check` remains to be run before the push.
- **Unit tests:** all five packages pass, `tokens` in 0.22 s. The three new tests also pass under `-race`, so changing the objects inside parallel subtests is safe.
- **Go lint:** `tools/checks/scripts/go/lint armorer` gives 0 issues. Without the `nolint` line, `goconst`, `godoclint` and `maintidx` all fire, so each exception is needed.
- **Skip pattern:** `armorer/*/testdata/dtcg-2025.10/*`, tried in a Bash `case`, matches the suite and the schemas but not `primitive.tokens.json`. `fmt` and `lint` carry the same pattern.
- **Claims of `.ai-docs/code/tokens.md`:**
  - The schemas do accept an alias to nothing, a default that is no context, and a text as a colour when the type comes from the group.
  - They refuse that text when the token has its own `$type`.
  - The only objects that take an unknown member are the 9 with a `$ref`, all in the resolver document.
  - The two validator faults the doc names do fail the test.
- **Coverage:** the tests read all five token files that the document names, the generated one included, and the document itself. A missing or unknown `$schema` stops the test.
- **Refactor:** `textsOf` walks the same nodes as before, and its callers pass.
- **Other docs:** the point removed from `topics/design.md` and the one removed from `tokens.md` are both done. `monados/claude_docs/topics/ci/checks.md` matches the scripts and `REUSE.toml`. I found no other live doc that still calls the schemas pending.
- **ADRs:** nothing outside the allowed places points to `.ai-docs/` (0002). No token name, value or meaning changes, so no changelog line is due (0011). The change follows 0023 and 0024. ADR 0008 is not in force: 0024 supersedes it.
- **Start, storage, state, deployment:** not reached.

## Brief B

Find what is wrong. Each finding with evidence anyone can rerun.

The work: the uncommitted change in the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/official-schemas`, on its commit `ef248d1`. Read it whole with `git -C <worktree> status --short` and `git -C <worktree> diff`; new files are untracked, so read `armorer/tokens/schemas_test.go` whole, and of the two JSON files in `armorer/tokens/testdata/dtcg-2025.10/` what you need.

What was agreed: `armorer/.ai-docs/reports/designs/2026-12-23-token-source.md`, its Choice 5, its section "Doors and blast radius" and the lines of "Tests" on the official schemas, as changed by finding 11 of `armorer/.ai-docs/reports/reviews/2026-12-23-design-token-source.md`: a third pull request, `test(armorer): validate the tokens with the official schemas`, with the schemas, their two tests, their licence, the pattern that keeps Biome out of them, and `.ai-docs/sources.md`. The first two pull requests are merged. Does the change do what was agreed, no less and no more?

Your bar, in this order, all under `armorer/` of the worktree: `CLAUDE.md`; `.ai-docs/principles.md`, whole; `.claude/skills/revisiona/checklist.md`, its "Scale of gravity" and its second half, the sections "Services", "Security", "Dependencies and cost", "Tests" and "What is seen"; the ADRs in force 0002, 0022 and 0023 in `.ai-docs/decisions/`. The lint of the Go code is `tools/checks/config/go/golangci.yml`.

Ask of each test what it proves and what it only seems to prove: what it would still pass on, and whether its names and messages say what it does. The validator is `github.com/google/jsonschema-go` at the version of `armorer/go.mod`; its source is in the module cache, `mise exec -- go list -m -f '{{.Dir}}' github.com/google/jsonschema-go`, run from `armorer/`. The origin of the two schemas is `https://www.designtokens.org/schemas/2025.10/format.json` and `resolver.json`, and their licence is in `LICENSE.md` of `design-tokens/community-group` at the commit that `armorer/.ai-docs/sources.md` names: `curl` or `gh api` may read them.

You may run, on a scratch copy of your own under `/home/andreaaazo/.claude/jobs/b2dfedfd/tmp/critic-b/`, the unit tests: in the copy of `armorer/`, `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/b2dfedfd/tmp/critic-b scripts/test`. No `WebFetch`, no long test, no root `task check`, nothing written in the working tree, no commit.

Number the findings B1, B2, ..., each with its gravity by the scale, how sure it is (verified, reproduced or inferred), its evidence, and the fix. List last what you tried to break and could not. Keep the reply under 900 words.

## Reply B

I was given the uncommitted diff on `ef248d1`, the design, its review and the bar. I was given no author's verdict and no commit message. I did not run the root `task check`.

Tools: Read, Bash, WebSearch (unused), SubagentHandback.

**The change does what was agreed.** I found no blocking finding, one important and three minor. All trials ran in `/home/andreaaazo/.claude/jobs/b2dfedfd/tmp/critic-b/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | The tests stay green when the validator stops enforcing most of what the official schemas say about a colour's value. An update of the validator could make this check hollow in silence. | important | See "B1" below | reproduced | a run of `./tokens` that fails with one of those keywords off |
| B2 | `TestOfficialSchemasTakeAnUnknownMemberOnlyBesideAReference` claims something false. `sets`, `modifiers` and `contexts` take any name; the test sees a refusal only because its value, `true`, has the wrong type. | minor | See "B2" below | reproduced | a schema that refuses `$unknown` there with a value of the right type |
| B3 | The failure message names the file, never the token. | minor | With Paper White's lightness at 1.9934: `oneOf: did not validate against any of [<anonymous schema> <anonymous schema>]` (`schemas_test.go:84`) | reproduced | a message that holds `primitive.brand.paper` |
| B4 | `schemas_test.go:5` silences `godoclint`, while ADR 0022 (decided by the user) says each test function the lint asks for carries a doc comment. | minor: it predates this change | `git grep -n godoclint -- armorer` shows the same directive in Armorer's other Go tests, and `.ai-docs/code/scripts.md` allows it | verified | an ADR that exempts tests |

**B1, the validator**
- **Trial:** I switched off one keyword at a time in a copy of `jsonschema/validate.go` v0.4.4, through a `replace` in `go.mod`, and ran all of `./tokens`, the neutral tests included.
- **Still green without:** `enum`, `not`, `items` (both the single and the tuple form), `minItems`, `maxItems` and `minProperties`. It is also green when `oneOf` accepts two matches.
- **Caught:** `$ref`, `type`, `const`, `minimum`, `maximum`, `exclusiveMaximum`, `pattern`, `allOf`, `anyOf`, `oneOf` removed whole, `if`, `patternProperties`, `additionalProperties` and `required`.
- **In practice:** the tuple form of `items` is what applies the ranges to L, C and H. Without it the official schema no longer judges a component, and nothing says so.
- **Why it matters:** the design says Renovate merges validator updates by itself, and "the seeded faults are what guards a change of behaviour". `.ai-docs/code/tokens.md` repeats it: "the faults are what shows it". For these keywords neither holds. Our reader still judges the files, so what is lost is the second witness, not the only check.
- **Origin:** the agreed test, one unknown member, has this gap too. The author built what was asked, and more.
- **Fix:** add a table of faults that the official schemas must refuse:
  - `colorSpace` set to `"nope"`;
  - `components` of `[1.01, 0.1, 10]`, `[0.5, 0.1, 360]`, two items, and four items;
  - a set whose source is `#/modifiers/theme`;
  - a modifier with one context.
- **Fix tried:** with those seven rows, every keyword in the green list turns red. Only `oneOf` accepting two matches stays green; list it as unproved in the doc.

**B2, the unknown member**
- **Taken by `resolver.json`:**
  - `sets.$unknown = {"sources": []}`
  - `modifiers.$unknown = {"contexts": {"a": [], "b": []}}`
  - `modifiers.theme.contexts.$unknown = []`
- **Cause:** all three maps have the pattern `^.+$`, so any name is legal there. This is right by the format; the test's name and the doc are wrong.
- **Doc to correct:** `.ai-docs/code/tokens.md` says an unknown member "must be refused in each but one that holds a `$ref`, which the schemas leave open".
- **Fix:** say "a member with an unknown name and the value `true`" in the doc, name the three open maps, and rename the test to match.

**B3 fix:** none in the validator. One line in `.ai-docs/code/tokens.md` is enough: when this test fails, the reader's own error is the one that locates a fault it also refuses.

**B4 fix:** none in this pull request. Ask the user whether ADR 0022 exempts tests, then align the ADR or the files.

**Runner-up:** building the schemas from the pinned commit would tie them to a reviewed source, where the served URL can change. It needs Node and its packages, and the SHA-256 already fixes the bytes. The choice holds.

**Tried and could not break**
- **Bytes:** both schemas, downloaded again, match the copies and the two literals in the test. An extra or missing file in the folder also fails that test, since it compares the whole listing.
- **Origin:** `schemas/README.md` at `882ebd6716ab` says the build writes to `../www/public/schemas/`, as `sources.md` states.
- **Licence:** `LICENSE.md` gives "Test Suites and Other Software" the W3C 3-clause BSD. That a schema counts as software is marked as our reading. `reuse lint` passes, 1623 of 1623 files.
- **Biome pattern:** it skips both folders and keeps `dtcg-2025.10.expected.json`, in both `fmt` and `lint`.
- **The doc's two trials:** a validator that stops closing objects, or stops following `$ref`, does fail the test.
- **Go lint:** golangci-lint 2.16.0 with the shared configuration reports 0 issues, so no directive is unused.
- **Unit tests:** `scripts/test` passes, with `./tokens` at 0.33 s.
- **Scope:** the refactor in `tokens_test.go` only shares the walk and the file reading with the new tests, and drops no assertion. No dependency is added.
- **ADR 0002:** nothing outside the allowed files points to `.ai-docs/`; `monados/claude_docs/` names only paths of the code.
- **Services, What is seen:** nothing in this change falls under them.

## Brief M

You are a mutation tester. You try to find what the tests of a change do not catch.

The work is the uncommitted change in the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/official-schemas` (see `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/official-schemas status --short` and `git diff`; new files are untracked, so read them whole, but for the two JSON schemas, of which read only what you need). It copies the two official JSON schemas of the Design Tokens format (DTCG 2025.10) into `armorer/tokens/testdata/dtcg-2025.10/`, adds tests that hold each token file of `armorer/tokens/` to them, keeps the JSON formatter out of the two copies, and gives them their licence.

Read first, in `armorer/` of that worktree: `CLAUDE.md` (its rules bind you too), `tokens/schemas_test.go`, `tokens/tokens_test.go` (the helpers `objectsOf`, `readFile`, `textsOf`, `namedFiles`, and the tests that use them), `tokens/armorer.resolver.json`, `tokens/primitive.tokens.json`, then `../REUSE.toml` and `../tools/checks/scripts/json/fmt` and `lint`. The packages of `internal/` are unchanged: read what you need of them, do not mutate them.

What to do:
1. Copy `armorer/` (without `.ai-docs`, `.claude`, `.agents`, `.codex`) to a scratch copy of your own under `/home/andreaaazo/.claude/jobs/b2dfedfd/tmp/mutation/`. Never write in the worktree.
2. Make four to six small faults, one at a time, each alone: a value changed, a condition inverted, an element left out, a relation between two files broken. Choose the ones you think are most likely to pass unseen and would hurt a developer who changes the tokens, the schemas or the tests later; prefer faults in the data, in the helpers that changed and in the relation between files over trivial typos. Removing a whole assertion or a whole case from a test is not a fault worth a try.
3. For each, run the unit tests on the copy: in the copy, `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/b2dfedfd/tmp/mutation scripts/test` (under a few seconds). Check that a red result is a failing test, not a build that broke. Run nothing long, no virtual machine, no root `task check`.
4. Restore the copy after each fault, and confirm the unmodified copy is green at the start and at the end.

Return, for each fault: its number (M1, M2, ...), the exact edit (file, old text, new text), the test that failed with its message, or "survived"; and for a survivor, what it would cause and the smallest test that would catch it. Then list, as R1, R2, ..., any promise of a name or a message in the changed files that you found to be false, each with a command anyone can rerun. Say plainly when you found none. Do not edit the worktree, do not commit, do not use WebFetch. Your final message is the whole report: keep it under 900 words.

## Reply M

I tried six faults, one at a time: two were caught and four survived. None of the survivors changes a resolved colour today. One promise is false in a corner (R1). The unmodified copy was green at the start and at the end, both reds are failing tests rather than broken builds, and the worktree is unchanged.

Scratch folder: `/home/andreaaazo/.claude/jobs/b2dfedfd/tmp/mutation/` (`armorer/` is the working copy, `clean/` the untouched one). Paths below start from `armorer/`.

## Faults

**M1: survived.** One theme loses its type.
- **Edit:** in `tokens/theme/dark.tokens.json`, line 4, old `    "$type": "color",`, new: line removed.
- **Why it passes:** the reader takes an untyped alias, the schema takes an untyped token, and the signed table compares only path, alias and colour.
- **What it causes:** the roles of dark have no declared type, while light's do. A tool that reads that file alone cannot tell they are colours.
- **Smallest test:** in `TestEachFileHoldsItsOwnKind`, also require that the `$type` of the `want` group is `"color"`. I ran an equivalent test: green on the clean copy, red on M1 with `theme/dark.tokens.json: color is not typed as color`.

**M2: survived.** The shared walk stops at tokens.
- **Edit:** in `tokens/tokens_test.go`, `objectsOf`, old `pending = slices.AppendSeq(pending, maps.Values(value))`, new: the same line inside `if _, isToken := value["$value"]; !isToken { … }`.
- **What it causes:** the unknown member is no longer tried inside any colour value (`colorSpace`, `components`), and nothing says so. The reader still refuses unknown members there, so what is lost is the second witness.
- **Smallest test:** `objectsOf(members{"a": members{"$value": members{"b": []any{members{}}}}})` has length 4. I ran it: green on clean, and `got 2 objects, want 4` on M2.

**M3: caught.** The probe is not taken back.
- **Edit:** in `tokens/schemas_test.go`, `takesUnknownMember`, `defer delete(object, "$unknown")` removed.
- **Failed:** `TestOfficialSchemasTakeAnUnknownMemberOnlyBesideAReference/armorer.resolver.json`, with `an unknown member is taken: false, want true, in map[$ref:#/sets/primitive $unknown:true]`, and the same for the other references.
- Only the resolver document catches it, since no token file holds a `$ref`.

**M4: caught, by the new tests alone.** A file names no schema.
- **Edit:** in `tokens/context/brand.tokens.json`, the `"$schema": "https://www.designtokens.org/schemas/2025.10/format.json",` line removed.
- **Failed:** `TestOfficialSchemasTakeEachFile/context/brand.tokens.json` and the same subtest of the unknown-member test, with `<nil> is no official schema`.
- The message is not false, but it does not say that the member is missing.

**M5: survived, low harm.** Dark is laid over light.
- **Edit:** in `tokens/armorer.resolver.json`, `modifiers.theme.contexts.dark`, old `[{"$ref": "theme/dark.tokens.json"}]`, new `[{"$ref": "theme/light.tokens.json"}, {"$ref": "theme/dark.tokens.json"}]`.
- **Why it passes:** dark overrides every role of light, and `namedFiles` compacts duplicates.
- **What it causes:** a role left out of dark falls back to its light value instead of being absent. I tried that with `color.text.placeholder`: the signed table still goes red, so a second witness remains.
- **Smallest test:** a literal of the sources of each `theme` context. I ran it: green on clean, red on M5.

**M6: survived, but equivalent.** The probe loses its `$`.
- **Edit:** in `takesUnknownMember`, `"$unknown"` changed to `"unknown"` in both lines.
- With a validator patched to never close objects, the suite was still red through `TestOfficialSchemasTakeEachFile`, because group and token then both match `oneOf`. I would add no test.

## Promises

**R1: false in a corner.** The name `TestOfficialSchemasTakeAnUnknownMemberOnlyBesideAReference`, and `.ai-docs/code/tokens.md` ("must be refused in each but one that holds a `$ref`, which the schemas leave open"), do not hold for the map of `contexts`. The schema takes any name there. The probe is refused because its value is `true`, not because its name is unknown. By the schema text, `sets` and `modifiers` have the same `^.+$` pattern; I ran only `contexts`.

```
S=/home/andreaaazo/.claude/jobs/b2dfedfd/tmp/mutation; export MISE_TRUSTED_CONFIG_PATHS=$S; cd $S/armorer
sed -i 's/"evidence": \[\]/"evidence": [], "$unknown": []/' tokens/armorer.resolver.json
mise exec -- go test -count=1 -run OfficialSchemas ./tokens   # ok
cp $S/clean/tokens/armorer.resolver.json tokens/
```

A misspelt context is still caught, by `TestModifiersAreTheSignedOnes`. Only the sentence needs narrowing.

I found no other false promise. These held when I ran them:
- **What the schemas let through:** they take a member beside a `$ref`, an alias to nothing, a default that is no context, and a text for a colour. Other tests go red on each.
- **The validator:** one that stops closing objects, or stops following references, fails the test. I tried both on a patched copy of v0.4.4.
- **The formatter's skip:** `fmt --check armorer` and `lint armorer` are green in the worktree. In a scratch repository with the old pattern, `fmt --check` exits 1, so its new pattern is needed.

**Outside the unit tests:** with the old pattern, `tools/checks/scripts/json/lint` still exits 0, because Biome finds nothing to report in the two schemas. No check would notice if that line went back. It is there for consistency with `fmt`.

**Not checked:** that the two digests match what designtokens.org serves (I used no network), and `REUSE.toml` through the `reuse` tool. I only read its new path and saw that the licence text exists in `LICENSES/`.
