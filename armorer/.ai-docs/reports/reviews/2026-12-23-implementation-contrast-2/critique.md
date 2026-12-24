<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the contrast, increment 2, 2026-12-23: the trial

A part of `.ai-docs/reports/reviews/2026-12-23-implementation-contrast-2.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report.

## Brief M

You run a mutation trial on a Go change with its data. You judge whether its tests catch faults; you do not fix anything.

Read first, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/contrast-pairs (read only: never write there, nor in /home/andreaaazo/Dev/monad): `armorer/CLAUDE.md`, "Subagents" of `armorer/.ai-docs/critique.md`, Choices 2 to 5 and increment 2 of the "Plan" of `armorer/.ai-docs/reports/designs/2026-12-23-contrast.md` (if it is not in the worktree, the same path under /home/andreaaazo/Dev/monad), findings 1, 2, 4, 5, 8 and 13 of `armorer/.ai-docs/reports/reviews/2026-12-23-design-contrast.md` (same place), then the change, not committed yet: `git status --short`, `git diff HEAD -- armorer`, with the new files `armorer/internal/contrast/{least,least_test,pairs,pairs_test}.go`, `armorer/tokens/{contrast.json,contrast.schema.json,contrast_test.go,schema_test.go}`. The docs in `armorer/.ai-docs/` are being written while you work: do not judge them. The table of the least contrast by size and weight comes from https://readtech.org/ARC/tests/visual-readability-contrast/, and the second copy, in `least_test.go`, holds the marks of the page itself: take it as right.

What it promises.
- `contrast.ReadPairs(content)` decodes the file of the pairs. It refuses an unknown or repeated member, and each absence that would let a pair pass: of the least contrast of what is no text, of the rules, of a ground, of a known use; and a size or a weight on what is no text.
- `(*Pairs).Measure(input, tokens)` gives, in the order of the file, each pair the rules name for that input: a rule with no `when` is for every input; one with `when` is for the inputs that match an entry of it whole. It refuses an input that leaves out a choice a rule names, a path that names no token, a color outside sRGB, a text that no contrast makes fit to read, and a pair given twice. Lc is not rounded. The tokens are those the resolver gives for the same input: to pass others is the fault of the caller.
- The least contrast of a text comes from its size and weight: between two sizes of the table, the row of the smaller one. A `body` text whose cell is under 75 gains 15 and is never under 75; a `spot` text needs 20 less, never under 30; any text larger than 36 px has 90 as its most, `spot` included, on purpose. A cell with no number is refused for every use, `spot` included, on purpose.
- `(*Pair).Holds()` is true from the least to the most, both included, whichever of the two colors is lighter.
- `tokens/contrast.json` holds the signed pairs, `tokens/contrast.schema.json` its form, and the tests of `tokens/` hold every pair of the six views to its contrast, and every role to at least one pair.

Your scratch copies, ready and your own: /home/andreaaazo/.claude/jobs/d274d06a/tmp/trial/work to change, and /home/andreaaazo/.claude/jobs/d274d06a/tmp/trial/clean to restore from (each is the content of `armorer/`). Write nowhere else, /dev/shm and /tmp included. In the first:
- `export MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/d274d06a/tmp/trial`, for your process only: never `mise trust`, never a global setting.
- the unit tests: `mise exec -- go test -count=1 -shuffle=on ./cmd/... ./internal/... ./tokens`, from that folder (a few seconds). `./fonts` is left out: it asks git for the repository, and the copy is none.

Make six small faults of your own choice, one at a time, each from the clean base, in the code, the data or the schema of the change (never in its tests). The author already changed alone each constant, cell and size of the table by one, each comparison, condition, message and JSON name of `least.go` and `pairs.go` (331 faults, all caught), and each value and member of `contrast.json` and `contrast.schema.json` (deleted, or moved by one; the only two not caught are the 100 and 900 of `weight`, which `multipleOf` makes redundant), so do not repeat that: prefer subtle faults that keep every constant and check in place, such as an order that changes, a check moved after another, a value taken from the wrong rule or shared between two, a result that is wrong only for some input, a fault that shows only with several rules, several entries of `when` or several grounds, a part of the data moved from one rule to another. Each must be a plausible mistake of a person, must compile, and must change what the code does for some input: show that input for each survivor.

Limits, from the user. Never open code, tests or data of `apca-w3` or of `Myndex/SAPC-APCA`, at their origin or in any copy. Never open `~/.cache/armorer-research` or `~/snap/chromium/common`. Under `armorer/.ai-docs/reports/**/source/` never open or run a `.mjs`, `.js`, `.py` or `.html` file, and leave those extensions out of every search. Never read `../assets/` nor old session transcripts. No web at all, no commit, no push, no privilege raised. Run nothing long, no `task check`. Independent commands may run at the same time. Stop when the six are done.

Return, in under 500 words, a table: the number (M1 to M6), the fault word for word (file, before, after), and the first test that failed with its message, or "survived". Then, for each survivor, the smallest input that shows the wrong behaviour, what the code then does, and one line on whether a user of the package would really be harmed. Then anything you saw in the unmutated change that goes against what it promises, with the input that shows it. Report what you saw, what goes against the change included.

## Reply M

Six faults run, each from the clean base: **5 survived, 1 was caught**. The unmutated base passes. `work` is restored, equal to `clean`.

| # | Fault | Result |
| --- | --- | --- |
| M1 | `pairs.go`, `ReadPairs`. Before: `if err != nil { return nil, err }` inside the loop, after `err = pairs.Rules[index].check()`. After: the same `if`, after the loop | survived |
| M2 | `pairs.go`, `(*Rule).measure`. Before: `if err != nil { return nil, err }` just after `ground, err = shown(path, colors)`. After: the same `if`, after the loop over `rule.On` | survived |
| M3 | `pairs.go`, `Measure`. Added after the loop that appends: `slices.SortStableFunc(measured, func(one, other Pair) int { return cmp.Compare(one.Token, other.Token) })`, and the import of `cmp` | survived |
| M4 | `pairs.go`, `Measure`. Before: `slices.Contains(measured[:index], pair)`. After: `slices.ContainsFunc(measured[:index], func(earlier Pair) bool { return earlier.Token == pair.Token && earlier.Ground == pair.Ground && earlier.Use == pair.Use })` | survived |
| M5 | `pairs.go`, `measure`. Before: `Lc: Lc(shape, ground)`. After: `Lc: math.Round(Lc(shape, ground)*1000) / 1000` | `TestPairsAreTheSignedOnes/light_evidence`: "measured, not signed: [{Token:color.text.secondary Ground:color.surface.page … Lc:85.5 …" (signed 85.4) |
| M6 | `contrast.schema.json`, `pattern` of `token` only. Before: `^color(\\.[a-z0-9]+)+(\\.\\$root)?$`. After: `^color(.[a-z0-9]+)+(\\.\\$root)?$` | survived |

**Survivors** (tokens of `someTokens()`)
- **M1:** `{"nontext":45,"rules":[{"token":"sheet","use":"nontext"},{"on":["sheet"],"token":"ink","use":"nontext"}]}`
  - It is read with no error, and `Measure` gives one pair: the first rule vanishes. An unknown use placed first is also read, and judged as text.
  - Harm: real for a caller that does not run the schema. In the tests the faulty rule is always the last or the only one.
- **M2:** token `sheet`, `On: {"shet", "night"}`, `Nontext`.
  - It gives two pairs and no error. `shet` is measured as black: Lc -107.9, holds. `neon` placed first does the same.
  - Harm: real, the worst of the six: a mistyped ground passes. In the tests the bad ground is last or alone.
- **M3:** rules `sheet` on `ink`, then `ink` on `sheet`.
  - It gives `ink` first.
  - Harm: small; the order is promised, but no verdict changes. The order fixture is already alphabetical by token, and `onlyIn` ignores order.
- **M4:** `ink` on `sheet` as `text`, at 18/600 and at 24/400.
  - It is refused as "pair measured twice"; the clean code gives both pairs.
  - Harm: moderate but loud: a valid file is refused. No rule of today's file does this.
- **M6:** `"token": "color/text/primary"`, or `"colorful"`.
  - The schema takes it.
  - Harm: almost none; an editor stays silent, but by the code `Measure` refuses a path that names no token.

**M5 was caught by luck of the data.** `internal/contrast` alone passes with it: 44.991 rounded to three decimals is still 44.991. Only signed values that lie next to a rounding edge (85.4) caught it.

**In the unmutated change**
1. `"size":0,"weight":0` on a `nontext` rule is read with no error, though a size there should be refused. The code cannot tell 0 from absent. Harmless, and by reading the schema refuses it.
2. A rule whose `when` does not match is not checked. With `when` `[{"mode":"night"}]`, 17 px and ground `shet`, the input `{"mode":"day"}` gives 0 pairs and no error. The faults show only for an input that matches.
3. A mistyped value in `when` (`{"mode":"nihgt"}`) drops the pair in silence. The design names this risk; only the schema stops it.
4. Text at 48 px, weight 100 has least 90 and most 90, so only Lc of exactly 90 holds. It follows the rules as written, but it is not refused as unfit.

By reading only, not run: `TestMeasureRefusesAnInputThatLeavesOutAChoice` uses only `when` entries with one member, so a missing choice inside an entry of two is untested.
