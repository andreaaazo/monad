<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Critique of the implementation of cover-and-sheet-to-copy, 2026-12-30

Two critics, each with an empty context. Their words, but for the folders of this machine.

## Brief A

> You are given one commit, whole, and its bar. Find what is wrong. Each finding with evidence anyone can rerun.
>
> The work: the last commit of <copy>, a clone of the repository (`git -C <copy> show HEAD`). It is increment 1 of the design armorer/.ai-docs/reports/designs/2026-12-30-cover-and-sheet-to-copy.md ("Plan", row 1; "Choices", 2), which was agreed whole. What was asked: "Four commits in a row, one for each increment, each green by itself; first the hole of the slide, which is wrong today in main." Increments 2, 3 and 4 come in later commits and are not here: that they are missing is no finding.
>
> One thing goes past the text of the draft: the item 'For "Not clear"' of "Put your result in", with its names in the test. Judge whether it is right.
>
> The bar, read whole before you judge: armorer/CLAUDE.md, armorer/.ai-docs/principles.md, armorer/.claude/skills/revisiona/checklist.md, armorer/.ai-docs/critique.md; the signed form, armorer/.ai-docs/topics/design/composition.md and data.md, and the ADRs in force that they name for a slide.
>
> The questions:
> 1. Read armorer/.ai-docs/code/docs.md first and write what it says the change does; then find where the page, the slide or the tests do otherwise.
> 2. Take armorer/docs/slide.md as someone who has the package alone and copies docs/slide.html for a result that is "Not clear", with two levels close together, or for a row with no room at its right. Follow its words alone, in the pinned browser. Where do they leave out a step, or give a wrong place?
> 3. Does each new test fail for the reason it gives when its line goes, and can it pass while the page is wrong?
> 4. Does the change do what the increment says, no less and no more?
>
> By words: no WebFetch, no long test, nothing written in <copy>; at most two processes at once, since the machine is shared. The pinned Go and the browser come into PATH with: source <env>. Then, in <copy>/armorer, `go test ./docs -count=1` takes some seconds. Copy to a new folder under <trials> what you want to change; write nowhere else. Never run `mise trust`. Never open <copy>/assets/, nor armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives.

## Reply A

> - Given: the commit 86e70dd9 in the clone, the bar, and four questions. Not given: a verdict of the author. I also read what the brief did not name: the scripts and `outcomes.psv` of the design, `docs/results.md`, and "Where a word may stand" of the signed form. Of the ADRs I read only 0072. I skimmed the critique of the design. I did not open Figma.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used Read, Bash and SubagentHandback.
> - All trials are in `<scratch>/imp/crit1-trials` (`r/` is a clone, `T` below is that folder). Paths below are relative to `<scratch>/imp/crit1/armorer`.
>
> **What `.ai-docs/code/docs.md` says the change does**
> - A row (a value and its name) can stand under its level. There it clears the level, its run and the other level.
> - The words of a row never break. A row with no room ends with the drawing.
> - "Not clear" keeps its tie alone, down to the lower level.
> - A run higher than every word leaves 86 px.
> - The fourth place is for the 23 comparisons that had no place for their second name.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **By its words alone, `docs/slide.md` never sends a reader to the fourth place in the case it was added for.** The list places "the name of a group" at "the first of these places that it can take", and items 1 to 3 test only the name. With two levels close together and the second one lower, the name fits at place 1. What fails is the *value* over its level: it lands on the line of the other level. The page never says that a value with no place over its level sends the name on to a row. So the reader stops at place 1 and draws a line touching the number, which is the fault this increment should mend. The trial passed because `slide.js.txt` judges the name and the value together, a rule the page does not have. The same confusion is in the new text of `code/docs.md`: "23 of these had none for their second name". | important | `docs/slide.md`, "Where each part stands", 3. I reran `source/slide.js.txt` with the reason printed for each word (`T/slide2.js`, output `T/out.json`). In all 22 comparisons that take "row under", place 1 gives `name: ok` and `value: nearer to the other level`. I then filled the slide by the words, with comparison 26 (473.2 against 443.7 MiB/s) at 1.33 px per unit, a scale I set by hand. The top of "444" is at y 364.7 and the line of the other level is at 364.7 to 366.7, so it runs along the top of the figures: `T/words.png`. The row that was meant is `T/fourth.png`. | reproduced | A sentence of `docs/slide.md` that moves the name when its value has no place. `docs/results.md` says that each is "nearer to its own level than to any other", but gives no step to take when the value is not |
> | 2 | **The new instructions can be turned round with every test green.** The two tests that carry out these steps, `TestAValueCanStandUnderItsLevelWithItsName` and `TestASlideThatIsNotClearKeepsItsTieAlone`, never read the page. They run a script of their own. They prove that the copy *can* do it, not that the page says it. "What no test holds" of `code/docs.md` lists the words "on where each part stands", but not those of "Put your result in", where these steps are. The design's `faults.psv` marks one of them `NONE`, and the doc does not carry that over. | important | One change at a time in `docs/slide.md`, then `go test ./docs -count=1`: `ok` each time. (a) "the lowest run over the row" to "highest". (b) "give the `fall` the lower level" to "higher". (c) "ends at the lower level" to "higher". (d) place 4 "under the level and under the lowest run" to "over … over the lowest". (e) the value "before the name" to "after". (f) "take away the `lead`" to "keep the `lead`". | reproduced | A test that goes red on (a), (b), (e) or (f), or a line of "What no test holds" that names them |
> | 3 | **One assertion of the new row test cannot fail for the reason it gives.** `row.Under >= row.Other` should prove that the row is nearer to its own level. The test puts the other level (298.2) above the own one (286), and the row is under both. So `Other` is always `Under` plus about 26 px, wherever the row stands. The sentence of `code/docs.md` that the row "is nearer to its own" rests on this. | minor | `docs/slide_test.go`, `TestAValueCanStandUnderItsLevelWithItsName`: `under = box(name).top - box(part).bottom` for both levels. 12.2 units × 2.12 px = 25.9 px. | verified by reading and arithmetic | A place of the row, with these levels, that makes the condition true |
> | 4 | **The check of the four new names is weak.** `TestThePageOfASlideNamesWhatACopySets` looks for the bare word anywhere in `slide.html`. `fall` is in "Inter fallback", `node` in `--mark-node` and `step` in `--color-data-step`. The class can go and this test still says that the name is there. Other tests would catch that today, since they use `.fall` themselves, but not for this reason. | minor | In the copy I renamed the class `fall` to `drop`, in the rule and in the element. `go test ./docs -run NamesWhatACopySets`: `ok`. | reproduced | The test red after that rename. Looking for `class="fall"` would do it |
> | 5 | **"A run higher than every word leaves 86 px" is wrong when the run is less than 13 px higher.** Taken alone, it puts the word under it at less than the 99 px that the sentence before asks. Both limits hold together, and the page reads as if the second replaced the first. | minor | `T/b.json`: in 26 of the 124 placed comparisons a run is the highest thing, and in 8 of them by less than 13 px. In number 14 the run is 5 px higher, so 86 px for the run leaves 91 for the word. In numbers 106 and 124 the word gets about 95 and 92. The script keeps both limits: `Math.min(words, runs + 13)`. | reproduced | Words of the page that say both limits hold |
> | 6 | **`code/docs.md` still says "the three places of a name"** in "What no test holds", in the file where this commit adds the fourth. | minor | `.ai-docs/code/docs.md:202` | verified | none |
> | 7 | **The page does not say what to do when the fourth place fails too.** "With none free, the drawing leaves" speaks of the ends of the line of zero. The signed form has an answer: the drawing gives up the height of one word, and then the piece is refused. No real result needs it today. | minor | `docs/slide.md`, 3; `.ai-docs/topics/design/composition.md`, "The route"; no comparison in `T/out.json` is refused for that reason alone | inferred | A line of the page that covers a name with no place |
>
> **Fix for 1.** Say in item 3 that a name and its value are placed together. Then say that the pair goes to a row when *either* would be over 76 px away, reach zero, or be nearer to the other level. Its proof is a test, or a trial, that starts from place 1 and follows the page.
>
> - **Runner-up:** in choice 2 of the design, the strongest other option is to keep the name with its lowest and highest under the runs, and move only the value. By the rerun, the name is right at place 1 in all 22 cases. The row costs both groups their range, because with a row no name has one. Putting the value alone in the name's line, "444 monados, 441 to 469", would keep the spread, which `docs/results.md` asks to show. The design never compares this. It loses where that longer line has no room, which I did not measure, and it departs from the delegated choice that no name has its range where one stands in a row.
>
> - **Right as it is:**
>   - **The item 'For "Not clear"' is right, and it belongs here.** Without it a reader knows what is absent but not which elements to remove. The four names are the classes of the copy. Followed by hand, it gives a tie from the place of the node to the lower level, with nothing left over (`T/fourth.png`). It agrees with the signed "no node and no thick part". Its only weakness is in the tests (2 and 4).
>   - Once a reader knows to use it, the markup for the fourth place works: "444 monados" stands clear, at the right weights, on one line. The page leaves the name in its first lane and the script used the lane of the median. I reran all 22 with the page's lane, and all 22 still have a place.
>   - "Not clear" fits its column in all 55 comparisons: 746 px at 197 px, and 1,049 of 1,064 px at 277 px.
>   - `right: 0` with `left: auto` ends a row with the drawing, and the test reads both from the page. With `left: 0` in the page it goes red.
>   - Without `white-space: nowrap`, `TestARowIsOneLineAndCanEndWithTheDrawing` fails, and only it. The picture of the slide does not change.
>   - With 87 for 86 in the page, the test of the scale fails. With the top of `.fall` moved, the "Not clear" test and the picture fail. With the margin of a name reduced, the row test fails.
>   - The numbers of `code/docs.md` that I reran hold: 126 comparisons, 124 with a place, and 22 "row under" plus one row that ends with the drawing, which make the 23.
>   - Scope: the files are those of row 1 of the plan, with nothing from increments 2 to 4. The commit is green in `./docs`. I did not run the fast checks or the linter.

## Brief B

> You are given three commits, whole, and their bar. Find what is wrong. Each finding with evidence anyone can rerun.
>
> The work: the last three commits of <copy>, a clone of the repository: `git -C <copy> log -3`, then `git show` of each. They are increments 2, 3 and 4 of the design armorer/.ai-docs/reports/designs/2026-12-30-cover-and-sheet-to-copy.md ("Plan"), which was agreed whole: a cover to copy, a sheet of A4 to copy, and the data of a result out of README.md into docs/results.md. Increment 1, the slide, is the commit before them, already read by another critic: it is no part of this review, but for what these three change in its files. The report of the run is not written yet: that it is missing is no finding.
>
> What was asked: "Four commits in a row, one for each increment, each green by itself." Of README.md the section "A result as data" leaves and the row "no page yet" changes, no other line.
>
> Where the commits differ from the drafts of the design, judge whether the difference is right: the tests, written again in docs/canvas_test.go, docs/cover_test.go and docs/sheet_test.go; the item 'For "Not clear"' that docs/sheet.md no longer has and that docs/cover.md has in part, since docs/slide.md has it.
>
> The bar, read whole before you judge: armorer/CLAUDE.md, armorer/.ai-docs/principles.md, armorer/.claude/skills/revisiona/checklist.md, armorer/.ai-docs/critique.md; the signed form, armorer/.ai-docs/topics/design/composition.md and data.md, and the ADRs in force that they name for a cover, a sheet and the data (0062 to 0078, 0100, 0103, 0107 to 0119, 0141).
>
> The questions:
> 1. Read armorer/.ai-docs/code/docs.md first and write what it says each change does; then find where the pages, the copies or the tests do otherwise.
> 2. Take docs/cover.md and docs/sheet.md as someone who has the package alone and copies the page for another result: one that is "Not clear", one where less is better, two that both hold on one sheet. Follow the words alone, in the pinned browser, with the numbers of a real result (results/testdata/monados/, results/monados.json). Where do they leave out a step, or give a wrong place?
> 3. Can a test pass while its page or its copy is wrong? Turn round a word, a number, a class, a color, and run it.
> 4. Is anything that "A result as data" said lost, and in neither docs/results.md nor results/result.schema.json, beyond what choice 7 of the design says it leaves out?
> 5. Do the commits do what the increments say, no less and no more? Is each green by itself (`go test ./docs ./results` at each)?
>
> By words: no WebFetch, no long test, nothing written in <copy>; at most two processes at once, with `-parallel 4` for the tests that open a browser, since the machine is shared. The pinned Go and the browser come into PATH with: source <env>. `go test ./docs -count=1 -parallel 4` takes some seconds. Copy to a new folder under <trials> what you want to change; write nowhere else. Never run `mise trust`. Never open <copy>/assets/, nor armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives.

## Reply B

> - Given: three commits (`215b88a1`, `6221f76c`, `6021edcc`), their design with its earlier critique and seeded faults, the bar and five questions. The brief gave no verdict of the author, but the design holds the verdicts on its first critique; I did not rely on them. Not given: the report of the run.
> - Not read whole: ADRs 0068 to 0119 and 0141, of which I read "Decision" and "Consequences" only, and `slide_test.go`, read in part. Not run: the linter (no usable binary at the path I tried), a PDF of the sheet, Figma.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used Read, Bash and SubagentHandback. All trials are in `<scratch>/imp/crit2-trials`. Paths below are relative to `<scratch>/imp/crit2/armorer`.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **The new table of refused words gives the wrong place for the words of a share.** It says "in `words`, of a share: percent, per cent, …, pct", so a reader takes them as allowed in `phrase`, and in `words` when the unit is no share. The reader refuses them in both, whatever the unit. The README said so: "Nor an amount in words …: the words of a share, below, and these". The move lost that link. The schema is right ("an amount in words, as a third or percent"), so the page now disagrees with the contract. No test reads the column "Where". | important | `docs/results.md:144` against `definitions.denies` in `results/result.schema.json`. I passed the page's own example, in Mbit/s, to `result.Read`. With `"percent": "{word} percent to upload"`: refused, `/words/percent has "percent"`. With `"phrase": "in percent of the upload of a file in Mbit/s"`: refused, `/phrase has "percent"`. The same phrase without "percent of" is taken. | reproduced | `result.Read` taking either text with a unit that is not `%` |
> | 2 | **`docs/results.md` and `docs/sheet.md` contradict each other, and the sheet to copy breaks the first.** Increment 4 adds, for every medium: "From six on, write the level, the lowest and the highest". Increment 3 says "A name stands alone, with no lowest and no highest". The second result of `docs/sheet.html` has 10 runs for each thing and shows neither number. A cover has the same problem from six runs on, since its values stand alone. Both pages tell the reader to read `results.md` first, and neither says it is an exception. | important | `docs/results.md:75-76`; `docs/sheet.md:29`; `docs/sheet.html:252-253` and `:265`; `docs/cover.md`, item 3. | verified | A line of `results.md`, `sheet.md` or `cover.md` that limits the rule to a page or a slide, or names the exception |
> | 3 | **`docs/sheet.md` leaves out a step that its own copy takes: a value over its level must rise over a higher run beside it.** The page sends to the places of the slide. The first place there says only "the value over the level". The rise over "the highest run that the row meets" is given only for a value and a name in one row. On a slide a lane is wide enough. On a sheet of seven lanes it is 42.5 px, and "15.20" is 45 px wide. The copy does it in silence: "22.27" stands at `--value: 22.48`, not at its level. | important | I filled the sheet with the real boot result (15.04, 15.2, 15.59 s against 7.503 s), with the value in the lane of its median, as both results of the copy have it, and `--value: 15.2`. At the largest scale the page allows, "15.20" spans x 93 to 138 and y 752 to 764. The run of 15.59 starts at x 135 and y about 759, so the word lies on it. Picture: `crit2-trials/c0/sheets.png`, second result on both sheets. Page: `docs/slide.md:39-50`, `docs/sheet.md:29-30`. | reproduced | A sentence of the slide or the sheet that tells the reader to give a lone value the `--value` of the highest run it meets, as `cover.md` does |
> | 4 | **"Copy it" of the sheet has no step for two of the most ordinary sheets.** (a) Both results hold: the second `section` of the copy has no `step`, so one must be added. (b) The first is "Not clear" and the second holds: `lead` and `node` must be added to the second, and a `step` too. The slide's item for "Not clear", which the page relies on, only takes parts away. Followed alone on (b), it gives a sheet with no node, against item 3 of the page. Items 2 and 3 of the page state the result wanted, not how to reach it. Dropping the duplicate item was right, but this opposite direction then needed a line. | important | `docs/sheet.md:58-65`; `docs/slide.md:105`; second `section` of `docs/sheet.html:226-267`, which has no `lead`, `node` or `step`. I built both sheets (`crit2-trials/c0/sheets.png`). They came out right only after I copied those three elements from the first `section` by hand. | reproduced | A line of "Copy it" that says which elements to add to the second result |
> | 5 | **Values and rules of the new pages can be turned round with every test green, some of them checkable from data.** Survivors: "from nine lanes on" to "five"; "always dark, in the context Brand" to "always light, in the context Evidence"; "always light" to "always dark"; "four lines under" to "two"; "the lane after its last run" to "of"; "It starts at its `--at`" to "ends"; `kind` "of five" to "of four"; "draft-07" to "draft-04"; "40 characters" to "90"; "in every text but `source`" to "in `measure` alone"; "From six on" to "From four on". `.ai-docs/code/docs.md` admits "all the other words" in general. But its list of what is held names "its one theme and context", and only the copy is held to that, not the page. Finding 1 is a real error that passed through this gap. | important | `crit2-trials/mut.py`: each edit made alone in `crit2-trials/c0`, then `go test ./docs -count=1 -parallel 4` and `go test ./results -run Docs -count=1`. All of the above survived. As a control, "start the `fall`" to "start the `lead`" failed `TestACoverSaysNotClearInOneRow`. | reproduced | A run of the same edits that goes red |
> | 6 | **The `<title>` of `docs/sheet.html` is held by nothing, the picture included.** Changed to "The disks of monados, measured against disko", every test stays green. It names the tab and usually the PDF. The cover's title does have a test. | minor | Same script. The same edit on the `h1` fails the picture alone. | reproduced | A test that compares `title` with `h1` |
> | 7 | **`docs/cover.md` never says to give the image its words for who does not see it.** The slide's `aria-label` step is lost once the page is saved as an image, which is the only form a cover is used in. The page thinks of the link ("An image opens nothing") but not of the alternative text. Principle 21. | minor | `docs/cover.md:47-48` and `:85-86`; a search for "alt" or "does not see" in that page finds nothing. | verified | A line that says where the text of the image goes |
> | 8 | **One fact of "A result as data" is in neither place, and choice 7 does not list it:** in a trend with no `claims`, `phrase`, `statistic` and `rule` "do nothing". The schema says only that `claims` asks for them. | minor | Removed lines of `git show 6021edcc -- armorer/README.md`; `definitions.claimed` and `definitions.trend` of the schema; `grep -n "do nothing" docs/results.md` is empty. | verified | The place where it stands |
> | 9 | Two blank lines stand before "Write it as data", and a line of `composition.md` was left unwrapped, far past its neighbours. | minor | `docs/results.md:125-126`; `.ai-docs/topics/design/composition.md:20-21`. | verified | none needed |
>
> **What `docs.md` says each change does, against what I found**
> - Cover: a page of differences from the slide, a copy, a picture, and tests on tokens, words, places and pixels. The commit does this.
> - Sheet: the same, with its source said once and its height shared. The commit does this, but for findings 3 and 4.
> - Results: the data rules move, and the page says "only what joins several members". The commit does this, but for findings 1, 2 and 8.
>
> **The differences from the drafts**
> - The item 'For "Not clear"' is rightly gone from the sheet and cut on the cover. `slide.md` has the removals and the lower level, and `cover.md` keeps only what a cover adds. The one cost is finding 4.
> - Otherwise the two pages and the two copies are the drafts, line for line. `results.md` differs in line breaks and in two sentences reworded for the better.
> - Splitting the tests into one shared file and one for each medium is right: a further canvas is one row in `canvases()`.
>
> - Runner-up: a page of its own for the data, `docs/data.md`. Choice 7 drops it because the example is in `results.md` and "a claim cannot be written without both". But who makes a cover or a sheet is told to read `results.md` first, and now meets about 60 lines on JSON Schema, refused words and Ajv that nobody drawing by hand needs. The page itself says "Nothing here turns this data into a drawing yet", so the two readers are different people today. A link to the example would keep one home. The chosen option still wins on fewer pages and on the example beside its rules.
>
> - Right as it is:
>   - Each commit is green by itself: `go test ./docs ./results -count=1 -parallel 4 -p 1` passed at `215b88a1`, `6221f76c` and `6021edcc`.
>   - Scope: in `README.md` only the "no page yet" row, split by medium, and the section "A result as data" change. `CLAUDE.md` and `AGENTS.md` are identical at each commit.
>   - No link or name of the old section is left outside the reports, but for the sentence of `docs.md` that tells the move.
>   - A cover that is "Not clear" (CPU to write 1 GiB, 3.22 against 3.30 s) comes out right by the words: 112 px, one row, the tie 32 px under it.
>   - A cover where less is better (boot, 15.20 against 7.50 s) comes out right, with the step and the node on the higher level.
>   - A cover of eleven lanes (a name after 20 s, 35 against 82 ms) comes out right with the small run from the table. All three are in `crit2-trials/c0/covers.png`.
>   - The classes `over`, `under` and `end` put a value where the page says, on both sides.
>   - On a sheet, a second result that holds keeps its tie and step with no line from the claim, as item 3 says.
>   - The lists of refused words are whole. The endings "-times" and "two-thirds" left the page but stand in the schema.
>   - Both pictures match their pages, and I looked at both.
