<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0041. The icons come from one open set, their strokes end flat, and Armorer draws the four signs of state

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Armorer has no icons yet. The chosen type route drew only an error octagon, a ring, a node and an open circle, and says "no icon set" (ADR 0032).
- The research `.ai-docs/reports/research/2026-12-23-landscape-icon-sets.md` measured 17 sets beside the signed type and read their licences.

The user's choices are constraints, not drivers: the colours (ADR 0018), the four families (ADR 0028, ADR 0029) and the direction of the type (ADR 0032).

## Drivers

1. What carries a meaning is Armorer's own: each state goes with an icon and a word (`.ai-docs/topics/colour.md`, ADR 0018), and `.ai-docs/craft.md`, "Icons", asks for one family, "drawn together, never collected".
2. Only what a public AGPL repository may hold and change enters it (principle 17).
3. Icons and letters agree: the stems of Inter, JetBrains Mono and Barlow end flat.
4. The cost: the design systems measured hold from 150 to 4004 icons, and how many Armorer needs is not known.

## Options

| Option | Own signs, one family | Licence | Agrees with the letters | Cost |
| --- | --- | --- | --- | --- |
| Status quo: no set | each page would draw its own | nothing to hold | not decided | grows with each page |
| One open set, and four signs drawn on its rules (chosen) | yes, if the signs take the grid, stroke and corners of the set | 15 of the 17 sets fit | yes, with flat ends | four drawings, and the check of each icon used |
| Everything from one set | one family; the error takes the set's shape | as above | as above | the lowest |
| Everything drawn by Armorer | yes | its own | yes | unknown until the icons are counted |

## Decision

- Chosen (the user decided):
  - one open set is the base of all icons, and only one;
  - Armorer draws the four signs of state, error, warning, success and information, on the grid, the stroke and the corners of that set;
  - strokes end flat;
  - three sets go to the brief of the icons as candidates: Material Symbols, Atlassian and Lucide. The brief chooses one on its own renders.
- Why it wins: it keeps what carries a meaning, at a cost that does not depend on the number of icons. It loses to drawing everything on voice: the other icons stay recognisable as the set's.
- Details: `.ai-docs/topics/icons.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 3 | the 17 sets differ in live area, stroke and ends, so icons picked page by page do not match | Armorer needed no icon but the four signs |
| Everything from one set | driver 1 | the error is an octagon, a diamond or a circle, by the set | the chosen set held the four signs as Armorer wants them |
| Everything drawn by Armorer | driver 4 | the need is not counted | the brief counted a few tens of icons |
| Round ends | driver 3 | 11 of the 17 sets have them; the signed letters do not | the brief found flat ends hard to read at the sizes of use |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The four signs look collected beside the set | they take its grid, stroke and corners | the crit of the brief's renders; until then, a hope |
| Lucide with squared ends breaks a drawing | every icon used is seen at its size | on 16 icons the forms held; its guide refuses such ends, its licence allows them |
| A licence is lost on the way | the text of the licence in `LICENSES/`, and for Apache-2.0 a mark on each changed file | `reuse lint`, once the first icon enters |

## Confirmation

- None yet: no icon is in the repository. The increment that brings the first adds `reuse lint` on it.

## Critique

- `.ai-docs/reports/research/2026-12-23-landscape-icon-sets.md`, "Independent critique". The critic read the research, not this ADR, written after it from the user's answers. Its strongest objection, finding 1, accepted: the draft counted five sets with an octagon for the error, and eight have it. Its finding 2, accepted, brought Atlassian back into the comparison.

## Consequences

- The brief starts from three candidates, and counts the icons the three contexts need before it chooses.
- Remix Icon, Polaris and SF Symbols cannot enter the repository.

## Revisit when

- The brief finds that none of the three holds on its renders, or a licence of the chosen set changes.
