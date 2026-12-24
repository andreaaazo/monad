<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0048. On a sheet every state has the ink of the text

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- ADR 0045 gives every state the primary ink on "a page printed without colour". Whoever makes a sheet of A4 does not know if it will be printed in colour, in grey, or read on a screen. This ADR wins on that line. The analysis: `.ai-docs/reports/systems/2026-12-24-icon-foundations.md`, "Colour".

## Drivers

1. A state is not lost on any printer (principle 21).
2. One sheet, with no choice to make for each document (principle 10).
3. The PDF on a screen agrees with the web page.

## Options

| Option | No state lost | One sheet | As the web page |
| --- | --- | --- | --- |
| Status quo: one ink only when the printer has no colour | only if someone chooses it | no | yes |
| Always one ink (chosen) | yes | yes | no |
| Always in colour | no: in grey an error is lighter than the text around it | yes | yes |
| In colour, one ink on request | as the status quo | no | yes |

## Decision

- Chosen (the user decided): on a sheet of A4, printed or as a PDF, `color.state.error`, `color.state.warning`, `color.state.success` and `color.state.info` have the value of `color.text.primary`.
- Why it wins: drivers 1 and 2. It loses driver 3, accepted: the four outlines tell the states apart with no colour.
- Details: `.ai-docs/topics/icons.md`, "The place of an icon"; `.ai-docs/code/internal/css.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo, and one ink on request | driver 2 | each document would need a choice and two proofs | sheets were made for one known printer |
| Always in colour | driver 1 | the sheet turned to grey, in the report | nobody printed |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| In one ink a failed row is harder to find | only the error is solid | the owner reads a printed page |

## Confirmation

- None yet. `.ai-docs/reports/designs/2026-12-24-one-ink-in-print.md` brings `medium` with the four states (ADR 0053): the table of signed values then holds the views of `sheet`.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-icon-foundations.md`: the choice holds. Strongest objection, A6: in grey a state is not lost, only lighter, so the ADR "claims more than its evidence". Accepted: ADR 0050 states the reason again, and extends the rule to a web page that is printed.

## Consequences

- A state word on a sheet needs no heavier weight: in the primary ink it has Lc 91 or more. The foundations of the type, not merged yet, give it `strong` for its colour alone.

## Revisit when

- Sheets are made that are only read on a screen.
