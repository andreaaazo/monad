<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the contrast, increment 1, 2026-12-23: the trial

A part of `.ai-docs/reports/reviews/2026-12-23-implementation-contrast.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report.

## Brief M

You run a mutation trial on a small Go change. You judge whether its tests catch faults; you do not fix anything.

Read first, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/contrast (read only: never write there, nor in /home/andreaaazo/Dev/monad): `armorer/CLAUDE.md`, "Subagents" of `armorer/.ai-docs/critique.md`, Choices 1 and 2 and increment 1 of the "Plan" of `armorer/.ai-docs/reports/designs/2026-12-23-contrast.md`, findings 4, 6 and 11 of `armorer/.ai-docs/reports/reviews/2026-12-23-design-contrast.md`, then the change, not committed yet: `git diff HEAD -- armorer`, with the new files `armorer/internal/contrast/{contrast,contrast_test}.go` and `armorer/.ai-docs/code/internal/contrast.md`. The only source of the formula: `/home/andreaaazo/.local/share/armorer/research/2026-12-23-contrast-sources/apca-w3-latex.md`.

What it promises.
- `oklch.ToRGB(color)` returns the three bytes that a screen of sRGB shows for an OKLCH color: red, green, blue, each rounded once to the nearest, by the sample code of CSS Color 4. For a color that sRGB does not hold (`InSRGB` is false) it returns black and false, and never clips.
- `contrast.Lc(shape, ground)` returns the lightness contrast of a shape on its ground, by the formula of the document above: above 0 for dark on light, below 0 for light on dark, 0 when the scaled difference is under 0.1. The order of the two counts.
- The doc of the package lists what no test holds: four comparisons at an exact limit, the limit 0.022 raised by 0.1%, and the last digits of the coefficients of luminance.

Your scratch copies, ready and your own: /home/andreaaazo/.claude/jobs/f9e2a830/tmp/m/work/armorer to change, and /home/andreaaazo/.claude/jobs/f9e2a830/tmp/m/clean/armorer to restore from. Write nowhere else. In the first:
- `export MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/f9e2a830/tmp/m`, for your process only: never `mise trust`, never a global setting.
- the unit tests: `mise exec -- go test -count=1 -shuffle=on ./...`, from that folder (under two seconds).

Make six small faults of your own choice, one at a time, each from the clean base, in the code of the change (never in its tests). The author already changed each constant (by 0.1%, 0.3%, 0.5% and more), each comparison and each branch, one after the other, so do not repeat that: prefer subtle faults that keep every constant and check in place, such as an order that changes, a value taken from the wrong place, a result that is wrong only for some input, a rounding moved, a sign lost on one side only, a channel used twice. Each must be a plausible mistake of a person, must compile, and must change what the code does for some input: show that input for each survivor.

Limits, from the user. Never open code, tests or data of `apca-w3` or of `Myndex/SAPC-APCA`, at their origin or in any copy; of that repository only the document above. Never open `~/.cache/armorer-research` or `~/snap/chromium/common`. Under `armorer/.ai-docs/reports/**/source/` never open or run a `.mjs`, `.js`, `.py` or `.html` file, and leave those extensions out of every search. Never read `../assets/` nor old session transcripts. No web at all, no commit, no push, no privilege raised. Run nothing long, no `task check`. Independent commands may run at the same time. Stop when the six are done.

Return, in under 500 words, a table: the number (M1 to M6), the fault word for word (file, before, after), and the first test that failed with its message, or "survived". Then, for each survivor, the smallest input that shows the wrong behaviour, what the code then does, and one line on whether a user of the package would really be harmed. Then anything you saw in the unmutated change that goes against what it promises, or against its docs, with the input that shows it. Report what you saw, what goes against the change included.

## Reply M

All six faults survived. Each started from the clean base, compiled, passed `go vet`, and had one shuffled run of the unit tests.

| # | File | Before → after | Result |
| --- | --- | --- | --- |
| M1 | `internal/oklch/oklch.go`, `ToRGB` | `if !InSRGB(color) { return shown, false }` removed → first in the loop: `if !(channel >= -gamutTolerance && channel <= 1+gamutTolerance) { return shown, false }` | survived |
| M2 | same | `math.Round(encode(channel) * largestByte)` → `math.Round(math.Round(encode(channel)*1000) / 1000 * largestByte)` | survived |
| M3 | `internal/contrast/contrast.go`, `luminance` | soft clip on `sum`, after the loop → in the loop: `channel := math.Pow(float64(color[index])/largestByte, screenPower)`, `if channel < blackThreshold { channel += math.Pow(blackThreshold-channel, blackPower) }`, `sum += share * channel` | survived |
| M4 | same, `Lc` | `return (difference - math.Copysign(offset, difference)) * hundred` → `return math.Round((difference-math.Copysign(offset, difference))*hundred*10) / 10` | survived |
| M5 | same, `Lc` | `if over > under {` → `if shape[1] > ground[1] {` | survived |
| M6 | `oklch.go`, `ToRGB` | `InSRGB` check removed → in the loop: `value := math.Round(encode(channel) * largestByte)`, `if value < 0 \|\| value > largestByte { return RGB{}, false }`, `shown[index] = uint8(value)` | survived |

**Survivors** (faulty result, then the right one)

- **M1:** L 0.709587963, C 0.1769019977, H 298.81 gives `B18400`, false; right is black, false. The only refusal test fails on red, the first channel. Harm only if the caller ignores the false.
- **M2:** grey L 0.049 gives `010101`; right is `000000` (0.39 of a byte). It moves 67 of 1001 greys. Small harm: one byte, which matters at the jump to 0.
- **M3:** `0000FF` on `000000` gives −17.02; right is −16.23. Up to 1.36 Lc on a coarse grid. Real harm for saturated colors. No test has a saturated color with a channel near 0.
- **M4:** `0E0E0E` on `919191` gives 45.0; right is 44.991. Real harm: this is the pair the design says must fail 45. The tests round `Lc` themselves, so they cannot see it.
- **M5:** `FF0000` on `000000` gives −38.92; right is −37.55. Up to 4.68 Lc (`002000` on `CC00FF`: 31.16, right 35.84). Real harm when green and luminance disagree on which color is lighter, or green is equal.
- **M6:** the color of M1 gives `B184FF`, true; right is black, false. A NaN lightness gives black, true. Real harm: it clips in silence, and `ToRGB` contradicts `InSRGB`. `ToRGB` has no test at the edge or for NaN.

**Would the second increment catch them?** I ran the 261 signed measures (`out/matrix.json` of the colour foundations) on the three `Lc` faults:
- M3 fails 2 rows, both `#67522D` on `#F3F1F4`: 77.8, not 77.9.
- M4 and M5 fail none, so that table will not hold them.

**The unmutated change:** I found nothing in its behaviour against its promises.
- `Lc` equals a second writing of the document, also in Go and mine, on 262,144 pairs, and the 261 signed values at 0.1.
- `ToRGB` and `InSRGB` agreed on about 2.8 million colors, and every refusal was black.
- No 8-bit color meets 0.022 exactly. I did not check the same claim for 0.1.
- Both searches of "Before each push" give the output the doc states. I left `.mjs`, `.js`, `.py` and `.html` out of the second, so those files are unchecked.

**Docs**
- `contrast.md`, "What no test holds", names three comparisons, not four. The fourth, the limit of the curve, is only in `oklch.md`.
- That list is incomplete: M3, M4 and M5 pass too. `oklch.md` does not say that M1, M2 and M6 pass.
- Neither the comment of `Lc` nor `contrast.md` says the result is not rounded; only the design does.

**A slip of mine:** one command copied my probe to `/dev/shm/main.go`, outside the allowed folders, and deleted it at once. I confirmed it is gone. The scratch copy again equals the clean one, and I wrote nothing in the worktree.
