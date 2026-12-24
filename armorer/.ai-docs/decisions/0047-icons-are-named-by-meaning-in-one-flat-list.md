<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0047. Icons are named by meaning, in one flat list

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- The brief of the icons (ADR 0042) counts 18 icons, each with one meaning. The foundations give them the names the code uses: `.ai-docs/reports/systems/2026-12-24-icon-foundations.md`. From 1.0.0 a name is a one-way door (ADR 0011).

## Drivers

1. The name stays true when the drawing changes (principle 17).
2. One meaning for each icon (the brief).
3. The same word as the role, where there is one (ADR 0009).
4. Short.

## Options

| Option | Survives a new drawing | One meaning | As the colour roles | Short |
| --- | --- | --- | --- | --- |
| Status quo: the names of the set | no | no: `arrow-down` can mean an order or a download | no | yes |
| Flat, by meaning (chosen) | yes | yes | yes: `info` | yes |
| The task, then the meaning: `action.copy` | yes, but not a new task | yes | in part | no |

## Decision

- Chosen (the user decided): `error`, `warning`, `success`, `info`; `copy`, `retry`, `delete`, `search`, `close`, `menu`; `external`, `download`, `ascending`, `descending`, `previous`, `next`; `checked`, `expand`.
- A name is one word, the meaning. It never holds the picture, a colour, a size or a product. The task and the origin are data beside the name.
- Why it wins: drivers 1 and 4. It loses nothing on the others. In a long list the task in front would keep things in order; 18 names need no order.
- Details: `.ai-docs/topics/icons.md`, "The names".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The names of the set | drivers 1 and 2 | four of the drawings are arrows | the code followed each update of the set with no list of its own |
| The task in front | driver 4, and driver 1 when a task changes | `download` was filed as an action, then as a direction, in this design | the list grew past some tens |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Two teams name one meaning twice | one list, and one sentence of need for each new name | none: whoever signs the name judges it, since a schema sees no synonym |

## Confirmation

- None yet. Increment 1 of the report adds the schema and a test: each name has one file, each file one name.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-icon-foundations.md`: the names hold; "a good choice, with nothing better to propose" (B). Strongest objection, B13: a schema cannot see two names for one meaning. Accepted, and corrected above.

## Consequences

- "Information" in the earlier reports is `info` in the code. The words people read are still those of `/copy-scrive`.

## Revisit when

- The list passes some tens of names.
