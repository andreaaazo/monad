<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0053. A printed page is the `sheet` of `medium`, and the colours bring it first

- Status: Accepted
- Date: 2026-12-24
- Area: `tokens`
- Decided by: user

## Context

- On paper the four states take the ink of the text (ADRs 0048 and 0050). The tokens have no way to say "on paper": they offer `theme` and `context`.
- The foundations of the type, signed and not merged, name a third modifier, `medium`: `wide`, `narrow`, `sheet`, `slide`, `cover`. In them a page that is printed is a `sheet`.
- The analysis: `.ai-docs/reports/designs/2026-12-24-one-ink-in-print.md`, Choice 1.

## Drivers

1. One source, as data (principles 9 and 12): print, a sheet and every later reader use it.
2. A mistake stops the build (principle 11).
3. Only what is needed (principle 10).

## Options

| Option | One source, as data | A mistake stops the build | Only what is needed |
| --- | --- | --- | --- |
| Status quo: wait for the type | yes, later; until then pages print in colour | yes | yes |
| `medium` now, with `wide` and `sheet` (chosen) | yes | yes: 12 views against the signed values | one file, three names |
| The four names in the generator | no: a decision in code, written again for a sheet | yes | the least |
| A modifier of its own, `print` | yes | yes | two names for one thing, once the type comes |

## Decision

- Chosen (the user decided): `medium` is the last modifier of the document, with `wide`, the default and empty, and `sheet`, which names `medium/sheet.tokens.json`. The generator writes under `@media print` what differs between the two. The type adds its three values and its own tokens later.
- Why it wins: on driver 1. It loses on driver 3, since it publishes three names early; accepted, because they are already signed.
- Details: `.ai-docs/code/tokens.md`, "The files", and `.ai-docs/code/internal/css.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | none of the drivers: the user chose not to wait | the first sign of state waits for this, but also for Inter and for a page that shows a state, and no product links the style sheet yet: waiting would cost little today | the type were merged first |
| The names in the generator | driver 1 | an A4 page made from the tokens would not see them | no sheet were ever made |
| `print` | driver 3 | the type, the space and the composition already use `medium` | print and a sheet needed different inks |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The type changes `medium` before it is merged | the names, the order and the path are those of its prototype | none until both are merged |
| A new value of `medium` is added and the style sheet ignores it | the generator refuses it by name | tried with `slide` |

## Confirmation

- None yet: the increment is not built. It brings the test of the modifiers, the table of the 12 views and the browser on paper.

## Critique

- `.ai-docs/reports/reviews/2026-12-24-design-one-ink-in-print.md`: the choice holds. Strongest objection, A3: from 1.0.0 the old name was to stay beside the new one for one major version, and the generator refuses that. Accepted: see "Consequences".

## Consequences

- The JSON of the resolved views, designed for six, comes after this increment, as a list of the twelve views, each with its input (the user decided). Until it is designed again, its design does not hold.
- `medium`, `wide` and `sheet` are a one-way door from 1.0.0. A renamed value then takes a major version, in this order: the generator learns to accept the old name beside the new one, which it refuses today, and a test shows that both give the same tokens; the document holds both for that major version; the next one takes the old name away.
- Until the type brings `narrow`, `wide` is every window. With it, `wide` starts at 75 rem: a change of meaning, so `narrow` comes before 1.0.0.
- The tokens that the composition gives to a sheet alone are refused today: its increment changes the generator.
- The PDF of a slide or a cover is no `sheet`: ADR 0054.

## Revisit when

- The type foundations are merged.
