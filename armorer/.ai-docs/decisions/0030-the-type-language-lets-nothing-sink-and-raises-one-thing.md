<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0030. The type language lets nothing sink and raises one thing

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Four families had no rule: nothing said what is large, what is small, and which face speaks when. The brief of the type language, `.ai-docs/reports/briefs/2026-12-23-type-language.md`, was signed by the user on 2026-12-23. This ADR records its choices among real alternatives: the idea and the principles. The values of the accessibility target are in ADR 0031.

## Drivers

1. Evidence over decoration, from the principles of the brand (Figma, Strategic Foundations): what a reader needs to check a claim is read as easily as the claim.
2. Accessible by default (principle 21): it holds at ARC Gold.
3. Specific, never default (principle 20): the swap test.
4. Room for three routes (`.ai-docs/agency.md`).

Constraints of the user: Evidence wins between contexts; Literata for passages only; the four families; the monogram artwork is respected; the level comes from the images of Controlled Performance, leaning to Intelligent Exploration.

## Options

| Option | The proof is read | At Gold | Specific | Room for routes |
| --- | --- | --- | --- | --- |
| Status quo: no roles, each artefact chooses | by chance | unchecked | no | n/a |
| Nothing sinks, one thing rises (chosen) | yes: never under the size of reading | yes | its chain, from the artwork; the line alone would suit any careful publisher | yes: face, ratio, rhythm and place of notes vary |
| The face says who speaks | not said | not said | no more: any system with a sans, a serif and a monospace could say it | yes |
| Large title, tiny text, as in the owner's references | no | no | no | yes |
| One size for everything | yes | yes | no | no |
| Many levels, as Geist's ten headings | by chance | unchecked | no | yes |

## Decision

- Chosen: **Nothing sinks, one thing rises.** Proposition: in Monad's work the proof is as easy to read as the claim. Principles:
  - the proof at reading size over a page that looks clean;
  - one thing rises over a level for everything: in a view at most one element takes the largest size, and a result with its comparison is one element;
  - the face says who speaks over the face sets a mood: Barlow names; Inter explains, and holds measured values; Literata carries a quote, a thesis, an opening or a judgement (the user decided); JetBrains Mono carries code, commands and identifiers;
  - size and space over weight, capitals and boxes;
  - one scale dosed by context over a scale per context.
- Why it wins: it alone organizes size, space and contrast, and it reads the artwork as it is made, the initials being the lines of the field, changed where they pass. It loses on the swap test of the line alone, and on longer pages; the user chose it knowing the first.
- Details: `.ai-docs/topics/design.md`, "Principles of the product".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | on nine of eleven sites measured, legends, notes, tables or code are smaller than the text | never |
| The face says who speaks | drivers 1 and 2 | it sets no size and no space; kept as a principle | the four families were the whole of the question |
| Large title, tiny text | drivers 1 and 2 | its text falls under the 18 px the user set; its jump is kept | the text needed no reading |
| One size for everything | drivers 3 and 4 | `type-danluu`: the result is not found first | a page had no result |
| Many levels | driver 1 | ten headings whose use is left blank | no page needed a rule |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The insight is assumed: no hiring manager or technical lead was asked | marked so in the brief; the user deferred the study | the task test of the brief, when the user allows it |
| Pages grow long | words are cut or moved, never shrunk | criterion 1 of the brief, on each render |
| Title and text look alike, their faces being near | size, weight and space separate them | criterion 4 of the brief: a critic with an empty context names what rises |

## Confirmation

- The ten success criteria of the brief, at each `/direzione-critica` of type work. Once the tokens exist: a unit test that every size of a role is a step of the scale, and none is under the minimum of its use.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-type-language.md`, "Independent critique". The strongest objection, finding 3, accepted: the draft read the artwork in reverse, taking space for what brings a line forward; the chain was written again from the words of the frame.

## Consequences

- Each route shows one same content in all the media, at the size of use, and is judged by the ten criteria.
- The violet mark of ADR 0005 and what rises in the type point at the same element.

## Revisit when

- A study with people shows that technical readers do not look for what qualifies a result, or that its size changes nothing.
