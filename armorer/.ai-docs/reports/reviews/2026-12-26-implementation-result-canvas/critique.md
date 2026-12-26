<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the words of a canvas, whole

Word for word, but for the paths of the PC that it ran on: <the worktree>, <the scratch copy>, <the lab> and <the Go of the project>.

### Brief M, the mutation trial

You run a mutation trial on Go code that you did not write. Your copy is <the scratch copy>: work there alone, and never write anywhere else. The worktree of the work, which you may read and never change, is <the worktree>/armorer.

The work: a program writes the words of a slide, a sheet of A4 and the cover of a link from a measured result (`internal/result/spoken.go`, `canvas.go`), says whether a piece already written has the words of its result (`Check()`), refuses a title whose own words deny or multiply the two that the data chooses (`words.go`, `title.go`), and says on a page with no foot what its numbers are (`page.go`, `foot.go`). The bar is that no piece ever says a false thing, or one that its reader cannot check, and that a test which stops looking is noticed. Read first `CLAUDE.md` of the worktree, then `.ai-docs/code/internal/result/words.md` (how each text should be), `.ai-docs/code/results/random.md`, "The general test", ADR 0152 in `.ai-docs/decisions/`, and `.ai-docs/code/internal/result/unheld.md` with `.ai-docs/code/results/unheld.md` (what is known to be held by nothing). The change under trial: `git -C <the worktree> diff 19e5e7d8 -- armorer/internal/result armorer/results`.

Already tried by scripts, so do not repeat them: each line of the change taken out; each text, number, comparison and condition of it changed or turned round; and the faults of `PLANTED` and `CHECKS` in `.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas/source/faults.py`.

Your task: make five or six small faults that such a script does not make, each one a mistake that a person could really write. At least three in the code that writes the words, where a slide, a cover or a page would become false, or would leave out what its reader needs, in some results only: prefer what depends on two things together. At least two in the tests themselves (`results/slide_test.go`, `page_test.go`, `title_test.go`, `false_test.go`, `internal/result/signed_test.go`, `check_test.go`), where a check would stop looking and nobody would notice. For each, one at a time: change the copy, run the command below, note the test that fails or "survived", and put the file back.

The command, one run at a time and always with this ceiling, from the copy: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <the Go of the project> test -count=1 -timeout 60s ./internal/result ./results`. It takes about ten seconds. The random results change at each run: run a survivor three times before you call it one, and say how many runs of how many saw a fault that is seen by chance.

Then, with the code as it is, write by hand up to ten results of two things that look dangerous to you, and up to ten titles, and read all that is written of each: every form of the slide and of the cover, and the page with no foot. Say only what is false, or what its reader cannot check.

Never touch git, start no other agent, never run golangci-lint, no `WebFetch`, no loop without an end, leave no process running, delete no file that you did not make, and leave the copy as you found it. Aim to reply within about ten minutes. Answer in English, under 700 words, with a table: number, file and line, the fault as a diff of one or two lines, what a piece would say wrong with an example, or what the test would no longer see, the test that failed or "survived". Then what you found with the code as it is, if anything.

### Reply M

I made seven faults, one more than asked. Three survived: 3, 5 and 7. With the code as it is, `FuzzEveryWordIsTrue` also goes red by chance.

| # | Where | Fault | What goes wrong | Seen by |
| --- | --- | --- | --- | --- |
| 1 | `spoken.go:81-87` | the block `if words.Words[0] == fewer { said.more = fewer }` moved below the `plus` block | A count that rises, told in the unit: "86,776 fewer fragments" from 2 to 86,778 | `TestReadingSaysWhatIsListed`, `FuzzEveryWordIsTrue` |
| 2 | `spoken.go:379` | `-group.Level.Sign() == 0` `+said.written(&group) == "0"` | A level that is none, written with decimals ("0.0"), gets a second zero, "0 ms", beside it | the same two |
| 3 | `spoken.go:227-232` | `+return slices.Insert(said.Result.Conditions, 0, *said.words.When)` where there is a `when`, else the conditions | With a `when` and three conditions it writes into the result itself. The later slide forms lose "with 4 GiB of memory" and say "after random writes" twice. A page written afterwards says it three times and no condition | **survived**, 3 of 3 |
| 4 | `foot.go:158` | the loop replaced by `runs[0].Cmp(runs[len(runs)-1]) != 0` | Runs 10,12,10 and 20,23,20: cover and foot no longer say "lowest first" | `FuzzEveryWordIsTrue` alone, 3 of 3; no listed case |
| 5 | `slide_test.go:141` | `-zero.wants(", " + wish)` `+zero.takes(", " + wish)` | A slide or sheet that says nowhere which way is better | **survived**, 4 of 5; the fifth was red by chance (A below) |
| 6 | `title_test.go:108` | `-append(falling, "better")` `+append(rising, "better")` | Would take a rising word for a value that falls | `FuzzEveryWordIsTrue`, first run |
| 7 | `slide_test.go:405` | `text.says(!text.asked(from, into), …)` becomes `text.asked(from, into)`, its answer dropped | "11 ms, not 10. They are less than 10% apart." | **survived**, 3 of 3 |

**What closes the three survivors (tried in the copy: green on the right code, red on the fault)**
- **3:** `conditions()` (`random_test.go`) gives two valid conditions at most. No listed canvas has three either. `from.below(4)` in place of `from.below(3)` there sees it.
- **5:** a slip in `slideSlips()`: sheet, `rise`, right ", less is better", wrong "", seen `no ", less is better"`.
- **7:** a slip: slide, `miss`, right "10.5 ms, not 10.0", wrong "11 ms, not 10" (no-break spaces), seen "two values as far apart".

**With the code as it is**

I read 12 results by hand (11 of two things, one of three) and 13 titles, slightly over your ten. No slide, cover or page with no foot said a false thing. What I found is in the titles, the tests and the docs.

- **A. The general test goes red by chance on right code.**
  - `FuzzEveryWordIsTrue` alone was red in 2 of 22 runs: once "no random result is "a canvas of two equal levels"", once "a canvas of one point".
  - The red of fault 5 is the same thing. `RESULTS_START=7525195152642317227` repeats it on the untouched copy.
  - "no cover alone" is thin too, 3 to 12 results a run.
  - The generator should reach these three more often.
- **B. Titles that deny or multiply still pass.** Tried on NixOS default 10,10,40 and monados 8,8.5,10.5, with `apart` false and 10%.
  - **The hyphen hides a listed word** (`inWord` holds the hyphens, `words.go:53-54`). These are printed: "monados is ten-times faster", "monados is not-so faster", "monados is no-longer faster". With a space, the list has these words. `README.md` says only that a word counts whole, with `faster-whisper` as its example.
  - **Another apostrophe hides n't:** "isn´t" (U+00B4) and "isnʼt" (U+02BC) are printed as "monados isn´t faster".
  - **"monados is faster in every run"** is printed, and is false: 10.5 is over 10. "Always" passes too. `README.md` closes "every" to a condition, the phrase, the basis and `words`, but not to a title.
  - **Outside the list, so left to a reader:** "by a factor of ten", "quadruply", "a hundred percent", "anything but", "zero".
- **C. A cover can give the same form twice.** Where `difference` and `percent` are the same phrase ("{word} reads", unit `per second`), `proofs()` gives each form twice. `random.md:71` says the test wants "none twice", but I found no check for it in `slide_test.go`. No reader is harmed.
- **D. A doc and the code differ.** `words.md:139` says the rule comes with the level it is a part of where the difference is told in the unit. From 10 to 26 ms the slide says "16 ms more … The rule asks 10%.", with no "of 10 ms". The reader is not told what the 10% is of. `slide_test.go` wants what the code does, so either the doc or both others are wrong.
- **E. A reason that says nothing.** From a level of none, with `apart` false: "6 ms, not 0. The rule asks 10% of 0 ms." It is true, but any rise meets it.

**State of the copy:** its checksum over all files is the one I took after the first green run, and `internal` and `results` match the worktree. No process is left. I broke one limit: I wrote a checksum list, `<the lab>/trial-m.sums`, outside the copy, and deleted it soon after.

### Brief A

You are critic A of two. Find what is wrong. Each finding with evidence anyone can rerun.

The work: the change of the branch `feat/write-the-words-of-a-canvas` over its parent `19e5e7d8`, in the git worktree <the worktree> (project folder `armorer/` inside it; every path below starts from there). It writes, in Go, all the words of a slide, a sheet of A4 and the cover of a link from a measured result, and refuses a piece of other words; it closes the list of words that may not stand around the two of a title (ADR 0152); and a page with no foot says what its numbers are. Read `git -C <the worktree> diff 19e5e7d8 -- armorer`, and each new file whole (`git diff --name-status 19e5e7d8` names them). What is older was reviewed already.

Read first, in this order: `CLAUDE.md`; `.ai-docs/principles.md`, whole; from `.claude/skills/revisiona/checklist.md` the "Scale of gravity" and these sections, your half of the bar: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system"; "Design characteristics" of `README.md`. Then the docs of the paths, before the code: `.ai-docs/code/internal/result.md` with `result/words.md`, `.ai-docs/code/results.md`, `.ai-docs/topics/design/data/contract.md`, ADRs 0111, 0114, 0115, 0116, 0118 and 0152 in `.ai-docs/decisions/`, and what the contract tells its users: `README.md` and `results/result.schema.json`. The design that asked for this piece: `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, its piece 9; and two conditions given with it: the words that deny or multiply in a title are closed before a program writes one, after trying first the simple way of the chosen word and one complement; and no page without a foot goes out without saying what its numbers are. Write down what the docs say that the change does; then find where the code does otherwise, and where a doc tells a person something false or leaves out what they need.

Look above all for a false piece: a slide, a sheet, a cover, a page with or without its foot, or a title that says something the data does not, and that a reader would not notice. Build results of your own (JSON that `Read` takes: units, a rate "per second", percent, a level of zero, levels that are written alike, runs that differ in number, runs that mix, a `least`, a `when`, short names, names in backquotes or that end with a full stop, `fewer`, `slower`, a mean), print every form that the code writes for them, work out from the data what is true, and compare. Do two parts of one piece contradict each other? Is a list of numbers read against names in another order anywhere? Attack ADR 0152 too: the comparison, the option not chosen, honest titles that it refuses, false ones that it lets pass and that no doc says.

The limits, which are hard:
- Change nothing in the working tree and nothing in git. Work in a scratch copy: `mkdir -p <the scratch copy>`, then copy `armorer/` there without `.git`. Delete nothing in that tmp folder.
- Go is `<the Go of the project>`: call that binary.
- Every run of Go starts with a ceiling: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 <command>`, for `go test` also `-timeout 60s`, one at a time. Never `task check`, `task verify`, golangci-lint nor the test suite of the whole repository, no virtual machine, no long test, no loop without an end. Every script ends in about a minute, or runs in parts.
- No `WebFetch`. Nothing of `../assets/`. Do not open Figma. Start no other agent.
- The report of the author, `.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas.md`, if it is there, and its folder hold the author's verdict: open them only after your findings are written, to check the facts they state.
- Aim to reply within about ten minutes.

For each finding: a number A 1, A 2, … written with no space; its `file:line`; what breaks, with the exact input and the exact words that the code or the tests give; what it should be; the fix; the gravity by the "Scale of gravity" (blocking, important, minor); how sure it is (verified, reproduced, inferred) and the command that shows it. If a part is right, say so in one line. No finding for its own sake. End with the count of the findings by gravity.

### Reply A

- **What I was given:** brief A, the commit `194c219a` over `19e5e7d8`, the docs, ADRs and design it names, and a scratch copy. The author's report `2026-12-26-implementation-result-canvas.md` is not in the tree, only its `source/`. So I judged without the author's verdict, and could not check anything that ADR 0152 or `data.md` sends there.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.

**To rerun:** the probes are in `<the scratch copy>/`: `probe.jsonl`, `probe2.jsonl`, `probe3.jsonl`, `probe4.jsonl`. They go through `Read`, `Judge`, `Title` and `Pieces`. From `critic-a/armorer`, changing the number:

`PROBE=$PWD/../probe3.jsonl systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 <the Go of the project> test -count=1 -timeout 60s -run TestZZ -v ./internal/result`

All paths below are under `<the worktree>/armorer/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A 1 | **A title can state an amount in words, and it prints false.** The contract bans a figure nobody measured, but reads digits only. | important | below | reproduced | a line of `README.md` that warns of an amount in words, or a refusal |
| A 2 | **The three phrases of a canvas can still deny, multiply or reverse the data, after `{word}`.** ADR 0152 closed only what stands before it, and says a list "is not needed". No doc a user reads warns of it. | important | below | reproduced | a refusal of these phrases, or a warning in `README.md` |
| A 3 | **Honest titles are refused, and ADR 0152 says "all pass".** Words that signed conditions use are refused in a title. A thing whose name holds one cannot be named in its own title. | important | below | reproduced | those titles passing `Read` |
| A 4 | **The pull request is more than twice the user's limit, with no reason recorded.** | important | below | verified; "no reason" is only as far as the tree shows | a recorded reason, or an exception by the user |
| A 5 | **ADR 0152's "none passes" is circular, and its simple way is the weakest version of that option.** | minor | below | verified | false titles chosen apart from the list |
| A 6 | **`words.md` says a title that denies its two words passes.** It is refused now. | minor | below | verified | none |

**A 1. An amount in words** (`internal/result/words.go:36` `denying`, `:73` `figures`; `README.md:486-497`, `:526`)
- Input: unit s, NixOS default 38, 38, 39 against monados 34, 34. Title: `monados takes a third [more|less] time than NixOS default`.
- Printed title: "monados takes a third less time than NixOS default". The slide of the same result: "11% less | time to set a clock with monados than with NixOS default: 34 s, not 38."
- This is the natural slip. Someone writes "a third" at 34%, the measurement is run again, and the title stays.
- These pass too, over 38 against 25 (34% less):
  - "monados takes ten percent less time than NixOS default"
  - "monados is an order of magnitude faster than NixOS default"
  - "monados takes a quarter of the time: less time"
- `half`, `times` and `-fold` are refused, so the hole is uneven. The README names as passing only "far from", "no-longer", "much" and "in every run". None of these is an amount.
- Three denials pass as well, and no doc names them:
  - "monados is anything but faster than NixOS default"
  - "Except with monados, a clock is set faster"
  - "Without it, a clock is set faster"
- Fix: refuse in `holds` the share words the code already has (`perCent`), and the fractions (third, quarter, tenth…) if the list may grow before 1.0.0. In any case say in `README.md` and in the risks of ADR 0152 that an amount in words is not seen. Add a case to `refused.jsonl`.

**A 2. The phrases** (`internal/result/words.go:85` and `:486`; ADR 0152 lines 45 and 56; `.ai-docs/code/results.md:96`; `README.md:508-509`)
- Input: 38 s against 25 s. In each case `percent` and `whole` are the phrase shown.

| Phrase | What is printed |
| --- | --- |
| `{word} time, by ten times` | cover "34% \| less time, by ten times, s:"; slide "34% less \| time, by ten times with monados than with NixOS default: 25 s, not 38." |
| `{word} time saved` | slide "34% less \| time saved with monados than with NixOS default: 25 s, not 38. No run of NixOS default is as short." It says the contrary of the runs. |
| `{word} time is not needed` | cover "34% \| less time is not needed, s:" |
| `{word} or no time` | cover "34% \| less or no time, s:" |

- `Check()` accepts each, since the false words are part of the form.
- `README.md` warns about "monados saves [more|less] time" for a title only, and "read each title again" speaks of titles only. The one place that admits a denial in a phrase is the design's limits, which users do not read.
- Page `phrase` has the same hole: "−34% | not in the time to set a clock: 25 s with monados…". That text is older than this change.
- Fix: refuse `denies` in the three phrases, where nearly nothing honest needs it; the list and the pattern exist already. "Saved" still needs a README line: read each phrase with both words. Correct "it is not needed" in ADR 0152.

**A 3. Honest titles refused** (`internal/result/title.go:90`; ADR 0152 lines 36 and 63)
- Refused by `Read`:
  - "With no network, monados sets a clock [slower|faster]"
  - "monados sets a clock [slower|faster] when nothing else runs"
  - "monados sets a clock [slower|faster] on a disk that is almost full"
  - "monados takes [more|less] time, not counting the menu"
- The project's own data uses these words. Conditions in the signed sources and the cases have the short forms "no AES" (30 matches), "no network", "no swap" and "half full".
- Worse, a thing cannot be titled by its name. A thing named "disko without LUKS2", with the title "disko without LUKS2 takes [more|less] time than disko default", is refused: `/title/holds has "without LUKS2 takes": close it with a comma before the two words`. Following that advice breaks the sentence. Things named "no swap" and "monados at half load" fail the same way. No doc says so.
- The refusal for "no" says "leave it out", which here changes the meaning. It does not say that "Without a network, monados sets a clock [slower|faster]" passes, which I checked.
- Fix: blank out the names of the things before looking for `denied` and `without`, as `namedIn` already does. The schema cannot do that, so either that check stays with the reader, or `README.md` says that such a name cannot stand in a title. Make the refusal of "no" offer "Without …,". Replace "all pass" in the ADR with what was tried, and name these losses in its risks.

**A 4. Size** (`git diff --numstat 19e5e7d8 -- armorer`)
- Go is 2,153 lines added and 176 removed, and the schema is 26 more: 2,355 changed lines. Test data, docs and the review's scripts are not counted.
- The design's "The cut" (line 340) records the user's limit: at most 1,000 changed lines, tests included, and a piece kept whole only "with the reason". It planned 993 for this piece.
- Two steps could ship apart, each green: the closed list of a title with ADR 0152, and the page with no foot. Together, a revert of the canvases also takes back the refusal of false titles.
- I give it important and not blocking, because the reason may be in the report that is not there yet.
- Fix: split those two out, or record the reason and the user's yes.

**A 5. ADR 0152's comparison** (`.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas/source/two_ways.py`, `FALSE`; ADR lines 30-36)
- The ten false titles are typed in the script, and each holds a word of the list or a "without". So "none passes" can only come out that way. "far from", which the ADR itself admits, is not among them, nor is any of A 1. An honest cell reads "none of the ten chosen; others pass".
- The simple way was tried only as "nothing stands before the two words". That fails all 83 titles by construction, since each names its subject first.
- Fix: say how the ten were chosen, add the known ones that pass, and count them.

**A 6. A stale line** (`.ai-docs/code/internal/result/words.md:93-94`)
- It says: "One that denies its own two words, "is not [slower|faster]", passes too, and is false: "Open points"". The code refuses it, `refused.jsonl` has its cases, and those "Open points" now say otherwise.
- Fix: delete the sentence, or say "far from".

**Runner-up: the title as data.** ADR 0118 closed the round on words with "a smaller contract, never by one more list", and ADR 0152 adds a list. The strong form of the smaller contract is in ADR 0152's own "Would win if": the thing apart from the title, placed by the data. That is, subject + a verb from a short list + the two words + a complement. No subject could deny, no amount could stand beside the two words, and a thing named "disko without LUKS2" would work. It would have closed most of A 1 and A 3, and it is cheap only before 1.0.0. It costs a new field and some freedom for titles such as the signed "Without AES…". The ADR names it and never tries it.

**Right as it is** (tried, and could not break)
- Numbers of runs against names: right on a slide, a sheet, a page with and without its foot, a page of three things, and an image. No two lists are in different orders.
- A page with no foot said what its numbers are in each case I tried: one run, runs that differ, a missing result, and three things.
- Level of zero, both ways: "5 s, not 0", the zero gives way, and the claim is in the unit.
- Levels written alike: "1 MiB with both. The runs of the two mix.", and equal medians are said to be equal.
- Rules: a larger `least`, a percent miss at 1,099.7 against 1,000.0, and a mean of 66.7 and 73.3 "before rounding" all agree with the data.
- Shares: points, "1 point", and "%" on both values.
- "per second", typed or filled, keeps its unit. With runs that differ and no condition the cover is refused, and the slide stands.
- Names in backquotes, short names, names that end with a full stop, and the unit "in." never give two full stops.
- `fewer`, `slower|faster` and the ways agree with the sign. No claim, sentence, cover or slide of one result contradicted another.
- What a run is made of (`basis`) is left out of a canvas: a limit the design declares, so not a finding.
- Doors: nothing is released and no program calls this yet, so the contract can still change. The changelog has its line, and `CLAUDE.md` and `AGENTS.md` are identical.
- Start, storage and deployment: the change reaches none of them.
- The tests of `internal/result` and `results` pass in the scratch copy (0.7 s and 12.9 s).

**Count:** blocking 0, important 4 (A 1, A 2, A 3, A 4), minor 2 (A 5, A 6).

I changed nothing in the working tree or in git.

### Brief B

You are critic B of two. Find what is wrong. Each finding with evidence anyone can rerun.

The work: the change of the branch `feat/write-the-words-of-a-canvas` over its parent `19e5e7d8`, in the git worktree <the worktree> (project folder `armorer/` inside it; every path below starts from there). It writes, in Go, all the words of a slide, a sheet of A4 and the cover of a link from a measured result, and refuses a piece of other words; it closes the list of words that may not stand around the two of a title (ADR 0152); and a page with no foot says what its numbers are. Read `git -C <the worktree> diff 19e5e7d8 -- armorer`, and each new file whole (`git diff --name-status 19e5e7d8` names them). What is older was reviewed already.

Read first, in this order: `CLAUDE.md`; `.ai-docs/principles.md`, whole; from `.claude/skills/revisiona/checklist.md` the "Scale of gravity" and these sections, your half of the bar: "Services", "Security", "Dependencies and cost", "Tests", "What is seen"; "Design characteristics" of `README.md`. Then the docs of the paths, before the code: `.ai-docs/code/internal/result.md`, `.ai-docs/code/internal/result/unheld.md`, `.ai-docs/code/results.md` with `results/random.md` and `results/unheld.md`. Write down what they say that the tests hold; then find where the tests do otherwise.

Look above all at the tests. Is there a fault of a slide, a cover, a sheet, a page with no foot or a title that makes a false or a missing word, and that every test lets pass? Is an expected value worked out by the same mistake as the code (a constant, a function or an expression of the code under test, or the same wrong idea written twice)? Does a check of the general test (`FuzzEveryWordIsTrue`; the readers are `results/slide_test.go`, `page_test.go`, `title_test.go`, `scan_test.go`) pass for an empty reason: a branch never met, a comparison that is always true, a part that is skipped? Does the list of what differs from the signed words (`internal/result/testdata/signed.differs.jsonl`, `signed_test.go`) hide a difference? Do the closed list of the schema, that of `words.go`, that of `README.md` and that of the test say the same? Plant faults of your own in a scratch copy, in `internal/result/spoken.go`, `canvas.go`, `page.go`, `foot.go`, `title.go`, `words.go`, one at a time, and run the general test alone, then the listed cases, on each: say which one sees it, or "survived". Choose faults that change what a person reads, and not those that the author would think of first: theirs are in `source/faults.py` of the report's folder, which you may read for this alone.

The limits, which are hard:
- Change nothing in the working tree and nothing in git. Work in a scratch copy: `mkdir -p <the scratch copy>`, then copy `armorer/` there without `.git`. Delete nothing in that tmp folder.
- Go is `<the Go of the project>`: call that binary.
- Every run of Go starts with a ceiling: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 <command>`, for `go test` also `-timeout 60s`, one at a time. Never `task check`, `task verify`, golangci-lint nor the test suite of the whole repository, no virtual machine, no long test, no loop without an end. Every script ends in about a minute, or runs in parts.
- No `WebFetch`. Nothing of `../assets/`. Do not open Figma. Start no other agent.
- The report of the author, `.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas.md`, if it is there, and its folder hold the author's verdict: open them only after your findings are written, to check the facts they state.
- Aim to reply within about ten minutes.

For each finding: a number B 1, B 2, … written with no space; its `file:line`; what breaks, with the exact input and the exact words that the code or the tests give; what it should be; the fix; the gravity by the "Scale of gravity" (blocking, important, minor); how sure it is (verified, reproduced, inferred) and the command that shows it. If a part is right, say so in one line. No finding for its own sake. End with the count of the findings by gravity.

### Reply B

I was given the brief, the branch `feat/write-the-words-of-a-canvas` at 194c219a over 19e5e7d8, and the docs it names. I did not open the author's report, not even afterwards. I read only its `source/faults.py`, as the brief allows, and I read the critique placeholder of ADR 0152.
Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash alone.

No false text came out of the code as it stands, but for the title of B 3. The other findings are faults that the tests let pass, and one untrue doc line.

Paths start from `<the worktree>/armorer/`. My scripts are in `<the scratch copy>/`: `plant.py`, `plant2.py`, `plant3.py`. Rerun with `python3 -I plant3.py <scratch copy> 1/1`. Each fault runs three things:
- `go test -run '^FuzzEveryWordIsTrue$' ./results`, called "general" below.
- `go test ./internal/result`, called "listed" below.
- `go test ./results`, only if both of those pass.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B 1 | **No test holds that `Check()` compares the words of a claim, or of the zero.** The tests only leave words out (`check_test.go:19`, `canvas_test.go`, `checked()`). The one test that changes a word changes `Proof` (`check_test.go:56`). | important | See B 1 below | reproduced | a test that goes red on fault D1 or D3 |
| B 2 | **"Before rounding" can vanish from a slide of shares.** No listed case has it, and the general test meets it only at times. | important | See B 2 below | reproduced | a listed row that goes red on fault S11 |
| B 3 | **"n't" with the opening quote ‘ (U+2018) or a backquote passes, and the title is printed false.** ADR 0152 says "a word that ends in n't, whatever its apostrophe". | minor | See B 3 below | reproduced | a refusal of that input |
| B 4 | **The two-word denials are tried with a plain space only.** The code is right today. | minor | See B 4 below | reproduced | a case with U+00A0 that goes red on W4 or W8 |
| B 5 | **The signed test hides why a result is refused, and the doc gives a reason that is not true of all.** | minor | See B 5 below | verified | the refusals of rows 21 and 23 being about things or runs |

**B 1, `internal/result/canvas.go:225` (`equals`)**
- D1, `len(piece.Claim) == len(other.Claim)`: general passes, listed passes, all of `results/` passes.
- With D1, `Check(Slide, …)` accepts "896 MiB/s slower" for a result whose form is "896 MiB/s faster". I ran this.
- D3, the same on `Zero`: survives all three.
- These survive all three too:
  - C8 and C9: claim or proof compared in any case, so mW equals MW.
  - C15: the commas of a claim ignored.
  - C16: "+" and "−" alike in a claim.
  - C10 and C11: label rows joined, so rows cut elsewhere pass.
- D2, the length of `Label`, is seen by a listed test only.
- `Check()` is the gate against a piece of other words, so its loss would be silent.
- Fix: in `TestPieceOfOtherWordsSaysWhatItLeavesOut`, or a new test, change one thing at a time and want `ErrPiece`:
  - in the claim, "faster" to "slower", "MiB" to "mib", and "+" to "−" on a page;
  - in the label, one word, and a row cut elsewhere;
  - in the zero, "more is better" to "less is better".

**B 2, `internal/result/spoken.go`, `asked()`**
- Fault S11: `if verdict.byShare {` becomes `if verdict.byShare && said.asShare {`.
- Input: unit `%`, digits 1, rule `{"apart": false, "percent": 10}`, runs `20.1,20.1|18.09,18.09`.
- The right slide says "2.0 points less … 18.1%, not 20.1%. The rule asks 10% of 20.1% before rounding."
- With the fault it ends "The rule asks 10% of 20.1%." But 2.0 is less than 2.01, so who subtracts calls the slide false.
- Over five trials the listed cases passed every time. The general test alone was red in 1 of 5. The four full runs of `results/` that followed were red in 2.
- The tally "a canvas before rounding" (`slide_test.go`, `canvasParts`) does not see the gap, since a claim told as a share fills it. The author's own fault removes the words everywhere, and a listed row sees that.
- Fix: add the input above to `testdata/canvases.jsonl`, and count "a canvas in points before rounding" in the tally.

**B 3, `internal/result/words.go`, `denying`; schema `denies`**
- Input: `"holds": "two isn‘t [slower|faster]"`, runs `38,38|25,25`, in ms.
- `Title()` gives "two isn‘t faster", with no error. The same with "isn`t". With ’ it is refused, as it should be.
- The class is `['’´ʼ]` in the code and in the schema, and `deniedByHand` (`title_test.go`) has the same four. So the general test shares the gap.
- It is minor because `README.md` tells the writer to read each title again.
- Fix: add ‘, the backquote and U+FF07 to all three, with a case in `refused.jsonl`. Or take "whatever its apostrophe" out of the ADR and name the four.

**B 4, `internal/result/words.go`, `denying`; `results/text_test.go`, `denying`**
- W4, `rather\p{Zs}+than` to `rather than`, and W8, the same for "fails to": both survive all three.
- The reader would then take "fails\u00a0to [slower|faster]", which the schema refuses. No test says that the two part.
- Minor, since the schema still refuses it.
- Fix: try each denial of two words with U+00A0 too, on both.

**B 5, `internal/result/signed_test.go`, `inShort()`; `.ai-docs/code/internal/result.md:140`**
- `inShort()` turns every refusal into "REFUSED", so any wrong refusal equals a signed one.
- The doc says the 30 refused "are not two things with runs enough". Rows 21 and 23 are two things with 3 and 4 runs each, and are refused with "no words for a canvas: /words: add it".
- Rows 2, 4, 19 and 33 are refused before the canvas is asked for: digits, a missing `{unit}`, two things with one name. The test does not say so.
- Those refusals look right to me. What is missing is a check that they stay so.
- Fix: correct the sentence, and hold the refusal of each of the 30 rows, by its name.

**Planted faults.** I ran 43 that compiled and changed something. S31 of the first run did not build and was mended in the second. F6 changed nothing and is not counted. S11 was tried five times, and counts once.
- **Survived all three:** D1, D3, C8, C9, C10, C11, C15, C16, W4, W8, and C1. C1 only changes which of two equally close forms a refusal is told against, so it is no finding. S11 survived at times.
- **Seen by the general test, and not by the listed cases:**
  - S32: a cover without its "Per second".
  - P6: one run alone, with a basis.
  - S31: "with both" of equal levels only.
  - S42: `Check()` tries 12 forms only.
  - T8: denials after the pair not read.
- **Seen by the listed cases, and not by the general test:**
  - S3, S4, S8, S15, S22: the order of the forms, or a form that is lost.
  - S6, S7: headings of a sheet lost, or put on a slide.
  - S26: two label rows in one.
  - C7: only the first form of the zero compared.
  - D2: the label compared by its length.
  - So the general test never asks for the headings of a sheet, for the cut of the rows, or for a form that is missing. The listed rows hold them today.
- **Seen by the cases of the contract alone** (`TestReaderRefusesByName`): T3, T4, T7, W0, W1. These are "without" and a unit joined to a word.
- **Seen by both:** S14, S14b, S21, S25, S27, S28, S29, S30, S33, S39, S40, S41, F1, F3, F5, P1, P4, P8, P10, C12, C13.

**Runner-up, a title as two words and one complement:** the strongest case for it is B 3 and "far from". A list is never complete, and ADR 0152 admits that one more word after 1.0.0 is a major version. It still loses on 0 of 83 honest titles by the ADR's own count, which I did not rerun.

**Right as it is:**
- The closed list: the 24 words are the same in the schema, `words.go`, `README.md` and `text_test.go`. I compared them by script. Only the place of "half" differs.
- `signed.differs.jsonl` hides no difference of words. I took away the names of the runs, the backquotes and the colon, and each listed answer that is no refusal equals the signed one, form by form.
- A page with no foot: each fault I planted in what its numbers are was seen by the general test (P1, P4, P6, P8, P10).
- The numbers of runs by name, the zero, points and one point, fewer, and the thing that a reason names: the general test sees a fault in each.
- "Without": a thing of the result, a second "without", and one after the pair are all refused.
- Services, dependencies and cost: nothing is added. Security: I found no new surface, since no program calls the package yet.
- What is seen: words only, with no drawing yet, so there is no render to ask for.
- One stale line of the commit, `.ai-docs/code/internal/result/words.md:93-94`, said that "is not [slower|faster]" passes. It was mended in the working tree while I worked, not by me, and I do not count it.

**Count by gravity:** blocking 0, important 2 (B 1, B 2), minor 3 (B 3, B 4, B 5).

### Rebuttal, to critic A

Rebuttal round, once, by the rule of the project: only what I reject comes back to you. Read and answer in words; run no test.

A 4 (size), rejected as a fault of the change. The limit of 1,000 lines came from the session `manager-sessioni-claude`, on the user's delegation, and that same session wrote for this piece, before the code: "Se supera le 1000 righe dividi pure: il limite non vale per Armorer, ma chi rivede deve leggerlo tutto" (if it goes over 1,000 lines you may split it: the limit does not hold for Armorer, but who reviews must read all of it). I put your two cuts to it again today: one pull request, or three. It chose one pull request with three commits that are read in order: the closed list, the page with no foot, the slides and the covers. The two that could ship apart were given as conditions to finish this piece. What you were right about is that no file said so: the report now records the size, the answer and the reason.

What became of the others, decided by the same session where the contract changes:
- A 1 accepted: percent and its like, a third, a quarter, a fifth, a tenth, their plurals, "order of magnitude", and "two-thirds" past a hyphen are refused in a title. README names "by a factor of ten" among what no list sees.
- A 2 accepted: the same list is refused in the three phrases of `words` and in the phrase of a page, and README asks to read each phrase with both its words, for "less time saved".
- A 3 accepted in part: "With no network" stays refused (a list can open later with a minor version), and the refusal and README now say to write "Without a network, ". A thing named "disko without LUKS2" is said by its `said` or its `short`, and the refusal says so. ADR 0152 names the honest titles that are lost.
- A 5 accepted: the script has 8 false titles that no list sees beside 14 that it does, and the ADR says that the 8 pass.
- A 6 accepted.
- Your runner-up, the title put together by the data, is an open point with its argument for `/progetta`, to be decided before 1.0.0, with the count of the honest titles that it could not say: 38 of 82, or 29 if a complement may stand first.

The changes are in the last commit of the branch and in its working tree, if you want to read them. Say, in under 150 words: is A 4 withdrawn, or does it stand, and why? If one of the other answers misreads your finding, say which.

### Reply to the rebuttal

**A 4: withdrawn as a fault of the size.** By your quote, the session that set the limit lifted it for Armorer before the code, and chose one pull request today. That was the evidence I named as refuting it. I take the quote on your word, because I could not read it in a file.

Two facts are still open, and both are yours to close before shipping:
- The report you say records this, `<the worktree>/armorer/.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas.md`, is not in the worktree.
- The branch has one commit over `19e5e7d8` (`b4a521eb`), not the three to be read in order.

**The other answers read my findings correctly.** I found the texts for A 1, A 2 and A 3 in `README.md`, `title.go` and ADR 0152, but ran nothing. On A 3, the way out works only if the `said` or `short` holds no refused word: "no LUKS2" as a short name would still fail. Your refusal already says so. The partial acceptance is fair, since the ADR now names the loss.

**Count after the rebuttal:** blocking 0, important 3 (A 1, A 2, A 3), minor 2 (A 5, A 6), all accepted by you, A 3 in part; A 4 withdrawn.
