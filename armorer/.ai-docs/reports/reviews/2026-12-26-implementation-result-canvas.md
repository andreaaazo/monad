<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the words of a canvas, 2026-12-26

- Skill: /implementa
- Commits: three, to be read in order, on the branch `feat/write-the-words-of-a-canvas`, over `fix(armorer): mend the title, the foot and the image of a result`: the closed list, a page with no foot, the slides and the covers. They ship as one pull request.
- Answers: none. It implements piece 9 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`.

Words used here: a *canvas* is a slide, a sheet of A4 or the cover of a link. A *form* is one way to write a piece: each piece has several, the fullest first, and who draws it takes the first that fits. The *signed code* is the reading that the user signed, `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/result.mjs`. The *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run. The *listed cases* are those of `internal/result/testdata/`; *those found* are the whole results of `results/testdata/found.jsonl`.

## Agreed

- Piece 9 of the design, "the canvases", whose draft is `source/9-canvases.diff` there, with its rows 12 to 15 of "What differs".
- Two conditions to finish it, from the open points of the piece before: the words that deny or multiply in a title are closed before a program writes one, trying first the simple way; and no page without a foot goes out without saying what its numbers are.
- Its line in "The lines of each piece" of `.ai-docs/code/results.md`.
- The new words join one table for the whole chain, below.
- Level: full, since the words of the contract are a one-way door from 1.0.0 (`.ai-docs/critique.md`, "The level of a run"), and as it was asked.
- `manager-sessioni-claude` answers for the user by delegation. Its answers of 2026-12-26, three before the code was written and four after the critique, are in "To decide".

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. `Pieces()` gives every form of a slide, a sheet and a cover; what cannot be one is refused by name, and sent to a page | `internal/result/spoken.go`, `canvas.go` | 58 rows of `testdata/canvases.jsonl`; the 45 results of the signed code, `TestCanvasesSayWhatWasSigned`; `results/slide_test.go`, which works out each word from the data |
| 2 | Done. `Check()` refuses a piece that is not one of the forms of its result, to the letter, and names the words that are gone | `canvas.go` | `check_test.go`: each word of each form of the five media taken away, each letter changed or taken away, each part whole, and the rows cut elsewhere; the closest form is the one that a refusal names |
| 3 | Done, condition 1. A title that holds takes no word of a closed list that denies, multiplies or gives an amount, and no "without" of a thing of the result, or that runs on to the two words. The four titles that passed are cases of `refused.jsonl` | `results/result.schema.json`, `internal/result/words.go`, `title.go`, `README.md`; ADR 0152 | 40 cases refused, 7 taken; the general test has a list of its own |
| 4 | Done. Each phrase of `words` starts with `{word}` and a space, `{unit}` stands between two spaces, and no phrase takes a word of that list, that of a page included | the same | 16 cases refused, 2 taken |
| 5 | Done, condition 2. Where nothing is judged, `SentenceAlone()` says what the numbers are | `internal/result/page.go`, `made()` | 21 rows of `sentences.jsonl`; the general test asks it of each page with no foot |
| 6 | Done. A list of numbers of runs is never read against names in another order: on a slide and in the foot of three each has its name; under two things the sentence says them, and the foot is silent | `spoken.go`, `foot.go`, `page.go` | one check for every piece, `ofNamed()` of `results/page_test.go` |
| 7 | Done. The rest of the line of piece 9: `Piece.Zero` is filled on a page and a canvas, `given` reads all of `Words`, `seen()` has the new names, ADRs 0114, 0115 and 0116 name their test | `results/given_test.go`, `truth_test.go`; the ADRs | a name that no random result reaches fails the general test |

Door: two-way today, since no program calls the reader and nothing is published. The words of the contract, the closed list among them, are one-way from 1.0.0.

**What differs from the draft of the design:**

- `Check()` compares a piece whole with each form, where the draft looked for each part in the text: a word more passed there.
- The number of runs has the name of its thing, where the draft gave two bare numbers.
- `TestCanvasesSayWhatWasSigned` compares slides and covers alone: the titles, the feet and the images were compared with the signed ones in their own piece.
- The list of false pieces of the draft is not here: the test that takes away each word, and the equality of point 2, refuse each of them.

## The words for the user to confirm

**One table for the whole chain, for the yes before 1.0.0.** It replaces those of `.ai-docs/reports/reviews/2026-12-25-result-sentence.md` and of `.ai-docs/reports/reviews/2026-12-26-implementation-result-piece-2.md`, and holds their rows with the words of now. "Draft" stands where no signed result had the case, and says what the draft of the design or the signed code wrote.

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

**New in this piece,** where nothing is judged. The first three close the condition of the manager, "no page without a foot goes out without saying what its numbers are":

| # | Before | New | Why |
| --- | --- | --- | --- |
| 20 | no foot, a result missing: "38 s with NixOS default. No result with monados: it crashed." | "38 s with NixOS default. **Median of 3 runs.** No result with monados: it crashed." With more things: "Medians of 2 runs each.", "Medians of one run and of 2.", "One run each." | nobody said what 38 is |
| 21 | no foot, one run of one thing: "25 s with monados, 38 with NixOS default. Only one run of monados, so nothing is claimed." | "… **Medians of one run and of 3.** Only one run of monados, so nothing is claimed." Over a foot too where the things are two | the same; and over a foot the numbers would stand in the other order (row 28) |
| 22 | no foot, one run of each, and a `basis`: "2 ms with two, 1 with one. Each run is the median of 100 packets." | "… **One run of each, so nothing is claimed.** Each run is …" | nothing said that they are one run each. Over a foot, which says it, the words are the signed ones |

### The title

| # | Signed | New | Why |
| --- | --- | --- | --- |
| 23 | "After a silence, the card of `fast` answers at once", of a result where `saving` leads | refused: "name saving before the two words, and only NixOS default after them" | the title gave to one setting the difference of the other |
| 24 | **New in this piece.** "monados is not [slower\|faster]", "monados is ten times [slower\|faster]", "monados takes hardly [more\|less] time than NixOS default", "monados takes a third [more\|less] time" | refused, by a closed list: no, not, never, nor, none, neither, nobody, nothing, nowhere, cannot, hardly, barely, scarcely, rarely, seldom, almost, nearly, times, thrice, "fails to", "stops being", "instead of", "rather than", half; percent, per cent, percentage, pct; a third, a quarter, a fifth, a tenth, and their plurals; "order of magnitude"; and a word that ends in n't or in fold, or, past a hyphen, in times or in a part, as "two-thirds" | the data writes the two words, and the rest of the title said the contrary, or an amount that nobody measured (ADR 0152) |
| 25 | **New in this piece.** "Without monados a file is read [slower\|faster]" | refused: "say it by its name of the thing that the difference is of". "Without AES in the processor, monados reads a large file [faster\|slower]", which is signed, passes | what is done without one is done by the other |
| 51 | **New in this piece.** "With no network, monados is [slower\|faster]"; "disko without LUKS2 takes [more\|less] time", of a thing with that name | refused: "What was not there is said with without, as "Without a network, "", and "name the thing by its said or its short, with no such word in it" | the list cannot tell an honest "no" from one that denies; the refusal says what to write |

### The foot of a page, and an image

| # | Signed | New | Why |
| --- | --- | --- | --- |
| 26 | "0 µs, less is better", where the other thing has no result | "0 µs, less is better, one run" | nothing else on the page said how many |
| 27 | "0 s, lowest first. Each step is from fast", of three things whose runs differ | **Changed in this piece:** "0 s, means of 12 runs with fast, 4 with slow and 12 with saving, lowest first. Each step is from fast" | the sentence says the runs of two alone, in the other order. The piece before had "of 12 runs, of 4 and of 12" |
| 28 | "0 ms, less is better, lowest first", of one run of one thing and three of the other | **Changed in this piece: the signed words again.** The sentence above says "Medians of one run and of 3" | the piece before had "medians of 3 runs and of one" in the foot, in the order of the rows, under a sentence that names the two the other way round |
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

### A slide, a sheet and a cover, all new in this piece

Of the 45 results that the signed reading was tried with, it refuses 30, which are not two things with runs enough, and so does this code. The other 15 have a slide and a cover each:

| | The same | Other words | Refused |
| --- | --- | --- | --- |
| slides | 4 | 8: rows 39 and 41 | 3: row 42 |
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
| 50 | **New in this piece.** "{word} time is not needed", "{word} time, by ten times", and "not in the time to set a clock" of a page | refused, by the list of row 24 | a slide said "34% less, time is not needed", and a page the like: the word of the data was denied from after it |
| 49 | "13 s, not 12", of a rise of 12%; "51.3 ms, not 46.7", of a claim of 10%; "100 ms with both", of 100.15 and 100.10. None of the published results | "13.3 s, not 11.9", "51.33 ms, not 46.67", "100.15 ms, not 100.10", on every piece | who subtracts the two written values must find the difference that was measured: 13 and 12 are 8% apart. It came with the piece on the sentence, and stands here since that table left it out |

What is not a word of these: a wish for one more decimal of the memory of the kernel, 27.33 and 27.59 MiB written 27 and 28, is of the piece of the published results.

## Mutation trial

One agent that had not written the change, on a scratch copy, on 2026-12-26: seven faults, three of which every test let pass. Each survivor was planted again after its test was written, and is red.

| # | Fault | First | Now |
| --- | --- | --- | --- |
| M1 | "fewer" chosen after the sign, so a count that rises is "86,776 fewer fragments" | seen | |
| M2 | a level of none looked for as the text "0", so "0.0" gets a second zero beside it | seen | |
| M3 | the `when` put into the conditions of the result itself: with three conditions, what is written next says one of them twice and loses another | **survived**, 3 runs of 3 | a listed case with three conditions and a `when`, in every form; the random results have three conditions too. Red in all the tests |
| M4 | the order of the runs looked for in the first and in the last alone, so 10, 12, 10 lose "lowest first" | seen by random results alone | a listed case |
| M5 | the test takes a slide that says nowhere which way is better | **survived**, 4 of 5 | a false text in `false_test.go`: red |
| M6 | the test takes a word that rises for a value that falls | seen | |
| M7 | the test takes "11 ms, not 10. They are less than 10% apart." | **survived**, 3 of 3 | a false text: red |

What the same agent found with the code as it was, and what became of it:

| Found | Verdict |
| --- | --- |
| The general test went red on right code in 2 runs of 22: no random result had two equal levels on a canvas, or one point | fixed: the generator gives both more often, and things with different numbers of runs |
| "monados is ten-times faster" passes: the hyphen joins the word to the one before | fixed: a word that ends in -times is refused, as one that ends in fold |
| "isn´t" and "isnʼt" pass, with two other apostrophes | fixed |
| "no-longer", "not-so" pass; so does "faster in every run", of runs that mix | written in `README.md` and among the risks of ADR 0152. A word before a hyphen has to pass, for "no-cache"; and "all" and "most" pass in a title since the piece on the words |
| A cover gave one form twice, where the two phrases of a study are the same | fixed, with a listed case; the general test had promised to look for it, and did not |
| `words.md` said that a slide tells what the percent is a part of where the difference is in the unit: it does not | the doc is fixed: the signed slide says "The rule asks 10%." |
| "6 ms, not 0. The rule asks 10% of 0 ms." is true, and any rise meets it | kept: these are the words of a page from none (row 14) |

**And one found by the more varied results that this asked for:** the foot of three things that are all missing stopped the reader, with an index out of its list. It came with this piece, and no test had such a result. Fixed; two listed cases hold it, with the result itself in `testdata/found.jsonl`, and the generator now loses every result of a study at once now and then.


### The faults, seeded by script

`source/faults.py` plants them, each alone in a copy, and `source/faults.txt` is what it said. Each run has a ceiling of 4 GB and of 120 s. To run it again: `python3 -B faults.py <armorer> <an empty folder> <go> <the commit before the piece> lines|planted|checks`.

| What | How many | Result |
| --- | --- | --- |
| The faults planted: those of the pieces before, which stand in its new places where a line moved, those of this piece, of the trial and of critic B | 147 | all red: 129 on the random results or on the cases of the contract, 118 of them on the random results alone; the other 18 in the listed cases |
| Each value, condition and name of the lines that changed | 1,316 | 476 do not build, 627 are red in the listed cases, 176 in the tests of `results/`, and 37 are seen by nothing |
| Each check of the general test that this piece adds or mends, switched off | 35 | 33 red, 2 seen by nothing |

- The 37 change no word: errors that cannot happen, since `Judge()` took the result; the room of a list; one of two equal values; a list read to its first two that never has more; a wider class of letters; an empty `default` that the linter asks for; and the words of a refusal. They are listed in `.ai-docs/code/internal/result/unheld.md`.
- The 2 are the question to `Check()` and "one form twice", which only a fault of the reader can make red: `check_test.go` and a listed case hold them. They are in `.ai-docs/code/results/unheld.md`.
- The last round left 10 lines more, all of the closed list and of `renamed()`: nine cases of `refused.jsonl` hold them now, and those lines were run again, as were the last five faults planted.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader yet.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that task red on the default branch.
- It ships as a pull request of its own, after the three of the chain, realigned on what they leave. Its text says, beside what the piece writes: "The signed covers had no colon between a name and its value."; "The zero of a cover stays where a level is written as zero, a cover with nothing that says how it was measured is refused, and two shares are points apart."; "The numbers of runs have the names of their things."; and that a title with a word that denies or multiplies its two is refused, with the list; and so is a phrase with one.

## Checks

- The fast checks, `cmp AGENTS.md CLAUDE.md`, `git diff --check` and `task --dir .. check`: green.
- The unit tests, `task test:unit`: green, `results/` and `internal/result/` among them. Of the three commits, the first two were tested alone too: both packages green.
- The formats and the lints of Go and of Python, by the scripts of `tools/checks/`: no issue.
- What only CI shows: the jobs of "Checks" on the pull request, with other random results than those met here. A red of the general test there is a true find: its start is in the log.

## Verified

- The words against the signed ones, with the signed code itself: the 45 results that it was tried with, and 20,000 random ones, of which both read 1,017 slides and 1,009 covers. Each difference has its cause in "The words for the user to confirm", or in the decimals of the levels, which an earlier piece chose.
- 54 rounds of the general test, 432,000 random results, after the fixes of the trial: none red. 20 of them on the code as it ships, after the list grew.
- The two ways of condition 1, on the 82 honest titles that the signed results, the examples and the cases hold, and on 22 false ones: `source/two_ways.py`, with what it said in `two_ways.txt`. It counts too the honest titles that a title put together by the data could not say: 38, or 29.
- Each new or changed test was seen red without its change: "The faults, seeded by script".
- The brand, on 2026-12-26, through the Figma MCP and read only: Brand Foundations, with Visual Alignment `596:3077`, and Color Specification `579:1150`. Nothing there touches the words. The page Typography, the type specimens and the old frame were not opened.

Not verified:

- How the words look, and which form fits: nothing draws a canvas yet. The design measured a cover and a slide on the signed drawings, whose covers had no colon: who draws one measures its lines again.
- Whether a title is true where no list sees it, as "far from", "by a factor of ten" or "much", or a phrase, as "less time saved": a person reads each with its numbers in front, and `README.md` says so.
- A noun of the runs that starts with a vowel, "Each line is a attempt": no study has one, and it stands in "Open points" of `.ai-docs/code/results.md`.

## Way back

`git revert` of the commit of the pull request: the reader goes back to the title, the foot and the image, and the four false titles pass again. Before it ships the three commits go back one at a time, the last one first. After 1.0.0 the closed list of ADR 0152 can lose a word with a minor version, and gain one with a major one alone.

## Independent critique

- Level: full, since the words of the contract are a one-way door from 1.0.0.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist.
- Count A: 6 findings: 5 accepted, one of them in part, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 194,000 tokens, 5 minutes.
- Count B: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 198,000 tokens, 12 minutes.
- Count M, the mutation trial: 7 faults, 3 survivors, all closed: "Mutation trial". Cost: 233,000 tokens, 8 minutes.

### Brief

Whole in `2026-12-26-implementation-result-canvas/critique.md`, "Brief A", "Brief B" and "Brief M".

### Reply

Whole in the same file, "Reply A", "Reply B" and "Reply M".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, by the answer 4 of "To decide": the words of a share and of a part in words are refused in a title. "By a factor of ten", "anything but", "Except with" and "Without it" are left to a person, and `source/two_ways.txt` counts them among those that pass | each printed false before; 3 rows of `refused.jsonl`, "a title of a part in words" the first, and each word of the list tried in each text by `TestEachTextRefusesTheWordsThatTheDataSays`; no honest title of the 82 is lost | `held:` `.claude/skills/implementa/SKILL.md`, "Replace each with a near one too, narrower and wider": the list was tried with the four titles that were known |
| A2 | Accepted, by the answer 5: the list holds for the three phrases of `words` and for the phrase of a page, and `README.md` says to read each phrase with both its words, for "less time saved" | 3 rows of `refused.jsonl`; the general test types such phrases; none of the 99 phrases of the cases is lost | `held:` the same line of the same skill: the hole stood on the other side of the place that was closed |
| A3 | Accepted in part, by the answer 6: these titles stay refused, and now the refusal, `README.md` and ADR 0152 say so, with what to write | "Without a network, monados reads…" is a row of `taken.jsonl`, and so is a thing named "disko without LUKS2", by its short name | `held:` ADR 0152, driver 2, "An honest title passes": it said "all pass" of the titles that were tried |
| A4 | Rejected as a fault, and its reason written: the limit of 1,000 lines was lifted for Armorer before the code, "se supera le 1000 righe dividi pure: il limite non vale per Armorer, ma chi rivede deve leggerlo tutto", and again after it, answer 7 | the two answers of the session, below | |
| A5 | Accepted: the script has 8 false titles that no list sees beside the 14 that it does, and the ADR says that the 8 pass | `source/two_ways.txt` | |
| A6 | Accepted: `words.md` says "far from" | the doc | |
| B1 | Accepted: `Check()` is tried with each letter of a form changed and taken away, and with its rows cut elsewhere | `TestPieceWithOneLetterChangedIsRefused`; the critic's faults D1, D3, C8, C9, C10, C15 and C16 are planted by `source/faults.py`, and red. The one on the commas passed until the test had a claim with one | `held:` `.claude/skills/implementa/SKILL.md`, "Replace each with a near one too": a word less was tried, and never another word. A test holds it now |
| B2 | Accepted: the result stands in `testdata/canvases.jsonl`, in every form | "points that the two values give a hair less of, in every form"; the fault S11 is planted, and red | `held:` the same skill, "stand on both sides of each limit": the limit was tried on one unit. A listed case holds it now |
| B3 | Accepted: seven apostrophes, in the reader and in the schema, and the ADR says how many | 4 rows more of `refused.jsonl` | |
| B4 | Accepted: each denial of two words is tried with a space that does not break too | the faults W4 and W8 are planted, and red | |
| B5 | Accepted: the test of the signed words holds the refusal of each of the 30, by name, and the doc says why each is refused | `refusedFor()` of `signed_test.go` | |

What the critics found with no number: the runner-up of both, a title that the data puts together, is an open point to decide before 1.0.0, below; and the general test asks for no heading of a sheet, no cut of a row and no form that is missing, which the listed cases hold, as `.ai-docs/code/results/unheld.md` says.

### Rebuttal

To critic A, on A4, with what became of the rest: whole in `critique.md`, "Rebuttal, to critic A" and "Reply to the rebuttal". A4 is withdrawn: "the session that set the limit lifted it for Armorer before the code, and chose one pull request today". It asked for this report and for the three commits, which are here.

### To decide

Asked of `manager-sessioni-claude`, which decides for the user by delegation, on 2026-12-26. Before the code:

1. **How the words that deny or multiply are closed.** Asked with the simple way, tried first: it loses all the honest titles. Decided: a closed list in `holds`. The refusal names the word and says how to write the title again; the list takes "double" and "triple", which were refused already as words that compare, "fails to", "stops being", "instead of" and "rather than"; and `README.md` says that it is English and closed, so who writes a title reads it again with its numbers in front.
2. **What the three phrases of `words` may be.** Decided: the smaller contract, each starts with `{word}` and a space, and `{unit}` stands alone. A test proves "{word}{unit}" and the word in the middle of the sentence, both refused.
3. **What two numbers of runs that differ say.** Decided: they have the names of their things: "due numeri nell'ordine contrario alla frase sono un errore anche se firmati". The same fault is looked for in every other form of the piece, by one check.

After the critique:

4. **Whether the list takes the amounts in words.** Asked with three ways: the list now; a line in `README.md` alone; the thing in a field of its own and a title that the data puts together. Decided: the list now; and the third way is an open point, to be decided **before** 1.0.0, with an argument ready for `/progetta` and the number of honest titles that it could not say: "l'elenco cresce a ogni critica, e un elenco non finisce mai". It stands in "Open points" of `.ai-docs/code/results.md`.
5. **Whether the same list holds for the phrases.** Decided: yes, for the three of `words` and for that of a page.
6. **What becomes of an honest title with "no".** Decided: it stays refused, and the refusal and `README.md` say what to write.
7. **One pull request or three.** Decided: one, with three commits that can be read in order.

The new words wait for the yes of the user before 1.0.0, with those of the whole chain: "The words for the user to confirm".

No proposal for a skill: the lines that the lessons name were there. The line that the review of the piece proposed for the checklist waits for the yes of the user.

## Sources

Read on 2026-12-26:

- The design, `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, with its draft `source/9-canvases.diff`; the signed reading, `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/`; the reports of the pieces before, with their `source/faults.py`.
- `CLAUDE.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.ai-docs/principles.md`, the checklist; ADRs 0103, 0110, 0111, 0112, 0114, 0115, 0116, 0118 and 0119; the docs of each path changed.
- Personal Brand → Main, through the Figma MCP: the frames named under "Verified".
- No option of a dependency joins: nothing was read for one.
