<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0152. A title that holds takes no word that denies or multiplies its two, and a phrase starts with the word of the data

- Status: Accepted
- Date: 2026-12-26
- Area: `design`
- Decided by: the session `manager-sessioni-claude`, to which the user delegated the answer that day; the user confirms it before 1.0.0

## Context

- The data writes one of the two words of a title, and a person the rest. Of NixOS default, 38 s, and monados, 25, four titles were taken and printed false: "monados is not [slower|faster]", "Without monados a file is read [slower|faster]", "monados is ten times [slower|faster]" and "monados takes hardly [more|less] time than NixOS default".
- So were the phrases of a slide, a sheet and a cover: `{word}` could stand anywhere in them, as in "hardly {word} to read a large file", and `{word}{unit}` was printed "lessms".
- The session asked for both to be closed before the first program that writes a title.
- ADR 0118 closed the round on words: "Another false title that the data makes is answered by a smaller contract, never by one more list". This ADR wins on that line for the titles, after the smaller contract was tried first; for the phrases it follows it.
- The analysis: `.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas.md`.

## Drivers

1. A piece met alone is true (ADR 0103): a false title that is printed is the worst fault of this contract.
2. An honest title passes: what a person cannot write is written outside the contract, where nothing checks it.
3. What is closed today can open later at little cost, from principle 17.

## Options

Of the titles that hold: 82 honest ones, those that the user signed, of the examples and of the cases; and 22 false ones, 14 written with the list or for it, and 8 that a trial and a critic found and that no list has (`source/two_ways.txt` of the analysis, run on the schema that ships).

| Option | The false ones | The honest ones | Way back after 1.0.0 |
| --- | --- | --- | --- |
| Status quo: a line in `README.md`, and a person reads | all 22 pass | all pass | closing it is a major version |
| `holds` is its two words and one complement | none passes | none passes: each names what it speaks of before its two words | opening it is a minor version |
| A closed list of words outside the two (chosen) | the 14 do not pass, the 8 do | all pass | one word more is a major version, one less a minor one |
| The thing in a field of its own, and a title that the data puts together | not tried: it is a design of its own | 38 of the 82 begin with no thing, so it could not say them, 29 if a complement may stand first | none: it is chosen before 1.0.0, or not at all |

For a phrase: `{word}` anywhere, with the same list; or `{word}` first and a space after it, which each of the 63 signed phrases already does; or both (chosen), since "less time is not needed" denies the word from after it. None of the 69 phrases of `words` nor of the 30 of a page that the cases hold has a word of the list.

## Decision

- Chosen, for a title that holds: outside its two words it takes no word of a closed list, whole and in any case: no, not, never, nor, none, neither, nobody, nothing, nowhere, cannot, hardly, barely, scarcely, rarely, seldom, almost, nearly, times, thrice, "fail to", "fails to", "failed to", "stop being", "stops being", "stopped being", "instead of", "rather than", half, a word that ends in n't, with any of seven apostrophes, and one that ends in fold. Nor an amount in words, which the runs may deny: percent and its like, a third, a quarter, a fifth, a tenth and their plurals, "order of magnitude"; past a hyphen too, as "ten-times" and "two-thirds".
- "Without" says what was not there, as in the signed "Without AES in the processor, monados reads a large file [faster|slower]". Before the two words a comma closes it, unless "or" or "and" follows, and it never names a thing of the result, since what is done without one is done by the other. That it names a thing the reader sees, and the schema cannot.
- A title compares with no thing before its two words: after "compared with", "compared to", "unlike", "versus" and "vs" a name is refused where the title is asked for, as after "than", up to a comma as above. "Before cargo, …" has honest uses, and a person reads it.
- The refusal names the word, and says how to write the title again: "Without a network, " for "With no network, "; and first, for a thing whose name holds such a word, as "disko without LUKS2", its `said` or its `short`.
- Chosen, for the three phrases of `words`: each starts with `{word}` and a space, and `{unit}` stands alone between two spaces. They take no word of the list either, and neither does the phrase of a page. And none of the four names a thing of the result, by its name, its `said` or its `short`: a cover said "36% less time with make" of the slower one. Nor do they end with a full stop, or hold two spaces.
- A unit is no number of times (times, x, ×, a word that ends in fold or in "-times"; a product takes a hyphen, "GB-seconds"): the difference stands beside "more", and from 3 times to 6 a slide said "3 times more".
- The list stays closed to the honest words that it loses, as "response times", "scaffold", "unfold", "builds that fail to end" and "in the time to start with no network": the refusal and `README.md` say how to write each, "response time", another word, "failed builds", "without a network".
- `README.md` says that the list is English and closed, so who writes a title reads it again with its numbers in front.
- Why it wins: on drivers 1 and 2 for the titles, where the smaller contract loses all of driver 2; for the phrases both cost nothing. It loses on driver 3, since a word that is found missing after 1.0.0 is a major version: accepted, since it is the same for each list of ADR 0118.
- A list is never finished: each reading of it found more. So the last option is to be decided before 1.0.0, as "Open points" of `.ai-docs/code/results.md` says.
- Details: `.ai-docs/topics/design/data/contract.md`; how the lists are held: `.ai-docs/code/results.md`, "A case"; that nobody types a title, which wins on each line of this ADR about one: ADR 0156.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the four titles, printed by the code | no program wrote a title |
| The two words and one complement | driver 2 | 0 of 82 honest titles, the four that the user signed among them | the thing were given apart from the title |
| The thing in a field of its own | nothing yet: it is not designed, and the session put it off to before 1.0.0 | 38 or 29 of 82 honest titles that it could not say | its design says those titles, or the user gives them up |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A word that denies is not in the list, as "far from", or hides behind a hyphen, as "no-longer"; or an amount is in other words, as "by a factor of ten"; or a thing is named after another word that turns the title round, as "Before cargo, " and "Next to cargo, ", or inside a list or at its end, as "Without a cache, cargo, or a network, " and "Without a network, a cache, or cargo, "; or one says too much, as "much [slower\|faster]" of a small difference and "[slower\|faster] in every run" of runs that mix | `README.md` says so, and to read each title with its numbers in front | a hope, said here |
| An honest title or phrase is refused, as "three times a day", "when nothing else runs", "on a disk that is almost full", "response times" or "scaffold"; or a phrase that holds the common noun or the article by which a thing is called, as "A". A word before a hyphen passes, as in "no-cache" | the refusal names the word; opening the list is a minor version | the 82 titles, and the cases of `testdata/taken.jsonl` |
| The list of the schema and that of the reader part | each word is tried on both | `TestEachTextRefusesTheWordsThatTheDataSays` |
| `README.md` leaves a word out | the list is read there whole | `TestReadmeListsTheWordsThatATextRefuses` |

## Confirmation

- `results/testdata/refused.jsonl` holds the four titles, a phrase that does not start with its word, and one with its unit joined, which `TestReaderRefusesByName` and `TestSchemaRefusesWhatLeavesTheContract` read. `FuzzEveryWordIsTrue` refuses a title that denies its two words or compares first with a thing, and a phrase that denies, by a list of its own; `FuzzSchemaAndReaderAgree` wants a phrase that names a thing refused, by names that the test finds by itself; `testdata/pieces.jsonl` of `internal/result/` has each word that compares.

## Critique

- `.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas.md`, by its two critics, with the code; then `.ai-docs/reports/reviews/2026-12-26-result-canvas.md`. The strongest finding: a phrase could name one of the two things, and a cover then said "36% less time with make" of the slower one. The names are refused there since, the titles that compare first with a thing and the units that multiply are too, and the other forms of "fails to" and "stops being" joined the list (`.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas-2.md`).

## Consequences

- From 1.0.0 the list closes no more without a major version. Until then a word that a study shows missing joins it with its case in `testdata/refused.jsonl`.
