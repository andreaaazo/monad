<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0059. The motion tokens are whole transitions, named by what happens

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0040, then 0045, until 2026-12-24, when it met the default branch: the design and the review of the change mark role call it 0045, and the other reports of the motion 0040.
- ADR 0058 chose the route and proposed its values. The foundations had to give them names and a form that products read: `.ai-docs/reports/systems/2026-12-24-motion-foundations.md`, corrected after its crit by `.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md`.
- DTCG 2025.10 (ADR 0023) has a type for a time, one for a curve, and `transition`, which holds a time, a wait and a curve.

## Drivers

1. Few choices that make new screens, from principle 10: who builds one should not pick a number.
2. A pair of time and curve that cannot be wrong, from principle 9.
3. Room for a need nobody foresaw.

## Options

| Option | A screen picks no number | The pair cannot be wrong | Room for a new need |
| --- | --- | --- | --- |
| Status quo: values in a table of a doc | no | no | any |
| Whole transitions named by what happens (chosen) | yes: `motion.arrive`, `motion.leave`, `motion.fade`, `motion.signature` | yes | a new name, asked for |
| Separate scales, `motion.duration.*` and `motion.curve.*` | no: it picks one of each | no | yes, any pair |

## Decision

- Chosen: whole transitions, named by what happens (the user decided on 2026-12-24).
- Why it wins: drivers 1 and 2. The rule reads as a sentence: something arrives, so `motion.arrive`. It loses on driver 3: accepted, since a need goes through `/sistema-progetta`, and the name can be added.
- The names: `motion.arrive`, `motion.leave`, `motion.fade`, `motion.signature.gather`, `.light` and `.settle`; the distances `motion.line.start.1` to `.3` and `motion.line.rest.1` to `.3`, 1 being the nearest; `motion.line.clearance` and `motion.line.width`. None holds a time, a distance, a context or a product.
- The values, signed at real speed on a computer: 240 ms to arrive, 160 to leave, 100 to fade, 2600 the signature; starts at 8, 17 and 28 px, rests at 1, 4 and 10. The middle rest was 5 when signed; the user made it 4 on the crit, so that the gaps narrow at rest too.
- Each distance goes from the edge of what changed to the far side of the line.
- `motion.line.clearance`, 4 px, is the space a line keeps from a letter, an icon, a focus ring or an edge not its own (the user decided on 2026-12-24). The crit asked 2 px from the ring: drawn, line and ring looked like one double line, and it was a second number.
- Details: `.ai-docs/topics/design/motion.md`, "The tokens".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | each product would copy the numbers | never |
| Separate scales | drivers 1 and 2 | each screen makes the pair again, and a name such as `short` does not say when to use it | many needs came with the same curve and another time |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A need with no name gets a number written by hand | the need is asked of `/sistema-progetta` | the count of times and curves in code that are not tokens, 0 at each release |
| A tool does not read a `transition` | the CSS gives its parts too | the test of the generated CSS, not built yet |

## Confirmation

- The signed table of `tokens/`, from the increment that brings the motion tokens. Until then only the trial: 12 acts with no fault, and 20,646 computed values equal to a table written by hand, in 666 cases of pages and sections; five seeded faults, each found. The two official schemas take the files.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-motion-foundations.md`: ready with fixes, 19 findings of two critics, all accepted. The strongest on this decision: `motion.arrive` meant a movement in one dose and a fade that nothing drew in the other (finding 3). The user made it a cut of 0 ms in *still*.

## Consequences

- One-way door: before 1.0.0 a name can still change, then only through a `$deprecated` alias (ADR 0011).
- Armorer's reader, which takes colours alone, has to take four more types.

## Revisit when

- A third product asks for a time that has no name.
