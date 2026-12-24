<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0109. One run and two outcomes take no claim, and "Not clear" is smaller on a cover

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0039 until 2026-12-24, when it met the default branch.
- The foundations set "One run" and "Two waits" at the size of a claim, and wrote "0%" on a cover whose result is not clear. The type language gives that size to a measured value; the brief gives it to a win, a loss and "not clear" (ADR 0103). `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`, findings 6 and 7.
- This ADR wins on one line of ADR 0103: "not clear" has the size of a win everywhere but on a cover.

## Drivers

1. No large word where nothing is claimed.
2. The words of the verdict are the same on every medium: "0%" says that nothing differs, which no rule found.
3. A result that is not clear is as loud as a win.

## Options

| Option | Claims only what is known | Same words | As loud |
| --- | --- | --- | --- |
| Status quo: "One run" large, "0%" on a cover | no | no | yes |
| No large text for one run and two outcomes; "Not clear" at 112 px on a cover (chosen) | yes | yes | less on a cover: 112 px against 158 |
| The large words stay, and the type rule is widened | no | yes | yes |
| No cover for a result that is not clear | yes | yes | no, it is not seen in a feed |

## Decision

- Chosen (the user decided): one run is title, proof and drawing; two outcomes are claimed by a count, as "15 of 30". On a cover "Not clear" is 112 px, still the largest thing there.
- Why it wins: on drivers 1 and 2. It loses a part of 3, on one medium; accepted.
- Details: `.ai-docs/topics/design/data.md`, "Direction".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | "One run" over "nothing is claimed", `cases-1440-light.png` of the design | never |
| A wider type rule | driver 1 | the same | a state needed to be seen before its title |
| No cover | driver 3 | a feed with wins and losses only | the words did not fit at any size |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| "Not clear" touches the axis of a cover | the line of the axis starts lower, or goes | `cover-unclear.png` of the second round: the axis starts under the words |

## Confirmation

- `check-canvas.js` in the source of `.ai-docs/reports/systems/2026-12-24-data-foundations-2.md`: "Not clear" at 158 px on a cover is one of its faults, caught. In that round the user first took two rows at 158 px, then this decision again.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`, A9 and B12, the two findings it answers.
- `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations-2.md`, "Decisions of the user": critic A's strongest case for the runner-up is the cover in two rows of 158 px, which keeps "Not clear" as loud as a win on the piece that travels furthest. Not a defect: the user decided.

## Consequences

- The composition of the canvases reads a second size for the claim of a cover: its second round is told.
