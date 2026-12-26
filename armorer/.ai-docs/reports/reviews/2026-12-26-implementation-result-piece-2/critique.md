<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of the fixes of the title, the foot and the image, whole

### Brief V

You run a mutation trial on Go code that you did not write. Your copy is <the scratch copy>: work there alone, and never write anywhere else. The worktree of the work, which you may read and never change, is <the worktree>/armorer.

The work: a program writes the words of a page and of the image of a README from a measured result: the title, the sentence, the foot, the claim and the rows (`internal/result/title.go`, `page.go`, `foot.go`, `canvas.go`). The bar is that no page and no image ever says a false thing, or one that its reader cannot check, and that a test which stops looking is noticed. Read first `CLAUDE.md` of the worktree, then `.ai-docs/code/internal/result/words.md` (how each text should be), `.ai-docs/code/results/random.md`, "The general test", and `.ai-docs/code/internal/result/unheld.md` with `.ai-docs/code/results/unheld.md` (what is known to be held by nothing). The change under trial fixes 17 findings of a review: `git -C <the worktree> diff a56a6533 -- internal/result results`, not committed yet.

What is new: `closed()` (one full stop after a name, a unit or a noun that ends with one); `notCompared()` (of which thing an image has no result, or one run); an image names a thing as its row does (`typed()`) and a page as a sentence does (`says()`); the foot of three things whose runs differ says the runs of each (`count()`); no "Each step is from" where nothing changed (`hasStep()`); an outcome always "lowest first"; a span of shares in points; no order for pairs that are all alike; "%" in each row of shares; the refusals `ErrTitle` and `ErrOther`, and their reasons (`unheld()`). In the tests: `matches()` (the decimals of a foot and of an image are those of the sentence), `stops()` and the check of two full stops in `reads()`, `foot()` with `footOfPairs()`, `step()`, `spanUnit()`, `notCompared()` and `typed()` of `canvas_test.go`, the false texts of `false_test.go`, and new names in `seen()`.

Already tried by scripts, so do not repeat them: each line of the change taken out; each text, number, comparison and condition of it changed or turned round; each finding undone, and made a little narrower or wider (`FIXES` of `.ai-docs/reports/reviews/2026-12-26-implementation-result-piece-2/source/faults.py`, with the 41 of the piece before, in `2026-12-26-implementation-result-piece/source/faults.py`); each of nine checks of the general test switched off.

Your task: make five or six small faults that such a script does not make, each one a mistake that a person could really write. At least three in the code that writes the words, where a page or an image would become false, or would name a thing that stands nowhere, in some results only: prefer what depends on two things together. At least two in the tests themselves, where a check would stop looking and nobody would notice. For each, one at a time: change the copy, run the command below, note the test that fails or "survived", and put the file back.

The command, one run at a time and always with this ceiling, from the copy: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <the Go of the project> test -count=1 -timeout 60s ./internal/result ./results`. It takes about ten seconds. The random results change at each run: run a survivor three times before you call it one, and say how many runs of how many saw a fault that is seen by chance.

Then, with the code as it is, write by hand up to ten results that look dangerous to you, and read all that is written of each: the title, the sentence, the foot, the image. Say only what is false, or what its reader cannot check, or cannot find on the piece.

Never touch git, start no other agent, leave no process running, and leave the copy as you found it. Answer in English, under 700 words, with a table: number, file and line, the fault as a diff of one or two lines, what a page would say wrong with an example, or what the test would no longer see, the test that failed or "survived". Then what you found with the code as it is, if anything.

### Reply V

Six faults: 5 survive, 1 is seen by random results alone. The copy is as I found it (same checksum over all 357 files), and nothing is left running.

| # | File and line | Fault | What goes wrong | Result |
| --- | --- | --- | --- | --- |
| 1 | `internal/result/page.go:421`, `closed()` | `-strings.TrimSuffix(sentence, ".")`<br>`+strings.TrimRight(sentence, ".")` | A name that ends in dots is cut. For `make all...` the page says "10 with make all. Medians of…", and an image "Each step is from make all. In a virtual machine". The row says "make all...", so that name stands nowhere. | **survived**, 3 of 3 green |
| 2 | `internal/result/foot.go:113`, one pair | `-reading.pointed(low), onePair`<br>`+low+noBreak+reading.Result.apart(low+" to "+high), onePair` | One pair of shares, one point apart: "two less one: +1 points, one pair", under a sentence that says "+1 point". | **survived**: no listed row, and random results saw it in 1 run of 10. The same slip on line 116, `reading.pointed("each "+low)`: also 1 of 10. |
| 3 | `internal/result/foot.go:97` and `:127` | `hasStep()` without `change.Sign() != 0`, and on line 97<br>`+ && reading.Verdicts[reading.Lead].change.Sign() != 0` | Finding 12 mended by the leading difference alone. With 100, 100 and 108, runs not asked apart, a step is drawn for the third and no foot says where it starts. | red 3 of 3 in `FuzzEveryWordIsTrue`, by 1, 4 and 3 results of 8,000. No listed row. |
| 4 | `results/truth_test.go:141`, `textsOf()` | `-		drawn,` | The general test no longer reads any foot or image. It still compiles, since the loop above uses `drawn`, and the tallies still count. `false_test.go` calls the readers itself. | **survived**, 3 of 3. With a real fault beside it (`order()` returns "" at a thing with no runs, so "lowest first" is lost): still green 3 of 3. Alone, that fault is red 3 of 3. |
| 5 | `results/truth_test.go:62` | `tally.add(allTried)` moved into `textsOf()`, after `Read` has taken the result | Refused results are not counted, so `held[allTried] < added` always, and `check()` returns before it looks at any name of `seen()`. | **survived**, 3 of 3. With typed names also taken out of the generator: green 2 of 2. Without the move, that is red 2 of 2. |
| 6 | `results/random_test.go:572` and `:589` | `-many := count` with its `if`, `count` in its place, and<br>`-if len(named) > 1 {`<br>`+if len(named) == 2 {` | No random result has things with different numbers of runs. "medians of 3 runs and of one" and "only one run of two" are never tried at random. | **survived**, 3 of 3. The tally that should see it is broken: first point below. |

**What I found with the code as it is**

*In the tests:*

1. **The tally "an image of runs that differ" counts the wrong images** (`results/canvas_test.go:54`).
   - It leaves out `" each"` with a plain space, but the code writes a space that does not break. The condition "ms of the kernel clock" also holds "s of ".
   - In one run, 264 of the 413 images it counted had no runs that differ.
   - With `strings.Contains(piece.Proof[0], " and of ")` in its place, fault 6 is red 2 of 2, and the right code is green 2 of 2.
2. **The check of two full stops refuses a right text** (`reads()` in `scan_test.go`). A thing named `cp -r ../src` is read and written well, but added to `found.jsonl` it is red: "a full stop after another". So is any name that ends in "...".

*In the words, from 21 results written by hand* (more than the ten asked: ten differ only in the title). The first uses NixOS default 38 s and monados 25 s, −34%, which holds:

3. **A title that denies its own two words passes, and is false.** Each names only the right thing, so `misplaced()` lets it through:
   - "monados is not [slower|faster]" gives "monados is not faster". So do "is no" and "is never".
   - "Without monados a file is read [slower|faster]" gives "… is read faster". So does "Before monados, …".
   - "monados is ten times [slower|faster]" gives "ten times faster". "twice" is refused there.
   - "monados takes hardly [more|less] time than NixOS default" gives "hardly less time".
   - I found no line on this in `README.md`, `words.md` or `unheld.md`. They leave to a person a title that names nothing, one that joins a name to a word, and one whose two words part a name.
4. **The sentence that stands alone does not say what its levels are where nothing is judged.** The foot says it, but `SentenceAlone()` is for a page with no foot:
   - 3 runs against one: "25 s with monados, 38 with NixOS default. Only one run of monados, so nothing is claimed." Nobody says that 38 is a median, or of 3 runs.
   - Three things, one missing: "38 s with NixOS default, 37 with fast. No result with monados: it crashed. Nothing is compared." 37 is a single run and 38 a median of 3. The reader cannot tell.

I read the rest of what those results print, titles, sentences, feet and images, and found nothing else false. They included first levels of 0%, a point, pairs of shares, names with "and", and two missing of three.

**Rows worth adding:** a name that ends in "..." with a condition after it; one pair, and pairs all alike, of shares one point apart; three things of 100, 100 and 108 with runs not asked apart; a first thing missing beside a second whose runs differ. No listed row holds any of these today.
