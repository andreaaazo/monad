<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0038. Armorer writes two outputs from the same resolved tokens: a style sheet of its roles, and every view resolved in JSON with its HEX values

- Status: Accepted
- Date: 2026-12-23
- Area: `armorer`
- Decided by: user

## Context

- ADR 0024 lists what is generated: "the resolved permutations, the pair matrix, the provenance, CSS and Figma". It gives no form to any of them. This ADR gives one to the first and to the CSS, and says that they are the two outputs. The matrix and the provenance are evidence, not outputs; the sync to Figma, later, reads what the Go code generates.
- `.ai-docs/topics/design.md` said of every generated file "they hold OKLCH and no `hex`" (ADR 0008). This ADR wins on that line for the JSON: Qt lists no OKLCH among its color formats (`QColor::fromString` and the QML type `color`, Qt 6.12.1).
- The CSS signed on 2026-12-21 (`.ai-docs/reports/systems/2026-12-21-colour-foundations.md`) had two faults, seen in Chromium 159: a page with no attribute stayed white on a dark system, and native controls stayed light in the dark theme.
- The analysis: `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md`, corrected by its review, `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`.

## Drivers

1. The signed colors, in every combination of ADR 0025 and every nesting of ADR 0018.
2. One source for each fact (principle 9).
3. The native mechanism (principle 8), and essential only (principle 10).

The two outputs, and the HEX values in the JSON, are the choice of the user: a constraint, not a driver.

## Options

| Option | Signed colors everywhere | One source | Native and essential |
| --- | --- | --- | --- |
| Status quo: the prototype of the signed report | no: the two faults above | the dark values three times | layers alone |
| `light-dark()` and `color-scheme`, and one JSON file of our own (chosen) | yes: 114 views of 30 roles in Chromium, and beside the CSS of a product in 5 cases of 6 | light and dark in one line; Brand and the JSON repeat values on purpose | yes: one switch, the property made for it |
| The signed blocks with `color-scheme` added, and six DTCG files | yes, and beside the CSS of a product in 4 cases of 6 | the dark values three times | a reader of the JSON needs a DTCG reader |

## Decision

- Chosen (the user decided):
  - **Two outputs,** the CSS and the JSON, each in an increment of its own, from the same resolved tokens.
  - **The CSS** holds the roles and no primitive, in OKLCH. A role is one `light-dark()`, and `color-scheme` chooses. The two layers `armorer.theme` and `armorer.context` stay as signed.
  - **It is protected from the CSS of a product:** `color-scheme` is `!important` where the reader chose and where a context fixes it, and Brand writes each of its 29 values that differ. Without this, one line of a product, `:root { color-scheme: light dark }`, cancelled the choice of the reader and made a Brand page unreadable.
  - **A page with no attribute draws its ink and its ground too,** and native controls follow the theme. The CSS styles no control: `README.md` says which roles a field takes.
  - **The JSON** holds each role resolved, in OKLCH and in HEX, with a schema of its own.
- Chosen by the design: the JSON writes all the six views, those that are equal too, so that its reader needs no rule.
- Why it wins: on the first driver, and by one case: a color that a product builds on a role also follows a nested theme, which the blocks cannot give. It loses where a part of a product sets its own `color-scheme`, and on the empty native field, both below.
- Details: `.ai-docs/topics/design.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the render of the report, `signed-and-new-on-a-dark-system.png` | — |
| The signed blocks with `color-scheme` | driver 1 | a card set at `:root` from a role, in a dark or a Brand section: Lc 0, against 95 | a token that is not a color changed with the theme: `light-dark()` takes only colors and images |
| Six DTCG files | driver 3 | groups, `$type` and `$root` must be read by each reader | the first reader of the JSON were a DTCG tool |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A script reads `--color-…` and gets the text `light-dark(…)` | it reads the color of an element, or the JSON; `README.md` says so | none: no product yet |
| A part of a product sets its own `color-scheme`, and its roles change under a ground that does not | it sets `data-theme` instead; `README.md` says so | tried: Lc 0 on a dark page; no test, as no product exists |
| In dark, an empty native field is under the target of ADR 0006: its placeholder at Lc 21, its edge at 36 | it takes its ground, edge and placeholder from the roles: 60 and 49 | measured; a test comes with the field component |
| A product registers a role with `@property`, which freezes it at the root | `README.md` says not to | tried: a dark section then gets light ink; no test, as no product exists |

## Confirmation

- The browser test of the style sheet, with that line of a product and a theme section inside Brand, the literals of the 180 values of the JSON, the schema, and the check that keeps the generated files in line. Each comes with its increment.

## Critique

- `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`. The strongest objection: one common line of a product cancelled the choice of the reader and made Brand unreadable, which the signed CSS did not. It ended in the protected form (the user decided).

## Consequences

- An output that needs a third form (another platform) is a new decision.
- A name, an attribute, a layer or a member of the JSON is a published interface from 1.0.0 (ADRs 0011 and 0012).

## Revisit when

- The first persistent consumer, before 1.0.0; or a token that is not a color changes with the theme.
