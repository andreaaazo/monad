<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0110. A result is one contract, and every word and mark comes from its one reading

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0040 until 2026-12-24, when it met the default branch.
- The interface signed with ADR 0107 could not make the states it was signed for, judged two things of three, wrote a value no run has on a run's line, and let a slide leave out the condition that makes its result true: `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md`, findings 2, 3, 4, 8, 9, 10 and 17.
- What products write to describe a result is what they build against: a one-way door from 1.0.0. The analysis: `.ai-docs/reports/systems/2026-12-24-data-foundations-2.md`, "The contract".
- This ADR wins on the interfaces of ADR 0107; its three components and its pairs stand.

## Drivers

1. A claim is never stronger than its runs, and a piece met alone is true (ADR 0103).
2. The schema first, from principle 3, and one source, from principle 9.
3. A fault stops at the entrance and has a name, from principle 11.

## Options

| Option | True alone | Schema first, one source | Stops by name |
| --- | --- | --- | --- |
| Status quo: the fields of ADR 0107, each drawing and piece with its own words | no: three pieces with no condition | no: ten fields read and not listed | on a canvas only |
| One schema with a form for each kind of result, and one reading that gives verdicts, claim and words (chosen) | yes: a piece without a word it needs is refused | yes | yes, everywhere |
| The same schema, with the verdict and the claim written by who makes the piece | no: a claim can be typed | in part | yes |

## Decision

- Chosen (the user signed it): `result.schema.json`, with five kinds: things, outcomes, pairs, trend, answers. One reading validates it and gives the levels, one verdict for each later thing against the first, the claim, its words, and the list of what a piece must say.
- A result names its statistic, `median` or `mean`, its rule, and the conditions it holds under, each in a long and a short form; an empty list says that nothing limits it. At most three things.
- A level that no run holds, as a mean or the median of an even group, has a thin line of its own with its value; each run keeps its own.
- Numbers are compared as the decimals of the data, so exactly 10% holds.
- On a cover the statistic and the number of runs may give way, never the condition nor a name.
- Why it wins: on all three drivers. It costs a longer description for each result.
- Details: `.ai-docs/topics/design/data/contract.md`; its test: `.ai-docs/code/internal/result.md`, "How the verdict is held". No code refuses a piece typed by hand any more, which wins on that sentence of this ADR: ADR 0171.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1, 2 and 3 | the findings above | one person wrote every page |
| The verdict written by the maker | driver 1 | the canvases of the first round, "0%" and "×3.3" typed by hand | a result had no rule |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A result does not name a condition it has | the schema asks for the list, and a person reads it beside the other results of its source | none by a check |
| The one reading is wrong, and every page with it | the checks read the data by themselves, in another language | 77 faults planted, 77 caught |
| With three things nobody compares the second with the third | the words say "Each step is from the first" | seen in `states-phone.png` of the report |

## Confirmation

- None in the project yet. The increment "The contract" brings the schema, the tests of the verdict at 9.9, 10 and 10.1%, and each result of the benchmarks read or refused by name.

## Critique

- `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations-2.md`, 3, from critic B: the refusal looks for loose pieces of text, so false slides and covers are accepted. Reproduced, accepted; ADR 0114 answers it, and wins here on what a cover may leave out.

## Consequences

- The results of the benchmarks need their conditions written. The composition of the canvases takes the same contract, by its own ADR on the condition of a piece.

## Revisit when

- A product has a result that no kind describes.
