<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the contrast, increment 2, 2026-12-23

- Skill: /implementa
- Commit: written on `d3f0c68`, in the worktree `.claude/worktrees/contrast-pairs`; the default branch read at `a06f41c`.
- Implements: `.ai-docs/reports/designs/2026-12-23-contrast.md`, increment 2 of its Plan, with findings 1, 2, 4, 5, 8 and 13 of its review, `.ai-docs/reports/reviews/2026-12-23-design-contrast.md`, "ready with fixes".

## Agreed

- Each pair of colours that the user signed is held to its contrast by a test: the file of the pairs with its schema, the table of ARC from 18 px with the rules of Gold, and the check that measures the six views.
- The orders between roles are not here: they are increment 3, with the part of findings 2, 12 and 13 on them.
- Level: full. The rows of the table are published in a public repository, a one-way door, and a run that makes the fixes of a review has at least the level of that review (`.ai-docs/critique.md`).
- The harness loaded the text of the skill of `monados/`, of the same name. This run followed the one of Armorer.

## Points

| Point | State | Files | Door |
| --- | --- | --- | --- |
| The table from 18 px and the rules of Gold | done | `internal/contrast/least.go`, `least_test.go` | one-way, below |
| Reading a file of pairs, measuring it, and `Holds` | done | `internal/contrast/pairs.go`, `pairs_test.go` | two-way |
| The 37 signed rules and their schema | done | `tokens/contrast.json`, `tokens/contrast.schema.json`, the `.license` of both | two-way |
| The 89 signed rows on the six views, and the seeded faults | done | `tokens/contrast_test.go` | two-way |
| One check for the two schemas | done | `tokens/schema_test.go`, `tokens/neutral_test.go` | two-way |
| Finding 1: an input that leaves out a choice is refused by name | done | `pairs.go`, `pairs_test.go` | two-way |
| Finding 2: a missing or null `nontext`, `rules`, `on` or `use`, and an unknown use, are refused by name | done | the same | two-way |
| Finding 4: the comment of the table holds only its address and its days; the two searches | done | `least.go` | two-way |
| Finding 5: the size a rule gives decides, and the case no test holds is written | done | `.ai-docs/code/internal/contrast.md` | two-way |
| Finding 8: the two rules stricter than ARC's are named, and the copy of the table keeps the two marks of the page | done | the same, `least_test.go` | two-way |
| Finding 13: a rule written twice is refused; every member of the schema has a description, by a test; a `why` that says nothing stays for the review | done | `pairs.go`, `contrast_test.go`, the doc | two-way |
| `README.md`, item 3 of "What comes next" | done | `README.md` | two-way |
| The docs | done | `.ai-docs/code/internal/contrast.md`, `.ai-docs/code/tokens.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`, `CLAUDE.md` and `AGENTS.md` ("What Armorer is" and the Map) | two-way |
| The line of the skill, by To decide 1 | done | `.claude/skills/implementa/SKILL.md` | two-way |

The one-way door is publishing the rows of the table. The user approved it (ADR 0034). Its migration plan is in the design; its backup, the saved page, is where `.ai-docs/sources.md` says, with the hash of the design, read again today. Its test, run on this change with the new files included:

- `git grep -n -i -e apca -e sapc -- . ':!.ai-docs' ':!.claude'` gives one line: `internal/contrast/contrast.go:8`, the address of the document of the formula.
- `git grep -l -E '2126729|7151522|0?721750' -- . ':!*.md'` gives one file: `internal/contrast/contrast.go`.

Where it differs from the design:

- **Two refusals more.** `ErrSized`: a size or a weight on what is no text, which only the schema refused. `ErrRepeated`: the same pair given twice, which finding 13 asks of the reader; it is in `Measure`, since two rules may name one pair only for some input.
- **Three of the six seeded faults are here,** those a pair refuses. The three that an order refuses come with the orders.
- **One test more:** the themes and contexts the schema allows in `when` are those of the resolver document, both ways.
- **The least contrast of each signed row is a literal,** not taken from the code: it was worked out from the saved page by a script of its own, below.

The proof of the tests, each change made alone in a scratch copy:

| Changed | Changes | Caught |
| --- | --- | --- |
| `least.go` and `pairs.go`: each constant, each of the 90 cells and of the 10 sizes by one, each condition, message and name of a member | 331 | 331 |
| `contrast.json`: each member and value deleted, or moved | 533 | 533 |
| `contrast.schema.json`: the same | 168 | 166 |
| `neutral.schema.json`, for the check that moved | 104 | 104 |

- The two not caught change nothing: 99 and 901 as the ends of `weight`, where "in hundreds" already refuses what they would let in.
- The first round caught 306 of the 324 that compiled. Of the 18 left, 10 were the texts of the errors, 6 a size of the table one pixel smaller, one a `nontext` of 45 written in the code, one an empty `when` that is not absent. Each has its test now.
- Every new test failed at least once on one of these.
- **Finding 5, tried:** `color.text.primary` declared at 36 px holds; at 37 and at 40 it is refused, Lc 96.8 and 102.8 in light for a most of 90.
- **On the real path:** the six views give 522 measures, equal at one decimal to the 261 signed values, and all hold. The 37 rules are the signed ones, in the same order; one `why` lost "(the user decided)", as the design asks.

The least contrast of the 89 rows was worked out in Python from the saved page, apart from the Go code. `table` is what the page prints under "Sorted by Font Size":

```python
def least(use, size, weight):
    if use == 'nontext': return 45
    row = table[max(s for s in table if s <= size)]
    value = int(row[weight // 100 - 1])
    if use == 'body' and value < 75: value = max(75, value + 15)
    if use == 'spot': value = max(30, value - 20)
    return value
```

## Mutation trial

A subagent, on its own copy. Each fault was run again here, before and after the new tests.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | the error of a rule is looked at after the loop, so only the last rule is checked | survived | caught, `TestReadPairsRefusesWhatWouldLetPairsPass` |
| M2 | the error of a ground is looked at after the loop, so a ground that does not exist is black | survived | caught, `TestMeasureRefusesEachFaultByName` |
| M3 | the pairs come sorted by token, not in the order of the file | survived | caught, `TestMeasureGivesEachPairOnEachGround`; sorted the other way too |
| M4 | the same token on the same ground at two sizes is refused as given twice | survived | caught, the same test |
| M5 | the contrast is rounded to three decimals | caught by the signed values alone | caught in the package too, `TestMeasureJudgesTheContrastUnrounded`; to four decimals too, which nothing caught |
| M6 | a dot of the pattern of a path in the schema matches any sign | survived | caught, `TestContrastSchemaRefusesEachFault`, for the token and for the ground |

Its five remarks on the unchanged code:

- **R1.** A size of 0 on what is no text reads as none.
- **R2.** A rule that is not for the input is not checked: its wrong path shows only for an input it is for.
- **R3.** A value of `when` that no context has matches nothing, in silence.
- **R4.** A text of 48 px at weight 100 needs at least 90 and may have at most 90.
- **R5.** No test had a choice missing inside an entry of two. Tried: a loop that stops at the first choice that differs survived. Now it is caught by `TestMeasureRefusesAnInputThatLeavesOutAChoice`.

## Surface

None: no command, dependency, port, secret or permission. Only the tests read the new file.

## Rollout

- It takes effect at the merge, in the checks: whoever changes a colour, a role or a ground after it must keep each pair in its contrast. Nothing is deployed, and nothing old and new coexist.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: the test refuses a value the user signed; a render shows an unreadable pair that passed; or the right to publish the table contested, which follows the migration plan of the design.

## Checks

- The fast checks, on the final work: exit 0. The strict lint: 0 issues.
- The unit tests, `task test:unit`: exit 0, seven packages.
- The title `feat(armorer): hold each pair of colours to its contrast`: accepted by `task lint:title`.
- On the files of the default branch at `a06f41c`, which changed nothing in `armorer/`, the unit tests pass too, but for `fonts`, which needs a repository.
- Only CI shows: the root `task test:unit`, with every module in it.

## Verified

- The table and the rules of Gold, read again on the saved page, whose SHA-256 is the one of the design: the 90 cells, the most of 90 for body and fluent text, the 15 more, the 20 less and never under 30, the two marks, and that a value between two rows is permitted.
- The brand in Figma, read before the code: the HEX values and the ten contrasts of the five colour cards are those of the tests and of `.ai-docs/topics/colour.md`. No difference with the docs was found.

Not verified:

- The licence of the table: the page states none (ADR 0034).
- The offsets of the four typefaces against ARC's reference fonts, which the foundations of the type will measure.
- The last digits on a processor that is not amd64.

What no test holds is in `.ai-docs/code/internal/contrast.md`: first of all, a text set larger than its rule says.

## Way back

- Revert the commit: only tests read the file, and `Lc` stays as it was. A revert does not take the table back from a clone: for that, the migration plan of the design.

## Independent critique

- Level: full, because the table is published, a one-way door, and it makes the fixes of a review at the full level.
- Critic: none in this run; at the full level the critics are those of `/revisiona`, which read the design. This run makes the fixes of a review "ready with fixes", so no second review follows.
- Trials: one mutation trial, 6 faults: 5 survived and 1 was caught, all 6 accepted and now caught; 5 remarks, all accepted. Cost: 112,319 tokens. Its clock, 181 minutes, counts a stop of the session in between.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-23-implementation-contrast-2/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, fixed | run again: survived, then caught | `bar:` To decide 1: in every list of the tests the faulty rule was the last, or alone |
| M2 | Accepted, fixed | the same; `shet` was measured as black, and held | `bar:` the same: the faulty ground was the last, or alone |
| M3 | Accepted, fixed | the same | `bar:` the same: the tokens of the fixture were in alphabetical order |
| M4 | Accepted, fixed | the same | `bar:` the same: no two pairs differed in one field alone |
| M5 | Accepted, fixed | the package alone passed with it | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "A fixture never gives the value that the fault would give" |
| M6 | Accepted, fixed | run again on both patterns: survived, then caught | `held:` the same file: a refusal is tested "with a value just past its edge" |
| R1 | Accepted, written in the doc | the code cannot tell 0 from absent; the schema refuses the member | `work:` |
| R2 | Accepted, written in the doc | the test measures all six views, so every rule is checked there | `work:` |
| R3 | Accepted, written in the doc | the schema refuses the value, and dropping any input fails the signed table | `work:` |
| R4 | Accepted, written in the doc | the two rules together, as the page writes them; the pair is refused, never let through | `work:` |
| R5 | Accepted, fixed | tried: survived, then caught | `held:` the checklist, "Tests": a test "sees only the conditions its fixture meets" |

### To decide

| # | Question | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| 1 | Add to "Write and prove" of `/implementa`, after "Replace each with a near one too": "A check that reads a list gets the faulty item first and not only last, two items that differ in one field alone, and items in an order that no sort gives."? It would have caught M1 to M4 before the trial | "Aggiungi la riga" |

### Rebuttal

- None: nothing was rejected.

## Sources

All read on 2026-12-23.

- The design, its review, the report of increment 1, ADRs 0006, 0022, 0024, 0031 and 0034, at `d3f0c68`.
- The signed pairs: `contrast.json` and `out/matrix.json` in the `source/` of `.ai-docs/reports/systems/2026-12-21-colour-foundations`. No script there was opened.
- The table and the rules of Gold: `https://readtech.org/ARC/tests/visual-readability-contrast/`, from the saved copy, SHA-256 `4f3dedc4f7bafb245ca5926271922907e2d750257e9751e78823173f67ec415e`. The table is of 22 May 2022.
- The Figma file *Personal Brand → Main*, Color Specification and Brand Foundations.
- Go 1.27.5 and `github.com/google/jsonschema-go` v0.4.4, in tests only. golangci-lint, Biome, mise, Task and the other pinned tools of the repository, run in the worktree and in scratch copies.
