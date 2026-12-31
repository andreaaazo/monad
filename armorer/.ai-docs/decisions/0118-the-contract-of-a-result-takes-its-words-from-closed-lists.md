<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0118. The contract of a result takes its words from closed lists

- Status: Accepted. The user confirmed it, 2026-12-31 (ADR 0170)
- Date: 2026-12-24
- Area: `design`
- Decided by: the session `manager-sessioni-claude`, to which the user delegated the answer that day; the user confirms it before 1.0.0

## Context

- ADR 0116 gave the contract the parts of its sentences, and says that the reading refuses a comparison typed by hand. The schema signed with it leaves the two words of a direction free, and its reading looks for a typed comparison in `phrase` alone.
- Tried on the signed reading: with its two words swapped, a result 34% slower prints "34% faster"; "twice as good as any" passes in a phrase of a canvas; a misspelt place, `{unt}`, is printed.
- The signed schema is in JSON Schema 2020-12, and its patterns look ahead, which the validator of the project cannot do: it does not load. Every other schema of the project is draft-07.
- The analysis: `.ai-docs/reports/designs/2026-12-24-result-contract.md`, then `2026-12-24-result-contract-2.md` beside it. This ADR wins on ADR 0116 for the values its fields take. No field changes its name or its meaning.

## Drivers

1. A piece met alone is true (ADR 0103).
2. A fault stops at the entrance and has a name, from principle 11.
3. What is closed today can open later at little cost, from principle 17.

## Options

| Option | A piece is true | Refused at the entrance | Way back after 1.0.0 |
| --- | --- | --- | --- |
| Status quo: free words | no: the three trials above | no | closing them is a major version |
| The dialect alone changes | no | no | the same |
| Closed lists (chosen) | yes, for the direction; a person reads the rest | yes, and the 105 published results pass | one more value is a minor version |
| No words: the reading takes the direction from the unit | yes | nothing to refuse | bringing the fields back is a minor version |

## Decision

- Chosen:
  - `words` is less and more, fewer and more, or slower and faster; `ways` is low and high, short and long, or slow and fast; slower and faster only of a rate, as the critique below asked;
  - `{word}` stands once in each phrase, `{unit}` in `difference` alone, and there is no other place to fill;
  - no comparison is typed in a phrase, a condition or the basis;
  - a text is one line, with no space at its ends;
  - the schema is draft-07.
- `verb` is closed too: it is, there is, there are. "It is not" would deny a sentence that the data makes. Claude added it after the answer, and the same session agreed, on the user's delegation.
- Added by the review of the design, decided the same day by the same session on the user's delegation:
  - slow and fast go with slower and faster alone, and slower and faster with nothing else;
  - no comparison is typed in a measure, a name or `each` either, and no figure in `words` that the measure does not hold;
  - two things never share the name that a sentence gives them;
  - a number is 0, or from 1e-12 to under 1e15;
  - each rule that looks at one member alone is written in the schema, and not in the reader only; a rule between two members is in a description.
- Added by the second design, decided the same day by the same session on the user's delegation:
  - the forbidden words, "than" among them, are looked for as whole words and in any case; each refusal says the field, the word it found and what to write instead;
  - the name, `said` and `short` of one thing are never those of another;
  - `unit` is read as the other texts are, stands as a whole word in the phrases, and is refused in three forms: a share under another name ("percent", "% of the CPU"), a figure at its start, and a rate ("per second") that `whole` leaves out;
  - a text holds no character that nobody sees, and no accent apart from its letter (U+0300 to U+036F, and the two Japanese marks of voice); two names that differ in their spaces alone are one name;
  - in a title: no figure that the measure, a name or a condition does not hold; no "best", "highest", "lowest" or "worst"; no comparing word outside its two words, but "than" after them; before them only the thing that the difference is of, and after them only the first thing.
- Added by the critique of that design, decided on 2026-12-25 by the same session on the user's delegation:
  - the two words of a title are a closed list of pairs, the word for the higher value first, and **the unit says which**. No field is added.

    | The unit | Its pairs |
    | --- | --- |
    | any, known or not | more and less, more and fewer, higher and lower, larger and smaller, grew and shrank; and better and worse, turned by `better` |
    | a time: ns, µs, ms, s, min, h, d, or a word from "seconds" to "years" | also longer and shorter, later and sooner, later and at once, slower and faster |
    | a rate: "MiB/s", "per second", any unit over or per one of those times | also faster and slower |

  - a title has its two words once: typed twice, the data would say the same of both things. A second comparison is another title, or a sentence in the text;
  - the refusal prints the pairs of that unit, and says which value each of the two words found would be said of. The 13 titles that the user signed pass, word for word;
  - "time", "wait", "delay", "latency", "duration", "seconds", "minutes" and "hours" stand in a title that holds or in a phrase only where the unit is a time; "speed", "rate", "throughput", "bandwidth" and "pace" only where it is a rate. The answer let them pass where the measure says them too; Claude left that out, because a rate whose measure says "time" would say "less time" of the slower one;
  - **the round on words is closed.** Another false title that the data makes is answered by a smaller contract, never by one more list; what prints nothing false is a limit. A new pair enters with the study that asks it;
  - where the unit is "%", `difference` holds `{unit}`, which the reading fills with "points" (ADR 0111, by the user), and no phrase types a share.
- Why it wins: on all three drivers. A closed list costs a request to the system when a study needs another word.
- Details: `.ai-docs/topics/design/data/contract.md`; what a phrase may not say around the word of the data: ADR 0152; that nobody types a title, which wins on each line of this ADR about one: ADR 0156.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | the three trials | no study wrote its own words |
| The dialect alone | drivers 1 and 2 | the same | the same |
| No words | it changes fields the user signed; a unit does not give the noun: "s" is "processor time" in one study, and "time to set a clock" in another | the 22 sets of words of the results | every unit of a result were in a list of the system |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A study needs a direction that is not there, as colder and warmer | the refusal names the field, and a new value is a minor version | `TestReaderRefusesByName` |
| An honest text is refused: a phrase with "every", a name that looks like a word of the list | a list of right texts that must pass, such as "Thanos" and "faster-whisper"; opening a rule is a minor version, closing it a major one | `testdata/taken.jsonl`; the published results pass |
| A list of words is never complete: "quickest" passes, and "worst" passes outside a title, since "worst case" is in the name of a published measure | a person reads the texts | a hope, said here |
| A pair that a study needs is not there, as "warmer" and "colder" | the refusal prints the pairs; one more is a minor version | `testdata/titles.jsonl` holds the signed titles |
| Two names look alike in two alphabets, a Latin "o" and a Cyrillic one | a person reads the names | a hope, said here |
| A word is right by the list and false for the measure | the unit decides the pair, the ways and the words of time and speed | the general test, on each pair and each unit; `source/faults.txt` of the design, "a pair let in" |
| A title speaks of something else than the measure, as "seconds" in another word, or a "beside monados" of a name that the result does not hold | a person reads the titles | a hope, said here |

## Confirmation

- In `results/`: `testdata/refused.jsonl`, a case for each closed value, which `TestSchemaRefusesWhatLeavesTheContract` reads, and `TestEachTextRefusesTheWordsThatTheDataSays`, which tries each word of the lists in each text. The words of a canvas, the title and the reader come after: `TestReaderRefusesByName` and `TestSchemaAndReaderAgreeOnEveryBrokenMember` come with the reader, and `FuzzEveryWordIsTrue` with the general test, which reads each sentence of 8,000 random results against their numbers.

## Critique

- `.ai-docs/reports/reviews/2026-12-24-design-result-contract.md`: not ready. Its strongest finding on this ADR: each list was closed and the pair was not, so "less time" with "slow" printed "34% less time… No run of one is as slow", where that one is the slower.
- `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, "Independent critique": not ready. Its strongest finding on this ADR: a title typed as `[shorter|longer]` printed "monados takes a longer time", where it takes 34% less, because the words that a title may compare with were an open list. Closed and turned by `better`, they were still false: of a speed the contract refused "a shorter time", and offered "a longer time" of the faster system. So the unit turns them now. Read twice more by the same critic: a title with two pairs said the same of both things, and has one pair now; then "nothing is left that blocks".

## Consequences

- The names, the required fields and these values are a one-way door from 1.0.0. After it a rename, a removal or a new required field is a major version, with the old name valid for one major version: `oneOf` takes the old name or the new one, never both, and the description of the old one starts with "Deprecated since". Tried with the validator of the project.
