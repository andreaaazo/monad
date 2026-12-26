<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0144. Armorer has one density, and 44 px is the measure of what is pressed

- Status: Accepted
- Date: 2026-12-26
- Area: `design`
- Decided by: the manager session, on the user's explicit delegation of 2026-12-26

## Context

- ADR 0080 kept one density, "and a second only when a product asks for it with a real case". That line stands.
- **This ADR said the opposite for a few hours:** two densities, comfortable and compact, because Files showed 14 whole rows for 10. The crit measured it: with the compact density taken off the page, Files still shows 14 rows of 45 px. The gain comes from the shorter row and from the lower head of the page. The manager session then went back to one density.
- Compact also broke a rule the user signed: 16 px around a group that holds 14, where ADR 0081 asks twice the inner gap or a drawn line.
- ADR 0079 asks 44 by 44 px for what answers a click or a touch. It stands. It never spoke of a line that is only read.
- The design and its renders: `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, which makes the fixes of the two crits below.

## Drivers

1. More rows in one window where one finds and compares, from the design characteristics of `README.md`.
2. No target gets smaller, from ADR 0079 and principle 21.
3. Few values to keep, and none with no measure behind it, from principles 10 and 18.

## Options

Whole rows at 1440 × 900.

| Option | Files, where a row is pressed | A table only read, 37 or 43 px a row | Values and views |
| --- | --- | --- | --- |
| Status quo: rows of 57 px | 10 | not drawn | none more, 30 views |
| One density, the height by what a row does (chosen) | 14 | 17 | one length, 30 views |
| Two densities, by the task | 14 | 17 compact, 15 comfortable | four lengths, 60 views |
| Two, with 36 px for a precise pointer | about three more, computed and not measured | 17 | five lengths, 60 views, and targets under 44 px |

## Decision

- Chosen: one density. The height of a row follows what the row does, always:
  - a row that is pressed, or holds a control, is 44 px;
  - a row that is only read is 36: a line of 28, and 4 on each side, with a mouse or a finger;
  - the 4 px are a token, `space.read-row`, 0.25 rem, named by its role and growing with the text of the reader. In another medium it is a seventh of a line, as here;
  - the size of the text is one, and the air beside a word stays 14 px.
- Why it wins: on driver 3, with the same rows as two densities on driver 1. A compact density can be added later with no harm, when a product brings a real case; it could not be taken away after 1.0.0.
- Details: `.ai-docs/topics/design/space.md`, "One density".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Two densities | driver 3 | `source/density.mjs` of the crit: the rows of Files are the same with and without | a product showed a task that one density slows |
| 36 px for a precise pointer | driver 2 | no trial says that people work better | a test with people showed it, with someone who has a tremor among them |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| 36 px takes the calm from a page that proves | looked at there, at 1440 and 390 px, and at 1440 with text at 200% | `rows-43-and-36-1440.png` and `rows-43-and-36-1440-t32.png` of the crit: it holds |
| Somebody makes a row that is pressed 36 px high | the rule names what the row does | `audit.mjs` of the design fails on a target under 44 px |

## Confirmation

- None in code yet. The test of the tokens then holds the two heights: `target.least` is 44 px, and a line of `type.data` with `space.read-row` twice is 36.

## Critique

- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md`, finding 9, which overturned the first decision: the 14 rows it was chosen for do not come from it.
- The corrected text was read again on 2026-12-26 by two critics, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/critique.md`: one finding, minor, B12: a seventh of the line of A4 is 3.571 px and not 3.5.

## Consequences

- No modifier `density`, and no `[data-density]`: the views stay 30. Increment 5 of the design falls.
- A new token, `space.read-row`: 0.25 rem in a window, 3.571 px on A4, 8 on a slide, 10 on a cover. No exception is written by hand (the manager session decided on 2026-12-26).

## Revisit when

- A product brings a real case for a denser part.
- A test with people finds rows of 36 px hard to follow.
