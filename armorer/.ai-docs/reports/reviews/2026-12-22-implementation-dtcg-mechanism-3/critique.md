<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the DTCG mechanism, increment 3, 2026-12-22: the trial

A part of `.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism-3.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report.

## Brief M

You run a mutation trial on a small new Go package. You judge whether its tests catch faults; you do not fix anything.

Read first, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/dtcg-reader (read only: never write there, nor in /home/andreaaazo/Dev/monad): `armorer/CLAUDE.md`, "Subagents" of `armorer/.ai-docs/critique.md`, "Choices" 1 to 5 of `armorer/.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md` with the table of findings of `armorer/.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`, then the package `armorer/internal/dtcg/` (not committed yet): its code, its tests, `testdata/dtcg-2025.10.expected.json`.

What it promises. `Load(dir, name)` reads a DTCG 2025.10 resolver document and the token files it names, all inside `dir`, and refuses each fault with an `*Error` of one kind, whatever is outside the subset as `Unsupported` with its name. `Resolve(input)` merges the sets, then the chosen contexts, in the order of the document, refuses a token that is also a group, follows the aliases after the merge, and returns the tokens sorted by path. When a file has several faults, the structure is named first, then what is unsupported, then the rest.

Your scratch copy, ready and your own: /home/andreaaazo/.claude/jobs/30bb1fa2/tmp/trial/armorer (keep a clean second copy beside it to restore from, inside /home/andreaaazo/.claude/jobs/30bb1fa2/tmp/trial). In it:
- `export MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/30bb1fa2/tmp/trial`, for your process only: never `mise trust`, never a global setting.
- the unit tests: `mise exec -- go test -count=1 -shuffle=on ./...`, from that folder (under two seconds).

Make six small faults of your own choice, one at a time, each from the clean base, in the code of the package (never in its tests). The author already removed each single check, one after the other, and saw a test fail, so do not repeat that: prefer subtle faults that keep every check in place, such as an order that changes, a boundary, a value taken from the wrong place, a result that is wrong only for some input, a path or a file named wrongly in an error, state shared between two calls. Each must be a plausible mistake of a person, must compile, and must change what the package does for some input: show that input for each survivor.

Run nothing long, no `task check`, no WebFetch. Independent commands may run at the same time. Stop when the six are done.

Return, in under 500 words, a table: the number (M1 to M6), the fault word for word (file, before, after), and the first test that failed with its message, or "survived". Then, for each survivor, the smallest input that shows the wrong behaviour, what the package then does, and one line on whether a user of the package would really be harmed. Then anything you saw in the unmutated package that goes against what it promises, with the input that shows it. Report what you saw, what goes against the change included.

## Reply M

**Mutation trial of `armorer/internal/dtcg`: 1 of 6 faults caught, 5 survived.** The clean base passes, and every mutant compiles and passes `go vet`.

| # | File: before → after | Result |
| --- | --- | --- |
| M1 | `tokens.go`, `readString`: `text, err := jsontext.AppendUnquote(nil, value)`, `return string(text), err == nil` → `return string(value[1 : len(value)-1]), true` | survived |
| M2 | `resolve.go`: `Kind: MissingTarget, File: current.file` → `File: merged[start].file` | survived |
| M3 | `open.go`: `return readTokenFile(name, content)` → `readTokenFile(path.Base(name), content)`, plus the import | survived |
| M4 | `dtcg.go`: `files := slices.Clone(document.sets)` → `files := document.sets` | survived |
| M5 | `resolve.go`: `if first >= 0 {` → `if first > 0 {` | `TestSuiteFixturesEndAsExpected/format/negative/references/self-reference.json`: `panic: test timed out after 15s` (my `-timeout`; an endless loop) |
| M6 | `color.go`, `readAlias`: `return target` → `return strings.TrimSpace(target)` | survived |

**Survivors**

- **M1:** `"$description":"The \"loud\" red"` keeps its backslashes. With a token `"caf\u00e9"`, the alias `"{caf\u00e9}"` gives `MissingTarget`. Harm: yes, wrong text in silence and a valid file refused.
- **M2:** `first.json` `{"a": alias b}`, `second.json` `{"b": alias missing}`. It says `MissingTarget in first.json at b`; the clean code says `second.json`. Harm: yes, it sends the user to the wrong file. In the present test both aliases sit in `first.json`.
- **M3:** source `generated/neutral.json` holding `{"red": alias missing}`. The error names `neutral.json`, without its folder. Harm: mild, but ambiguous when two folders hold the same file name. The nested-folder test covers success only.
- **M4:** three sets of one file each (`len 3, cap 4`), with `theme` light or dark, resolved by two goroutines on one `Document`. About 9% of 200,000 calls each returned the other theme's colour, with no error; the clean code gave 0. Harm: only for parallel callers, since one call after another stays right. The package does not say whether parallel use is allowed.
- **M6:** `{"red": …, "role": alias "{ red }"}` is accepted as an alias of `red`; the clean code gives `MissingTarget`. A token really named `" red "` can no longer be reached. Harm: yes, an invalid file passes in silence, against the design's "a space inside braces is a part of a name".

**M5, a thin catch:** with that one fixture skipped, every other test passes. The suite checks only the kind, and for `a → b → a` the mutant reports `b: b -> a -> b` where the clean code reports `a: a -> b -> a`. No test of the package's own has a cycle that begins at the first token followed.

**In the unmutated package**

1. **A malformed reference in the order is accepted (goes against the promise).** `"resolutionOrder":[{"$ref":"#/sets/base"},{"$ref":"//"}]` loads; `"?"` and `"//user@"` do too.
   - `Modifiers()` then returns a modifier with no name and no contexts, and `Resolve(nil)` fails with `MissingInput in colors.resolver.json`, naming nothing.
   - As a source, `"//"` and `"?"` are rightly `InvalidReference`.
   - Cause: `parseReference` returns an empty `reference`, and `checkOrdered` has no case for it.
2. **Minor:** `{"a":{"$value":{"$ref":"#/b"}}}`, with no type, gives `MissingType`, not `Unsupported` `$ref`, though unsupported should be named before the rest.
3. **Minor:** `"base.json?"` and `"base.json/"` are read as `base.json`, while `"base.json?x"` is refused.
4. **Trivial:** lightness `-0`, and `-1e-999`, are accepted and returned as `-0`.

**State:** I wrote nothing in the worktree. Its docs (`CLAUDE.md`, `AGENTS.md`, `.ai-docs/`) changed while I worked, by someone else; `internal/` is still identical to my base. The scratch copy is restored.
