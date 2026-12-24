<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->
# 0120. A group of tokens enters a generated file with its form, or its name enters what that file leaves out

- Status: Accepted
- Date: 2026-12-24
- Area: `tokens`
- Decided by: Claude, approved by the manager session on the user's delegation

## Context

- A token that is no colour and no primitive stops `task generate`. It holds back four signed works at once: the space, the type, the data and the motion.
- The style sheet and the JSON of the views share one list of what they leave out (ADR 0117), so a group that enters one of them must enter both.
- **This ADR wins on two lines of ADR 0117**: "one view for each choice of the resolver document", and `input` "with one context for each modifier". `motion` (ADR 0060) would make 48 views of the 24, and 317 kB of 158, with every colour written twice.
- The analysis: `.ai-docs/reports/designs/2026-12-24-values-in-the-style-sheet.md`, Choice 1, corrected by `.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md`.

## Drivers

1. No token vanishes unseen (principle 11).
2. No work waits for another (principle 17: each reverted alone).
3. Essential only (principle 10).

## Options

| Option | Nothing vanishes | No work waits | Essential only |
| --- | --- | --- | --- |
| Status quo: one list for both files, no value but a colour | yes | no: tried, each of the four stops | yes |
| A form, or a name in the list of that file (chosen) | yes: a group with neither stops by name | yes: tried alone, and all four in three orders, for the same bytes | one list for each file |
| A form in both files at once | yes | no: the type waits for a form of its styles in two files | a shape in the JSON that nobody reads |
| Drop what is no colour | no | yes | the least |
| A mark on the token, in `$extensions` | yes | yes | a public name in the data for a matter of our files |

## Decision

- Chosen: `cmd/generate` holds one list for each file, by the start of the path. A group whose type has a form is written, unless it is named there; one with neither a form nor a name stops the file with its name. With the writer of that design the style sheet writes a length and a line. The styles of the type and the times of the motion each need a form of their own in the writer: one string for a token does not hold them.
- The measures stay out of the JSON, by name, until a program reads them there (decided by the manager session on the user's delegation).
- **What changes of ADR 0117**: a choice that changes only what the file leaves out is left out with it. `motion` is the one. The views are then those of `motion: full`, and their `input` does not name it. A view is dropped only when it holds what the kept one holds: otherwise the command stops and names it. `motion` enters `input` with the first value of the file that it changes, before 1.0.0. The rest of ADR 0117 stands: every other choice has its view.
  Decided by the manager session on the user's delegation, on 2026-12-24. The user confirms it before 1.0.0.
- Why it wins: on the second driver, and it ties on the first. It costs a word that a later work takes out again.
- Details: `.ai-docs/code/tokens.md`, "The lines of each work".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | each signed set laid over the code stops both files | one work alone were waiting |
| Both forms at once | drivers 2 and 3 | the independent design chose it; the type plans its styles in the sheet and in the views as two later increments | a program read the measures from the JSON today |
| Drop by type | driver 1 | refused already (`.ai-docs/code/cmd.md`) | never |
| A mark on the token | driver 3 | inferred | people outside this repository chose what a file leaves out |
| `motion` in the views at once | driver 3 | tried: 48 views, the same colours twice, and a reader must name a choice that changes nothing | a program read the times from the JSON today |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A group stays on the list for good | its work names the increment that takes it out; the JSON is on the list of what comes before 1.0.0 | none: a hope |
| The views take the list of the sheet | the views refuse the first group that only the sheet writes | tried with the space and with the data: both stop. Until then the two lists are equal, and no test sees it |
| A group of lengths that nobody named, as `window.seam`, is published by the style sheet with no stop | `TestSheetHoldsTheRolesAlone` compares the properties with the signed names, both ways | tried: with that word out, the sheet gains `--window-seam`. The test reads the signed lengths from the increment of the space |
| Two works change the same two lines | both words stay | the four laid together |
| A colour that only less motion changes is dropped with its view | the command compares each dropped view with the kept one | tried: planted, it vanished from both files with no error; with the comparison both stop. Two cases of `TestRunRefusesFaultsAndWritesNothing`, with the motion tokens |
| A test is weakened to let `motion` out, and a medium goes with it | the three tests of the views leave out that one name, written once | tried: with the canvases dropped too, `TestViewsAreEveryChoiceOfTheDocument` fails |

## Confirmation

- `TestRunRefusesFaultsAndWritesNothing`: a group with neither a form nor a name, "a weight among the roles" and "a size among the views".

## Critique

- `.ai-docs/reports/reviews/2026-12-24-design-values-in-the-style-sheet.md`: the strongest objection is that the motion contradicted ADR 0117 unsaid, and could drop a colour in silence (finding 1, critics A and B, and the author). It holds: the decision above answers it. The two critics also proved false that a later work "adds its text in one function" (finding 2).

## Consequences

- The type and the motion may leave their tokens out before the style sheet learns the values; the data and the space ship after it. To write the styles of the type waits for `window.wide`, a token of the space.
- The schema of the views is closed: a group that enters the JSON after 1.0.0 is a major version (ADR 0117).

## Revisit when

- A program reads the measures or the times from the JSON.
