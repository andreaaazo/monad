<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0129. A chromatic step exists because a role takes it, and its family waits for a role that asks

- Status: Superseded by 0130
- Date: 2026-12-24
- Area: `design`
- Decided by: Claude, approved by the manager session on the user's delegation; the signature of the user is pending

## Context

- The neutrals come from a rule (ADR 0024). The eight chromatic steps are written by hand, and the user felt that part of the colours is missing.
- **This ADR wins on one line of ADR 0024**, "Revisit when: … a family of chromatic steps per hue", which does not say when that happens. The rest of ADR 0024 stands.
- The analysis: `.ai-docs/reports/systems/2026-12-24-chromatic-steps.md`.
- Constraints, all of the user: one meaning for the violet in a view and no colour for a product (ADR 0005), route B (ADR 0007), quiet data (ADR 0014), APCA (ADR 0006).

## Drivers

1. No colour without a meaning, from the brief of the colour: its readers take any colour for data.
2. Nothing speculative (principle 10).
3. One source for each value (principle 9).
4. What a person can tell apart, by more than hue (principle 21).

## Options

| Option | Meaning | Speculative | Source | Told apart |
| --- | --- | --- | --- | --- |
| Status quo: eight steps by hand, an unused one passes every test | yes, by care alone | an unused step can enter | a signed table | four greys at least 0.080 apart in light, 0.048 in dark, in OKLab |
| Eight steps by hand, and a test that refuses one with no role (chosen) | yes | no | a signed table | the same |
| The same eight, from a tent for each hue | yes | a rule for steps that exist | 8 numbers in place of 8 values | the same |
| Full families from that rule, 36 steps | three of the four hues already mean a state | 28 steps with no role | a rule | the best four hues at least 0.105 in light, 0.034 in dark |

## Decision

- Chosen: a chromatic step enters only with the role that takes it, in the same change, by `/sistema-progetta` and the signature of the user, and leaves with its last role. A test holds it.
- The rule for each hue is tried again when a signed role asks for a step that nobody has chosen. The report keeps the rule and the 36 steps ready.
- Signal Violet and Resonance Ember get no family: the first has one meaning in a view; the card of the second refuses functional meanings, and near the lightness of the warning it could be taken for it.
- Delete keeps one fill in its confirmation, and the lines of ADR 0092 tell its states. The first button changes its fill too: the difference is written in the description of the role.
- Why it wins: on drivers 1 and 2. It loses to the families on driver 4, which is accepted: each series has its name and its marker.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | a red with no role, in the signed tables, left every test green | never |
| The same eight, from a rule | drivers 2 and 3 | 654 tents hold the one step of hue 274 | a hue had more signed steps than numbers in its rule |
| Full families | drivers 1 and 2 | no signed use without a role in the table of the report | the user opened again quiet data or the states without a ground |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A product writes a HEX by hand instead of asking | the road to ask, and steps already computed | none: a hope until the first product has its check |
| A role made up to let a step in | the signature of the user on each role | none: a person reads it |

## Confirmation

- `TestEachColorStepHasARole`, once its increment ships: `.ai-docs/reports/designs/2026-12-25-chromatic-step-role.md`. Seen to fail on an unused step, in any group but the brand, and on one left behind by its role.

## Critique

- The report above, "Independent critique": one `critic-visivo`, 12 findings, all accepted. The strongest: the families were drawn worse than they are. Drawn at their best they are told apart better than the greys, so the choice rests on meaning and need alone.

## Consequences

- A component that needs a new step passes by `/sistema-progetta` first.
- Colours for code, for a diff and for a heat map have no role: each has what starts it in "Open points" of the report.

## Revisit when

- The user, seeing the images, wants a richer palette: route C of the report starts there.
