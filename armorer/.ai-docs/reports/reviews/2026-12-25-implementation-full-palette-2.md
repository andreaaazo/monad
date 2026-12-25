<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the full palette, 2026-12-25

- Skill: /implementa
- Commit: the default branch at `73debb8f`, which holds increment 1 (#310).

Words used here: a *family* is one hue with its thirteen steps, from dark to light. A *step* is one colour of it. A *role* is what a product reads, such as the ink of an error. A *fault* is a small change made on purpose, to see whether a test fails.

![The ten families in light and in dark, beside the eight colours of before](2026-12-25-implementation-full-palette-2/palette.png)

## Agreed

- Increment 2 of `.ai-docs/reports/designs/2026-12-25-full-palette.md`: the ten families, generated from their rule. Increments 3 and 4 of the system wait, and nothing of them is here.
- Two things beside its diff, both asked by the session `manager-sessioni-claude`, which answers on the user's delegation: the corrected words of the filled Delete, which it had accepted, and the image above, so that the user can see the palette. No page of the product was added.
- `CHANGELOG.md` was written again by hand over #303 and #306: the old entry on the primitives leaves, and one stays.
- Level: normal. A two-way door that reaches the pipeline: no product reads a step, and no role, value or pair of colours changes.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The rule of the ten families and its schema | `tokens/rules/chromatic.json`, `chromatic.schema.json` | three tests of the schema, new, in `tokens/chromatic_test.go` |
| 2 | Done. The command derives a fourth file, the 133 steps; to derive the steps of one rule it opens neither file of steps | `cmd/generate/main.go`, `scripts/generate`, `internal/dtcg/dtcg.go`, `open.go`, `tokens/generated/chromatic.tokens.json` | seven tests of `cmd/generate` widened, one test new in `internal/dtcg` |
| 3 | Done. The eight steps by hand leave, and come back out of the rule with their names and values | `tokens/primitive.tokens.json`, `tokens/armorer.resolver.json` | the signed table, and `TestOnlyTheColorsOfTheBrandAreWrittenByHand`, new |
| 4 | Done. What the palette promises has a test: who takes a step, the one strong colour, three hues of the brand, the two families of the artwork, and each limit on both sides of its edge | `tokens/chromatic_test.go`, `tokens_test.go`, `views_test.go` | five tests, new |
| 5 | Done. The words of the filled Delete say how its states are told | `tokens/theme/light.tokens.json`, `dark.tokens.json`, `CHANGELOG.md` | the test that wants the same words in both themes; the words themselves are read, not tested |
| 6 | Done. The docs that the plan lists, and two places it did not: the task `generate` of `Taskfile.yml`, and a new part for the two rules, since `tokens.md` was over its 300 lines | `.ai-docs/code/tokens/rules.md` and eight docs more, `CLAUDE.md`, `AGENTS.md` | read again by the critic |
| 7 | Done. The image | `palette.png`, `source/plate.py` beside it | its colours read back, below |

Doors: two-way, all seven.

What differs from the diff of the design, all of it in tests:

- The schema is tried nearer to four of its edges, and at both ends of its four patterns.
- `Declared` is asked for a file that the document does not name as the first of two, not only as the last.
- A refusal to write the families names their file, `generated/chromatic.tokens.json`.
- The three families with a hue of the brand are read in every step, not in step 45 alone: `274.72`, the one step of slate that a role takes, was read by the test this change removes, and the new one passed it by. Each of the three must have its thirteen steps, so that a family under another name is seen.

## Proof

`source/faults.py` lists the names, messages and conditions of the added lines of code, each value of the rule and each keyword of its schema, with the faults written by hand; it plants each alone in a scratch copy. A change to the rule derives the file of the families again, so that only the signed data can tell.

| Faults | Planted | Caught |
| --- | --- | --- |
| The added lines of code, from the diff | 17 | 17 |
| By hand: the command, the document, the script, the roles, the limits, the signed tables | 46 | 46 |
| The rule: each hue, peak, step, round and word, narrower and wider, and each one gone | 184 | 171 |
| Its schema: each keyword, each member it asks for, each end of a pattern | 123 | 122 |

The 14 that pass:

- Ten say "Mint." for the word of a family. No test reads the words: `.ai-docs/code/tokens/tests.md` names it among what a review reads.
- Four change nothing. The red with a peak of 0.129 and the two lists in another order give the same file, byte for byte; a least step of 0.98 takes the same whole numbers as 1.

The first run had found six more. Two were in the code, and are the first two of "What differs". Four were edges of the schema that no accepted value came near: the hue, the chroma and the lightness of the peak at both ends. Each has its case now, and was seen to fail. The critic added eleven, and nine of them had passed: the eight ends of the four patterns, and copper under another name. Slate and violet under another name were seen by other tests, the violet since roles took it.

`source/faults.txt` is what it said, on the final code. The faults of the schema and those of a family under another name ran on the final tests; the others ran before the last cases, which only add checks. Each new or changed test failed at least once.

**The tests removed and the new ones** read the same five faults: slate off the hue of Flux Blue, a red as strong as the violet, a green out of sRGB, a step darker than its name, and a red with the hue of amber. The old ones caught the five, and so do the new ones.

**The image.** `source/plate.py` draws it from the tokens and the style sheet, then reads one pixel of each of its 282 colours, and compares it with what the token gives by the matrices of CSS Color 4: none differs. The grounds are `#F3F1F4` and `#121319`, those of the page in the two themes. It is the only image, at twice its size; no reader but the author and the critic looked at it.

## Surface

None: no dependency, nothing that runs. One command prints one file more.

## Rollout

- Nothing is released. The style sheet, the resolved views and the neutrals have the same bytes as before, so no page changes. After the merge, from `armorer/`: `task generate:check` and `task test:unit`.
- The signal to go back is a red check on `main`.

## Checks

- The fast checks and the unit tests, the browser test among them: green on the final tree.
- Only CI shows: the tests of every module of the repository together, and the commit message with the title.
- Code, data and tests by hand: 775 lines added and 207 removed, 982 in all, under the 1,000 of the request. Generated: 1,492. Docs outside the reports: 143 added, 87 removed.

## Verified

- The eight steps of before have the same names, values and words of role; the 125 others have no role.
- Tools: Go 1.27.5 and Chrome Headless Shell 159.0.8154.112, golangci-lint 2.16.0, ruff, Biome, REUSE and yamllint by the scripts of the project; Python 3 with Pillow 12.1.1, and git, from the machine.

Not verified, and read by a person:

- The word of each family. "Mint." for each of the ten passes every test; the schema holds only the form.
- The words of Delete. A test wants them the same in the two themes, and no more.

## Way back

`git revert` of the commit: the eight steps come back by hand, with the same names and values, and no role notices. Increment 1 stays whole without it.

## Independent critique

- Level: normal, because it is a two-way door that reaches the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 161,405 tokens; 2.0 minutes after a lost login had stopped it, and the time before that was not counted.
- Brief and reply, word for word: `.ai-docs/reports/reviews/2026-12-25-implementation-full-palette-2/critique.md`. No critic saw the fixes: the faults did.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important, fixed: the test counts the steps of each of the three families, and wants thirteen or more | run again before the fix: copper at 61.2 with its row, and nothing failed; after it, `TestThreeFamiliesHaveTheHueOfABrandColor` fails, for slate and for violet too | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "A check that is moved or removed keeps what it proved before". The class came back (`.ai-docs/reports/reviews/2026-12-24-implementation-change-mark-role.md`, f4), so the line below was proposed |
| 2 | Accepted, important, fixed: eight cases, two for each pattern | run again on the pattern of the words before the fix: each end gone, and nothing failed; after it, all eight are caught | `held:` `.claude/skills/implementa/SKILL.md`, "Write and prove": "Replace each with a near one too, narrower and wider". The class came back (`.ai-docs/reports/reviews/2026-12-24-implementation-canvas-tokens.md`, M1): the same line |
| 3 | Accepted, fixed in other words: five of the eight steps are among the thirteen, three stand between two of them | the steps of red and of slate in the generated file: 15 and 14 | |
| 4 | Accepted, fixed: the lines run full again | read again | |

### To decide

**A line for `/implementa`** (findings 1 and 2), asked to the manager session. In "Write and prove" of `.claude/skills/implementa/SKILL.md`, "Replace each with a near one too, narrower and wider, and give each check one input of the size, place and kind it meets in real use" becomes:

> Replace each with a near one too, narrower and wider, a pattern without each of its ends, and what a test picks by name with nothing to pick, and give each check one input of the size, place and kind it meets in real use

Recommended and **decided: accepted as it is, by the manager session on the user's delegation, and not applied yet.** It waits with the others for the one work on the skills. No skill changes here. The two cases that prove it, each with every test green before its fix, and either one a seed for an evaluation:

- **What a test picks by name, with nothing to pick.** `TestThreeFamiliesHaveTheHueOfABrandColor` read each step under `primitive.chromatic.59.`. In `tokens/rules/chromatic.json` the hue of copper goes from 58.81 to 61.2; in `signedFamilies` its row becomes `"61": {hue: 61.2, …`; then `task generate`. The family is now 61, the test finds no step 59, and copper no longer has the hue of Resonance Ember that its words name.
- **A pattern without one of its ends.** In `tokens/rules/chromatic.schema.json` the pattern of the words is `^[A-Z][^0-9%]*\.$`. Without its `$`, "Red. At 27" passes: a measure, which the pattern is there to refuse.

## Sources

Read on 2026-12-25:

- The design with its choices, tests, plan and diff; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADR 0130 whole, and 0024 on what is generated; the doc of each path.
- The code and the tests of `cmd/generate`, `internal/dtcg`, `internal/ramp` and `tokens`, on the commit above.
