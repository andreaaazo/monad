<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0153. Two values set side by side give the difference that was measured, to within a tenth of it

- Status: Accepted
- Date: 2026-12-26
- Area: `design`
- Decided by: Claude. The session `manager-sessioni-claude`, which the user delegated, asked that day for "a rule that holds for every unit, not a case apart for the kernel". The user has not confirmed it yet, and must before 1.0.0, since it changes 15 drawings that the user signed

## Context

- The RAM of the kernel tables with a swap disk was 27.33 and 27.59 MiB, of one run each, and was written 27 and 28: 3.7% apart where 0.95% was measured. 49.41 and 48.9 µs of a disk were both 49.
- Only a difference that is claimed, or that is too little, asked the levels for its decimals. Where the runs mix, or are one, nothing looked at the two numbers together, and a person subtracts them all the same. Nor did anything look at the second thing beside the third.
- Of the pairs of the 856 published results, 341 were written a tenth or more away from what was measured, 116 of them as no difference at all: of 98 that mix 36, of 942 of one run 188, of 432 between the second and the third thing 117. Of the 239 that hold and the 9 too little, none.
- The analysis: `.ai-docs/reports/reviews/2026-12-26-implementation-result-published.md`.

## Drivers

1. A piece met alone is true (ADR 0103): a difference that vanishes, or that looks larger or smaller than it is, is a false sentence with no word in it.
2. One rule for every unit, every verdict and every pair (asked by the delegated session): a rule for each case is a case that is forgotten.
3. The fewest decimals that are true: a digit that says noise is one that a person reads for nothing.

## Options

Each counted on the 856 published results by `source/rules.py` of the analysis.

| Option | True | One rule | Results with more digits |
| --- | --- | --- | --- |
| Status quo | no: 341 pairs are a tenth or more away, 116 of them written as none | no: only what is claimed is looked at | none |
| The written difference is the measured one, in as many decimals | no: 68 pairs stay a tenth or more away, since the measured one is rounded too: 28.67 and 28.62 are 28.7 and 28.6 | yes | 265, and noise: a wait of 411.50 ms beside 39.05 |
| The same, unless it is under a tenth away | no: 86 pairs stay so | two conditions | 160 |
| A quarter away at most | no: 80 pairs stay so | yes | 166 |
| Half away at most | no: 126 pairs stay so | yes | 137 |
| Less than a tenth away (chosen) | yes: none stays so | one condition, that a difference written as none breaks too | 220, 46 of them by two decimals |

## Decision

- Chosen: two values that a text sets side by side, as they are written, give the difference that was measured to within a tenth of it, and so never none where there is one. It is one condition, `10 × |written − measured| ≥ measured`, with the measured difference not zero, and it breaks the levels (`warps()`).
- It holds for any unit and any verdict, and for each two values that one text writes: the levels of the things, the second and the third too; the two ends of a claimed series; the least and the largest run of each group of an outcome, which were "each 140 ms" from 139.6 to 140.4; the level, the least and the largest difference of pairs.
- The levels take one decimal more at a time until it holds, up to one past those of the runs, as before. **Its one exception:** where none of those tells two levels apart, since they are nearer than the runs can say, they stay with the most of those: 10.33 and 10.30, two means of whole runs, are both 10.3. More digits would say of a mean what no run measured.
- `digits` typed in the data that break it are refused where others do better, with the fewest that do: from 49.4 to 50.5% whole numbers, "+2 points" for 1.1, were taken as the choice of a person. Not refused, and left open: 4, the most that can be typed, of runs with five decimals or more.
- Why it wins: it alone leaves no pair a tenth away, and it is one condition. It loses on driver 3 to the three laxer ones, by 54 to 83 results: accepted, since what they let pass is a false difference (driver 1).
- Details: `.ai-docs/code/internal/result/verdict.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the kernel tables, 27 and 28 | nobody subtracted two numbers |
| The written difference is the measured one | drivers 1 and 3 | 68 pairs; 411.50 and 39.05, where 412 and 39 are 0.55 away of 372 | each decimal were as sure as the first |
| The same, unless it is under a tenth away | drivers 1 and 2 | 86 pairs: 232.9 and 232.4 are 233 and 232, one for a half | 60 results with fewer digits were worth a false difference |
| A quarter, or half | driver 1 | 80 and 126 pairs: 100.4 and 104.6, 4.2 apart, would be 100 and 105, a fifth more | the room for a number were short |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A decimal is read as sure, of runs that mix | the verdict says "Not clear" first, and one decimal past the runs is the most | `testdata/verdicts.jsonl` of `internal/result/` |
| A label grows on a cover, or a difference with no weight is spelled out, 100.4001 beside 100.4000 | the decimals are at most one past those of the runs, and the first form that fits is taken | a hope until a cover is drawn |
| The reader and its test share a mistake, as they did on the least and the largest run of an outcome, which a critic found | the test counts the differences again, from the runs; which values one text writes is read by a person, in the list of the Decision | `FuzzEveryWordIsTrue`; the list: a hope |

## Confirmation

- `testdata/verdicts.jsonl` of `internal/result/` has a row on each side of the tenth, larger and smaller, of a rise and of a fall, for each verdict and each pair, and `testdata/published.jsonl` the levels of the 856 published results. `FuzzEveryWordIsTrue` wants it of 8,000 random results at each run, and is shown sentences that break it (`madeSlips()`).

## Critique

- `.ai-docs/reports/reviews/2026-12-26-implementation-result-published.md`, one critic, 11 findings, each accepted. The strongest: the rule looked at the two runs of an outcome that face each other, and "3 of 6 runs, each 140 ms" was still said of 139.6, 140 and 140.4, since the reader and its test made the same choice. Accepted: the rule is of each two values that one text writes. It also showed that two of the options above were called true and were not: they are counted now.

## Consequences

- 220 of the 856 published results have more decimals, and 15 of the 92 results of the signed drawings. None changes its verdict. The analysis has them one by one, old and new, rows 57 to 71, for the user to confirm.
- An unclear difference is told as finely as a clear one.

## Revisit when

- A drawing shows two numbers that nobody sets side by side, as the ticks of an axis: those are not levels.
