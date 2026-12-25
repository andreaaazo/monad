<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the full palette, 2026-12-25

- Skill: /implementa
- Commit: the default branch at `2bcd9361`, with the commits of the worktree `colour-families` over it.

Words used here: a *family* is one hue with its thirteen steps. The *round* is the number that the chroma and the hue of a step are whole multiples of. A *fault* is a small change made on purpose, to see whether a test fails.

## Agreed

- Increment 1 of `.ai-docs/reports/designs/2026-12-25-full-palette.md`, and nothing of increment 2. The design ships in the same pull request.
- With it, who decided the palette. The user asked in person for a richer one and left the choice, «Non portarmi le tavole scegli tu»; the session `manager-sessioni-claude` chose the ten families and their names, on their delegation. The answers in this report come from that session, on the same delegation.
- Level: normal. A two-way door that reaches the pipeline: no product reads a step, and no role, value or pair of colours changes.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. A second kind of rule, a palette: `Palette`, `Family`, `ReadPalette`, `GeneratePalette`; both kinds end in one `derive` | `internal/ramp/rule.go`, `generate.go` | six tests of `palette_test.go`, new |
| 2 | Done. The round is a multiple, no longer a number of decimals: `ErrRound` in place of `ErrDecimals` | `internal/ramp/ramp.go`, `rule.go`; `tokens/rules/neutral.json` and its schema | `ramp_test.go`, `rule_test.go`, `tokens/neutral_test.go`; the signed table says that no neutral moves |
| 3 | Done. The docs that the plan lists, and the package comment of `internal/ramp`, which it did not list | `.ai-docs/code/internal/ramp.md`, `.ai-docs/code/tokens.md`, `.ai-docs/overview.md`, `ramp.go` | read again by the critic |
| 4 | Done. Who decided: ADR 0130, its row in the register, its row in "Engagement". ADR 0131, the hues of equal series, still waits for the user | `.ai-docs/decisions/`, `.ai-docs/topics/design.md` | a search for "to be confirmed" and "pending" outside the reports |

Doors: two-way, all four.

What differs from the diff of the design, all of it in tests and in the package comment. The new cases came from the faults (a hue past a turn; each absent path of a palette, by its name; a round whose inverse is no whole number) and from the critic (a tie, and the palette of the caller left as it was).

**No command calls the palette yet.** Until increment 2 it is code with no use of today, against the letter of principle 10. The design chose it (Choice 5), since the two in one pull request pass the limit of 1,000 lines; the way out is to revert this one.

## Proof

`source/faults.py` lists each condition, limit, name and message from the added lines of the diff, with the faults written by hand, and plants each one alone in a scratch copy.

| Faults, on the final code | Planted | Caught |
| --- | --- | --- |
| In `internal/ramp` | 138 | 124 |
| In the neutral rule and its schema | 21 | 21 |

`source/faults.txt` is what it said. The 14 that pass:

- 13 change only the words of a refusal. The tests compare the error and what it names; `.ai-docs/code/internal/ramp.md` says that a review reads the words.
- One changes nothing: the greatest round at 0.1001 in place of 0.1. The next whole part of 1 is a ninth, which a test refuses.

Each new test failed at least once this way. The first run had found four faults that no test saw, beside the words: the first three cases above are for them.

**The old check of the round and the new one** read the same 24 values for each of the two members, in the code and in the schema: absent, `null`, 0, negative, whole, half, past the old limit, text, `true`, a list, and ten fractions; in the schema, all but the one the file holds. Both refuse the absent, the `null`, 0, the negative, 2.5, 10, 1,000, the text, `true`, the list, 0.5, 0.2 and a ten-billionth. What only the new one refuses is 1 to 9, the old numbers of decimals. What only the old one refused is what the new one is for, the whole parts of 1 from a billionth to a tenth; and, in the schema alone, 0.03, which goes no whole number of times into 1 and which `New` refuses, as `.ai-docs/code/tokens.md` says.

## Surface

None: no command, no dependency, nothing that runs.

## Rollout

- Nothing is released. After the merge, from `armorer/`: `task generate:check` and `task test:unit`.
- The signal to go back is a red check on `main`.

**For increment 2**: its diff applies over this commit. The old entry of `CHANGELOG.md` on the primitives leaves by hand, and it is the first thing its critic reads, since no test sees it when both stay. The corrected sentence on Delete enters there, accepted by the manager session.

## Checks

- The fast checks and the unit tests, the browser test among them: green on the final tree.
- Only CI shows: the tests of every module of the repository together, and the commit message with the title.

## Verified

- `armorer.css`, `armorer.views.json` and `neutral.tokens.json` have the same bytes as on the default branch, and the check of the generated files says that the new code gives them.
- Tools: Go 1.27.5 and Chrome Headless Shell 159.0.8154.112 by the scripts of the project; golangci-lint 2.16.0, ruff, Biome and REUSE by the shared checks; Python 3 and git, from the machine.

Not verified:

- The words of the refusals, which a review reads: `.ai-docs/code/internal/ramp.md` says so.
- That the user reads "leaves the choice" as the ADR does: the words are theirs, reported by the manager session.

## Way back

`git revert` of the commit. Nothing else reads the palette.

## Independent critique

- Level: normal, because it is a two-way door that reaches the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 143,031 tokens, 8.6 minutes, counted after the computer had stopped it once.
- Brief and reply, word for word: `.ai-docs/reports/reviews/2026-12-25-implementation-full-palette/critique.md`. No critic saw the fixes: the faults did.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important, fixed: the package comment says what a palette is, and that its rule lists steps | the comment read beside `TestGeneratePaletteGivesEachFamilyItsSteps` | `held:` `.claude/skills/revisiona/checklist.md`, "Scale of gravity": "a doc outside `.ai-docs/` … out of line". The class came back (`.ai-docs/reports/reviews/2026-12-24-resolved-views-list.md`, A2), so the line below was proposed |
| 2 | Accepted, fixed: the row says "three passages of 0024 on the chromatic steps" | ADR 0130, "Context" | |
| 3 | Accepted, fixed: `TestRoundToCountsWholePartsOfOne` has the tie | run again: 0.12 against 0.115. The change of the critic is now caught | |
| 4 | Accepted, fixed: the test compares the palette with a fresh one after the call | the swap of the critic is now caught | |
| 5 | Accepted, fixed in the doc: the third thing that a palette takes in silence, and that `dtcg` refuses it by name | run again: four plain steps and no error | |
| 6 | Accepted, fixed in the doc: two hues that round to one, and a name beside a half. No code: the ten hues of ADR 0130 have two decimals at the most and a round of 0.01, so none changes | run again: two families at 30.5 | |

### To decide

**A line for `/implementa`** (finding 1), asked to the manager session. In "Write and prove" of `.claude/skills/implementa/SKILL.md`, "Rewrite the doc of each path, and write the ADR of each decision that passes the bar" becomes:

> Rewrite the doc of each path, and each comment that a tool prints as documentation, as `go doc` does, and write the ADR of each decision that passes the bar

Recommended and **decided: accepted as it is, not applied yet.** The manager session keeps it for the one work on the skills, with the seven lines of `/sistema-progetta` and the one of `/progetta`. No skill changes here.

## Sources

Read on 2026-12-25:

- The design, its critique, its two diffs and its results; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`, `.ai-docs/skills/learning.md`; ADRs 0024, 0129, 0130 and 0131; the doc of each path.
- The code and the tests of `internal/ramp`, `cmd/generate` and `tokens`, at `2bcd9361`.
