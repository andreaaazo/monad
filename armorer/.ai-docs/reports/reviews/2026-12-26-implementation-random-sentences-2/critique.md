<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of the fixes of the random sentences, whole

### Brief U

You run a mutation trial on Go code that you did not write. Your copy is <the scratch copy>: work there alone, and never write anywhere else. The worktree of the work, which you may read and never change, is <the worktree>/armorer.

The work is tests. A program writes the sentence of a page from a measured result (`internal/result/page.go`, `digits.go`, `claim.go`, `number.go`), and it did not change. What changed is what reads that sentence: `FuzzEveryWordIsTrue` of `results/` makes 8,000 random results at each run (`random_test.go`) and reads each sentence from the left against the numbers (`page_test.go`, `scan_test.go`, `levels_test.go`, `truth_test.go`). How it should work: "The general test" and "What no test holds" of `.ai-docs/code/results.md`, in the worktree. The change: `git -C <the worktree>/armorer diff 5aae6684 -- results internal`. The bar is that a page never says a false thing, and that a test which stops looking is noticed.

What is new: `level()` and `decimals()` (how many decimals the numbers of a sentence have), `parts()` with its names in `seen()` (the test fails when the generator no longer reaches a part of a sentence), and in the generator `each()`, `means()`, `thirds()`, `sums()`, twelve runs, a percent of three decimals, a second reason of what is missing, a capital past the first word. Five new rows of `internal/result/testdata/sentences.jsonl` and four of `results/testdata/found.jsonl`.

Already tried by scripts, so do not repeat them: each line of page.go, digits.go, claim.go and judge.go taken out, each text, number, comparison and condition changed or turned round; levels written whole or with one decimal more in each form of a sentence; "10" for twelve runs; two decimals of a percent that has three; the plural made of the singular and an "s"; one reason for each missing thing; a capital anywhere; "before rounding" never; and each part of the generator that `parts()` counts taken out one by one.

Your task: make four to six small faults that such a script does not make, each one a mistake that a person could really write. At least three in the code that writes the sentence, where a number, a count, a name or a reason of a page would become false in some results only: prefer what depends on two things together. At least two in the tests themselves, where a check would stop looking and nobody would notice. For each, one at a time: change the copy, run the command below, note the test that fails or "survived", and put the file back.

The command, one run at a time and always with this ceiling, from the copy: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <the Go of the project> test -count=1 -timeout 60s ./internal/result ./results`. It takes about ten seconds. The random results change at each run: run a survivor three times before you call it one, and say how many runs of how many saw a fault that is seen by chance.

Then, with the code as it is, try by hand up to ten results that look dangerous to you for the new checks: a true sentence that they would call false. Say only those that they do.

Never touch git, start no other agent, leave no process running, and leave the copy as you found it. Answer in English, under 700 words, with a table: number, file and line, the fault as a diff of one or two lines, what a page would say wrong with an example, or what the test would no longer see, the test that failed or "survived". Then the true sentences called false, if any.

### Reply U

I planted six faults: five survived three runs of three, and one was caught by a listed row alone. Four true sentences are called false.

The copy is back as I found it (same checksum over all files) and no process is left. I broke one limit: I briefly wrote a helper script to a folder of its own outside the copy, and made one empty folder beside the copy. Both are gone, and the worktree was not touched.

#### Faults

| # | Where | Diff | What goes wrong | Result |
| --- | --- | --- | --- | --- |
| 1 | `internal/result/number.go:48`, `inFull()` | `- written(number, places(number))`<br>`+ written(number, min(places(number), mostDigits))` | With a `least` of 0.00004 s: "the difference is 0.0000 s or more" | **survived**, 3 of 3 |
| 2 | `internal/result/page.go:245`, `sayPairs()` | `- strconv.Itoa(len(runs))`<br>`+ string(rune('0'+len(runs)))` | Right up to nine pairs. With ten: "the median of : pairs" | **survived**, 3 of 3 |
| 3 | `page.go:130` and before `:138`, `rules()` | `- …" or more"+reading.rounding()`<br>`+ if rule.Percent != nil { rules[len(rules)-1] += reading.rounding() }` | With a percent and a least: "2.3% of 87% or more, and the difference is 2 points or more before rounding". The words move to the least, which the written levels do meet | `TestReadingSaysWhatIsListed/sentences`, 3 of 3, by one row: "points that give a hair less than a percent of one decimal, and the least". `./results` stayed green, 0 of 3 |
| 4 | `results/page_test.go:57-58`, `page()` | the two lines swapped: `text.decimals()` before `tally.add(text.form(reading))` | `digits` is still `noDigits`, so `decimals()` returns at once: typed decimals, too few or too many, and a value written as none are no longer read | **survived**, 3 of 3 |
| 5 | `page_test.go`, `agrees()`, `:85` | `+ read := text.reads(nil, …); value := read.number()`<br>`- text.says(value.Cmp(gap)…`<br>`+ read.says(value.Cmp(gap)…` | The fault lands on a scan that nobody keeps: the claim or the miss is no longer held to the two printed values | **survived**, 3 of 3 |
| 6 | `results/random_test.go:61` | `- for seed := range uint64(randomResults)`<br>`+ for seed := uint64(1); seed < randomResults; seed++` | 7,999 results: `check()` (`:698`) returns in silence, so nothing in `seen()` is asked for any more | **survived**, 3 of 3 |

**Why 1 to 3 pass the random results:**

- **1:** `rule()` writes a least with four decimals at most. "What no test holds" names the percent of more than three decimals, but not the least.
- **2:** `moves()` makes five valid pairs at most, and an outcome has ten runs at most. The doc says only "more than twelve".
- **3:** I counted 40,000 random results. "before rounding" came about 93 times in 8,000, never with a least after it and never for a third thing that leads.

One result for each in `found.jsonl` turns `./results` red with the fault. All three are green on the code as it is:

- **1:** 0.0012 and 0.0013 s, with a least of 0.00004.
- **2:** ten pairs, ten runs of 10 against nine of 12 and one of 13.
- **3:** means of 66,67,67 / 66,67,67 / 73,73,74, with 10% and a least of 5.

**Proof that 4 to 6 blind the test.** I ran each once beside a second fault that the whole tests see:

| Second fault | Tests whole | With the test fault |
| --- | --- | --- |
| Levels whole where the runs mix | `FuzzEveryWordIsTrue` red | with 4: `./results` green, listed rows red |
| Levels with one decimal more than the claim | `FuzzEveryWordIsTrue` and seven of those found red | with 5: `./results` green, listed rows red |
| No conditions in the generator | red, `no random result is "a condition"` | with 6: **everything green** |

Fault 6 matters most, because the guard that should notice a lost part turns itself off. `check()` cannot tell a run of one seed from a loop that became shorter.

#### True sentences called false

I tried ten results on the code as it is, and four are called false:

1. **Runs that mix lead, and a third thing misses by a share.** Means, rule 20% and apart: 2.34,2.35,2.35 / 2.30,2.40,2.50 / 2.64 three times. The page says "2.4 ms with two, 2.3 with one … the runs mix", which is true. The test says "1 decimals are too few" (`page_test.go:133`). `goBack()` goes from two decimals to one so that the third reads "+13%", and `decimals()` looks only at the reason of the one that leads. This is the real one of the four. I did not see it in a random run, and did not measure whether the generator can reach it.
2. **"in the real‑time share of the disk", MiB/s, with the hyphen of print (U+2011).** The reader takes it. `ofTimes` parts at any hyphen but "-": "a time in MiB/s".
3. **"in the real_time share of the disk", MiB/s.** The same. By reading, this one is new: the `\b` of before joined an underscore.
4. **"in the time to read a file", ns.** "a time in ns", since `lasts()` (`random_test.go:711`) knows four units. It is older than this change.

The generator writes none of 2 to 4, so they matter only for a result added to `found.jsonl`.

Six were read right:

- a least of five decimals;
- ten pairs;
- a long unit that ends in a figure;
- a difference from none with typed decimals;
- one thing missing beside single runs, with typed decimals;
- "before rounding" with a least, led by the third.
