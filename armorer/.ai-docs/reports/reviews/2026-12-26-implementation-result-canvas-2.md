<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the fixes of the words of a canvas, 2026-12-26

- Skill: /implementa
- Commit: one, on the branch `feat/write-the-words-of-a-canvas`, over `docs(armorer): review the slides, the sheets and the covers of a result`.
- Answers: findings 1 to 16 of `.ai-docs/reports/reviews/2026-12-26-result-canvas.md`, which says "ready with fixes".

Words used here: a *canvas* is a slide, a sheet of A4 or the cover of a link. A *phrase* is one of the three of `words`, or the `phrase` of a page. The *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run. The *listed cases* are those of `internal/result/testdata/` and of `results/testdata/refused.jsonl` and `taken.jsonl`.

## Agreed

- Findings 1 to 16, with the five answers of "To decide" of that review, each the one recommended: `manager-sessioni-claude` decided them for the user, by delegation, on 2026-12-26.
- Findings 1 and 2 from the diffs that the review tried, `source/names.diff` and `source/basis.diff` of its folder, with the tests, the schema, `README.md` and the changelog that they did not have.
- The new sentence of the basis joins the table of the words that wait for the user: row 52, below.
- Finding 7 as a listed case, and not one that a random result meets 21 times of 22.
- Level: normal, as it was asked: one critic, on the new lines alone. The code was read twice before, at the full level, and this makes the fixes of the second reading (`.ai-docs/critique.md`, "The level of a run").

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. No phrase names a thing of its result, by its name, its `said` or its `short`, in each kind: "36% less time with make" is refused with "say what was measured without "make", the name of a thing, or give the thing another name: the reading says the names" | `internal/result/words.go`, `checkPhrases()`; `title.go`, `nameIn()` | ten cases of `refused.jsonl`, two of `taken.jsonl` for a thing called "unit" or "word"; the generator types such phrases, and has the rule by itself, `breaks()` of `results/given_test.go` |
| 2 | Done. A slide and a sheet say what a run is made of, as a page does: "Each run is the median of 3 moves." A cover leaves it to its page, and `README.md` says so | `spoken.go`, `each()` | two rows of `canvases.jsonl`; row 9 of the signed ones, in `signed.differs.jsonl` with its reason; the general test asks it of each slide and sheet |
| 3 | Done. A title that compares with a thing before its two words is refused where it is asked for: after "compared with", "compared to", "unlike", "versus" and "vs". "Without" reads on past a comma that "or" or "and" follows. "Before cargo" is left to who reads, and `README.md` names it | `title.go`, `comparedFirst()`, `checkWithout()` | thirteen rows of `pieces.jsonl`, the honest neighbours among them; three cases of `refused.jsonl` |
| 4 | Done. No unit is a number of times: times, x, × and what ends in fold or in "-times". The refusal says what to write in its place | `words.go`, `checkUnit()`; `results/result.schema.json` | cases refused and taken; the generator types such units |
| 5 | Done. "Fail to", "failed to", "stop being" and "stopped being" are in the list too | `words.go`, the schema, ADR 0152 | a case for each form |
| 6 | Done. The refusal says how an honest text is written, by its word: "response time" for "response times", another word for one that only ends in fold, "failed builds" for "builds that fail to end", "without a network" for "no network". So does `README.md` | `words.go`, `reworded()` | a case with the words of each; `TestEachWordThatDeniesHasItsWayOut` |
| 7 | Done, as a listed case. 48, 49.41, 50 and 47, 48.9, 51 say "49 s with both" | `testdata/canvases.jsonl` | the fault of the review, `first == second` true of equal levels alone: red on the listed cases |
| 8 | Done. A phrase has no full stop at its end and no two spaces, in the reader and in the schema | `words.go`; the schema, `unstopped` and `spaced` | eight cases, one of each phrase |
| 9 | Done. A cover says its unit "per second" once: in the label only where the phrase and the values leave it out. `README.md` says that a unit which is a common word needs `{unit}`, and that `whole` leaves it out | `spoken.go`, `coversWith()`, `leavesRate()` | four rows of `canvases.jsonl`, one with the unit in both names, and a result of those found; the general test counts the unit |
| 10 | Done. `README.md` says to read `verb` and `ways` with the two words and the unit | `README.md` | read: words that no test holds |
| 11 | Done. A title of two honest names, "disko with LUKS2" and "disko without LUKS2", is told to use the `said` or the `short` | `title.go`, `checkWithout()` | a case with those words |
| 12 | Done. `Check()` says "it adds" beside "it leaves out", and the closest form is the one with the fewest of both | `canvas.go`, `Check()` | `check_test.go`: a word more and a word less, on each form of the five media, and a word changed for another |
| 13 | Done. The address of the data on a cover belongs to who draws the piece | `.ai-docs/code/internal/result/words.md` | read |
| 14 | Done. The comment of the package names the slide, the sheet and the cover | `contract.go` | read |
| 15 | Done, measured again: with 1,000 conditions the words of one result take 0.6 s of a processor, with 3,000 3.8 s | `words.md` | the program of the review, on such results |
| 16 | Done. A case for each form with two words and more spaces between them, and for a title with "no" that names no thing | `refused.jsonl` | the two faults of the review: red |

Door: two-way. No program calls the reader, and nothing is published. The words and the rules of the contract are one-way from 1.0.0.

**What differs from the tried diffs, and why:**

- The refusal of a name says "or give the thing another name: the reading says the names", where `names.diff` had "the reading says both": of one thing, or of three, "both" is false, and a thing called "A" or "second" needs the other way out.
- "Vs" joins "versus", as its short form.
- Two spaces are refused with the name of an empty text, the nearest that the reader has: "write one space between two words".
- A cover whose phrase holds the unit and whose rows repeat it, "50% more reads per second: / two: 1,500.5 per second", is one of the signed forms, and stays: finding 9 is of the label.
- The names are looked for past `{word}` and `{unit}`, which `names.diff` read too: a finding of the critic.

## The words for the user to confirm

**One table for the whole chain, for the yes before 1.0.0.** It replaces that of `.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas.md`, and holds its rows with the words of now. **These fixes change rows 24, 25 and 50, and add 52 to 56.** "Draft" stands where no signed result had the case, and says what the draft of the design or the signed code wrote.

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

What is not a word of these: a wish for one more decimal of the memory of the kernel, 27.33 and 27.59 MiB written 27 and 28, is of the piece of the published results.

## The faults, planted by script

`source/faults.py` gives the script of the canvases the faults of these fixes too, and `source/faults.txt` is what it said. Each run has a ceiling of 4 GB and of 120 s, two at a time. A fault is tried on the listed cases of the reader first, and on the tests of `results/` only while it is green. To run it again, from `armorer/`: `python3 -I faults.py . <an empty folder> <go> <the commit of the review> planted|lines|checks`.

| What | How many | Result |
| --- | --- | --- |
| The faults planted: the 147 of the piece, each where its line is now, and 65 of these fixes: each finding undone, or made a little too narrow or too wide, with the six that the review planted and ten of the critic's findings | 212 | all red: 164 on the listed cases of the reader, 48 on the tests of `results/` |
| Each value, condition and name of the lines that changed, before the critic | 518 | 191 do not build, 167 are red on the listed cases of the reader, 133 on the tests of `results/`, and 27 are seen by nothing |
| The same, of the lines that the fixes of the critic changed | 113 | 41 do not build, 57 are red, 15 are seen by nothing |
| Each check of the general test that the chain adds or mends, switched off | 41 | 39 red, 2 seen by nothing, the same as before |

- **The script found eight holes, closed since, and those faults were run again: all red.** A title with three comparisons was read to its first, or to its first two; one between brackets passed with a narrower edge; a thing called by a `said` that holds no name was not looked for; the closest form could still be the one of which least is left out; every word had the way out of what is not there; the name of one thing alone could still say the unit of a cover; and the mend of the general test for such a name was seen by no result. Four rows, a result of those found, `TestPieceWithAnotherWordIsReadAgainstItsForm` and `TestEachWordThatDeniesHasItsWayOut` hold them.
- Finding 7 is red on the listed cases now, where the review had it green.
- One check of the general test, that no phrase names a thing, could be switched off with every test green: `FuzzSchemaAndReaderAgree` asks the same of the reader. It is taken out, not mended.
- The 27 and the 15 change no word, or change the words of a refusal: `.ai-docs/code/internal/result/unheld.md` lists them, the letters past ASCII beside "without", "or" and "fold" among them.
- The 2 are the question to `Check()` and "one form twice", as before: `.ai-docs/code/results/unheld.md`.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader yet.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that task red on the default branch.
- The chain ships as two pull requests, in this order: the sentence, the title, the foot and the image, with the tests on random results of each (the branches `feat/write-the-sentence-of-a-result`, `test/read-the-sentences-of-random-results` and `feat/write-the-words-of-a-piece`); then the canvases with these fixes. The first leaves the four titles that deny their two words, and the second closes them, so no page is written from a result between the two.

## Checks

- The fast checks, `cmp AGENTS.md CLAUDE.md`, `git diff --check` and `task --dir .. check`: green.
- The unit tests, `task test:unit`: green, `results/` and `internal/result/` among them.
- The formats and the lints of Go and of Python, by the scripts of `tools/checks/`: no issue.
- What only CI shows: the jobs of "Checks" on the pull request, with other random results than those met here. A red of the general test there is a true find: its start is in the log.

## Verified

- The false texts of the review, printed again by its own program and cases: those of findings 1, 3, 4, 5, 8 and 11 are refused, each with a way out that was tried and is taken; "Before cargo, the image was built faster" is still printed, as it was decided.
- The cases of the critic, the same way: the four that lost what was right are taken again, or refused with a way out that is taken.
- 24 rounds of the general test, of 8,000 random results each, on the code as it ships: none red.
- Each new or changed test was seen red without its change: "The faults, planted by script".
- What was signed: of the 15 canvases that the signed reading and this one both write, one differs more than before, row 9 of `signed.differs.jsonl`, by the sentence of its basis.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.

Not verified:

- How the words look, and which form fits: nothing draws a canvas yet.
- Whether a title or a phrase is true where no list sees it, as "far from", "Before cargo", "Next to cargo" or "less time saved": a person reads each with its numbers in front, and `README.md` says so.
- The brand in Figma: not opened again, since no fix touches what it decides.

## Way back

`git revert` of this commit: the reader takes again the phrases and the titles that the review printed, each false. Before 1.0.0 nothing depends on what is refused; after it a rule less is a minor version, and a rule more a major one.

## Independent critique

- Level: normal, one critic on the new lines alone: they are the fixes of the second reading of this code, whose full critique is in that review and in the report of the piece.
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn, since nothing was rejected. 0 blocking, 4 important, 3 minor. Cost: 152,000 tokens, 4 minutes.

### Brief

Whole in `2026-12-26-implementation-result-canvas-2/critique.md`, "Brief".

### Reply

Whole in the same file, "Reply".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| C1 | Accepted, important, fixed. A thing called "unit" or "word" had no phrase at all: the name was looked for in `{unit}` and `{word}` too. The two places are taken out first, in the reader and in the test, and the refusal says that the thing can have another name, which "second" beside "per second" needs | two cases of `taken.jsonl`; the generator names things so; two faults, each red | held: `.claude/skills/implementa/SKILL.md`, "give each check one input of the size, place and kind it meets in real use": every real phrase holds the two places, and no name was tried against them |
| C2 | Accepted, important, fixed. The name "9 reads per second" was taken for the unit, and the cover left it out: "36% fewer reads: / free: 25, 100 reads per second: 39". The unit is looked for in the phrase and in the values, past the names. The test had the same mistake | a row of `canvases.jsonl` with every form; the generator has the name; five faults of the reader and one of the test, each red | held: the same line of the same skill: the proof of a cover holds names too, and no name with a unit in it was tried |
| C3 | Accepted, important, fixed. "Builds that fail to end" was sent to "without a network". The refusal says "What failed is said before its noun, as "failed builds"", and gives the way out of what is not there only to the words of absence; "hardly" and "almost" get none that would be false of them | four cases of `refused.jsonl`, one of `taken.jsonl`; three faults, each red | work: the way out was written for "no" and "not", and the new forms of finding 5 came into the list without one of their own |
| C4 | Accepted, important, fixed by the words. Of two things called "A" and "B" a phrase with "a" is refused, as a title was already: names are told apart in any case everywhere. The refusal says to give the thing another name, and `README.md` names the article | a case of `refused.jsonl` | work: the case "four things" had to change its names for this rule, from "a" to "aa", and that sign was taken for a detail of the test |
| C5 | Accepted, minor. "Without a network, a cache, or cargo, …" passes. Not closed: a rule that reads on through a list would refuse "Without a network, monados reads, writes, and moves a file faster", which is honest. `README.md`, ADR 0152 and the open point name it beside the thing inside a list | read | none |
| C6 | Accepted, minor, fixed. "Without a network, and with cargo, …" is refused with one more sentence: what else was not there may stand after the two words, with no thing beside it | a case with those words, and that title in `taken.jsonl` | none |
| C7 | Accepted, minor, fixed. "Ten-times" is no unit any more, in the reader and in the schema. "GB × s" stays refused, and the refusal and `README.md` say to write "GB-seconds" | two cases of `refused.jsonl`, one of `taken.jsonl`; a fault, red | none |

The critic's strongest option not chosen, to refuse a name only after "with", "without", "of", "that" or "by": it loses on "time make takes", and the critic finds the whole ban right once C1 and C4 are mended.

### Rebuttal

None: no finding was rejected.

### To decide

Nothing new. The five choices were decided with the review. The words of row 52, and those of the refusals, wait for the yes of the user before 1.0.0, in "The words for the user to confirm".

No proposal for a skill: the lines that the lessons name were there.

## Sources

Read on 2026-12-26:

- The review, `.ai-docs/reports/reviews/2026-12-26-result-canvas.md`, with its `source/names.diff`, `basis.diff`, `cases.py`, `try.go.txt` and `faults.py.txt`; the report of the piece, `2026-12-26-implementation-result-canvas.md`, with its `source/faults.py`.
- `CLAUDE.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.ai-docs/principles.md`, the checklist; ADRs 0114, 0118 and 0152; the docs of each path changed.
- No option of a dependency joins: nothing was read for one.
