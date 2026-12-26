<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the fixes of the title, the foot and the image of a result, 2026-12-26

- Skill: /implementa
- Commit: `fix(armorer): mend the title, the foot and the image of a result`, on the branch `feat/write-the-words-of-a-piece`, over `docs(armorer): review the title, the foot and the image of a result`.
- Answers: findings 1 to 17 of `.ai-docs/reports/reviews/2026-12-26-result-piece.md`, which says "ready with fixes". Its 18 was closed by the review.

Words used here: as in that review. The *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run; a *start* is the number that makes the same 8,000 again. The *listed cases* are those of `internal/result/testdata/`; *those found* are the whole results of `results/testdata/found.jsonl`. A *row* is a line of an image: a name and its value.

## Agreed

- Findings 1 to 17. The code of most is the diff that the review tried, `source/fix.diff` of its folder; 5, 6, 8, 13 and 17 were left to write by hand.
- The 41 faults planted in `.ai-docs/reports/reviews/2026-12-26-implementation-result-piece/source/faults.py` again: all must still be red.
- Before them, the three branches of the sentences were brought onto `main`, each patch the same as before (`git range-diff`).
- Level: full, that of the review whose findings these are (`.ai-docs/critique.md`, "The level of a run").
- `manager-sessioni-claude` answers for the user by delegation. Decided there on 2026-12-26: the words of findings 3 and 4, in the review; and the three answers of "To decide", below.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The foot of three things whose runs differ says the runs of each, "medians of 3 runs, of 3 and of one" | `internal/result/foot.go`, `count()` | two rows of `pieces.jsonl`, a result of those found; undone, told of two things, and told of three with one missing: each red |
| 2 | Done. The numbers of a foot and of an image have the decimals of the sentence | `results/scan_test.go`, `matches()` | the three faults of the review, A, P and Q, green before: red on random results and in the rows |
| 3 | Done. Where nothing is compared an image says of which thing | `internal/result/canvas.go`, `notCompared()` | twelve rows, a result of those found; nine faults, each red |
| 4 | Done. An image names a thing as its row does, in the claim and in the step | `canvas.go`, `typed()` | two rows changed, a result of those found; the name of a sentence put back in each place, and that of a row on a page: red |
| 5 | Done. `README.md` says that `unclear` is printed wherever no difference holds; the refusal says "nothing is compared" for want of a result or of runs; a name out of its place is refused as "a title of another difference" | `README.md`; `internal/result/title.go`, `unheld()` and `ErrOther` | two rows and 23 changed; the general test tells the two refusals apart; three faults red |
| 6 | Done. The rule of a title in the three descriptions of the schema, and in the entry of the changelog | `results/result.schema.json`, `CHANGELOG.md` | read: words that no test holds |
| 7 | Done. The foot of an outcome always says "lowest first" | `foot.go`, `order()` | a row, a result of those found; undone, red |
| 8 | Done, and wider than the finding: point 18 | `internal/result/page.go`, `closed()` | below |
| 9 | Done. A false title, foot, claim and row are given to the general test, which must see them | `results/false_test.go` | each of these checks switched off, one at a time: red. Every test was green before |
| 10 | Done. An empty title of one run, and of a missing result, is seen by two rows and no longer by chance | `testdata/pieces.jsonl` | the three faults, red in the rows; the general test alone does not see them |
| 11 | Done. A span of shares is always in "points" | `foot.go`, `footOfPairs()` | a row changed; undone, red there. The general test alone does not meet it at start 1 |
| 12 | Done. No "Each step is from" where nothing changed | `foot.go`, `hasStep()` | a row, a result of those found; undone, red. The row of the tried diff did not prove it: point 20 |
| 13 | Done. The comment of `misplaced()` says what it does not find, and `README.md` says not to part a name with the two words | `title.go`, `README.md` | read |
| 14 | Done. "%" in each row of shares | `canvas.go`, `labels()` | two rows; the sign left out, and given to every unit: red |
| 15 | Done. No order for pairs that are all alike | `foot.go`, `footOfPairs()` | two rows, a result of those found; undone, red |
| 16 | Done. The comment of `starts()` stands over it | `results/random_test.go` | read |
| 17 | Done. The three docs past 300 lines have parts: `code/internal/result/` (`verdict.md`, `words.md`, `unheld.md`), `code/results/` (`random.md`, `unheld.md`) and `topics/design/data/contract.md` | `.ai-docs/`; the `Details:` of ADRs 0110, 0111, 0114, 0115, 0116, 0118 and 0119 | the longest is 254 lines; each link to a section that moved was looked for |

Door: two-way. No program calls the reader, and nothing is published. The words of the contract are one-way from 1.0.0.

**What this run found by itself:**

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 18 | Done. The two full stops of finding 8 were in the sentence of a page too: "10 with Acme Inc.. Medians of 2 runs each." So with a unit, "150% of 10 in..", and with a noun of the runs, "Median of 2 reqs..". One helper closes each sentence, and an image | `page.go`, `closed()`, in seven places; `canvas.go` and `foot.go` | twelve rows, two results of those found; each place undone alone: red. The generator writes a name and a unit with a full stop, and any text with two in a row is a fault |
| 19 | Done. "0 in.. Each step is from one": of three things, one with no result and the others with runs that differ, the foot says nothing between its zero and the step. The helper had been left out there, as a case that could not be; one round of 500 of the general test met it | `foot.go`, `under()` | a row and a result of those found, both red before the fix |
| 20 | Done. The row that the review added for finding 12 passes without the fix, since three things that are all one mix under a rule of runs apart, and have no step anyway | `testdata/pieces.jsonl` | a second row, where runs may mix: red without the fix |
| 21 | Done. The comparison of point 2 could be switched off with every test green | `results/false_test.go` | a false foot whose decimals are not those of its sentence |

Points 22 to 27 answer the mutation trial, below:

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 22 | Done. A listed case for each of the three faults in the code: a name that ends with "...", one pair and pairs all alike of shares one point apart, three things of which the second did not change | `testdata/sentences.jsonl`, `testdata/pieces.jsonl`; a result of those found | V1, V2 twice and V3, planted again: red in the rows |
| 23 | Done. The false texts go through `textsOf()`, by which the general test reads all, so a piece that nobody reads any more is seen, and so is a comparison that is no longer called. Before, `false_test.go` called each reader by itself | `results/false_test.go`, `truth_test.go`, `scan_test.go` (`reads()`), `given_test.go` | V4: the foot, the image and the page each taken out of `textsOf()`, and the call of `matches()`: red |
| 24 | Done. A run that tried fewer results than were added fails, and says how many. Before, it said nothing, and asked for none of the names of `seen()`. A run that asks for one start, by a name after a "/", or with `-fuzz`, is left alone | `results/random_test.go`, `check()` and `isPart()` | V5: red |
| 25 | Done. The names of `seen()` on runs that differ count those images alone, of two things and of three apart | `results/canvas_test.go`, `truth_test.go` | V6: red. Before, 264 of the 413 images it counted had no such runs |
| 26 | Done. The full stops of a name are its own: `cp -r ../src` and "make all..." were called false by the check of point 18 | `results/scan_test.go`, `stopped()` | two results of those found, red without it; and a name of three with a fourth is still a fault, in `false_test.go` |
| 27 | Done, as decided there. `README.md` says to write no word that denies or multiplies the two; what is left stands in "Open points" of `.ai-docs/code/results.md` and of `.ai-docs/code/internal/result.md`, and in the line of piece 9 | the three | read: words that no test holds |

**What differs from the tried fix:** the full stop is closed by one helper and not on an image alone; `foot()` of the test is in three parts, `foot()`, `step()` and `footOfPairs()`, and `false_test.go` gives both sorts of false texts to one reader, since the checks refused them as they were; then the trial moved them into the general test itself, point 23.

## The words for the user to confirm

This table replaces that of `.ai-docs/reports/reviews/2026-12-26-implementation-result-piece.md`, and is whole. Each signed result was read again by the code of now, with the same data: 60 of them, the 26 states of the drawings and those of their edges. One is refused before any word, for a "speed" in a measure of shares, which the contract closed in piece 3. Of the other 59:

| | The same | Other words | Refused |
| --- | --- | --- | --- |
| titles | 53 | none | 6: five of trends, and one of another thing |
| feet | 50 | 3 | 6: five of trends, and one of a yes and a no |
| claims of an image | 37 | 14 | 8: they are no things |
| feet of an image | 44 | 7 | 8: the same |

| # | Signed | New | Why | Where |
| --- | --- | --- | --- | --- |
| 1 | "After a silence, the card of `fast` answers at once", of a result where `saving` leads | refused: "name saving before the two words, and only NixOS default after them" | the title gave to one setting the difference of the other | a state of the edges |
| 2 | "Wait for the card after a silence, median: −63.8 ms" | "… −63.8 ms with `fast`" | of three things nobody could tell whose it is | 3 images |
| 3 | "4 KiB random writes: +9.9%" | "… not clear, +9.9%" | alone, an image said as a result what does not hold | 4 images |
| 4 | "+4.9 s", of the clock | "+4.93 s" | who subtracts the two rows finds it, 5.23 less 0.30 | the clock, one of the 4 |
| 5 | "0 ms, less is better, lowest first", under an image | "0 ms, less is better, medians of 5 runs and of 3, lowest first" | an image has no sentence that says how many | 2 images |
| 6 | "0 µs, less is better", where the other thing has no result | "0 µs, less is better, one run" | nothing else on the page said how many | 2 feet, 2 images |
| 7 | "0 ms, less is better, lowest first", of a page with one run of one thing and three of the other | "0 ms, less is better, medians of one run and of 3, lowest first" | the sentence says "only one run" of the one, and nothing said how many the other has. The words are those of an image | 1 foot |
| 8 | "Wakeups of the processor in silence: one run", of an image | "… one run each" | it said of the whole measure what is true of each thing | 4 images |
| 9 | "Made for the test: one run", where the other thing has three | "… only one run of disko default" | nobody could tell whose, and "one run" is false of the other | 1 image |
| 10 | "Data that shrinks to a third, 99 reads of 100 under: missing" | "… no result with NixOS default" | the same, of a missing result | 2 images |
| 11 | "Each step is from the NixOS default", under an image | "Each step is from NixOS default" | the row says "NixOS default": the words of a sentence stand on no row | 3 images |

What no signed result has, found by reading 20,000 random ones with both. Of the 8,293 that both read, each difference has a cause in this table, in the one above, or in the pieces before, which chose the decimals of a claim and "1 point":

| # | Signed code | New | Why |
| --- | --- | --- | --- |
| 12 | "+2.5 to +2.5 packets, 2 pairs", with "lowest first" where the pairs differ by less than is written | "each +2.5 packets, 2 pairs" | a span of one value is that value, as in the sentence, and has no order |
| 13 | "+1.3 to +1.3 MiB/s, one pair" | "+1.3 MiB/s, one pair" | the same, of one |
| 14 | "+30.4 to +41.4%, 3 pairs" | "+30.4 to +41.4 points, 3 pairs", and "−3 to +1 points" | the difference of two shares is in points (ADR 0111), and from one to the other they are always more than one |
| 15 | "Ms of the kernel clock" | "ms of the kernel clock" | a unit keeps its letters |
| 16 | "0 to 0 s, 3 pairs … lowest first" | "−0.01 to 0.00 s, 3 pairs … lowest first" | the two ends have the decimals of the sentence above |
| 17 | "0 hours, lowest first", of runs that differ, with a result missing | "0 hours, medians of 3 runs and of 2" | the row 6, where "2 runs" cannot say it. The words are those of an image |
| 18 | "0 s, lowest first. Each step is from fast", of three things whose runs differ | "0 s, means of 12 runs, of 4 and of 12, lowest first. Each step is from fast" | the sentence says the runs of two alone |
| 19 | "0 per second, 9 runs", of two groups each of one value | "0 per second, 9 runs, lowest first" | the two groups go up |
| 20 | "Each step is from fast", where no level changed | nothing | no step is drawn |
| 21 | "0 s, 0 runs", where nothing has a result | "0 s" | there are no runs to count |
| 22 | "… Each step is from Acme Inc.. In a virtual machine" | "… Each step is from Acme Inc. In a virtual machine" | one full stop. So in the sentence of a page: "10 with Acme Inc. Medians of 2 runs each." |

The rows of an image of shares have their "%", as the signed drawing had it beside its value.

## Mutation trial

A subagent in its own copy, told what the scripts already do. **It made six faults: five survived, and random results alone saw the sixth. It found two mistakes in the tests as they were, too, and two in the words.** The six faults are red now, each planted again by `source/faults.py`. Its brief and its reply are whole in `2026-12-26-implementation-result-piece-2/critique.md`.

| # | Fault | Before | Now |
| --- | --- | --- | --- |
| V1 | A name that ends with three full stops loses them: "10 with make all. Medians" | survived | red in the listed cases and in those found |
| V2 | One pair of shares is "+1 points" apart; and pairs all alike are "each +1 points" | seen in 1 run of 10 | red in the listed cases |
| V3 | "Each step is from" said of the difference that leads alone | red on random results | red in the listed cases too |
| V4 | The general test reads no foot and no image | survived | red |
| V5 | A refused result is not counted, so the names of `seen()` are never asked | survived | red |
| V6 | No random result has two things with other numbers of runs | survived | red |

| Found with the code as it is | Verdict |
| --- | --- |
| The name "an image of runs that differ" was given to images whose runs do not | Accepted: point 25 |
| A thing named `cp -r ../src` is called false | Accepted: point 26 |
| "monados is not [slower\|faster]" is printed "monados is not faster" of the faster one; so are "Without monados", "ten times" and "hardly" | Accepted, reproduced. Not a fault of these fixes: no rule of the contract refuses them. "To decide", 2 |
| `SentenceAlone()` does not say what its numbers are where nothing is judged | Accepted, reproduced. It is of the sentence, whose words are signed. "To decide", 3 |

### The faults, seeded by script

`source/faults.py` is the script of the piece on the lines that these fixes change. `source/faults.txt` is what it said. Each run has a ceiling of 4 GB and of 120 s, two at a time. To run it again: `python3 -B faults.py <armorer> <an empty folder> <go> <the commit of the review> lines|planted|checks`.

| What | How many | Result |
| --- | --- | --- |
| The faults planted in the piece | 41 | all red, on the general test with those found, with no listed case beside them |
| The findings undone, or made a little too narrow or too wide, with the trial's three faults of the code | 45 | all red: 37 on the general test with those found, the other 8 in the listed cases, which see all 45 |
| Each value, condition and name of the lines that changed | 238 | 100 do not build, 135 are red in the listed cases, one in those found or on random results, and two are seen by nothing |
| Each check of the general test that these fixes add or mend, switched off, with the trial's faults of the tests | 17 | all red |

- Eight of the 41 stand on lines that the fixes changed: the script gives each its new place, and the same fault.
- The two that nothing sees change nothing: an empty `default` that the linter asks for, and one of two ends of a span that are equal there.
- A first round, before the last rows, had nine of the findings seen by random results alone: each has its row now.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that task red on the default branch.
- It ships with the piece that it mends, in one pull request. Its text: that of the report of the piece, "Rollout", with these two lines after "An image says…": "Where nothing is compared an image says of which thing: "no result with NixOS default", "only one run of monados". A name that ends with a full stop, as "Acme Inc.", closes its sentence with that one."
- **The pull request of the sentence, which goes first,** says in one line that a name with a full stop at its end gives two there, and that the piece closes it.

## Checks

- The fast checks, `cmp AGENTS.md CLAUDE.md`, `git diff --check` and `task --dir .. check`: green.
- The unit tests, `task test:unit`: green, `results/` and `internal/result/` among them.
- The formats and the lints of Go and of Python, by the scripts of `tools/checks/`: no issue.
- What only CI shows: the jobs of "Checks" on the pull request, with other random results than those met here. A red of the general test there is a true find: its start is in the log.

## Verified

- 1,000 rounds of the general test, 8 million random results, on the code as it ships, and 500 more after the trial, when the tests changed: none red. The 500 before them had one red, which is point 19.
- The words against the signed ones, with the signed code itself: the 60 signed results and 20,000 random ones. Each difference has its cause in "The words for the user to confirm".
- Each new or changed test was seen red without its change: "Points" and `source/faults.txt`.
- The brand, on 2026-12-26, through the Figma MCP and read only: Brand Foundations, with Visual Alignment `596:3077`, and Color Specification `579:1150`. Nothing there says otherwise than the docs. The page Typography, the type specimens and the old frame were not opened.

Not verified:

- How the words look: nothing draws them yet. An image says more words than before where nothing is compared, "only one run each of A and B", and who draws it measures the line.
- Whether a title that names no thing is true, or one whose two words part a name: a person reads it.
- A title that denies its own two words is still printed. Nothing calls the reader, and "To decide", 2, says before what it is closed.

## Way back

`git revert` of the one commit; the piece stays as it was reviewed.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`, and the review whose findings these are had two. No second one: these are the fixes of a review "ready with fixes".
- Critic: none in this run.
- The mutation trial had one subagent: six faults, five survivors, four findings, all accepted; none refused.

### Brief

Whole in `2026-12-26-implementation-result-piece-2/critique.md`, "Brief V".

### Reply

Whole in the same file, "Reply V".

### Verdicts

The tables of the trial, above.

### Rebuttal

None.

### To decide

Asked of `manager-sessioni-claude`, which decides for the user by delegation, on 2026-12-26:

1. **Whether the two full stops of the sentence are mended here, or in the branch of the sentence.** Decided: here, with one helper for the sentence and the image, the listed cases, and a check in the general test that refuses two in a row; the commit of the sentence stays as it was approved, and its pull request says that the fault is known.
2. **What to do with a title that denies or multiplies its own two words.** Asked with three ways: a line in `README.md` now and a closed list later; the list now, in this commit; an open point alone. Decided: the first, on a nearer date than was asked. The list, or a `holds` that takes the chosen word and one complement alone, goes in before the first program that writes a title: a false title that is printed is the worst fault of this contract. The four titles that pass today are written in the open point, as the cases that must be refused.
3. **What to do with a sentence that stands with no foot and does not say what its numbers are.** Asked with two ways: in piece 9, the first that uses it, or here. Decided: piece 9, as a condition to finish it. No page without a foot goes out without saying it. The user confirms the words with the others before 1.0.0.

No proposal for a skill. The line that the review proposed for the checklist waits for the yes of the user.

## Sources

Read on 2026-12-26:

- The review, its `source/`, and the report of the piece with its `source/faults.py`; the signed reading, `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/`.
- `CLAUDE.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, the checklist; ADRs 0110, 0111, 0114, 0115, 0116, 0118 and 0119; the docs of each path changed.
- Personal Brand → Main, through the Figma MCP: the frames named under "Verified".
- No option of a dependency joins: nothing was read for one.
