<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the published results of monados, 2026-12-26

- Skill: /implementa
- Commit: one, on the branch `feat/read-the-published-results`, over the default branch at `3436a9ef`.
- Begun on 2026-12-26, stopped there for want of the Figma file, and closed on 2026-12-29, with the file read and the newest measures.
- Answers: increment 10 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, "Plan", the last of that design.

Words used here: an *entry* is one line of a file of `monados/benchmarks/results/`, the results of one day. The *register* is `results/monados.json`, what the entries do not say of themselves. A *level* is the median or the mean of the runs of a thing. The *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run. The *listed cases* are those of `internal/result/testdata/`.

## Agreed

- Increment 10, from its draft, `source/10-published.diff` of the design.
- With it, asked by the session `manager-sessioni-claude` on 2026-12-26, a choice of its own by the delegation of the user, who has still to confirm it: 27.33 and 27.59 MiB of the kernel were written 27 and 28. In its words: "A difference that vanishes by rounding, or that looks like a larger one, is a false sentence: decide how many decimals with a rule that holds for every unit, not with a case apart for the kernel."
- Rows 52 to 56 of the table of the words wait for the user, and are not touched.
- Level: normal, as it was asked: one critic. It is a two-way door, and no program calls the reader (`.ai-docs/critique.md`, "The level of a run").

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. Two values that one text writes side by side give the difference that was measured to within a tenth of it, and so never none where there is one: any unit, any verdict, each pair of the things, the ends of a series, the least and the largest run of each group of an outcome, and the three values of pairs. The levels take one decimal more until it holds, up to one past those of the runs, and only past that do two means stay alike; `digits` typed that break it are refused where others do better. ADR 0153 | `internal/result/digits.go`, `beside()`, `warps()`, `takes()` | 38 new rows of `internal/result/testdata/`, on both sides of the tenth, larger and smaller, of a rise and of a fall; the levels of the 856 published results; the general test, which counts each difference again by itself, and four false sentences that it must see |
| 2 | Done. The register: the rule and the statistic of every study, the conditions of each table, the systems, the words and the phrase of each measure, the conditions that a measure has of its own, and what a study measured apart, with its schema | `results/monados.json`, `results/monados.schema.json` | `TestRegisterFollowsItsSchema`, `TestRegisterRefusesWhatItDoesNotKnow`, `TestRegisterHasTheWordsOfEachResultAndNoMore`, `TestPublishedResultsAreToldApart` |
| 3 | Done. The newest entry of each of the six studies, laid under the register, gives 154 results of the contract: 143 of measured things and 11 of a yes or a no. Of their 154 differences 72 hold, 45 mix, 26 have one run and 11 are too little | `results/monados_test.go`, `results/testdata/monados/` | `TestPublishedResultsFollowTheContract` counts each verdict, which confirms ADR 0119; `TestPublishedResultsSayWhatIsListed` has 72 pieces whole, each read, and `TestEachTableAndEachMeasureHasAListedPiece` wants one of each table and of each measure |

Door: two-way. No program calls the reader or the register, and nothing is published. The contract is one-way from 1.0.0.

**What differs from the design's draft, and why:**

- **A sixth study.** The disks of a server were first published after the design. The design asks for each published result, so its five tables have their conditions, and "One NVMe" and "Plain NixOS" are two systems more. In four of them the study has a disk measured alone too, of which it takes a share and claims nothing: the results leave it out, by `aside`, and speak of monados and plain NixOS.
- **The newest entries.** The copies are those of the default branch on 2026-12-29, and not of the day of the draft, so the counts are others: in the draft 51 held of 105, and on 2026-12-26 79 of 154. Since that day monados measured the disks and the disks of a server again: 50 of the 72 listed pieces have other numbers, each read again. "Upload to a far server" has its words.
- **The entries are copies, and `internal/result/testdata/published.jsonl` stays.** A line of `.ai-docs/code/results.md` wanted the files of monados read where they are, and that photo of 856 results gone. Read where they are, a new measure that a robot adds to monados turns its own pull request red for want of words here (choice 7 of the design). And the photo has the 702 older results, which the rule of the decimals was measured on.
- The test reads every medium that the reader writes now, 562 pieces, and asks `Check()` of every form.

## The rule of the decimals

`source/rules.py` counts, from the runs alone, how each pair of the 856 published results was written before, and what each rule would change. It never asks the reader anything; the reader then changed the same 220.

| Rule | Results with more digits | Pairs still a tenth or more away |
| --- | --- | --- |
| As before | none | 341 of 1,720, 116 of them written as no difference |
| The measured difference, in as many decimals | 265 | 68 |
| The same, unless it is under a tenth away | 160 | 86 |
| A quarter away at most | 166 | 80 |
| Half away at most | 137 | 126 |
| **Less than a tenth away** | **220, 46 of them by two decimals** | **none** |

- The quarter and the half let a difference look a fifth or 1.4 times as large, which is what was asked not to happen. The measured difference in as many decimals writes the most digits, 411.50 ms beside 39.05, and still not the truth: it rounds the measured one too, so 28.67 and 28.62 are 28.7 and 28.6.
- **Where no decimal helps, they stay alike:** two means of whole runs, 10.33 and 10.30, are both 10.3, since the levels take one decimal past the runs at most (signed).
- What stays: 27 and 28 of 27.4 and 28.4, where whole numbers say the same difference.

## The words for the user to confirm

**One table for the whole chain, for the yes before 1.0.0.** It holds each row of `.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas-2.md`, 1 to 56, word for word: "new in these fixes" and "changed in that piece" speak of the pieces before. **This piece adds 57 to 77, under "The decimals" and "The results of monados", and changes no row.** "Draft" stands where no signed result had the case, and says what the draft of the design or the signed code wrote.

### The sentence of a page

| # | Signed | New | Why |
| --- | --- | --- | --- |
| 1 | "6.0 ms with two, 1.5 with one. Medians of 2 runs and of 3." | "… Medians of 3 runs and of 2." | `two` stands first and has the 3 runs: each number stood for the wrong thing |
| 2 | "no run of one passes a run of the other" | "no run of one reaches a run of the other" | two equal runs do not pass each other, and the rule counts them as mixed |
| 3 | "6.635 GiB with two, 11.000 with one. … 4 GiB, and the rule asks 5 GiB." | "… 4.365 GiB, …" | 11 less 6.635 is 4.365 |
| 4 | "+4.9 s" in the table of the clock, and in its image | "+4.93 s" | from 0.30 to 5.23 it is 4.93 |
| 5 | "10.00% with two, 9.00 with one" | "10.00% with two, 9.00% with one" | "9.00" alone does not read as a share |
| 6 | "1.0 ms with one, 2.5 ms with two. No result with three" | "1.0 ms with one, 2.5 with two. …" | the unit stands beside the first value alone, as in every other signed sentence |
| 7 | Draft: "+1 points" | "+1 point" | one is not many |
| 8 | Draft: "It does not hold: 0%, and the rule asks 10%." | "It does not hold: the two means are equal." | from none to none it would ask a tenth of nothing |
| 9 | Draft: "12 ms, and the rule asks 150%" | "12 ms, and the rule asks 150% of 10 ms" | milliseconds cannot be compared with a percent alone |
| 10 | Draft: nothing, where the result has a `basis` and one thing has a single run | "Only one run of one, so nothing is claimed." | the reader took it for a finding |
| 11 | Draft: "One run of each", of three things with 1, 1 and 3 runs | "Only one run each of one and two" | the third has three runs |
| 12 | Draft: "+2%, the median of 3 pairs", of shares | "+2 points, …" | the difference of two shares is in points (ADR 0111) |
| 13 | Draft: "the median of one pair, from +2 to +2" | "one pair" | the median of one says nothing, and neither does its span |
| 14 | Draft: "the difference is 10% or more", from none | "the difference is 10% of 0 ms or more" | it says what the percent is a part of |
| 15 | Draft: a pair whose difference is none, "0" | "0.0", with the decimals of the others | the values of one list have the same decimals |
| 16 | "the difference is 10% or more", of 66.7 and 73.3 | "the difference is 10% or more before rounding" | the two written values give 9.9% |
| 17 | "from 5 to 5 ms", "from +2 to +2" | "each 5 ms", "each +2" | a span of one value is none |
| 18 | "Ms of the kernel clock" | "ms of the kernel clock"; a unit that starts with per has its capital, "Per second" | a unit keeps its letters, and "per" is a word |
| 19 | "10 with Acme Inc.. Medians" | "10 with Acme Inc. Medians" | one full stop |

**New in the piece on the canvases,** where nothing is judged. The first three close the condition of the manager, "no page without a foot goes out without saying what its numbers are":

| # | Before | New | Why |
| --- | --- | --- | --- |
| 20 | no foot, a result missing: "38 s with NixOS default. No result with monados: it crashed." | "38 s with NixOS default. **Median of 3 runs.** No result with monados: it crashed." With more things: "Medians of 2 runs each.", "Medians of one run and of 2.", "One run each." | nobody said what 38 is |
| 21 | no foot, one run of one thing: "25 s with monados, 38 with NixOS default. Only one run of monados, so nothing is claimed." | "… **Medians of one run and of 3.** Only one run of monados, so nothing is claimed." Over a foot too where the things are two | the same; and over a foot the numbers would stand in the other order (row 28) |
| 22 | no foot, one run of each, and a `basis`: "2 ms with two, 1 with one. Each run is the median of 100 packets." | "… **One run of each, so nothing is claimed.** Each run is …" | nothing said that they are one run each. Over a foot, which says it, the words are the signed ones |

### The title

| # | Signed | New | Why |
| --- | --- | --- | --- |
| 23 | "After a silence, the card of `fast` answers at once", of a result where `saving` leads | refused: "name saving before the two words, and only NixOS default after them" | the title gave to one setting the difference of the other |
| 24 | **New in the piece on the canvases.** "monados is not [slower\|faster]", "monados is ten times [slower\|faster]", "monados takes hardly [more\|less] time than NixOS default", "monados takes a third [more\|less] time" | refused, by a closed list: no, not, never, nor, none, neither, nobody, nothing, nowhere, cannot, hardly, barely, scarcely, rarely, seldom, almost, nearly, times, thrice, "fail to", "fails to", "failed to", "stop being", "stops being", "stopped being", "instead of", "rather than", half; percent, per cent, percentage, pct; a third, a quarter, a fifth, a tenth, and their plurals; "order of magnitude"; and a word that ends in n't or in fold, or, past a hyphen, in times or in a part, as "two-thirds" | the data writes the two words, and the rest of the title said the contrary, or an amount that nobody measured (ADR 0152) |
| 25 | **New in the piece on the canvases.** "Without monados a file is read [slower\|faster]" | refused: "say it by its name of the thing that the difference is of". "Without AES in the processor, monados reads a large file [faster\|slower]", which is signed, passes. A comma that "or" or "and" follows closes nothing: "Without a network, or cargo, the image is built [slower\|faster]" is refused too | what is done without one is done by the other |
| 51 | **New in the piece on the canvases.** "With no network, monados is [slower\|faster]"; "disko without LUKS2 takes [more\|less] time", of a thing with that name | refused: "What was not there is said with without, as "Without a network, "", and "name the thing by its said or its short, with no such word in it" | the list cannot tell an honest "no" from one that denies; the refusal says what to write |
| 53 | **New in these fixes.** "Compared with cargo, the image is built [slower\|faster]", and so with "compared to", "unlike", "versus" and "vs" | refused: "name cargo before the two words, and only make after them: what it is compared with stands there". "Unlike a cold start, cargo builds the image [slower\|faster]" passes, since a cold start is no thing of the result | it was printed "Compared with cargo, the image is built faster", of the faster cargo |

### The foot of a page, and an image

| # | Signed | New | Why |
| --- | --- | --- | --- |
| 26 | "0 µs, less is better", where the other thing has no result | "0 µs, less is better, one run" | nothing else on the page said how many |
| 27 | "0 s, lowest first. Each step is from fast", of three things whose runs differ | **Changed in that piece:** "0 s, means of 12 runs with fast, 4 with slow and 12 with saving, lowest first. Each step is from fast" | the sentence says the runs of two alone, in the other order. The piece before had "of 12 runs, of 4 and of 12" |
| 28 | "0 ms, less is better, lowest first", of one run of one thing and three of the other | **Changed in that piece: the signed words again.** The sentence above says "Medians of one run and of 3" | the piece before had "medians of 3 runs and of one" in the foot, in the order of the rows, under a sentence that names the two the other way round |
| 29 | "+2.5 to +2.5 packets, 2 pairs", "+1.3 to +1.3 MiB/s, one pair" | "each +2.5 packets, 2 pairs", "+1.3 MiB/s, one pair" | a span of one value is that value, and has no order |
| 30 | "+30.4 to +41.4%, 3 pairs" | "+30.4 to +41.4 points, 3 pairs" | the difference of two shares is in points |
| 31 | "0 to 0 s, 3 pairs" | "−0.01 to 0.00 s, 3 pairs" | the decimals of the sentence above |
| 32 | "0 per second, 9 runs", of two groups each of one value | "…, 9 runs, lowest first" | the two groups go up |
| 33 | "Each step is from fast", where no level changed; "0 s, 0 runs", where nothing has a result | nothing; "0 s" | no step is drawn; there are no runs to count |
| 34 | "Wait for the card after a silence, median: −63.8 ms", an image | "… −63.8 ms with `fast`" | of three things nobody could tell whose it is |
| 35 | "4 KiB random writes: +9.9%", an image | "… not clear, +9.9%" | alone, it said as a result what does not hold |
| 36 | "0 ms, less is better, lowest first", under an image whose runs differ | "0 ms, less is better, medians of 5 runs and of 3, lowest first" | an image has no sentence that says how many. Its rows stand in that order |
| 37 | "Wakeups of the processor in silence: one run", an image | "… one run each"; "only one run of disko default" where the other has more; "no result with NixOS default" for "missing" | it said of the whole measure what is true of one thing |
| 38 | "Each step is from the NixOS default", under an image | "Each step is from NixOS default" | the row says "NixOS default" |

### A slide, a sheet and a cover

Of the 45 results that the signed reading was tried with, it refuses 30, which are not two things with runs enough, and so does this code. The other 15 have a slide and a cover each:

| | The same | Other words | Refused |
| --- | --- | --- | --- |
| slides | 4 | 8: rows 39, 41 and 52 | 3: row 42 |
| covers | 10, but for the colon of row 40 | 2: row 41 | 3: row 42 |

Each that differs stands whole, with its reason, in `internal/result/testdata/signed.differs.jsonl`.

| # | Signed | New | Why |
| --- | --- | --- | --- |
| 39 | "each value is the median of its runs, 2 and 3" | "… of its runs, 3 with two and 2 with one" | the claim names `two` first, and the numbers stood in the order of the data. The manager chose the names |
| 40 | "two 25, one 38", on a cover | "two: 25, one: 38" | the user asked for the colon on an image: "Fedora 42: 38" reads as a name and a value |
| 41 | "two 1,000, one 1,100", of a thing that is typed | "two: 1,000, \`one\`: 1,100" | what a person types stands in backquotes, as on a page |
| 42 | "waits:/two 1, one 1 \| Per second" of phrases that never say the unit | refused: "write {unit} after {word} in difference, or the unit in it as a word" | nothing said that the numbers are in a second. The contract closed it in its piece on the words |
| 43 | "20 % less …: 25.5%, not 47.5", and on a cover "less …, %:/two 25.5, one 47.5" | "22.0 points less …: 25.5%, not 47.5%", and "less …:/two: 25.5%, one: 47.5%" | two shares are points apart (ADR 0111), and each has its sign |
| 44 | no form at all, or "Per second" alone, of a cover with no condition and two numbers of runs | refused: "add one, or as many runs of each thing: a cover has no room for two numbers of runs" | nothing on it would say how it was measured (ADR 0114) |
| 45 | "lowest first", or nothing, at the zero of a cover whose level is written as zero | "0" | a level stands there, and a reader looks for the zero (ADR 0114) |
| 46 | "They are less than 10% apart.", of two that are equal | "The two medians are equal." | the words of row 8 |
| 47 | "The rule asks 10%.", of 66.7 and 73.3, or of 47.5% and 25.5% | "The rule asks 10% before rounding.", "The rule asks 10% of 47.5%." So of a miss: "less than 10% of 91% apart" | rows 14 and 16: who subtracts finds 9.9%, or points |
| 48 | Draft: "{word}{unit}", printed "lessms" | refused: each phrase starts with `{word}` and a space, and `{unit}` stands between two spaces | ADR 0152 |
| 50 | **New in the piece on the canvases.** "{word} time is not needed", "{word} time, by ten times", and "not in the time to set a clock" of a page | refused, by the list of row 24; the refusal says "response time" for "response times", "failed builds" for "builds that fail to end", and "without a network" for "no network" | a slide said "34% less, time is not needed", and a page the like: the word of the data was denied from after it |
| 49 | "13 s, not 12", of a rise of 12%; "51.3 ms, not 46.7", of a claim of 10%; "100 ms with both", of 100.15 and 100.10. None of the published results | "13.3 s, not 11.9", "51.33 ms, not 46.67", "100.15 ms, not 100.10", on every piece | who subtracts the two written values must find the difference that was measured: 13 and 12 are 8% apart. It came with the piece on the sentence, and stands here since that table left it out |
| 52 | "Each line is a run, from the lowest; each value is the median of its runs, 4 and 3.", of a result whose `basis` is "the median of 3 moves" | "Each line is a run, from the lowest; each value is the median of its runs, 3 with two and 4 with one. **Each run is the median of 3 moves.**" A cover leaves it to its page | a line was not a run alone, and nothing on the slide said so. The names beside the numbers are row 39 |
| 54 | **New in these fixes.** "{word} time with make", "{word} time that make takes", "{word} time to build without cargo", and a phrase of a page that names a thing | refused: "say what was measured without "make", the name of a thing, or give the thing another name: the reading says the names" | a cover said "36% less time with make" of the slower one |
| 55 | **New in these fixes.** A unit "times", "x", "×", "ten-times" or "tenfold"; a phrase with a full stop at its end, or with two spaces | refused: "write the size in its unit, as MiB, as a share, in %, or a product with a hyphen, as GB-seconds: from 3 times to 6 is not "3 times more""; "leave out the full stop at its end: its sentence goes on"; "write one space between two words" | a slide said "3 times more" of what doubled, and "36% less time to read a file. with cargo" |
| 56 | "60 / more reads per second: / … / Per second, median of 3 runs, VM", on a cover | "60 / more reads per second: / … / Median of 3 runs, VM" | the unit stands there once. Where neither the phrase nor a value has it, the label says it, as signed |

### The decimals

**Rows 57 to 71 are the 15 results of the signed drawings whose numbers change, one by one: the user signed the numbers of the second column.** The rule that changes them was chosen by the session `manager-sessioni-claude`, which the user delegated, and not by the user: none of these rows stands until the user says yes. The verdict of each stays as it was.

| # | Signed | New | Why |
| --- | --- | --- | --- |
| 57 | Large file, read, "Desktop, NVMe": "833 MiB/s with the disko default, 830 with monados" | "832.5 MiB/s with the disko default, 829.8 with monados" | mix. The difference, as it was written and as it was measured: 3 for 2.7 |
| 58 | 4 KiB read, median wait, "Desktop, NVMe": "66 µs with the disko default, 65 with monados" | "66.1 µs with the disko default, 64.8 with monados" | mix. The difference, as it was written and as it was measured: 1 for 1.28 |
| 59 | Name looked up right after another, median, "Cable": "21.9 ms with the NixOS default, 21.9 with monados" | "21.88 ms with the NixOS default, 21.95 with monados" | mix. The difference, as it was written and as it was measured: 0 for 0.065 |
| 60 | Large file, read, "Laptop, NVMe": "833 MiB/s with the disko default, 837 with monados" | "832.5 MiB/s with the disko default, 837.3 with monados" | mix. The difference, as it was written and as it was measured: 4 for 4.8 |
| 61 | 4 KiB read, median wait, "Laptop, NVMe": "66 µs with the disko default, 65 with monados" | "66.1 µs with the disko default, 65.3 with monados" | mix. The difference, as it was written and as it was measured: 1 for 0.77 |
| 62 | Large file, read, "SATA SSD": "580 MiB/s with the disko default, 579 with monados" | "579.8 MiB/s with the disko default, 578.5 with monados" | mix. The difference, as it was written and as it was measured: 1 for 1.3 |
| 63 | Game, written, "HDD as the second disk": "109 MiB/s with the disko default, 108 with monados" | "108.6 MiB/s with the disko default, 108.3 with monados" | mix. The difference, as it was written and as it was measured: 1 for 0.3 |
| 64 | Game, first read, "HDD as the second disk": "24 MiB/s with the disko default, 24 with monados" | "23.9 MiB/s with the disko default, 23.7 with monados" | mix. The difference, as it was written and as it was measured: 0 for 0.21 |
| 65 | 4 KiB random writes, "HDD as the second disk": "122 per second with the disko default, 122 with monados" | "122.3 per second with the disko default, 122.0 with monados" | mix. The difference, as it was written and as it was measured: 0 for 0.3 |
| 66 | RAM of the kernel tables, "With a swap disk, as with hibernation": "27 MiB with the NixOS default, 28 with monados" | "27.4 MiB with the NixOS default, 27.6 with monados" | one run each. The difference, as it was written and as it was measured: 1 for 0.2 |
| 67 | Wait of a packet during an upload on the slow line, median, "Speed": "405 ms with the NixOS default, 38 with `saving`, 38 with `fast`" | "405.0 ms with the NixOS default, 37.6 with `saving`, 38.4 with `fast`" | one run each. The difference, as it was written and as it was measured: 0 for 0.85 |
| 68 | Upload on the lossy line, "Speed": "10 Mbit/s with the NixOS default, 94 with `saving`, 91 with `fast`" | "10.1 Mbit/s with the NixOS default, 94.1 with `saving`, 91.5 with `fast`" | one run each. The difference, as it was written and as it was measured: 3 for 2.61 |
| 69 | From connecting to an address, median, "Speed": "120 ms with the NixOS default, 132 with `saving`, 130 with `fast`" | "120.0 ms with the NixOS default, 132.0 with `saving`, 129.5 with `fast`" | one run each. The difference, as it was written and as it was measured: 2 for 2.5 |
| 70 | Network away for a minute, found again after, "Losing the network": "28 s with the NixOS default, 28 with `saving`, 27 with `fast`" | "27.96 s with the NixOS default, 28.45 with `saving`, 27.34 with `fast`" | one run each. The difference, as it was written and as it was measured: 0 for 0.49, 1 for 0.62 |
| 71 | Lost network found again, worst case, "Losing the network": "307 s with the NixOS default, 307 with `saving`, 67 with `fast`" | "307.2 s with the NixOS default, 306.6 with `saving`, 66.9 with `fast`" | one run each. The difference, as it was written and as it was measured: 0 for 0.6 |
| 72 | Draft: with `digits` 0 in the data, "+2 points", from 49 to 51%, of 49.4 and 50.5 | refused, "write 1": "+1.1 points", from 49.4 to 50.5% | what was measured is 1.1, and a person who types the decimals may not make it two |
| 73 | Draft: "3 of 6 runs, each 140 ms", of 139.6, 140 and 140.4; "the median of 3 pairs, each +13", of 12.5, 13 and 13.4 | "3 of 6 runs, from 139.6 to 140.4 ms"; "the median of 3 pairs, from +12.5 to +13.4" | "each" said of three values that they are one. No signed drawing has the case |

### The results of monados

Rows 17 to 20 of "What differs from the signed reading" of the design: they take effect here.

| # | Signed | New | Why |
| --- | --- | --- | --- |
| 74 | **New in this piece.** "Not clear", of the clock one hour ahead: 5.14 s with monados, 0.31 with NixOS | "4.83 s more time to set the clock right with monados than with NixOS", a loss that holds; with the last entry, "4.90 s more", 5.23 s and not 0.33 | the limit of 5 s that hid it is for two dates of one history, and never judges two systems (ADR 0119) |
| 75 | **New in this piece.** Wi-Fi "with simulated radios"; sound "with a simulated sound card" | also "in a virtual machine" | each condition is said (ADR 0115) |
| 76 | **New in this piece.** The two tables of the memory, "in a virtual machine" | also "with a swap disk" or "without a swap disk" | two results said the same |
| 77 | **New in this piece.** "Pieces" of a file, on the disks | "fragments" | the word of the study |

## The faults, planted by script

`source/faults.py` plants the faults of this piece, and `source/older.py` those of the pieces before again, on this code; `source/faults.txt` and `source/older.txt` are what they said. Each run has a ceiling of 4 GB and of 120 s, two at a time. A fault of the reader is tried on its listed cases first, and on the general test only while it is green. To run the first again, from `armorer/`: `python3 -I faults.py . <an empty folder> <go> 3667197d lines|planted|checks 1/1`.

| What | How many | Result |
| --- | --- | --- |
| The faults planted by hand: the rule of the decimals narrower, wider, or blind to one kind of value; the register with a word, a condition, a system or a run that is not so; with those of the critic | 60 | all red |
| Each value, condition and call of the changed lines of the reader, altered alone | 87 | 85 red, all on the listed cases; 1 does not build; 1 is seen by nothing |
| Each new check of the general test, switched off | 8 | 6 red, 2 seen by nothing |
| The faults of the pieces before, on this code | 212 | 210 red; 2 passed, and are red with a case added since |
| The checks of the pieces before, on this code | 41 | 39 red, 2 seen by nothing, the same as before |

- **The script found two holes, closed since, and every fault was run again.** The digits that a refusal asks for could be those of a worse difference, 0.4 and 1.2% for 0.35 and 1.2: the rule of this piece had taken over the only case that held it. And five faults were seen by the random results alone, one of them in 2 rounds of 3. Each has a listed case now, and the reader did not change.
- The 32 faults of the register, of its schema and of an entry were planted once more on 2026-12-29, on the newest measures: all red.
- An earlier count of this run was wrong: it looked for "red" in a line that names `blurred`. The outcomes above are read whole.
- The two of the pieces before passed because this rule no longer writes two pairs that differ alike, but in one case: with `digits` 4, the most that can be typed, of runs with five decimals. That case is listed now, and is an open point: the reader takes that 4, where leaving it out would tell the two apart. `README.md` says it.
- The one that nothing sees is the 1 of `max(len(reading.Groups), 1)`: a result of one thing has no two values, whatever is there (`.ai-docs/code/internal/result/unheld.md`).
- The two checks are asked by a reader that is wrong, and by no other. Each was tried with its own: a reader that takes any typed digits, and one that looks only at more digits, are red with the check and green without it (`.ai-docs/code/results/unheld.md`).

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the push, and changes nothing for anyone: no program calls the reader yet.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that task red on the default branch.
- It goes to the default branch as one direct commit, with no pull request: the user ordered it on 2026-12-27 for the works that are done, as the session `manager-sessioni-claude` reports, which pushes it.

## Checks

- The fast checks, `cmp AGENTS.md CLAUDE.md`, `git diff --check` and `task --dir .. check`: green.
- The unit tests, `task test:unit`: green, `results/` and `internal/result/` among them.
- `task --dir .. lint:commits`, on the whole history: green.
- What only the default branch shows, after the push: the job `Test` of "Checks", which runs the tests of every module together, and the general test with other random results than those met here. A red of it there is a true find: its start is in the log.

## Verified

**The Figma file, read on 2026-12-29:**

- Read whole: Brand Foundations, and Color Specification but for its old Brand Book frame. Then the frames of Visual Exploration that show numbers: "metrics as evidence", "Compact analytical data presentation", "Performance evidence" and "Evidence Content Sequencing". The pages Typography and UI Kit were not opened.
- **It has no rule for how many decimals a value has, and no frame that sets two measured values side by side.** So it contradicts none of the rows 57 to 71, and draws none of them either: they rest on the runs, and on the yes of the user.
- What it asks of a number goes the way of the rule: "Precise and rigorous. Attentive to details, assumptions, and correctness"; "Use real data, code and measurements to support technical claims"; conviction "without exaggeration"; never "unsupported claims". 27 and 28 for 27.44 and 27.64 is an exaggeration, five times what was measured.
- What pulls the other way: "Luxury Through Restraint", and an Evidence Mode that is quiet, 2 of 7. The rule answers it with the fewest decimals that are true, at most one past those of the runs.
- The references have numbers side by side, as "13972" and "4.37", or "$7.5M", "$1.7M" and "$1M", each with decimals of its own. They are pages of others, kept for how they look, and each is a measure of its own or a number made up, so nothing is read off them.
- The piece was begun on 2026-12-26 without this reading, which `CLAUDE.md` asks for before any work: a fault of the author. It was held back until now, and the reading changes nothing in it.

**Not verified, and it holds nothing back:**

- How the longer numbers fit on a cover: nothing draws one yet.
- **Open, for whoever takes the contract to 1.0.0:** `digits` 4 of runs with five decimals or more is not refused where it writes two values alike. No published result has such runs under typed digits.
- Whether each word of the register is true: a person confirms them, and `says.json` has 72 pieces to read them in. They were read here against the documents of monados, by the author and by the critic.
- What a new entry of monados would say: the copies are those of the default branch at `3436a9ef`.
- Two things of the pages of monados that no piece says, found on 2026-12-29 and written as open points of `.ai-docs/code/results.md`: a run of the disks of a server reads the large file three times; and of a table measured again, with nine runs, monados takes the middle of its three differences, where the contract looks at the nine together. The copied entries have no such table.
- The critic read the piece once, before its findings were fixed. The fixes changed the reader and its tests, and nobody but the author has read them since; the faults planted by script stand for that. The newest measures and this reading of the file came later still, and brought data and texts, no code of the reader.

**Verified:**

- 24 rounds of the general test, of 8,000 random results each, on the reader as it ships: none red.
- The verdicts of the two studies of the disks, 121 of 121, are those that the pages of monados give, with the newest measures too; and each listed piece of theirs has the two medians of the runs, worked out again with no code of Armorer.
- The six copies are byte for byte the last lines of the files of monados on the default branch.
- Each new or changed test was seen red without its change: "The faults, planted by script".
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.

## Way back

`git revert` of this commit: the levels have again the decimals of before, 27 and 28 among them, and the register goes with its test. Before 1.0.0 nothing depends on either.

## Independent critique

- Level: normal, one critic on the whole diff: a two-way door, with no program that calls it.
- Critic: `.claude/agents/critic.md`.
- Count: 11 findings: 11 accepted, 10 of them fixed and C9 left as an open point, 0 rejected, 0 to decide; 0 withdrawn, since nothing was rejected. 0 blocking, 7 important, 4 minor. Cost: 166,000 tokens, 6 minutes.

### Brief

Whole in `2026-12-26-implementation-result-published/critique.md`, "Brief". It said, and the critic repeats, that the user had named this fault: it was the session `manager-sessioni-claude`, by delegation ("Agreed").

### Reply

Whole in the same file, "Reply".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| C1 | Accepted, important, fixed. "Each 140 ms" was said of 139.6, 140 and 140.4. `beside()` has each value that one text writes, in the reader and in the test | seven rows of `sentences.jsonl` and one of `pieces.jsonl`; two false sentences given to the general test; eight planted faults | work: the values were listed from the levels, and not from the texts that write them |
| C2 | Accepted, important, fixed. The page says "for data that shrinks". "To a third" it cannot say: an amount in a phrase is refused (ADR 0152) | the piece in `says.json`; a planted fault; a phrase said twice in one table is red | work: the draft had dropped it for that rule, and nobody asked what a page met alone then says |
| C3 | Accepted, important, fixed. The disk that was measured alone is left out of the four tables, by `aside`, a member of the register that says why. A name that the table does not have is red | the counts; three planted faults | work: the author read the sentences one by one and took them for true against the numbers, and not against the page of the study |
| C4 | Accepted, important, fixed with C3: each of the 562 pieces speaks of monados, or of the two profiles of its network and of its sound. The false sentence of the doc is gone | every piece printed again and read | the same |
| C5 | Accepted, important, fixed. Each table and each measure has a piece listed whole on each medium that writes it, 72 in all, and a test wants it so. What stays free is named in `.ai-docs/code/results/unheld.md` | the seven edits of the critic, planted: all red | held: `.claude/skills/implementa/SKILL.md`, "change or delete alone each value … of the code written": the script did it to the reader, and the register, which is data, was tried by hand on what was listed |
| C6 | Accepted, important, fixed by the words: the ADR, `contract.md`, `README.md`, the changelog and the schema say the one exception. The levels do not go past one decimal more than the runs, which was signed: 10.33 says of a mean what no run measured | read | none |
| C7 | Accepted, important, fixed. Row 3 of the options says "no: 86 pairs stay so", and "Rejected" has it. Counted for each option, the one that looked strictest leaves 68 too | `source/rules.py` | work: a cell of the table was written from the words of the rule, and not counted |
| C8 | Accepted, minor, fixed. The decimals are at most one past those of the runs; that 100.4001 is spelled out beside 100.4000 is named as a cost | read | none |
| C9 | Accepted, minor. An image says "one run each" of a median of 100 packets, under a measure whose name says "median". Not closed: no image prints a `basis`, a signed form, so a register that held it would be read by nobody. An open point of `.ai-docs/code/results.md` | read | none |
| C10 | Accepted, minor, fixed. `limits` gives a measure a condition of its own: "where emptying the cache of a disk takes no time", on every piece of the synced writes | the slide, the sheet and the cover in `says.json` | none |
| C11 | Accepted, minor, fixed, the same way: "with the memory still free" | the two images in `says.json`; a planted fault | none |

The strongest objection, C1, is in ADR 0153, "Critique".

### Rebuttal

None: no finding was rejected.

### To decide

Nothing. Rows 57 to 77 wait for the yes of the user before 1.0.0, with the others of the table.

No proposal for a skill: the lessons are of the work, or of a line that was there.

## Sources

Read on 2026-12-26, and what changed since on 2026-12-29:

- `monados/docs/benchmarks/{audio,boot,disks,disks-server,memory,network}.md` and the last line of each file of `monados/benchmarks/results/`, on the default branch at `78e63f08`, then at `3436a9ef`.
- The Figma file of the brand, on 2026-12-29, only read.
- The design, `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, and its draft.
- ADRs 0103, 0110 to 0119 and 0152; `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`.
- Nothing from the network: no outside rule was used.
