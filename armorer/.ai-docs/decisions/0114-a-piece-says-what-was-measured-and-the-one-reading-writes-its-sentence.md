<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0114. A piece says what was measured, and the one reading writes its sentence

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: user

## Context

- Its number was 0044 until 2026-12-24, when it met the default branch.
- The contract of ADR 0110 asks a piece for its names, conditions, unit, statistic, count, claim and direction, and not for what was measured: none of the 71 covers made from the real results said it, and one wording stood on the covers of three machines. Its refusal looks for loose pieces of text, so a slide with its two medians swapped passed: `.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations-2.md`, findings 2, 3 and 14.
- This ADR wins on ADR 0110 for what a cover may leave out, and for who writes the words of a canvas. The rest of ADR 0110 stands.

## Drivers

1. A piece met alone is true and can be understood, from ADR 0103: a cover is the piece most often seen alone.
2. One source, from principle 9: a sentence typed beside the data can disagree with it.
3. Nothing fails in silence, from principle 11.

## Options

| Option | Understood alone | One source | Refused by name |
| --- | --- | --- | --- |
| Status quo: the measure not asked, sentences typed and searched for words | no: "48% less, in MiB" | no: false sentences accepted | only a missing word |
| The measure and the order asked, and the sentence returned whole by the reading (chosen) | yes | yes | yes |
| The measure asked, and the address left out where there is no room | yes, but some covers do not say where the data is | yes | yes |
| Sentences typed, with each value tied to its thing | yes | in part: a denial still passes | in part |

## Decision

- Chosen (the user decided): what was measured is a word that every piece must say, with a short form in the contract as each condition has. A cover that cannot hold it is refused by name.
- A cover says the order of its runs at its zero, "0, lowest first"; where a run stands on the zero and leaves no room, it says "0".
- The one reading returns the whole sentence of a slide, a sheet and a cover, as it does for a page; a piece places it and writes none.
- Why it wins: on all three drivers. It costs covers, and freedom in the words of a slide.
- Details: `.ai-docs/topics/design/data/contract.md`; the test of its title, sentence, foot, image and canvases: `.ai-docs/code/internal/result.md`, "How the verdict is held". A piece that leaves a word out is no longer refused by name, which wins on that line of this ADR: ADR 0171.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1, 2 and 3 | the findings above | a cover were never seen without its page |
| The address left out | driver 1 | the linked page holds the statistic a cover may leave out | the medium always carried its own link |
| Sentences typed with tied values | driver 2 | "Not only on a processor without AES" was accepted | a slide needed a voice the reading cannot give |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| Fewer covers: 54 of 77 results fit with short names made in haste, where 71 fit without the measure | the short name is written with care, for each measure | 62 of 77, counted in the third round with the words of ADRs 0115 and 0116 |
| A generated sentence reads badly, as "in per second" did | each is read aloud on one sheet of every result | a person; no check reads sense |
| A title is still prose, and can say what the data does not | the doc says that no check reads it | none by a check |

## Confirmation

- None in the project yet. The increment "The contract" brings a test for each word refused, and the false pieces of the crit, all refused.

## Critique

- `.ai-docs/reports/crits/2026-12-30-docs-slide.md`, "ready with fixes", on the first piece built. The strongest finding on this decision is 5, important: the sentence that the reading writes, "Each line is a run", stands beside six runs and six other lines. The new words wait for the user.

## Consequences

- The measures of the benchmarks need a short name. The composition of the canvases places the sentence, and no longer writes it: its work is told.

## Revisit when

- A cover travels only beside its page, or a product writes its slides by hand.
