<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0122. A narrow window enters alone, before any value of its own, with the colours of a wide one in the resolved views

- Status: Accepted
- Date: 2026-12-24
- Area: `tokens`
- Decided by: Claude, approved by the manager session on the user's delegation

## Context

- The type and the space sign values for a window under 75 rem, and the data names it in its lists of media. The generator refuses the medium `narrow` until a work brings it, and ADR 0053 asks for it before 1.0.0, since `wide` then starts at 75 rem.
- This ADR wins on two lines of ADR 0053: "The type adds its three values and its own tokens later", and "Until the type brings `narrow`". An increment of its own brings it.
- The analysis: `.ai-docs/reports/designs/2026-12-24-type-tokens.md`, Choices 1 and 2. Its review, `.ai-docs/reports/reviews/2026-12-25-design-type-tokens.md`, moved the refusal into the writer before anything was built.

## Drivers

1. No silent value (principle 11): a narrow window never takes a value of a wide one unseen.
2. Few names that are a one-way door (principle 17).
3. The least to build, and no work that waits for another (principle 10).

## Options

| Option | No silent value | Doors | Least to build |
| --- | --- | --- | --- |
| Status quo: the first of the three works brings it | yes, refused by name | one | 10 tests stop inside a larger pull request |
| Alone and first, in the views; out of the style sheet by name, with nothing said when a value differs | no: a length that `narrow` changes is dropped (tried) | one | 10 files, one word in the generator |
| The same, and the generator refuses by name a value that differs from `wide` | yes | one | 50 lines more, a second comparison beside the one of the writer |
| Alone and first, in the views; the writer of the style sheet takes it with no width, and refuses by name what it changes (chosen) | yes | one | 6 lines, that the space turns into the rule with one member |
| Alone, and out of the views too | no: who asks for `narrow` finds no view | one, and a major version later | a filter, and 2 tests changed |
| With `window.wide`, so that the style sheet knows the width | yes | one, and a name of the space already signed (ADR 0087) | a token of the space leaves its own work; the same style sheet, byte for byte, and 7 tests more |

## Decision

- Chosen: `medium` gains `narrow`, a window under 75 rem, with an empty list of files, as an increment of its own.
- `narrow` enters the resolved views with the colours of `wide`, while `motion` stays out, because `narrow` is a value of a choice that a reader already names, and `motion` would be a new choice (ADR 0120).
- The writer of the style sheet takes `narrow` with no width until the space gives it one. It already compares each medium with the screen: what is equal writes nothing, and a value that `narrow` changes stops the file with its name.
- This holds for what the style sheet holds. A group that it leaves out by name, as the styles of the type, may differ in `narrow`, and the generator says nothing (ADR 0120).
- Why it wins: it ties on the first driver and wins on the third. It costs a public value that for some days holds nothing of its own, and the changelog says so.
- Details: `.ai-docs/code/tokens.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 3 | two works wait for the third | one work alone needed it |
| Out of the views | driver 1 | tried: 2 tests stop, those that say every choice has its view; ADR 0117 closes the schema from 1.0.0 | the file reached a phone |
| The refusal in the generator | driver 3 | tried: the same bytes; two comparisons for one rule, and five faults of nine that its tests let pass | the writer did not compare the media |
| With no refusal | driver 1 | tried: a length of 1 rem, 2 in `narrow`, came out as 1 with no error | never |
| With `window.wide` | driver 3 | tried; the order was decided by the manager session on the user's delegation | a value changed in a narrow window today |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A value of `narrow` vanishes from the style sheet, among those it holds | the writer refuses it by name | `TestWriteAsksAWidthForWhatANarrowWindowChanges`, each narrow view alone; five cases of `TestRunRefusesFaultsAndWritesNothing`; the refusal taken out is seeded and caught |
| The 75 rem of the words drifts from the token of the space | the space brings a test that reads the number from `window.wide` | none until then: a hope |

## Confirmation

- `TestWriteAsksAWidthForWhatANarrowWindowChanges`, `TestRunRefusesFaultsAndWritesNothing`, `TestModifiersAreTheSignedOnes`, `TestViewsAreEveryChoiceOfTheDocument`, `TestEachScreenKeepsTheColorsOfAWideWindow` and `TestGeneratedFilesAreInLine`.

## Critique

- `.ai-docs/reports/designs/2026-12-24-type-tokens.md`, "Independent critique": the strongest objection, of both critics, is that the first draft dropped a length of `narrow` in silence (A1, B1). It holds, and the refusal is the answer. Then `.ai-docs/reports/reviews/2026-12-25-design-type-tokens.md`: the strongest is that the refusal was written twice, once in the generator beside the one the writer already has (A3). It holds, and the decision changed. Then `.ai-docs/reports/reviews/2026-12-25-implementation-narrow-window.md`, over the code: the strongest is that a program with no CSS was given 75 rem and never told what one rem is (B1). It holds, and `README.md` and the schema of the views say it.

## Consequences

- The views are 30, for 24, and 60 for a test that also reads the two values of `motion`.
- The space and the data find the medium on the default branch.
- The user confirms it before 1.0.0.

## Revisit when

- The space gives the style sheet its narrow window.
