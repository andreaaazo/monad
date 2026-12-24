<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0037. With no theme chosen, the page keeps the preference of the system where a browser imposes dark

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- ADR 0025 gives the order of the theme: the choice of the reader, the preference of the system, then light. It says nothing of a browser that imposes dark by itself, as Chrome does with its automatic dark theme. The style sheet left a page with no attribute open to it, and its doc called that a consequence of ADR 0025, which it is not.
- On a light system such a page turns dark. The roles take their dark values, then the browser darkens again the light ones that are a ground.
- The analysis: `.ai-docs/reports/crits/2026-12-24-style-sheet.md`, finding 2.

## Drivers

1. A figure says what is true: no bar disappears (principle 21).
2. The order of ADR 0025.
3. The wish of the reader who asked the browser for dark.

## Options

| Option | A light system, dark imposed | A dark system, dark imposed |
| --- | --- | --- |
| Status quo, `light dark` | the strongest bar at Lc 0 on its panel, the filled button at Lc 0 on the page | right |
| `only light dark` on `:root` (chosen) | the light page, whole: the bar at Lc 88, the button at 97 | right, the same page |

## Decision

- Chosen (the user decided): `:root` takes `color-scheme: only light dark`. It is not `!important`, so a product can still change it.
- Why it wins: it is the native word for this, and the first two drivers ask for it. It loses on the third: that reader gets a light page until they choose a theme in the product.
- Details: `.ai-docs/code/internal/css.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | `no-attribute-imposed-dark.png` of the crit, first page | a browser imposed dark without darkening the roles again |
| A script of the product that writes `data-theme` from the preference of the system | driver 1, in every product that forgets it | the critic's own fix, not tried | the style sheet could not hold it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A browser imposes dark by other means, and ignores `only` | none | tried in the pinned Chrome alone |
| The reader who wants dark does not find it | the product offers the choice, as ADR 0025 asks | none: no product yet |

## Confirmation

- `tokens/browser_test.go` expects light on a light system where the browser imposes dark, and fails without `only`; beside a product's own `color-scheme: light dark` it expects dark, which shows that the browser did impose it. The images are in the folder of `.ai-docs/reports/reviews/2026-12-24-implementation-style-sheet.md`.

## Critique

- `.ai-docs/reports/crits/2026-12-24-style-sheet.md`. The strongest objection, of the critic of the system: a reader who asked the browser for dark gets a light page until they choose. The user weighed it and took it as the cost.

## Consequences

- `README.md` may say with no exception that the page is light or dark as the system prefers.

## Revisit when

- A product ships to phones, where this setting is met most.
