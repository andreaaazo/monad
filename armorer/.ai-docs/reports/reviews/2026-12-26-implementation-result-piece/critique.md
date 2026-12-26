<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of the title, the foot and the image, whole

### Brief T

You run a mutation trial on Go code that you did not write. Your copy is <the scratch copy>: work there alone, and never write anywhere else. The worktree of the work, which you may read and never change, is <the worktree>/armorer.

Read first, in the worktree: `CLAUDE.md`; `.ai-docs/code/internal/result.md`, "How the sentence is written" and "How the title, the foot and the image are written"; the lines of `README.md` on `title` (section "A result as data").

What was changed: `internal/result/title.go`, `foot.go`, `canvas.go` (all new), and in `page.go` the functions `opens()`, `startsInUnit()`, `taken()`, `limits()`, `on()`, `says()`, `typed()`, `spelled()`. They write, from a result that was measured, the title and the foot of a page and the words of an image. The bar: nothing written is false, nothing that was measured is said of the wrong thing, a reader who knows no rule understands it, and what has no words is refused with a name and a way out.

What holds it: the rows of `internal/result/testdata/pieces.jsonl`, laid over `bases.json` and read by `internal/result/says_test.go`, and the general test, `FuzzEveryWordIsTrue` in `results/`, which reads 8,000 random results at each run; its readers are `results/title_test.go` and `results/canvas_test.go`.

Already tried by a script, so do not repeat them: each line taken out, each text changed, each condition made true, false or inverted, each comparison and operation turned round, each number one more or less, each loop cut to its first item, its first two or all but its first, each pair of near names crossed; and by hand the 33 faults named in `PLANTED` of `.ai-docs/reports/reviews/2026-12-26-implementation-result-piece/source/faults.py`: read their names.

Your task: make four to six small faults that such a script does not make, each one a mistake that a person could really write there: a rule asked of the wrong thing or of one thing too few, a case that two branches share, a word that is true in most results and false in some. Prefer those that would make a page say something false. For each, one at a time: change the copy, run the command below, note the test that fails or "survived", and put the file back.

The command, from the copy, one run at a time and always with this ceiling: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <the Go of the project> test -count=1 -timeout 60s ./internal/result ./results`. It takes about ten seconds. The general test changes its results at each run: run a survivor three times before you call it one.

Then, with the code as it is, try by hand up to ten results that look dangerous to you, and read the title, the foot and the image, or the refusal, of each as a person would: say any that is false or that a reader would take for something else.

Never touch git, never write in the worktree, do not open any folder of `.ai-docs/reports/systems/`, start no other agent, and leave no process running. Answer in English, under 700 words, with a table: number, file and line, the fault as a diff of one or two lines, what would be said wrong with an example, the test that failed or "survived". Then the words you read, only those with a problem.

### Reply T

**Trial of the title, foot and image: 6 faults tried. 4 survived, 1 was caught in one run of eight, 1 was caught at once. With the code as it is, one sentence came out false because of the code itself.**

The baseline was red at first. The copy has no `CHANGELOG.md`, so `TestDocsNameEachKindOfAResult` fails. I added that file to the copy, and the baseline was green. Afterwards I removed all that I had added. The code is identical to the worktree, no process is left running, and the copy lacks the changelog again.

#### Faults

Each title below was printed by the faulty code. The code as it is refuses 1, 3, 4 and 5, and its advice in 2 is right.

| # | Where | Fault | What it says wrong | Result |
| --- | --- | --- | --- | --- |
| 1 | `title.go:116` | `- thing.Name, thing.Said, thing.Short`<br>`+ thing.Name, thing.says(), thing.Short` | A thing with `code` is no longer known by its `said`. `fast` leads, and `saving` (said "the frugal card") rose from 78 to 90 ms: "The frugal card answers sooner". False. | **survived**, 3 runs |
| 2 | `title.go:70` | `- reading.Groups[reading.Lead+1].Thing.Name`<br>`+ reading.Groups[1].Thing.Name` | The way out is wrong when the third thing leads: `has "fast": name fast before the two words`. Whoever obeys is refused again with the same words. | **survived**, 3 runs |
| 3 | `title.go:114` | `+ if len(reading.Groups[index].Runs) == 0 { continue }` at the top of the loop | A thing with no result is not looked for. Fedora 43 crashed: "Fedora 43 takes less time". Said of what nobody measured. | **survived**, 3 runs |
| 4 | `title.go:88` | `- compared.FindStringSubmatch(title[:place[0]])`<br>`+ strings.Contains(strings.ToLower(title[:place[0]]), "than ")` | "Than" before a space that does not break passes: "Than the new release, the old one takes less time", where the new one takes less. | **survived**, 3 runs |
| 5 | `title.go:127` | `- text = folded(text)`<br>`+ text = strings.ToLower(text)` | The spaces of a title are forgotten. With "Fedora 43" first (38 ms) and monados 25, and U+00A0 before 43: "Fedora 43 takes less time". False. | **caught by luck**: `FuzzEveryWordIsTrue` failed in 1 run of 8, and no row holds it |
| 6 | `foot.go:111` | `- case low == high:`<br>`+ case runs[0].Cmp(runs[len(runs)-1]) == 0:` | "+0.01 to +0.01 packets, 3 pairs": a span of one value | caught in the first run by `FuzzEveryWordIsTrue` |

**Why they pass**

- **2:** the general test reads only the name of a refusal, and no row refuses a title where the third thing leads.
- **3:** `titled()` always gives runs to every thing.
- **1:** a title that names a typed thing by its `said` is rare in the random results.
- **4:** the generator writes "than" with U+00A0 only after the two words.

**Five rows in `pieces.jsonl` would hold faults 1 to 5:**

- a title that names a typed thing by its `said`, where another leads;
- the `title line` of a refusal where the third thing leads;
- a title that names a missing third thing;
- "Than" followed by U+00A0, with no thing named;
- a name with U+00A0 in the title and a plain space in the data, before the two words.

#### Words read by hand

I read ten results. These have a problem:

1. **False, a fault of the code.** The unit is "µm" (U+00B5) and the phrase is "μm of wear on the disk" (U+03BC). The page opens "Μm of wear on the disk: 2 µm…". The capital reads as Mm, a million metres. `startsInUnit()` (`page.go:367`) compares letter by letter, while `standing` takes the two micro signs as one. Times escape it, since `signs` lists both. I expect the same of "µg".

2. **A number of runs that nothing on the page says.** The runs are 10, 11, 12 against one run of 20.
   - Page: "20 ms with monados, 11 with NixOS default. Only one run of monados, so nothing is claimed."
   - Foot: "0 ms, less is better, lowest first".
   - Nobody says that 11 is a median of 3 runs. `result.md` says that where the counts differ "the sentence above says it", but here it does not. The image does say it.

3. **A word true in some results only.** From 10 s to 5 s, `[later|at once]` gives "The card of monados answers at once". Five seconds is not at once. The pair is in the contract (ADR 0118), so this is a question for the contract, not for `title.go`.

4. **A title about the wrong thing.** The first is NixOS (38 ms), the second Fedora 43 (25 ms). "NixOS-based images take [more|less] time" passes as "NixOS-based images take less time". It is the known price of the hyphen rule, but the row that holds that rule shows only a harmless title.

5. **Minor.** With the unit "in" (inches), a phrase or condition that starts with the word "in" keeps its small letter: "one run each. in a virtual machine".

Two more were false or unclear only by what was typed, which the README leaves to a person: "monados no longer takes less time than NixOS default", and "The card answers sooner" where a third thing answers later.
