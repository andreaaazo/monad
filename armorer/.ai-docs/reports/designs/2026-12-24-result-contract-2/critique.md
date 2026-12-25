<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the design of the contract of a result, word for word

The verdicts are in the report beside this folder, "Independent critique". The home folder is written `~`, and nothing else is changed.

## First brief

You are given a design to judge before any of its code ships, and its drafts. You did not write it.

The project is `~/Dev/monad/.claude/worktrees/result-contract/armorer/`, a git worktree. Read first, whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/sources.md`, and `.claude/skills/revisiona/checklist.md` with its "Scale of gravity". They are the bar, with the ADRs in force of the area: `.ai-docs/decisions/0103`, `0110` to `0116`, `0118` and `0119`.

The work:
- the design, `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, whole;
- its drafts, six diffs in `.ai-docs/reports/designs/2026-12-24-result-contract-2/source/`, with the programs and the lists beside them;
- the changes that this design made to ADRs 0118 and 0119 and to `.ai-docs/topics/design/data.md`: `git log -4 --stat` and `git diff 90fc9cd7 HEAD -- armorer/.ai-docs/decisions/0118* armorer/.ai-docs/decisions/0119* armorer/.ai-docs/topics/design/data.md`, from the root of the worktree.

What it answers: `.ai-docs/reports/reviews/2026-12-24-design-result-contract.md`, 20 findings, two of them blocking, on the design it replaces, `.ai-docs/reports/designs/2026-12-24-result-contract.md`. The signed contract they all start from is `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`, with its `source/`.

The request, as it was given: a corrected design that answers each finding; the two blocking ones closed by a test that fails without the fix; drafts clean for the lint, so that the implementation starts from ready drafts; six pull requests, each one idea, green and reverted alone; and "a general test, not only the cases found: a program that makes random results within the schema, reads each sentence and compares it with the numbers, so that the next false sentence is found by the test and not by a critic". The answers in its "To decide" are taken: do not judge whether they were the right ones, but whether the design does them, and whether what it says of them is true.

A copy of the monorepo with the six diffs applied is ready at `~/.claude/jobs/4c8f8c6a/tmp/steps/`. Make your trials there, in place, and put back what you change with `git checkout -- <file>`; make no other copy, the disk is nearly full. Go is `~/.local/share/mise/installs/go/1.27.5/bin/go`; from `armorer/` in that copy, `GOMAXPROCS=4 go test ./internal/result ./results` takes a few seconds. The lint, from the root of that copy: `MISE_TRUSTED_CONFIG_PATHS=$PWD tools/checks/scripts/go/lint armorer`.

By words: no `WebFetch`; no long test, each command under a minute; nothing written in the worktree; no `rm -rf`; nothing opened below `../assets/`; other programs run on this machine, stop only your own.

The question: find what is wrong. Each finding with evidence anyone can rerun.
- Does it do what was asked, no less and no more?
- Can you make a result that the drafts accept and whose sentence, foot, title or piece is false, names nobody, or stops the program? Can the general test miss it, and why?
- Does each test see what the design says it sees? Break the code or the schema, and run them.
- Is each number and each claim of the design true, when you run it again?
- Can each increment ship, and be reverted, alone and in its order? Are the plan and its docs complete for who implements it?
- Is each one-way door given its plan?

Return the table and the lines that your definition asks for.

## First reply

- Given: the second design, its six drafts with their lists and programs, the ADRs, the first review, and a copy with the six diffs applied. Not given: the reason for any choice beyond those files. The design states its own confidence ("0, and 0 on 240,000 other seeds"; "it finds both"); I ignored it.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.
- Paths are relative to `~/.claude/jobs/4c8f8c6a/tmp/steps/armorer/`. The copy is restored (`git status` is clean) and the worktree is untouched.

**In short: not ready.** The general test is a real second reading, but it is blind in exactly the places where false text still passes. In findings 1 to 6 both the schema and the reader accept the result.

"Base case" below means: kind `things`, unit ms, `better: less`, rule apart and 10%, `NixOS default` (said "the NixOS default") with runs 38, 38, 39, then `monados` with 25, 25, 26. I ran each case through `readContract(t).refuses`, `Read`, `Judge`, `Title` and `Pieces`, and through `textsOf` (the general test).

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A slide, a sheet and a cover call points "per cent", and the general test accepts it.** With unit `%` and `{unit}` in `difference` (the form the examples use), 40% against 20% gives the slide "20 % less load of the CPU with monados than with NixOS: 20%, not 40". The true share is 50% less, or 20 points. The cover says "20", "less % of the CPU:". The image of the same result says "−20 points", so one result has two claims. This breaks ADR 0111, by the user: "A share is said in points". It is also the fault for which Choice 3 refuses "% of the CPU". | blocking | `internal/result/spoken.go`, `told` (`unit = " " + said.Result.Unit`) and `fill`; `sayHeld` in `claim.go` maps to points, the canvases do not. `results/canvas_test.go`, `led`, takes `" " + text.Unit` and never asks for points. Of the 4,000 fixed seeds, 23 reach a slide that starts "N %" and 17 a cover with a bare number (seed 3927: "555.3 % more"). All pass. No published result has the unit `%`, so the published tests cannot see it. | reproduced | a decision of the user that a canvas may say "20 % less" for 20 points; or a test that fails on seed 3927 |
| 2 | **A title says the opposite of the data when its two words are the natural ones for time.** In the base case `monados takes a [shorter\|longer] time` prints "monados takes a longer time", where it takes 34% less. `[sooner\|later]` and `[smaller\|larger]` do the same. This is the class the first review called blocking, and ADR 0118 says "the two words the right way round". `wrongWay` knows only more, higher, greater, less, fewer, lower and the good and bad words, although `short` and `long` are the contract's own `ways`. **The general test would see it, but its generator never makes it:** `title()` offers only `[longer\|shorter]`, and its "rarely" branch crosses less/more and better/worse, not this pair. The design does not list this as a limit: it names only typed words such as "quickest". | blocking | `internal/result/words.go`, `rising`, `falling`, `wrongWay`; `results/random_test.go`, `title`. I added `"[shorter\|longer]"` to that `from.word(...)`: 25 of the 4,000 seeds fail, as "it is not shorter at 'Fedora 43 takes shorter time than NixOS default'". `taken.jsonl` line 23 holds `[sooner\|later]` as "words of no way", though they have one. | reproduced | the design listing the reversed pair as a limit. The schema does say "the higher value first" and "It is prose: no check reads whether it is true", but G3 says every sentence is true |
| 3 | **"Best" still gets into a title, and is false.** ADR 0118 and `data.md` say that no title says "best", "highest", "lowest" or "worst". The ban covers only the text outside the brackets. With three things at 38, 25 and 10 ms, `monados has the [worst\|best] speed` prints "monados has the best speed", while the third is at 10. `[slowest\|fastest]` prints "monados is the fastest". This is the very sentence that Choice 3 lists as "what passed before". | important | `words.go`, `Title.check` removes the pairs before it applies `byHand`; `winning` and `losing` accept best and fastest. `taken.jsonl`, "a title that chooses the best by the data", **requires** it to pass. The generator has no extreme word. Allowed now, it is a major version to close after 1.0.0. | reproduced | the ADR and `data.md` saying "outside the two words", with extremes refused where there are three things |
| 4 | **A title may put the thing that leads after "than", and is then false.** In the base case `NixOS takes [more\|less] time than monados` prints "NixOS takes less time than monados". It takes more. "The default takes…" does the same. "NixOS" is the everyday name, but this result's names are only "NixOS default" and "the NixOS default", so `titled` finds no name before and accepts the leading one after. The data can decide this: after "than", the leading thing is always wrong. | important | `internal/result/page.go`, `titled`: `thing != lead && (…)` never refuses the lead after the words. `results/page_test.go`, `subject`, says that another thing "stands only after 'than', which is always the first", but it cuts the text at " than " and reads only the start. The generator only ever writes "than" and the first name. | reproduced | a sentence that is true with the leading thing after "than" |
| 5 | **The image of a README leaves out the statistic and the number of runs when the groups differ in size or one is missing.** Its foot is then "0 ms, less is better, lowest first. … In a virtual machine": nothing says median or mean, nor how many runs. By ADR 0116, signed by the user, the gate refuses every piece, "the image of a README too, that leaves out one of its words". `parts()` counts the statistic as such a word, so the reading writes an image that its own list calls incomplete. `Check` never notices, because it compares for equality first. | important | `internal/result/canvas.go`, `footAlone`: `count != ""`; `foot.go`, `count` returns "" when not `even()`. The general test holds the same omission as right: `page_test.go`, `countOfThings` returns when the counts differ. 281 of the 4,000 seeds give an image with neither "median of", "mean of" nor "one run". A page and a slide do say "Medians of 3 runs and of 4". | reproduced | a decision that an image with unequal groups may leave the statistic out |
| 6 | **Two things can still look the same, or have no visible name.** ADR 0118 says "a text holds no character that nobody sees" and "two things never share the name". Accepted by both sides: names U+3164 and U+2800, whose image rows show only "38" and "25"; "disko default" and the same with a non-breaking space, or with two spaces; "Più" composed and decomposed, "with Più than with Più: 25 ms, not 38"; "monados" and "monados" with U+034F, U+FE0F or U+E0041 inside. | important | `words.go`, `unseen` is a short list of ranges; `read.go`, `refuseShared` compares lower case only, with no normal form and no folding of spaces. The generator's one unseen character is U+200B, which is on the list. The double and the non-breaking space need no ill will: a copy and paste makes them. | reproduced | either claim narrowed in the ADR, with these cases among the limits |
| 7 | **An image puts a value beside a name that ends in a figure, which a cover refuses.** "Fedora 42 38" and "Fedora 43 25" are rows of the image. Choice 3 and row 13 of "What differs" call "Fedora 43 38" a fault, and fix the cover alone. The rows are plain text by Choice 2, so a drawing has no other field to part them. | important | `canvas.go`, `images`: `group.Thing.Name+" "+value`; `endsInFigure` is read only in `coversOf`. `canvas_test.go` uses `twoFigures` only in `cover`. 630 of the 4,000 seeds make such an image, and none fails. | reproduced | an image that carries name and value apart, or a decision that this reads well there |
| 8 | **The closed word lists are not held word by word, against what ADR 0118 says.** Its "Confirmation" promises in `refused.jsonl` "a case for each closed value". I took one word at a time out of the reader's `outside` list and left the schema as it is: 12 of 23 words go with the refusal, agreement and `FuzzReaderTakesOnly…` tests green: worse, slower, higher, greater, double, triple, win, winner, beat, beats, lose, loses. For "slower" and "greater" I ran both packages whole: green. So a name such as "the slower one" could pass the reader, and no test would say so. `source/rules_test.go` works on whole rules, so its 332 do not show this. | important | Overlay of `words.go`, one word replaced, then `go test ./results -run 'TestReader\|TestSchemaAndReader\|FuzzReader'`. "greater" taken out of `rising` also leaves both packages green. | reproduced | a case for each word, or a loop over the list |
| 9 | **"A unit may not miss" is a hope for a short unit.** With unit `s` and `whole` "{word} time to read the file's head", the "s" of "file's" counts as the unit. The slide says "25, not 38" and the cover "monados 25, NixOS default 38", with no unit in the words. The general test is weaker still: `strings.Contains(words.Whole+text.whole, text.Unit)` is true of any text that holds an "s". | minor | `words.go`, `joins`: an apostrophe is not a letter; `canvas_test.go`, `slide`. On the slide the zero still says "0 s". | reproduced | a refusal of that phrase |
| 10 | **A canvas and an image never say `basis`.** When a run is itself "the median of 3 moves", the slide says "each value is the median of the 3" and "Each line is a run", and only the page adds what a run is. All 25 slides of the 4,000 seeds that have a `basis` leave it out. Neither "Non-goals" nor the limits say so. | minor | `result.based()` is called only in `sentenceWith` | reproduced for the omission; inferred that it matters | a line that accepts it, or the signed reading doing so on purpose |

**Why the general test misses them.** There are two separate causes, and the design's "Risk" names only the first.
- Its reader shares the author's blind spot: findings 1, 4, 5, 7 and 9.
- Its generator never makes the case: findings 2, 3, 4 and 6.

The planted faults change the code, never the generator. So "73 of 74 seen" says nothing about the second cause. A list of what the generator can type (title pairs, extremes, names after "than", look-alike names) belongs beside the seeds, and in "What would prove it wrong".

**The one-way door.** The way back by `oneOf` is planned for names and fields. But findings 2, 3, 4 and 6 are rules that are too open, and by the design's own rule closing them after 1.0.0 is a major version. Settle them before the first pull request, which carries the schema, or list them for the confirmation of the user.

**Not verified:** the rows for the first design (2,123 and 730 seeds), the 240,000 other seeds, the pixel widths of Choice 2, the side-by-side run of 3,160 results, and the whole of `faults.py`, which I read with its output but did not run again.

- Runner-up: for Choice 2, `Plan`'s rows with fields (name, value, verdict). It closes finding 7 by construction, since name and value never meet in one text, and it lets the check ask who owns a value instead of reading a string. The design rejects it as "a type that only a drawing needs", but the image is met as a drawing, and increment 4 of the foundations would have to split "Fedora 43 38" again, which cannot be done safely. For Choice 5, `Plan`'s table of rules with a witness each would have closed finding 8.

- Right as it is:
  - The two blocking findings of the first review are closed: the image names each thing, and slow and fast go with slower and faster alone.
  - Each increment ships in its order: I took the diffs off from the last, one at a time. At each of the five steps the tests of the packages there pass, and the lint says "0 issues". With all six, every package of the module passes, and so does the lint.
  - `rules_test.go` gives what the design says: 332 rules, 111 that no case notices in the first increment.
  - The counts hold: 175 refusals, 43 right texts, 70, 35 and 24 rows, 45 signed answers, 1,174 lines of schema.
  - The long run works as written: 15 s of fuzzing, 80,226 runs, no fault found (its blind spots are above).
  - The verdicts: a second level from a zero base, over 100%, a third thing missing and a rule without `apart` all gave right numbers. I found no false verdict.
  - No accepted result that I tried stopped the program.
  - A schema rule on one side alone (`maxLength: 60` on the measure) passes every test, as the limit of Choice 5 says.
  - Dropping the statistic from the image of three is seen by three tests.
  - ADR 0119 and the text of pull request 6 state the change of the signed "clock" openly.

## Second brief

Your ten findings were judged and the drafts corrected: read the corrections again, and find what is wrong in them.

The work, committed at `96249131` in the same worktree:
- the design, `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`: Choices 1, 2 and 3, the pre-mortem, the tests, the plan, "What differs from the signed reading", "To decide", and the verdicts on your findings under "Independent critique";
- the six diffs and the lists in its `source/`; what changed since you read them is `git diff 18a652c8 96249131 -- armorer/.ai-docs` from the root of the worktree;
- ADR 0118 and `.ai-docs/topics/design/data.md`.

Two answers were taken on your findings, by the session that answers for the user. Do not judge whether they were the right ones, but whether the drafts do them:
- your 2 and 3: the two words of a title are a closed list of pairs, turned by what is better; the refusal prints the pairs allowed and says, for the measure of that result, which of the two words would come out. Each title already signed must pass, held by a test that says which document they come from and how many they are;
- your 7: a colon stands between a name and its value wherever the two are on one row, on covers and sheets and in the text of an image too.

And one rule: each case that you found by hand must be found by the general test too, from now on.

The copy at `~/.claude/jobs/4c8f8c6a/tmp/steps/` holds the corrected drafts, one commit for each of the six steps, on the same base as before. The same limits as before, by words: trials in that copy alone, in place, put back with `git checkout -- <file>`; no other copy; no `WebFetch`; no long test, each command under a minute; nothing written in the worktree; no `rm -rf`; nothing opened below `../assets/`; stop only your own programs.

The question, with evidence anyone can rerun:
- Your two blocking findings, 1 and 2, first: is each closed, in every sentence, title, foot and piece that could say it? Does a test fail when its correction alone is taken away?
- Then your other eight: is each closed, or named as a limit as the design says?
- Did a correction break something that was right, or refuse a result that is honest?
- Is each number and claim that changed in the design true, when you run it again?

Return your table and the lines that your definition asks for, with new findings numbered from 11, and one line for each of the ten that says whether it is closed.

## Second reply

- Given: the corrected design at `96249131`, its six diffs, lists and programs, ADR 0118, `data.md`, my first reply, and the copy with one commit for each step. Not given: how the two answers of the session were reached. The design states its own confidence ("each case that it found", "all are seen", "0 on 240,000 other seeds"); I ignored it and ran what I could again.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.
- Paths are relative to `~/.claude/jobs/4c8f8c6a/tmp/steps/armorer/`. The copy is clean at `2a2546a`. I wrote nothing in the worktree. It showed two uncommitted files at the end (ADR 0119 and the design); they are not mine, and I judged `96249131`.

**In short: not ready, for one point.** Finding 1 is closed. The answer on titles was carried out as given, but it makes the draft refuse a true title and accept its false reverse (finding 11). The other points are smaller: the general test still does not type every case I found, and several numbers are stale.

"Read example" below is `read` of `results/testdata/examples.json`: MiB/s, more is better, `disko default` at 395.1 and `monados` at 1,291.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 11 | **On a speed, the closed pairs refuse the true title and accept the false one.** In the read example monados is three times as fast. `monados takes a [shorter\|longer] time` is true there, and is refused. `[longer\|shorter]`, which the refusal prints as allowed, gives "monados takes a longer time". `[less\|more] time` does the same: refused, while `[more\|less]` gives "monados takes more time". Before the correction, "shorter" and "longer" were unknown words and the true form passed. **The list of refusals holds the fault as right:** "a title with shorter for the higher value" is on `read`, where that title is true. | blocking: the class of finding 2, and the correction steers the writer to it | Both titles put on `example(t, "read")`: schema and reader agree each time, and `textsOf` finds no fault. The general test's `higherWord` takes "longer" as true whenever the number rises, whatever the unit. Its generator already makes the case: seed 2962, in MiB/s, says "takes longer time" and passes. MiB/s is a common unit of the disks. No published result has a title yet. The row of ADR 0118 "a word is right by the list and false for the measure" names a hope for a wrong word; it does not say that the right one is refused. | reproduced | a rule that tells a time from a rate, or the words about time refused where the measure is no time, or this written as a limit, with the case moved to a result in time |
| 12 | **`better` does not say which of "sooner" and "later", or "faster" and "slower", is true.** For "Battery life" in hours, more is better: `runs out [later\|sooner]` and `drains [slower\|faster]` are true, and both are refused. The pairs offered give "The battery of monados runs out sooner" and "drains faster", for the one that lasts longer. The message contradicts itself: it says that "later" would be said of a higher battery life, which is right, and refuses it. With no `better`, "sooner" and "later" cannot be used at all. | important | `internal/result/words.go`, `turned`. Tried with 5 and 8 hours: accepted by both sides, with no fault from the general test, whose `goodWord` holds "sooner" and "faster". | reproduced | the same as 11 |
| 13 | **The general test does not type each case I found, against the rule and the design** ("the generator types now each case that it found"). I allowed one false pair at a time in `turned`. With `smaller\|larger`, `sooner\|later` where less is better, `at once\|later` there, or `slowest\|fastest` with `fastest\|slowest`, `FuzzEveryWordIsTrue` stays green. The first, second and fourth are pairs of my findings 2 and 3. Also green: `fewer\|more`. Only `shorter\|longer`, `lower\|higher` and `best\|worst` are seen. | important | Add the pair after `"larger\|smaller",` in `turned`, then `go test ./results -run FuzzEveryWordIsTrue -count=1`. The 12 pairs in `random_test.go`, `title`, lack them; the free pick of two among 26 words comes once in 24 titles, so 4,000 seeds do not reach them. The listed refusals do hold `smaller\|larger` and `fastest\|slowest`. | reproduced | the four plants failing the general test |
| 14 | **After "than" with a space that does not break, finding 4 is open again.** `NixOS takes [more\|less] time than<U+00A0>monados` prints "NixOS takes less time than monados", where it takes more. The design's limit covers a name that the result does not hold, but here the data does hold the name after "than", and ADR 0118 says "after 'than' only another". "next to monados", "compared with monados" and "Than monados, NixOS takes…" pass too; those are nearer to the limit. | important | `internal/result/page.go`, `titled`: `strings.Cut(…, " than ")` with plain spaces. The reader accepts U+00A0 inside a text, and `refuseShared` now folds it, but this line does not. The general test cuts on the same plain " than ". | reproduced | a refusal of that title |
| 15 | **The seeds in the verdicts are not those of the drafts committed.** With each fault of `faults.json` laid alone, I count: finding 1, 61 seeds and not 66; finding 4, 13 and not 16; finding 5, 87 and not 88; finding 7, 1,062 on an image and not 1,105, and 326 on a cover and not 328; finding 6, 12 to 29 and not 13 to 29. Findings 2, 3 and 9 agree (2, 3 and 1). The seeds are fixed, so the numbers were taken before a later change to the generator. | minor | the overlay of `source/faults.py` with `-run FuzzEveryWordIsTrue`, counting the distinct `--- FAIL: FuzzEveryWordIsTrue/seed#…` | reproduced | the same command giving the design's numbers |
| 16 | **"A case for each forbidden word" is not true of three.** "more", "less" and "fewer" have no typed case in `refused.jsonl`. `faults.txt` shows it: taking out "more" or "less" fails only the broken members, and "fewer" only `FuzzReaderTakesOnlyWhatTheSchemaTakes`. The design says that all 32 are seen "by the listed cases". Every word is seen by some test, so finding 8 is closed in substance; the claim is not. | minor | `source/faults.txt`, "a word taken out:"; the three words stand in `refused.jsonl` only as directions and pairs | verified | a line of `refused.jsonl` for each |
| 17 | **"This one alone sees 65" reads as more than it is.** 65 of the 123 faults are seen by the general test, and only 2 by it and by no other: "pairs written as none" and "two outcomes that touch". | minor | count of `source/faults.txt` | verified | a clearer sentence |
| 18 | **"Each letter with its accent is one character" holds for one range alone.** Only U+0300 to U+036F is refused. "ガ" and the same with U+3099 apart pass as two names of two things that look alike. In the other direction, an honest name such as "ọ̀", which has no single character, is refused, and is told to write what cannot be written. The general test holds yet another rule: it faults an honest "हिन्दी" that both sides accept, and the generator never types it, so nobody sees the three disagree. "No character that nobody sees" is not whole either: U+1BCA0 inside "monados" and U+1D159 alone pass. | minor | `words.go`, `unseen`; each name tried on both sides and through `textsOf` | reproduced | the ADR saying which marks and characters it means |
| 19 | **A share under another name still passes as "pct" or "％"** (the full-width sign). 40 against 20 gives "50% less time…: 20 pct, not 40", while the unit "%" gives points. ADR 0118 refuses "a share under another name". | minor | `inShares` in `words.go`; both units accepted by both sides | reproduced | the two in the pattern, or named among the limits |

**The ten:**

1. **Closed.** Slides, covers, images and pages of a "%" measure all say points: held, mixed, too little, one level at zero, and with slower and faster. With its correction alone taken away, 61 seeds of the general test fail, and listed cases too (by `faults.txt`).
2. **Closed for a measure of time, open for a speed and for a time where more is better:** 11 and 12. With `shorter|longer` allowed again, 2 seeds fail.
3. **Closed.** No extreme passes inside or outside the two words. The general test sees `best|worst` and not `fastest|slowest` (13).
4. **Closed with plain spaces, open with U+00A0** (14). The name that the result does not hold is a named limit, fairly put.
5. **Closed.** "medians of 3 runs and of 2", one thing missing, and one run against two all read right; 87 seeds.
6. **Closed for the seven names I gave;** the wider claim is not true (18).
7. **Closed.** The colon stands on images and in every form of a cover. A name with a colon of its own reads "host: 5: 25": odd, not false.
8. **Closed in substance.** Each of the 32 words fails some test by `faults.txt`; the claim about listed cases is wrong for three (16).
9. **Closed.** Straight and curly apostrophes are both refused.
10. **Named as a limit,** in "Non-goals", with the increments that decide.

- Runner-up: for a title, the option that question 7 did not list: the data chooses the pair from a fact of the measure. The contract already types most of it: `ways` says short and long, low and high, or slow and fast. A title whose words about time are allowed only where `ways` is short and long would refuse the false title of finding 11, and with it "takes longer" of a speed. The closed list wins on being short, but it takes the way of the number for the way of the word.

- Right as it is:
  - The six diffs come off in order from the copy, and each step passes its tests with "0 issues" of the lint.
  - The 13 signed titles pass. `titles.py` run again: 15 results with a title, 13 titles, "13 signed, 13 in the tests"; `states.json` adds none.
  - The refusal of a pair prints the pairs allowed, and says for that measure which word goes with which value, as the answer asks.
  - `rules_test.go`: 340 rules, 112 that no case notices. The counts of 220, 51, 13, 39 and 32 rows, and of 1,198 lines, hold.
  - `faults.txt`: 123 faults, 122 seen, 27 of the review, 18 of mine with 17 seen by the general test, 32 words.
  - `covers.py` gives the four signed widths to the pixel, and loses the cover the design names. The claim about all 77 cannot be run again: `covers.jsonl` keeps three.
  - A stray bracket and a nested pair are refused by name, and a capital at the start of a title passes.
  - Not run again: the rows of the first design, the 240,000 other seeds, the side-by-side run of 3,160 results, and the faults outside "critic:", which I read in `faults.txt`.

## Third brief

Your nine new findings, 11 to 19, were judged and all accepted, and the drafts corrected a second time: read these corrections alone, and find what is wrong in them. Judge first whether 11, 12, 13 and 14 are closed, then 15 to 19.

The work, committed at `eb7e81a9` in the same worktree:
- the design, `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`: Choice 1 (the general test and its faults), Choice 3 (the words), "What differs from the signed reading", the limits, "To decide" (question 9), and the verdicts on your second reading under "Independent critique";
- the six diffs and the lists in its `source/`; what changed since you read them is `git diff 96249131 eb7e81a9 -- armorer/.ai-docs` from the root of the worktree;
- ADR 0118 and `.ai-docs/topics/design/data.md`.

One answer was taken on your findings, by the session that answers for the user. Do not judge whether it was the right one, but whether the drafts do it, and whether what the design says of them is true:
- the unit decides, with no new field. A time takes `[longer|shorter]`, `[later|sooner]`, `[later|at once]` and `[slower|faster]`; a rate takes `[faster|slower]`; any unit, known or not, takes `[more|less]`, `[more|fewer]`, `[higher|lower]`, `[larger|smaller]`, `[grew|shrank]`, and `[better|worse]` turned by `better`. Words of time in a title that holds or in a phrase only where the unit is a time, words of speed only where it is a rate;
- and a way to stop: if a class of false titles is still open, no rule is added. The list shrinks. So for each false sentence you find, say whether it comes from the two words that the data chooses between, or from what a person typed around them: the design names the second as a limit, and says so.

The rule of before still holds: each case that you found by hand must be found by the general test too. `source/faults.txt` says which tests see each fault; the pairs are "a pair let in".

The copy at `~/.claude/jobs/4c8f8c6a/tmp/steps/` holds the corrected drafts, one commit for each of the six steps, on the same base as before. You may run there `go vet`, single tests and small programs of your own, in a new folder under `~/.claude/jobs/4c8f8c6a/tmp/critic/`; put back any file of the copy that you change. The Go is `~/.local/share/mise/installs/go/1.27.5/bin/go`. The disk was nearly full: put `export GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache-critic` before each use of it.

The limits are those of before: write nothing in the worktree, no `WebFetch`, never read `../assets/`, no test over a minute, a few at a time since others use the machine, no push, no message to anybody but your reply. Your reply has the same form: what you were given, the verdict in one line, a table of findings with their gravity, evidence that can be run again and the fix, then what you tried and found right, and your runner-up. Say plainly if there is nothing left that blocks.

## Third reply

- Given: the second correction at `eb7e81a9`, with its design, six diffs, lists, ADR 0118 and `data.md`, and the copy with one commit for each step. Not given: how question 9 was discussed. The brief says that my nine findings were "all accepted"; I judged the drafts, not that.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.
- Paths are relative to `~/.claude/jobs/4c8f8c6a/tmp/steps/armorer/`. The copy is clean at `fa59bd6` and I wrote nothing in the worktree. My probe is `~/.claude/jobs/4c8f8c6a/tmp/critic/probe_test.go.txt`.

**In one line: nothing left blocks the design, but settle finding 20 before the first pull request, because the schema decides it.**

| # | Finding | Gravity | Evidence | Sure | Refuted by, and the fix |
| --- | --- | --- | --- | --- | --- |
| 20 | **A title with two pairs says the same of both things, and one half is false.** On the `read` example, `monados reads a file [faster\|slower], and disko default [faster\|slower]` prints "monados reads a file faster, and disko default faster". It passes the rule on places, since only the first thing stands after the first two words. The writer is led there: the natural `[slower\|faster]` for the second thing is refused, and the refusal offers `faster\|slower`. Neutral pairs do it too: "monados uses more memory, and NixOS default more". | important. It is as false as finding 4 was. It takes a title of an unusual shape, and no signed title has two pairs | Schema and reader accept it, and `textsOf` finds no fault. `Title` in `internal/result/page.go` replaces every pair by the way of one difference, and `titled` looks only around the first pair. **The general test is blind twice:** none of the 8,000 seeds has a title with two pairs, and its reader holds this one for true. | reproduced | **It comes from the words that the data chooses, not from what a person typed around them.** So the design's limit does not cover it: "holds the two words of a title to the values" is untrue for the second pair. **The way to stop does not close it either:** shrinking the list leaves the neutral case. Fix: a title holds one pair. That is less contract, not one more word. It costs one right text, `taken.jsonl` line 24, "reads [more\|less] in a second, and is [faster\|slower]". Or name it as a limit. After 1.0.0 the fix is a major version. |
| 21 | **The words of time and speed refuse honest phrases, and the refusal gives a false reason.** Refused: "in the error rate" of `%`; "in the memory used at boot time" of MiB; "in the speed to read a file for the first time" of MiB/s; "in the speed to read a file" of Mbps; "in the clock rate" of kHz; "in the rate of small reads" of IOPS. The message says "Mbps is no rate" and "% is no rate" to one who measured an error rate. | minor: no false sentence, all 105 published results pass, and opening it later is a minor version | `checkNature` in `internal/result/words.go`; each phrase tried on both sides, which agree. The design says that "fps" and "Hz" get only the neutral pairs. It does not say that a phrase then cannot use the word "speed", nor that "error rate" and "boot time" are refused. | reproduced | Fix: say in the limits what is refused, and in the message "the contract knows no rate in Mbps". |

**False titles that come from what a person typed.** The design names these as a limit, and I agree with it:
- on MiB/s, "keeps one waiting [more|less]", "needs [more|less] milliseconds", "takes [more|less] to read a file", "[larger|smaller] latencies", "a [higher|lower] wait-time";
- on ms, "a [higher|lower] velocity".

I ask for no rule on them.

**The nine:**

- **11, closed.** On a speed, `[longer|shorter]`, `[later|sooner]` and any title with "time" are refused, and `[faster|slower]` is said right. Seeds that fail when a false pair is let in for a rate: `later|sooner` 3, run again.
- **12, closed.** The battery "runs out later" and "drains slower"; `better` turns only better and worse.
- **13, closed for each pair.** The general test sees all 28 wrong pairs by `faults.txt`. I ran four again and got the same seeds: `slowest|fastest` 16, `at once|later` of a time 9, `later|sooner` of a rate 3, `slower|faster` of neither 4. By the same rule, the title of finding 20 must now be typed too, or be impossible.
- **14, closed.** The space that does not break, "next to", "compared with" and "Than monados," are refused in listed rows. 83 seeds, run again.
- **15, closed.** Of nine faults that I ran again, all nine give the seeds of `faults.txt`.
- **16, closed.** `refused.jsonl` holds the three words.
- **17, closed.** 160 faults, 159 seen, 102 by the general test, 3 by it alone: all four counted again.
- **18, closed as narrowed.** The ADR says which marks it means; the marks of other scripts are a named limit.
- **19, closed.** "pct" and "％" are refused; "‰" is a named limit.

- Runner-up: a title with no pair at all when a second thing has a verb of its own. In short, one pair for each title and the shorter list that question 9 keeps in reserve. Its strongest case is that every class of false titles so far came from letting a title say more than one difference.

- Right as it is:
  - **The changed signed answers are honest.** 30 of the 45 rows changed their words or units. I ran the review's `signed.mjs` in `check` mode with the signed `result.mjs` on the new file: "45 results, 0 different". So they are still what the signed reading says, not answers edited by hand. The design could say so; it is stronger than its own sentence.
  - Schema and reader agree on 924 titles, made of 33 units, 7 pairs and 4 nouns.
  - The units are read right: "ms/op" and "ns/op" are neither, "/s", "MiB per hour" and "MiB/ms" are rates, "sec" and "m" are unknown.
  - The six diffs come off in order, and each step passes its tests with "0 issues" of the lint.
  - `rules_test.go`: 375 rules, 107 that no case notices. The counts of 265, 65, 13, 70, 51 and 32 rows, and of 1,366 lines, hold.
  - The two parts stricter than the answers are named in "To decide", as they should be.
  - Not run again: the 240,000 other seeds, the 3,160 results side by side, the 15 seconds of long run, and the faults beyond those nine.

## Fourth brief

Your findings 20 and 21 were judged and both accepted, and corrected at `cded14e3`. Read this correction alone: `git diff eb7e81a9 cded14e3 -- armorer/.ai-docs` from the root of the worktree, and the copy `~/.claude/jobs/4c8f8c6a/tmp/steps/`, rebuilt with one commit for each step.

- 20: a title has its two words once. The schema and the reader refuse a second pair, and the refusal says "compare once: a second comparison is another title, or a sentence in the text". The random results type titles with two pairs, and the reader of the general test knows by itself that the second word is false of the other thing: the fault is "critic, last: two pairs in a title" of `source/faults.txt`. The list of pairs stays as the unit decides it, by the answer of the session that answers for the user (question 10 of "To decide").
- 21: named in "Limits", and the refusal says "the contract knows no rate in …" in place of "… is no rate".
- The words of three refusals are now held by a listed case each (`says` in `refused.jsonl`).
- The longer run had one false alarm, on a true title whose name holds a space that does not break. The reader of the general test compares names with their spaces folded now (`oneSpace` in `results/page_test.go`). Check that this hides no false title.

Say whether 20 is closed, whether the correction broke something that was right, and whether what the design, ADR 0118 and `data.md` say of it is true. The round on words ends here: a new case that prints nothing false goes among the open points and does not hold the design back, and a false sentence does.

The limits are those of before: write nothing in the worktree, no `WebFetch`, no test over a minute, a few at a time, `export GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache-critic` before each use of Go, your programs in `~/.claude/jobs/4c8f8c6a/tmp/critic/`, and any file of the copy put back. Reply in the same form, shorter, with new findings numbered from 22.

## Fourth reply

- Given: the correction at `cded14e3`, its diff, and the rebuilt copy. Not given: how question 10 was discussed. The brief says that findings 20 and 21 were "both accepted"; I judged the drafts, not that.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.
- Paths are relative to `~/.claude/jobs/4c8f8c6a/tmp/steps/armorer/`. The copy is clean at `3430514`, and I wrote nothing in the worktree. My programs are in `~/.claude/jobs/4c8f8c6a/tmp/critic/`.

**In one line: 20 is closed, I found no new false sentence that the data makes, and nothing is left that blocks.** The two points below print nothing false in the drafts, so by your rule they go among the open points.

| # | Finding | Gravity | Evidence | Sure | Refuted by, and the fix |
| --- | --- | --- | --- | --- | --- |
| 22 | **No test holds the order in which a title's names are read, and the general test is blind to a fault there.** The code is right today: with the things `disko default with LUKS2` (38) and `disko default` (75), "disko default with LUKS2 reads a file [faster\|slower]" is refused. If the names were matched shortest first, that title would print "disko default with LUKS2 reads a file faster", which is false, with every test green. | minor: a gap in the tests, not a false sentence | In `namedIn` of `internal/result/page.go`, swap the two lengths in the sort. `go test ./internal/result ./results` stays green, and `textsOf` finds no fault in that title. In `results/page_test.go`, `subject` takes the leading name out of the text first, so "disko default with LUKS2" becomes " with LUKS2" and is no longer seen as the other thing. This was so before this correction. | reproduced | A row of `sentences.jsonl` with these two names. In `subject`, look for the longest name first. |
| 23 | **A title that starts with its two words can name no thing.** "[More\|Less] data goes by with disko default" is refused when it is said of `disko default`, since after the two words only the first thing may stand. `taken.jsonl` has "[More\|Less] time goes by with monados" as a right text. The reader takes it, but that test never asks for the title. | minor: an honest title refused, with a clear message and a rule that the ADR states | The same title through `Title()`. | reproduced | A line in "Limits", or another example in `taken.jsonl`. |

**20, closed.**
- Both sides refuse a second pair: for the other thing, for the same thing, and side by side. The refusal says "compare once: a second comparison is another title, or a sentence in the text".
- With the rule alone taken away, 35 seeds of the general test fail. I ran that fault again and got the same number.
- What is left, "monados reads a file [faster|slower], and disko default too", is false by what a person typed after the two words. The design's limit covers it, and is true now that the two words stand once.

**21, closed.** The limit names the cases, and the refusal says "the contract knows no rate in Mbps".

**`oneSpace` hides no false title that I could make.**
- I turned off the reader's rule on places and ran 48,000 seeds twice, with the old `page_test.go` and with the new one. Both flag the same 1,410 titles.
- Two names that differ only in their spaces are refused earlier, so folding cannot join two things.
- One new line does turn the expected word round, when the first thing stands between two words of comparison. It could pass a false word only in a title with a second comparison, which the contract refuses.

**Did the correction break something that was right?** Only the title with two true comparisons of one thing, "reads [more|less] in a second, and is [faster|slower]". That is what question 10 chose, and it is a listed refusal now. A single pair, a wrong pair, a stray bracket and an unclosed one behave as before.

**What the design, ADR 0118 and `data.md` say of it is true:**
- 161 faults, 160 seen, 103 by the general test, and 29 of mine, all seen.
- The 28 wrong pairs are seen on 4 to 31 seeds: 4 to 9 for a rate, 7 to 12 for a time.
- I ran seven faults again, and each gives the seeds in `faults.txt`, among them 75 for "a thing better than itself".
- 267 refusals, 65 right texts, 13 signed titles, 1,366 lines of schema.
- `rules_test.go`: 375 rules, 107 that no case notices.
- 48,000 seeds, 40,000 of them past the fixed ones, give no fault; 780 of them type a title with two pairs. I did not run the 240,000.
- The six diffs come off in order, and each step passes its tests with "0 issues" of the lint.
- The words on the way to stop match what was done: the contract became smaller, and no list grew.

- Runner-up: the shorter list of pairs. With one pair for each title, its case is weaker than before: it would refuse "faster" and "longer" where they are true, and close no false title that I know of. Keeping the list is the better choice.
