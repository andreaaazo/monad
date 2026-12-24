<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the change mark role, 2026-12-24: the trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-change-mark-role.md`. It holds, word for word, the brief and the reply of the mutation trial, but for the paths of the machine: `<worktree>` is the worktree of the work, `<trial>` a scratch folder. The verdicts are in the report.

## Brief M

You run a mutation trial on a change that is not committed yet. You change nothing in the working tree.

The work: the uncommitted diff of the git worktree `<worktree>` (`git -C <that path> diff`). It adds a colour role to a design system kept as data, widens the meaning of another, and changes two tests.

Read first, in `armorer/` of that worktree: CLAUDE.md, .ai-docs/principles.md (principle 4), "Tests" and "Design system" of .claude/skills/revisiona/checklist.md, .ai-docs/code/tokens.md, .ai-docs/decisions/0061-*.md, then the diff.

Do:

1. Copy `armorer/` whole (`cp -a`) into a new folder under `<trial>`. Work only there; one fresh copy, or one restored and checked, for each fault.
2. Make four to six small faults, one at a time, in what the diff touches: a value changed, a condition inverted, an element left out. Choose those you think most likely to happen in real use and least likely to be seen, in the data, in the changed tests and in the changelog. After a fault in the data, write the generated files again as `task generate` does (`go run ./cmd/generate tokens generated/neutral.tokens.json`, then `generated/armorer.css`), unless the fault is in a generated file.
3. For each, run the unit tests. From `armorer/` of the worktree: `mise exec -- go -C <your copy> test ./tokens ./cmd/generate ./internal/...`. Run one control with no fault first: it must pass.
4. Then compare each sentence that the diff changes in .ai-docs/ and CHANGELOG.md with what the code and the data do, and count again each number it changes.

Return, in under 500 words: a table with each fault (file, the exact edit), the tests that failed or "survived"; for each survivor, whether a test at this level could catch it, and which; then each sentence or number of the docs that is wrong, with the command that shows it. Evidence that anyone can rerun, no opinion. No WebFetch, no long test, nothing written outside your folder, no git command that writes.

### Reply M

**Mutation trial, change-mark-role: 6 faults, 3 caught, 3 survived. One doc sentence is imprecise; every changed number is right.**

The control passed, and so did a control with the files generated again. The browser tests ran. The worktree is unchanged (`diff -r` against my copy). Copies and logs are in `<trial>/<id>`; rerun with `run.sh <id>` there.

| # | Fault | Result |
| --- | --- | --- |
| f1 | `theme/light` and `theme/dark`: `mark.change` → `{color.text.primary}` (same colour), regenerated | `TestTokensAreTheSignedOnes` |
| f2 | both themes: the words of `border.structure` back to "Evidence structure only: …", regenerated | **survived** |
| f3 | `CHANGELOG.md`: `color.border.structure` taken out of "Added", still under "Changed" | `TestChangelogNamesTheRoles` |
| f4 | `CHANGELOG.md`, "Changed": `color.border.structure` → `color.border.structural` | **survived** |
| f5 | `tokens_test.go:231`: `words("dark")` → `words("light")` | **survived** |
| f6 | `contrast.json`: `surface.pressed` taken out of the `border.structure` rule | `TestPairsAreTheSignedOnes`, 6 views |

**Survivors**

- **f2:** a unit test could catch it only with the signed words as a literal. `code/tokens.md` ("What no test holds") and the design (line 110) leave this to the review. With the old words in dark alone, `TestRolesMeanTheSameInBothThemes` fails (x1).
- **f4:** a unit test can catch it.
  - `code/tokens.md` admits this price. The new skip of "Changed" causes it: with the skip removed, `TestChangelogNamesTheRoles` refuses `structural` (x2).
  - Both can be held. I tried a test that wants each `color.…` name in the changelog to be a key of `changelogNames(t)`. It passes on the control (x3) and fails on f4 (x4) and on f3 (x5).
- **f5:** a unit test can catch it.
  - `TestRolesMeanTheSameInBothThemes` has no seeded case. With f5 and the old words in dark alone, every test passes (f5b).
  - What would catch it: the comparison in a function of its own, given two literal maps, as `TestNewestReleaseSaysWhichNamesStand` does for `namesThatStand`. I did not try this one.

The new skip is itself held: without it, `TestNewestReleaseSaysWhichNamesStand` fails, while `TestChangelogNamesTheRoles` lets f3 pass (f3b).

**Docs: one sentence imprecise**

- `topics/design/motion.md`, "Open points": "falls back to the ink of the text, the same colour **in light**". It is the same colour in dark and in Brand too, so a test in dark would not see the missing role either.
  - Shown in the pinned browser, on the sheet without `--color-mark-change`: `chrome-headless-shell --no-sandbox --dump-dom file://…/trial/css/p.html`. Border and text are both `oklch(0.2 0.0121 278.34)` in light, and both `oklch(0.95 0.0055 312.81)` in dark and in Brand.
  - "`border-left-color` alone" is right: the shorthand gives `none 0px`.

**Counted again, all right**

| Number | How |
| --- | --- |
| 38 rules | `jq '.rules\|length' tokens/contrast.json` |
| 93 signed rows | the rows of `signedPairs()`; the grounds in `contrast.json` give 93 too |
| 546 measures, 273 signed values, lowest 50.71 | `go -C …/trial/count test -v -run TestZZCount ./tokens` |
| 210 of 273 change without the rounding (9 of the 12 new) | the same, `-run TestZZExact` |
| 31 roles, 30 for Brand | the `--color-` names in `armorer.css`: 31 distinct, 30 in the Brand block (lines 66–100) |
| 261 pairs in the old report, 12 in the motion one | `matrix.json` has 261 entries; the motion report's table holds the 12 new ones |

The other changed sentences agree with the data and the code:

- the two about "Changed" in `code/tokens.md` (f3, f4);
- "Its values are the same" in the changelog (`git show HEAD:` gives the same aliases);
- "ADR 0047" in the design and in its review.

**Not run:** the fast checks and lint.
