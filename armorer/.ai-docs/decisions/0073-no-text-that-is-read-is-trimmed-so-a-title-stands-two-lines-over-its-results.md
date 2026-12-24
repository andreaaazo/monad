<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0073. No text that is read is trimmed to its letters, so a title stands two lines over its results

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: Claude, approved by user

## Context

ADR 0068 parts every two texts of more than one line by the value of ADR 0062, and says, in what Claude found after the answer, that the title over two results then needs `space.part`. That line held for proofs trimmed to their letters. This ADR wins on it; the rest of ADR 0068 stands. The analysis: `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-2.md`, "One line, one distance".

## Drivers

1. One name, one distance (ADR 0066).
2. Around a group at least twice its widest inner gap (ADR 0064).
3. The length of a page.

## Options

| Option | `space.next` between two texts | Title over results, against the gap between them | First text after the results, at 1440 |
| --- | --- | --- | --- |
| Status quo: proofs trimmed | 41, 42 and 56 px | 56 against 43 with a true line: too near | y 541 |
| Proofs trimmed, `space.part` under the title | 56 px | 112 against 43 | about 71 px lower, by the crit |
| No text that is read trimmed (chosen) | 56 px | 56 against 28 | y 571 |

## Decision

- Chosen (approved by the user in the sign-off, which named the 30 px): paragraphs, proofs and items keep their lines whole, and `space.group` stands under a title. Claims and the names beside a text are still trimmed: they are set against it by their letters.
- Why it wins: it meets drivers 1 and 2 with the shortest page of the two that do.
- Details: `.ai-docs/topics/design/space.md`, "The tokens".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Proofs trimmed | driver 1 | finding 4 of the crit | each proof had one line |
| `space.part` under the title | driver 3 | the trial of the crit | a title had to stand apart from its results |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A figure and its proof no longer meet at the top by themselves | the claim is lowered to the capitals beside it, by the metrics of its face | `evidence.png` and `evidence-1024.png` of the report |

## Confirmation

- None in the project yet: the check "apart" of the audit, and the unit test of the relations, both tried in the sources of the report.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations-2.md`, at the full level. The distance holds on every page. Its strongest finding on this decision, 11: the audit passes two paragraphs two lines apart. Finding 16: under a title, two paragraphs in Literata ask `space.part`, since they stand `space.group` apart (ADR 0064).

## Consequences

- The network page at 1440 px is 54 px longer than in the first round.
