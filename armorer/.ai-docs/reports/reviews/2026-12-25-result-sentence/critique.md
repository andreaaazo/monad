<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the sentence of a result, 2026-12-25: the critics' briefs and replies

Word for word. The paths under `/home` were a scratch folder of the run, and are gone with it.

## Brief A

You judge the first half of the bar: in `armorer/.claude/skills/revisiona/checklist.md` the sections "Reversibility and blast radius", "Scale of gravity", "Configuration and composition", "State and data", "Start and storage", "Deployment and update" and "Design system".

Repository worktree, read only: /home/andreaaazo/Dev/monad/.claude/worktrees/result-sentence, project folder `armorer/` inside it. Commit `9071702d`, one commit over `e33efb66`.

The work: `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/result-sentence diff e33efb66 9071702d -- armorer`. The same diff without the reports is /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/data/change.diff (1,255 lines). It adds `internal/result/page.go`: from a result, which is data, it writes the sentence that a page will print. `Sentence()` is for a page that has a foot, `SentenceAlone()` for one that has none. It also changes how many decimals the values take (`digits.go`). No program calls it yet; pages, slides and covers will. A page must never say a false thing: that is the point of the whole package.

What was asked: piece 7 of `armorer/.ai-docs/reports/designs/2026-12-24-result-contract-2.md` (search "sentence", "Plan", "Tests"), whose draft is `source/7-sentence.diff` beside it. The random test of the sentences comes in the next pull request, and is not part of this one.

Read first: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md` whole, `armorer/.ai-docs/code/internal/result.md` and `armorer/.ai-docs/code/results.md`, `armorer/.ai-docs/topics/design/data.md` ("The contract"), ADRs 0110, 0111, 0114, 0115 and 0118 in `armorer/.ai-docs/decisions/`. Do not open `armorer/.ai-docs/reports/reviews/2026-12-25-implementation-result-sentence.md` nor its folder: they are the words of the author.

Beside the bar, answer these two questions, each with the numbers worked out again by you from the data:

Q-A. The words that changed. 73 results were signed by the user with their sentences. /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/data/table.txt has each one that the code now says otherwise or refuses: its data, the signed sentence, the sentence of now. /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/data/forms.txt has the forms that no signed result has. /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/data/all.jsonl has the whole results, one a line: rows D1 to D28, then S1 to S45, and /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/data/meta.jsonl their signed answers. For each sort of change: is the new text truer than the signed one, by the numbers? Does any of them change what the result claims (what holds, which thing, by how much), and not only how it is said? For the seven forms of forms.txt: is the new one what a reader would expect, or would they stumble?

Q-B. The refusals. 16 of the 73 are refused now (the lines "REFUSED NOW" of table.txt). For each: does the line that comes back tell the person who publishes the result, who does not know the code, what is wrong and what to write? Follow its advice on the data and see whether it works.

How to try a result. Your own copy of the code, which you may change, is /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/lab-a. Write whole results, one JSON a line, in a file of your own under /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/lab-a/, and run, with absolute paths:
  /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/say <file> /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/lab-a
It prints for each line the verdict, the claim, the page sentence and the sentence alone, or the refusal. It has its ceiling of memory and time: run every Go test only through the same form (`systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <go> test -count=1 -timeout 60s ...`, with the go of that script), one at a time. No `task check`, no `task verify`, no long test, nothing written in the worktree, nothing pushed, no process left running.

Find what is wrong. Each finding with evidence anyone can rerun. Work the numbers out by hand or with exact fractions, never by the code under review. Read the doc of each path first, write what it says the change does, then find where the code does otherwise: the fidelity of the docs is part of the work. An important rule of the project: a decision marked "Decided by: user" or "(the user decided)" is no defect; say the better practice and move on.

Answer in the shape your instructions give, in English, under 1,300 words, with every finding numbered.


## Reply A

- Given: commit `9071702d` over `e33efb66`, the bar (first half), the docs and ADRs, the 73 signed results, `forms.txt` and a lab copy. Not given and not opened: the author's review report and its folder.
- Tools: Read, Bash, WebSearch, SubagentHandback (Read and WebSearch not used).
- Method: I wrote a reader of the sentences in Python with exact fractions, apart from the Go code. I ran it on 40,000 random results of kind `things`, half of them near the limits. For each it checked verdict, levels, counts, sign, difference and rule. Files are in `/home/andreaaazo/.claude/jobs/e6c9ef62/tmp/lab-a/`: `fz.py`, `ck.py`, `f1.jsonl`, `f2.jsonl`, `a1.jsonl`, `a2.jsonl`, `t.jsonl`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Where nothing is claimed, the sentence shows a difference that was not measured, on published data.** RAM of the kernel tables, 27.33 against 27.59 MiB, prints "28 MiB with two, 27 with one". Who subtracts finds 1 MiB, and 0.26 was measured. S18 (27.44 and 27.64) does the same, five times too much. `result.md`, "Open points", admits the case with 10.49 and 10.51. It gives no reason for leaving it, and does not say that published results hit it. This commit is the first to print the two levels in a sentence. Fix: for `OneRun` and `Mixed`, take one decimal more, up to those of the runs, while the written gap is far from the true one. Or write in the open point why not. | important | `a2.jsonl` row 8. The runs are in `monados/benchmarks/results/memory.jsonl:2`. `testdata/published.jsonl` has levels 27 and 28 for both. With `digits` 1 the same data says 27.6 and 27.3. | reproduced | a decision that accepts it, with its reason |
| 2 | **`SentenceAlone()` can print a rule that its own numbers break.** Shares 54.5, 54.8, 54.6 against 49.2, 49.1, 49.2, by the mean, print "49.17% with bb, 54.63% with aa … It holds: … the difference is 10% of 54.63% or more". The written gap is 5.46, and 10% of 54.63 is 5.463. The verdict is right (5.4667 against 5.4633). The tolerance on the rounded percent was decided by the delegated session, and waits for the user. But the new words "10% of 54.63%" invite the multiplication, and a miss is held to it strictly while a win is not. Three decimals say it truly (5.466 against 5.4633), yet the search stops one past the runs. Same with a share: "2.80 ms, 2.67 … the difference is 5% or more", where the levels give 4.87%. Fix: search up to four decimals before accepting the tolerance, or have the user confirm it on this sentence. | important | `f2.jsonl`, `ck.py`: 22 of about 23,100 results that hold, 8 of them in points. `a2.jsonl` rows 1 and 2. Cause: `finds()` rounds the share; the loop in `setDigits()` ends at `mostPlaces(runs)+oneMore`. | reproduced | the user's yes to this very sentence |
| 3 | **The signed words changed, and no list for the user says so.** 25 of the 73 signed results read differently. `data.md`, "The contract", mentions "passes" alone. Its open point "For the user, before 1.0.0" names only `mark.node` and `mark.ring`, and the one on the contract does not name the sentences. The new words are better (Q-A), but the user signed the old ones. Fix: one line there, with the sorts of change. | important | `table.txt`; `data.md:241` | verified; the closed report may say it | a recorded yes from the user or the delegated session |
| 4 | **"Passes" was corrected in two places of three.** A trend with `apart: false` is refused with "a claim holds only where no value of one end passes one of the other". The schema and `README.md` now say "reaches", because two equal values mix. | minor | `internal/result/trend.go:104`; `t.jsonl` | reproduced | none |
| 5 | **`data.md` promises more than the code does.** It says "Where none of those does and whole levels do, they are whole". 4.0, 4.0, 4.1 against 6.0, 6.1, 6.1 is refused with "write 3", though with `digits` 0 it is accepted: "6 ms, 4, +50%". `result.md` has it right ("down to those of the least level"), and a row of `verdicts.jsonl` pins the refusal. | minor | `a2.jsonl` rows 4 and 5 | reproduced | none |
| 6 | **The refusal of `answers` (S3) gives nothing to do.** "Only things, outcomes and pairs have one: a yes or a no stands in a table" explains, and names no action. It could push a person to change `kind`. `result.md` says each refusal says what to write. Write "leave the sentence out: this result is a row of a table". | minor | `page.go:308` | reproduced | none |
| 7 | **The advice for a missing `phrase` has no example.** It covers 8 of the 16 refusals. Copying the measure is accepted, and prints "+263 Mbit/s" and then "Upload to a far server, median: 357 Mbit/s…". For S18 and S20 there is no claim to follow. `README.md`, which the publisher reads, never says what `phrase` is for, nor that without it no sentence is written. Add: as "in the load", with a small first letter. | minor | `a1.jsonl`, "measure copied" rows | reproduced | none |
| 8 | **Three forms make a reader stumble.** (a) "The difference is 10% of 0 ms or more" asks nothing; this form differs from the draft, and `forms.txt` does not list it. (b) "Only one run of one and of two" can read as one shared run; "one and two have one run each" cannot. (c) "from 5 to 5 ms" and "from +2 to +2", where all are equal. | minor | `a1.jsonl` | reproduced | none |
| 9 | **`upper()` changes a name that opens a phrase:** "eMMC reads" becomes "EMMC reads". | minor | `page.go:357`; `a1.jsonl` | reproduced | none |

**Q-A. The words that changed.** No change alters what holds, which thing, or its direction. By sort:

- **The numbers of runs follow the names:** truer. In D7 `two` has 3 runs and `one` has 2; the signed text gave them the other way round. I checked every swap in the table against the data.
- **"Reaches" for "passes":** truer. Runs that are equal do not pass each other, and still mix.
- **The miss as the levels give it:** truer.
  - S39: 11 − 6.635 = 4.365, signed 4.
  - S16: 199,686.90 − 199,209.91 = 476.99, signed 477.
  - D5: 3.0, the same value.
  - S39 is the one place where the size said really moves; its verdict does not.
- **"%" on each value (S1), and the unit once (D19, D20):** only how it is said.

The seven forms:

| Form | Judgement |
| --- | --- |
| F1, "+1 point" | expected |
| F2, "the two means are equal" | better: the draft would ask 10% of nothing |
| F3, "150% of 10 ms" | better: 15 against 12 can be checked |
| F4, with a `basis` | better: the draft hid why nothing is claimed |
| F5, two things with one run | true, where the draft was false; a stumble, see 8b |
| F6, "+2 points" | right, by ADR 0111 |
| F7, "+4.93 s" | right: 5.23 − 0.30 |

**Q-B. The refusals.** I followed the advice on all 16, and each one then gives a sentence.

- **D28, S10, S12, S17, S18, S20, S43, S45 (no phrase):** it works, but the advice is thin (finding 7).
- **S4, S33, S40, S41, S44 (per second):** both ways that the line offers work. The line speaks of `difference` while the fault is shown at `/words/whole`, so a reader looks twice. It is clear enough.
- **S2:** "write 1" works: 4.7 and 9.0, −48%. The refusal is right, since 5 and 9 give 44%.
- **S19:** it works. "/things/2/short" is the third thing, counted from 0, and the line does not name the other thing with "t". A person may edit `two`, which mends it as well.
- **S3:** no action is offered (finding 6). I tried nothing on it: the result is right as it is.

- Runner-up: keep the signed sentences word for word, and correct only the false ones (counts, "passes", S39). The user would have nothing to confirm again, and the copied answers of piece 9 would need fewer edits. It loses because "150%" beside "12 ms", and "0 ms, and the rule asks 10%", cannot be checked by a reader.

- Right as it is:
  - In the 40,000 results, no wrong verdict, level, count, sign or claim. No miss was written at or over what the rule asks.
  - Every miss told in points or in the unit is exactly what the two written levels give.
  - Reversibility: a two-way door. No program calls it, nothing is stored, no field changes, and a revert loses nothing.
  - One increment: the change of the decimals was assigned to this piece in `results.md`, so I do not ask for a split.
  - State, start, storage, deployment: nothing is touched.
  - Design system: no token changes. The new words of `rule/apart` say what the code already did, so I do not ask for a line in the changelog.
  - Of three things, the sentence speaks of `Lead` alone and does not mention one that crashed. The signed S5 does the same, and the doc says so.
  - A trend and the answers are refused by name, as planned.


## Brief B

You judge the second half of the bar: in `armorer/.claude/skills/revisiona/checklist.md` the sections "Scale of gravity", "Services", "Security", "Dependencies and cost", "Tests" and "What is seen".

Repository worktree, read only: /home/andreaaazo/Dev/monad/.claude/worktrees/result-sentence, project folder `armorer/` inside it. Commit `9071702d`, one commit over `e33efb66`.

The work: `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/result-sentence diff e33efb66 9071702d -- armorer`. The same diff without the reports is /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/data/change.diff (1,255 lines). It adds `internal/result/page.go`: from a result, which is data, it writes the sentence that a page will print. `Sentence()` is for a page that has a foot, `SentenceAlone()` for one that has none. It also changes how many decimals the values take (`digits.go`). No program calls it yet; pages, slides and covers will. A page must never say a false thing: that is the point of the whole package.

What was asked: piece 7 of `armorer/.ai-docs/reports/designs/2026-12-24-result-contract-2.md` (search "sentence", "Plan", "Tests"), whose draft is `source/7-sentence.diff` beside it. The random test of the sentences comes in the next pull request, and is not part of this one.

Read first: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md` whole, `armorer/.ai-docs/code/internal/result.md` and `armorer/.ai-docs/code/results.md`, `armorer/.ai-docs/topics/design/data.md` ("The contract"), ADRs 0110, 0111, 0114, 0115 and 0118 in `armorer/.ai-docs/decisions/`. Do not open `armorer/.ai-docs/reports/reviews/2026-12-25-implementation-result-sentence.md` nor its folder: they are the words of the author.

Beside the bar, answer this question, with the numbers worked out again by you from the data:

Q-C. The sentence is made from the values as they are written, 10 and 12 for means of 10.25 and 12.25. The rule that decides whether a difference holds (a percent, a least in the unit, the runs apart, the direction) is asked of the true values. Is there a result where the two answer differently, and the sentence says the wrong one, or says something that the values it prints deny? Look near the threshold, with signs (negative values, a level that goes from under zero to over it), with a level that is zero or is written as zero, with a unit that is itself "%", so a percent of percents, with the median and with the mean, with typed `digits` and without, with three things. Use a search with exact fractions beside the by-hand cases when it helps.

How to try a result. Your own copy of the code, which you may change, is /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/lab-b. Write whole results, one JSON a line, in a file of your own under /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/lab-b/, and run, with absolute paths:
  /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/say <file> /home/andreaaazo/.claude/jobs/e6c9ef62/tmp/lab-b
It prints for each line the verdict, the claim, the page sentence and the sentence alone, or the refusal. It has its ceiling of memory and time: run every Go test only through the same form (`systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <go> test -count=1 -timeout 60s ...`, with the go of that script), one at a time. No `task check`, no `task verify`, no long test, nothing written in the worktree, nothing pushed, no process left running.

Find what is wrong. Each finding with evidence anyone can rerun. Work the numbers out by hand or with exact fractions, never by the code under review. Read the doc of each path first, write what it says the change does, then find where the code does otherwise: the fidelity of the docs is part of the work. An important rule of the project: a decision marked "Decided by: user" or "(the user decided)" is no defect; say the better practice and move on.

Answer in the shape your instructions give, in English, under 1,300 words, with every finding numbered.


## Reply B

- Given: the diff `e33efb66..9071702d`, the second half of the bar, the docs and five ADRs, question Q-C, and a lab copy. Not given: the author's review, which I did not open. The brief says "a page must never say a false thing"; I treated that as the bar, not as a verdict.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

**Answer to Q-C.** I found no wrong verdict. I made 120,000 random results of kind `things`, near the threshold. They covered median and mean, `ms` and `%`, typed `digits` and none, two and three things, zero levels, and rules of a percent, a least or both. A second reading in exact fractions, written apart from the code, agreed on:
- every verdict that leads, and which thing leads;
- every level;
- every miss, and what the rule asks of it;
- every "equal".

The runs of `things` cannot be negative: the reader refuses them.

The second half of the question does find a fault. When a difference **holds**, the printed values can deny the rule that the sentence says was met (findings 1 and 2).

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **With no typed `digits`, this change makes pages print levels that miss the rule they claim to meet. Before it, the same data was refused.** Rule 10%, means of `[21,21,21,21,20,21]` and `[23,23,23]`, `apart` false. The page says "23 ms with two, 21 with one … It holds: the difference is 10% or more". Who subtracts finds 2/21 = 9.52%. The true share is 2.1667/20.8333 = 10.4%, and two decimals show it (20.83, 23.00). `result.md` names this same fault as the one to avoid: "104.6 and 115.1, not 105 and 115, which are 9.5% apart". `data.md` says that levels on "the other side of what the rule asks" take more decimals, and past that are refused. Cause: the loop in `setDigits()` now goes back down to `start` and accepts what `finds()` lets through. There `finest()` rounds a share to the digits it is said with, so 9.52 becomes 10. `strays()` sees the fault but "refuses nothing". | important; blocking if "never a false thing" is read literally | `lab-b/r4.jsonl` line 12803, run with `say`. Base `e33efb66` (`lab-b/zbase`) on the same line: "digits that hide what was measured: /digits: write 2". Two more that the base refused: `[3.1,3.2,3.1,3.1]` against `[2.8,2.8,2.8]` prints 3.1 and 2.8, 9.68%; `[42,43,42,42]` against `[38,37,38,38,38,38]` prints 42 and 38, 9.52%. In a second run aimed just past the limit, all means, 247 of 25,550 that hold print under their percent; the base refused 13 of the 247. | reproduced | A decision of the user, not the session's "9.96% as 10.0", that lets a printed 9.5% stand for "10% or more" where more decimals would show it |
| 2 | **The slack for a share is half of a whole per cent, whatever the rule asks, so a small rule can be missed by half.** Rule 1%, 198.5 against 200.49, `digits` 0: "200 ms with two, 199 with one … the difference is 1% or more"; 1/199 = 0.50%. With no `digits`, rule 1%: "1.57 ms with two, 1.58 with one" is 0.63%. Rule 4.9%, `digits` 1: "2.1" and "2.2" is 4.5%. The slack is older than this change, but `SentenceAlone()` is the first text to state the rule beside the two values. The reason in `result.md`, "a tenth between two means that never end has no other way to be written", does not cover these: 198.50 and 200.49 show it. The session decided on rounding "to the decimals of the rule", with 9.96% as its example; this rounds to the digits of the claim. | important | `lab-b/r4.jsonl` lines 1 and 3 (typed), 26627 (free). `finest()` in `digits.go`, `case share: return digits`. | reproduced | The same decision as in 1 |
| 3 | **The general test cannot see findings 1 and 2, nor will 7b unless this changes.** `slack()` in `results/levels_test.go` gives half of one per cent whenever the short form ends in "%". `results.md` says that this rule has "no source but the code and its doc", and that the test follows "the same steps". So judge and judged share the assumption. No row of `sentences.jsonl` holds a printed share under its percent. | important | `slack()`: `if strings.HasSuffix(short, "%") … return half`. `results.md`, the paragraph on `FuzzEveryWordIsTrue`. | verified | A test that is red on line 12803 |
| 4 | **In points, a smaller form of the same denial, and here the sentence invites the sum.** Unit "%", 20.06 and 18.05, `digits` 1: "18.1% with two, 20.1% with one … the difference is 10% of 20.1% or more". 10% of 20.1 is 2.01, and the printed difference is 2.0. With no `digits`: "8.40%" and "9.33%", 0.93 against 0.933. The session decided this tolerance for the user, so it is no defect of the code. But the words "10% of 20.1%" are new here, and the decision did not weigh them. | minor | `lab-b/a.jsonl` line 6; `r1.jsonl` line 29806 | reproduced | The decision, extended to this sentence |
| 5 | **The change of "passes" to "reaches" missed one place.** The schema and `README.md` now say "reaches", because two equal runs mix. The refusal of a trend whose `apart` is false still says "no value of one end passes one of the other". Its advice is now false for two equal values, and disagrees with the schema. | minor | `internal/result/trend.go:104` | verified | none |
| 6 | **`upper()` can change a unit.** `phrase` "mW drawn at rest", one run each: "MW drawn at rest: 23 mW with two". Milliwatts read as megawatts, which `result.md` itself tells apart ("mW is no MW"). "iowait at rest" becomes "Iowait". It needs a phrase that starts with a unit or a name in small letters, and nothing refuses or warns. | minor | `lab-b/r4.jsonl` lines 5 and 6; `upper()` in `page.go` | reproduced | A rule that refuses such a phrase |
| 7 | **`reason()` answers "It holds." for `Missing` and `OneRun`.** Nothing reaches it today, since `sentenceWith()` sends both elsewhere. If that order changes, a thing with no runs "holds": a fallback on the false side (principle 11). Its `default` returns an empty reason, silently. With the two names removed from the case, every test of the package stays green. | minor | `page.go`, `case Holds, Missing, OneRun: return held()`; `lab-b/mut.sh`, fourth fault | reproduced | A test that reaches the branch |
| 8 | **Where nothing is claimed, two different levels can print as equal; the open point names only the opposite.** One run each, 10.04 and 10.01: "10 ms with two, 10 with one". Mixed, 10.5 and 10.53: "10.5 … 10.5". Nothing false is claimed, but the open point says only that they "can look further apart than they are". | minor | `lab-b/a.jsonl` lines 17 and 18 | reproduced | none |

**A fix I tried for 1 and 2.** In `finest()`, `case share` returns `max(digits, places(verdict.asks), oneMore)`.
- Line 12803 is refused again with "write 2".
- On that second run, 137 more results are refused.
- One listed row breaks: "a share, a tenth between two means that never end". It is the case that truly needs the slack, so give the slack only where no number of decimals up to four would do.
- The check: line 12803 as a row of `sentences.jsonl`, and `slack()` narrowed in the same way.

- Runner-up: keep the refusal of the base where whole levels do not reach the rule as printed. It costs an author one typed `digits`, and the refusal says which. The gain of the going back, "+20%" from 10 and 12, stays whole, since 2/10 is far past 10%. The author's case for the slack: the claim "+10%" is true, and few results are touched. None of the 856 published results prints a share under its percent.

- Right as it is:
  - Misses: in all 120,000 results the printed miss is under what the sentence says the rule asks, in per cent, in points, in the unit and as "150% of 10.00 ms".
  - A `least`: no printed difference that holds falls under it.
  - Three things: the sentence always names the pair that leads, against the first.
  - From zero: "10% of 0 ms or more" is odd but true.
  - Pairs: signs, "less" and the range are right in the cases I tried by hand.
  - Tests: nine faults planted in `page.go` and `digits.go` compiled and ran; eight were caught, and the ninth is finding 7.
  - Security: a backquote in a name, a share under another name and an unseen character are refused at the entrance. Encoding is left to who writes the page, and nothing does yet.
  - Services: none added.
  - Dependencies and cost: no new dependency.
  - What is seen: nothing is rendered yet, so no render is owed.

All trials are in `/home/andreaaazo/.claude/jobs/e6c9ef62/tmp/lab-b/`; its `internal/` is back to the code under review. I changed nothing in the worktree and left no process running.
