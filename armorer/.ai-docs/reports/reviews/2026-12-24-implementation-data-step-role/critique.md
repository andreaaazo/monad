<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the data step role, 2026-12-24: the trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-data-step-role.md`. It holds, word for word, the brief and the reply of the mutation trial, but for the paths of the machine: `<worktree>` is the worktree of the work, `<trial>` a scratch folder. The verdicts are in the report.

## Brief M

You run a mutation trial on a change that is not committed yet. You change nothing in the working tree.

The work: the uncommitted diff of the git worktree `<worktree>` (`git diff HEAD` there; the same text is in `<trial>/change.diff`). It adds a colour role to a design system kept as data, with its rule of contrast and a least gap from another role, changes the tables and one helper of the tests, and moves a section of a doc into a file of its own.

Read first, in `armorer/` of that worktree: CLAUDE.md, .ai-docs/principles.md (principle 4), "Tests" and "Design system" of .claude/skills/revisiona/checklist.md, .ai-docs/code/tokens.md with .ai-docs/code/tokens/tests.md, .ai-docs/decisions/0105-*.md, then the diff.

Do:

1. Copy `armorer/` of the worktree whole (`cp -a`) into new folders under `<trial>/`. Work only there; one fresh copy, or one restored and checked, for each fault.
2. Make four to six small faults, one at a time, in what the diff touches: a value changed, a condition inverted, an element left out. Choose those you think most likely to happen in real use and least likely to be seen, in the data, in the changed tests and in the changelog. After a fault in the data, write the generated files again as `task generate` does (`go run ./cmd/generate tokens generated/neutral.tokens.json`, then `generated/armorer.css`, each printed to standard output), unless the fault is in a generated file.
3. For each, run the unit tests. From `armorer/` of the worktree: `mise exec -- go -C <your copy> test -count=1 ./tokens ./cmd/generate ./internal/...`. Run one control with no fault first: it must pass.
4. Then compare each sentence that the diff changes in .ai-docs/ and CHANGELOG.md with what the code and the data do, and count again each number it changes. For the section that moved, compare the text of `git show HEAD:armorer/.ai-docs/code/tokens.md` with the new file: name each line that was lost or changed. Look for links in .ai-docs/, .claude/, CLAUDE.md and README.md that still send a reader to the old place.

Return, in under 500 words: a table with each fault (file, the exact edit), the tests that failed or "survived"; for each survivor, whether a test at this level could catch it, and which; then each sentence, number or link of the docs that is wrong, with the command that shows it. Evidence that anyone can rerun, no opinion. No WebFetch, no long test, nothing written outside your folder, no git command that writes.

### Reply M

**Result:** the control passes. Of six main faults, three survived, and so did variant 6b. Two doc sentences are wrong, and one link is out of date.

`T=<trial>/mut`, `W=<worktree>/armorer`. Rerun the faults with `python3 -I $T/run.py $T $W`. It holds each exact edit, makes a fresh copy per fault and regenerates after data faults. The working tree still matches `change.diff`.

| # | Fault | Failed |
| --- | --- | --- |
| 0 | none | none |
| 1 | `theme/light` and `theme/dark`: step `$value` → `{color.text.primary}` (same colours, against ADR 0105) | `TestTokensAreTheSignedOnes` |
| 2 | `constraints.json`: step gap `on` page → `color.surface.raised` | `TestGapsAreTheSignedOnes` |
| 3 | both themes: step words "and, on a page, the line" → "and the line" | **survived** |
| 3b | the same, dark only | `TestRolesMeanTheSameInBothThemes` |
| 4 | `contrast_test.go`: the `if place < 0 {…}` block of `recolor` removed | **survived** |
| 5 | `CHANGELOG.md`: `color.data.step` moved from "data" to "marks" | **survived** |
| 6 | `contrast.json`: `color.surface.raised` left out of the step's rule | `TestPairsAreTheSignedOnes` |
| 6b | 6, plus its `signedPairs` row removed | **survived** |

**Could a unit test catch the survivors?**

- **3:** only with the signed words as a literal in `tokens_test.go`. `tests.md` leaves this to review ("the meaning of a role changed in both themes").
- **4:** not as written, because `t.Fatalf` ends the test that would check it. It could if the lookup returned "not found" and a test asked for an absent path.
- **5:** yes, in `tokens_test.go`: each group line of "Added" names only roles of its category. `TestChangelogNamesTheRoles` reads names, not groups. `tokens.md` admits a near case (a role only in the words of another line).
- **6b:** yes, in `contrast_test.go`: every `color.data.*` role is measured on both page and raised. `TestEveryRoleHasPair` accepts one ground. `tests.md` admits that a row and its value changed together pass.

**Docs that are wrong**

1. `code/tokens/tests.md:76`, "a panic there hid every other test": false. Run `python3 -I $T/panic.py $T $W` (four runs per case, `./tokens` only).
   - Seed names no token, no guard: 31 to 41 of 54 tests still reported; with the guard, 54.
   - Step missing from both themes, no guard: 7 or 8 failures shown; with the guard, 12.
   - So the panic hid some tests, and how many varies by run.
2. `code/tokens.md:12`, "`tests.md` says what each test holds": false for the three changelog tests (`TestChangelogNamesTheRoles`, `TestChangelogSpeaksOfNamesThatStand`, `TestNewestReleaseSaysWhichNamesStand`). They are described only in `tokens.md`, "The changelog". `grep -in changelog .ai-docs/code/tokens/tests.md` gives one line, about `medium`.
3. `topics/design.md:286`, "a test holds each to it (`.ai-docs/code/tokens.md`)": the description of that test moved to `tests.md`. `tokens.md` keeps only the 18 px rule. `grep -n 'code/tokens.md' .ai-docs/topics/design.md`

No other stale link in `.ai-docs/`, `.claude/`, `CLAUDE.md` or `README.md`; dated reports not counted.

**Numbers recounted, all right**

- 39 rules, 95 rows, 93 measures per view, 1116 in all, 9 gaps, 9 seeds, 32 roles.
- 31 colours in Brand; 279 = 261 + 12 + 6 (I recounted the 279 and the 6).
- 215 of 279 change without rounding, five of them the step's.
- Gaps 14.497 and 46.90. A step at 0.21 holds (14.23); 0.22 is refused (13.93).
- Most of these: `cd $W && mise exec -- go -C $T/count test -count=1 -run TestZZ -v ./tokens`

**Moved section:** no text lost, only one blank line at its end. Changed: the lines with 93→95, 1092→1116, 91→93, eight→nine (seeds and gaps) and 31→32 (three places), plus the added sentence of item 1. "Open points" stays in `tokens.md`. Compare `$T/old_tokens.md`, from "## The tests" to "## Open points", with `tests.md`.
