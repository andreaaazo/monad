<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0146. Dashes say only that a thing does not answer, and what is only read is plain text

- Status: Accepted
- Date: 2026-12-26
- Area: `design`
- Decided by: the manager session, on the user's explicit delegation of 2026-12-26

## Context

- `edge.off`, dashed, stood both for what is disabled and for what is behind a dialog, as strong as the edge of a live control. Finding 7 of `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-foundations-3.md` and finding 9 of the accessibility report: ten disabled buttons are the loudest thing on a page.
- Nothing said how a value that can only be read is drawn.
- The design and its renders: `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, which makes the fixes of the two crits below.

## Drivers

1. What does not answer is told from what does, with no need of colour, from principle 21.
2. It is quieter than what answers, from principle 20.
3. The mark of what is chosen stays readable under it, from the crit of the alternatives, rule 6.

## Options

| Option | Told apart | Quieter | The chosen stays |
| --- | --- | --- | --- |
| Status quo: dashed, as strong as a live edge | yes | no | no |
| Dashed and dim (chosen) | yes | yes: Lc 32.6 in light and 31.3 in dark, for 58.9 and 49.1 | yes |
| Whole and dim | by the tone alone: in dark 1.60:1 between a live edge and one that is off, and 1.79:1 between their texts; in light 1.90 and 3.25 | yes | yes |

## Decision

- Chosen:
  - what is disabled has a dashed edge in a new role, `color.border.control.disabled`, no ground, and the ink of `color.text.disabled`. In forced colours all of it takes the grey of the system. A bar or a check under it stays;
  - **dashes mean "does not answer" and nothing else.** The place where one drops a file has a whole line, and says so in words;
  - what can only be read is plain text beside its name, on the line of the fields around it, with no edge and no line. When a person would expect to change it, a sentence says why they cannot;
  - a button that waits keeps its place and its look, and its word changes.
- Why it wins: it alone meets the first two drivers. No system of the 14 that the manager session read draws it so, and in eight the dash is the place to drop a file; accepted, since the word is there.
- Details: `.ai-docs/topics/design/space.md`, "What does not answer, and what is only read". Built on 2026-12-31 with `neutral.60` in dark and Brand, Lc 34.1 in dark where this text says 31.3 and `neutral.58`: ADR 0154, which makes the exception to ADR 0006 that this text did not name.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| As strong as a live edge | driver 2 | `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/choice-disabled-light.png` of the report | never |
| Whole and dim | driver 1, in dark | `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/choice-disabled-dark.png` | test 4 with people told it as well as the dashes |
| A line under what is only read | it looks like a field to fill | `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/choice-read-only-light.png` | test 4 said that people try to type in plain text, or do not see it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| People take the dashes for a place to drop a file | the word | none: test 4 is ready |
| A read value is taken for a label | its name stands beside it | none: test 4 |

## Confirmation

- None in code. Beside the report, `states.py` fails when a disabled control looks live, when its edge is over Lc 40, when its mark is lost or as loud as a live one, or when it does not take the grey of the system; `audit.mjs` when something live is dashed. Each was seen to fail on a planted fault.

## Critique

- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md`, "revise". The rule holds: dashed and dim is told from live in the three themes. The strongest finding on it is 10: `edge.off` reads as "no edge", and becomes `edge.disabled` (the manager session decided on 2026-12-26).
- The corrected text was read again on 2026-12-26 by two critics, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/critique.md`: no finding on it; A wrote that what is disabled is quieter than what is live, with its tick still readable.

## Consequences

- `edge.off` becomes `edge.disabled`, free until 1.0.0 (ADR 0011).
- The new role enters every theme, the pairs and the views. Its two steps, `neutral.77` and `neutral.58`, exist already.

## Revisit when

- Test 4 with people.
