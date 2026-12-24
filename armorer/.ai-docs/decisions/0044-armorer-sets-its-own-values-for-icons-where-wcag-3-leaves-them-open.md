<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0044. Armorer sets its own values for icons where WCAG 3 leaves them open

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- The target of ADR 0006 gives icons one number, Lc 45. The Editor's Draft of WCAG 3 of 9 December 2026 lets an icon be the visible label of a control, and holds no size of target that a search of its text found. The brief of the icons set the missing values (`.ai-docs/reports/briefs/2026-12-23-icons.md`, "Accessibility target").

Constraints of the user: the target of ADR 0006; a word beside each icon but for a closed list.

## Drivers

1. Accessible by default (principle 21).
2. A value that a check can fail (principle 4).
3. Holds on what is signed already: controls of the type route are 44 px tall.

## Options

| Option | Accessible | Can fail a check | Holds on the signed pages |
| --- | --- | --- | --- |
| Status quo: only Lc 45 | an icon alone may be too small or too thin | in part | yes |
| Values of our own (chosen) | yes | yes | yes |
| The minimum of WCAG 2.2, a target of 24 × 24 (2.5.8, level AA) | less room for a finger | yes | yes |

## Decision

- Chosen (the user decided):
  - Lc 45 against each adjacent colour, in each theme (ADR 0006), and no stroke under 1.25 px at scale 1;
  - the control of an icon alone is at least 44 × 44 px, as WCAG 2.2 asks at 2.5.5, level AAA;
  - the word is visible, and an icon that repeats it is hidden from assistive technology; for search and close alone, the name is in the markup;
  - what an icon adds to its word is in visible words and in the markup;
  - the icon grows with its text to 200%, and the word is never cut to keep it.
- Why it wins: driver 1. It loses nothing on the other two.
- Details: `.ai-docs/topics/icons.md`, "Accessibility".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | thin strokes lose contrast at scale 1 (the research of the icons, finding 8) | WCAG 3 set the values |
| 24 × 24 | driver 1 | level AA against AAA | a dense view had no room for 44 |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A later draft of WCAG 3 sets other values | the version is pinned | the draft read again at each brief |

## Confirmation

- Criteria 1, 4 and 9 of the brief, on each render. In code none yet: no component exists.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-icons.md`, "Independent critique". The critic read the draft of the brief, not this ADR. The strongest objection, finding 1, accepted: the draft hid every icon beside a word, also those that add a meaning.

## Consequences

- The components of `/sistema-progetta` take these values as they are.

## Revisit when

- WCAG 3 sets a size of target, or a study with people shows that a value fails.
