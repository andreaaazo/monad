<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of the sentence, whole

### Brief T

You run a mutation trial on Go code that you did not write. Your copy is <the scratch copy>: work there alone, and never write anywhere else. The worktree of the work, which you may read and never change, is <the worktree>/armorer.

What was added: `internal/result/page.go`, which writes the sentence of a page from a judged result (`Sentence()` and `SentenceAlone()`), and in `internal/result/digits.go` the functions `limit()` and `reaches()` and the start of `setDigits()`; `left` in `claim.go`. How it should work: `.ai-docs/code/internal/result.md`, "How a difference is judged" and "How the sentence is written", in the worktree. The bar is that a page never says a false thing.

What holds it: the rows of `internal/result/testdata/sentences.jsonl` and `verdicts.jsonl` (read by `TestReadingSaysWhatIsListed`), and the general test, `FuzzEveryWordIsTrue` in `results/`, whose `page_test.go` reads each sentence of 8,000 random results from the left and compares it with the numbers.

Already tried by a script, so do not repeat them: each line taken out, each text changed, each condition made true, false or inverted, each comparison and operation turned round, each number one more or less, each loop cut to its first item, its first two or all but its first, each pair of near names crossed (first and second, Long and Short, Name and Said, amount and pointed, Groups and Verdicts).

Your task: make four to six small faults that such a script does not make, each one a mistake that a person could really write there: a rule asked in the wrong order, of the wrong thing or of one thing too few, a case that two branches share, a word that is true in most results and false in some. Prefer those that would make a page say something false. For each, one at a time: change the copy, run the command below, note the test that fails or "survived", and put the file back.

The command, from the copy, one run at a time and always with this ceiling: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice mise exec -- go test -count=1 -timeout 60s ./internal/result ./results`. It takes about ten seconds. The general test changes its results at each run: run a survivor three times before you call it one.

Then, with the code as it is, try by hand up to ten results that look dangerous to you, and read the sentence of each as a person would: say any that is false or that a reader would take for something else.

Answer in English, under 700 words, with a table: number, file and line, the fault as a diff of one or two lines, what a page would say wrong with an example, the test that failed or "survived". Then the sentences you read, only those with a problem. Leave no process running.

### Reply T

**Six faults tried: three survived and three were seen.** With no fault, the code also writes some sentences that mislead; the first two below are the ones to fix.

Line numbers are those of the copy.

| # | Where | Fault | What a page would say | Result |
| --- | --- | --- | --- | --- |
| 1 | `page.go:119`, `rules()` | `-" of one reaches a "+one+" of the other"`<br>`+" of one reaches a run of the other"` | With `each` pass/passes: "Medians of 3 passes each. It holds: no pass of one reaches a run of the other". There are no runs. | **survived**, 3 of 3 |
| 2 | `digits.go:165`, `reaches()` | `-return !share && verdict.Why == TooLittle`<br>`+return !share && reading.Result.Unit != percent && verdict.Why == TooLittle` (the clause `strays()` has) | In %, 5.054 to 4.5488, rule 10%: "It does not hold: 1 points, and the rule asks 10% of 5.05%". That is 0.505, so the miss is larger than what is asked. | **survived**, 8 of 8 |
| 3 | `digits.go:191`, `setDigits()` | `-for reading.digits > start && reading.hides()`<br>`+for reading.digits > 0 && reading.hides()` | Means of 4.0, 4.0, 4.1 and 6.0, 6.1, 6.1: "+50% … 6 ms with two, 4 with one". Coarse, not false; the right answer is a refusal. | `TestReadingSaysWhatIsListed/verdicts`, one row. The general test passed it 3 of 3. |
| 4 | `page.go:355`, `upper()` | `-string(unicode.ToUpper(first)) + text[size:]`<br>`+strings.ToUpper(text[:1]) + text[1:]` | Phrase "état de charge": "��tat de charge: 2 ms with two…". Broken text, not a false number. | **survived**, 3 of 3 |
| 5 | `page.go:144`, `sayDifference()` | `-if verdict.left != ""`<br>`+if left := reading.Verdicts[0].left; left != ""` | Three things, the third leads: "+24 in the load: 34 fragments with three, 10 with one". The claim loses its unit. | `FuzzEveryWordIsTrue` alone (9 results); no listed row |
| 6 | `page.go:66`, `asks()` | Percent asked before `!byShare`: `case Rule.Percent != nil: return reading.asksPart()`, the least as `default` | 20 to 23 ms, percent 10, least 5: "It does not hold: 3 ms, and the rule asks 10% of 20 ms". 3 is more than 2. | `TestReadingSaysWhatIsListed/sentences`, `TestEveryWordIsTrueOfWhatWasFound`, `FuzzEveryWordIsTrue` |

**Why three survive**
- **1:** `one` is always "run" in the generator and in every row that reads the rule. A row with pass/passes and `alone` would see it.
- **2:** the rows of this limit are in ms only. `misses()` in `levels_test.go` would catch it, but no such result came up in 64,000. A row with `5.054,5.054|4.5488,4.5488`, unit %, would see it.
- **4:** no phrase starts outside ASCII. `opens()` in `page_test.go` cuts the first byte in the same way, so it would wrongly fail right code there.

**Sentences with a problem, code as it is**

1. **A miss told as twice what it is.** 1.2 to 1.7 ms, least 5: "1.7 ms with two, 1.2 with one … It does not hold: 1 ms, and the rule asks 5 ms." Who subtracts finds 0.5. 1.20 to 2.69 also says "1 ms". `shortest()` takes no decimal although the levels have them, and `agrees()` accepts it, since 0.5 is within half a unit of 1.
2. **A rule said to be met that the two values miss.** 104.6 to 115.06 ms, rule 10%: "+10% … 115 ms with two, 105 with one … It holds: … the difference is 10% or more." 10 of 105 is 9.5%. The page describes this slack for means that never end; here one decimal more, 104.6 and 115.1, would give 10.04%.
3. **A gap that rounding makes.** 10.49 and 10.51, one run each: "11 ms with two, 10 with one." It reads as 10% and is 0.2%. Medians of 10.49 and 10.51 whose runs mix do the same. `hides()` looks only at what holds or is too little.
4. **A `basis` hides that one thing has a single run.** Five runs against one: "2 ms with two, 1 with one. Each run is the median of 3 moves." Nothing says that nothing is claimed, nor how many runs there are. The page chose this, but it reads as a plain finding.
5. **A `basis` with no runs at all:** "no result with one: it crashed. Each run is the median of 3 moves."
6. **A condition that starts with "with":** "31 ms with two, 11 with one, with 4 GiB of memory" reads as if `one` alone had the 4 GiB.
7. **From none, `SentenceAlone()`:** "the difference is 10% of 0 ms or more". True, and it asks nothing.
8. **Something missing hides the counts:** "1 ms with one, 3 with two. No result with three: it crashed." `one` has one run, `two` five.
9. **A reason typed with its full stop:** "it stopped.. Nothing is compared." The reader accepts it.

**State**
- I read about 50 results by hand, more than the ten you asked for.
- `page.go` and `digits.go` in the copy are back as they were, and my helper files are gone.
- My first command also made a folder, `/tmp/zz_ref`, outside the copy, and deleted it at once.
- The worktree changed while I worked ("1 point"): `claim.go`, the two lists, `page_test.go` and `scan_test.go` there are newer than what I tried.
- No process of mine is running. I left alone a `results.test` with `-test.shuffle=on` that I did not start.
