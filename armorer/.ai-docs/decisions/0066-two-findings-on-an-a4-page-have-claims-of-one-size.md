<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0066. Two findings on an A4 page have claims of one size

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- ADR 0030 lets one element take the largest size in a view, and an A4 page is a view. The data language gives a win, a loss and "not clear" the same size (its brief, the user decided). A page draws each finding it states, the worse one too (ADR 0063). On a page with two findings the three cannot all hold.
- This ADR wins on that line of ADR 0030, for this case only. The report: `.ai-docs/reports/systems/2026-12-24-composition-of-media.md`.

## Drivers

1. Evidence over decoration: a result against the work is not made smaller.
2. The reader knows where to start.
3. No size the type does not have.

## Options

| Option | The worse result keeps its weight | Where to start | Sizes |
| --- | --- | --- | --- |
| Status quo: the rule of the type alone | no | the largest claim | a second claim for A4, not signed |
| One size, the node on the first | yes | the top, and the only node | those signed |
| One finding a page | yes, on a second page that may be lost | clear | those signed |

## Decision

- Chosen: one size (the user decided), 52 px on A4, with the violet node on one finding only: the first that holds (corrected on 2026-12-24; it said "the first").
- Why it wins: on drivers 1 and 3. It loses on 2, where place and node do the work of size; accepted.
- Details: `.ai-docs/topics/design/composition.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The first larger | drivers 1 and 3 | the worse finding reads as a note | the findings were not of one weight |
| One a page | driver 1 | a page is met alone (ADR 0062) | a finding needed the whole page |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The page has no first thing | the node, and the order | `/direzione-critica`, on `sheet-garden.png` |

## Confirmation

- The check of the pieces refuses two texts at the largest size everywhere but on this page.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, "revise". The strongest objection, finding 10, accepted: it covers only two findings that both hold. With the first not clear the page has no node, and with the second not clear the check refuses a correct page. The node goes on the first finding that holds, drawn and checked for both pages in `.ai-docs/reports/systems/2026-12-24-composition-of-media-2.md`.

## Consequences

- The second finding has its tie and its step, with no node, though it holds: one node for each view (ADR 0007).

## Revisit when

- A page needs three findings.
