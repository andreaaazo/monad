<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0013. The grammar of names gains a variant slot and one token per state: `color.<category>.<role>[.<variant>][.<state>]`

- Status: Accepted
- Date: 2026-12-20
- Area: `design`
- Decided by: user

## Context

- The crit of the colour foundations found three names that stretched ADR 0009 (finding 19 of `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations.md`): an ordinal where the state goes (`data.series.1`), one token for two states (`border.control.hover`), and a role with no rest value (`action.destructive.pressed`). This ADR wins on the order of the parts of a role's name; the rest of ADR 0009 stands. Report: `.ai-docs/reports/systems/2026-12-20-colour-foundations-2.md`.

## Drivers

1. Each name says its role and state exactly, so the grammar test can check it (principle 3).
2. No product exists yet: the names are free to change in 0.x (ADR 0011).

## Options

| Option | Exact | Change to names |
| --- | --- | --- |
| Status quo: ADR 0009 as written | no: three names outside it | none |
| A variant slot, one token per state (chosen) | yes | one token added |
| Rename to fit ADR 0009 (`color.data.1`, one "engaged" state) | yes | four renames, a new state word |

## Decision

- Chosen (the user decided):
  - a role is `color.<category>.<role>[.<variant>][.<state>]`;
  - a variant may be the ordinal of a set (`color.data.series.1`);
  - each state is its own token (`color.border.control.hover`, `color.border.control.pressed`);
  - a role that exists in one state only is written with that state (`color.action.destructive.pressed`).
- Why it wins: the names stay, and the grammar describes them. It costs one token.
- Details: `.ai-docs/topics/design.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | exactness | finding 19 | never |
| Renames | change for no gain | four renames | a variant slot confused a product |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A variant used where a role is meant | the grammar test, and `/sistema-progetta` judging each new name | the grammar test of the plan |

## Confirmation

- The grammar test of the plan (`source/tools/tests.mjs` of the report: pass).

## Critique

- `.ai-docs/reports/crits/2026-12-20-design-systems-colour-foundations-2.md`: the strongest objection is that the grammar test accepts any word as a variant or a state, so it cannot catch the risk this ADR names (finding 19, critic B, reproduced). Accepted: closed sets of variants and states.

## Consequences

- `color.border.control.pressed` is added.

## Revisit when

- A role needs a part the grammar does not hold.
