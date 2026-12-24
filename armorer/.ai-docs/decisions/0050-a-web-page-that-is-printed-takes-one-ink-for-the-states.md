<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0050. A web page that is printed takes one ink for the states, as a sheet does

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- ADR 0048 gives every state on a sheet of A4 the ink of the text. It does not say what happens when a reader prints a web page: today the states would keep their colours. Found by `.ai-docs/reports/crits/2026-12-24-design-systems-icon-foundations.md`, finding 14.
- The same crit weighed the reason of ADR 0048 again: in grey a state is not lost, since its outline and its words stay, and the error keeps Lc 76.6. It is lighter than the text around it, so what should be seen first is seen last. That is the reason of both decisions.

## Drivers

1. In grey a state is never lighter than the text around it.
2. One rule for every print (principle 10).
3. A print agrees with the screen it comes from.

## Options

| Option | Never lighter | One rule | As the screen |
| --- | --- | --- | --- |
| Status quo: the colours of the screen | no | no | yes |
| One ink when the page is printed (chosen) | yes | yes | no |

## Decision

- Chosen (the user decided): the generated CSS gives the four `color.state` the value of `color.text.primary` when a page is printed. On a screen nothing changes.
- Why it wins: drivers 1 and 2. It loses driver 3, accepted, as in ADR 0048.
- Details: `.ai-docs/topics/icons.md`, "The place of an icon"; `.ai-docs/code/internal/css.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | under `media: print` the error keeps its colour | readers printed only in colour |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A page set to dark is printed with the light ink of dark | the token outputs, not merged yet, print a chosen dark in the light theme, and Brand on its black | tried in `.ai-docs/reports/systems/2026-12-24-icon-foundations-2.md`: in 18 combinations of 18 the states have the ink of the text |

## Confirmation

- None yet. `.ai-docs/reports/designs/2026-12-24-one-ink-in-print.md` designs it: the pinned browser reads the four states while it prints.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-icon-foundations.md`, B12, accepted: the strongest objection to ADR 0048 left without an answer.

## Consequences

- The output of the CSS gains a block for print, and takes the four aliases that `medium` = `sheet` will use.

## Revisit when

- Readers who print say that they need the colours.
