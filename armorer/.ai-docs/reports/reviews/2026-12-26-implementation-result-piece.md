<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the title, the foot and the image of a result, 2026-12-26

- Skill: /implementa
- Commit: `feat(armorer): write the title, the foot and the image of a result`, one commit on the branch `feat/write-the-words-of-a-piece`, over `test(armorer): hold the decimals and the parts of a random sentence`, which is not on main yet. It was first written over the commit of the random results, `aa93e6d9`, and brought over the fixes of their review on 2026-12-26: "After the fixes of the random sentences", below.
- Answers: piece 8 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, and the row "8" of `.ai-docs/code/results.md`.

Words used here: the *lead* is the difference that a result is told by, the first of the strongest kind it has. A *miss* is a difference that is less than the rule of the study asks. The *signed* texts are those of the signed drawings, written by `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/result.mjs`. The *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run.

## Agreed

- Piece 8: what a page writes over and under its drawing, `Title()` and `Foot()`, and all the words of the image of a README, `Pieces()`.
- First of all, a unit never changes its letters, not even where a sentence starts with it, with a case among the results that each run reads.
- Level: full, asked by the user in the arguments: it decides what a page and an image will claim.
- `manager-sessioni-claude` answers for the user by delegation. Decided there:
  1. A unit keeps its letters: the sentence starts with the small one, or with another word where the form allows it (2026-12-25).
  2. Where a thing has no result, the foot says how many runs the others have, "2 runs" (2026-12-26).
  3. The result that turned pull request #381 red enters `found.jsonl` here, and not in #373 (2026-12-26).
  4. The foot says how many runs each thing has where one run is too few to judge, "medians of 3 runs and of one" (2026-12-26).
  5. "Answers at once" of five seconds is false, and is refused before 1.0.0, in a piece of its own after piece 10 (2026-12-26).
  6. One pull request and one commit, though the piece is over 1,000 lines: that limit is of monados, and Armorer has none (2026-12-26).
- The piece has 1,275 lines added and 99 removed outside `.ai-docs/`, without the listed cases.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. A first word that is a unit keeps its letters, the unit of the result or the sign of a time | `internal/result/page.go`, `opens()`; `words.go`, `signs` | ten rows of `testdata/pieces.jsonl` on a phrase and one on a condition; five results of `results/testdata/found.jsonl`, red with the capital put back |
| 1b | Done, found by the review of the random sentences, on their branch in `5aae6684` (its finding 12), and given to this piece. A space that does not break ends the first word: "In NixOS", and not "in NixOS" | the same | a row and a result of `found.jsonl`, red with the plain space alone |
| 2 | Done. The title for how the result ends, or the measure | `internal/result/title.go` | rows "a title, …" and "no title …" |
| 3 | Done. A title that names a thing the difference is not of is refused, with what to write | the same, `misplaced()`, `namedIn()` | rows "a title that …", one for each place of a name; the names of a title looked for from the shortest, which the critic of the design left open, is a planted fault and is seen |
| 4 | Done. The foot of things, of an outcome and of pairs, and how many runs there are where nothing is judged, for want of a result or of runs | `internal/result/foot.go` | rows "a foot …" |
| 5 | Done. The words of an image and of a page | `internal/result/canvas.go` | rows "an image …" and "a page …" |
| 6 | Done. A trend is refused by name by the title, the foot and the image | the three files | the row "a title of a trend" |
| 7 | Done. The general test reads the title, the foot, the image and the page of each random result, works each out from the data alone, and fails where none is reached | `results/title_test.go`, `canvas_test.go`, `given_test.go`, `truth_test.go` | each of the 41 planted faults meets it alone, below |
| 8 | Done. The random results write titles that name each thing by each of its names, in and out of place, with words that go with the unit; a second thing that mixes, so that the third leads; a phrase and a condition that start with a unit | `results/random_test.go` | the same faults, some missed before |
| 9 | Done. The rule of a title in `README.md`: the first thing stands after the two words only where the other stands before them, and a title that breaks it is refused | `README.md` | the rows of point 3; its words are read |
| 10 | Done. The result of #381 | `results/testdata/found.jsonl` | red on main `4b430a71`, green here and on the head of #373 |
| 11 | Done. The docs of the two folders, the `Details:` of ADRs 0114, 0115 and 0118, the overview, the words for the user in `.ai-docs/topics/design/data.md`, `CLAUDE.md` and `AGENTS.md` | `.ai-docs/` | read |

Doors: two-way. No program calls the reader, and nothing is published. The rule of the title in `README.md` is part of the contract, one-way from 1.0.0.

**What waits for the next piece:** `Piece.Zero`, the texts beside a line of zero, which no image and no page has. The draft had it empty here. Piece 9 brings it with the canvases that fill it.

**Where a piece of this work leans on the rules of the space and of the shape, which are under review:** in one place, and not in the code. The design measured the lines of an image at 297 of the 304 px that it has, with Inter at the size of the image. If its width, its padding or the size of its text change, who draws it measures the lines again. No token is read here.

## The result of pull request #381

The general test on main found a share with a decimal where two decimals of the levels give it whole: "−12.5%" from 1,012.503 to 885.940, where 1,012.50 and 885.94 are "−12%". The measured one is 12.499969%, so the text is not false: it breaks the rule of the project that a share is whole where the levels give it. The code was wrong, and the test right.

| Commit | The result |
| --- | --- |
| main, `4b430a71` | red, with the start of that run too |
| the head of #373, `532bf767` | green |
| the sentence, `c236309c`, and its random results, `aa93e6d9` | green |

In 75 rounds each, main was red in 2 and #373 in none. #373 cures it: the levels go back to fewer decimals (`goBack()`).

## The words for the user to confirm

Each signed result was read again by the code of now, with the same data: 60 of them, the 26 states of the drawings and those of their edges. One is refused before any word, for a "speed" in a measure of shares, which the contract closed in piece 3. Of the other 59:

| | The same | Other words | Refused |
| --- | --- | --- | --- |
| titles | 53 | none | 6: five of trends, and one of another thing |
| feet | 50 | 3 | 6: five of trends, and one of a yes and a no |
| claims of an image | 44 | 7 | 8: they are no things |
| feet of an image | 47 | 4 | 8: the same |

| # | Signed | New | Why | Where |
| --- | --- | --- | --- | --- |
| 1 | "After a silence, the card of `fast` answers at once", of a result where `saving` leads | refused: "name saving before the two words, and only NixOS default after them" | the title gave to one setting the difference of the other | a state of the edges |
| 2 | "Wait for the card after a silence, median: −63.8 ms" | "… −63.8 ms with `fast`" | of three things nobody could tell whose it is | 3 images |
| 3 | "4 KiB random writes: +9.9%" | "… not clear, +9.9%" | alone, an image said as a result what does not hold | 4 images |
| 4 | "+4.9 s", of the clock | "+4.93 s" | who subtracts the two rows finds it, 5.23 less 0.30 | the clock |
| 5 | "0 ms, less is better, lowest first", under an image | "0 ms, less is better, medians of 5 runs and of 3, lowest first" | an image has no sentence that says how many | 2 images |
| 6 | "0 µs, less is better", where the other thing has no result | "0 µs, less is better, one run" | nothing else on the page said how many | 2 feet, 2 images |
| 7 | "0 ms, less is better, lowest first", of a page with one run of one thing and three of the other | "0 ms, less is better, medians of one run and of 3, lowest first" | the sentence says "only one run" of the one, and nothing said how many the other has. The words are those of an image | 1 foot |

What no signed result has, found by reading 20,000 random ones with both. Of the 8,362 that both read, each difference has a cause in this table, in the one above, or in the pieces before, which chose the decimals of a claim and "1 point":

| # | Signed code | New | Why |
| --- | --- | --- | --- |
| 8 | "+2.5 to +2.5 packets, 2 pairs" | "each +2.5 packets, 2 pairs" | a span of one value is that value, as in the sentence |
| 9 | "+1.3 to +1.3 MiB/s, one pair" | "+1.3 MiB/s, one pair" | the same, of one |
| 10 | "+30.4 to +41.4%, 3 pairs" | "+30.4 to +41.4 points, 3 pairs" | the difference of two shares is in points (ADR 0111) |
| 11 | "Ms of the kernel clock" | "ms of the kernel clock" | a unit keeps its letters |
| 12 | "0 to 0 s, 3 pairs … lowest first" | "−0.01 to 0.00 s, 3 pairs … lowest first" | the two ends have the decimals of the sentence above |
| 13 | "0 hours, lowest first", of runs that differ, with a result missing | "0 hours, medians of 3 runs and of 2" | the row 6, where "2 runs" cannot say it. The words are those of an image |

**The voice.** Strategic Foundations `596:198` and the colour cards `579:1150` of Personal Brand → Main were read before the work, on 2026-12-25: evidence before decoration, no praise and no superlative. The type specimens and the old frame were not opened. Neither were the alternatives of the space and the shape, nor their seven cases.

## Mutation trial

A subagent in its own copy, told what the script already does. **It made six faults, and four survived; a fifth was seen in one run of eight. All six are red now,** each planted again by `source/faults.py`. Its brief and its reply are whole in `2026-12-26-implementation-result-piece/critique.md`.

| # | Fault | What sees it now |
| --- | --- | --- |
| T1, survived | a thing that is typed is not known by what is said of it, so a title gives it the difference of another | the row "a title that names a typed thing as nothing says it, and another leads", and a result of `found.jsonl` |
| T2, survived | the way out of a refusal names the second thing where the third leads | "a title that names the second thing, and the third leads"; the general test reads the way out |
| T3, survived | a title may speak of a thing with no result | "a title that names a thing with no result"; the random results have one |
| T4, survived | "than" is seen before a plain space alone | "a title that opens with than, and a space that does not break"; the random results write it |
| T5, by chance | a name of a title with another space is not found | "a title that names the first thing with another space"; the random results write it |
| T6 | pairs written alike have a span | "a foot of pairs that differ by as much as they are written" |

It then read ten results of the code with no fault, and named five:

| # | Remark | Verdict |
| --- | --- | --- |
| 1 | "μm of wear", with the other sign of micro than the unit, opens as "Μm", a million metres | Accepted, important, fixed: the two signs are one, `oneMicro()`; a row and a result of `found.jsonl` |
| 2 | With one run against three, nothing on the page says how many runs the other has | Accepted, important, fixed after the answer of `manager-sessioni-claude`: row 7 of the words |
| 3 | "Answers at once" from 10 to 5 seconds | Accepted, important, an open point of `.ai-docs/code/results.md`, with its piece: it changes the contract |
| 4 | "NixOS-based images take less time" where the other thing does | Accepted, minor, kept: a hyphen joins a word everywhere in the contract. A row holds the title as it is, and the doc says it |
| 5 | With inches written "in", a phrase that starts with the word "in" keeps its small letter | Accepted, minor, kept: named in "Open points" |

### The faults, seeded by script

`source/faults.py` is the script of the sentence on the lines that this piece adds or changes, with 41 planted by hand: each rule of the piece as it was, a little too wide or too narrow, and T1 to T6. What the listed cases do not see meets every test of `results/`, on the 8,000 results of one start. Each run has a ceiling of 4 GB and of 120 s, two at a time. To run it again: `python3 -B -I faults.py <armorer> <an empty folder> <go> <the commit before the piece>`. `source/faults.txt` is what it said.

| What | How many |
| --- | --- |
| Faults | 879 |
| Do not build | 322 |
| Seen by the listed cases, five of them by four rows added after the round | 480 |
| Seen by the tests of `results/` | 47 |
| Seen by nothing | 30 |
| Of the 41 planted, seen by the general test alone, with no listed case beside it | 41 |

The 30, read one by one, give no other word to a page or an image:

- five set aside more or less room for a list, and two join one empty text more;
- three stop at the first item or at the second of a list that has no more, since a result has three things at most;
- five read one of two values that are equal there;
- three are a branch that is empty, or one that no kind of a result gets to;
- seven are words of a refusal, or which part of a title it shows, which the doc names among what no test holds;
- two write another mask over a name already found in a title, and one another letter in place of `{word}`: neither is shown;
- two are the names of the two media, "image" and "page", which nothing reads yet.

**The faults and the trial mended the tests as well as the code.** The rounds before found what the listed cases and the random results did not reach, and each has its row or its choice in the generator now: a title that rises where the first difference falls, a miss that was a mix by mistake, the third thing that leads, a name that another starts with, a word that starts as a unit does. After the review of the random sentences, the numbers of the rows and of the pairs are held to as many decimals too, and the test fails when no random result reaches one of the parts of a foot or of an image.

### After the fixes of the random sentences

The fixes change the generator and the reader that this piece adds to, so the two were joined, and what only `results/` sees was tried again.

- The generator writes what both add: thirds and pairs up to twelve, and a phrase that starts as a unit does. `seen()` holds the names of both.
- **The numbers of an image and of a foot are held by the check of a sentence,** `level()` and `decimals()`, in place of `inDecimals()`, a second one of this piece. That one had the fault that the trial of the fixes found in the first: it called a true image false where the runs of the thing that leads mix and a third misses by a share.
- The code of the reader is the same, letter for letter, and so are the listed cases of this piece: what they see is seen as before.
- The 41 planted, on the general test alone, with the start 1: all red, and the code as it is green. The others that no listed case sees, on every test of `results/`: each that was seen is seen, and none that was not seen changed.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that task red on the default branch.
- **The text of the pull request:** "Write the title and the foot of a page, and the words of the image of a README, from a result.

  A title is refused where it names a thing that the difference is not of: with three settings, the page cannot give to one what another did. An image says "not clear" before a difference that does not hold, and how many runs stand behind each value.

  A unit keeps its letters where a sentence starts with it: "ms spent waiting", and not "Ms".

  The general test reads all of these from 8,000 random results at each run.

  What waits for the next one: the texts beside the line of zero of a slide and of a cover."

## Checks

- The fast checks and the unit tests of the whole module: green on 2026-12-26, the first again on the tree of the commit. `internal/result` takes 0.3 s and `results`, with the general test, 4.8 s.
- What only CI shows: the jobs of "Checks" on the pull request, with other random results than those met here. A red of the general test there is a true find: its start is in the log.

## Verified

- A thousand rounds of the general test, of 8,000 random results each, with other results in each round, and a thousand more after the fixes of the random sentences: no red. Each of the forms and of the parts it counts was met in each.
- The words against the signed ones, with the signed code itself: the 60 signed results, and 20,000 random ones. Each difference has its cause in "The words for the user to confirm".
- Each refusal line that a listed case expects is read whole, with the way out that it gives; the general test wants that way out to name the thing that leads.
- The result of #381, on the default branch and on three branches: red on the first alone.

Not verified:

- How the words look: nothing draws them yet.
- Whether a title that names no thing is true: a person reads it. So for a name that the result does not hold.

## Way back

`git revert` of the one commit. A page has its sentence alone then, and "ms" at its start is "Ms" again.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`.
- Critic: none in this run.
- Trial: T1 to T6 and its five remarks, above. Count T: 6 faults, 4 survived and 1 was seen by chance; all now caught. 5 remarks, all accepted: 2 fixed, 1 open point with its piece, 2 kept as they are.

### Brief

Whole in `2026-12-26-implementation-result-piece/critique.md`, "Brief T".

### Reply

Whole in the same file, "Reply T".

### Verdicts

The two tables of the trial, above.

### Rebuttal

None.

### To decide

Asked of `manager-sessioni-claude`, which decides for the user by delegation, before this report:

1. **Whether a unit takes a capital where a sentence starts with it.** Decided on 2026-12-25: never.
2. **Whether the foot says how many runs the others have where a result is missing.** Decided on 2026-12-26: yes, "2 runs".
3. **Where the result of #381 goes.** Decided on 2026-12-26: here, and #373 stays as it was approved.
4. **Whether the foot says how many runs each has where one has a single run.** Decided on 2026-12-26: yes, "medians of 3 runs and of one", in the table of the signed words that change.
5. **"At once" of five seconds.** Decided on 2026-12-26: an open point here, and before 1.0.0 the title is refused unless the value is written as none, with the word to use.
6. **One pull request or two.** Decided on 2026-12-26: one.

No proposal for a skill.

## Sources

Read on 2026-12-25 and 2026-12-26:

- The design, its draft `source/8-image.diff`, and the signed reading with its results, `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/`; `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0110, 0111, 0114, 0115 and 0118; `.ai-docs/topics/design/data.md`.
- The red run of pull request #381, its result and its start.
- Personal Brand → Main, through the Figma MCP, read only: `596:198` and `579:1150`.
- No option of a dependency joins: nothing was read for one.
