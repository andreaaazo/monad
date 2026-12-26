<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the title, the foot and the image of a result, 2026-12-26: the critics' briefs and replies

Word for word, but for two folders of the machine, written as `<the worktree>` and `<the lab>`, and
the level of each heading. The lab was a scratch folder of the run, and is gone with it: what a
verdict rests on is planted again by `source/faults.py.txt`, and tried by `source/fix.diff`.

The run was stopped twice, by a usage limit and by the user. Critic A was resumed with its context.
Critic B could not be: another one took its place, with the same brief, the last two paragraphs of
Brief B, and the trials of the first.

## Brief A

You are critic A of two. Find what is wrong. Each finding with evidence anyone can rerun.

The work: one commit, `1823d3dc`, over its parent `752eddd6`, in the git worktree `<the worktree>` (project folder `armorer/` inside it; every path below starts from there). It writes, in Go, the title, the foot and the image of a measured result: what a page writes over and under a drawing, and all the words of the image of a README. Read only what this commit adds over its parent: `git -C <the worktree> diff 752eddd6 1823d3dc -- armorer`, and each new file whole. What is older was reviewed already.

Read first, in this order: `CLAUDE.md`; `.ai-docs/principles.md`, whole; from `.claude/skills/revisiona/checklist.md` the "Scale of gravity" and these sections, your half of the bar: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system"; "Design characteristics" of `README.md`. Then the docs of the paths, before the code: `.ai-docs/code/internal/result.md`, `.ai-docs/code/results.md`, `.ai-docs/topics/design/data.md`, ADRs 0111, 0114, 0115, 0118 in `.ai-docs/decisions/`, and what the contract tells its users: `README.md` and `results/result.schema.json`. The design that asked for this piece: `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, its piece 8. Write down what the docs say that the change does; then find where the code does otherwise, and where a doc tells a person something false or leaves out what they need.

Look above all for a false sentence: a title, a foot, or the words of an image that say something the data does not, and that a reader would not notice. Build results of your own (JSON that `Read` takes: units, percent, one run, runs that differ, runs that mix, a missing thing, three things, an outcome, pairs, a `least`, a `basis`, `better`, a mean and a median, names that hold each other), print every word that the code writes for them, work out from the data what is true, and compare. Look for how the words of the image and of the foot stand beside each other and beside the sentence: do two parts of one piece contradict each other?

The limits, which are hard:
- Change nothing in the working tree and nothing in git. Work in a scratch copy: `mkdir -p <the lab>/critic-a`, then copy `armorer/` there without `.git`. Delete nothing in that tmp folder.
- Go is pinned by `mise.toml`: run it as `mise exec -- go ...` from the original `armorer/` folder with `-C <scratch>` or find its path with `mise which go` there, and call that binary.
- Every run of Go starts with a ceiling: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 <command>`, for `go test` also `-timeout 60s`, one at a time. Never `task check`, `task verify` nor the whole test suite, no virtual machine, no long test, no loop without an end.
- No `WebFetch`. Nothing of `../assets/`. Do not open Figma.
- Known, not to report again: the general test `FuzzEveryWordIsTrue` failing with "give each share whole" or "would do" is cured by another pull request, #373.
- The report of the author, `.ai-docs/reports/reviews/2026-12-26-implementation-result-piece.md`, and its folder hold the author's verdict: open them only after your findings are written, to check the facts they state.

For each finding: a number A1, A2, …; its `file:line`; what breaks, with the exact input and the exact words that the code gives; what the words should be; the fix; the gravity by the "Scale of gravity" (blocking, important, minor); how sure it is (verified, reproduced, inferred) and the command that shows it. If a part is right, say so in one line. No finding for its own sake. End with the count of the findings by gravity.

To resume it, after the first stop:

You were stopped by a usage limit, which is over. Continue your review from where you were, by the same brief and with the same limits. Your scratch copy is still in <the lab>/critic-a, if you made it. Give the whole reply at the end: every finding with its number, evidence, fix, gravity and how sure it is, and the count by gravity.

## Brief B

You are critic B of two. Find what is wrong. Each finding with evidence anyone can rerun.

The work: one commit, `1823d3dc`, over its parent `752eddd6`, in the git worktree `<the worktree>` (project folder `armorer/` inside it; every path below starts from there). It writes, in Go, the title, the foot and the image of a measured result: what a page writes over and under a drawing, and all the words of the image of a README. It also widens the general test, `FuzzEveryWordIsTrue`, which reads 8,000 random results and works out each word from the data. Read only what this commit adds over its parent: `git -C <the worktree> diff 752eddd6 1823d3dc -- armorer`, and each new file whole. What is older was reviewed already.

Read first, in this order: `CLAUDE.md`; `.ai-docs/principles.md`, whole; from `.claude/skills/revisiona/checklist.md` the "Scale of gravity" and these sections, your half of the bar: "Services", "Security", "Dependencies and cost", "Tests", "What is seen"; "Design characteristics" of `README.md`. Then the docs of the paths, before the code: `.ai-docs/code/internal/result.md`, `.ai-docs/code/results.md`. Write down what they say that the tests hold; then find where the tests do otherwise.

Look above all at the tests. Is there a fault of the title, of the foot or of the image that makes a false or a missing word, and that every test lets pass? Is an expected value worked out by the same mistake as the code (a constant, a function or an expression of the code under test, or the same wrong idea written twice)? Does a check of the general test pass for an empty reason (a branch never met, a comparison that is always true, a part that is skipped)? Does it hold the numbers of the image and of the foot as tightly as those of the sentence? Plant faults of your own in a scratch copy, in `internal/result/title.go`, `foot.go`, `canvas.go`, `page.go`, `words.go`, one at a time, and run the general test alone, then the listed cases, on each: say which one sees it, or "survived". Choose faults that change what a person reads, and not those that the author would think of first.

The limits, which are hard:
- Change nothing in the working tree and nothing in git. Work in a scratch copy: `mkdir -p <the lab>/critic-b2`, then copy `armorer/` there without `.git`. Delete nothing in that tmp folder.
- Go is pinned by `mise.toml`: find its path with `mise which go` in the original `armorer/` folder, and call that binary.
- Every run of Go starts with a ceiling: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 <command>`, for `go test` also `-timeout 60s`, one at a time. Never `task check`, `task verify` nor the test suite of the whole repository, no virtual machine, no long test, no loop without an end.
- No `WebFetch`. Nothing of `../assets/`. Do not open Figma.
- Known, not to report again: the general test failing with "give each share whole" or "would do" is cured by another pull request, #373.
- The report of the author, `.ai-docs/reports/reviews/2026-12-26-implementation-result-piece.md`, and its folder hold the author's verdict: open them only after your findings are written, to check the facts they state.

For each finding: a number B1, B2, …; its `file:line`; what breaks, with the exact fault or input and what the tests say; the fix, with the row or the check that would catch it; the gravity by the "Scale of gravity" (blocking, important, minor); how sure it is (verified, reproduced, inferred) and the command that shows it. If a part is right, say so in one line. No finding for its own sake. End with the count of the findings by gravity.

You take the place of a critic with this same brief, who was stopped before it could reply. Its trials, each command with what it printed, are in `<the lab>/critic-b/trials-before.md`, and its scripts beside it (`m.py` to `m5.py`, `t.sh`). Read them after the docs and the diff, and start from there: do not run again the whole of what it has shown, rerun only what you use for a finding, and judge it yourself, since nobody judged it. `m5.py` was cut while it ran: its trials, with the check that it proposes, are yours to finish. That copy was left with a fault in `foot.go` and a change in `truth_test.go`: do not use it, make your own from the working tree, and point the scripts to it.

Two limits more: never run golangci-lint, by any path; in a scratch copy `go vet` and `go test` are enough. Every script ends in about a minute, or runs in parts. Aim to reply within about ten minutes.

## Reply A

- Given: commit `1823d3dc` over `752eddd6`, the bar (principles, my half of the checklist, "Design characteristics"), the docs, the ADRs and the design. Not given: any render, since nothing draws these words yet. I opened the author's report only after my probes had run and my findings were drafted. I then used it, with the signed code, to check facts, and that lowered A8.
- Tools: Read, Bash, WebSearch, SubagentHandback. Read and WebSearch were not used.
- How to rerun: from `<the lab>/critic-a`, run `./probe < in.txt` and `/usr/bin/python3 -I gen2.py | ./probe`. `probe` is a small main in the scratch copy. It prints the title, foot, page and image that the commit's code writes for each JSON result. `gen.py` and `gen2.py` hold the inputs. The working tree was not changed.

Base for all inputs unless said: kind `things`, measure "wait", unit ms, better less, median, rule `apart` true and 10%, phrase "in the load". Paths start from `<the worktree>/armorer/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **A page of three things hides that one has a single run, or fewer runs.** The foot drops the count because "the sentence says it", but the sentence speaks only of the two things it judges. | important | `internal/result/foot.go:48-62` | reproduced | a text of the page that says how many runs the third thing has |
| A2 | **An image's claim says "one run" or "missing" of the whole measure, when it is true of one thing.** The claim contradicts its own foot and rows. | important | `internal/result/canvas.go:71-82` | reproduced | a signed decision that wants these exact words. The signed code gave the same bare word, but its table names the thing |
| A3 | **On an image of three, the claim can name a thing by words that stand on no row.** | important | `canvas.go:81` and `foot.go:96` use `says()`; the rows use `typed()` | reproduced | a rule of the contract that ties `said` to `name` |
| A4 | **`unclear` is printed as the title of a result where nothing was compared.** | important | `internal/result/title.go:40-41, 59-60` | reproduced | a doc that tells the writer that `unclear` must also be true of a crash and of a single run |
| A5 | **The schema still gives the old rule of the title, and denies the new check.** `README.md` was corrected and the schema was not. | important | `results/result.schema.json:981, 992`; the commit's diff does not touch the file | verified | the missing clause in the schema |
| A6 | **"Acme Inc.. In a virtual machine": two full stops in an image's foot.** | minor | `foot.go:96`, `canvas.go:86` | reproduced | none |
| A7 | **"−3 to +1 point": a range of shares takes its singular from its upper end alone.** A listed case holds the wrong form. | minor | `foot.go:106` | reproduced | a decision that wants the singular for a range |
| A8 | **"Each step is from A" where the medians are all equal,** so no step goes anywhere. | minor | `foot.go:122-126` | reproduced (words); inferred (drawing) | a drawing that shows a step between equal levels |
| A9 | **A false title passes when the longer name is split by the two words.** The code comment says this cannot happen. | minor | `title.go:80-83, 95-110` | reproduced | none for the title; the limit may be accepted, but the comment is false |
| A10 | **The rows of an image of shares have no "%".** | minor | `canvas.go:98-101` | reproduced (words); inferred (misreading) | a decision that leaves "%" out of the rows of an image |
| A11 | **"each +2 ms, 3 pairs, less is better, lowest first":** the foot gives an order to values that it says are all one. | minor | `foot.go:110-117, 130-141` | reproduced | none |

**A1, details**
- Input: A 10, 10, 11; B 5, 5, 6; C 20.
- Foot: "0 ms, less is better, lowest first. Each step is from A".
- Sentence: "in the load: 5 ms with B, 10 with A… Medians of 3 runs each. It holds."
- Nothing says that C is one run. "3 runs each", over a drawing of three, reads as true of C too. With 5, 5 and 3 runs it says "Medians of 5 runs each".
- `.ai-docs/topics/design/data.md` says: "A single run, or runs that were not kept, say so".
- The image of the same result is right: "medians of 3 runs, of 3 and of one". So the two media disagree on what they tell.
- The general test cannot see it. `runsOfEach()` in `results/canvas_test.go` holds the same exception as the code.
- I saw no published result of three things with unequal runs, so nothing published is wrong today.
- Fix: in `count()`, when there are more than two groups and the counts differ, use `countAlone()`. Add a row to `pieces.jsonl`, and change the rule in the general test.

**A2, details**
- A 10, 10, 11 and B 4: the claim is "wait: one run", and the foot is "medians of 3 runs and of one".
- A with 3 runs and B missing: the claim is "wait: missing", beside the row "A: 10".
- A with 3 runs, B with 1, C missing: the image says "wait: one run", while the page says "No result with C: it broke. Nothing is compared." and never says "one run".
- The code adds "with X" only where a difference is compared, so of three things nobody learns which one it is.
- Words that would be true: "wait: only one run of B" and "wait: no result with B". The signed table already did this, "one run of …" and "no result" (`outcome()` in `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/result.mjs`).
- Fix: build the claim from `alone()` and from the names of the missing things. Keep "one run each" where all have one.

**A3, details**
- Input: "disko default" said "the old layout", runs 10, 10; "monados" said "the new layout", runs 5, 5; "ext4", runs 7, 7.
- Claim: "wait: −50% with the new layout". Foot: "Each step is from the old layout". Rows: "disko default: 10", "monados: 5", "ext4: 7".
- An image travels alone, so nobody can tell which row the −50% belongs to. That is what ADR 0116 and `data.md` ask an image to say ("says of which one the difference is").
- "The NixOS default" for "NixOS default" is harmless. The contract also accepts names with nothing in common, and `pieces.jsonl` itself uses "the old one" for "Fedora 42".
- Fix: on an image use `typed()` in the claim and in "Each step is from".

**A4, details**
- Title: `{"holds": "B takes [more|less] time", "unclear": "The two take the same time"}`.
- With B missing, the title is "The two take the same time", over "No result with B: it crashed. Nothing is compared."
- With A 10, 10, 11 and B one run of 4, it is the same title, over "Only one run of B, so nothing is claimed."
- An honest text for runs that mix, as "The runs of the two mix", is false in the same way.
- `README.md` tells the writer only that "`unclear` is for a difference that does not hold". The schema adds "or where nothing is compared".
- With `unclear` left out, the refusal is false too: "add it: the difference does not hold", said of a thing that crashed.
- Limit: the text is typed, and the docs say that a person reads it. But the code picks when to print it, and the signed code did the same.
- Fix: where `judged()` is false for two or three things, give the measure, as with no title. Otherwise, say in `README.md` that `unclear` must also be true of a missing result and of one run, and correct the refusal to "nothing is compared".

**A5, details**
- Line 981 says of the title: "It is prose: no check reads whether it is true." `Title()` now refuses titles.
- Line 992 says: "Of two things it names, before the two words, only the one that the difference is of, and after them only the first."
- It leaves out that the first may stand after the words only where the other stands before them. It also leaves out which of two compared things to name.
- Who follows the schema writes "The file takes [more|less] time with NixOS". It is refused, by the case "a title that names the first thing alone, after the two words" of `pieces.jsonl`.
- `README.md` sends the writer there: "the description of each member says what to write there".
- Check: `git diff --stat 752eddd6 1823d3dc -- results/result.schema.json` prints nothing.
- Fix: put the sentence of `README.md` in both descriptions.

**A6, details**
- Input: "Acme Inc." first of three things, with the condition "in a virtual machine".
- Image foot: "… lowest first. Each step is from Acme Inc.. In a virtual machine".
- `.ai-docs/code/results.md` allows such a name: "A name may end with one, as 'Acme Inc.'".
- Fix: join with a space where the text already ends in a full stop. Add a row.

**A7, details**
- Pairs in %: A 50, 50, 50 and B 47, 49, 51 give "B less A: −3 to +1 point, 3 pairs". B 50, 51, 51 gives "0 to +1 point".
- It should be "−3 to +1 points" and "0 to +1 points".
- The row "a foot of pairs of shares" of `pieces.jsonl` expects "−1 to +1 point", so the test holds the fault in place.
- Fix: a range always takes "points"; a single value keeps `apart()`. Correct that row and `footOfPairs()` of the general test.

**A8, details**
- Rule `{"apart": false, "percent": 10}`, three things of 10, 10 each.
- Foot: "0 ms, less is better, 2 runs each. Each step is from A". Sentence: "the two medians are equal". Image claim: "not clear, 0% with B".
- `hasStep()` counts every `TooLittle`, a change of nothing too. In the signed drawing the step of such a difference has no height (`goal` in `figure.mjs`).
- I first held this against every image, by ADR 0106 ("On a canvas the short step is not drawn"), and against runs that mix. I withdrew both: the signed image is drawn by the page's `comparison()`, which draws a short step for every "too little".
- Fix: leave out a verdict whose change is 0.

**A9, details**
- Things: "disko default with LUKS2" (10, 11), then "disko default" (5, 6). Title: "disko default is [slower|faster] with LUKS2".
- It gives "disko default is faster with LUKS2". The data says that the disk without LUKS2 is the faster one.
- The comment on `misplaced()` says "whatever joins the two, the title cannot say the difference of another".
- The round on words is closed (ADR 0118), so I ask for no new list. Correct the comment, and name this case beside "A verb can turn the two words round" in `README.md` and in `results.md`.

**A10, details**
- A 95, 96 and B 75, 76, in %: the claim is "−20.0 points" and the rows are "A: 95.5", "B: 75.5". The only "%" is in the foot, "0%".
- `.ai-docs/code/internal/result.md` gives the project's own reason against it: "'%' beside each, since '91' alone reads as no share".
- Fix: use `amount()` for a row when the unit is "%".

**A11, details**
- Pairs with `digits` 0: A 50, 50, 50 and B 52.01, 52.02, 52.04.
- `order()` looks at the exact differences, and `footOfPairs()` at the written ones.
- The row "a foot of pairs that differ by as much as they are written" of `pieces.jsonl` holds the same pair of words.
- Fix: leave out the order where `low == high`.

**Runner-up:** the strongest option not chosen is rows of three fields, name, value and verdict, for every medium (`Plan` in the design). The design rejected it because only a drawing would need the type. A2, A3 and A10 all come from one claim that must carry, in a line, whose verdict it is. With a verdict on each row, "B: 4, one run" and "C: missing" need no "with", and no name has to match another. The case against it still holds: today's rows are plain text that a README can carry.

**Right as it is**
- The sign and the word of a title follow the leading difference, also where the third thing leads. Capitals, possessives and hyphenated names behaved as documented.
- Names that hold each other are told apart, but for A9.
- The levels, the claim and the sentence agreed in every result I printed: per cent, points, a long unit, from zero, a `least`.
- "Not clear" stands before a miss on an image, and with three things that are compared it says whose it is.
- The counts of an image are right with 1, 2 or 3 things measured, a missing one included.
- Pairs: the direction "second less first", the signs, one pair, all alike, and both ends below zero.
- Trends, answers, outcomes, pairs and one thing alone are refused an image by name, with a way out.
- A unit keeps its letters at the start of a sentence.
- Doors: the code is two-way. Nothing calls it, and it keeps no state, configuration, start or deployment to break. The rule of the title becomes one-way at 1.0.0, and the docs say so.
- `TestReadingSaysWhatIsListed`, `TestWhatIsNotJudgedIsNotClaimed` and `TestEveryWordIsTrueOfWhatWasFound` pass in the scratch copy. I did not run the rest of the suite.

**Count:** blocking 0, important 5 (A1 to A5), minor 6 (A6 to A11). Total 11.

## Reply B

- Given: the commit `1823d3dc` over `752eddd6`, the brief, the bar, and the trials of the critic that was stopped. Not given: a verdict. I opened the author's report only after the findings were made, to check its facts.
- Two sections of the bar do not apply: "Services" (no process or port) and "What is seen" (nothing is drawn).
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- The working tree is unchanged (`git status --short` is empty).

All paths start from `<the worktree>/armorer/`. My copy and scripts are in `<the lab>/critic-b2/`, called `$B` below. `$B/t.sh <package> <run>` applies the ceiling. "General" is `FuzzEveryWordIsTrue`, "found" is `TestEveryWordIsTrueOfWhatWasFound`, and "lists" are the tests of `internal/result`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | The foot of an outcome leaves out "lowest first" when each of its two groups is flat, and the general test has the same wrong idea | important | `internal/result/foot.go:128`, `results/canvas_test.go:202,217` | reproduced | a decision that flat groups need no order |
| B2 | An image prints two full stops: "Each step is from Acme Inc.. In a virtual machine" | important | `internal/result/canvas.go:86`, `results/testdata/taken.jsonl:141` | reproduced | a contract that refuses a name ending in a full stop |
| B3 | An image, or the foot of pairs, may have more decimals than the sentence of the same page, and every test passes | important | `internal/result/foot.go:104`, `canvas.go:100`, `results/truth_test.go:130` | reproduced | a test of the repo that goes red on faults A, P or Q |
| B4 | Six new checks of the general test can be switched off one at a time with everything green | important | `results/canvas_test.go:82,95,161,224,250`, `results/title_test.go:72` | reproduced | a red test with one of them off |
| B5 | A missing `unclear` can become an empty title with no error; only the general test can see it, in 8 runs of 13 | important | `internal/result/title.go:59` | reproduced | a listed case that goes red on the fault |
| B6 | The doc does not name what the new generator never writes | minor | `.ai-docs/code/results.md:268` | reproduced | the same faults seen by the general test alone |
| B7 | The comment of `starts()` stands over `thing()` | minor | `results/random_test.go:548` and `:517` | verified | none |

**B1. The order of an outcome.**
- **Input:** an outcome with runs 20, 5, 20, 5, 20, 5. The foot is "0 ms, 6 runs". With one 5 changed to 6 it is "0 ms, 6 runs, lowest first".
- **What breaks:** the drawing puts the runs from lowest to highest, and `.ai-docs/topics/design/data.md:38` says "The page says the order in words". `.ai-docs/code/internal/result.md:259` wants "lowest first" where "the runs of a thing are not all one". They are not all one here: three slow runs after three fast ones read as a change in time.
- **Why no test sees it:** `order()` looks inside each group. The test uses `text.groups()`, which cuts the runs in the same two groups. With the code corrected, the general test goes red (47 and 55 results: "there is more at ", lowest first""). The lists pass both ways. The signed `result.mjs:605` has the same rule, so the idea was carried over.
- **Fix:** for `Outcomes`, always say "lowest first", since two groups always differ. In `canvas_test.go`, read the order of an outcome from `text.Thing.values()`. Add a row to `pieces.jsonl`: "a foot of an outcome of two flat groups", runs `5,5,5,20,20,20`, foot "0 ms, 6 results, lowest first" with the `each` of that base.
- **Command:** `V=-v $B/t.sh ./internal/result '^TestZZ$'` for the text; `python3 $B/o.py`, from `$B`, for the corrected code.

**B2. Two full stops.**
- **Input:** three things, the first named "Acme Inc.", one condition, and a difference that holds. The proof is "0 ms, less is better, median of 2 runs each. Each step is from Acme Inc.. In a virtual machine".
- **What breaks:** the contract takes that very name on purpose (`taken.jsonl:141`, "a name that ends with a full stop"). It refuses a full stop elsewhere because "the sentence has its own, and would print two".
- **Why no test sees it:** the generator writes no such name, and the test expects the plain join of the two texts.
- **Fix:** end the foot with one stop before the conditions. `strings.TrimSuffix(foot, ".") + stop + …` passes every test today, which also shows that none looks. Add a row "an image of three, the first of which ends with a full stop", and such a name in `names()` of `random_test.go`.
- **Command:** as for B1.

**B3. Decimals that differ from the sentence.** This answers "as tightly as those of the sentence?": no.

| Fault, planted alone | General | All of `./results` | Lists |
| --- | --- | --- | --- |
| A, the foot of pairs has one decimal more than its sentence | survived, 6 of 6 | survived | survived |
| P, the rows of an image whose runs mix take all the decimals of the runs | survived, 6 of 6 | survived | survived |
| Q, the same where nothing is judged | survived, 6 of 6 | survived | survived |

- **What breaks:** with A, "+1.80 to +2.30 ms" would stand under a sentence that says "from +1.8 to +2.3". With P and Q, an image and its page give different figures for one level.
- **The claim it leaves unproved:** the author's report says "the two ends have the decimals of the sentence above" (row 12 of its words). No test holds that. `decimals()` checks each text alone, within a range.
- **Fix, tried:** in `textsOf()`, compare `digits` of each scan of the image and of the foot with those of `pages[0]`, where both read a number. The code as it is stays green (4 runs of all of `./results`). A goes red on 180 and 184 results, P on 116 and 114, Q on 98 and 137. The text of the check is in `$B/m5.py`, under `# fix`. Add a row to `pieces.jsonl` for the foot of pairs with decimals: `1,1,1|2.8,3.0,3.3`, foot "+1.8 to +2.3 ms".
- **Command:** `cd $B; python3 m5.py`, about one minute.

**B4. Checks that can stop looking.** `.ai-docs/code/results.md:234` says "A check that stops looking is seen too", but `results/false_test.go` calls `page()` alone, and this commit did not extend it. I switched off one check at a time. The general test, all of `./results` and `TestReading` stayed green for each:
  1. the value of a row is the level of its thing (`canvas_test.go:161`);
  2. the claim agrees with the rows (`:95`);
  3. "not clear" is wanted before a miss (`:82`, `wants` changed to `takes`);
  4. "Each step is from" is wanted (`:224`, the same change);
  5. the decimals of the foot of pairs (`:250`);
  6. the word of a title is true of a rise or a fall (`title_test.go:72`).
- **What breaks:** a later edit can blind the reader of images, feet and titles in silence.
- **Fix:** give `slips()` a field for the text it changes (sentence, title, foot, claim, row), and add one false text for each of the six. Examples: "two is faster" of a rise; "one: 11" for 10; "+8%" without "not clear"; a foot with no step.
- **Command:** as for B3, the part "checks switched off".

**B5. An empty title.**
- **Fault:** in `title.go:59`, `case !reading.holds() && reading.judged() && title.Unclear == ""`.
- **Input:** one run of each thing and a title with `holds` alone. `Title()` gives `""` and no error, so a page has no title and nobody is told (principle 11).
- **What the tests say:** the lists pass and found passes. The general test sees it in 8 of 13 runs, by one result each time. A real fault would merge on a lucky run and then turn an unrelated pull request red.
- **Fix:** the row "no title for what does not hold" has only runs that mix. Add the same with `1|2` and with `1,1|`, both refused. Make `titled()` of the generator write one run now and then.
- **Command:** `cd $B; python3 o.py`.

**B6. What the generator never writes.** These faults survive the general test. The first survived 12 runs of 12, and so did the next two:
  - a title that names a second, wrong thing after the first one;
  - a first word made of a unit and a figure ("s3");
  - the sign `h` taken out of the list of times.
- The listed cases see all three, so nothing false ships today. The doc promises to list these gaps and has no line for this piece.
- **Fix:** three lines under "What the generator never writes", with the name ending in a full stop of B2 until that is mended.
- **Evidence:** `trials-before.md` of the first critic, the runs of `m.py` and `m3.py`. I judged them and did not run them again.

**B7. A comment out of place.** "Starts gives the first words of a phrase…" stands at line 548, over `thing()`, with an empty line between; `starts()` is at line 517 with no comment. **Fix:** move it.

- Runner-up: the strongest case for the option not chosen, the same 8,000 results at each run. B5 shows it: a fault that one result in 8,000 meets is then always red or always green, never a coin toss on someone else's pull request. The choice of changing results stands (the user's delegate made it), but it needs a listed row for each rare refusal, and B5 has none.

Right as it is (faults that I planted, or that the first critic planted and I judged):
- The zero, "less is better" and "more is better", the statistic, and the counts of runs, uneven ones too: each fault was red in the general test.
- The least and the largest difference of pairs, their sign and which thing is less which: red in the general test. Fewer decimals than the sentence is red as well; only more decimals pass (B3).
- "Not clear" for a miss, by the percent or by the `least`, and whose difference it is among three: red in the general test.
- Names in a title: the longest first, any case, the short name, the way out of a refusal. All red in the general test. What is `said` of a thing is seen by found and by the lists.
- The word of a title by the sign of the leading difference: seen by the general test in 10 runs of 12, and always by the lists.
- A unit at the start of a condition keeps its letters: a forced capital is red in both.
- `isSo()` lists the words of a title by hand, apart from the code: no constant or expression is shared.
- Security and dependencies: no new surface and no new module; an unknown medium or kind is refused by name.

Count: 0 blocking, 5 important (B1 to B5), 2 minor (B6, B7).
