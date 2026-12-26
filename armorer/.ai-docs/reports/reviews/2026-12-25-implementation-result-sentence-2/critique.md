<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of the fixes, whole

### Brief M

You run a mutation trial on Go code that you did not write. Your copy is <the scratch copy>: work there alone, and never write anywhere else. The worktree of the work, which you may read and never change, is <the worktree>/armorer.

What was changed: the fixes of a review, in `internal/result/digits.go` (`finest()`, `neverReaches()`, `hidden()`, `toWrite()`) and `internal/result/page.go` (`alone()`, `reason()`, `rounding()` and its use in `rules()`, `span()`, `upper()`, the two refusals of `checkSentence()`). What was asked: the findings 1, 2, 3, 6, 7, 9, 10, 11 and 12 of `.ai-docs/reports/reviews/2026-12-25-result-sentence.md`, in the worktree. How it should work now: `.ai-docs/code/internal/result.md`, "How a difference is judged" and "How the sentence is written". The bar is that a page never says a false thing, and that who subtracts the two values it prints finds what it says.

What holds it: the rows of `internal/result/testdata/sentences.jsonl` and `verdicts.jsonl`, with `internal/result/says_test.go`, and the general test, `FuzzEveryWordIsTrue` in `results/`, which reads 8,000 random results at each run; its rules are in `results/levels_test.go`.

Already tried by a script, so do not repeat them: each line taken out, each text changed, each condition made true, false or inverted, each comparison and operation turned round, each number one more or less, each loop cut to its first item, its first two or all but its first, each pair of near names crossed. Tried by hand: every share held as it is said; a share that no digits write held by the rule; the digits looked for from those typed; "before rounding" wherever the share is not whole, and asked of the first verdict; a capital anywhere in the phrase; a span that is one value where its runs are equal and not as written; "of one and of two".

Your task: make four to six small faults that such a script does not make, each one a mistake that a person could really write there: a rule asked of the wrong thing or of one thing too few, a case that two branches share, a word that is true in most results and false in some. Prefer those that would make a page say something false. For each, one at a time: change the copy, run the command below, note the test that fails or "survived", and put the file back.

The command, from the copy, one run at a time and always with this ceiling: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice mise exec -- go test -count=1 -timeout 60s ./internal/result ./results`. It takes about ten seconds. The general test changes its results at each run: run a survivor three times before you call it one.

Then, with the code as it is, try by hand up to ten results that look dangerous to you, and read the sentence or the refusal of each as a person would: say any that is false or that a reader would take for something else. `internal/result/testdata/bases.json` holds results to start from.

Never touch git, never write in the worktree, and leave no process running. Answer in English, under 700 words, with a table: number, file and line, the fault as a diff of one or two lines, what a page would say wrong with an example, the test that failed or "survived". Then the sentences you read, only those with a problem.

### Reply M

**Five of six faults survived, three runs each.** All five are in `page.go`: nothing in `results/` calls `Sentence()` or `SentenceAlone()`, so only the rows hold its words. The code as it is also prints a misleading page (A below).

#### Faults

| # | Where | Fault | What a page says wrong | Test |
| --- | --- | --- | --- | --- |
| 1 | `page.go:145`, `rounding()` | `-_, part := reading.shown(v)` / `-if under(part, …Percent.Rat)`<br>`+gap, _ := reading.shown(v)` / `+if under(gap, v.needs)` | Wrong both ways. 10.04→11.044 ms, `digits` 1, prints 10.0 and 11.0, exactly 10%, and says "before rounding". 86.9→88.9%, rule 2.3%, `digits` 0, prints 87% and 89%, which give 2.299%, and no longer says it | **survived** |
| 2 | `page.go:373`, `span()` | `-if first == last`<br>`+if strings.TrimLeft(first, plus+minus) == strings.TrimLeft(last, plus+minus)` | Pairs 5,6,7 and 3,6,9: "0 ms, the median of 3 pairs, each −2", for "from −2 to +2" | **survived** |
| 3 | `page.go:383`, `upper()` | `-if capital >= 0 && !strings.Contains(…)`<br>`+if capital == 0 \|\| capital == 1` (a byte taken for a letter) | "µW drawn at rest" becomes "ΜW drawn at rest", read as megawatts; "openSUSE" becomes "OpenSUSE" | **survived** |
| 4 | `digits.go:80`, `finest()` | `-case reading.digits < mostDigits:`<br>`+case reading.digits < mostPlaces(runs)+oneMore:` | Means 66.67→73.33%, no `digits`: "73.3% with two, 66.7% with one … 10% of 66.7% or more before rounding". They give 9.9%; today it is refused | failed: `TestReadingSaysWhatIsListed/verdicts` (two rows) and `FuzzEveryWordIsTrue` |
| 5 | `page.go:82`, `asksPart()` | `-&reading.Groups[0]`<br>`+&reading.Groups[reading.Lead]` | 50%, 80% (one run), 52%: "52% with three, 50% with one … 2 points, and the rule asks 10% of 80%" | **survived** |
| 6 | `page.go:146`, `rounding()` | `-if under(part, …)`<br>`+if verdict.byShare && under(part, …)` | 86.9→88.9%, rule 2.3% and `least` 2, `digits` 0: "before rounding" is lost, and 87% and 89% give 2.299% | **survived** |

`asksPart()` (5) is not on your list, but `rules()` and `asks()` both use it.

**Rows that would catch them:** the example of each fault, asked of `alone`. For 5, also three shares led by the third (50, 51, 80).

#### Sentences with a problem, code as it is

**A. "+1 point" where 0.15 was measured. The important one.**
- **With no `digits`:** unit %, mean, rule 10% with `apart` false, runs 1,1,1,1,1,1,2,2,2,2,2 and 1,1,2,2,2. The page says "+1 point", "2% with two, 1% with one. … It holds: the difference is 10% of 1% or more." The levels are 1.45% and 1.60%: a rise of a tenth reads as a doubling. With `digits` 2 it says "+0.15 points". The same runs in ms are refused, "write 2".
- **A refusal sends people there:** 1.45,1.45 and 1.6,1.6 in %, `digits` 1, gives "write 0: whole numbers do not hide it". Obeyed, it prints the same "+1 point". This comes from the fix of finding 6: with the loop of `hidden()` started again from the typed digits, it says "write 2".
- **In the unit, from 100% up:** 1.25→2.5 ms, rule 100%, `digits` 1, is also told "write 0". Obeyed, it says "+2 ms", "3 ms with two, 1 with one"; 1.25 was measured.
- **Why:** `gives()` returns true for whatever holds in points or in the unit, and `strays()` refuses nothing. `result.md` accepts "+2 points" for 1.1 where a person types `digits` 0. Here the reader picks it alone, or advises it.
- **To try (not tried by me):** `hidden()` looks first for digits that neither hide nor stray, and only then for those that do not hide. The case with no `digits` needs its own fix, in `setDigits()`.

**B. A phrase that starts with a unit in small letters.** "ms spent waiting" becomes "**Ms** spent waiting: 2 ms with two…", and "µs …" becomes "**Μs** …" with a Greek capital. Milliseconds read as megaseconds. Finding 11 fixed only first words that already hold a capital. "dm-crypt" also becomes "Dm-crypt".

**C. "each" of runs that are not equal, with no `digits` typed.** Runs 100.1, 100.2, 100.4 and 200.6, 201, 202: "3 of 6 results, **each 100 ms**, and 3 of 6 results, from 201 to 202 ms". `result.md` chose this ("as they are written"), but a reader takes it for three equal results.

**D. Smaller, in the unit from 100% up:** 10.4→24.5 ms with no `digits` says "+15 ms", "25 ms with two, 10 with one"; 14.1 was measured. The two printed values do give 15.

#### How it was done

- I read 40 results, not ten: some were the examples of the faults, some followed up A.
- The copy is as I found it: my printer and backups are removed, both files compared equal, and the last run is green. It differs from the worktree only in the comment above `finds()`, which was so before I started.
- I wrote nothing in the worktree, ran no git command, and left no process running.
- The shell refused to start until I entered the worktree of the session with `EnterWorktree`: first `result-random-sentences`, then `result-sentence`, when the session moved. I only read there.
