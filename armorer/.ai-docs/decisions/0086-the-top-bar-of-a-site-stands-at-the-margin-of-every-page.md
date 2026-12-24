<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0086. The top bar of a site stands at the margin of every page

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

ADR 0083 puts the seam at 598 px in Evidence and 390 in Product, in a window of 1440, and the top bar hung on it: it moved 208 px between two pages of one site. The user was not told at the sign-off. This ADR wins on the bar; the seam stands. The analysis: `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations.md`, finding 8.

## Drivers

1. What is the same on two pages stands in the same place, from principle 13, consistency.
2. Each page hangs on one seam (ADR 0082).

## Options

| Option | The bar is still | Everything hangs on the seam |
| --- | --- | --- |
| Status quo: on the seam of each page | no: 208 px | yes |
| At the margin of every page (chosen) | yes | all but the bar |
| One seam for every context | yes | yes, but in Product the names keep 20 rem, to leave room for a list and its settings side by side |

## Decision

- Chosen (the user decided): the bar starts at the left margin of the page, in every context.
- Why it wins: on driver 1, and a site is read page after page. It loses the first line of Evidence to the seam; accepted, since title, figures and texts stay on it.
- Details: `.ai-docs/topics/design/space.md`, "The tokens".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| On the seam of each page | driver 1 | `top-bar.png` of the crit, left | a site held one context only |
| One seam for every context | the room of Product | `page.names`: 33 rem in Evidence, 20 in Product | Product had no second column |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The page has one more line of alignment | the bar is counted apart, as the brief does with the menu of a site | the crit of the next round |

## Confirmation

- None yet: a check that the links stand at one x on every page.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations.md`, finding A12, accepted by the user's answer.

## Consequences

- Where a title stands at the margin, as in Brand, it now starts under the bar.
