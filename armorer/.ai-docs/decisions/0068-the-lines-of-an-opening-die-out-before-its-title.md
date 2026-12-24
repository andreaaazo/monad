<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0068. The lines of an opening die out before its title

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- An opening slide and a cover without a result show the artwork in the column of the thing and the title in that of the label. The user signed it on 2026-12-24, with the artwork cut by a hard edge at the axis. The crit found a common split screen, where the brief asks for a field that seems to go on past its edges: `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, finding 8.
- Constraints of the user: the owner's artwork is never changed nor enlarged, and a new field of lines is approved by the owner (ADR 0062).

## Drivers

1. The field seems to go on past its edges, and a crest stays lit (the brief).
2. One form for the slide and for the cover.
3. Title and name are read, and the initials are never covered (criterion 7 of the brief).

## Options

| Option | The field goes on | One form | Title and initials |
| --- | --- | --- | --- |
| Status quo: a hard edge | no | yes | yes |
| The lines die out before the title | yes | yes | yes |
| The work whole, the title in its quiet corner | best | no: on a cover the title is wider than the corner | no: on a cover the title covers the initials |

## Decision

- Chosen: the lines go dark before the axis (the user decided). Title and name keep their place. The field is a new one, drawn so, and never the owner's artwork with something over it.
- Why it wins: on 2 and 3, and on 1 against the status quo. It loses on 1 to the work whole, which stays the form of a brand work; accepted.
- Details: `.ai-docs/topics/design/composition.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | lit lines cut at x 1148 of the slide | the field ended by itself at the axis |
| The work whole | drivers 2 and 3 | the cover with the title over the initials, in `source/trials.py` of the crit | the cover had no title, or a field had its quiet part as wide as the title |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The fade looks like an effect, and not like light | the lines themselves go dark, in a drawn field | each line ends at its own place, in a drawn field that the owner approved on 2026-12-24; the second crit saw no edge and a lit crest, and a calmer mesh than the owner's work |

## Confirmation

- What is seen is judged at the crit. The colours of a field are measured when it is drawn: `source/fields/` of `.ai-docs/reports/systems/2026-12-24-composition-of-media-2.md`.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, finding 8. The strongest objection, by critic A: the work whole is stronger. True on the slide, not on the cover.

## Consequences

- Two fields exist, one for the slide and one for the cover, approved by the owner on 2026-12-24 and kept outside the repository, as "Direction" of `.ai-docs/topics/design.md` says of the artwork.

## Revisit when

- An opening needs a photograph or a work with no field of lines.
