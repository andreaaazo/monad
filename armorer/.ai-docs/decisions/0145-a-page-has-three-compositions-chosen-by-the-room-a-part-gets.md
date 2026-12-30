<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0145. A page has three compositions, chosen by the task and by the room a part gets

- Status: Accepted
- Supersedes: 0087
- Date: 2026-12-26
- Area: `design`
- Decided by: the manager session, on the user's explicit delegation of 2026-12-26

## Context

- ADRs 0082 and 0083 hang every page on one seam, "from 896 px", and ADR 0087 names the widths of the window where a page changes form.
- Findings 2 and 3 of `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-foundations-3.md`: with the seam everywhere 0 px are left for the text in a pane of 600, and at 1200 px the text moves by 246 px and gets 64 px narrower while the window grows. Measured again in the report of today.
- **This ADR wins on the seam as the law of every page**, in ADRs 0082 and 0083. Their distances stand, and so does the half line between a claim and its proof.
- The design and its renders: `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, which makes the fixes of the two crits below.

## Drivers

1. Each content gets the width it needs, from the decision of the manager session on the direction.
2. No text gets narrower while a window grows, and a name changes place once at most, from principle 21.
3. Few compositions, from principle 9.

## Options

| Option | Width | Narrower, and jumps | Few |
| --- | --- | --- | --- |
| Status quo: one seam, by the window | no: 0 px of text in a pane of 600 | no: 64 px narrower and 246 px aside, at 1200 | one |
| Three, by the task and by the room of the part (chosen) | yes | yes: no text narrower; one jump for each page, at 938: 337 px in the measures and 334 in the settings | three |
| Everything at the margin | yes | yes | two; the claim stands 230 px from its proof |

## Decision

- Chosen:
  - **to prove:** a claim and the names end on the seam, half a line from what proves them, and the title and its text start on it, as ADR 0086 says. From a part 53 rem wide, as in the settings, the column of the claims starts at `page.names`, 20 rem, and grows with the window up to `page.claims`, 33. Under that they stand over their text;
  - **to read and to set:** the title starts at the margin; a name ends half a line from its text, in `page.names`, 20 rem, when both fit, and stands over it when they do not;
  - **to work:** a list and what it opens stand side by side, from a part 63.5 rem wide, inside `page.widest`: past it the rest is left at the two sides. The list gives its pane room there, from 1016 to 641 px at 1122, and no word of it wraps. It opens with what was measured on it (ADR 0149);
  - **a pane that does not fit beside its list takes its place.** It has a way back to the list, the focus goes to its title, and coming back finds the same row, at the same place, with the focus on what opened it;
  - names end half a line from their values in a tool too, so the seam is seen where nothing is proved;
  - in all three the bar starts at the margin (ADR 0086), and a wide table takes the whole width;
  - the margin grows with the window, from 18 px at 320 to 56 at 1200, in place of a step of 38 px there. Under 20 rem it stays at its least, 1.125 rem. The two ends are data: the least and the most of `page.margin`, `window.wide`, and a new token, `window.least`, the narrowest window a page is drawn for. The manager session chose it on 2026-12-26, on the user's explicit delegation, over a number in the generator and over a step kept;
  - what counts is the room of the part and not the width of the window. `window.wide` alone stays, for the medium;
  - a group is parted from the next by space and by a thin line. A frame is for an object that is chosen, moved or deleted whole.
- Why it wins: on the first two drivers. Its cost is that a tool has no single seam: each of its lists of values has its own.
- Details: `.ai-docs/topics/design/space.md`, "Three compositions"; that a page has the seam from a window of 56 rem, that its margin grows from there, with no `window.least`, and that `window.seam` stays, which wins on those lines of this ADR: ADR 0160.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| One seam | drivers 1 and 2 | `settings-before-light-1440.png` of the first design, and the sweep | every page were a page of evidence |
| Everything at the margin | the claim leaves its proof | `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/choice-claim-light.png` | the claims went away |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A page mixes two compositions with no reason | the task of a page is written before its drawing | none: a hope until a crit |
| On a phone a pane hides the list that it is about | the way back says where it goes, and the menu and the pane say whose they are | `reach.mjs` goes in and back by the keyboard; none with people |
| At one width a name jumps from above its text to beside it | once in the sweep, at 938, by 334 px in the settings and by 337 in the measures: its text goes beside it, at the width where both fit. Between 938 and 1165 a long claim takes two lines | `audit.mjs` fails on a second jump, and when the text gets narrower |

## Confirmation

- None in code. The sweep of `audit.mjs`, from 320 to 1920 px at each pixel, fails when a text gets narrower, and when the list of a page to work narrows more than once or wraps a row; each was seen to fail on a planted fault. Once the margin is built, a test holds it at its least at 320 px with text at 200%, where 20 rem are 640 px.

## Critique

- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md`, "revise". The strongest finding is 3, blocking: "a pane beside its list" has no form where the two do not fit, and on a phone "Add a face" seems to do nothing.
- Finding 7: "Decision" put the title at the margin by ADR 0086, which says the opposite. The manager session decided on 2026-12-26 that on a page that proves the title goes back on the seam.
- Corrected on 2026-12-26 by its findings 3, 7, 8 and 22.
- The corrected text was read again on 2026-12-26 by two critics, `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/critique.md`: nothing blocking. The strongest finding here is B1, important: this ADR said "no jump", and there is one for each page. B2 made the margin that grows a part of the decision.
- `.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules-2.md`, "ready with fixes", blind and whole. The strongest finding here is 6, important: the jump of 542 px at 1165 can be 337 at 938, and "never narrower" is false for a list that gets its pane. The manager session decided on 2026-12-26, on the user's explicit delegation, that the column of the claims grows from 20 to 33 rem. The third design draws it.

## Consequences

- `window.seam` and `window.stack` go away. `page.names` is 20 rem in every context, for 33 in Evidence and Brand, and `page.claims` takes its place where a page proves. `page.measure` is 32 rem in a narrow window too, for 36.
- No product reads them yet, and no version is published: before 1.0.0 a name may still go (ADR 0011).

## Revisit when

- A page of the seven cases needs a fourth composition.
