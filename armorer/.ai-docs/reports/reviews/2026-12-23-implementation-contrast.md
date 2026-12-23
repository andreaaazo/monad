<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the contrast, increment 1, 2026-12-23

- Skill: /implementa
- Commit: written on `088fc6c`, in the worktree `.claude/worktrees/contrast`; the default branch read at `ef248d1`.
- Implements: `.ai-docs/reports/designs/2026-12-23-contrast.md`, increment 1 of its Plan, with findings 4, 6 and 11 of its review, `.ai-docs/reports/reviews/2026-12-23-design-contrast.md`, "ready with fixes".

## Agreed

- The contrast of two colors: a function that gives Lc, the number of the formula, and one that gives a color of OKLCH as the bytes of sRGB. No pair, no table of sizes and no rule of Armorer enters: they are the second increment.
- Level: full. The formula is published in a public repository, a one-way door, and a run that makes the fixes of a review has at least the level of that review (`.ai-docs/critique.md`).

## Points

| Point | State | Files | Door |
| --- | --- | --- | --- |
| The formula: `Lc(shape, ground)` | done | `internal/contrast/contrast.go`, `contrast_test.go` | one-way, below |
| The bytes of a color: `RGB`, `ToRGB(color)` | done | `internal/oklch/oklch.go`, `oklch_test.go` | two-way |
| Finding 4: the comment holds only the address and the day; the two searches | done | `internal/contrast/contrast.go`, `.ai-docs/code/internal/contrast.md` | two-way |
| Finding 6: where a new expected value comes from | done | `.ai-docs/code/internal/contrast.md` | two-way |
| Finding 11: why bytes go in | done | `.ai-docs/code/internal/contrast.md` | two-way |
| The docs | done | `.ai-docs/code/internal/contrast.md`, `oklch.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`, ADR 0034, the Map of `CLAUDE.md` and `AGENTS.md` | two-way |

The one-way door is publishing the formula. The user approved it (ADR 0034). Its migration plan is in the design; its backup, the two sources, is where `.ai-docs/sources.md` says, with the hashes of the design. Its test, run on this change:

- `git grep -n -i -e apca -e sapc -- . ':!.ai-docs' ':!.claude'` gives one line: `internal/contrast/contrast.go:7`, the address of the document.
- `git grep -l -E '2126729|7151522|0?721750' -- . ':!*.md'` gives one file: `internal/contrast/contrast.go`.

Where it differs from the design:

- **Six examples worked out from the document, not four** (To decide 1). ADR 0034, not on the default branch yet, says so.
- **The refusals of `ToRGB` are three, not one:** far outside, just past the edge, and a number that is none.
- **A sixth color for the bytes:** `#B2B0B6`, a signed neutral 0.011 of a byte from the edge between two.

The proof of the tests:

- With empty functions in place of the code, each of the five tests of the first round was red. The later ones were each seen red on the fault that asked for them.
- Each constant, comparison and branch was changed alone, in a scratch copy: 77 faults, 73 caught. The four that no test sees change no result:

| Survivor | Why |
| --- | --- |
| `<=` for `<` at 0.1 | no two greys of 8 bits meet it exactly; the other pairs were not tried |
| `<=` for `<` at 0.022 | no color of 8 bits meets it, tried on all 16.7 million |
| `>=` for `>` between the two luminances | when they are equal, both give 0 |
| `<` for `<=` at the limit of the curve of sRGB | the two sides give the same byte there, 10 |

- Each of the 13 constants of the formula by 0.1%, 0.3% and 0.5%, both ways: 78 of 78 caught. By 0.01%: 20 of 26.
- **On the real path:** in a copy merged with the default branch, the 261 signed pairs, read from the token files, have the same bytes and the same Lc as in the signed matrix: 261 of 261.

The values worked out from the document were computed in Python, apart from the Go code:

```python
import math

def luminance(red, green, blue):
    total = sum(share * (channel / 255) ** 2.4 for share, channel in zip((0.2126729, 0.7151522, 0.0721750), (red, green, blue)))
    return total + (0.022 - total) ** 1.414 if total < 0.022 else total

def lc(shape, ground):
    over, under = luminance(*shape), luminance(*ground)
    scaled = 1.14 * (under ** 0.65 - over ** 0.62 if over > under else under ** 0.56 - over ** 0.57)
    return 0 if abs(scaled) < 0.1 else 100 * (scaled - math.copysign(0.027, scaled))
```

`lc((255, 0, 0), (0, 0, 0))` is −37.54499, and `lc((14, 14, 14), (145, 145, 145))` is 44.99137. The subagent of the trial wrote the formula again too, in Go, and found the same as `Lc` on 262,144 pairs.

## Mutation trial

A subagent, on its own copy. Each fault was run again here, before and after the new tests.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | a refused color comes with the bytes of its first channels | survived | caught, `TestToRGBNeverClips` |
| M2 | a channel is rounded to three decimals, then to a byte | survived | caught, `TestToRGBGivesTheBytesOfTheSignedColors` |
| M3 | the limit of near black is applied to each channel, not to the luminance | survived | caught, `TestLcComparesTheLuminanceAndNotTheGreen` |
| M4 | the contrast is rounded to one decimal | survived | caught, `TestLcIsNotRounded` |
| M5 | the green alone says which color is lighter | survived | caught, `TestLcComparesTheLuminanceAndNotTheGreen` |
| M6 | a color just outside sRGB is clipped, and one that is not a number is black | survived | caught, `TestToRGBNeverClips` |

M4 and M5 would have passed the 261 signed pairs of the second increment too. It found nothing in the unchanged code against its promises. Its four remarks:

- **R1.** The list of what no test holds was not complete. Now it is: the six faults are caught, and the rest is written.
- **R2.** Neither the comment of `Lc` nor its doc said that the result is not rounded. Both do.
- **R3.** The doc said that no color meets the limit of 0.1 exactly, and nobody had tried. It now says what was tried.
- **R4.** The limit of the curve is in the doc of `internal/oklch` alone, not in the one of `internal/contrast`. Right as it is: the curve is there.

It also said that one of its commands wrote a file outside its folders, in `/dev/shm`, and deleted it at once.

## Surface

None: no command, dependency, port, secret or permission. Nothing reads a file.

## Rollout

- It takes effect at the merge, in the checks. Nothing is deployed, nothing calls it, and nothing old and new coexist.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: the gate of CI red on `main` for a cause in these files; or the right to publish the formula contested, which follows the migration plan of the design.

## Checks

- The fast checks, on the final work: exit 0. The strict lint: 0 issues.
- The unit tests, `task test:unit`: exit 0, five packages.
- The title `feat(armorer): measure the contrast of two colours`: accepted by `task lint:title`.
- Only CI shows: the root `task test:unit`, with every module in it.

## Verified

- The formula and the curve of sRGB, read again beside the code: the document at its pinned commit, and `gam_sRGB` of CSS Color 4.
- The brand in Figma, read today: the HEX values and the ten contrasts of the five colour cards are those of the tests.
- The work merges with the default branch at `ef248d1` with no conflict (`git merge-tree`), and the unit tests pass on the result.

Not verified:

- The last digits on a processor that is not amd64.
- Whether two colors that are not both grey can meet the limit of 0.1 exactly.

Left to the second increment: the sentence "What Armorer is" of `CLAUDE.md` and `AGENTS.md`, which the default branch changed, does not name the contrast. It will when a check uses it.

## Way back

- Revert the commit: nothing calls it. A revert does not take the formula back from a clone: for that, the migration plan of the design.

## Independent critique

- Level: full, because the formula is published, a one-way door, and it makes the fixes of a review at the full level.
- Critic: none in this run; at the full level the critics are those of `/revisiona`, which read the design. This run makes the fixes of a review "ready with fixes", so no second review follows.
- Trials: one mutation trial, 6 faults: 6 survived, all accepted and now caught; 4 remarks, 3 accepted and 1 rejected. Cost: 107,166 tokens, 3.8 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-23-implementation-contrast/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, fixed | run again: survived, then caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a refusal is tested "with a value just past its edge" |
| M2 | Accepted, fixed | the same | `held:` the same file: "A fixture never gives the value that the fault would give" |
| M3 | Accepted, fixed | the same; −38.0 for −37.5 | `held:` the same file: a test "sees only the conditions its fixture meets" |
| M4 | Accepted, by To decide 1 | the same; 45 for 44.991 | `held:` the same line as M2: the tests rounded what they compared |
| M5 | Accepted, by To decide 1 | the same; −38.9 for −37.5 | `held:` the same line as M3 |
| M6 | Accepted, fixed | the same | `held:` the same line as M1 |
| R1 | Accepted, fixed | the doc, read | `work:` |
| R2 | Accepted, fixed | the comment and the doc, read | `work:` |
| R3 | Accepted, fixed | tried on every color for 0.022, on every pair of greys for 0.1 | `work:` |
| R4 | Rejected | `.ai-docs/code/internal/oklch.md`, "The tests", names it | — |

- These lines have come back in each implementation of the engine. The step after words is a test that fails on the class, and here it exists: this trial, which caught them before the commit. Nothing new is proposed.

### To decide

| # | Question | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| 1 | No signed value sees M4 and M5. Add two expected values worked out from the document, `#FF0000` on `#000000` = −37.5 and `#0E0E0E` on `#919191` = 44.991, beside the four of ADR 0034? | "Sì, due esempi" |

### Rebuttal

- None: the one rejected has no gravity.

## Sources

All read on 2026-12-23.

- The design, its review, ADRs 0002, 0006, 0022 and 0034, at `088fc6c`; the token files at `ef248d1`.
- The formula: `documentation/APCA-W3-LaTeX.md` of `Myndex/SAPC-APCA` at `40da6ee29cbe`, from the saved copy. Nothing else of that repository or of `apca-w3` was opened.
- CSS Color 4, Candidate Recommendation Draft of 17 December 2026, `gam_sRGB`, with `curl`; run in Node.
- The Figma file *Personal Brand → Main*, Color Specification.
- Go 1.27.5: `go doc` of `math.Round` and `math.Copysign`. golangci-lint, mise, Task and the other pinned tools of the repository, run in the worktree and in scratch copies.
