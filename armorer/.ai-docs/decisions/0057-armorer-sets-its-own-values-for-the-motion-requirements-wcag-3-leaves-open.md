<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0057. Armorer sets its own values for the motion requirements WCAG 3 leaves open

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Its number was 0038, then 0043, until 2026-12-24, when it met the default branch: the design and the review of the change mark role call it 0043, and the other reports of the motion 0038.
- ADR 0006 pins WCAG 3, APCA and ARC Gold. On motion, APCA and ARC say nothing. WCAG 3, Editor's Draft of 9 December 2026, group "Animation and movement", forbids visual motion longer than 5 seconds and flashing (developing), and explores single flashes, visual stimulation and *pseudo-motion*, "static content on the page that gives the user the perception or feeling of motion".
- The brief: `.ai-docs/reports/briefs/2026-12-23-motion-language.md`, "Accessibility target".

## Drivers

1. Accessible by default (principle 21): each requirement has a value a check can fail.
2. Each claim with its source (principle 15).
3. The signature the user chose: lines that gather once, and then a still field of lines.

## Options

| Option | A check can fail | Sourced | Keeps the signature |
| --- | --- | --- | --- |
| Status quo: the text of WCAG 3 alone | only the 5 s and the flashes | yes | yes |
| The values below, with pseudo-motion as an open risk (chosen) | yes, but for pseudo-motion, where a person judges | all but two, the agency's | yes |
| The same, with no dense field of lines on the web until WCAG 3 settles | yes | the same | no |

## Decision

- Chosen (the user decided):
  - 5 s at most for the signature, counted from the load; 300 ms for everything else. No loop. The exception of WCAG 3 for "essential" motion is never used;
  - nothing flashes and nothing blinks, but for the caret of a text field, which is the platform's;
  - reduced motion is followed as soon as the setting changes: no movement and no scale, a fade of at most 200 ms on what may fade (ADR 0056), the rest a cut, the signature at its last frame from the start;
  - what a motion says is also in the picture at rest, and in the name, the state or a message that assistive technology reads;
  - no switch of Armorer's own: the setting of the system is the one.
- Pseudo-motion is an open risk. The field of lines stays in Brand and never under words that are read; when the owner or the critic says that a still picture seems to move, a calmer one takes its place.
- Left to a later draft: the single flash, which measures with the contrast of WCAG 2, and visual stimulation, of which only the movement can be turned off today.
- Why it wins: it gives a check to each requirement that has a text, and keeps the choice of the user. It loses on driver 1 for pseudo-motion: accepted, since the term is exploratory and has no test.
- Details: `.ai-docs/topics/design/motion.md`, "Accessibility".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | it sets no length for the motion of an interface, and no reduced variant | never |
| No field of lines on the web | driver 3 | it removes the signature | the draft made pseudo-motion a requirement with a test the field fails, or a person was disturbed by it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The still field of lines disturbs someone | Brand only, never under text, a calmer picture on a yes | criterion 10 of the brief: two judges, no study with people |
| 300 ms and 200 ms rest on practice, not on a study | eight of ten dialogs measured open in 115 to 300 ms; Primer keeps 200 ms with reduced motion | none; the owner watches each motion |
| WCAG 3 changes | pinned by date; read again at each new draft | the next reading |

## Confirmation

- Criteria 2, 3, 5, 7 and 10 of the brief, on each render. Once the tokens exist: a test that no duration passes its ceiling, and that each component has its reduced variant.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-motion-language.md`, "Independent critique", finding 9, accepted: the draft settled pseudo-motion by assertion, with nobody to ask.

## Consequences

- Each component is rendered twice: with the setting off and on.

## Revisit when

- A new draft of WCAG 3 gives a test for pseudo-motion, visual stimulation or the single flash.
