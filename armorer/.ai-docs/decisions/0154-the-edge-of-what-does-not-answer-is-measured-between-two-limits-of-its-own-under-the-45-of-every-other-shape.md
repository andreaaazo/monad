<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0154. The edge of what does not answer is measured between two limits of its own, under the 45 of every other shape

- Status: Accepted
- Date: 2026-12-31
- Area: `design`
- Decided by: user

## Context

- ADR 0006, decided by the user, asks "focus indicators and graphical objects at APCA Lc 45 against each adjacent colour", with no exception. **This ADR wins on that line, for one thing alone: the edge of a control that does not answer.** The rest of ADR 0006 stands.
- ADR 0146 draws that edge dashed and dim, at Lc 32.6 in light and 31.3 in dark, and does not say that it leaves ADR 0006.
- The standard that ADR 0006 pins has the exception. WCAG 3, Editor's Draft of 9 December 2026, 2.3.5.1, "Interactive element contrast sufficient", names among its exceptions "The interactive element is inactive". WCAG 2.2, 1.4.11, says "except for inactive components".
- The analysis: `.ai-docs/reports/designs/2026-12-30-line-colours.md`, and finding 5 of its review, `.ai-docs/reports/reviews/2026-12-30-design-line-colours.md`, whose advice the user took on 2026-12-31.

## Drivers

1. What does not answer is quieter than what does, from ADR 0146 and principle 20.
2. It is seen, and told with no need of colour, from principle 21.
3. No other shape goes under 45, from ADR 0006.

## Options

| Option | Quieter than a live edge | Seen | The 45 of the rest |
| --- | --- | --- | --- |
| Status quo: the edge of a live control, dashed | no: the same | yes | kept |
| The dimmest step that keeps 45, `neutral.69` | in light by 13.3 Lc; in dark and Brand by 1.6, the same grey to the eye | yes | kept |
| From Lc 25 to 40, `neutral.58` in dark and Brand, as ADR 0146 drew it | by 26.3 in light, 17.8 in dark and Brand | yes, dashed; 25 has no source | kept |
| From Lc 30 to 40, `neutral.60` in dark and Brand (chosen) | by 26.3 in light, 15.0 in dark and Brand | yes, dashed | kept: the most of the one is under the least of the other |

## Decision

- Chosen: a use of its own, `dim`, in `tokens/contrast.json`, with a least of 30 and a most of 40. `color.border.control.disabled` has it, on the page and on a raised ground: 32.6 and 38.6 in light, 34.1 and 32.8 in dark, 34.8 and 32.8 in Brand.
- **30 is the least that ARC Gold gives a text that is no content, a disabled one too:** "in no case can it be under Lc 30". It speaks of a text and not of a line: it is the nearest source there is. **40 is of the approved drawings.**
- Why it wins: on driver 1, in every theme, with a least that has a source. In dark it is 2.8 Lc nearer to a live edge than the step of ADR 0146; accepted, since side by side the two greys look the same.
- Details: `.ai-docs/code/internal/contrast.md`, "The contrast a use needs".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | ADR 0146, "Context": ten disabled buttons are the loudest thing on a page | the user took the exception back |
| `neutral.69` | driver 1 in dark: 1.6 Lc, a ratio of 1.04:1 | `disabled-edge-at-45.png` of the design | the live edge in dark were stronger: it is signed |
| From 25 to 40 | driver 2: a least with no source, set so that a grey already chosen passes | finding 5 of the review; `disabled-edge-at-58-60-70.png` beside it | people saw `neutral.58` and took `neutral.60` for something that answers |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Somebody takes the exception for another shape | it is one use, for what does not answer, and its limits stand once | a live edge with this use is refused, over 40; a review reads each rule that has it |
| The edge is not seen | a least of 30, and the dashes | `TestPairsHold`; for people, none yet: test 4 |

## Confirmation

- `TestPairsHold` and `TestSeededFaultsAreRefused` fail when the edge leaves its limits; `TestReadPairsRefusesWhatWouldLetPairsPass` when the most reaches the 45.

## Critique

- `.ai-docs/reports/reviews/2026-12-31-dim-disabled-edge-and-veil.md`, finding 3, its strongest here: `docs/colour.md` could give what does not answer the edge of what does, and no test saw it. Accepted, and a test holds it.
- `.ai-docs/reports/crits/2026-12-31-dim-disabled-edge-and-veil.md`, finding 3: in dark and in Brand the dashes and the missing ground tell the state, and the new grey only quiets it. Accepted, with no change.

## Consequences

- "Accessibility target" of `.ai-docs/topics/design.md` names the exception, and `docs/colour.md` tells it to who uses Armorer.
- On the white of a sheet the edge has Lc 40.6, over its most, for 66.8 of a live one. `docs/web.md` says it.

## Revisit when

- Test 4 with people: they do not see it, or take it for something that answers.
- ARC gives a least for a shape that does not answer.
