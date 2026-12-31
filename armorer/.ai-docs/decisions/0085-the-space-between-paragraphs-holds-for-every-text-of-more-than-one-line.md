<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0085. The space between paragraphs holds for every text of more than one line

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

ADR 0079 gives a value to the space "between paragraphs". The pages of the space foundations hold two kinds of text it does not name: items of a list, up to seven lines long, 14 px apart, and the proofs beside two results, 41 px from the last line of one to the first of the next where 54.5 are asked. This ADR wins on the reach of that line; its value and its measure stand. The analysis: `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations.md`, finding 4.

## Drivers

1. Accessible by default (principle 21): who loses the line loses it in an item as in a paragraph.
2. One name, one distance (ADR 0083): `space.next` says one blank line.
3. The length of a page.

## Options

| Option | The same need is met | One line is one distance | Length |
| --- | --- | --- | --- |
| Status quo: paragraphs alone | no: 14 px between items of seven lines | no: 56, 41 and 42 px | as drawn |
| Every text of more than one line (chosen) | yes | yes: 56 px | 14 px for each long item; about 71 on the network page |
| Proofs, and not items | in part | no | about 71 px on the network page |

## Decision

- Chosen (the user decided): two texts that follow each other, one of them of more than one line, are parted by the value of ADR 0079, be they paragraphs, items of a list or proofs.
- Why it wins: on drivers 1 and 2, wholly. It loses on length; accepted.
- What Claude found after the answer, and the question did not say: with a true line between two results, the title over them needs `space.part` in place of `space.group`, by ADR 0081. The 71 px are 15 from the line and 56 from the title.
- Details: `.ai-docs/topics/design/space.md`, "Accessibility"; that two items of one line stand one line apart too, which wins on that line of "Risks": ADR 0168.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Paragraphs alone | drivers 1 and 2 | `source/system/list.json` of the crit | W3C said that items are no paragraphs |
| Proofs, and not items | driver 1 | the same | readers told long items apart by their marks |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A list of short items grows for nothing | items of one line keep half a line | the page of the design, drawn again |
| Two results part, and no longer compare | the block holds with one line between them | `evidence.png` of the crit |

## Confirmation

- None yet: a check of the gap between texts, in the audit of the pages, which the next round of the foundations writes.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations.md`, finding B3, accepted by the user's answer: the audit passed 14 px since that is a value of the set, and no check measured ADR 0079.

## Consequences

- The foundations change their lists, their results and the distance under a title.
