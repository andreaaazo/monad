<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0045. The signs of state are those people know from the road, and only the error is solid

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- The signed brief of the icons (ADR 0042) asked three routes for the four signs of state and for the place of an icon beside its word. They were explored apart and judged by a visual critic: `.ai-docs/reports/directions/2026-12-23-icons.md`. The three share the 14 icons of Atlassian (ADR 0043), the size of an icon, the colours and the type.

## Drivers

1. Nobody has to guess what a sign means: the proposition of the brief.
2. As quiet as its word, but for an error: criterion 6 of the brief.
3. Told apart with no colour and no words, no pair over 0.75: criterion 5.
4. Specific, from principle 20.

Constraints of the user: four different outlines with the known marks inside, on the grid, the stroke and the corners of the set (ADRs 0041 and 0042).

## Options

The certainty is that of the critic, who named the four signs in grey with no words, before the corrections. The worst pair is that of the corrected signs.

| Option | Weakest certainty | Quiet but for an error | Worst pair | Specific |
| --- | --- | --- | --- | --- |
| Status quo: the drafts of the colour foundations | not asked | yes | 0.81, fails | no |
| A · Stop, danger, notice: you know them from the road (chosen) | 90% | yes: only the error is solid | 0.65 | no: the outlines could be any product's (critic) |
| B · A sign weighs what it asks of you | 65% | nearly: the warning is solid too | 0.70 | in its idea, half in its form |
| C · What holds stands on the line, what failed on its point | 60% | yes, the error too | 0.65 | yes |

## Decision

- Chosen: A (the user decided on 2026-12-23).
  - The error is a solid octagon with a cross cut out; the warning a triangle in line with "!"; the success a ring in line with a check; the information a low, wide board in line with "i".
  - Only what stops the reader is solid, for a new state too.
  - An icon stands before its word; after it only what leads on. A wrapped sentence stays right of its sign.
  - On a page printed without colour every state takes the primary ink.
- Why it wins: first on drivers 1 and 2. First in the ranking of the lead, who explored it, and of the visual critic. It loses to B and C on driver 4; accepted, since the brief asks for signs people know already.
- Details: `.ai-docs/topics/icons.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 3 | the octagon in line beside the ring measures 0.81 | never |
| B | drivers 1 and 2 | error and success named with 65 and 70% of certainty, before both were drawn again; a list of many warnings gets heavy | finding what is left to do weighed more than a quiet page, or the states grew to more than four |
| C | driver 1 | the leaning page named a warning with 60% of certainty, and a triangle would end its idea | signs of its own weighed more than signs people know |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The signs are ordinary | what is Armorer's own is the rule, one solid sign among outlines | the swap test at the first crit of the foundations |
| The critic did not see the corrected signs | `/sistema-progetta` judges them again | its critique, with the four signs in grey and no words |
| The octagon softens into a disc at 18 px | corners of 0.5, and the solid ground tells it from the ring | the limit of 0.75, by the script of the brief |
| The cross is also the icon of Close | bare in a button there, in a solid plate beside a sentence here | the recognition test with people |

## Confirmation

- None automated yet: no icon is in the repository. Once the signs are, a test that no pair is over 0.75 at 16, 18 and 20 px, and that only the error is solid.

## Critique

- `.ai-docs/reports/directions/2026-12-23-icons.md`, "Independent critique": 16 findings, all accepted but for one half of a minor one. The strongest objection to A is that its signs are interchangeable; it is accepted as the price of signs people know.

## Consequences

- The drafts of the colour foundations are replaced when the foundations of the icons are signed.
- The solid sign of the error is met on the ground of its page: what is cut out shows that ground, so it needs no second colour.

## Revisit when

- The recognition test shows that people do not name one of the four.
- A page of Monad holds a state that none of the four says.
