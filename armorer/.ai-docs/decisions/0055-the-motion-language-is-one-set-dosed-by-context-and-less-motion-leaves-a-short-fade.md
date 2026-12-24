<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0055. The motion language is one set dosed by context, less motion leaves a short fade, and data does not move for now

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Its number was 0036, then 0041, until 2026-12-24, when it met the default branch: the design and the review of the change mark role call it 0041, and the other reports of the motion 0036.
- Armorer has no motion yet. `.ai-docs/craft.md` asks for tokens and a reduced variant and defines neither, and the next brief needs a starting point. The analysis: `.ai-docs/reports/research/2026-12-23-landscape-motion-design-systems.md`, on nine guides, twelve scales and ten dialogs measured as they ship.
- *Reduced motion* is the setting by which a person asks the system for less movement.

## Drivers

1. The meaning stays clear when motion stops, from principle 21 and from Main, "Motion With Meaning" (`596:861`).
2. A change is shown, from the same words of Main: "Use motion to show a change, guide attention or explain how parts connect".
3. One set dosed by context, as the colour (ADR 0005) and the type (ADR 0030) already are.
4. Few things to hold and to check, in the token format of ADR 0024, from principle 10.
5. The dials of Main, Quiet to Energetic: Brand 5, Evidence 2, Product 3.

No study read shows that one option serves a reader better: the choice rests on coherence and cost.

## Options

| Option | Meaning without motion | A change is shown | One set dosed by context | Things to hold | The dials |
| --- | --- | --- | --- | --- | --- |
| Status quo: no motion | by itself | no | yes | none | Brand hardly |
| A · One set (chosen) | with a reduced variant | yes | yes | one scale, curves by role | by dose |
| B · Two registers, as Carbon | with one for each | yes | in part | twice the curves, a rule for when | its strongest point |
| C · Springs, as Material 3 | with a reduced variant | yes | in part | stiffness and damping, which the format does not hold; on the web each ends as a curve and a duration | by scheme |

| When less motion is asked | Asked by | Shipped by, of ten dialogs | Effect |
| --- | --- | --- | --- |
| Status quo: not defined | none | three do not change, and Carbon keeps the movement by an oversight | the person asked in vain |
| Movement goes, a short fade stays (chosen) | Apple, Material, Spectrum | one, Primer | the trigger goes, the change is still announced |
| Everything at once | Atlassian, Cloudscape, Primer | five | the simplest to check; the change is a cut |

| Data between two states | Evidence |
| --- | --- |
| It changes in one frame, for now (chosen) | the status quo; no view of Armorer asks for more |
| It moves, within limits | two experiments, 24 and 12 people, at 1 to 2 s: better tracking, and better estimates except in stacked bars. None on judging a claim |

## Decision

- Chosen, all three by the user on 2026-12-23: one set of durations and of curves chosen by role, dosed by context; with reduced motion, movement and scale go and a short fade stays; a chart does not move between two states of its data for now.
- Why it wins: A holds driver 3 whole and driver 4 with the least of the three that move. It loses to B on driver 5: accepted, and the brief says what the dose changes, the duration, the curve or how often motion appears. The fade loses to "at once" on simplicity: accepted, since a cut announces nothing.
- The values, the roles and the purposes are not decided here: they are the brief's and the foundations'.
- Details: `.ai-docs/topics/design/motion.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | Main asks motion to show a change | nothing in the brief needed a change shown |
| B | drivers 3 and 4 | Carbon's three expressive curves beside the three productive ones | the dose could not tell Brand from Evidence on a render |
| C | driver 4 | the format holds four numbers and a duration | gestures that a person interrupts halfway became common in Armorer |
| Everything at once | driver 2 | Material calls jump cuts "disorienting" as a default | a test showed that the fade disturbs, or nobody could keep it apart from movement |
| Data that moves | driver 4 | it needs a second scale, of 1 to 2 s | a reader had to follow one item among many between two states |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The reduced variant is written and not shipped, as in three of the ten dialogs | a check opens each component with the setting on | that check, once components exist; until then a hope |
| "Dose" hides two registers under one name | the brief names what the dose changes | the crit of the foundations, on the three contexts |
| A fade still disturbs someone | short, never repeated, nothing flashes (`.ai-docs/craft.md`) | none: no study read; a test with people, when the owner allows it |

## Confirmation

- None automated yet: no motion token and no component exist.

## Critique

- `.ai-docs/reports/research/2026-12-23-landscape-motion-design-systems.md`, "Independent critique": 16 findings on the evidence and the options, before this ADR was written. The strongest objection: the case for one set was narrower than the draft said, since springs and two registers were judged in their weakest form. Accepted: the options were compared again, and the choice is stated as one of coherence and cost, not of proof.

## Consequences

- `/strategia-definisci` starts from these three choices and does not ask them again.
- Tokens of movement and of fade have to be told apart, so that "less motion" can be one rule. How is a choice of the foundations.
- The engine refuses every type but colour (`.ai-docs/code/internal/dtcg.md`): motion tokens need an increment of their own.

## Revisit when

- The first chart where a reader must follow one item among many between two states.
- A brief of Brand where the dose alone does not carry the dial of 5.
