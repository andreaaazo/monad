<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the reader of a line, 2026-12-24: the critique

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-stroke-style-reader.md`. It holds, word for word, the brief and the reply of the critic. The verdicts are in the report.

## Brief

Work to judge: an implementation, not committed yet, in the git worktree
`/home/andreaaazo/Dev/monad/.claude/worktrees/stroke-style-reader`, on its default-branch base
`123ed705`. Armorer is its folder `armorer/`; every path below is from there. The diff:
`git -C /home/andreaaazo/Dev/monad/.claude/worktrees/stroke-style-reader diff 123ed705 -- armorer`.
It changes `internal/dtcg/` (`value.go`, `read.go`, `tokens.go`, `read_test.go`,
`testdata/dtcg-2025.10.expected.json`), `.ai-docs/code/internal/dtcg.md` and
`.ai-docs/topics/design/space.md`.

What was agreed: `.ai-docs/reports/designs/2026-12-24-stroke-style-reader.md`, its one
increment, with its draft `source/stroke.diff` in the folder beside it.

The bar, file by file. Read `CLAUDE.md` first, then:
- `.ai-docs/principles.md`;
- `.claude/skills/revisiona/checklist.md`;
- the ADRs in force of the paths touched: `.ai-docs/decisions/0023-*.md`, and those the register
  `.ai-docs/decisions/README.md` names for `armorer` and `armorer/internal/dtcg`;
- `.ai-docs/README.md` for the docs, and `.ai-docs/sources.md` for how a source is read. The
  text of the format is `technical-reports/format/composite-types.md` of
  `design-tokens/community-group` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`; its official
  schema is in `tokens/testdata/dtcg-2025.10/format.json`.

The question: find what is wrong. Each finding with evidence anyone can rerun. Check the fidelity
of the docs too: read `.ai-docs/code/internal/dtcg.md` first, write what it says the change does,
then find where the code does otherwise. Say also where the change does more or less than was
agreed.

For each finding: its number, its gravity by the "Scale of gravity" of the checklist, how sure it
is (verified, reproduced, inferred), the evidence, and the fix.

Limits: no WebFetch; no long test, only `go test` of `internal/dtcg`, of the packages that use it
and of `tokens/`; nothing written in the worktree nor in the repository. For a trial, copy
`armorer/` into your own folder, `/home/andreaaazo/.claude/jobs/3a4ad90d/tmp/critic`, and run
`MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/3a4ad90d/tmp/critic mise exec -- go test -count=1 ./internal/dtcg/`
from the copy.

## Reply

- Given: the uncommitted diff on `123ed705`, the design report with its draft `stroke.diff`, and the bar. Not given: any verdict of the author. I did not run the root `task check` or `task generate:check`. I read ADR 0023 and the register, but opened no other ADR. Of the design's trials I did not rerun the 20,000 random texts.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

**Result: no blocking or important finding, one minor.**

What `.ai-docs/code/internal/dtcg.md` says the change does:
- The reader takes a sixth type, `strokeStyle`, as one of eight names.
- An object is `Unsupported`; any other text is `InvalidValue`.
- `readToken` reads it, not `readValue`.
- Aliases follow the existing type rule.
- The suite counts become 60 and 87 of 147, and 19 of 103.

The code does each of these.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The doc states as today's fact something that is not true yet: "The eight names of a line enter together, though our files use `dashed` alone". No token file in `tokens/` holds a `strokeStyle`; `dashed` is only in the signed files kept under `.ai-docs/reports/systems/`, and enters with increment 3. `.ai-docs/README.md`, "Writing", asks for "Only the facts of today". It also sits badly with the doc's own open point, which says a ninth name goes unseen "until a file of tokens uses it". Nothing breaks. Fix: "though the signed files use `dashed` alone, and none is in `tokens/` yet". | minor | `/home/andreaaazo/Dev/monad/.claude/worktrees/stroke-style-reader/armorer/.ai-docs/code/internal/dtcg.md:89`. From `armorer/`, `find tokens -name '*.tokens.json' \| xargs grep -l strokeStyle` prints nothing. `.ai-docs/topics/design/space.md` also says "none is in `tokens/` yet". | verified | a file in `tokens/` with a `strokeStyle` |

**More or less than was agreed**
- Code: `read.go` and `tokens.go` have the same changed lines as the draft. `value.go` differs only in the wording of the comment on `Value`, which keeps the sentence already on the base.
- Tests: more than agreed, all useful. There are four more refusals (`"dashed "`, `"{two"`, `{}`, `1`), and two more lines in the alias test, so a constant result cannot pass it.
- Docs: the plan named `.ai-docs/topics/design.md`. The line now lives in `.ai-docs/topics/design/space.md`, and that is the one updated. `design.md` has no `strokeStyle` left to correct.

**Runner-up:** split `readValue` and read the line there, as the other types are read. That would keep one place for "text or alias", where `readToken` now calls `cutBraces` before `readAlias` calls it again. It would also be ready for `border`, whose style is a line. It loses today because no type we read contains a line, so the split would serve nothing present (principle 10). The doc records when to revisit it.

**Right as it is** (trials in the scratch copy)
- **Tests:** `internal/...`, `tokens/` and `cmd/...` pass, `go vet ./...` is clean, and golangci-lint 2.16.0 with the shared configuration gives 0 issues on `internal/dtcg`.
- **The eight names:** they match the format text at `882ebd67` and the enum of the official schema, in the same order.
- **The refused object:** "Fallbacks" speaks of "displaying or exporting", as the doc says, so refusing it in a reader is sound.
- **G1, the signed line resolves:** I laid the signed space files over a copy of `tokens/` and loaded them with this reader. `edge.off` is `Dashed` in 30 of 30 views, so "the signed files load" in `space.md` is true of the reader.
- **Faults planted one at a time:** I broke each case of `readStrokeStyle`, the alias condition and the case in `readToken`, two of the constants, the list, the `kind` method and the type name. All were caught but one.
- **The one not caught:** a ninth name, `dash`, in the list. The doc states this under "Open points" and the design accepted it. Dropping the kind check in `isReference` also goes unseen, but that is older code and already listed there.
- **Suite rows:** 19 changed. My recount gives 60 invalid fixtures on their own fault, 87 `Unsupported`, and 19 valid ones accepted, as the doc says. `stroke-dashArray-ref-wrong-type` now ends on `number`; its file does declare a `number` token, which is refused before any value is read, so the row is honest.
- **Lint claim:** with the case put in `readValue`, the lint says "cyclomatic complexity for function readValue is 11, max is 10", as the doc says.
- **Silent misreading by consumers:** `css` and `ramp` return an error for a value that is no colour. `contrast` leaves it out of its colours, then refuses the path if a pair names it. A line is never read as black.
- **Aliases:** a line that names a size, and a size that names a line, are both `TypeMismatch`, each with its test.
- **Doors, data, security:** internal package, no kept data, no published name, no new dependency; one revert undoes it.
- **Form:** `git diff --check` is clean, `AGENTS.md` equals `CLAUDE.md`, the code has only doc comments, and the doc is under 300 lines.

I wrote nothing in the worktree. My trials are in `/home/andreaaazo/.claude/jobs/3a4ad90d/tmp/critic`.

Verdict by the scale of the checklist: **ready**, with the one minor finding listed.
