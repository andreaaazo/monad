<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0151. A view says the strength of a colour that is not whole in a member of its own

- Status: Accepted
- Date: 2026-12-26
- Area: `armorer`
- Decided by: the manager session, on the user's explicit delegation of 2026-12-26

## Context

- The veil behind a dialog (ADR 0143) is the first colour of the tokens that lets something through: 0.75 in light, 0.55 in dark. The reader refuses an alpha today, and each view (ADR 0038) writes a colour as three components and a HEX of six figures: a program that reads it would paint the page away.
- The views are a published interface: a program of any language reads them, Qt among them.

## Drivers

1. No silent mistake, from principle 11: a program that knows nothing of the strength is told, or at worst paints the colour whole.
2. A program that reads today's colours goes on, from principle 17.
3. One value, one place, from principle 9.

## Options

| Option | No silent mistake | Goes on | One place |
| --- | --- | --- | --- |
| Status quo: no strength | no: the veil is a wall | yes | no: a number by hand in each program |
| A member `alpha`, there only when the colour is not whole; `hex` keeps six figures (chosen) | yes, but for who reads `hex` alone: a whole colour, and the right one | yes | yes |
| `hex` of eight figures | **no: another colour in Qt** | no: the length changes | yes |
| The veil left out of the views | yes | yes | no: the style sheet has it, a program does not |

## Decision

- Chosen: `alpha`, a number over 0 and under 1, both ends out, which the schema of the views says; it is there **only** where the colour is not whole. The style sheet writes it inside the colour, `oklch(0.96 0.0053 313.27 / 0.75)`.
- **Why not eight figures:** the web reads `#RRGGBBAA` and Qt `#AARRGGBB`. Tried on 2026-12-26: `Qt.color("#F3F1F4BF")`, the veil of light, is red 241, green 244, blue 191 at 0.95, a pale yellow, in `qml6` and in PyQt6 6.10.2. The same text gives another colour, with no error.
- Three conditions of the manager session: a test refuses a colour that is not whole with no `alpha`, and a whole one that has it; the two ends stand in the schema; the changelog says in one line what who reads `hex` alone sees.
- Details: `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, "Plan", 4. The veil was built on 2026-12-30 at 0.79 in light and 0.6 in dark, where this text says 0.75 and 0.55: `.ai-docs/topics/design/space.md`, "What covers".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Eight figures | driver 1 | the trial in Qt above | every platform read them in one order |
| `alpha` on every colour, 1 for the whole ones | driver 2, by a little: 1 on each colour of each view says nothing | none needed | most colours let something through |
| The veil out of the views | driver 3 | finding 13 of the second crit | only the web drew a dialog |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A program reads `hex` alone and paints the page away behind a dialog | the changelog says it, and nobody reads the views yet | none |
| A pair is measured on a colour that is not whole, and its contrast is false | `internal/contrast` refuses one | not tried: the plan asks for it |

## Confirmation

- Tried on a copy of `worktree-type-resolved-views` at `f5caa0a5`, which changes the same file and enters first: it works, and ten tests have to follow. In code when its increment ships.

## Critique

- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules-2.md`, finding 13, which found that the plan left the views out. No critic has read this text.

## Consequences

- The reader takes the `alpha` of the format, over 0 and under 1.

## Revisit when

- A second colour that is not whole is asked for: each one makes a contrast that depends on what is behind.
