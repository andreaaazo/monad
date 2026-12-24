<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0117. The resolved views are a list, one for each choice, with its `input` and its `tokens`

- Status: Accepted
- Date: 2026-12-24
- Area: `tokens`
- Decided by: Claude, approved by the manager session on the user's delegation

## Context

- ADR 0053 wants the JSON "as a list of the twelve views, each with its input" (the user decided). It names neither the member that holds the colours, nor who says how many views there are.
- This ADR wins on two lines: on ADR 0038, "the JSON writes all the six views" and its "180 values"; on ADR 0053, the number twelve. The number is the one the resolver document gives: 24 since `slide` and `cover` entered it.
- The analysis: `.ai-docs/reports/designs/2026-12-24-resolved-views-list.md`.

## Drivers

1. A program takes the right colour, or stops (principle 11).
2. One source for each fact (principle 9).
3. Essential only (principle 10).

The list, and `input` in each view, are the choice of the user: a constraint, not a driver.

## Options

| Option | The right colour, or a stop | One source | Essential only |
| --- | --- | --- | --- |
| Status quo: `views.<theme>.<context>` | no: a third choice has no place, and paper is lost | the depth is written in the generator | six views |
| `input` and `tokens`, no number written (chosen) | the whole `input` finds one view, or none | the document says how many; a test compares the choices | one map for every type to come |
| `input` and `colors`, a sibling for each later type | the same | the same | a public name for each type, and an encoder whose bytes Go does not promise from one build to the next |
| `input` and `tokens`, with 12 in the schema | also refuses a file cut short | the number stands in the schema too | one more line to change with each medium |

## Decision

- Chosen: `views` is a list with one view for each choice of the resolver document, in the order in which the document gives them. A view has two members: `input`, the choice, with one context for each modifier; and `tokens`, each role by its name. No file, schema or test writes how many they are.
- A reader finds a view by its whole `input`, never by its place.
- On a sheet a program takes the light theme, as a web page does (ADR 0040). The dark sheets stay in the list.
- A slide or a cover that a program writes to a file, as a PDF or an image, takes the theme that who makes it chose, or else light, and the colours of the views: never what the machine that writes it prefers or forces. No reader is there yet, and its PDF looks as its screen (ADR 0054). One shown on a screen has a reader, whose theme and forced colours hold. Decided by the manager session on the user's delegation, in `.ai-docs/reports/reviews/2026-12-24-resolved-views-list.md`; the runner-up, an open point until the pieces are drawn, left the same cover dark or light by the machine that wrote it.
- Why it wins: on the first two drivers. It loses one thing against the number in the schema: a file cut short passes the schema. Accepted: our test refuses it, and a reader finds no view and stops.
- Details: `.ai-docs/code/internal/views.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | ADR 0053 | the document had two modifiers |
| `colors` | driver 3 | members in the order of RFC 8785 put `input` after its colours, right above those of the next view (tried) | the first reader were typed, and wanted one type in each map |
| The number in the schema | driver 2 | with `slide` and `cover` it would be false at once (tried: 24 views) | someone checked a file that our generator did not write |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A new medium is left out of the file in silence | the choices of the file are compared with those of the document | `TestViewsAreEveryChoiceOfTheDocument`, tried with the generator of the canvases: it fails |
| A new medium enters with no rule for who reads it | the sentence of a modifier is tied to its values | `TestReadersOfTheViewsAreToldEachChoice`, tried: it fails |
| A program prints a dark sheet, which is in the list | the rule stands in the schema and in `README.md`, word for word | the same test holds the words; that a program follows them is a hope |

## Confirmation

- The three tests above and `TestWriteGivesTheWholeFile`, which holds the shape. They come with the increment.

## Critique

- `.ai-docs/reports/reviews/2026-12-24-design-resolved-views-list.md`: the strongest objection is that the case for `tokens`, one map for every type to come, is true of the name and not of the contract, since the closed schema refuses the first type (finding 5, critic A). It holds. The name stays, and "Consequences" now says what each arrival costs.
- `.ai-docs/reports/reviews/2026-12-24-resolved-views-list.md`: the strongest finding on the code is that the rule for forced colours was tested in two pieces, so it could say the opposite with every test green (finding 1, critics A and B). It holds, and its fix is in that report.

## Consequences

- `input`, `tokens`, the rule of the sheet and that of a file are one-way from 1.0.0 (ADRs 0011 and 0012). The user has not confirmed them yet: principle 17 asks for that yes before 1.0.0.
- The schema is closed, so it refuses what it does not name. Each of these comes before 1.0.0, or is a major version after it: a new value of a modifier (`narrow`), a new modifier (`motion`), the first token of a type that is no colour. A new role of colour is a minor version, as ADR 0011 says.
- A token that is no colour stops the file, by name, until its type has a form in it. The measures of the canvases are left out by name on `sheet`, `slide` and `cover` alone, and the type will be too. This is provisional: each group enters `tokens` with its form.

## Revisit when

- The first token that is no colour enters the file, or `motion` does (ADR 0060): with five media it makes 60 views, 384 kB, for the same colours.
