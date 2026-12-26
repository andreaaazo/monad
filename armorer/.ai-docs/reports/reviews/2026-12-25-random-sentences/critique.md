<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the random results of the sentence, 2026-12-25: the critics' briefs and replies

Word for word. The paths under `/home` were a scratch folder of the run, and are gone with it; their
scripts are in `source/`.

## Brief A

You judge by the whole bar: `armorer/.claude/skills/revisiona/checklist.md`, every section, with its "Scale of gravity", and `armorer/.ai-docs/principles.md`.

Repository worktree, read only: <the worktree>, project folder `armorer/` inside it. Commit `aa93e6d9`, one commit over `c236309c`, which is already reviewed and is not part of this work.

The work: `git -C <the worktree> diff c236309c aa93e6d9 -- armorer`. The same diff without the reports is <the lab>/change.diff (866 lines). It is tests and docs only. `internal/result/page.go` writes, from a result which is data, the sentence that a page will print: `Sentence()` for a page with a foot, `SentenceAlone()` for one without. The new `results/page_test.go` reads both sentences of 8,000 random results at each run, inside `FuzzEveryWordIsTrue`, and must say when a sentence is false. The change also touches `levels_test.go`, `scan_test.go`, `given_test.go`, `random_test.go` and `truth_test.go`, which held other things before, and adds two listed rows to `internal/result/testdata/verdicts.jsonl`.

What was asked: the row "7b" of the table "The lines of each piece" of `armorer/.ai-docs/code/results.md`, as it stands at `c236309c` (`git show c236309c:armorer/.ai-docs/code/results.md`): read both sentences of a random result; a refusal is wrong too where fewer decimals would do; its names in `seen()`; a long run of seeds with no red.

Read first: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md` whole, `armorer/.ai-docs/code/results.md` ("Random results", "The general test", "What no test holds") and `armorer/.ai-docs/code/internal/result.md` ("How the sentence is written"). Do not open `armorer/.ai-docs/reports/reviews/2026-12-25-implementation-random-sentences.md` nor its folder: they are the words of the author.

Beside the bar, answer these three, each with evidence:

Q-A. Does the reader of the sentence judge by itself? For each thing that it decides (the form of the sentence, which difference leads, the numbers, the rounding, the rule that was asked, "before rounding", the span of runs, the capital at the start, the order of the names, the counts), say whether it works it out from the data of the result, or takes it from the code under test (`reading`, a verdict, a claim) or repeats the steps of `page.go`, so that the same mistake would pass in both. Prove at least the doubtful ones: plant a fault in `internal/result/page.go`, `digits.go` or `claim.go` of your copy, and see whether the random results see it alone.

Q-B. Can the reader be made to say nothing? Look for a branch of `page_test.go` that accepts a sentence it did not read whole, a check that never runs on the results that the generator makes, a form that the generator never reaches, a `default` that says nothing. Plant four to six small faults in the test itself, or in what the generator writes, and see whether anything goes red.

Q-C. Was anything that the tests held before this change let go? Compare the old and the new `levels_test.go` (`wouldAny()`, `hides()`, `numbers()`), `scan_test.go` (`shares()`, `asksShare()`) and `random_test.go` (what the generator writes now and wrote before).

Your own copy of the code, which you may change, is <the lab>/critic. Run a Go test only through this, with absolute paths, which gives it a ceiling of memory and time, one at a time:
  <the lab>/gt <the lab>/critic -count=1 -timeout 60s -run '^FuzzEveryWordIsTrue$' ./results
`RESULTS_START=<n>` in the environment gives the same 8,000 results again. The listed cases alone: the same with `./internal/result` and no `-run`. No `task check`, no `task verify`, no long test, nothing written in the worktree, nothing pushed, no process left running.

Find what is wrong. Each finding with evidence anyone can rerun. Read the doc of each path first, write what it says the change does, then find where the code does otherwise: the fidelity of the docs is part of the work. An important rule of the project: a decision marked "Decided by: user" or "(the user decided)", or decided by the session delegated by the user, is no defect; say the better practice and move on. The words of the sentence are confirmed already: judge the reader, not the words.

Answer in the shape your instructions give, in English, under 1,300 words, with every finding numbered.

## Brief B

You judge the second half of the bar: in `armorer/.claude/skills/revisiona/checklist.md` the sections "Scale of gravity", "Services", "Security", "Dependencies and cost", "Tests" and "What is seen", with `armorer/.ai-docs/principles.md`.

Repository worktree, read only: <the worktree>, project folder `armorer/` inside it. Commit `aa93e6d9`, one commit over `c236309c`, which is already reviewed and is not part of this work.

The work: `git -C <the worktree> diff c236309c aa93e6d9 -- armorer`. The same diff without the reports is <the lab>/change.diff (866 lines). It is tests and docs only. `internal/result/page.go` writes, from a result which is data, the sentence that a page will print: `Sentence()` for a page with a foot, `SentenceAlone()` for one without. The new `results/page_test.go` reads both sentences of 8,000 random results at each run, inside `FuzzEveryWordIsTrue`, and must say when a sentence is false. The change also touches `levels_test.go`, `scan_test.go`, `given_test.go`, `random_test.go` and `truth_test.go`, which held other things before, and adds two listed rows to `internal/result/testdata/verdicts.jsonl`.

What was asked: the row "7b" of the table "The lines of each piece" of `armorer/.ai-docs/code/results.md`, as it stands at `c236309c` (`git show c236309c:armorer/.ai-docs/code/results.md`): read both sentences of a random result; a refusal is wrong too where fewer decimals would do; its names in `seen()`; a long run of seeds with no red.

Read first: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md` whole, `armorer/.ai-docs/code/results.md` ("Random results", "The general test", "What no test holds", "The lines of each piece") and `armorer/.ai-docs/code/internal/result.md` ("How a difference is judged", "How the sentence is written", "Open points"). Do not open `armorer/.ai-docs/reports/reviews/2026-12-25-implementation-random-sentences.md` nor its folder: they are the words of the author. Another critic reads the same work on its own; its files are in folders beside yours: do not open them.

Beside the bar, answer these three, each with evidence:

Q-A. Can the reader of the sentence call a true sentence false? The results change at each run of CI, so a wrong red stops any pull request of the repository. Write whole results that the contract takes and the generator could make, or could make after a small change of its lists (names, units, phrases, conditions, reasons, `each`, `basis`, a number with many figures, a value of none, a rule of a percent with decimals, a least), print their two sentences, read them as a person does, and see whether `page_test.go` agrees. Where the reader is right only because the generator never writes something, say what.

Q-B. The refusals. `wouldAny()` and `fewest()` of `levels_test.go` now look for fewer decimals than before when a result is refused. Do they see a refusal that is wrong, for each kind (things, outcomes, pairs, trend), with typed `digits` and without? Is `fewest()` what `result.md` says of the decimals of the least level, for each kind?

Q-C. The docs. For each sentence that the diff changes in `results.md` and `result.md`, and for each row of its tables that speaks of `page_test.go`, `levels_test.go` or "What no test holds": is it true of the code as it stands, by a fault planted or a result tried? "The listed cases see each of these that changes what is read": try it.

Your own copy of the code, which you may change, is <the lab>/critic2. Run a Go test only through this, with absolute paths, which gives it a ceiling of memory and time, one at a time:
  <the lab>/gt <the lab>/critic2 -count=1 -timeout 60s -run '^FuzzEveryWordIsTrue$' ./results
`RESULTS_START=<n>` in the environment gives the same 8,000 results again; two starts closer than 8,000 share most of them. A whole result of your own goes in `results/testdata/found.jsonl` of your copy, one JSON a line with a `name` and a `result`, and `-run '^TestEveryWordIsTrueOfWhatWasFound$'` reads it. The listed cases alone: `./internal/result` and no `-run`. No `task check`, no `task verify`, no long test, nothing written in the worktree, nothing pushed, no process left running.

Find what is wrong. Each finding with evidence anyone can rerun. Read the doc of each path first, write what it says the change does, then find where the code does otherwise: the fidelity of the docs is part of the work. An important rule of the project: a decision marked "Decided by: user" or "(the user decided)", or decided by the session delegated by the user, is no defect; say the better practice and move on. The words of the sentence are confirmed already: judge the reader, not the words.

Answer in the shape your instructions give, in English, under 1,300 words, with every finding numbered.

The run of critic B was stopped once before it answered, and went on with this message:

> Your run was stopped before you answered. Go on from where you were, with the same brief, <the lab>/briefs/brief2.md, and nothing added to it. First check that your copy, <the lab>/critic2, is the code under review: a fault you had planted may still stand there. `git -C <the worktree> archive aa93e6d9 armorer` gives it again. Still not to be opened: the report of the author and its folder, and now any other file of `armorer/.ai-docs/reports/reviews/` that speaks of random sentences. Then answer in the shape your instructions give, in English, under 1,300 words, with every finding numbered.

## Reply A

- Given: commit `aa93e6d9` over `c236309c`, the bar, the docs, a scratch copy, three questions. Not given and not opened: the author's report and its folder, so I did not judge their claims about a long run.
- Tools: Read, Bash, WebSearch, SubagentHandback (used: Bash, SubagentHandback).

What the docs say the change does: the test reads every character of both sentences and judges each from the data. A refusal is wrong where fewer decimals would do. The run fails when a form is never reached.

Two scripts rerun everything, and each restores the copy: `<the lab>/critic_plants.py` (37 faults; takes a part of a name as argument) and `<the lab>/critic_more.py` (fixes, counts). "Green" means `FuzzEveryWordIsTrue` passes at both `RESULTS_START=1` and `900001`, so 16,000 results.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A sentence that writes a measured level as none passes, and so does one that ignores the `digits` the study typed.** This happens wherever no difference is subtracted: runs that mix, one run, one alone, nothing compared. `values()` (`page_test.go:484-504`) asks only that the number rounds from the level and has as many decimals as its neighbour. `hides()` and `levels()` never look at the sentence. | important | Planted in `page.go` `values()`: levels of those forms at 0 decimals, green; at one decimal more, green. A trial fix, `value.Sign()` equal to the level's sign and `value.digits` equal to `*Digits` when typed, is green on the real code and red on both faults (185/217 and 92/101 failures). The sign check alone: 118/145. | reproduced | a red with the 0-decimals fault at either start |
| 2 | **What 7b was to hold was moved back to "not held", with no reason.** At `c236309c`, `results.md` said of "How many decimals a level has, past those that its differences need": "7b, the first to read a sentence, holds both". Now line 258 lists it as a gap with no owner. Only the refusal half was done. Piece 10 will change these very decimals ("Open points", 27.33 and 27.59 MiB). | important | The doc diff. Also green: `needsMore()` switched off, and one decimal under ten in place of two (`digits.go`). Listed cases do see both. | reproduced | a later row that takes it, or a recorded decision |
| 3 | **`many` is always `one` + "s" in the generator, the very value a fault would give.** The old generator could write `run` / `results`; the new `noun + "s"` removed that. A program that builds the plural itself passes the random results, and in the "mix" sentence it passes the listed cases too. No test holds `Each.Many` there. | important | `Each.One + "s mix."` in `reason()`: random green, listed **green**. `noun.One + "s"` in `counted()`: random green, listed red. With the old choice of `many` put back, the real code is green and the "mix" fault is red (106/110). Checklist, Tests: "A fixture never gives the value that the fault would give". Fix: `run`/`results` or `pass`/`passes`, and a listed "mixed" row with `passes`. | reproduced | any test red on the "mix" fault |
| 4 | **"Before rounding" is nearly never reached, and nothing says so.** The doc claims it is held "only there". In 12 starts it was read 0 to 3 times each, and 0 times in two of them. | important | `rounding()` made to return "" always: green at starts 1 and 900001; over 12 starts, red in 10. `tally` counts forms, never this branch. Listed cases catch it. Fix: make the generator aim at it, and add the name to `seen()`. | reproduced | a count above zero at `RESULTS_START=1` |
| 5 | **`seen()` counts the outer form only, so a part of the sentence can vanish from the generator with every test green.** | important | Each removed alone from `random_test.go`, all green: basis, conditions, `code`, `least`, typed `digits`, unit `%`, the "eMMC"/"état" phrases, rules that are not `apart`. The checks for them then never run. Add names for at least basis, condition, typed name, least, points, part of a level, before rounding, equal levels. | reproduced | a red for any of them |
| 6 | **Decimals are not compared inside pairs, outcomes, or "10% of 91%".** The doc says "all with as many decimals", and that the miss is under the rule "worked out from the first value as it is written". `asksPart()` uses the number in the rule's own words and never compares it with the first value. "+2 ms, … from −1.0 to +3.0" and "91% … 10% of 91.0%" pass. | minor | Green with one decimal more in: the span of pairs; both ends of outcomes; the level in `asksPart()`. Listed cases catch all three. | reproduced | a red on one of the three |
| 7 | **Every missing thing has the same reason, "it stopped".** A sentence that gives one thing's reason to another passes. | minor | `sayMissing()` giving all the last reason: green; listed red. Fix: two reasons in the generator. | reproduced | a red |
| 8 | **The capital rule is tried only with a capital in the first word.** Keeping small letters when a capital comes anywhere passes. | minor | `upper()` with `capital >= 0` alone: green; with "in eMMC, in" added to the phrases: red (230/259). Listed red. | reproduced | a red with today's phrases |
| 9 | **The doc says "Three rules have no source but the code … the test has them by the same steps"; there are five now.** `fewest()` repeats `digitsOf()` (ten, two decimals, two figures, no more than the runs), and `opens()` repeats `upper()`. A wrong floor would pass in both. | minor | `results.md:202`; `levels_test.go`, `fewest()`; `page_test.go:366`; `digits.go`, `digitsOf()`. | verified | a source for the floor other than the code |
| 10 | A comment is broken over a stray line: "never both. // A // least is". | minor | `page_test.go:228-230` | verified | none |

**Q-A. Does it judge by itself?**

| Thing | Where it comes from |
| --- | --- |
| Form | From the data (`form()`); its order matches the code's, but is worked out from `facts()`. |
| Which leads | From the data, by the same order of verdicts, which the doc admits. Reading the second for the third: red. |
| Numbers | Value from the data. Their decimals are not judged (1, 2, 6). |
| Difference | Subtracted from the two printed values. The claim comes from the code, but `claim()` checks it first. |
| Rule asked | By itself (`asksShare()`). Wrong least, or dropped "of 0 ms": red. |
| "Before rounding" | By itself, but rarely run (4). |
| Span | Whether there are one or two values is judged; decimals are not (6). |
| Capital | Same steps as the code (9), as the recorded "Ms" fault shows. |
| Order of names, counts | By itself. Swapped: red in over 1,000 and about 80 results. |

**Q-B. Can it say nothing?** Yes: findings 1, 4, 5 and 6. The `default` in `compared()` is unreachable. Skipping all of `met()`, or never setting `alone`, goes red.

**Q-C. Was anything let go?**
- `wouldAny()` tries every number it tried before, and more.
- `hides()` and `numbers()` ask the same things as before.
- `shares()` split into `asksShare()` gives the same answer in every case.
- The one loss is in `random_test.go`: `one` and `many` that do not follow from each other (3).

- Runner-up: listed cases alone. `sentences.jsonl` caught 26 of the 27 faults I planted in the reading; the random results missed 14 of them. So today the random reader adds little on known faults. Its worth is in combinations nobody listed, which is why findings 1, 3, 4 and 5 matter.

- Right as it is:
  - The real code is green on 20 further starts, 160,000 results.
  - A refusal where fewer decimals would do is seen: with `fewer()` off, red at start 1; with the old `wouldAny()`, green. It is rare (one start of two), and two listed rows were added in this change.
  - The basis in place of "One run of each", and never of the other: both faults red.
  - "1 point" and "points", and equal levels, are read from the data.
  - The "Ms" fault is a decision already recorded, with its piece named: no defect.
  - Diffs of `results` and `internal/result` between my copy and the worktree are empty, and the worktree is clean.

Two `results.test` processes with `-test.count=110` were running at the end. They are not mine, and I left them alone.

Verdict by the scale of gravity: ready with fixes. Findings 1 to 5 each have a fix, or a line to restore with its owner.

## Reply B

- Given: brief2, the diff `c236309c..aa93e6d9`, the second half of the bar, the principles, the two docs. Not given and not opened: the author's report and folder, any review of random sentences, the other critic's files. No verdict of the author was in the brief. My copy equalled `aa93e6d9` before I started and again at the end.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

What the docs say the change does: it reads both sentences of each random result, looks for refusals that fewer decimals would avoid, adds the forms to `seen()`, and says what is still unread.

No blocking finding. No wrong red on today's generator: 44 different starts of 8,000 were green.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The reader calls a true sentence false when the unit ends in a digit.** `compared()` decides that the claim left its unit out by `endsInFigure` (`\d$`), so "+2 m2" looks like a bare number and it wants "m2 in the load". Safe today only because `unit()` never writes such a unit; the contract refuses a digit only at the start. One entry added to the list, or one line in `found.jsonl`, gives a wrong red in the general test. Fix: compare the claim with its number, or test whether it ends in the unit. | important | `results/page_test.go`, `endsInFigure`, `compared()`. Things, `unit` "m2", runs `[1,1]` and `[3,3]`, 10%: claim "+2 m2", sentence "in the load: 3 m2 with two, 1 with one. Medians of 2 runs each. It holds." Red: `no "m2 "`. The same for "m/s2", and for "g CO2" from 0 to 3. | reproduced | That result read with no fault |
| 2 | **The reader refuses hyphenated words that the contract takes on purpose.** `ofTimes` and `ofSpeeds` use `\b`, and a hyphen is a boundary for it. The contract holds that a hyphen joins a word (`inWord` of `words.go`). So "in the real-time load" in MiB/s and "in the frame-rate test" in ms are red. Safe only because the generator's phrases have no hyphen. They also miss capitals, which the contract refuses in any case, so "Time" in MiB/s would pass this reader. | important | `page_test.go`, `ofSpeeds`, `ofTimes`. 10,10 against 12,12: "in the real-time load: 12 MiB/s with two, 10 with one…" gives `a time in MiB/s`; "frame-rate" gives `a speed in ms`. | reproduced | Those results read with no fault |
| 3 | **"The listed cases see each of these that changes what is read" is false.** Two items of its list pass the random results, `found.jsonl` and every listed case when planted. (a) A group of more than ten runs: `counted()` printing at most 10, so 12 runs read "Medians of 10 runs each". (b) A percent of three decimals: a rule of 12.345% printed "12.35%", as a miss and as a rule that was met. Fix: one row each in `sentences.jsonl`, or narrow the claim. | important | `results.md`, "What no test holds". Plants: `strconv.Itoa(min(number,10))` in `counted()`; `written(…, min(places(…), 2))` in `asks()` and in `rules()`. All green on `./internal/result`, on `TestEveryWordIsTrueOfWhatWasFound` and on `FuzzEveryWordIsTrue` (2 starts). A 12-run result put in `found.jsonl` turns (a) red. I did not run the other tests of `./results` under the plants. | reproduced | A listed row red under either plant |
| 4 | **A phrase with a no-break space divides the reader from the code, and here the code is wrong.** `upper()` looks for a plain space only, `opens()` splits at any space. With U+00A0 between "in" and "NixOS", which the contract takes, the sentence starts "in NixOS, the load: …" in small letters. `result.md` says that only a first word with a capital keeps its letters. The reader is right to be red, but no result ever writes this, so the fault stays hidden. `upper()` is older than this work: give it to piece 8, which already changes both functions, and say so in "Open points". | minor | `internal/result/page.go`, `upper()`; `page_test.go`, `opens()`. One run each, 10 and 12: red `no "In NixOS, the load: "`. The same for "with AES on a disk". | reproduced | A rule that a no-break space joins two words into one here |
| 5 | **Some wrong refusals of typed `digits` are not seen (Q-B).** `wouldAny()` tests the typed decimals against the claim made with the decimals that the refusal asks for. In the unit or in points that claim changes with the decimals, so "0.14 points" at two is not what one decimal gives, "0.2", and the refusal is called right. `best()` asks the judge itself, so it agrees. Broad faults are still caught, by results where the two claims match; a narrow one can pass. Fix: work the claim out from the numbers at the typed decimals, or name the limit. | minor | Plant: `hides()` true for typed digits under 2 where what holds is told in the unit or in points. Of six results so refused, five gave no fault, as 1.41% against 1.55% with `digits` 1, which unplanted reads "+0.2 points". The same plant is red on 198 to 234 of 8,000 random results. | reproduced | Those five red under the plant |
| 6 | **Without typed digits, the way back to fewer decimals in points or in the unit is not reached at random.** `wouldAny()` does see it: the listed row "points, and more decimals would only hide them", copied to `found.jsonl`, turns red. No generated result gets there, and "What the generator never writes" does not say so. Copy that row into `found.jsonl`, or name the gap. | minor | Plant: `setDigits()` never calls `fewer()` where the unit is %: green on 10 starts; the wider plant, unit or points, green on 2. The listed row catches both. With `fewer()` off for shares too, random is red. | reproduced | A start red under the plant |
| 7 | **`fewest()` is not what `result.md` says for pairs.** The doc says the decimals of "the least one" of the levels, and `results.md` says "the fewest that the least level needs". `numbers()` adds every difference of a pair, and `places()` counts the decimals of the raw runs where the code counts those of the differences. No effect found: with no typed digits, one decimal more than the runs always shows each difference, so the last step of the search would catch a wrong refusal. Things match. Outcomes match too, since their least run is what is written, as do trends with claims and without. | minor | Differences 0.6, 20, 21: the level is 20, the code writes "+20 ms… from +1 to +21" with none, `fewest()` gives 1. From 1.25 to 2.25: "+1 ms", `fewest()` gives 2. The match for the other kinds is by reading both functions. | reproduced for pairs, inferred for the rest | A sentence of the doc that counts the differences of a pair |
| 8 | **"The space before a unit … and a number under none" is no longer unheld.** `page_test.go` wants U+00A0 before the unit of each level and in each count of runs, so the random results alone now see it there. The bullet is still true of a claim, a short form and a miss, where `difference()` takes either space. | minor | `results.md`, "What no test holds". A plain space in `amount()`: 1,709 and 1,612 results red. In `counted()`: 1,306 and 1,269. In `pointed()`: 458 and 465. | reproduced | Those plants green |
| 9 | **`lasts()` and `runs()` know only the generator's own units.** "in the time to install" in min and "in the speed to read" in GB/s are red. A unit of time or of rate added to `unit()` needs its line in these two as well, and "To add a rule, a word or a kind" does not say so. | minor | `random_test.go`, `lasts()`, `runs()`. 10,10 against 12,12: `a time in min`, `a speed in GB/s`. | reproduced | A doc line that says it |

- **Runner-up:** for `wouldAny()`, build the claim from the numbers alone at each number of decimals, and never borrow the reading obtained by obeying the refusal. It costs a second small writer of claims in the test, but closes finding 5 and removes the judge from both sides of the question. The chosen way is shorter and catches broad faults.

- **Right as it is:**
  - "Before rounding": never saying it was red on 1 result at each of 2 starts and always in `found.jsonl`; saying it always, on about 445.
  - Wrong refusals of pairs at 0 decimals, of outcomes, trends and misses at 1, and of shares at 1: each red on 150 to 330 random results.
  - Two equal levels, a first word with a capital, the short name in place of the said one, a high end with another decimal: each fault seen at random.
  - "How many decimals a level has" is honestly listed as unheld: one decimal more on one run, one thing, pairs or outcomes is green at random and red in the listed cases.
  - Read as true, and they are: negative and zero differences, "each −1", levels of none, a `least` with a percent, 12-figure numbers, seven decimals, a percent of 1,000, three things missing, `basis` with one run each.
  - `seen()` will not flicker: over 4 starts the rarest name, "a share with a decimal", came 14 to 22 times; "no phrase" 46 to 56.
  - The long run of seeds: 40 far-apart starts of mine, 320,000 results, plus the 4 above, no red.
  - The small-letter unit at the start is an open point decided by the delegated session: no defect.
  - Services, security, dependencies, "What is seen": the diff touches none. Its cost is within the second that the doc states (about 0.7 s a run).
  - The 7b row is met, but for the narrow gap of finding 5.

Trial files are outside the repo, in `<the lab>/`: `plant.py` (the plants) and `zz_test.go.keep` (prints the sentences and faults of the results in `critic2/zz.jsonl`).
