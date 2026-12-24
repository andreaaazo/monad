<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the contrast, increment 3, 2026-12-24

- Skill: /implementa
- Commit: written on `3d1dd03`, in the worktree `.claude/worktrees/role-orders`; the default branch read at the same commit.
- Implements: `.ai-docs/reports/designs/2026-12-23-contrast.md`, increment 3 of its Plan, with findings 2, 12 and 13 of its review, `.ai-docs/reports/reviews/2026-12-23-design-contrast.md`, "ready with fixes".

## Agreed

- The orders and the distances the user signed between roles are held by a test in the six views: `constraints.json` with its schema, the code that measures them, and the seeded faults. It is the last increment of the design.
- Level: full. A run that makes the fixes of a review has at least the level of that review (`.ai-docs/critique.md`).
- The harness loaded the text of the skill of `monados/`, of the same name. This run followed the one of Armorer.

## Points

Every door is two-way.

| Point | State | Files |
| --- | --- | --- |
| Reading a file of constraints, measuring it, and `Holds` | done | `internal/contrast/orders.go`, `orders_test.go`; `pairs.go`, whose map of the colours is now a function that both use |
| The signed constraints and their schema | done | `tokens/constraints.json`, `tokens/constraints.schema.json`, the `.license` of both |
| The eight signed gaps on the six views | done | `tokens/constraints_test.go` |
| The seeded faults, each with exactly the pairs and the gaps it breaks | done | `tokens/contrast_test.go` |
| Finding 2: a missing or null list, ground, `least` or second token is refused, by its place in the file | done | `orders.go`, `orders_test.go` |
| Finding 12: the pairs the constraints hold leave the older test | done for the series, not for the fill: below | `tokens/tokens_test.go` |
| Finding 13: a gap given twice is refused; every member of the schema has a description, by a test; a `why` that says nothing stays for the review | done | `orders.go`, `tokens/constraints_test.go` |
| The docs | done | `.ai-docs/code/internal/contrast.md`, `.ai-docs/code/tokens.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`, `CLAUDE.md` and `AGENTS.md` |
| The line of the skill, by To decide 1 | done | `.claude/skills/implementa/SKILL.md` |

Where it differs from the design:

- **Two pairs of finding 12 stay in the older test:** `action.primary` at rest with hovered, and hovered with pressed. Their constraint holds how far the states are, not which is nearer the page. Tried: with hovered and pressed swapped, no pair and no gap is refused in any of the six views. The older test refuses it.
- **Eight seeded faults, not six:** finding 12 asks one for each pair it takes out, so series 2 to 3 and 3 to 4 have theirs.
- **`Gap` has one member more, `On`.** Without it, one order on two grounds would read as a gap given twice.
- **Brand has the gaps of dark.** The engine had not shown Brand. When both colours are lighter than the ground, the ground cancels out of the difference. The second calculation below gives the same numbers.

The proof of the tests, each change made alone in a scratch copy whose tests pass, on the final code:

| Changed | Changes | Caught |
| --- | --- | --- |
| `orders.go`: constants, conditions, messages, names of members, rounding, what each loop reads | 77 | 77 |
| `constraints.json`: each member and value deleted or moved, each list reversed | 69 | 66 |
| `constraints.schema.json`: the same | 199 | 181 |
| The three patterns of a path, twelve near variants each | 36 | 36 |

- The 21 not caught change no meaning: 18 are words, a `why` or a description, and 3 the order of `required`.
- The first round let through a `>` for `>=` at the tolerance, a distance rounded to hundredths, and 10 variants of the patterns. Each has its test now.
- One early round was thrown away: the formatter, run on `tokens/` alone, had rewritten the two official schemas, so the scratch copy was red before any change. Both files were restored, and `.ai-docs/code/tokens.md` now warns of it.

The gaps in Lc were worked out in Python, from the HEX values of the signed matrix and the published document, apart from the Go code. The same script gives the 261 signed Lc, 261 of 261:

```python
def screen(hexcolor):
    channels = [int(hexcolor[i:i + 2], 16) for i in (1, 3, 5)]
    y = sum((c / 255.0) ** 2.4 * k for c, k in zip(channels, (0.2126729, 0.7151522, 0.0721750)))
    return y + (0.022 - y) ** 1.414 if y < 0.022 else y

def contrast(text, ground):
    t, g = screen(text), screen(ground)
    s = (g ** 0.56 - t ** 0.57) * 1.14 if g > t else (g ** 0.65 - t ** 0.62) * 1.14
    if abs(s) < 0.1:
        return 0.0
    return (s - 0.027 if s > 0 else s + 0.027) * 100.0
```

| On the page, Lc lost | Light | Dark | Brand | Least |
| --- | --- | --- | --- | --- |
| Series 1 to 2 | 10.2223 | 9.8393 | 9.8393 | 8 |
| Series 2 to 3 | 10.3938 | 8.6846 | 8.6846 | 8 |
| Series 3 to 4 | 11.5419 | 10.2094 | 10.2094 | 8 |
| Primary to secondary text | 11.3810 | 18.1681 | 18.1681 | 10 |
| Secondary to placeholder text | 15.6457 | 16.8478 | 16.8478 | 10 |

In light and dark they are the signed gaps of the engine, at one decimal.

## Mutation trial

A subagent, on its own copy. Each fault was run again here, before and after the new tests.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | a first token with contrast 0 is skipped | caught, `TestMeasureGivesEachGap` | the same |
| M2 | the sign of the contrast comes from the lightness of the ground, not from the two colours | survived | caught, `TestMeasureGivesEachGap`: a ground between its two tokens |
| M3 | the distance counts the chroma too | survived | caught, the same test: two colours of one lightness, one with chroma |
| M4 | each token is compared with the faintest so far, not with the one before | caught by a seeded fault alone | caught in the package too: an inversion before the last token |
| M5 | a gap repeated inside one group is not refused | survived | caught, `TestMeasureRefusesEachFaultOfAConstraintByName` |
| M6 | the schema checks only the first token of a group | caught by the test of the descriptions alone | caught by a fault too: a wrong token at the end of its list |

Its two remarks on the unchanged code:

- **R1.** A distance given again the other way round was accepted, against what the code promises. Now it is refused, with two tests.
- **R2.** A `least` of 1e-9 or under lets two equal colours pass, by the tolerance.

## Surface

None: no command, dependency, port, secret or permission. Only the tests read the new file.

## Rollout

- It takes effect at the merge, in the checks: whoever changes a colour of the series, of the text or of the primary action after it must keep its gaps. Nothing is deployed, and nothing old and new coexist.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: the test refuses a value the user signed, or a render shows two series or two states that look alike and passed.

## Checks

- The fast checks, on the final work: exit 0. The strict lint: 0 issues.
- The unit tests, `task test:unit`: exit 0, seven packages.
- The title `feat(armorer): hold the order of the roles`: accepted by `task lint:title`.
- The two searches before a push (`.ai-docs/code/internal/contrast.md`), new files included: one line, the address of the document, and one file, `internal/contrast/contrast.go`.
- Only CI shows: the root `task test:unit`, with every module in it.

## Verified

- The document of the formula, read again from the saved copy: its SHA-256, and the one of the page of the table, are those of the design.
- The thresholds, 8, 10, 10 and 0.04, and the signed gaps: the engine and its `source/constraints.txt`.
- The brand in Figma, read before the code: the values and the ten contrasts of the five colour cards are those of the tests and of `.ai-docs/topics/colour.md`. No difference with the docs was found.

Not verified:

- How far apart 0.04 of lightness, or Lc 8, looks: the thresholds are signed, and no render was made here.
- The last digits on a processor that is not amd64.

What no test holds: the words of each `why`, and a row of the signed table changed together with its colour.

## Way back

- Revert the commit: only tests read the file. The three pairs of the series come back to the older test with it.

## Independent critique

- Level: full, because this run makes the fixes of a review at the full level.
- Critic: none in this run; at the full level the critics are those of `/revisiona`, which read the design. This run makes the fixes of a review "ready with fixes", so no second review follows.
- Trials: one mutation trial, 6 faults: 3 survived and 3 were caught, all now caught; 2 remarks, both accepted. Cost: 116,205 tokens, 4.5 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-24-implementation-contrast/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, already held | run again: caught | |
| M2 | Accepted, fixed | run again: survived, then caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a test "sees only the conditions its fixture meets". The second time for the class: To decide 1 |
| M3 | Accepted, fixed | the same | `held:` the same file: "A fixture never gives the value that the fault would give". The second time for the class: To decide 1 |
| M4 | Accepted, fixed | the package alone passed with it, then failed | `held:` as M2 |
| M5 | Accepted, fixed | run again: survived, then caught | `work:` |
| M6 | Accepted, fixed | run again: only the test of the descriptions saw it | `held:` `.claude/skills/implementa/SKILL.md`, "Write and prove": "the faulty item first and not only last"; here it was only first |
| R1 | Accepted, fixed in the code | tried: the two ways round gave two gaps and no error | `held:` `.ai-docs/principles.md`, principle 9: the author had written it in the doc as a limit, and one fact could have two numbers |
| R2 | Accepted, written in the doc | the tolerance is 1e-9; the smallest `least` is 0.04 | `work:` |

### To decide

| # | Question | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| 1 | Add to "Write and prove" of `/implementa`, after the sentence on a check that reads a list: "Its fixtures differ in every field of their type, the ones the code must not read included, and stand on both sides of each limit and sign it compares."? It would have caught M2 and M3 before the trial. Earlier ones of the class: `.ai-docs/reports/reviews/2026-12-23-implementation-contrast-2.md`, M5 and R5 | "Aggiungi la riga" |

### Rebuttal

- None: nothing was rejected.

## Sources

All read on 2026-12-24.

- The design, its review, the report of increment 2, ADRs 0024, 0034 and 0035, at `3d1dd03`.
- The signed gaps and thresholds: `.ai-docs/reports/systems/2026-12-21-colour-engine.md` and its `source/constraints.txt`. The signed colours in HEX: `out/matrix.json` in the `source/` of `.ai-docs/reports/systems/2026-12-21-colour-foundations`. No script there was opened.
- The formula: `documentation/APCA-W3-LaTeX.md` of `Myndex/SAPC-APCA` at `40da6ee29cbe`, from the saved copy, SHA-256 `0df8759e6b0adec364f9044ca0eca2af48156c79863f3a7f6a20fa5c686a8e4c`.
- The Figma file *Personal Brand → Main*, Color Specification and Brand Foundations.
- Go 1.27.5 and `github.com/google/jsonschema-go` v0.4.4, in tests only. golangci-lint, Biome, mise, Task and the other pinned tools of the repository, run in the worktree and in scratch copies.
