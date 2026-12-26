<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the sentence of a result, 2026-12-25

- Skill: /revisiona
- Commit: `9071702d`, `feat(armorer): write the sentence of a page`, one commit over `e33efb66`, on the branch `feat/write-the-sentence-of-a-result`.
- Report of the author: `.ai-docs/reports/reviews/2026-12-25-implementation-result-sentence.md`.

Words used here: a *level* is the median or the mean of the runs of a thing. The *rule* of a study says how large a difference must be, as 10%. A difference *holds* when it reaches the rule, and is a *miss* when it does not. The *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run. The *signed* texts are those of the drawings and drafts that the user approved.

## Verdict

**Ready with fixes.** No verdict, direction or claim is wrong in 220,000 random results. But when a difference holds, the two values that the sentence prints can give less than the rule it says was met, and one form of this is new here. The fix is tried and applies: `2026-12-25-result-sentence/source/fix.diff`.

Level full, asked in the arguments. First review of this work.

## Findings

"Reproduced" means in a scratch copy. Findings 4, 5 and 8 are closed by this review, in the docs; the others wait for `/implementa`.

1. **With no `digits`, whole levels are accepted that miss the rule** (`internal/result/digits.go:185-187`).
   - Means of 21, 21, 21, 21, 20, 21 and of 23, 23, 23, rule 10%: "23 ms with two, 21 with one … It holds: the difference is 10% or more". Who subtracts finds 2/21, 9.5%; the measured one is 10.4%. The commit before refused it: "write 2". Two more that it refused: 3.1 and 2.8 (9.7%), 42 and 38 (9.5%).
   - Why: `setDigits()` now goes back to fewer decimals when more do not give the difference, and takes the first that `hides()` lets through. `strays()` sees the fault, and refuses nothing.
   - It breaks what `README.md` says of `digits`: a result is refused where they write a difference "on the other side of what the `rule` asks". "+20%" from 10 and 12, the reason of the change, is not touched by the fix.
   - Fix: that of finding 2, which covers it whole. Going back only to decimals that reach the rule, tried first, mends this form alone.
   - Important, not blocking: what the sentence claims is true of the runs, no design characteristic is broken, and no program prints it yet. Reproduced. Found by me and by critic B.

2. **A share that holds is compared with the rule with half a percent of slack, whatever the rule** (`digits.go:78`, `finest()`).
   - Rule 1%, 198.5 against 200.49, `digits` 0: "200 ms with two, 199 with one … 1% or more". It is 0.5%. With no `digits`, 1.57 and 1.58 under the same rule are 0.6%.
   - Older than this work, but this sentence is the first text that says the rule beside the two values.
   - Fix, by the two answers below: the share of the two written levels must read as the percent of the rule in the decimals of that percent, one at least, as points and units already do. Where other decimals would do, the result is refused. Where none would, as 66.7 and 73.3, it stays, and the sentence says so.
   - Tried: of 36,040 results near the limit 114 more are refused, and 17 of 57,925 others. The 856 published results and the 73 signed ones do not change.
   - Important. Reproduced. Found by me and by both critics.
   - Question 1: how strict? (a) as above; (b) only the form that is new here; (c) leave it. Answer: **(a)**, by `manager-sessioni-claude` on the user's delegation, 2026-12-25.
   - Question 2, which the author asked too: what does the sentence say of the few that stay? (a) "10% or more before rounding", only where the two written levels give less than the rule; (b) "10% or more". Answer: **(a)**, by the same. The user confirms the two words before 1.0.0.
   - One thing the answer took for granted is not so. It says that the same case cannot exist in points or in the unit, since the result is refused there. That is true of a `least`, and two rows of the fix hold it. Under a percent it exists: 18.1% and 20.1% are 2.0 points, and a tenth of 20.1 is 2.01, which reads as 10.0% and is kept by answer 1. So the two words stand there too, with a row for points and one for the unit.

3. **The general test cannot see findings 1 and 2** (`results/levels_test.go:369-373`, `slack()`).
   - It allows half a percent wherever the claim ends in "%", as the code does. The random sentences of the next pull request would pass them too.
   - Fix: that slack only where no decimals write two levels that reach the rule. Tried on the code of now, the general test is red by itself in 6 rounds of 8. On the fixed code 30 rounds are green, 240,000 results.
   - Important. Reproduced. Found by critic B.

4. **Where nothing is claimed, the two values can show a difference that was not measured** (`digits.go`, `hides()` and `strays()`).
   - The RAM of the kernel tables, 27.33 and 27.59 MiB, is published: "28 MiB with two, 27 with one. One run of each, so nothing is claimed." It reads as 3.7%, and 0.95% was measured. Of the 608 published comparisons that claim nothing, 43 are written one percent of the first level or more away from what was measured. The other way too: 49.41 and 48.9 are both 49.
   - Important. Reproduced. Found by critic A, and by critic B for two values that print alike.
   - Question 3: (a) an open point for the piece of the published results, since one more decimal changes published levels and signed drawings; (b) correct it now. Answer: **(a)**, by `manager-sessioni-claude` on the user's delegation, 2026-12-25.
   - Closed here: `.ai-docs/code/internal/result.md`, "Open points", with the figures and what to try. The row of piece 10 in `.ai-docs/code/results.md` starts with it. The check that settles it is `source/published.py.txt`, which must count none, or those that piece 10 accepts by name.

5. **The list of what the user confirms before 1.0.0 did not name the words of the sentence** (`.ai-docs/topics/design/data.md`, "Open points").
   - Closed here: the list names them, and sends to the table below.
   - Important. Verified. Found by critic A.

6. **"Write N" does not always say the fewest decimals that do** (`digits.go:119-125`, `hidden()`).
   - It starts from the `digits` typed and only goes up. In 6,113 refusals the number always works, but in 80 a smaller one does too: 151.636 against 132.682 with `digits` 2 says "write 3", and 1 does.
   - Fix, asked by `manager-sessioni-claude` with answer 1: look from 0. In 6,115 refusals none has a smaller one then. Three rows of `verdicts.jsonl` held the larger number and change.
   - It can say "write 0" where the reader by itself never goes so low, as for 4.03 and 6.07. That is right: 6 and 4 are "+50%", and a person chooses it.
   - Minor. Reproduced. Found by me, from the question of `manager-sessioni-claude`.

7. **"Passes" is still in the refusal of a trend** (`internal/result/trend.go:104`): "a claim holds only where no value of one end passes one of the other". The schema and `README.md` say "reaches" now, because two equal values mix. Fix: "reaches". Minor. Verified. Found by both critics.

8. **`data.md` promised more than the code does:** "where none of those does and whole levels do, they are whole". The levels stop at the decimals of the least one. Closed here: the line says it. Minor. Reproduced. Found by critic A.

9. **Two refusals leave who publishes with a question** (`internal/result/page.go:308-313`).
   - A yes or a no: the line explains and gives nothing to do. Fix: end it with "leave the sentence out: the result is a row of a table".
   - No `phrase`: "add it: what was measured, as it follows the claim" has no example, and `README.md` never says what `phrase` is for. Eight of the sixteen refusals are this one. Fix: `, as "in the load"` in the refusal, and one line in `README.md`: what it is, and that no sentence is written without it.
   - Minor. Reproduced. Found by critic A.

10. **Two forms make a reader stumble** (`page.go`).
    - "Only one run of one and of two" can read as one run shared. Fix: "Only one run each of one and two".
    - "From 5 to 5 ms" and "from +2 to +2", where all are equal. Fix: "each 5 ms", "each +2".
    - "The difference is 10% of 0 ms or more", from none, asks nothing. Kept: it is true, and the author and `manager-sessioni-claude` had already kept it.
    - Minor. Reproduced. Found by critic A, the second by me too.

11. **The capital at the start can change a unit or a name** (`page.go:357`, `upper()`): "mW drawn at rest" becomes "MW drawn at rest", milliwatts read as megawatts, and "eMMC" becomes "EMMC". Fix: leave the first word as it is when it holds a capital already, with a row for each. Minor. Reproduced. Found by both critics.

12. **`reason()` answers "It holds." for a result that is missing or of one run** (`page.go:106`). Nothing reaches it today. If the order of the calls changes, a thing with no runs holds: a fallback on the false side (principle 11). Fix: take the two out of that case, and let no reason come back empty. Minor. Reproduced. Found by critic B.

### The questions asked of this review

1. **Do the true values and the written ones ever answer differently, and the sentence say the wrong one?** The verdict never does: 60,000 results of mine, 40,000 of critic A and 120,000 of critic B, near the limit, with zeros, shares, medians, means, typed `digits` and three things, each worked out again with exact fractions. No verdict, sign or level was wrong, and no miss was written as met. Values under zero, and a unit that holds `%` with other words, are refused at the entrance. What fails is the other side, findings 1 and 2: the verdict is true, and the two values beside it deny it.
2. **Are the six corrections truer than the signed texts?** Yes, all six, worked out again from the data, and none changes what holds, which thing, or its direction. In one the size that is said moves, from 4 to 4.365 GiB, which is what the two values of that sentence give. The seven forms with no signed example are what a reader expects, but for the one of finding 10.
3. **Is each of the sixteen refusals clear?** The advice was followed on all sixteen. Fifteen then give a sentence. The sixteenth is the yes or no, which has none, and whose line does not say so (finding 9).

| Refused now | Results | Is it clear? |
| --- | --- | --- |
| no `phrase` | D28, S10, S12, S17, S18, S20, S43, S45 | It works. It needs an example: finding 9 |
| the words leave the unit out | S4, S33, S40, S41, S44 | Yes, and both ways that it offers work |
| `digits` that hide what was measured | S2 | Yes: "write 1" gives 4.7 and 9.0, "−48%", where 5 and 9 give 44% |
| two things with one name | S19 | Yes. `/things/2/short` counts from 0, so it is the third |
| a yes or a no | S3 | It says why, and not what to do: finding 9 |

D is a row of the draft of the design, and S one of its canvases, in their order. The first group, S3 and S19 are the ten that the signed answers refuse too.

## The words for the user to confirm

**Whole, for the yes before 1.0.0.** Of 73 signed results 32 are the same word for word, 25 changed, and 16 are refused, counted again here. Each one that changed or is refused, with its data, stands in `2026-12-25-result-sentence/source/signed.txt`. A result can be in more than one row.

| # | Signed | New | Why | Signed results |
| --- | --- | --- | --- | --- |
| 1 | "6.0 ms with two, 1.5 with one. Medians of 2 runs and of 3." | "… Medians of 3 runs and of 2." | `two` stands first and has the 3 runs: each number stood for the wrong thing | 18 |
| 2 | "no run of one passes a run of the other" | "no run of one reaches a run of the other" | two equal runs do not pass each other, and the rule counts them as mixed | 10 |
| 3 | "6.635 GiB with two, 11.000 with one. … 4 GiB, and the rule asks 5 GiB." | "… 4.365 GiB, …" | 11 less 6.635 is 4.365 | 3 |
| 4 | "+4.9 s" in the table of the clock | "+4.93 s" | from 0.30 to 5.23 it is 4.93 | the clock |
| 5 | "10.00% with two, 9.00 with one" | "10.00% with two, 9.00% with one" | "9.00" alone does not read as a share | 1 |
| 6 | "1.0 ms with one, 2.5 ms with two. No result with three" | "1.0 ms with one, 2.5 with two. …" | the unit stands beside the first value alone, as in every other signed sentence | 2 |

Forms with no signed example. "Draft" is what the draft of the design wrote:

| # | Draft | New | Why |
| --- | --- | --- | --- |
| 7 | "+1 points" | "+1 point" | one is not many |
| 8 | "It does not hold: 0%, and the rule asks 10%." | "It does not hold: the two means are equal." | from none to none it would ask a tenth of nothing |
| 9 | "12 ms, and the rule asks 150%" | "12 ms, and the rule asks 150% of 10 ms" | milliseconds cannot be compared with a percent alone |
| 10 | nothing, where the result has a `basis` and one thing has a single run | "Only one run of one, so nothing is claimed." | the reader took it for a finding |
| 11 | "One run of each", of three things with 1, 1 and 3 runs | "Only one run of one and of two"; "Only one run each of one and two" with finding 10 | the third has three runs |
| 12 | "+2%, the median of 3 pairs", of shares | "+2 points, …" | the difference of two shares is in points (ADR 0111) |
| 13 | "the median of one pair, from +2 to +2" | "one pair" | the median of one says nothing, and neither does its span |

This review adds four, which the table of the author does not have:

| # | Before | New | Why |
| --- | --- | --- | --- |
| 14 | "the difference is 10% or more", from none, in the draft | "the difference is 10% of 0 ms or more" | it says what the percent is a part of |
| 15 | a pair whose difference is none, "0", in the draft | "0.0", with the decimals of the others | the values of one list have the same decimals |
| 16 | "the difference is 10% or more", of 66.7 and 73.3 | "the difference is 10% or more before rounding" | the two written values give 9.9%. **It comes with finding 2** |
| 17 | "from 5 to 5 ms", "from +2 to +2" | "each 5 ms", "each +2" | a span of one value is none. **It comes with finding 10** |

## Doors

Two-way, all: no program calls the reader, no release holds the contract, and a revert loses nothing. **From 1.0.0 the words of the sentence and of the schema are a one-way door:** its plan is the table above, with the yes of the user before it.

ADRs 0114 and 0115 keep their `PENDING`: they are on the default branch, where only the status and the `Details:` line change (`.ai-docs/README.md`, "Order").

## Since the last review

`.ai-docs/reports/reviews/2026-12-25-result-verdict.md` read the verdict of a result. Its finding 1, "what holds can be written under what the rule asks", was fixed for points and units, and left a share "held to its percent as it is said". That is what finding 2 closes. Its finding C1 was, as finding 1 here, a change that let through what the code before refused.

`.ai-docs/reports/reviews/2026-12-25-implementation-result-limits.md` decided that 9.96% reads as 10.0. It stands, and finding 2 brings a share under the same rule.

## Checks

- The fast checks: exit 0. The unit tests: exit 0, on the commit under review.
- With `fix.diff`, in a scratch copy: the tests of `internal/result` and of `results` are green, and so are 30 more rounds of the general test.
- The rows and the tests of `fix.diff` on the code of now: eight rows red, two results of `found.jsonl` red, and the general test red in 6 rounds of 8. The two rows of a `least` are green on both, as they should: they hold what the code already does.
- "Before rounding" on 60,000 results: said 184 times, each where the two written values give less than the rule, and never left out where they do. The largest shortfall is 0.09 points of a percent.
- Not run here, left to `/implementa`: the lint of `fix.diff`.
- The default branch, fetched before the verdict at `9d6a26f8`, gained nothing in `armorer/`. The fix of the limits, `e33efb66`, is pull request 373 and still open: this work ships after it.

**For `/implementa`, with findings 1 to 3:** `fix.diff` holds the code, ten new rows and three changed ones. The two examples of finding 1 and 2 and the two means that never end are in `found.jsonl`, which each run reads. Still to write: the lines of `.ai-docs/code/internal/result.md` on how a share is held, those of `.ai-docs/code/results.md` on the slack of the general test, and, in what `README.md` says of `digits`, the means that no decimals write. **The next pull request,** the random sentences, must read "before rounding" both ways: said where the two values give less than the rule, and only there.

## Independent critique

- Level: full, as asked in the arguments: it decides what a page will claim.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist.
- Count A: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 200,406 tokens, 3.9 minutes.
- Count B: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 152,351 tokens, 5.0 minutes.
- Reply A arrived before my findings were written into a draft of this report. My search had already found findings 1 and 2.

### Brief

Whole in `2026-12-25-result-sentence/critique.md`, "Brief A" and "Brief B".

### Reply

Whole in the same file, "Reply A" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 4, an open point that `source/published.py.txt` settles | the sentence of the published RAM printed again; the 608 published comparisons counted | `held:` `.claude/skills/implementa/SKILL.md`, "give each check one input of the size, place and kind it meets in real use": the sentence was read on listed cases, not on the published ones |
| A2 | Accepted: findings 1 and 2 | its rows rerun: 9.99% in points, 4.87% of 5% | as B1 and B2 |
| A3 | Accepted: finding 5 | `data.md` read: no word of the sentence in the list | `held:` `.ai-docs/README.md`, "what it found and still holds goes to the docs" |
| A4 | Accepted: finding 7 | `trend.go:104` read | |
| A5 | Accepted: finding 8 | 4.0, 4.0, 4.1 and 6.0, 6.1, 6.1 rerun: "write 3" | |
| A6 | Accepted: finding 9 | rerun | |
| A7 | Accepted: finding 9 | `README.md` read: four lines name `phrase`, none says what it is for | |
| A8 | Accepted: finding 10; "10% of 0 ms" is kept, and is row 14 of the words | rerun | |
| A9 | Accepted: finding 11 | rerun | |
| B1 | Accepted: finding 1 | rerun on both commits: refused by `e33efb66`, printed by `9071702d` | `held:` `.claude/skills/implementa/SKILL.md`, "A check whose code changes: run the old and the new on the same faults". C1 of the review of the verdict held the same line, so the next rung is asked. It is a test, and finding 3 is it: the general test is red on this class by itself |
| B2 | Accepted: finding 2 | rerun: 0.50% and 0.63% of a rule of 1% | `held:` the same file, "Replace each with a near one too, narrower and wider": the slack was never tried with a small rule. The rung above is the same test |
| B3 | Accepted: finding 3 | `slack()` read; narrowed, it is red on the code of now | `bar:` the line that the author proposed in "To decide" of the report of this work, "A test that works it out by the rule of the code passes the same mistake". It still waits for the yes of the user, and this is its second case |
| B4 | Accepted: finding 2, the case of points | rerun: 2.0 and 2.01 | |
| B5 | Accepted: finding 7 | as A4 | |
| B6 | Accepted: finding 11 | rerun | |
| B7 | Accepted: finding 12 | `page.go:106` read, and its callers | |
| B8 | Accepted: finding 4 | among the published ones, 49.41 and 48.9 | |

### Rebuttal

None: nothing was rejected.

### Proposals

No new line for a skill. The one of the author waits for the user, and B3 is one more reason for it.

## Sources

Read on 2026-12-25:

- The diff `e33efb66..9071702d`, whole, with `internal/result/`, `results/`, their docs, `README.md`, the design and its draft `source/7-sentence.diff`; ADRs 0110, 0111, 0114, 0115 and 0118; `.ai-docs/topics/design/data.md`; the reports named above.
- The published results as `internal/result/testdata/published.jsonl` holds them, 856.
- Personal Brand → Main, through the Figma MCP, read only: Strategic Foundations `596:198` and the cards of the colours `579:1150`. The voice that it asks for is the one of the sentence, and nothing in it differs from the docs.
- Tools: Go 1.27.5, `task` and Python 3, from the machine. `source/search.py.txt` makes and reads the random results, `source/least.py.txt` tries each "write N", and `source/lab_test.go.txt`, put in `internal/result/`, prints what a file of results says.
- No option of a dependency joins: nothing was read for one.

Not verified:

- How the sentence looks on a page: it has no drawing yet.
- The random sentences of the next pull request, on the fixed code: that work reads them.
