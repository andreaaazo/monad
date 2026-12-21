<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0005. The colour language of Armorer holds the field and lights the crest: one owned hue spent by rank, one meaning for the violet per view, one brand with no product colour

- Status: Accepted
- Date: 2026-12-19
- Area: `design`
- Decided by: user (the architecture: Claude, at the user's request, approved by the user with the brief)

## Context

- The Figma file fixes five immutable colours and an art direction, but no role for
  text, surface, focus, selection, state or data. The brief of the colour language,
  `.ai-docs/reports/briefs/2026-12-19-colour-language.md`, was signed by the user on
  2026-12-19. This ADR records its choices among real alternatives: the idea, the
  principles of the product and the architecture of the brand. The accessibility target
  has its own, ADR 0006.

## Drivers

1. Evidence over decoration and luxury through restraint, from the principles of the
   brand (Figma, Strategic Foundations): colour must point, not decorate.
2. Accessible by default, from principle 21: every text pair passes the pinned target.
3. Specific, never default, from principle 20: the swap test.
4. Room for three routes, from `.ai-docs/agency.md`.

Constraints of the user: the five colours and their cards (ADR 0004); the colour
language only; ARC Gold.

## Options

| Option | Points, not decorates | Passes Gold for text | Specific | Room for routes |
| --- | --- | --- | --- | --- |
| Status quo: no roles, each artefact chooses | no (sure: no role exists) | unchecked | as each artefact | n/a |
| The palette as identity, colour for mood (as Catppuccin) | no | not by itself | yes | yes |
| Hue-less neutrals with an accent anyone could own (as Geist, Linear) | yes | yes | no: fails the swap test | yes |
| Full violet on the result, text or fill (the first draft) | yes | no: Lc −48.8 to 56.7 against Lc 75 (critic, finding 1) | yes | no |
| One owned hue by rank; full violet as a mark beside what matters, never text (chosen) | yes | yes: text takes neutral steps | yes | yes: tint, grounds, the crest's shape, Flux and Ember vary |

## Decision

- Chosen: **Hold the field, light the crest.** Principles: one meaning for the violet
  over violet for every emphasis; a mark over a fill or a text in violet; the signal
  above the states over states as loud as the signal (the user decided); one set of
  roles dosed by context over a palette per context; a field with a trace of the hue
  over neutral grey. Architecture: one brand over all; no product gets its own colour;
  the language varies only by context and appearance; token names say the role.
- Why it wins: it alone points without decorating, passes Gold for text, keeps an owned
  hue and leaves three routes room. It costs a stricter use of the violet than most
  systems of the landscape make of their accent; the user accepted it.
- Details: the brief; `.ai-docs/topics/design.md`, "Platform of the brand",
  "Architecture of the brand", "Principles of the product".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | points, not decorates | no role exists | Monad had one artefact |
| Palette as identity | points, not decorates | the brand refuses decoration without purpose | the brand chose mood over evidence |
| Hue-less with any accent | specific | the swap test | the violet were dropped |
| Full violet on the result | Gold | the critic's `apca.py` values | ARC lowered the body-text floor below Lc 49 |
| States as loud as the violet | the rank of the signal | the user chose below | the user changes it |
| A colour per product | one owned hue | the agency's recommendation, signed with the brief | Monad became several brands |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A route breaks the one meaning of the violet | success criterion 2 of the brief, counted on the roles in the source | the crit of `/direzione-critica` |
| A state colour is missed because it is quieter than the violet | shape, icon and words with every state (principle 21) | the crit; later, a test with people |
| The insight is wrong: readers do not read colour as data | it is marked assumed | none yet: studies with people are deferred |

## Confirmation

- None automated: no tokens exist. The success criteria of the brief are checked at each
  crit and at the sign-off of `/sistema-progetta`.

## Critique

- `.ai-docs/reports/briefs/2026-12-19-colour-language.md`, "Independent critique": 15
  findings, all accepted. The strongest: the first idea put full violet on the result's
  text, which ARC Gold forbids; the crest became a mark beside it.

## Consequences

- `/direzione-esplora` explores three routes inside this direction; every colour of a
  Monad artefact takes a role, and no product asks for a hue of its own.

## Revisit when

- A route the user chooses departs from it; Monad adds a brand of its own; ARC changes
  its floors.
