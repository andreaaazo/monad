<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0088. A token of the page names the media in which it holds, in its extensions

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

`page.*` (ADR 0083) places text in a window or on a sheet. On a slide and a cover it resolved to the values of a window, with no sign: finding 21 of `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations.md`. The type foundations, not merged yet, already put what the format cannot hold under the key `io.github.andreaaazo.armorer` of `$extensions` (the user decided). The analysis: `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-2.md`, "The media of a token".

## Drivers

1. No silent fallback, from principle 11.
2. One place for each fact, from principle 12.
3. The least work in the reader of the tokens, from principle 10.

## Options

| Option | A wrong use is seen | Places | The reader |
| --- | --- | --- | --- |
| Status quo, or words in a description | no | 1 | takes it |
| `media` in `$extensions` of each token (chosen) | yes: no value on a canvas | 11 | takes it, as the type designed it |
| One list on the modifier `medium` | yes | 1 | refuses it today |
| `page.*` only in the files of its media | yes | 1 | takes it, but Product loses its own `page.names`, since the medium resolves last |

## Decision

- Chosen (the user decided): each value of `page.*` lists `wide`, `narrow` and `sheet` as its media; on any other medium the property has no value.
- Why it wins: on driver 1, with no work in the reader beyond the type's. It loses on driver 2, eleven places; accepted, since a check fails when one is missing. The question to the user said ten.
- Details: `.ai-docs/topics/design/space.md`, "The tokens".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Words | driver 1 | on a slide `page.margin` gave 56 px | no code ever read the tokens |
| One list on the modifier | driver 3 | `internal/dtcg` refuses the key | the reader took extensions of a modifier |
| Files by medium | it changes the page of Product | the order of the resolver, ADR 0083 | contexts resolved after media |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A new override forgets the list | a check of the tokens | the planted fault is caught, `source/results/tokens.txt` of the report |
| Another tool ignores the extension | the format asks tools to keep it, and the description says it in words | none: no other tool was tried |

## Confirmation

- None in the project yet. Once the tokens are built, a unit test that every value of `page.*` names its media, and that the generated CSS gives none on a canvas.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations-2.md`, at the full level. Its strongest findings on this decision: 12, a misspelt medium passes the check; and 14, the generator of the style sheet refuses the modifier `medium` as it is.

## Consequences

- The reader keeps `$extensions` before these tokens enter.

## Revisit when

- The reader reads extensions of a modifier.
