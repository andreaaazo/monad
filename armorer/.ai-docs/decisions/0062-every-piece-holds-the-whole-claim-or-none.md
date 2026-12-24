<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0062. Every piece holds the whole claim or none

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Monad had a signed colour and a signed type, and nothing said how a cover, a slide, an A4 page or a brand work is composed. The brief, `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, was signed by the user on 2026-12-23. This ADR records its choices among real alternatives: the idea, the principles, and where the artwork stands. The accessibility target does not change (ADR 0006, ADR 0031).

## Drivers

1. Evidence over decoration, from the principles of the brand (Figma, Strategic Foundations): a claim is met with what limits it.
2. Accessible by default (principle 21): 18 px on a cover seen at 390 px.
3. Specific, never default (principle 20): the swap test.
4. Room for three routes (`.ai-docs/agency.md`).

Constraints of the user: only these four media; the owner's artwork as it is, and new fields of lines the owner approves; invented work in the routes, marked as such; Evidence wins between contexts.

## Options

| Option | The claim keeps its limits | At reading size | Specific | Room for routes |
| --- | --- | --- | --- | --- |
| Status quo: each piece is composed on its own | by chance | unchecked | no | n/a |
| Every cut keeps the crest (chosen) | yes, or the piece claims nothing | yes, in a trial at 1200 × 630 | with the field and the crest; the line alone suits any careful publisher | yes: order, axis, shape and field vary |
| Every piece is a front page: the finding, then where the proof is | no: the sample and the limits stay inside | yes | no | yes |
| One poster, four sizes | yes | no: scaled to 390 px, the proof is too small | no | no |
| One step on each slide | no: a slide alone claims a part | yes | no | yes |

Where the artwork stands on a cover with a result: nowhere (chosen); in place of the shape, so that the difference is only read; or left to each route.

## Decision

- Chosen: **Every cut keeps the crest.** Proposition: a person who meets one piece of Monad's work knows what it claims, and how far it holds. Principles:
  - the whole claim or none over a part of it;
  - one subject over parts of equal voice;
  - the same place over the best place for each page;
  - proof or artwork over both on one piece.
- Why it wins: it alone says what stays on the smallest piece, and a trial shows that it fits there. It loses the artwork on every cover with a result, which the user accepted knowing it.
- Monad signs every piece; a deck and an A4 page carry the owner's name too.
- Details: `.ai-docs/topics/design/composition.md`, "Principles".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | of seven good pieces seen, none gives the finding, the measure and the sample with a proof at reading size | never |
| Every piece is a front page | driver 1 | the best cover seen does it, and only its article says what its two lines are | people went back for the proof, or a cover had to carry artwork |
| One poster, four sizes | drivers 2 and 4 | the covers seen have labels at 6 to 8 px at 390 | every piece had one size of use |
| One step on each slide | driver 1 | a slide met alone claims a part, and nobody sees which | decks were never read without their speaker |
| Artwork in place of the shape | driver 1 | the difference is read and no longer seen | recognition in a feed weighed more than the proof |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The insight is assumed: no source is about technical readers | marked so in the brief; the user deferred studies with people | the test of five seconds, when the user allows it |
| A cover with a result is not recognised without the artwork | the claim as tall as its proof, and the violet node | criterion 11: the names covered, beside three other brands |
| The cover is full: in the trial the node stands 6 px from the words | fewer words, never smaller ones; or no result on that cover | criteria 1 and 2, on each render |

## Confirmation

- The success criteria of the brief, at each `/direzione-critica` of these media.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, "Independent critique". The strongest objection, finding 1, blocking and accepted: the first trial broke the signed type and left out the limits. It was made again by ADR 0031 and ADR 0032, and showed that the artwork does not fit.

## Consequences

- The artwork goes on wallpapers, hero images, the opening slide and covers without a result.
- The owner's artwork is never enlarged, so a phone takes a new field of lines.
- A route shows one same invented result on a cover, a slide and a page.

## Revisit when

- A study with people shows that they go back for the proof, or that they do not recognise a cover without artwork.
