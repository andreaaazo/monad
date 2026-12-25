<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0126. The label of a destructive fill may miss its contrast by a little on a Brand sheet of A4

- Status: Accepted
- Date: 2026-12-25
- Area: `tokens`
- Decided by: the manager session on the user's delegation; to be confirmed by the user, whose target it misses (ADR 0006)

## Context

- ADR 0124 measures each style at its own size, and says: "On a sheet the fills of an action hovered or pressed are left out: nothing is pressed on paper. There 4 pairs would miss, 73.8 for 75."
- The reason is not whole. `color.action.destructive.pressed` is the fill "while pressed, or inside its confirmation", so it can stand on a page with nothing pressed.
- It is also the only fill that misses. On a dark sheet the label of the primary one has Lc 95.0 at rest, 85.6 hovered and 78.3 pressed, for the 75 that ARC asks at 16 px and weight 500.
- This ADR completes 0124, and wins on that line.
- Where it can be met: any page of Brand printed with a confirmation open, since Brand keeps its dark colours on paper. A web page that is printed is a `sheet` too (ADR 0053), with the 16 px of its text, once the style sheet holds the styles; until then it prints its own size. The four pairs are Brand, in both themes, and the dark sheets of Evidence and Product, which no product should take: `README.md` asks for light on a sheet, and there the pair has 92.1.

## Drivers

1. No silent value (principle 11): a miss is written where it is accepted, with its numbers.
2. The least to build (principle 10).

## Options

| Option | No silent value | Least to build |
| --- | --- | --- |
| Status quo: each fill hovered or pressed left out on a sheet | no: the reason hides the confirmation, and two fills that hold are not measured | nothing |
| Every fill measured, and this one expected at 73.8 (chosen) | yes: a colour that moves it fails the test | a literal in the test of the styles |
| `/sistema-progetta` gives Brand a lighter fill, or the label another weight, on a sheet | yes | a second red, or a second weight, for a page printed by accident |

## Decision

- Chosen: the miss is accepted, 73.8 for 75. On a sheet the test of the styles measures every fill, and expects this one alone among those that miss, at that number.
- Why it wins: on the first driver over the status quo, on the second over a colour of its own. A confirmation is open only until it is answered, and a page printed then is an accident.
- Details: `.ai-docs/topics/design/type.md`, "Open points".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the words of `color.action.destructive.pressed`; the four values above, measured | the fill were for the press alone |
| A fill or a weight of its own | driver 2 | inferred: no product prints a confirmation today | a document showed a confirmation on purpose, as a manual |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The miss grows with a colour that changes | the pair is signed at 73.8 in Brand, whatever it must hold | `TestPairsAreTheSignedOnes`; and the number expected on a sheet, with the increment of the styles |

## Confirmation

- On a sheet, `TestTextHasTheContrastOfItsSize`, with the increment of the styles, which brings it: before that no test holds the miss there.

## Critique

- `.ai-docs/reports/reviews/2026-12-25-implementation-weights-of-the-pairs.md`. B3 found the reason of 0124 against the words of the token. The strongest over this ADR is B6: its first draft left out fills that hold, the commonest one among them. Both hold, and the decision changed.
- A critic of the styles found, before this ADR shipped, that it kept a printed web page out of the miss, against ADR 0053. It holds, the context changed, and the miss stays accepted: the cause is the same (the manager session, on 2026-12-25).

## Consequences

- No colour changes, and no line of 0124 but that one.
- The styles enter without the condition that, in their draft, left out the fills hovered or pressed.

## Revisit when

- A document prints a confirmation on purpose.
