<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0156. The data puts the title of a result together, and nobody types one

- Status: Accepted
- Date: 2026-12-29
- Area: `design`
- Decided by: the session `manager-sessioni-claude`, to which the user delegated the answer; it takes away 13 titles that the user signed, so it waits for the yes of the user before 1.0.0

## Context

- A person typed the title of a result, the data wrote one of its two words, and a closed list of English words refused what turns them round. Each reading of that list found another way: "far from", "Before cargo, …", "monados saves less time" (ADR 0152, which left this choice to before 1.0.0).
- The title for a difference that does not hold was never read at all: of runs that mix, "cargo is faster than make" is printed.
- ADR 0118: "Another false title that the data makes is answered by a smaller contract, never by one more list". This ADR does so. It wins on the lines about the title of ADRs 0118 and 0152; what 0152 says of the phrases and of the units stands.
- The analysis: `.ai-docs/reports/designs/2026-12-29-result-title-from-the-data.md`.

## Drivers

1. A piece met alone is true (ADR 0103).
2. The contract gets smaller, from ADR 0118 and principle 10.
3. What a person must read again is little: no check reads whether a text is true.
4. The title sounds as a person would write it.

## Options

| Option | 1. True | 2. Smaller | 3. To read again | 4. Sound |
| --- | --- | --- | --- | --- |
| Status quo: typed, with a closed list | 10 of 10 false titles tried are printed | no, the list grows | each title | best |
| The thing in a field of its own, a verb of a list, the two words and a complement | the complement is free text | no: three fields, one more list | each complement | good; 38 of 82 honest titles cannot be said |
| The sentence of a slide, with the conditions in short (chosen) | but for the 54 texts of the register, which slides and covers print today | 633 lines of the reader and the schema out, 43 in | 54 texts, once | fair |
| The measure alone | yes | most | none | it says no result |

## Decision

- Chosen: `title` leaves the contract. The title of two things with their `words` is what a slide says of them, then each condition in short: "Less wait for the passphrase at boot with monados than with NixOS, VM"; and "Not clear if there is less …" where nothing holds. For any other result it is the measure, with the same conditions.
- **The title of a yes or a no is a question:** its last character is "?", after the conditions. The measure of a number claims nothing, but that of a yes or a no is often a statement, and three titles of monados said what an answer denies: "Another IPv6 link-local address on another network", where the three systems say no; "False clock on the network refused", where NixOS takes it; and "Data that shrinks to a third, the program is not killed", the same with a swap disk, where both say yes, and without, where NixOS says no. The critic of the code found it, and the delegated session decided it on 2026-12-30.
- The conditions are never left out: without them 7 of the 23 measures of monados have opposite titles from a table to another, and 5 more claim in one what is not clear in another. A long title goes on to another line, and nothing of it gives way.
- **What it does not close:** 54 texts by hand can stand in a title, 23 phrases, 24 conditions in short and 7 names, 52 of them in one today, and any can lie: "{word} time saved", or "not true" for a condition. A person reads each once, in one table generated from the register, so that a new one is seen in the diff. The list of ADR 0152 stays for the phrases alone, and no list reads the conditions: "a list stops the words and not the lie" (the delegated session).
- `claims.most` goes too, with its check: only a title said it.
- Why it wins: it says a result, on a page that otherwise opens with a label, with no text that is not on the slides and the covers already. It loses on driver 4 to a typed title: "no free text beats a better sound" (the delegated session).
- Details: `.ai-docs/topics/design/data/contract.md`; how the title is written: `.ai-docs/code/internal/result/words.md`; the table of the texts: `.ai-docs/code/internal/register.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | `source/tries.txt` of the analysis | a list could be finished |
| The thing, a verb and a complement | drivers 1 and 2 | "in no time" fits any complement | its complement were a closed choice too |
| The measure alone | a page that says no result | 154 published results have it today | one of the 54 texts were found false: this is the way back |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A text of the register that is false | the 54 stand in one generated table, and a change of it is in the diff | `task check` holds the table to the register; that a person reads it is a hope |
| A result of two things with no `words` has a label, and nothing says why | `README.md` says it; each published one has them | `TestRegisterHasTheWordsOfEachResultAndNoMore` |
| A person types a title on the page, outside | `README.md` says where one's own words go | a hope |
| Three things, a trend and an outcome have a label for a title, and a yes or a no a question that does not say the answers | neither claims anything; words for them are a minor version | `TestPublishedResultsAreToldApart` wants each yes or no asked |

## Confirmation

- `results/testdata/refused.jsonl` has a typed title of each kind, and `most`, which `TestReaderRefusesByName` and `TestSchemaRefusesWhatLeavesTheContract` read. `testdata/pieces.jsonl` of `internal/result/` has each form of the title and each result that has its measure for one. `FuzzEveryWordIsTrue` reads the title of 8,000 random results at each run from the data alone, and is shown false ones. `TestPublishedResultsAreToldApart` wants no title of the 154 published results said twice, and each yes or no asked, `TestSignedTitlesHaveTheirNewOnes` the 13 signed ones beside the new, and `TestGeneratedFilesAreInLine` the table in line with the register.

## Critique

- `.ai-docs/reports/designs/2026-12-29-result-title-from-the-data.md`, one critic, 8 findings, each accepted. The strongest: the design said that one text can still lie, and the conditions in short end in the title too, where "not true" is printed. Accepted: the texts are counted and named, and read together in a generated table, which is built first.
- `.ai-docs/reports/reviews/2026-12-29-implementation-title-from-the-data.md`, one critic on the code, 9 findings, each accepted. The strongest: the measure of a yes or a no can be false as a title.

## Consequences

- The 13 titles that the user signed go: 5 become sentences, 8 the name of their measure, 5 of these with conditions. Each stands beside its new one in the analysis, rows 78 to 90, and those 5 in the report of the code.
- The piece on "at once" is no longer needed: nobody can write it.
