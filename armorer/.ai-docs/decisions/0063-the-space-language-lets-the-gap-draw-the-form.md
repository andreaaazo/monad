<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0063. The space language lets the gap draw the form

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Colour and type had a signed language; the space between things and the shape around them had none, so each artefact would group by habit: a box, a tint, a shadow. The brief of space and shape, `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, was signed by the user on 2026-12-23. This ADR records its choices among real alternatives: the idea and the principles. The distance around a group is in ADR 0064.

## Drivers

1. Evidence over decoration, from the principles of the brand (Figma, Strategic Foundations): a claim and what proves it are seen as one thing.
2. One rule for space, corners, borders and layers: an idea "organizes every choice of form" (`.ai-docs/agency.md`).
3. Accessible by default (principle 21): it holds at 320 px, on paper and in forced colours.
4. Specific, never default (principle 20): the swap test.

Constraints of the user: no shadow outside the artwork; one density, and a second only when a product asks for it with a real case; corners free, each route drawing its rule from the artwork or the content; the level comes from Still Curve and Performance evidence.

## Options

| Option | What goes together is seen | One rule for all | At 320 px, on paper, in forced colours | Specific |
| --- | --- | --- | --- | --- |
| Status quo: no rule, each artefact chooses | by chance | no | unchecked | no |
| The gap draws the form (chosen) | yes | yes: an edge, a corner or a layer only where the gap cannot speak | yes | its chain, from the artwork; the line alone would suit any careful maker |
| Everything stands on the line, one rhythm of 28 px | no | no: heights only | breaks at targets of 44 px and at paragraphs in Literata | yes: 14 of 15 scales stand on 4 px |
| Cards, a box for each group | yes | yes | the border stays, the tint and the shadow do not | no |
| Air everywhere | no | no | yes | no |
| A list of steps with no rule | left to who builds | no | yes | no |

## Decision

- Chosen: **The gap draws the form.** Proposition: in Monad's work you see what belongs together before you read it. Principles:
  - near over airy: the space goes around what is tied, never inside it;
  - the gap over the line, the line over the frame: a line where distance would say something false, a frame for what can be pressed or typed in and for what covers; what the colour language signed stays (ADRs 0007 and 0018);
  - few lines of alignment over a place for each thing;
  - fewer things over tighter things;
  - a reason over a habit, in every shape.
- When two contexts want different things from one space, Evidence wins, as in the type (ADR 0030).
- Why it wins: it alone says what goes with what, and when there is an edge. It loses to the line on the ease of a check, which needs the list of the groups, and on rarity, proximity being in every guide; accepted by the user, who chose between the two.
- Open to the routes: the unit (the line of 28 px, a step of 4 px, or another), the numbers, the corners, the lines of alignment, how what covers is drawn.
- Details: `.ai-docs/topics/design/space.md`, "The language".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | in the signed type route a claim stands 47 px from its proof and 27 px from another claim | never |
| Everything stands on the line | drivers 1, 2 and 3 | 44 and 38.8 px are no whole lines; it lives on in the claim as tall as its lines (ADR 0032) | what goes with what were said by other means |
| Cards | driver 4 | of 13 organizations, 11 use fewer in an article than at home, for the same height | content were always a catalogue of equal things |
| Air everywhere | driver 1 | learners do better with a figure and its text together, g = 0.63 over 58 comparisons | no text needed another |
| A list of steps with no rule | drivers 1 and 2 | no guide read states a ratio between inside and around | whoever builds were always the same person |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The insight is assumed: no technical reader was asked | marked so in the brief; the user deferred the study | the study of the brief, when the user allows it |
| The groups are seen by who listed them, and not by a reader | the words are covered by grey bars, and a critic with an empty context marks the groups | criterion 2 of the brief, on each render |
| Pages grow long | things are cut, joined or moved | the renders of the routes on a phone and on A4 |

## Confirmation

- The eleven success criteria of the brief, at each `/direzione-critica` of space work. Once the tokens exist: a check that no shadow is defined outside the artwork, and that each corner has its reason.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-space-and-shape.md`, "Independent critique". The strongest objection, finding 1, accepted: the draft compared distances on one axis only, and hid that the signed type route ties two claims to each other and not to their proof.

## Consequences

- Each route shows the content of the type route again, so that only space and shape change, and a menu and a dialog open over a full view.
- What covers needs a ground of its own among the colours: a need for `/sistema-progetta`.

## Revisit when

- A study with people shows that technical readers do not tie claim and proof by distance.
