<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the verdict of a result, 2026-12-25

- Skill: /revisiona
- Commit: `cf4064e0`, piece 5, and `ca653a18`, piece 5b, in the worktree `.claude/worktrees/result-contract`, over piece 4b. The corrected commits stand on `5d48018c`, piece 4b in the default branch.
- Reviews: `.ai-docs/reports/reviews/2026-12-25-implementation-result-verdict.md` and `.ai-docs/reports/reviews/2026-12-25-implementation-result-trend-verdict.md`, the increment 5 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md` and the piece that the review of a trend added after it.
- Answers: given by the session manager-sessioni-claude, to which the user delegated the decisions.

The author of the work and of this review are the same session: what is independent here is the three critics, new, who had none of the talk before. The fixes were made in this run, inside the two commits, "judge the difference of a result" and "judge what a trend claims", so the commits above are no longer those that ship.

## Verdict

- **Ready, both, as the commits stand now.** No finding stands without its fix. As they were read they were "ready with fixes": eight findings were important, none blocking. In the fixes themselves a third critic found five more, one of them blocking by the letter of the scale; they are closed too.
- No verdict was wrong, in any listed, signed, published or random result. What was weak is how a true verdict is written: a guard stood on one side of a limit and not on the other, so what holds could be said smaller than the rule asks, and what was measured could be said to be none.
- Level: full, because the schema is a published interface. It is the first review of this code.

## Findings

"Tried" means in a scratch copy. The numbers of lines are those of the reviewed commits.

1. **What holds can be written under what the rule asks** (`internal/result/digits.go:44-69`).
   - The miss was guarded, "+9.9%" and never "+10%", and what holds was not. With 10% asked, from 95.4 to 85.6% the levels were 95 and 86 and the claim "−9 points", where a tenth of 95 is 9.5. With 3.3% asked, from 1000 to 1034 ms was "+3%". With 4.5 points asked, from 12.5 to 17% was "+4 points", in a sentence that would end "the difference is 4.5 points or more".
   - The other way too: from 49.4 to 50.5% was "+2 points", where 1.1 were measured.
   - It breaks the page that says it: its own figures deny its verdict. The signed reading has the same fault. No signed or published answer meets it.
   - Fix: one condition for both sides. The difference, as who subtracts the written levels finds it, stands on the side of the percent and of the `least` where it was measured, or the levels take one decimal more, or the result is refused with the number of decimals to write. Of points the decimals also grow until they round to the true ones; that alone refuses nothing.
   - A share is held to its percent as it is said, and points and a unit with one decimal more. The first round of this fix missed that: from 94.4 to 84.6% was still "−9 points", 9.6%. Its own faults found it.
   - Important. Reproduced. Found by the author and by critic A.

2. **Some honest results can never be judged, and the refusal says a way out that is none** (`digits.go:98`).
   - 10, 11, 11 against 12, 12, 12, by the mean, are 12.5% apart, and it rounds to 13. The levels in thirds always give a hair less, so 12. "Write the runs in a smaller unit" does not help: a thousand and a million times larger they were refused too, and so was each number of `digits`.
   - 43 of 36,000 random comparisons of means of whole numbers ended there.
   - Fix, decided: where the levels give the share with one decimal and not without, it is written with it, "+12.5%", from 10.67 to 12.00. Tried after it: of 36,000 none is refused with no way out, and each refusal, obeyed once, is enough.
   - Important. Reproduced. Found by critic B.
   - Question: the half of a percent, (a) one decimal where the whole one is not found, or (b) the refusal with a true message and the limit as an open point. ADR 0111 is the user's.
   - Answer: (a), by `manager-sessioni-claude` on the user's delegation, 2026-12-25. ADR 0111 already foresees the decimal, in "+9.9%", and is not touched: the addition stands in `.ai-docs/topics/design/data.md`, "The contract", and among what the user confirms before 1.0.0. Its conditions are met: the decimal shows only where the whole one is not found, a test holds the published and the signed answers as they were, and the advice that is left was tried.

3. **Something measured can be written "0"** (`digits.go:73-93`).
   - With `digits` 0, a level of 0.4 ms was "0", beside 120, and "+120 ms" held. With none typed, a mean of 0.003 was "0" too. A pair had this guard, and things and outcomes did not.
   - Fix: a level, and a run of an outcome or of a pair, that is something and is written as none is refused with the digits that show it.
   - Important. Reproduced. Found by critic A.

4. **A trend that claims nothing gets no decimals** (`digits.go:143-153`).
   - Values of 4.31, 4.62 and 3.9 had 0 decimals, where the signed reading gives 2. The sentence of its extremes would say "4 to 5". The report of the piece said that such a trend agrees "figure by figure": of the decimals it was not true.
   - Fix: where nothing is claimed the values stand for the levels. The row of the signed ice with no claims asks for the digits now.
   - Important. Reproduced. Found by critic A.

5. **An outcome with no `digits` is refused where they can be computed** (`digits.go:147-151`).
   - Runs of 20, 20.05, 20.1, 20.3, 20.35 and 20.4 fall in two groups and were told "write 1". The schema says of `digits` "left out, they are computed".
   - Fix: an outcome takes one decimal more at a time, as the others.
   - Important. Reproduced. Found by critic B.

6. **No doc for the public says that a result can be refused for its decimals** (`README.md`, "A result as data"; `results/result.schema.json:376`).
   - Means of 1, 1, 2 and of 2, 2, 3 are told "write 2". Whoever writes a result met it without a word before.
   - Fix: `README.md` says what `digits` is, when it is refused and what to do, and names it among what the schema does not see. The schema says it too.
   - Important. Verified. Found by both critics.

7. **No test judges the examples of the contract** (`results/`).
   - The tests there read each example and stopped. The example of the trend said a false "most" once (`.ai-docs/reports/reviews/2026-12-25-result-trend.md`, finding 1), and nothing would have seen it again.
   - Fix: `TestReaderJudgesEachExample` wants the verdict of each. An example added with none fails.
   - Important. Verified. Found by the author.

8. **Twenty-one faults that every test passes** (`testdata/verdicts.jsonl`).
   - The worst: 10% taken of the smaller level, so that a fall of 9.9% holds; "most" let in by a tie in percent alone, or where the first claim does not hold; the percent of a trend forgotten beside a `least`; a trend that falls and touches its start, which held; the third claim left out of the decimals.
   - Three of them are lines of piece 5 that only the third verdict of a trend reads. The script of the faults had run on the lines that 5b adds, and not on those that it makes work harder.
   - Fix: a row for each, on both sides of each limit, for a rise and a fall. The script of this review reads the lines of both pieces, whole.
   - Important. Reproduced. Found by critic B.

9. **The advice for a false "most" may go round in a circle** (`ends.go:53-57`).
   - From 10 to 20 and from 100 to 150, one leads in percent and the other in the unit. "Claim first the series that changes most, in the unit and in percent" was refused again, the other way round.
   - Fix: "leave it out, or claim first the series that changes most, if one does both". `README.md` says it too, and that against a series that starts from none the unit alone is asked.
   - Minor. Reproduced. Found by critic A.

10. **Names and comments** (`judge.go:17`, `judge.go:40-60`; `ends.go:34`; `says_test.go:24`). Minor. Verified.
    - `ErrDigits` spoke of "the difference that holds" also of a miss, of a pair and of an outcome. It is "digits that hide what was measured". Found by critic A.
    - The comments of `Group` and `Reading` say now that the runs of a pair are differences, and which groups a verdict compares. Found by critic A.
    - Comments cut in the middle by the formatter, and lines of the docs left unwrapped. Found by the author and by both critics.

11. **"What no test holds" was not true** (`.ai-docs/code/internal/result.md`). It lists what passes every test, and none of the 21 was there. It is written again from the round of faults of this review. Minor. Reproduced. Found by critic B.

### Not taken

- The "Confirmation" of ADRs 0110, 0111 and 0112 still says "None in the project yet", while their "Details" names the test (critic B, 6). It stays: of a signed ADR only the status and the line `Details:` change (`.ai-docs/README.md`, "Order"), and `.ai-docs/code/results.md` says it in the row "each".

### In the fixes, read by a third critic

12. **The decimal of a share showed too soon** (the corrected commit, `digits.go`, `share()` and the search for the digits).
    - The search stopped at the first decimals of the levels that gave the share with one. A miss from 90.6 to 95.6 ms, 5.52%, was "+5.5%" between levels of 91 and 96, where 90.6 and 95.6 give "+6%", as before the fixes. The answer to finding 2 says "only where the whole one is not found".
    - It would have met the next benchmark with a median of five runs. None of the 948 listed answers is one, and a row of the first fix held the fault as right.
    - Fix: the levels take more decimals while a share is not found whole, as points did. Of 27,000 random results, 188 are written with the decimal, and in none do more decimals of the levels, among those they can take, give the whole one. In 33 fewer would, with a level that loses a figure: the levels keep the decimals that they ask for themselves.
    - Blocking by the letter of the scale, as it went against a decision taken for the user. Reproduced. Found by critic C.

13. **A tenth between two small shares was refused with no way out** (the same, `finds()`).
    - 0.03, 0.03, 0.04% against 0.03, 0.03, 0.03%, by the mean, are exactly 10% apart, and at four decimals they give 9.9%. "Write the runs in a smaller unit" cannot be done of a share. The reviewed code had judged it.
    - Fix: at four decimals, the most that there are, points are held to the percent as a share is said. The refusal says "write 4", and it is judged.
    - Not taken: "or give another run" in the advice, for the counts. Of 9,000 random counts and 9,000 shares none ends in that refusal: a count is whole, and four decimals are enough for its means. The example of the critic was of 4.58 fragments.
    - Important. Reproduced. Found by critic C.

14. **More decimals could end in a refusal** (the same, the search for the digits).
    - Two means of 25 shares, 12.0 and 12.9%, hid nothing, but did not give the points to the whole percent. The search went on, and its last step hid them: "write 3". It was one in 150,000.
    - Fix: the search goes back to the last decimals that hide nothing.
    - Important, since the doc said that it refuses nothing. Reproduced. Found by critic C.

15. **Eight parts of the fixes that no row held:** a fall at a half, the last run of a pair, points in a trend and in a third thing, a `least` beside a larger percent and the other way round, a percent asked with two decimals, and an outcome with groups of an even number of runs. Fix: a row for each, on the faults of the critic. Important. Reproduced. Found by critic C.

16. **The example of the docs is refused as a reader would type it** (`.ai-docs/code/internal/result.md`, `.ai-docs/topics/design/data.md`). "+12.5%, from 10.67 to 12.00" needs `digits` 2, which the refusal asks for: the two say so now. The schema and `README.md` name each reason for a refusal of `digits`. Minor. Reproduced. Found by critic C.

### How the fixes were tried

- **A rule written apart.** `source/oracle.py` says what a result says from the doc of the path alone, in Python and in exact fractions, with no line of the code. It agrees with the code on every listed row of things and of trends, 1,155, and on 9,000 random results near the limits, a third of them trends, 984 refused: the same words, levels, signs and refusals. The answers of the code came from `source/dump_test.go.txt`, laid in the package of a copy.
- **What must not move.** The 881 published results, 856 when the same is counted once, and the 92 signed cases of things stand in two lists, with the answers that the code gave before the first fix. Every fix left each as it was, and `TestReadingSaysWhatIsListed` holds them.
- **The advice of each refusal, obeyed:** 27,000 random results near 10, 12.5 and 7.25%, a third of them counts, a third times and a third shares. Each one told how many decimals to write is judged with those. 18 times were told to take a smaller unit: a thousand times smaller each is judged, or told how many decimals.
- **The drafts of the next pieces** apply over the corrected ones but for one hunk of piece 7, a test, named in the row 7 of `.ai-docs/code/results.md`. With all laid, what falls is what that table names already: six signed answers that quote words of a refusal, and a trend with no claims, which piece 7 must refuse.

### The faults that no test sees

`source/faults.py`, over the lines of both pieces: 1,355 faults, of which 420 do not build and 29 were seen by no test. The whole round is in `source/faults.txt`.

- Two of the 29 stood on lines that finding 14 and finding 13 had just written. Each has a row now, and planted again, at the end of the same file, a test sees both. The round was not run whole again: no line of code changed after it, only those two rows.
- One loses something: a trend that keeps of a series its name alone. `.ai-docs/code/internal/result.md`, "What no test holds", names it.
- The other 26 change nothing that a reader can see, and the same place names their classes.
- Two at once, among those that pass alone: 154 pairs, of which one does not build and 153 pass. No pair is seen where each alone is not.

### Lines to read

| | As read | Now | Why |
| --- | --- | --- | --- |
| Piece 5 | 958 | 987 | findings 1, 2, 3, 5, 12, 13 and 14; one test joined to another, which reads the same rows |
| Piece 5b | 163 | 215 | findings 4, 7, 9 and 10, and the rows of trends |

Data is not counted: 856 published rows and 92 signed ones, in piece 5.

### Proposals

Both go to the one work on the skills, where the user is asked: the manager keeps the list. Nothing in the skills changed here.

| Proposal | Why |
| --- | --- |
| P7, in `.claude/skills/revisiona/checklist.md`, "Tests": "A guard on one side of a limit has its mirror: what does not reach it is never written as if it did, and what reaches it never as if it fell short." | finding 1 |
| P8, in `.claude/skills/implementa/SKILL.md`, "Write and prove": "When a piece raises how many items older code meets, the script of the faults runs on the older lines too." | finding 8 |

## The two pull requests

Piece 5 first, then 5b over it. The reports of the implementation are photos of their day: these texts and counts take the place of theirs.

- **5, `feat(armorer): judge the difference of a result`.** 987 lines to read, and 1,365 of data. This report and its folder are in it, as in the pull requests before.
  - Summary: "Judge the difference of a measured result by the rule of its study: whether it holds, how it is written, and with how many decimals."
  - Changes: "The numbers are exact fractions, so 10% holds at every scale. What is written stands on the side of the rule where it was measured: a miss of 9.96% is '+9.96%' and never '+10%', and from 94.4 to 84.6% the levels keep their decimal. A share has a decimal only where no levels give it whole, '+12.5%'. A result whose `digits` hide what was measured is refused, with the number to write. Listed cases hold each verdict, both sides of each limit, and the answers of the 881 published results. A trend is refused by name until the next one."
  - Reason: "Every sentence, image and page of a result starts from one verdict, so that none says more than its runs do. No program calls it yet: it goes back with a revert."
- **5b, `feat(armorer): judge what a trend claims`.** 215 lines to read.
  - Summary: "Judge what a trend claims: each series that it names is compared with itself, the level of its last values against that of its first ones, by the rule of the study."
  - Changes: "A trend that says its first series changes most is refused when another changes as much, in the unit or in percent. With no claims it has no verdict, and its values give the decimals. A test judges each example of the contract. `README.md` no longer says that nobody checks a claim of most."
  - Reason: "A false 'most' was read and seen by nobody. No program calls it yet: it goes back with a revert."

## Doors

None is one-way today. The members and the rules of the schema become one at 1.0.0, with the plan of ADR 0118. The schema takes what it took: the description of `digits` and of `most` changed. The user's yes on the decimal of a share is due before that, an open point of `.ai-docs/topics/design/data.md`.

Blast radius: this repository. No program calls the reader and nothing draws a result. Each piece goes back with a revert, the second first.

## Since the last review

First review of the verdict. `.ai-docs/reports/reviews/2026-12-25-result-trend.md` read the contract of a trend before it, and asked for 5b. What it asked is done: the false "most" is refused, the title speaks of the first series claimed while the node stands on the one that holds, and a trend with no claims has a row. Its finding 1, an example that nobody judged, came back as a class: finding 7 closes it.

## Checks

- **The fast checks and the unit tests** on the corrected commits, over the default branch: all passed, on each of the two commits: `task check` and `task test:unit`.
- **What the default branch gained** since: #325, #339 and #338, of monados and of its pipeline. Nothing there decides on this work.

## Independent critique

- Level: full, because the schema is a published interface.
- Critic: `.claude/agents/critic.md`, three times: A with the first half of the checklist, B with the second, on the pieces as they were; C on the fixes.
- Count A: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 211,971 tokens, 4.6 minutes.
- Count B: 7 findings: 6 accepted, 1 rejected, 0 to decide; 0 withdrawn. Cost: 185,016 tokens, 10 minutes.
- Count C: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 144,588 tokens, 10 minutes.
- Author: findings 1 and 7, written before any reply; after them the case in points of finding 1, seen by the round of faults, which C read already mended.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-result-verdict/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 4 | its input rerun; `result.mjs` | `held:` `.claude/skills/implementa/SKILL.md`, "give each check one input of the size, place and kind it meets in real use" |
| A2 | Accepted: finding 1 | its three rows rerun | `bar:` P7 |
| A3 | Accepted: finding 3 | rerun, and with no `digits` typed | `held:` the same skill, "Its fixtures … stand on both sides of each limit and sign it compares" |
| A4 | Accepted: finding 6 | `README.md` searched | `held:` `.claude/skills/revisiona/checklist.md`, "A limit that a design accepts, and that whoever uses the system can meet, is written in the doc they read" |
| A5 | Accepted: finding 1 | rerun | `bar:` P7 |
| A6 | Accepted: finding 9 | rerun, in both orders | |
| A7 | Accepted: finding 10 | read | |
| A8 | Accepted: finding 10 | read, with the drafts of 7 and 8 | |
| A9 | Accepted: finding 10 | read | |
| B1 | Accepted: finding 8 | each of the 21 planted again on the corrected code: seen, but one that changes nothing a verdict says, named in "What no test holds" | `bar:` P8 |
| B2 | Accepted: finding 2 | rerun, a thousand and a million times larger | `work:` the arithmetic of a half between levels that never end |
| B3 | Accepted: finding 5 | rerun | `held:` `.claude/skills/implementa/SKILL.md`, "A rule written in two places is whole in both" |
| B4 | Accepted: finding 6 | as A4 | as A4 |
| B5 | Accepted: finding 11 | read | `bar:` P8 |
| B6 | Rejected | `.ai-docs/README.md`, "Order"; the row "each" of `.ai-docs/code/results.md` | |
| B7 | Accepted: finding 10 | read | |
| C1 | Accepted: finding 12 | its three rows rerun, on both commits; 27,000 random results | `held:` `.claude/skills/implementa/SKILL.md`, "A check whose code changes: run the old and the new on the same faults". The rung above: the two lists of answers, which stay |
| C2 | Accepted: finding 13, but for one line of its advice | its six cases rerun; 18,000 counts and shares | `held:` the same line |
| C3 | Accepted: finding 14 | rerun | `work:` one in 150,000, by a search that no other code has |
| C4 | Accepted: finding 15 | each of its faults planted again: seen | `held:` the same skill, "change or delete alone each value, condition and message of the code written" |
| C5 | Accepted: finding 16 | rerun | |

### Rebuttal

B6 alone was rejected, on a rule of the project that its brief did not name. It is minor: no rebuttal was asked.

## Sources

Read on 2026-12-25.

- The two commits, whole; the two reports of the implementation; the review of a trend; the design, "Plan" and "Tests", and its drafts from 5 on; ADRs 0110, 0111, 0112, 0118 and 0119; `.ai-docs/principles.md`, `.ai-docs/critique.md` and the checklist.
- The reading that the user signed, `source/src/result.mjs` and `cases.json` of `.ai-docs/reports/systems/2026-12-24-data-foundations-3/`, run on Node.js.
- The published results, `monados/benchmarks/results/`, at `5d48018c`.
- Go 1.27.5: `go doc math/big.Rat.FloatString`, "the last digit is rounded to nearest, with halves rounded away from zero", and `math/big.Rat.FloatPrec`.

Not verified: how a person takes the new refusals; the verdict of a result of more than 40 characters a number, which `Read` refuses. The Figma file was not read: this work takes nothing from it.
