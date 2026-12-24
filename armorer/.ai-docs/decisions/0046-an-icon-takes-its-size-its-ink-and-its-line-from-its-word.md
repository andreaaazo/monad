<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0046. An icon takes its size, its ink and its line from its word, and the distance is the only number

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- The route of the icons (ADR 0045) left the size, the line, the distance and the final drawings to the foundations: `.ai-docs/reports/systems/2026-12-24-icon-foundations.md`.
- Two lines of earlier decisions meet new facts, and this ADR wins on them. The brief of the icons and the colour foundations (ADR 0018) give every icon `CanvasText` under forced colours; in a link that is not the colour of the link. Criterion 4 of the brief (ADR 0042) asks a stroke of at least 0.88 of the stem beside controls of 16 px; the controls are 18 px now, and the ratio is 0.877.

## Drivers

1. The middle of the icon within 0.5 px of the middle of the capitals, in drawn pixels (the brief).
2. As quiet as its word, and near the weight of its letters (the brief).
3. Holds at every size of text, in every medium, with no value set by hand (principle 12).

Constraints of the user: the set and its one stroke (ADR 0043), the four outlines (ADR 0045).

## Options

| Option | Line, worst at 16, 18 and 36 px | Stroke over stem, Inter 400 and 500 | Values to keep |
| --- | --- | --- | --- |
| Status quo: a size per medium, moved by hand | 1.00 px | 1.08, 0.877 at 18 px | a size and a correction per medium |
| 1 em, on the capitals, to the nearest pixel (chosen) | 0.38 px | 1.08, 0.877 | the distance |
| 1 em, on the capitals, not rounded | 1.00 px | the same | the distance |
| 1.125 em | not measured | 1.21, 0.99 | the distance |

## Decision

- Chosen (the user decided):
  - an icon is 1 em, in the ink of its word, also under forced colours;
  - its middle is that of the capitals, rounded to a whole pixel; it stands beside Inter 400 and 500 only, never beside Barlow, Literata or `strong`;
  - the distance is one token, `icon.gap`, 0.4444 em, and it belongs to the pair;
  - an icon stays on the line of the nearest word;
  - the four signs keep their outlines, with the corners and the check of the set;
  - 0.877 beside Inter 500 is accepted, 0.003 under the band.
- Why it wins: drivers 1 and 3. On driver 2 it loses to 1.125 em in a button, by 0.11 of the stem, and wins beside a link, where 1.125 em is over the band.
- Details: `.ai-docs/topics/icons.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 3 | the same hand value is 0 px off at one position of the page and 1 px at another | an older browser, with no `cap`, had to be served |
| Not rounded | driver 1 | 0.62 px beside Inter 18, 1.00 beside Inter 36 | browsers drew text on fractions of a pixel |
| 1.125 em | driver 2 beside a link | 1.21 of the stem | icons stood in controls only |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| At text sizes not in use the icon is off by up to 1 px | only 16, 18 and 36 px are in use, and 32 and 36 at 200% | the browser test at the sizes in use |
| The rule holds only in a line of text: as the item of a flexible row the icon shrinks and leaves the line | the box of ADR 0051 | the browser test, in eight places |
| `cap` or `round()` is missing in an old browser | Chrome 125, Firefox 118, Safari 17.2 are the floor | none: Safari was read, not seen |
| An icon is put beside a title | the guideline | none, a hope |

## Confirmation

- None yet: no icon is in the repository. Increment 1 of the report adds a browser test of the line in drawn pixels, and unit tests of the signs and of the contrast.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-icon-foundations.md`: ready with fixes. Strongest objection, A1 and B1: "The signed rule breaks in a flexible row." Accepted, run again: 0.62 px off when centred, 2.38 on the baseline, at 18 px. Fixed by ADR 0051, with findings 2 and 3.

## Consequences

- No token holds the size of an icon.
- A new size of text needs no new value, but its line is measured.

## Revisit when

- A new role of text carries icons, or the critic finds the check or the corners of another hand.
