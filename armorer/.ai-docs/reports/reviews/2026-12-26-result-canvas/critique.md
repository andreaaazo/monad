<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the slides, the sheets and the covers of a result, 2026-12-26: the critics' briefs and replies

Word for word, but for the folders of the machine, written as `<the worktree>`, `<the lab>` and `<home>`, and the level of each heading. The lab was a scratch folder of the run, and is gone with it: what the verdicts of critic A rest on is printed again by `source/cases.py`.

Both critics were stopped once by a usage limit, before they had read anything, and resumed with their context.

## Brief A

You review a change of Armorer, the design system of a public monorepo, before it ships. Find what is wrong. Each finding with evidence anyone can rerun.

The work: three commits on top of 19e5e7d8, on the branch feat/write-the-words-of-a-canvas, in the worktree <the worktree> (the project is its folder armorer/):
- 435c750f closes the list of words that deny or multiply in a title and a phrase;
- 2dc527e4 says what the numbers are on a page with no foot;
- 7f66c871 writes the slides, the sheets and the covers of a result.
Read it with `git diff 19e5e7d8..7f66c871` (and per commit with `git show`), from inside your own copy, already made for you with git clone --shared and checked out at 7f66c871: <the lab>/critic-a (project in armorer/). Read and run everything there; never write in the worktree, nor in <the repository>.

Read first, whole: armorer/CLAUDE.md, armorer/.ai-docs/principles.md, armorer/README.md section "A result as data", then the docs of the paths touched: armorer/.ai-docs/code/internal/result.md with its parts in internal/result/ (words.md, unheld.md, verdict.md), armorer/.ai-docs/code/results.md with its parts, armorer/.ai-docs/topics/design/data.md and design/data/contract.md, and the ADRs 0100, 0110, 0114, 0115, 0116, 0118, 0152 in armorer/.ai-docs/decisions/. Write down what they say the change does, then read the code (internal/result/spoken.go, canvas.go, page.go, foot.go, title.go, words.go, results/result.schema.json) and find where it does otherwise.

Do NOT open armorer/.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas.md nor its folder: it is the report of the author, and it holds their conclusions. Do not open reports/systems/2026-12-25-space-and-shape-alternatives.

The bar: armorer/.claude/skills/revisiona/checklist.md. Yours are the sections "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update" and "Design system", with the "Scale of gravity"; and armorer/.ai-docs/principles.md.

What counts most for who asked: a false sentence that can end up on a slide or on a cover; a number that does not say what it measures; an honest sentence refused without saying how to write it instead. Try with data of your own (write small results in JSON, read them with result.Read, Judge, Pieces, Title, Sentence, SentenceAlone, Foot from a scratch _test.go or a main under armorer/ of your copy), not only with the cases of the tests.

Already decided, not to reopen: the list of words is closed and English, one pull request for the three commits, and the choice between a closed list and a title put together by the data is taken before 1.0.0. What the docs name as an open point or as accepted is known: a finding on it needs something new.

Limits: no WebFetch, no long test, no git push, nothing written outside your copy. Run each Go test or mutation as: systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 go test -timeout 60s ./internal/result ./results (from armorer/ of your copy), one at a time. Never run `task check`, `task verify` or the tests of the whole repository.

Return your findings in the shape of your instructions, the most serious first, numbered A1, A2, ...: what is wrong and what breaks in practice, gravity by the scale, evidence with file:line and the exact input and output, how sure, what would refute it. Then the runner-up, and what you tried to break and could not.

## Reply A

- Given: the range 19e5e7d8..7f66c871 in <the lab>/critic-a, the bar, and the docs and ADRs you named. Not given: the author's report, which I did not open. The brief states no verdict of the author.
- State of the copy: HEAD is 7f66c871 and the tree is clean, before and after. My one trial file, `internal/result/zz_critic_test.go`, is removed.
- Tests: `go test ./internal/result ./results` passes (1.9 s and 11.4 s, Go 1.27.5 called directly, because mise does not trust the config of the copy). I ran no mutations; the "Tests" section is not my half.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback.

**Base result for every trial, unless said otherwise**
- kind `things`, measure "Time to read a file", unit `ms`, better `less`, statistic `median`, rule apart + 10%, condition "in a virtual machine" / "VM".
- NixOS 38, 39, 40 and monados 25, 26, 27, so monados is the faster.
- `phrase` is "to read a file". `words` are less/more with short/long, `difference` is "{word} {unit} to read a file", `percent` and `whole` are "{word} time to read a file".

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **A slide, a sheet and a cover drop the `basis` without a word, so their numbers do not say what they are.** The slide says "Each line is a run … each value is the median of the 3" even when each run is itself a median of 100 reads. Only the page says it. With `each` = value/values, a sheet has "Each line is a value, from the lowest; each value is the median of the 3." under "How it was measured", and never says what a value is. The docs promise the contrary: "A slide and a sheet say all: … what a line and a value are" (`.ai-docs/topics/design/data/contract.md`). The omission is written down for an image only (`.ai-docs/code/internal/result/words.md:124`), whose reason, "the page beside it does", does not hold for a slide. `Check()` then refuses a slide whose author adds the basis by hand. The signed slides omit it too (`signed.jsonl:9` has a basis, and its slide does not say it), so this may be inherited. It is still recorded nowhere, and `README.md` does not tell who writes a result. | important | `internal/result/spoken.go`: `each()`, `slidesWith()` and `labels()` never read `Result.Basis`; only `based()` in `page.go` does. Input: base + `"basis": "the median of 100 reads"`. "100 reads" is found in the pieces of: slide no, sheet no, cover no, image no, page yes. `slide_test.go` has no mention of `basis`, so the general test cannot see it. | reproduced | A doc or a decision that says a slide and a sheet leave the basis out, or a form that holds it |
| A2 | **A phrase may say "without" of a thing of the result, and the slide, the cover and the page then contradict themselves.** The change closes this for a title (`checkWithout`), on the ground that "what is done without one is done by the other". The phrases get only `denied`, which has no "without". So the cover reads "33% / less time to read a file without monados, ms: / monados: 26, NixOS: 39", and the slide "33% less / time to read a file without monados with monados than with NixOS: 26 ms, not 39." The realistic form is a thing called LUKS2 and a phrase "time to boot without LUKS2". No doc names this gap. ADR 0152 and `README.md` limit the rule to titles without saying that phrases escape it. | important | `internal/result/words.go`, `checkPhrases()`, against `title.go`, `checkWithout()`. Input: base, with `percent` and `whole` = "{word} time to read a file without monados" and `phrase` = "to read a file without monados". `Read`, `Judge` and `Pieces` all accept it, with the texts above. | reproduced | A refusal by `Read()` of that input, or a doc line that accepts it |
| A3 | **The rule on names passes the false form of a comparison and refuses the true one.** Passes, and prints a falsehood, since monados is the faster: "Compared with monados, files open [slower\|faster]" gives "Compared with monados, files open faster". So do "Unlike monados, a file opens faster" and "Before monados, files opened faster". Refused as `ErrOther`, though true: "Compared with NixOS, monados is [slower\|faster]" and "Files open [slower\|faster] compared with NixOS". This is more than the known "a list is never finished". `misplaced()` already refuses "than" before the pair because "what follows it is what the difference is from", and these words do the same job. The false titles also follow the naming rule of `README.md` to the letter: "before the two words name only the thing that is compared with the first". The warnings there name "far from", amounts, "much" and "in every run", never this family. | important | `internal/result/title.go`, `misplaced()`. Input: base + `title.holds` as quoted. Output of `Title()` as quoted. | reproduced | A line in `README.md` or "Open points" that names a comparing preposition before the thing. At least that line and its case are due; the general cure is the choice already set for 1.0.0. |
| A4 | **The comma rule for "without" does not hold what the docs claim.** ADR 0152 says that "without" "never names a thing of the result", and `README.md` "never of a thing that the result measures". The check reads only up to the first comma. "Without a network, or monados, a file is read [slower\|faster]" prints "Without a network, or monados, a file is read faster", the very falsehood the rule was written for. A list of two or more things left out is enough. | minor | `internal/result/words.go`, the pattern `without` (`[^,\[]*`), and `title.go`, `checkWithout()`. Input: base + that title. | reproduced | `Read()` or `Title()` refusing it |
| A5 | **Common honest words are refused, and the refusal does not say how to write them.** "times" catches the plural of time: "monados has [longer\|shorter] boot times", `whole` "{word} response times of a server" and `phrase` "in response times" are all refused, for a unit in ms. "…fold" catches scaffold: "{word} time to scaffold a project". For a title the advice is to leave the word out, write "the two words alone", and use "Without a network, ". For a phrase it is "say what was measured, with no word that denies or multiplies, and no amount". Neither says "write time". In a phrase, "{word} time to read a file with no cache" is refused without the hint that "without a cache" passes, a hint that the title does give. ADR 0152 lists the honest titles it refuses ("three times a day", "nothing else runs", "almost full"), and not this one, which is likely the most frequent of a time. | important | `internal/result/words.go`, `denying` (`times`, `[inWord]*fold`) and the text in `checkPhrases()`; `title.go`, `checkDenials()`. Each input above returns `typed by hand … has "times"`, `"scaffold"` or `"no"`. | reproduced | A refusal that says "write time in the singular", and "without" for "no" in a phrase; or the plural and the fold words passing |
| A6 | **A title that names its things as asked is refused with advice that it already follows.** Things: "disko without LUKS2" (short "plain") and "disko with LUKS2" (short "LUKS2"). The title "disko with LUKS2 is [slower\|faster] than disko without LUKS2" is true and names each thing in its place. It is refused: `has "without LUKS2": say it by its name of the thing that the difference is of: without one, it is said of the other`. The way out is "LUKS2 is [slower\|faster] than plain", which passes. `README.md` says so ("has another in its `said` or its `short`"), and so does the branch `renamed()`, which is never reached here because `namesIn()` returns first. | minor | `internal/result/title.go`, `checkWithout()`: the first `if` returns before `renamed()`. | reproduced | The refusal naming `said` or `short` for that input |
| A7 | **No form of a cover has the address of its data, and `Check()` refuses one that adds it.** ADR 0114 rejects the option "The address left out", since "some covers do not say where the data is". `.ai-docs/topics/design/composition.md:45-46` says that the method, when it is left out, "leaves its address". The later cover forms drop the statistic and then the runs, on the ground that "the page it leads to says them", and nothing in the words leads there. Neither `words.md`, `contract.md`, `README.md` nor "Open points" says who places the address. | minor | `internal/result/canvas.go`: `Piece` is "all the words of one piece", and has no such part. `spoken.go`, `labels()`. A search for "address" in the docs of the two paths and in `topics/design/data*` finds nothing. | verified for the absence, inferred that it is meant to be here | A doc that gives the address to who draws the piece, outside `Check()` |
| A8 | **A phrase may end with a full stop, or hold a double space, and it is printed in the middle of a sentence.** `whole` "{word} time to read a file." gives "33% less / time to read a file. with monados than with NixOS: 26 ms, not 39." "{word}&nbsp;&nbsp;time" with two spaces prints a claim followed by " time". The contract refuses a full stop on the basis, a reason and a `long`, but not here, where it breaks the sentence in two. | minor | `internal/result/words.go`: `ending` lists `basis\|long\|missing` only; `wordAlone` takes any text after the space. | reproduced | `Read()` refusing both |
| A9 | **Two rough texts of a rate.** (a) With `difference` "{word} reads {unit}" and unit "per second", a cover says the unit twice: "60 / more reads per second: / … / Per second, median of 3 runs, VM". A slide says "60 per second more / random reads per second". (b) `Check()` of a slide with an added sentence ("Never trust it.") answers only "write one of its forms to the letter, spaces too": it never names the words that are too many. | minor | `internal/result/spoken.go`: `labels()` adds the unit whenever `rate()` is true, also when `unitFilled()`. `canvas.go`: `Check()` lists only what is lost. | reproduced | Output without the repetition; a refusal that quotes the extra words |

**By the scale:** no blocking finding. A1, A2, A3 and A5 are important, so the change is "ready with fixes".
- A2 is a check of the kind that already exists for the title.
- A3 and A5 need at least a line in `README.md` and in the refusals.
- A1 needs either the words on the slide and the sheet, or a recorded choice.
- What A2, A4 and A8 close, and what A5 opens, is cheaper before 1.0.0. After it, closing is a major version.

**Runner-up:** the title put together by the data.
- A3 and A4 are its strongest case. Both pass with every word of the list in force, and A3 passes while obeying the documented naming rule, because the fault is in what a preposition does to a name and not in a word that denies.
- The closed list also costs honest titles that the count of 82 did not hold, such as "boot times", so "all pass" is true of that sample only.
- A middle form was not compared in ADR 0152: allow before the pair only the thing itself or no thing, and let an opening complement ("Without …, ") hold no name of a thing at all, whatever its commas. It would refuse all four false titles of A3 and A4, and should keep the signed "Without AES in the processor, monados …".
- This does not reopen the choice, which stands for before 1.0.0. It is new evidence for it.

**Right as it is** (tried, and could not break):
- Words and signs: rise and fall, a share, points, a claim in the unit, a first level of 0, fewer and more. The word, the way and the sign agree in each.
- Different numbers of runs: a slide names each ("2 with monados and 3 with NixOS"), and a cover leaves the count out and keeps the condition.
- A miss: "37.5 ms, not 39.0. They are less than 10% apart." is true, and the decimals agree across the page, the slide and the cover.
- A level that is none leaves the zero to it, and a cover says "0" alone.
- A rule without `apart`, with runs that mix: the slide gives "The rule asks 10%" and never says that no run reaches the other.
- Three things, or a third one missing: slide and cover are refused by name, with where to go instead.
- "than" in a phrase, and a figure that the result does not hold in a title, are refused by name and place.
- The accepted limit "10% of 0 ms" and "time saved" / "time wasted" are as the docs say.
- Reversibility: no kept data and no program that calls the package yet, and the contract is unreleased. The narrower schema is a two-way door today, and its line is in `CHANGELOG.md`.
- State, start, storage and deployment: nothing in the change reaches them. No token or component changes.

## Brief B

You review a change of Armorer, the design system of a public monorepo, before it ships. Find what is wrong. Each finding with evidence anyone can rerun.

The work: three commits on top of 19e5e7d8, on the branch feat/write-the-words-of-a-canvas, in the worktree <the worktree> (the project is its folder armorer/):
- 435c750f closes the list of words that deny or multiply in a title and a phrase;
- 2dc527e4 says what the numbers are on a page with no foot;
- 7f66c871 writes the slides, the sheets and the covers of a result.
Read it with `git diff 19e5e7d8..7f66c871` (and per commit with `git show`), from inside your own copy, already made for you with git clone --shared and checked out at 7f66c871: <the lab>/critic-b (project in armorer/). Read and run everything there; never write in the worktree, nor in <the repository>.

Read first, whole: armorer/CLAUDE.md, armorer/.ai-docs/principles.md, armorer/README.md section "A result as data", then the docs of the paths touched: armorer/.ai-docs/code/internal/result.md with its parts in internal/result/ (words.md, unheld.md), armorer/.ai-docs/code/results.md with its parts (random.md, unheld.md), and the ADRs 0114, 0118 and 0152 in armorer/.ai-docs/decisions/. Write down what they say the change does and what its tests hold, then read the code (internal/result/spoken.go, canvas.go, page.go, foot.go, title.go, words.go, results/result.schema.json) and the tests (internal/result/*_test.go with testdata/canvases.jsonl, pieces.jsonl, sentences.jsonl, signed.jsonl, signed.differs.jsonl; results/*_test.go with testdata/refused.jsonl, taken.jsonl, found.jsonl) and find where they do otherwise.

Do NOT open armorer/.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas.md nor its folder: it is the report of the author, and it holds their conclusions. Do not open reports/systems/2026-12-25-space-and-shape-alternatives.

The bar: armorer/.claude/skills/revisiona/checklist.md. Yours are the sections "Services", "Security", "Dependencies and cost", "Tests" and "What is seen", with the "Scale of gravity"; and armorer/.ai-docs/principles.md. "Tests" is the heart of it: which test fails when each part of the change is reverted or subtly broken? Plant faults of your own in your copy (a condition inverted, a word swapped, a row left out, a branch of the sentence removed, an edge moved by one, a member of the refusal's text wrong), at least twenty, in the lines the three commits add, and say which survive both ./internal/result and ./results. Look too for a test that repeats the expression of the code it judges, so that a false sentence passes both, and for a refusal tested only far from its edge.

What counts most for who asked: a false sentence that can end up on a slide or on a cover; a number that does not say what it measures; an honest sentence refused without saying how to write it instead. Try with data of your own, not only with the cases of the tests.

Already decided, not to reopen: the list of words is closed and English, one pull request for the three commits, and the choice between a closed list and a title put together by the data is taken before 1.0.0. What the docs name as an open point, as accepted or as held by no test is known: a finding on it needs something new.

Limits: no WebFetch, no long test, no git push, nothing written outside your copy. Run each Go test or mutation as: systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 go test -timeout 60s ./internal/result ./results (from armorer/ of your copy), one at a time; restore the file after each fault (git checkout -- <file>). Never run `task check`, `task verify` or the tests of the whole repository.

Return your findings in the shape of your instructions, the most serious first, numbered B1, B2, ...: what is wrong and what breaks in practice, gravity by the scale, evidence with file:line and the exact input and output, how sure, what would refute it. Then the table of the faults you planted with the test that caught each or "survived", the runner-up, and what you tried to break and could not.

## Reply B

- Given: the three commits 435c750f, 2dc527e4 and 7f66c871, in my own copy at 7f66c871, with the bar and the docs. Not given: any verdict. I opened neither the report of the author nor the alternatives folder. I read ADR 0118 with its long lines cut and without its Context, and in `results/*_test.go` only `slide_test.go` whole, the others through their diff.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- Slips in my run:
  - My probe of many conditions first ran beside the fault run. I ran it again alone, and B6 has those numbers.
  - A time limit stopped the fault run with one fault still planted. I restored the file and ran that fault again.
  - The copy now has no change and no file of mine, and is at 7f66c871. Both packages pass there.

Inputs below are laid over the bases of `internal/result/testdata/bases.json`, as the rows of `canvases.jsonl` are. They were printed by a throwaway test calling `Read`, `Judge`, `Title`, `SentenceAlone` and `Pieces`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **A slide and a sheet drop the `basis`, and then say something false.** The schema defines `basis` as "What one value is made of, when it is not a run". With one, the slide still says "Each line is a run… each value is the median of the 2", so its numbers do not say what they measure. The page of the same result does say it. Nothing refuses or warns. `contract.md` says "A slide and a sheet say all", and `words.md` excuses the image alone. The signed reading dropped it too (`signed.jsonl` row 9), so this is an inherited fault, not a regression. No test sees it: `canvases.jsonl` has no `basis`, `results/slide_test.go` never reads it, and `signed.jsonl` row 9 fixes the loss as right. | important | `spoken.go`, `each()` and `slidesWith()`, never read `Result.Basis`. Base `wait`, runs `38,38\|25,25`, basis "the worst case of 100 logins, whose others were not kept". Page: "…Each run is the worst case of 100 logins, whose others were not kept." Slide: "34% less \| time to log in with two than with one: 25 ms, not 38. No run of one is as short. \| Each line is a run, from the lowest; each value is the median of the 2. \| 0 ms, less is better". | reproduced | A doc or a decision of the user that a slide leaves the basis out, written where the user of the contract reads it. Mend: say it in `each()` or beside it, with a row in `canvases.jsonl` and a check in `slide_test.go`. A cover may leave it to its page, if the doc says so. |
| B2 | **A unit that multiplies prints a false slide.** The new list refuses "times" in a phrase and a title, but not in `unit`, which the slide puts right before "more". From 3 to 6, twice as much, the slide says "3 times more". The unit `x` prints "3 x more". The refusal of a typed "times" stops the honest wording and leaves this one open. A size against its source, a compression or a playback speed is a natural use. | important; blocking if a study in view has such a unit | `words.go`, `checkUnit()`, looks only at shares and a first figure. Base `wait`, runs `3,3,3\|6,6,6`, unit `times`, difference "{word} {unit} the size of the source", whole "{word} space on the disk". Slide: "3 times more \| space on the disk with two than with one: 6 times, not 3." Cover: "3 \| more times the size of the source". Neither the README nor the docs name it. | reproduced | A doc that names this limit, or a refusal of `times`, `x`, `×` and `fold` as units, sending to the unit of the measure or to %. |
| B3 | **"fails to" and "stops being" are closed in the singular alone, so a plural subject prints a false title.** This is the same phrase in another number, not one of the known open words ("far from", "by a factor of ten", "much", "in every run"). README and ADR 0152 list the singular and do not say that the plural passes. | important | `words.go`, `denying`. Runs `38,38\|25,25`. "Files with two fail to load [slower\|faster]" prints "Files with two fail to load faster", of the faster one. "Reads with two stop being [slower\|faster]" and "two failed to be [slower\|faster]" pass too. | reproduced | A line of the docs that accepts it. Mend: `fail(s\|ed)?` and `stop(s\|ped)?`, in the schema, the reader, the README and the test list. |
| B4 | **Honest texts are refused, and the refusal does not say how to write them.** "Boot times" is a plain plural and "scaffold" only ends in "fold". Both are told to write "what was measured", which they already do. The refusal never says "write the singular, Boot time". ADR 0152 accepts that some honest titles are refused, "three times a day" among them, on the ground that the refusal helps; here it does not. | minor | `title.go`, `checkDenials()`; `words.go`, `checkPhrases()`. "Boot times are [longer\|shorter] with two": `/title/holds has "times": leave it out, and write what was measured and the two words alone…`. Phrase "in the boot times": `has "times": say what was measured, with no word that denies or multiplies, and no amount`. "The scaffold of two is built [slower\|faster]": `has "scaffold": leave it out…`. | reproduced | A refusal text that gives the way out for these two. |
| B5 | **No test holds what a slide says of two levels written alike but not equal.** `random.md` says that the general test wants "with both" then, and the check is in `slide_test.go`, but one run of 8,000 random results did not reach the case. Break the branch and a slide says "49 ms, not 49", with both packages green. The code is right today. Such levels are in the published data: "Open points" of `result.md` has 49.41 and 48.9, both written 49. | important (missing test) | Fault 101 below: `if first == second` made `if first == second && said.verdict.change.Sign() == 0`. Base `wait`, runs `48,49.41,50\|47,48.9,51`. Right code: "49 ms with both. The runs of the two mix." Broken code: "49 ms, not 49. The runs of the two mix." | reproduced; the survival is of one random run | A run of `./results` that goes red on that fault each time. Mend: this input as a row of `canvases.jsonl`, and in `found.jsonl`. |
| B6 | **`Pieces(Cover)` grows with the square of the number of conditions,** since each cut builds all the rows again and the schema sets no maximum. The reader does guard against a long number. | minor | `spoken.go`, `cuts()` and `labels()`. Run alone: 1,000 conditions took 0.38 s, 3,000 took 2.15 s, for one slide and one cover. | reproduced | No program will ever read a result that it did not write. |
| B7 | **Two small rules can be loosened with every test green.** (a) Two spaces inside a term: the lists take `\p{Zs}+`, but one space alone in "fails to", "stops being", "instead of" and "a third" passes the tests. (b) `renamed()`: drop its check that the title says the name, and a title with "no network" is told to rename a thing it never named, "disko with no LUKS2". | minor | Faults 46, 53, 103, 104 and 105 below. | reproduced for the faults; the wrong advice of (b) is inferred from the code | A row that goes red on each. |

**Faults planted.** 63 count: 56 caught, 7 survived. One more changed nothing, so I left it out, and three did not compile and were written again as 100 to 102. Each ran on `./internal/result ./results`. Short names: Fuzz = `FuzzEveryWordIsTrue`, Listed = `TestReadingSaysWhatIsListed`, Signed = `TestCanvasesSayWhatWasSigned`, Refuses = `TestReaderRefusesByName`, Found = `TestEveryWordIsTrueOfWhatWasFound`, Words = `TestEachTextRefusesTheWordsThatTheDataSays`, FalseCanvas = `TestAFalseCanvasIsSeen`, FalsePiece = `TestAFalsePieceIsSeen`. Main catchers only.

| # | Fault | Caught by |
| --- | --- | --- |
| 1 | `spoken.go`: a missing result counts as judged | Fuzz, Signed |
| 2 | "fewer" looked for in the wrong word | Fuzz, Signed, Listed |
| 3 | way of a rise is that of a fall | Fuzz, Listed, Signed |
| 4 | percent alone from a level of none | Fuzz, Listed |
| 5 | rounding said when not by share | Fuzz, Signed, Found |
| 6 | "before rounding" never said | Fuzz, Listed, Found |
| 7, 8 | rows of a cover 5, then 3 | Fuzz, Listed, Signed |
| 9 | runs that differ seen one way only | Fuzz, Signed |
| 10 | the two numbers of runs swapped | Fuzz, FalseCanvas, Listed |
| 11 | "per second" left off a cover | Fuzz, Listed |
| 12 | the form "3 runs" left out | Signed, Listed |
| 13 | `when` replaced by the conditions | Fuzz, Listed, Signed |
| 14 | "if" removed on a cover | Fuzz, Listed, Signed |
| 15 | unclear covers lose the words of the study | Signed, Listed |
| 16 | "The runs" typed in place of the noun, when they mix | Fuzz alone; no listed row |
| 18 | "as less" for "as short" | Fuzz, Listed, Signed |
| 19 | "No run of" the wrong thing | Fuzz, Listed, Signed |
| 20 | small letter in "less is better." | Fuzz, Listed, Signed |
| 22 | unit of points read from the number when unclear | Fuzz, Listed |
| 23, 24 | zero over a level of none, with no unit and with one | Fuzz, Listed |
| 25 | two equal zeros kept | Fuzz, Listed, Signed |
| 26 | short name ignored for a typed name | Fuzz, Signed |
| 27 | unit on both values | Fuzz, Listed, Signed |
| 28 | wrong reason in the refusal `ErrClaimless` | Listed |
| 29 | "%" added after the phrase of a cover | Fuzz, Listed |
| 30 | the least even cut first | Signed, Listed |
| 32 | `canvas.go`: a tie of closest forms goes to the last | **survived** (known: `unheld.md`) |
| 33 | headings on a slide, not on a sheet | Signed, Listed |
| 34 | "The condition" as a heading | Fuzz, Listed |
| 35 | `equals()` ignores the label | Fuzz, `TestPieceWithoutAWordIsRefused` |
| 37 | `page.go`: "One run of each" lost with a basis, alone | Fuzz, Listed |
| 38 | medians not said of three, alone | Fuzz, Listed, Found |
| 39 | medians not said of two, over a foot | Fuzz, Listed, FalsePiece |
| 40 | `made()` says "one run each" when only one has one | Fuzz, Listed, FalsePiece |
| 41 | `made()` of the first thing only | Fuzz, Listed |
| 42 | `foot.go`: every count given to the first name | Fuzz, Listed, FalsePiece |
| 43 | foot silent of three with one missing | Fuzz, Listed |
| 44, 45 | "barely", then "rather than", off the list | Words |
| 46 | one space alone in "fails to" | **survived** |
| 47 | one apostrophe of n't off | Refuses |
| 48 | "-thirds" lets the plural in | Refuses |
| 49 | no space asked after `{word}` | Refuses |
| 50 | `{unit}` joined to what follows | Refuses |
| 51 | "without" a thing of the result let in | Refuses, `FuzzSchemaAndReaderAgree` |
| 52 | "without" with no comma let in | Refuses |
| 53 | advice to rename a thing the title does not name | **survived** |
| 54 | "With no network" given as the example | Refuses |
| 55 to 58 | a wrong or shorter text in four refusals | Refuses (55, 58), Listed (56, 57) |
| 59 | the phrase of a page not read for denials | Words, Refuses |
| 100 | "The two medians" typed for a mean | Fuzz, Listed |
| 101 | "with both" only of levels that are equal | **survived** (B5) |
| 102 | page with an empty foot | Fuzz, Listed, Found |
| 103, 104, 105 | one space alone in "stops being", "instead of", "a third" | **survived**, each |
| 106 | a canvas with no `words` let through | `TestPieceOfWhatHasNoneIsRefused`, FalsePiece |
| 107 | "with both" without the unit | Fuzz, Signed, Listed |

- Runner-up: for titles, the title put together by the data. B3 is one more way round the closed list, and B4 shows the other cost, since each word added refuses honest titles. It stays shut out for now by the 38 of 82 honest titles that ADR 0152 says it cannot say. I do not reopen it.
- Right as it is:
  - Numbers of runs: on a slide, a page alone and a foot of three, each stood with its own name or in the order of the names, with 1, 2 and 3 runs and with a missing result.
  - "10% of 0.0 ms" from a level of none, and the larger of `percent` and `least`, are both told right.
  - "Not clear" stays "if…" where the runs mix, even from 1,000 to 3,000.
  - Names and units that end in a full stop, "Acme Inc." and "in.", print one stop on a slide.
  - Things with one run, three things and no `words` are refused, each with its way out.
  - `Check()`: nothing I broke in its comparison let a false piece through.
  - Tests that repeat the code: `slide_test.go` works out levels, differences and reasons by itself. Except for the basis (B1) and the unreached case (B5), I found no false sentence that both it and the code pass.
  - Services, dependencies: nothing added. Security: no new surface but B6; Go patterns run in linear time. What is seen: nothing is drawn yet, so no render is due.
