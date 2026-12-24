<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the contrast, increment 3, 2026-12-24: the trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-contrast.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report.

## Brief M

You run a mutation trial on a Go change with its data. You judge whether its tests catch faults; you do not fix anything.

Read first, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/role-orders (read only: never write there, nor in /home/andreaaazo/Dev/monad): `armorer/CLAUDE.md`, "Subagents" of `armorer/.ai-docs/critique.md`, Choice 7, "Tests" and increment 3 of the "Plan" of `armorer/.ai-docs/reports/designs/2026-12-23-contrast.md`, findings 2, 12 and 13 of `armorer/.ai-docs/reports/reviews/2026-12-23-design-contrast.md`, then the change, not committed yet: `git status --short`, `git diff HEAD -- armorer`, with the new files `armorer/internal/contrast/{orders,orders_test}.go`, `armorer/tokens/{constraints.json,constraints.schema.json,constraints_test.go}`. The docs in `armorer/.ai-docs/` are being written while you work: do not judge them.

What it promises.
- `contrast.ReadConstraints(content)` decodes the file of the constraints. It refuses an unknown or repeated member, and, by its place in the file, each absence that would let a gap pass: of either list, of a ground, of a least gap above 0, of a second token.
- `(*Constraints).Measure(tokens)` gives, in the order of the file, first the gaps of `distinct` (any two tokens of a group, their difference in OKLCH lightness), then those of `fainter` (each token with the next one: the contrast lost on the ground, below 0 when the second is the stronger). It refuses a path that names no token, a color outside sRGB, and a gap given twice, whatever its least. Nothing is rounded.
- `(Gap).Holds()` is true when the gap is at least its least, with a tolerance of 1e-9.
- `tokens/constraints.json` holds the signed orders, `tokens/constraints.schema.json` its form, and the tests of `tokens/` hold every gap in the six views. Each seeded fault of `TestSeededFaultsAreRefused` changes one token in memory, and exactly the named pairs and gaps are refused.
- `TestRolesKeepTheOrderTheirDescriptionsSay` lost its three pairs of `data.series`, since the constraints hold them, and keeps the others.

Your scratch copies, ready and your own: /home/andreaaazo/.claude/jobs/994c7728/tmp/agent/work to change, and /home/andreaaazo/.claude/jobs/994c7728/tmp/agent/clean to restore from (each is the content of `armorer/`). Write nowhere else, /dev/shm and /tmp included. In the first:
- `export MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/994c7728/tmp/agent`, for your process only: never `mise trust`, never a global setting.
- the unit tests: `mise exec -- go test -count=1 -shuffle=on ./cmd/... ./internal/... ./tokens`, from that folder (a few seconds). `./fonts` is left out: it asks git for the repository, and the copy is none. Run them once on the clean base first, and say that it passes.

Make six small faults of your own choice, one at a time, each from the clean base, in the code, the data or the schema of the change (never in its tests). The author already changed alone each constant, comparison, condition, message and JSON name of `orders.go`, the rounding of each measure, and each value and member of the two JSON files (deleted, moved by one, lists reversed), with near variants of the three patterns, so do not repeat that: prefer subtle faults that keep every constant and check in place, such as an order that changes, a check moved after another, a value taken from the wrong group or shared between two, a result that is wrong only for some input, a fault that shows only with several groups or several tokens, a part of the data moved from one group to another. `internal/contrast/pairs.go` changed too: its map of the colors moved to a function that both use. Each fault must be a plausible mistake of a person, must compile, and must change what the code does for some input: show that input for each survivor.

Limits, from the user. Never open code, tests or data of `apca-w3` or of `Myndex/SAPC-APCA`, at their origin or in any copy. Never open `~/.cache/armorer-research` or `~/snap/chromium/common`. Under `armorer/.ai-docs/reports/**/source/` never open or run a `.mjs`, `.js`, `.py` or `.html` file, and leave those extensions out of every search. Never read `../assets/` nor old session transcripts. No web at all, no commit, no push, no privilege raised. Run nothing long, no `task check`. Independent commands may run at the same time. Stop when the six are done.

Return, in under 500 words, a table: the number (M1 to M6), the fault word for word (file, before, after), and the first test that failed with its message, or "survived". Then, for each survivor, the smallest input that shows the wrong behaviour, what the code then does, and one line on whether a user of the package would really be harmed. Then anything you saw in the unmutated change that goes against what it promises, with the input that shows it. Report what you saw, what goes against the change included.

## Reply M

The clean base passes (6 packages). Of six faults, 3 were killed and 3 survived. M2 and M3 are real holes; M5 is harmless. The unmutated change also breaks one promise (below).

M1 to M5 are in `internal/contrast/orders.go`, M6 in `tokens/constraints.schema.json`.

| # | Fault: before → after | Result |
| --- | --- | --- |
| M1 | `Fainter.measure`: `if index > 0 {` → `if before != 0 {` | `TestMeasureGivesEachGap`: "got […]" lacks `coal to ash on night` |
| M2 | `Fainter.measure`: `size := math.Abs(Lc(shape, ground))` → `size := Lc(shape, ground)`, then `if colors[constraint.On].Lightness < 0.5 { size = -size }` | survived |
| M3 | `Distinct.measure`: `math.Abs(colors[earlier].Lightness - colors[path].Lightness)` → `math.Hypot(` that same difference`, colors[earlier].Chroma-colors[path].Chroma)` | survived |
| M4 | `Fainter.measure`: `before := 0.0` → `before := math.Inf(1)`; `before = size` → `before = min(before, size)` | `TestSeededFaultsAreRefused/the_first_series_as_the_faintest`: refused 1→2, 2→3 and 3→4, want 1→2 alone |
| M5 | `Measure`: the `gap.repeats` check on `gaps[:index]` after both loops → the same check inside each loop, on each gap of `ofConstraint` against `gaps`, before the append | survived |
| M6 | `fainter` › `tokens`: `"items": {…}` → `"items": [{…}]`, so only the first token is checked | `TestConstraintsSchemaDescribesEveryMember`: "the members are […]" lacks `/fainter/*/tokens/*` |

**Survivors** (colours from `greys()`)
- **M2:** ground `ash` (0.6), tokens `sheet` (1), `coal` (0.3), least 8.
  - Clean: 41.15, holds. Mutant: −103.65, refused. With the tokens reversed, the clean code refuses −41.15 and the mutant holds 103.65.
  - Harm: real, but only on a mid-tone ground with tokens on both sides of it. Every tested ground is black, white or the page.
- **M3:** two tokens at lightness 0.6, one grey, one with chroma 0.1 and hue 300, least 0.04.
  - Clean: 0, refused. Mutant: 0.1, holds.
  - Harm: real. Two states of equal lightness pass as apart. The unit greys have no chroma, and in the real tokens it changes no rounded gap.
- **M5:** one `fainter` group `coal, ash, coal, ash` on `sheet`.
  - Clean: `pair measured twice: "coal"`. Mutant: three gaps, no error.
  - Harm: none in practice. A pair repeated inside one group always leaves a gap of 0 or less, which `Holds` refuses unless the least is 1e-9 or under. The schema also refuses a repeated token.

**Weak spots behind two kills**
- M4 passes all of `internal/contrast`: no unit case there has three tokens with an inversion in the middle.
- M6 is seen only by the description test, because each malformed token in the schema cases sits first in its list.

**Unmutated change against its promise**
1. **A distinct gap given twice is accepted when its tokens are reversed.**
   - Input: `"distinct":[{"least":0.04,"tokens":["coal","ash"]},{"least":0.2,"tokens":["ash","coal"]}]`, with any valid `fainter`.
   - `ReadConstraints` and `Measure` give no error, and the 0.3 gap comes back twice, with two different leasts. `repeats` compares `From` and `To` in order, but a distance has none.
   - Both leasts are still enforced, so nothing passes wrongly. No test covers it.
2. **A least of 1e-9 or under lets equal colours pass.** `{"least":1e-9,"tokens":["ash","twin"]}` with two identical colours is read and holds; at 1.1e-9 it is refused. By its text the schema takes it too (`exclusiveMinimum: 0`; not run). Unlikely in practice.

**State:** `work` is restored, identical to `clean`, and passes again. The worktree's `internal/` and `tokens/` still match `clean`. My first clean run used Go's default cache and temporary folder, outside the scratch copies; every later run stayed inside `work`.
