<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0054. The PDF of a slide or a cover keeps the colours of the states

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- ADRs 0048 and 0050 give the states one ink on a sheet of A4 and on a web page that is printed. A browser makes every PDF by printing, so the rule under `@media print` also reaches the PDF of a slide, which neither names.
- The foundations of the type, signed and not merged, want the PDF of a slide equal to its screen.
- The analysis: `.ai-docs/reports/reviews/2026-12-24-design-one-ink-in-print.md`, finding 1.

## Drivers

1. A slide looks the same on the screen and in its PDF.
2. In grey a state is never lighter than the text around it.
3. One rule for every print (principle 10).

## Options

| Option | As its screen | Never lighter in grey | One rule |
| --- | --- | --- | --- |
| Status quo: every PDF takes one ink | no | yes | yes |
| A slide and a cover keep the colours (chosen) | yes | no | no |

## Decision

- Chosen (the user decided): in the PDF of a slide or a cover the four states keep the colours of the screen. A web page that is printed, and a sheet, keep one ink.
- Why it wins: on driver 1. A slide is seen on a screen, in its PDF too. It loses drivers 2 and 3, accepted.
- Details: `.ai-docs/topics/icons.md`, "The place of an icon"; what the generator does with a slide today, `.ai-docs/code/cmd.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the same slide before and after the rule, in the review | decks were printed on paper, in grey |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The style sheet gains slides and their PDF stays in one ink | the generator refuses the value `slide`, so its increment changes the rule | tried; that increment tests the PDF of a slide |

## Confirmation

- None yet: the style sheet draws no slide.

## Critique

- `.ai-docs/reports/reviews/2026-12-24-design-one-ink-in-print.md`, A1, which found the case. No critic read this ADR after the choice.

## Consequences

- The increment that brings `slide` and `cover` to the style sheet gives them their colours back in print.

## Revisit when

- Decks are printed on paper.
