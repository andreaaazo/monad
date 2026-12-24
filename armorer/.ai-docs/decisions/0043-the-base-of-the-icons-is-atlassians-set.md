<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0043. The base of the icons is Atlassian's set

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- ADR 0041 left three sets to the brief of the icons, and said that drawing everything would win "if the brief counted a few tens of icons". The brief counted 18, 14 of them outside the signs of state, so both went back to the user. This ADR settles that line of ADR 0041; the rest of it stands.

Constraints of the user: one open set, flat ends, four signs of state drawn by Armorer (ADR 0041).

## Drivers

1. Flat ends that need no correction (ADR 0041).
2. Agreement with the letters: the stroke of the icon over the two stems beside it, Inter 400 at 18 px and Inter 500 at 16 px.
3. Even sizes among the icons.
4. Sharp at scale 1.
5. What can change later: the stroke, the reserve.

## Options

Measured on the 14 icons of the brief, or on the sets of the research.

| Option | Flat ends | Stroke over stems | Longest sides, max over min | Blur at scale 1 | Stroke can change; icons |
| --- | --- | --- | --- | --- | --- |
| Status quo: three candidates | open | open | open | open | open |
| Atlassian at 18 px (chosen) | its own | 1.08, 0.99 | 1.14 | 0.69 | no; 377 |
| Lucide with square ends at 20 px | against its guide | 1.07, 0.97 | 1.10 | 0.82 | yes; 2203 |
| Material Symbols at 20 px | its own | 1.07, 0.97 | 1.25 | 0.81 | yes; 4004 |
| All 18 drawn by Armorer | as drawn | as drawn | as drawn | as drawn | yes; each a new drawing |

## Decision

- Chosen (the user decided): `@atlaskit/icon`, Apache-2.0, measured at version 38.5.1, met at 18 px beside text of 18 and 16 px.
- Why it wins: drivers 1 and 4. Drivers 2 and 3 are a tie with Lucide. It loses on driver 5: its icons are outlines, so a second stroke would be a new drawing.
- Details: `.ai-docs/topics/icons.md`, "The base".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Lucide | drivers 1 and 4 | with square ends the arrow that leaves the site grows a spur; every update is corrected and checked again | the foundations needed two strokes, or more icons than Atlassian holds |
| Material Symbols | driver 3 | download and try again look small beside the others | evenness mattered less than an axis for the stroke |
| All drawn by Armorer | cost | ten of the 18 are assumed, and each new need is a drawing | the vocabulary stayed this small, and one hand mattered more |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The four signs look collected beside the set | its 16 grid, its stroke of 1.5, its corners | criterion 8 of the brief, on each route |
| Its guide refuses `chevron-down` at 16 px in buttons | the foundations judge the chevron at its size of use | the crit of the foundations |
| The licence is lost on the way | its text in `LICENSES/`, and a mark on each changed file | `reuse lint`, once the first icon enters |

## Confirmation

- None yet: no icon is in the repository. The increment that brings the first adds `reuse lint` on it.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-icons.md`, "Independent critique". The critic read the draft of the brief, not this ADR. The strongest objections, findings 3 and 4, accepted: a false reason for Atlassian was removed, and the tie with Lucide is said.

## Consequences

- The routes draw the four signs on the rules of this set.
- An icon enters with the page that uses it, never the whole set.

## Revisit when

- The foundations need a second stroke, the set does not hold an icon that a page needs, or its licence changes.
