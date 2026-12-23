<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the design of the token source, 2026-12-23: the critics' briefs and replies

A part of `.ai-docs/reports/reviews/2026-12-23-design-token-source.md`. It holds, word for word, what each critic was given and what it returned. The verdicts are in the report.

## Brief A

You are critic A of two. You are given a design, whole, before any of its code exists, to attack. Find what is wrong. Each finding with evidence anyone can rerun. For a design: does it do what was asked, no less and no more?

**Where:** the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/colour-token-source`, at commit `98b3c4e`. The project is its subfolder `armorer/`; every path below starts from there, and `../` is the root of the repository. The repository also holds `monados/`, another project with its own `CLAUDE.md`, `claude_docs/` and skills: their rules do not bind this work. If your own definition names `claude_docs/`, read `.ai-docs/` instead.

**The work:** `.ai-docs/reports/designs/2026-12-23-token-source.md`, read whole, and the change of the same commit to `.ai-docs/topics/design.md` (`git show 98b3c4e`).

**The request, as the user gave it:** `/progetta .ai-docs/reports/systems/2026-12-21-colour-engine.md 3`: design increment 3 of the "Plan" of that report. The increment, word for word: "The token source: the decisions, the generated set in the resolver document, the data tests, and the changelog (design -2's second pull request)." Design -2 is `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md`; its first review is `.ai-docs/reports/reviews/2026-12-21-design-colour-token-source-and-resolver.md`, and `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md` ("The six points", "For the next increments") says what was left to this increment. During the run the user answered one question, recorded in the "To decide" of the design.

**Read first:** `CLAUDE.md`, `.ai-docs/principles.md` whole, `.ai-docs/sources.md`, `.claude/skills/revisiona/checklist.md`, `README.md`. Then the ADRs in force of the area in `.ai-docs/decisions/` (at least 0009, 0011, 0012, 0013, 0022, 0023, 0024, 0025), `.ai-docs/topics/design.md`, `.ai-docs/overview.md`, the docs in `.ai-docs/code/` and the code of each path the plan touches: `internal/dtcg/`, `internal/ramp/`, `internal/oklch/`, `tokens/`, `Taskfile.yml`, `scripts/`, `../REUSE.toml`, `../CONTRIBUTING.md`, `../tools/checks/scripts/json/`. The signed files are in `.ai-docs/reports/systems/2026-12-21-colour-foundations/source/tokens/`, and the signed table of roles in `.ai-docs/reports/systems/2026-12-20-colour-foundations-3.md`, "Colour".

**Your half of the checklist:** "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system"; with the "Scale of gravity" and `.ai-docs/principles.md`. The other half goes to another critic.

**The questions of a design:** is every option verified on its source, the runner-up argued, each one-way door given its plan, each non-goal sound, each goal with its measure, each test at the lowest level, and the plan complete, cut into increments that ship apart, and in order for the one who implements it? Is there an ADR or an answer of the user that it contradicts, or a file it forgets?

**The trial:** the author's trial code is in `/home/andreaaazo/.claude/jobs/5a681279/tmp/scratch` (a clone at `c306a34` with staged changes; `git diff --cached` there shows them) and the first pull request alone in `/home/andreaaazo/.claude/jobs/5a681279/tmp/pr1`. It is not the work, only what the design's claims were tried on. Read it, never change it: for a trial of your own, copy it under `/home/andreaaazo/.claude/jobs/5a681279/tmp/critic-a/`. Go runs there as `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/5a681279/tmp mise exec -- go test ./...` from its `armorer/`.

**Rules, by words:** change nothing in the worktree. No `WebFetch`: read a source at its origin with `curl` or `gh api`, only reading. No long test: nothing longer than about a minute, and never the root `task check`. Never read `../assets/`. Put no name, address or project of the user in a request to an outside service.

Return the shape your definition asks for: the first line, the tools, the table of findings from the most serious, the runner-up, what is right as it is. Number your findings A1, A2 and on. At most about 1,500 words.

## Reply A

Given: the design at `98b3c4e`, its topic change, the ADRs, the code and the author's trial. Not given: any verdict. The doc edits the plan lists do not exist yet, so I judged them only as a plan. I did not run the root `task check`. No finding is blocking.

Tools: Read, Bash, WebSearch, SubagentHandback (used: Bash, SubagentHandback). All trials ran in copies under `/home/andreaaazo/.claude/jobs/5a681279/tmp/critic-a/w/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | Choice 6 says "a role added or renamed without its line fails", but a rename passes with no line about it: the changelog can go on listing the old role under "Added". ADR 0011 asks for exactly that line ("a rename needs only its changelog"). "No test can tell" is also false for a removed role: a test can require every `color.*` name in the changelog to resolve, or to stand under "Changed" or "Removed". Fix: check both directions. | important | Copy `ren`: I renamed `color.text.display` in both theme files and the literal table, and added only the new name under "Added". `go test ./...` passes in all 5 packages, `scripts/generate --check` exits 0, and `CHANGELOG.md` still lists the old role. | reproduced | A test in the plan that goes red on that copy |
| A2 | The "closed expression" of the grammar test closes the variants and states, but not the role: any `[a-z]+` passes after six of the eight categories. So it accepts a hue word, which ADR 0009 forbids. The design's counterexample `color.hue.violet` is refused only for its category, so it hides the gap. The exact map does not help when the name and its row change together, which is how every new role arrives. Fix: list the roles, or refuse hue words, and add `color.text.violet` to the refused names. | important | The new name in A1's trial was `color.text.violet`, and `TestNamesFollowTheGrammar` passed. Source: `grammar()` in the trial's `tokens/tokens_test.go`, `(?:surface\|text\|border\|mark\|focus\|state)\.[a-z]+`. The design specifies nothing stricter. | reproduced | The design stating a closed list of roles, with that name refused |
| A3 | ADR 0024, "Consequences", says: "The descriptions of the primitives lose their measures, with a line in the changelog." This increment moves that cleaning here, but neither Choice 6, Choice 7 nor the plan carries the line or says why it lapses. It may be moot, since no published token ever had those measures, but a line of an ADR the user decided is dropped in silence. Fix: write the line, or record why it no longer applies. | important | `.ai-docs/decisions/0024-…md`, "Consequences"; no mention in the design; the trial's `CHANGELOG.md` has only the "Added" entry. | verified | A sentence in the design that answers it |
| A4 | The plan updates "What Armorer is" and the Map in `CLAUDE.md` and `AGENTS.md`, but not "Commands". There "the docs" reads "none, hand-written documents only", and `/implementa` runs that row after a change to what it generates. The next session that moves a role is told there is nothing to regenerate, and learns otherwise only from a red check. | minor | `CLAUDE.md`, "Commands"; `.claude/skills/implementa/SKILL.md`, "Write and prove"; the design's Plan, item 2 | verified | "Commands" in the plan |
| A5 | Choice 8 never weighs a third cut: the official schemas and their two tests alone. They are 3,842 of the 6,004 lines added, and the only one-way door. The checklist says steps that ship apart, each green and reverted alone, are split. The cost: the data would lack ADR 0023's schema check for one pull request. | minor | Copy `split`: without `testdata/` and the two schema tests, `go test ./...` passes and `generate --check` exits 0. | reproduced | A reason in Choice 8 for keeping them together |
| A6 | `generate` is a new task name. The monorepo's pair for a generated file is `docs` and `docs:check`, and the root `task docs` runs each module's. `.ai-docs/code/scripts.md` says Armorer's names are those of the other modules and that the root task of each name runs Armorer's too. The plan adds no root task and does not weigh the name (principle 13). | minor | Root `Taskfile.yml`, `docs`; `monados/Taskfile.yml`; `tools/maps/Taskfile.yml` | verified | A line that chooses the name and says why there is no root task |
| A7 | Pre-mortem 2 says "RFC 8785 fixes the form". It fixes member order, strings and numbers, but its form has no whitespace; the indented layout comes from Go's encoder. A Go update could still move the bytes, though loudly, and `task generate` repairs it. Fix: narrow the claim, or name that remaining risk. | minor | `go doc encoding/json/jsontext.Value.Canonicalize` (1.27.5): "All whitespace is removed", and options passed "may deliberately override" | verified for the doc, inferred for the drift | A Go promise that `WithIndent` output is stable |
| A8 | Design -2 planned that `README.md` names the changelog, that the "Version" line of `.ai-docs/topics/design.md` names it, and that `.ai-docs/code/tokens.md` holds its rule. This plan replaces that pull request, but its `README.md` line covers `tokens/` only, and the other two are not stated. A developer meets `CHANGELOG.md` first through a red test (principle 14). | minor | Design -2, Plan, item 2, against this Plan, item 2 | verified | Those three items in the plan |

**Runner-up**

- The strongest rejected option is the Go test alone, in Choice 4. `TestNeutralRuleGivesTheSignedSteps` and the exact map already catch every wrong generated value; in the author's mutation log only the file's note is caught by the check alone.
- A byte comparison in a Go test would close that gap without a script of 194 lines, and CI runs it on the same pull request.
- It loses on principle 14, which names a check task wired into the fast checks. The design says so, and I agree with its choice.

**Right as it is**

- **Schemas:** both files, fetched today from their origin, total 127,248 bytes and match the trial's SHA-256. ADR 0023 records the user's approval of this door, and its migration plan, test and backup answer are stated.
- **Validator:** the official schemas refuse nested unknown members, hue 360, lightness 2, a wrong colour space and two components. They accept a malformed alias and a numeric `$value`, so keeping our reader beside them is justified.
- **Signed data:** a diff against the signed files shows only the neutrals moved, the second source added, and the descriptions listed. `contrast.json` stays out, as increment 4 owns it.
- **Themes and contexts:** the literal table covers all 30 roles on the six combinations, Brand in both themes included, and its pins agree with the signed role table.
- **Defaults:** `light` and `evidence` are literals, and an empty input is tested, as ADR 0025 asks.
- **Increment order:** the first pull request passes its unit tests alone, and 502 added lines is exact. Nothing in it depends on the second.
- **Own output:** excluding the generated file by its declared name is sound; the log shows a test failing when the exclusion goes.
- **Reversibility:** no consumer, release or stored data exists, so every other door is two-way under ADRs 0011 and 0012.
- **`depguard`:** the `armorer` rule matches `**/armorer/**`, so `cmd/` is covered.
- **Keep a Changelog:** `config.rb` at the origin still holds 2.0.0 back as a preview, so 1.1.0 is right.
- **Descriptions now, not in increment 5:** ADR 0024 supports it and the user chose it.
- **The topic change:** it matches the design and loses no open point.

Findings left out: none.

## Brief B

You are critic B of two. You are given a design, whole, before any of its code exists, to attack. Find what is wrong. Each finding with evidence anyone can rerun. For a design: does it do what was asked, no less and no more?

**Where:** the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/colour-token-source`, at commit `98b3c4e`. The project is its subfolder `armorer/`; every path below starts from there, and `../` is the root of the repository. The repository also holds `monados/`, another project with its own `CLAUDE.md`, `claude_docs/` and skills: their rules do not bind this work. If your own definition names `claude_docs/`, read `.ai-docs/` instead.

**The work:** `.ai-docs/reports/designs/2026-12-23-token-source.md`, read whole, and the change of the same commit to `.ai-docs/topics/design.md` (`git show 98b3c4e`).

**The request, as the user gave it:** `/progetta .ai-docs/reports/systems/2026-12-21-colour-engine.md 3`: design increment 3 of the "Plan" of that report. The increment, word for word: "The token source: the decisions, the generated set in the resolver document, the data tests, and the changelog (design -2's second pull request)." Design -2 is `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md`; its first review is `.ai-docs/reports/reviews/2026-12-21-design-colour-token-source-and-resolver.md`, and `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md` ("The six points", "For the next increments") says what was left to this increment. During the run the user answered one question, recorded in the "To decide" of the design.

**Read first:** `CLAUDE.md`, `.ai-docs/principles.md` whole, `.ai-docs/sources.md`, `.claude/skills/revisiona/checklist.md`, `README.md`. Then the ADRs in force of the area in `.ai-docs/decisions/` (at least 0009, 0011, 0013, 0022, 0023, 0024, 0025), the docs in `.ai-docs/code/` and the code of each path the plan touches: `internal/dtcg/`, `internal/ramp/`, `internal/oklch/`, `tokens/`, `Taskfile.yml`, `scripts/`, `../REUSE.toml`, `../CONTRIBUTING.md`, `../.github/workflows/ci.yml`, `../tools/checks/`. The signed files are in `.ai-docs/reports/systems/2026-12-21-colour-foundations/source/tokens/`, and the signed table of roles in `.ai-docs/reports/systems/2026-12-20-colour-foundations-3.md`, "Colour".

**Your half of the checklist:** "Services", "Security", "Dependencies and cost", "Tests", "What is seen"; with the "Scale of gravity" and `.ai-docs/principles.md`. The other half goes to another critic.

**The questions of a design:** is every option verified on its source, the runner-up argued, each goal with its measure, each test at the lowest level that can catch its failure, each value and condition the design writes held by a test or said not to be? Which fault would pass every test it lists? Which claim on the trial, on Go, on DTCG, on Biome, on REUSE or on Keep a Changelog does not hold when you rerun it?

**The trial:** the author's trial code is in `/home/andreaaazo/.claude/jobs/5a681279/tmp/scratch` (a clone at `c306a34` with staged changes; `git diff --cached` there shows them) and the first pull request alone in `/home/andreaaazo/.claude/jobs/5a681279/tmp/pr1`. The script of its 41 changes is `/home/andreaaazo/.claude/jobs/5a681279/tmp/mut/run.py`. It is not the work, only what the design's claims were tried on. Read it, never change it: for a trial of your own, copy it under `/home/andreaaazo/.claude/jobs/5a681279/tmp/critic-b/`. Go runs there as `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/5a681279/tmp mise exec -- go test ./...` from its `armorer/`.

**Rules, by words:** change nothing in the worktree. No `WebFetch`: read a source at its origin with `curl` or `gh api`, only reading. No long test: nothing longer than about a minute, and never the root `task check`. Never read `../assets/`. Put no name, address or project of the user in a request to an outside service.

Return the shape your definition asks for: the first line, the tools, the table of findings from the most serious, the runner-up, what is right as it is. Number your findings B1, B2 and on. At most about 1,500 words.

## Reply B

I was given the design, commit `98b3c4e`, the principles, checklist and ADRs, and the trial in `scratch/` and `pr1/`. I was not given the second half of the checklist, the Figma file, or a CI run. I ignored the author's trial verdict and reran its claims.

Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used; sources were read with `curl` and `gh api`.

My trials are `/home/andreaaazo/.claude/jobs/5a681279/tmp/critic-b/try.py` and `rm.py` there. "Green" means `go test ./...` and `scripts/generate --check` both exit 0.

No blocking findings. Four important, three minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **The role descriptions are held by no test, and the design says otherwise.** They carry the meaning products build on, and Choice 7 says "The roles stay as signed". "Tests" says only three texts are unheld: a primitive's description, the chromatic group's and `theme`'s. A signed meaning can be reversed in silence. Fix: compare each role description per file with a literal or a digest, or list the role and `context` descriptions as unheld and correct the count. | important | In `dark.tokens.json`, "never violet" became "always violet" and "never under body text" became "under body text": green. Changing the `context` description to "Brand is light": green. `checkView` only asks `Description == ""`. No change in `run.py` rewrites a role description. The one named "role description deleted" instead turns the token into a group (`mut.log`: `TokenAndGroup … color.text.display: x`). | reproduced | a listed test that fails on the reversed text |
| B2 | **"A removed role … No test can tell" (Choice 6) is false for a plain removal.** `dtcg-mechanism.md`, "The six points" 2, already says a test can compare names with the changelog. The listed test checks one direction only, so a removal ships with no line, against the checklist's "Design system" line on names. Fix: also require each role name in the changelog to exist, or to stand under "Removed" or in a rename line. Say that an old name edited out in place stays for the review. | important | `rm.py` removes `color.text.placeholder` from both themes and the test table, leaving the changelog alone: green. The set difference between changelog names and roles then gives exactly `{'color.text.placeholder'}`. Separately, renaming `mark.node` to `mark.dot` with the changelog edited in place is also green, and the old name is nowhere. | reproduced | the reverse comparison failing on the correct data |
| B3 | **The test meant to stop a measure returning misses the group description this design writes.** ADR 0024 says "No hand-written description carries a measure". Choice 7's risk covers only the description "of a primitive", and the reader drops group descriptions. A measure in words, or a derived "Aliased only by…", has no digit and passes too. Fix: walk every `$description` of `primitive.tokens.json` as JSON, groups included, and say that measures in words are left to the review. | important | Chromatic group set to "each at 28% of the sRGB maximum chroma, Lc 75.": green. `150.84` set to "Green ink, a quarter of the maximum chroma.": green. | reproduced | a listed test that reads group descriptions |
| B4 | **A consequence of ADR 0024 is dropped.** The ADR, decided by the user, says "The descriptions of the primitives lose their measures, with a line in the changelog". The engine report repeats it ("a changelog line"). The design moves the cleaning here but plans no such line, and does not say why one would be unneeded. Fix: add the line, or state that a first entry has no earlier description to change and have the user accept it. | important | ADR 0024, "Consequences"; `2026-12-21-colour-engine.md:228`; Choice 6 and "Plan" 2 name only the roles. The trial `CHANGELOG.md` has no such line. | verified | a sentence in the design that settles it |
| B5 | **"The grammar as a closed expression" is not closed.** Six categories accept any lowercase word as a role, so a hue word passes, which ADR 0009 forbids. The refused sample `color.hue.violet` fails only because `hue` is no category. The exact map still forces an edit of its table, so this fails only when a name is added. Fix: list the roles of each category, or refuse `color.mark.violet`; otherwise say that hue words are left to the review. | minor | `grammar()` has `(?:surface\|text\|border\|mark\|focus\|state)\.[a-z]+`. `mark.node` renamed to `mark.violet`, with its table row and changelog: green. | reproduced | the expression refusing `color.mark.violet` |
| B6 | **`dtcg.Write` turns an alias into black in silence.** Choice 2 refuses an alias as an end for this very reason ("colour 0, 0, 0 … wrong in silence"), but Choice 4 does not carry the rule to `Write`. A repeated path also keeps the last value with no word. No caller does either today. Fix: refuse both, one test each. | minor | `Write` with `{Path:"a.b", Alias:"a.c"}` gives components `0, 0, 0` and a nil error. Two tokens at `a.b` give the second and a nil error. | reproduced | a listed test that refuses them |
| B7 | **G2's measure is too strong.** `generate:check` does not fail for every end that "changes alone": rounding hides a small change. The exact map does catch it. Fix: say "changes a step", and name the map for the ends. | minor | Paper's chroma `0.00448` changed to `0.004481`: the check exits 0, and `TestEachViewResolvesToTheSignedTokens` fails. | reproduced | the check exiting 1 on that change |

**Runner-up**

- **Choice 6, the changelog with the primitives too.** This is the strongest rejected option. Primitive names are published in the same files, G5 says "No name enters without its changelog line", and the first review's fix asked for "the 35 primitives and the 30 roles". The cost is 35 names once. The design's answer, that no product reads a primitive, is reasonable, but G5 should then say "no role".
- **Choice 4, a Go test alone.** It saves about 190 lines, and the exact map already catches a wrong generated value. It loses fairly on principle 14 and on the diff it cannot show.

**Right as it is**

- **Signed data:** both theme files and the Brand file equal the signed ones byte for byte. The resolver document differs only in the `theme` description and the second source.
- **Official schemas:** the two files served today have the SHA-256 the test pins, and `882ebd6716ab` is still the latest commit upstream.
- **Validator:** it also refuses faults deep in a file: a fourth component, hue 400, an unknown colour space, an unknown member inside a token or a value.
- **Licence:** `LICENSE.md` at the pinned commit reads as quoted, and the design honestly marks "a schema is software" as inferred.
- **Go:** `go doc` confirms both the limit of `Deterministic` and RFC 8785 for `Canonicalize`.
- **Keep a Changelog:** `config.rb` keeps 1.1.0 as latest and 2.0.0 behind a preview flag. The 2.0.0 page says the format is unchanged.
- **Validator version:** v0.4.4 is the latest `jsonschema-go`.
- **Dependencies:** the `armorer` rule of `depguard` covers `**/armorer/**` outside tests, so `cmd/` too.
- **Biome and REUSE:** the trial's patterns cover the generated folder and both schema folders in both JSON scripts. I did not rerun the root check.
- **Own output:** the generator gives the same bytes with its file present, broken or absent, and the test for it passes.
- **Sizes and cost:** the first pull request adds 502 lines; the schemas and the generated file are 4,093. A warm `generate:check` took 0.23 s here against the stated 0.15 s, which changes nothing.
- **Security:** no port, privilege, secret or new dependency. The command only prints, and token files are read through `os.Root`.
- **Services:** none are added.
- **What is seen:** nothing renders these tokens yet and the values are the signed ones, so no render is owed. Contrast checks are openly left to increment 4.

The worktree is unchanged: `git status --short` is empty.
