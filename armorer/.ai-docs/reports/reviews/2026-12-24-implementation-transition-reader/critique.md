<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Critique of the implementation of the reader of a transition, 2026-12-24

The brief and the reply of the critic, word for word. The verdicts are in
`.ai-docs/reports/reviews/2026-12-24-implementation-transition-reader.md`. The scratch copies
they name were of this run and are not kept.

## Brief

You are the independent critic of a change, before it is handed over. Find what is wrong. Each finding with evidence anyone can rerun. The change implements a design that was agreed: does the code do what the design says, no less and no more? Judge the fidelity of its docs too: read the doc of each path first, write what it says the change does, then find where the code does otherwise.

What was agreed: `.ai-docs/reports/designs/2026-12-24-transition-reader.md`, its one increment, with its two answers in "To decide" (a time in seconds is refused by name). The names, the values and the types of the motion tokens are signed by the user and are not in question. Not to be touched, since other works change them: `internal/dtcg/permutations.go`, its test, `error.go`, the generator, any token. The merge with those works comes later, and is not part of this change.

The work, whole, not committed yet, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/motion-token-reader/armorer:
- the difference, code, tests and docs: /home/andreaaazo/.claude/jobs/a21abbe2/tmp/impl-critic/change.diff (against the commit of the design, 3137e253);
- the draft that the design held, `.ai-docs/reports/designs/2026-12-24-transition-reader/source/transition.diff`.

The bar. Read these first, from the root of that worktree:
- `CLAUDE.md`; `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`, with its "Scale of gravity";
- ADRs 0023, 0059 and 0060 in `.ai-docs/decisions/`;
- the docs of the paths: `.ai-docs/code/internal/dtcg.md`, `.ai-docs/topics/design/motion.md`.

Scratch copies where you can look and run things (Go 1.27.5). Copy one to a folder of your own before you change it:
- /home/andreaaazo/.claude/jobs/a21abbe2/tmp/impl-critic/today : the repository before the change;
- /home/andreaaazo/.claude/jobs/a21abbe2/tmp/impl-critic/new : the same with the change;
- /home/andreaaazo/.claude/jobs/a21abbe2/tmp/impl-critic/signed-motion-tokens : the signed motion tokens laid over the tokens of today, to load with `dtcg.Load`.
Run the tests from the folder `armorer` of a copy with `mise exec -- go test ./internal/... ./tokens/... ./cmd/...` (seconds; `fonts` asks git and does not run in a copy; `mise trust -q mise.toml` first in a new copy), and the lint with `sh /home/andreaaazo/.claude/jobs/a21abbe2/tmp/impl-critic/lint.sh <your copy>/armorer run`.

The text of the format, at the commit the project pins: /home/andreaaazo/.claude/jobs/a21abbe2/tmp/impl-critic/spec/ (`types.md`, `composite-types.md`, `design-token.md`, `aliases.md`, `groups.md`); the official schema is `tokens/testdata/dtcg-2025.10/format.json` of a copy, the official suite `internal/dtcg/testdata/dtcg-2025.10/`.

Your limits: no `WebFetch`; no long test; nothing written in the working tree or in the scratch copies named above, only in a copy of your own under /home/andreaaazo/.claude/jobs/a21abbe2/tmp/impl-critic/own/; never open the code, the tests or the data of `apca-w3` or `SAPC-APCA`; no commit, no push, no git command in another worktree.

Return your findings numbered, the gravest first, each with its gravity by the "Scale of gravity" of the checklist, how sure it is (verified, reproduced, inferred), its evidence as a command and what it printed or a path and line, and its fix. Say also what you reran and held. If you find nothing of a gravity, say so.

## Reply

- Given: the diff against `3137e253`, the agreed design with its draft, the bar, and scratch copies. Not given: the author's trial scripts, so I wrote my own. The working tree's own diff is byte-identical to `change.diff`, and `new` matches the tree in `internal/` and `.ai-docs/code/`.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

**Nothing blocking, nothing important. Two minor findings, both in `dtcg.md`. Verdict by the scale: ready.** The code does what the design says, no less and no more.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | "Open points" says "Six checks can go, each alone, with no test failing". The list is short by at least two. **(a)** The guard that `value` is present, in `readMeasure`: the twin of the "missing `unit`" that is listed. This gap is older than the change (it was already so in `readDimension`), but the change rewrote both the sentence and the function. **(b)** The JSON type of a number, in `readValue`. The change makes this one: `lineHeight` now passes through `readValue`, and `readNumber` checks the same thing again. In practice nobody gets a wrong answer. Who trusts the list believes a test covers these two, and none does. | minor | `.ai-docs/code/internal/dtcg.md`, "Open points". In `internal/dtcg/read.go` of my copy, one change at a time, then `mise exec -- go test ./internal/dtcg`. (a) `amount = reader.readNumber(place{owner: path, member: memberNumber}, members[memberNumber])` with no `if`: passes. The same change on `today`, in `readDimension`: `ok`. (b) `case value.Kind() != valueKinds()[kind] && kind != typeNumber:`: passes. Script: `/home/andreaaazo/.claude/jobs/a21abbe2/tmp/impl-critic/own/mut2.py`, lines "missing value" and "null refusal". **Fix:** write "a missing `value` or `unit`", add the JSON type of the height of a line, which `readNumber` finds too, and drop the count or correct it. No code change. | reproduced | either change making a test of `internal/dtcg` fail |
| 2 | "What has parts goes one way" names `partKinds`, `readParts` and `fill` as the whole path. A type with parts also needs its empty value in `wholeValues` and its branch in `setPart`, and the doc names neither. `readParts` ignores the `bool` of `setPart`. So the next type with parts (`border`, `shadow`), added by the doc without its branch in `setPart`, would lose each part written in place without a refusal. Only a named part would be refused, in `fill`. The two types of today are right, and the ignored result is older than the change. | minor | `internal/dtcg/read.go:283`, `declared.token.setPart(name, read.value)`, result unused; `internal/dtcg/resolve.go:36`, where the result is used; `internal/dtcg/value.go:125`, `setPart` has one `if` for each type and returns false for any other; `wholeValues` at the end of `read.go`. **Fix:** one clause in that bullet: "a new type with parts also takes its line in `wholeValues` and its case in `setPart`; `readParts` does not look at what `setPart` answers". | verified for the code and the doc; inferred for the future type | a check that fails when a type is in `partKinds` and not in `setPart` |

- **Runner-up** (Choice 1): read both units and keep milliseconds. Its strongest case is that two valid fixtures of the official suite stay refused, and the format gives `1.5 s` as its own example (`types.md`, "Duration"). A file exported by a tool could therefore be valid and refused. It is not reopened: the refusal by name was agreed, and it points at the `unit`.

**Right as it is: what I reran, and it held**

- **Tests and lint:** `go test ./internal/... ./tokens/... ./cmd/...` all `ok`, coverage of `internal/dtcg` 99.4%; the lint gives `0 issues.`; `git diff --check` is clean; `AGENTS.md` and `CLAUDE.md` are identical.
- **Fidelity to the draft:** with `source/transition.diff` applied on `today`, `internal/` differs from the change by one added test case, `"ms "`. That is harmless.
- **G1, the signed files load:** `dtcg.Load` on `signed-motion-tokens` resolves in 24 views, with 384 values that are no colour. I read the 96 of the dark, wide views against the signed files and ADRs 0059 and 0060. Arrive is 240, leave 160, fade 100. The starts are 8, 17 and 28, the rests 1, 4 and 10. *Still* is 0 ms, with the starts equal to the rests.
- **G2, the suite:** 72 of 147 invalid fixtures end on their own fault, 75 on a feature outside; 25 of 103 valid ones are accepted, 78 refused. The counts of the doc are right.
- **G3, types:** when a wait or a curve accepts a part of another type, a test fails. So does whether the height of a line is a `number`.
- **G4, the styles of text through the new path:** I gave 40,000 random files with a style, valid and broken, to the reader of `today` and to the new one. The outputs are byte-identical: values, kind, path and detail of each refusal. 5,135 of them resolved.
- **Seconds:** without the refusal of `s` a test fails. `1.005*1000` prints `1004.9999999999999`, as the doc says.
- **Edges of a curve:** refusing an x1 of 0, accepting an x2 over 1, and accepting five numbers are each seen by a test.
- **The other gaps that `dtcg.md` admits, those I tried:** the missing `unit`, the missing part, the return after a curve that is no list, and the name of `number` are each unseen by any test, as written.
- **The reason for `readKind`:** put back into `readValue`, the lint says `cyclomatic complexity for function readValue is 12, max is 10`.
- **`motion.md`:** with the signed files laid over the tokens, the ten tests that the design lists fail, `TestGeneratedFilesAreInLine` among them, and no other. The tests of `internal/` pass.
- **The format:** x from 0 to 1, y free, `ms` and `s`, and the three members of a transition all required, agree with `types.md` and `composite-types.md`.
- **Limits of the change:** `permutations.go`, its test, `error.go`, the generator and the tokens are not in the diff. No other doc in force that I searched still counts six types; ADR 0059 keeps its text, as an ADR must.

**Not rerun:** the tests of `fonts`, the root `task verify`, the author's 20,000 random tokens against the official schema, the 256 single changes, and the joins with the other worktrees.

All my trials are under `/home/andreaaazo/.claude/jobs/a21abbe2/tmp/impl-critic/own/`. Nothing was written in the working tree or in the shared copies.
