<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0116. The contract of a result holds the words of the measure and the short name of each thing

- Status: Accepted, but for the one gate that refuses a piece without one of its words (ADR 0171)
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0046 until 2026-12-24, when it met the default branch.
- ADR 0114 asks the one reading for the whole sentence of every canvas, and the contract of ADR 0110 did not hold the words to make it: a cover had no short word for its measure, two things with the same first word passed as named, a plural was guessed, and a unit as long as "fragments" was lost: `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations-2.md`, findings 2, 3, 5, 7, 9 and 13.
- What products write to describe a result is a one-way door from 1.0.0. The analysis: `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`, "The contract".
- This ADR wins on ADR 0110 for the fields it names. The rest of ADR 0110 stands.

## Drivers

1. No sentence is typed beside its data (ADR 0114).
2. A fault stops at the entrance and has a name, from principle 11.
3. The least that a person has to write for each result.

## Options

| Option | No sentence typed | Refused by name | To write |
| --- | --- | --- | --- |
| Status quo: a phrase and a unit | no: slides, trends and tables typed theirs | in part | 1 phrase |
| The parts of the sentence in the contract, joined by the reading (chosen) | yes | yes | 6 short parts for each measure, once for all its results |
| The whole sentence of each medium in the contract | no: 3 sentences that can disagree with the data | no | 3 sentences for each result |

## Decision

- Chosen (the user signed it):
  - `words`, what a slide, a sheet and a cover say of the measure, asked for only where a result goes on one of them;
  - `short`, the name of a thing on a cover, which no two things of a result share, and `said`, its name in a sentence;
  - `each` with both forms, `one` and `many`, since no rule makes a plural;
  - `basis`, what one value is made of when it is not a run;
  - a thing has runs, or `missing` with its reason, or an answer: never two of them;
  - a rule asks at least one thing, and a trend that claims has a phrase, a rule and a statistic.
- The reading refuses a comparison word typed by hand, and one gate refuses every piece, a page and the image of a README too, that leaves out one of its words.
- Why it wins: on drivers 1 and 2. It loses on driver 3, accepted: the parts are written once for a measure, and those of 22 measures serve the 77 results of two things.
- Details: `.ai-docs/topics/design/data/contract.md`; the test of the words of a canvas: `.ai-docs/code/internal/result.md`, "How the verdict is held". The one gate that refuses a piece without one of its words is gone, which wins on that sentence: ADR 0171.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | the false slide that the crit had accepted | no piece left the page |
| Whole sentences | driver 1 | two medians swapped in a typed sentence passed | a medium needed a voice the reading cannot give |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The joined sentence reads badly | every real result read on one sheet for each medium | a person; no check reads sense |
| A short name is too long, and a cover is lost | the refusal says how wide it is and how much room there is | `source/checks/canvas-every-cover.txt` of the report |
| A title is still prose | it takes "more" or "less" from the data, and says another thing when nothing holds | the unit tests for the word; a person for the rest |

## Confirmation

- None in the project yet. The increment "The contract" brings the unit tests of the report: a refusal for each field, and each false piece of the crit.

## Critique

- `.ai-docs/reports/crits/2026-12-30-docs-slide.md`, "ready with fixes", on the first piece built. The strongest finding on this decision is 10, minor: the short word of a thing in the sentence, "NixOS", and its name in the drawing, "NixOS default", stand on one piece. No fix is advised.

## Consequences

- The studies of monados get a table of words for their measures.
- A new required field is a major version once the contract is published.

## Revisit when

- A result is written in a second language: the parts are of English grammar.
