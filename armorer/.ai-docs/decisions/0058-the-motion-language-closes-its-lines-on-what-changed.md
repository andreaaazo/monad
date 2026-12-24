<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0058. The motion language closes its lines on what changed: three thin lines come from the margin, and no word moves

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0039, then 0044, until 2026-12-24, when it met the default branch: the design and the review of the change mark role call it 0044, and the other reports of the motion 0039.
- The signed brief, `.ai-docs/reports/briefs/2026-12-23-motion-language.md` (ADRs 0055 to 0057), asked three routes for the motion, explored apart and judged by a visual critic: `.ai-docs/reports/directions/2026-12-23-motion-language.md`. The three share the brief and its dose, the type (ADR 0032), the colours (ADR 0018) and the owner's artwork, on the same pages.

## Drivers

1. The proposition of the brief: what moves is what changed.
2. Its test: stop it anywhere, it still reads.
3. Specific, from principle 20: known as Monad with the name covered.
4. The cost to build as a system, from principle 10.

## Options

| Option | Only what changed moves | Any frame reads | Known with the name covered | Cost |
| --- | --- | --- | --- | --- |
| Status quo: no route | not set | not set | no | none |
| A · The lines close on what changed (chosen) | lines without words, beside the change | yes | yes (critic) | three lines and one helper; durations and curves fit DTCG 2025.10 |
| B · Every movement is four stills, each step half of the last | the thing itself, by its whole way | yes | no (critic) | a stepped curve, which DTCG 2025.10 has no type for, and its generator |
| C · The change comes first, a line stays to show where | nothing travels, a line fades | yes | by its cover only (critic) | the lowest: one line, opacity alone |

## Decision

- Chosen: A (the user decided on 2026-12-24).
- Why it wins: one gesture, gaps that narrow, joins the artwork, the interface, the dialog and the print. First in the ranking of the lead, who explored it, and of the visual critic. It loses to C on cost, and on a page that adds nothing at rest; accepted.
- Values: mark 100 ms, leave 160 ms, close 240 ms, signature 2600 ms; arrive `cubic-bezier(.2, .7, .2, 1)`, gather `cubic-bezier(.25, 0, .2, 1)`. The lines start 8, 17 and 28 px away. Evidence and reduced motion: no travel, 100 ms at most.
- At rest (the user decided): on a list the lines reach the edge and are gone; beside an open answer and round a dialog they stay, in the colour of structure, at 1, 4 and 10 px, in place of a shadow.
- Details: `.ai-docs/topics/design/motion.md`, "The route".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | each artefact would choose its own motion | never |
| B | drivers 3 and 4 | its interface could be anyone's (critic); it may read as a slow machine | its beat felt deliberate at real speed, and DTCG had a stepped curve |
| C | driver 3 | its mark is quiet: 0.018% of the window at a choice | the owner wanted nothing added at rest |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| On a phone the margin is 16 px, and the lines close from 14 px at most | `/sistema-progetta` designs the narrow view as a case of its own | the owner's look on a real phone |
| Lines at rest are taken for the focus ring | they take the colour of structure, the ring stays in ink | the first crit of the foundations |
| The feel at real speed was judged on held frames only | criterion 11 of the brief | the owner's look on a computer and a phone |

## Confirmation

- None automated yet: the tokens of the motion do not exist. In the trial, 12 acts with no fault, with motion and with less motion, and no animation by key; for the corrected gesture six checks with no fault, each seen to fail on seeded faults.

## Critique

- `.ai-docs/reports/directions/2026-12-23-motion-language.md`, "Independent critique": 21 findings, all accepted, one in part. The critic ranked A, C, B before the corrections, and did not see the corrected routes.

## Consequences

- The dialog has no shadow. A thing that leaves is gone at once, and the lines close its gap: as wide as the list, no longer short ones in the margin, which read as a menu icon (the user decided on the crit of the foundations, 2026-12-24, `.ai-docs/reports/crits/2026-12-24-design-systems-motion-foundations.md`, finding 1). Drawn in `.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md`: seen with no word of ours, its first reading is a row removed.
- On a phone the place of a change is often out of the window: no line is drawn there, and the words name the place, with a link to it (the user decided).
- The signature needs the lines of the artwork as data; the artwork and that data stay out of the repository.

## Revisit when

- The owner, at real speed, does not see the lines close on a phone, or takes them for decoration.
