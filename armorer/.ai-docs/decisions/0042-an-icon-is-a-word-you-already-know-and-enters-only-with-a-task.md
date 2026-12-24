<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0042. An icon is a word you already know, and it enters only with a task

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- The signed pages speak in words and hold one icon. Nothing said when an icon may enter, when it may stand without its word, and what the four signs of state must do (ADR 0041). The brief `.ai-docs/reports/briefs/2026-12-23-icons.md` was signed by the user on 2026-12-23; this ADR records its idea, its principles and its rules. The set is in ADR 0043, the values of accessibility in ADR 0044.

Constraints of the user: few icons, each with a task; without a word only from a closed list; in Product and Evidence, never in Brand; no logos of others.

## Drivers

1. Evidence over decoration, from the principles of the brand (Figma, Strategic Foundations).
2. Accessible by default (principle 21): what an icon says can be had without seeing it.
3. Nothing speculative (principle 10).
4. A state is found when a list is scanned (`.ai-docs/topics/colour.md`: each state has "an icon and a word").

## Options

| Option | No decoration | Meaning without the picture | Nothing speculative | A state is found |
| --- | --- | --- | --- | --- |
| Status quo: each page chooses | by chance | by chance | no rule | by chance |
| A word you already know, with a task (chosen) | yes | yes: always in words, but for the closed list | yes: an icon enters with the page that uses it | yes |
| Only the four signs | yes | yes | yes | yes |
| Icons as the face of the brand | no | not said | no | not said |
| Icons to save space | yes | no | yes | yes |

## Decision

- Chosen (the user decided): **An icon is a word you already know.** Proposition: in Monad's work nobody has to guess what a sign means.
  - An icon enters to mark a state, an action that repeats, or where something leads or how it is ordered. The vocabulary holds at most 18.
  - The word stands beside it. Alone, in Product and only where the word does not fit: search and close.
  - What an icon adds to its word is in visible words of the view and in the markup.
  - The four signs of state have four different outlines, with the known marks inside. The routes draw them.
  - Principles: the word over the icon; a task over a decoration; one meaning for each icon over a smaller set; told apart over the shape everyone draws; as quiet as its word over an icon that calls.
- Why it wins: it alone keeps the icons few and lets a repeated action or a direction be scanned. It loses to "only the four signs" on driver 3, ten of the 18 being assumed; the first page that uses an icon brings it.
- Details: `.ai-docs/topics/icons.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | the Delete of the colour foundations borrows the sign of the error | never |
| Only the four signs | the user's choice | the user asked for repeated actions and directions too | no page came to need the others |
| Icons as the face of the brand | driver 1 | the brand refuses work "decorative without conceptual or functional purpose" | the brand changed its principles |
| Icons to save space | driver 2 | in the toolbar of Outlook new icons and a new order did not help, and labels did | people were seen to know the icons |
| Previous and next in the closed list | driver 3 | no source on their recognition, and no signed page uses them | a page needed them alone, and a recognition test or the user admitted them |
| The common shapes, octagon and circle | drivers 2 and 4 | at 18 px the error and the information measure alike at 0.94 of 1 | the signs were always met large |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The insight is assumed: technical readers may not behave as the users of the sources | marked so; the user deferred studies with people | the recognition test of the brief, when the user allows it |
| Own outlines are less familiar than the common ones | the marks inside stay the known ones, and the word is there | criterion 5 of the brief, on each route |

## Confirmation

- The success criteria of the brief, at each `/direzione-critica` of icon work. None in code: no icon is in the repository.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-icons.md`, "Independent critique". The critic read the draft of the brief, not this ADR. The strongest objection, finding 1, accepted: icons that add a meaning were hidden from assistive technology.

## Consequences

- The signed page of Product keeps one icon, its error: its two actions are there once each.
- Delete needs a sign of its own, never the octagon of the error.

## Revisit when

- A study with people shows that technical readers know more icons, or fewer, than the closed list says.
