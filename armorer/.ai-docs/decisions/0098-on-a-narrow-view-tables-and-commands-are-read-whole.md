<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0098. On a narrow view tables and commands are read whole, with no scroll to the side

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Its number was 0038 until 2026-12-24, when it met the default branch.
- At 18 px a table of words or a long command is wider than a phone, and one table of `CONTRIBUTING.md` is wider than its column on a computer. The brief left the form to the user, on renders. The analysis: `.ai-docs/reports/systems/2026-12-23-type-foundations.md`, "What is wider than the view".

## Drivers

1. Nothing is lost at 320 px or at 200% (ADR 0031).
2. What is hidden is known to be there.
3. A short page.

## Options

| Option | Nothing lost | Nothing hidden | Short page |
| --- | --- | --- | --- |
| Status quo: each page decides | not known | not known | not known |
| All in view (chosen) | yes | yes | no: the table of the CI jobs is long at 390 px |
| A scroll to the side | yes, for who scrolls | no: at 390 px the first column of a table of words is seen, and nothing says that there are more | yes |

## Decision

- Chosen (the user decided). A table of figures keeps its columns, with the name of the row on a line of its own; under 368 px each value stands beside its label. A table of words puts each cell under its label.
- A command wraps, with the rest of the line two characters in. What is copied is the whole line.
- Why it wins: on the first two drivers. It loses on length, accepted by the user.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | none of the pages says how | never |
| A scroll to the side | driver 2 | `tables.png`, `tables-wide.png` and `commands.png` of the report | a table had many columns to compare across rows: it would then need a component of its own |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A wrapped command is read as two | the indent | seen in `commands.png`; not tried with people |
| A table taken apart loses its meaning for a screen reader | each part keeps its role in the markup, and a cell whose column header is hidden carries the label | what Chromium gives a screen reader at 1440, 390 and 320 px has the same tables, rows, row headers and cells; no screen reader was tried |

## Confirmation

- None automated yet: no component and no page is built. The audit of the pages, planned, refuses what is wider than its view.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`: ready with fixes. Its strongest finding: a wrapped comment starts where a wrapped command does, and reads as one (finding 13); the place of a break inside code is not settled (finding 15). The form stands.

## Consequences

- The components of the table and of the command, when a product needs them, start from these forms.

## Revisit when

- A table with more than five columns of figures enters a page.
