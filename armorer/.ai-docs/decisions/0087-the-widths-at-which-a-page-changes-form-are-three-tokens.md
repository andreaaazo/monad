<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0087. The widths at which a page changes form are three tokens, named by what changes there

- Status: Superseded by 0145
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

The seam of ADR 0083 stands from 56 rem, and four more widths lived in the style sheet alone: finding 12 of `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations.md`. The analysis: `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-2.md`, "The seam" and "Space, layout, shape and elevation".

## Drivers

1. One source for each visual value, from principle 12: a value in the style sheet alone is copied by every product.
2. Nothing speculative, from principle 10: no name for a width where nothing changes.
3. A published name is a one-way door, from principle 17.

## Options

| Option | Values outside the tokens | Names to keep |
| --- | --- | --- |
| Status quo: widths in the style sheet | 5 | 0 |
| `window.stack`, `window.seam`, `window.wide` (chosen) | 0 | 3 |
| `window.seam` and `window.wide` only | 1: the width under which values stack | 2 |

## Decision

- Chosen (the user decided): `window.stack` 23 rem, `window.seam` 56 rem, `window.wide` 75 rem. They are written in rem, so they follow the text size of the reader.
- Why it wins: on driver 1, wholly. It adds three names to keep, accepted: each one is read by a rule of the pages.
- Details: `.ai-docs/topics/design/space.md`, "The tokens".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Widths in the style sheet | driver 1 | finding 12 of the crit | the system had one page |
| Two names | driver 1 | a dialog and a table of figures need the third width at 200% of text | no value ever stood beside another on a phone |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A tool needs another width | it asks through the contribution, with its page | none yet: a hope |
| A table of figures folds sooner, under 896 px and no longer under 640 | each value keeps its name beside it | `evidence-1024.png` and the audit at 768 px |

## Confirmation

- None in the project yet. Once the tokens are built, a unit test that the names, the gap, the 512 px of the wide measure and two margins fit at `window.seam`; tried in the sources of the report.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations-2.md`, at the full level. Its strongest finding on this decision, 12: the check of the tokens passes `window.stack` at 5 rem, so nothing holds the three values yet.

## Consequences

- From 1.0.0 a rename is a major version, with an alias.
