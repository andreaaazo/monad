<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the sentence of a result, 2026-12-25

- Skill: /implementa
- Commit: `feat(armorer): write the sentence of a page`, on the branch `feat/write-the-sentence-of-a-result`, over `fix(armorer): take the decimals at the limit of a rule`, which is not on main yet.
- Answers: piece 7 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, and the row "7, the sentence" of `.ai-docs/code/results.md`.

Words used here: a *level* is the median or the mean of the runs of a thing. A *miss* is a difference that is less than the rule of the study asks. The *signed* texts are those of the signed drawings and of the drafts of the design, which the user approved. The *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run.

## Agreed

- Piece 7: what a page writes under the claim of a result, `Sentence()`, and the same for a page with no foot, `SentenceAlone()`.
- Level: full, asked by the user in the arguments: it decides what a page will claim.
- `manager-sessioni-claude` answers for the user by delegation. Decided there, the first three before the work:
  1. "passes" is "reaches" in the schema and in `README.md`, since two equal runs mix.
  2. A trend is refused by name, with a case: its words come with its drawing.
  3. The mean of 10, 10, 10, 11 against that of 12, 12, 12, 13 was left to this work, below.
  4. The words that differ from the signed ones stay, each in the table below, and the user confirms them before 1.0.0.
- **It comes in two pull requests,** since the whole is over 1,000 lines. This one has the sentence, held by its listed cases: 554 lines added and 46 removed outside `.ai-docs/`, of which 438 and 28 are the code of the reader. The next, `test/read-the-sentences-of-random-results`, reads the sentences of random results; it is written, and waits for this one.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. The two sentences, for a difference, a result that is missing, one run, one thing alone, an outcome and pairs | `internal/result/page.go` | each form is a row of `testdata/sentences.jsonl`, and each part of it alone |
| 2 | Done. A trend and the answers are refused by name, `ErrSentence`; a result with no `phrase`, `ErrPhrase` | the same | a row for each, with the refusal whole |
| 3 | Done. A miss is the difference of the two levels as they are written | `digits.go`, `gives()` | "too little, and under the percent of the level that is written"; the clock of the signed drawings |
| 4 | Done. A mean of whole runs takes whole levels where its decimals do not say the difference | `digits.go`, `setDigits()` | "a rise that whole levels say, where their decimals hide it" |
| 5 | Done. What holds takes one more decimal where the two levels read as less than the rule asks | `digits.go`, `strays()` | "holds, by two values that say it" |
| 6 | Done. A miss is held to the part of the rule that its sentence says, the one that asks more | `digits.go`, `misses()` | "too little, by decimals typed that say the part that asks more is met"; `found.jsonl`, red before and green after |
| 7 | Done. One point is "1 point" | `claim.go`, `apart()` | rows of the three lists |
| 8 | Done. "Reaches" in `rule/apart` of the schema and in `README.md` | `results/result.schema.json`, `README.md` | read |
| 9 | Done. Two reds by chance of the test alone: the way out that it tries is a unit a thousand times smaller, and then a million, which the fix of the limits left open; and a miss is less than a percent of the level as it is written, not as it was measured | `results/levels_test.go`, `obeyed()`; `scan_test.go`, `isLess()` | a result for each in `found.jsonl`: red before, green after |
| 10 | Done. The docs of the two folders, ADRs 0114 and 0115 (their `Details:` name the test), the overview, `CLAUDE.md` and `AGENTS.md` | `.ai-docs/` | read |

Doors: two-way. No program calls the reader. The words of the schema are part of the contract, one-way from 1.0.0.

**The mean of whole runs, and why.** 10, 10, 10, 11 and 12, 12, 12, 13 have the means 10.25 and 12.25. With one decimal, the most that the levels take by themselves, who subtracts finds 19%, so the reader refused the result and asked for the `digits` 2, which give 20%. Chosen: it writes 10 and 12, "+20%", which anybody can check in their head and which is true. Not chosen: to refuse and ask for two decimals, which is true too, and which nobody understands without the rule. It never goes under the decimals of the least level, so a small level is never written as another number.

## The words that differ from the signed ones

Each signed result was read again by the code of now, with the same data: 73 of them, 28 of the draft of this piece and 45 of the canvases. **32 are the same, word for word. 25 changed, each for a row of this table. 16 are refused: 10 of them the signed answers refuse too, and 6 are under the tables.** A result can be in more than one row.

| # | Signed | New | Why | Signed results |
| --- | --- | --- | --- | --- |
| 1 | "6.0 ms with two, 1.5 with one. Medians of 2 runs and of 3." | "… Medians of 3 runs and of 2." | `two` stands first and has the 3 runs. The numbers were in the other order, so each stood for the wrong thing | 18 |
| 2 | "no run of one passes a run of the other" | "no run of one reaches a run of the other" | two equal runs do not pass each other, and the rule counts them as mixed | 10 |
| 3 | "6.635 GiB with two, 11.000 with one. … It does not hold: 4 GiB, and the rule asks 5 GiB." | "… It does not hold: 4.365 GiB, …" | who subtracts the two values of the same sentence finds 4.365. The signed one rounded by itself | 3 |
| 4 | "+4.9 s" in the table of the clock | "+4.93 s" | the same: from 0.30 to 5.23 it is 4.93 | the clock |
| 5 | "10.00% with two, 9.00 with one" | "10.00% with two, 9.00% with one" | "9.00" alone does not read as a share | 1 |
| 6 | "1.0 ms with one, 2.5 ms with two. No result with three" | "1.0 ms with one, 2.5 with two. …" | the unit stands beside the first value alone, as in every other signed sentence | 2 |

What the draft wrote in forms that no signed result has, read in its code:

| # | Draft | New | Why |
| --- | --- | --- | --- |
| 7 | "+1 points" | "+1 point" | one is not many |
| 8 | "It does not hold: 0%, and the rule asks 10%." | "It does not hold: the two means are equal." | from none to none it would ask a tenth of nothing |
| 9 | "12 ms, and the rule asks 150%" | "12 ms, and the rule asks 150% of 10 ms" | milliseconds cannot be compared with a percent alone |
| 10 | nothing, where the result has a `basis` and one thing alone has a single run | "Only one run of one, so nothing is claimed." | the reader took it for a finding |
| 11 | "One run of each", of three things with 1, 1 and 3 runs | "Only one run of one and of two" | the third has three runs |
| 12 | "+2%, the median of 3 pairs", of shares | "+2 points, …" | the difference of two shares is in points (ADR 0111) |
| 13 | "the median of one pair, from +2 to +2" | "one pair" | the median of one says nothing, and neither does its span |

**Six signed results are refused now, for what other pieces decided,** and not for the sentence: five whose words have no unit where the contract asks one, and one whose typed `digits` do not say its difference, 5 and 9 for "−48%", which the design already lists.

**The voice.** Strategic Foundations `596:198` of Personal Brand → Main was read before the work, on 2026-12-25. Its five principles, "Precision Before Spectacle" to "Evidence Over Decoration", ask for what the sentence does: the two values, how many runs, the conditions, and why it holds or not, in numbers that the reader can check. No adjective, no praise. The type specimens and the old frame were not opened.

## Mutation trial

A subagent in its own copy, told what the script already does. **It made six faults and three survived; all six are red now,** each planted again on the finished piece by `source/faults.py`, with three more of the author. Its brief and its reply are whole in `2026-12-25-implementation-result-sentence/critique.md`.

| # | Fault | What sees it now |
| --- | --- | --- |
| T1, survived | "no pass of one reaches a run of the other" | "holds, of what is no run" |
| T2, survived | a miss in points is not held to what was measured | "too little, in points, and under the percent of the level that is written" |
| T3 | the levels go down to none | "a rise that fewer decimals than the least level asks would not hide" |
| T4, survived | a capital is one byte | the phrase that starts with "é" |
| T5 | the unit that left the first claim opens every sentence | the row of three things with a long unit |
| T6 | the percent is asked before the least | the rows of a rule with both |

It then read about 50 sentences of the code with no fault, and named nine:

| # | Remark | Verdict |
| --- | --- | --- |
| 1 | A miss told as twice what it is: 1.2 to 1.7 ms, "1 ms" | Accepted, important, fixed: "0.5 ms", point 3 |
| 2 | A rule said to be met that the two values miss: 105 and 115 for 10% | Accepted, important, fixed: 104.6 and 115.1, point 5 |
| 3 | 10.49 and 10.51 of one run each are "10 ms" and "11 ms" | Accepted, an open point of `.ai-docs/code/internal/result.md`: nothing is claimed there |
| 4 | A `basis` hides that one thing has a single run | Accepted, fixed: row 10 of the words |
| 5 | A `basis` where no thing has runs: "no result with one: it crashed. Each run is the median of 3 moves." | Accepted, minor, kept: it is true of the study, and says how its runs are made |
| 6 | A condition that starts with "with" reads as of the last thing | Accepted, minor, kept: the signed sound card says "with a simulated sound card", and who writes a condition chooses its first word |
| 7 | From none, "10% of 0 ms or more" asks nothing | Accepted, minor, kept: it is true, and the claim says the difference in the unit |
| 8 | A missing result hides how many runs the others have | Accepted, an open point: the signed one is so |
| 9 | A reason typed with its full stop gives two | Accepted, fixed by the fix before this piece, which refuses it by name |

### The faults, seeded by script

`source/faults.py` is the script of the verdict on the lines that this piece adds. Each run has a ceiling of 4 GB and of 120 s, two at a time. To run it again: `python3 -B -I faults.py <armorer> <an empty folder> <go> <the commit of the fix>`.

`source/faults.txt` is one round on the finished piece: **828 faults: 352 do not build, 465 are seen by the listed cases, two of them by a test that never ends, 1 by the general test, and 10 by nothing.** The 10 change nothing:

- five set aside more room in a list, or read to its first two a list that has two;
- five add to a kind of the sentence one that the lines before have already refused or taken.

The round before found one more that no row held: whether a percent is rounded against the percent of the rule, or against what that is in the unit. The row "a rise whose percent stands beside what the rule asks in the unit" sees it now.

## Surface

None: nothing listens, runs with a privilege, trusts a key or keeps data.

## Rollout

- It takes effect at the merge, and changes nothing for anyone: no program calls the reader.
- After it, from `armorer/`: `task test:unit`.
- The signal to go back: that task red on the default branch.
- **The text of the pull request:** "Write the sentence of a page from a result: the two values, how many runs, the conditions, and why the difference holds or not.

  Every number in it can be checked by who reads it. "It does not hold: 4.365 GiB, and the rule asks 5 GiB" is what the two values of the same sentence give.

  A trend and a table of yes and no have no sentence, and are refused by name."

## Checks

- The fast checks, `task check`: exit 0, with the strict lint, the formats, the licences and the generated files in line.
- The unit tests, `task test:unit`: exit 0, green.
- Only CI shows: the tests of every module of the repository together.

## Verified

- Each sentence of the listed cases was printed and read beside its data, as its reader does.
- **The random results found one false sentence more, after the trial.** Of 600 rounds of 8,000 results, with the tests of the next pull request, 598 were green. One red was a sentence: "9% with one, 10% with the other. It does not hold: 1 point, and the rule asks 10% of 10%", which is one point. Its rule asks 1.04 points too, and the reader held the miss to that part, while the sentence says the other: point 6. The other red was of the test: point 9.
- **After the two fixes, 2,000 rounds of the whole piece are green, 16 million results, with no red.** So are 300 rounds of the general test of this pull request alone.
- **Nothing published changes:** the 856 results that monados published keep their levels and their verdicts. Of the signed drawings one changes, the clock.
- Tools: Go 1.27.5, golangci-lint and the formatters of `tools/checks`, Python 3, all from the machine.

Not verified:

- How the sentence looks on a page: it has no drawing yet, and pieces 8 and 9 bring it.
- The sentences of random results, which this pull request alone does not read: the next one does.

## Way back

`git revert` of the one commit. No page has a sentence then, and a mean of whole runs is refused again where whole levels would do.

## Independent critique

- Level: full, by the rule above. By the rule of that level the critics are those of `/revisiona`.
- Critic: none in this run.
- Trial: T1 to T6 and its nine remarks, above. Count T: 6 faults, 3 survived; all now caught. 9 remarks, all accepted: 4 fixed, 2 open points, 3 kept as they are.

### Brief

Whole in `2026-12-25-implementation-result-sentence/critique.md`, "Brief T".

### Reply

Whole in the same file, "Reply T".

### Verdicts

The two tables of the trial, above.

### Rebuttal

None.

### To decide

Asked of `manager-sessioni-claude`, which decides for the user by delegation, before this report:

1. **Whether the words that differ from the signed ones stay.** Decided: yes, all, listed row by row for the user, who confirms them before 1.0.0.
2. **Whether the clock says "+4.93 s".** Decided: yes, with its reason.
3. **Whether a mean of whole runs is written with whole levels.** Decided: yes, "10 and 12, +20%".
4. **A text that ends with a full stop.** Decided: refused by name, in the work before this one.

**Proposal,** which only the user can accept, since it changes a skill. In `.claude/skills/implementa/SKILL.md`, "Write and prove": "A text that the code writes for a person: print it for each listed case, and read it beside its data as its reader does. A test that works it out by the rule of the code passes the same mistake." Why: the rows 1 and 3 above were in signed texts and their tests were green, because each test worked the words out as the code did. `manager-sessioni-claude` brings it to the user; the skill is unchanged.

## Sources

Read on 2026-12-25:

- The design and its draft `source/7-sentence.diff`, with the signed answers of `source/9-canvases.diff`; `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md`; `CLAUDE.md`, `.ai-docs/principles.md`, the checklist, `.ai-docs/critique.md`; ADRs 0110, 0111, 0114, 0115 and 0118; `.ai-docs/topics/design/data.md`.
- Personal Brand → Main, through the Figma MCP, read only: Strategic Foundations `596:198`.
- No option of a dependency joins: nothing was read for one.
