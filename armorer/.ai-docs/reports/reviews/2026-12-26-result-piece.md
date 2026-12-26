<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the title, the foot and the image of a result, 2026-12-26

- Skill: /revisiona
- Commit: `1823d3dc`, one commit over `752eddd6`, on the branch `feat/write-the-words-of-a-piece`.
- Report of the author: `.ai-docs/reports/reviews/2026-12-26-implementation-result-piece.md`, read after my own look at the code.

Words used here: the *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run; a *start* is the number that makes the same 8,000 again. *Those found* are the whole results of `results/testdata/found.jsonl`. The *listed cases* are those of `internal/result/testdata/`. A *fault* is a change planted in a scratch copy, which a test should see. The *signed* code is that of the drawings the user signed. A thing has a `name`, which stands beside its value, and may have a `said`, the name as a sentence says it.

## Verdict

**Ready with fixes.** No finding blocks: nothing calls this code yet. But ten findings are important: words that are false or that hide something in results that the contract takes, and checks that would not see them. The code of the fixes is tried in one diff, `2026-12-26-result-piece/source/fix.diff`.

Level full, named by the user. First review of this work.

## Findings

"Reproduced" means in a scratch copy, with the result given. Unless said, a result has the measure "wait", in ms, less is better, a median, and a rule of runs apart and 10%. Findings 1 to 17 wait for `/implementa`; 18 is closed by this review, in the docs.

1. **A page of three things hides that one has a single run** (`internal/result/foot.go:48-62`).
   - A 10, 10, 11; B 5, 5, 6; C 20. The foot is "0 ms, less is better, lowest first. Each step is from A", and the sentence says "Medians of 3 runs each". Nothing says that C has one run, and over a drawing of three "each" reads as true of C.
   - The foot is silent because "the sentence says it", but the sentence speaks only of the two things that it judges. `.ai-docs/topics/design/data.md` asks: "A single run, or runs that were not kept, say so". The image of the same result says it.
   - The general test cannot see it: `runsOfEach()` of `results/canvas_test.go` has the same exception as the code.
   - Fix, tried: `count()` uses `countAlone()` with more than two things too, so the foot says "medians of 3 runs, of 3 and of one"; the test takes the rule from the data; a listed row.
   - Important: it fails silently. No published result of three things has uneven runs (856 looked at). Reproduced. Found by me and by critic A.

2. **The decimals of the foot and of the image are not held to those of the sentence** (`results/truth_test.go:130`).
   - The code is right today: all come from one number of digits. But the test reads each text by itself, within a range. Three faults pass every test, at each start tried: one decimal more in the foot of pairs, "+1.80 to +2.30 ms" under a sentence that says "from +1.8 to +2.3"; all the decimals of the runs in the rows of an image whose runs mix; the same where nothing is judged.
   - The author's report says that "the two ends have the decimals of the sentence above". Nothing proves it.
   - **Fix, tried: a test that compares the decimals of the sentence, of the foot and of the image with each other,** in `textsOf()`. All three faults are red at each of the three starts, and the code as it is stays green. A listed row of pairs with decimals, and one of an image whose rows have them, since none had.
   - Important: a missing test, on what the next piece changes. Reproduced: `source/before-decimals.txt`, `source/after-decimals.txt`. Found by critic B. My own faults had moved the decimals more, and were all red: from them I had first concluded that nothing was missing.

3. **An image says "one run" or "missing" of the whole measure, when it is true of one thing** (`internal/result/canvas.go:71-82`).
   - A with three runs and B with one: "wait: one run", over a foot that says "medians of 3 runs and of one". B with no result: "wait: missing", beside the row "A: 10". Of three things nobody learns which. Where `each` is a boot, it says "one run" beside "one boot each".
   - Asked: name the thing, or keep the words? **Decided: name it** (the session `manager-sessioni-claude`, delegated by the user, 2026-12-26): "wait: only one run of B", "wait: no result with B", "wait: one run each" where all have one, "wait: no result" where none has any. An image travels alone, and the page has these words already.
   - **For the user, before 1.0.0:** the signed code said "one run" and "missing" and nothing more.
   - Fix, tried: `notCompared()`; seven listed rows change, and one is new. The test writes the words by hand.
   - Important. Reproduced. Found by critic A; the word "run" for a boot by me.

4. **On an image of three, the claim can name a thing by words that stand on no row** (`canvas.go:81`, `foot.go:96`).
   - "monados", said "the new layout": the claim is "wait: −50% with the new layout", and the rows are "disko default", "monados" and "ext4". Nobody can tell whose the −50% is.
   - Asked: the name of the row, or `said`? **Decided: always the name of the row, on an image** (the same session, the same day). The page has a sentence, and keeps `said`.
   - Fix, tried: `typed()` in the claim and in "Each step is from" of an image; two listed rows change.
   - Important. Reproduced. Found by critic A.

5. **The page of the contract does not say when `unclear` is printed, and the refusal gives a false reason** (`README.md:470`, `internal/result/title.go:60`).
   - `Title()` gives `unclear` where a result is missing and where there is one run too. `README.md` says only that it "is for a difference that does not hold". So who follows it can write "The two take the same time", which then stands over "No result with B: it crashed".
   - With `unclear` left out the refusal is "add it: the difference does not hold", of a thing that crashed. It also opens with "no title for how it ends" when what is wrong is a name in a title that is there.
   - Fix: `README.md` says that `unclear` must be true also of a missing result and of one run; the refusal says "nothing is compared" there (tried, with two listed rows); a name out of its place has a refusal of its own, "a title of another difference".
   - Not the other fix, the measure in place of `unclear`: two signed titles live there, "Reads of swapped memory, measured only once" and "Signal Violet is as vivid as sRGB allows" (`results/testdata/titles.jsonl`). The session agreed.
   - Important: a doc outside `.ai-docs/`. Reproduced. Found by critic A; the opening of the refusal by me.

6. **The schema and the changelog still have the old rule of the title** (`results/result.schema.json:981` and `:992`; `CHANGELOG.md:103`).
   - The schema says "It is prose: no check reads whether it is true", and `Title()` refuses titles now. It lets the first thing stand after the two words without the other before them: "The file takes [more|less] time with NixOS" follows the schema, and is refused. `README.md` was corrected, and sends the writer to the schema.
   - `README.md` says that each change of the shape has its line in the changelog. This one has none.
   - Fix: the sentence of `README.md` in both descriptions, and one line in the entry of the changelog.
   - Important: docs outside `.ai-docs/`. Verified. Found by critic A; the changelog by me.

7. **The foot of an outcome leaves out "lowest first" where each group is flat** (`foot.go:128`).
   - Runs 5, 5, 5, 20, 20, 20: "0 ms, 6 runs". With one 6 in place of a 5: "0 ms, 6 runs, lowest first". The drawing orders the runs either way, and without the words three slow after three fast read as a change in time.
   - `order()` looks at each group apart, and so does `results/canvas_test.go:217`. The signed code did the same.
   - Fix, tried: an outcome always says it, since its two groups always differ; the test the same; a listed row.
   - Important for critic B; I had it as minor. Reproduced. Found by me and by critic B.

8. **Two full stops: "Each step is from Acme Inc.. In a virtual machine"** (`canvas.go:86`).
   - The contract takes that very name on purpose (`results/testdata/taken.jsonl:141`).
   - Fix, tried: one stop alone, and a listed row. Also such a name in `names()` of `random_test.go`, not tried.
   - Important for critic B, minor for critic A: a false sign and not a false fact, but no test looks. Reproduced. Found by both critics.

9. **Six new checks of the general test can be switched off, one at a time, with every test green** (`results/canvas_test.go:82`, `:95`, `:161`, `:224`, `:250`; `results/title_test.go:72`).
   - The level of a row, the claim against the rows, "not clear", the step, the decimals of a foot of pairs, the word of a title. `.ai-docs/code/results.md` says that a check that stops looking is seen; it was so for the sentence alone.
   - Fix, tried: `TestAFalsePieceIsSeen` in `false_test.go`, one false text for each. Each of the six switched off is red.
   - Important: a later edit can blind the reader in silence. Reproduced: `source/before-checks.txt`, `source/after-checks.txt`. Found by critic B.

10. **A title can become empty with no error, and only luck sees it** (`title.go:59`).
    - The fault: the refusal asked only where a difference is judged. With one run of each, `Title()` gives "" and no error. The listed cases are green. The general test was red in 8 of 13 runs for the critic, and in none of my three.
    - Fix, tried: two listed rows, one run of each and a missing result. Both are red on the fault.
    - Important: the red would fall on another pull request, at random. Reproduced. Found by critic B.

11. **"−3 to +1 point"** (`foot.go:106`): the span of two shares takes its singular from its upper end. Fix, tried: a span is always in "points"; the listed row "a foot of pairs of shares" and the general test held the wrong form. Minor. Reproduced. Found by me and by critic A.

12. **"Each step is from A" where all the medians are equal** (`foot.go:122-126`), so no step goes anywhere. Fix, tried: a change of nothing has no step; a listed row. Minor. Reproduced. Found by critic A.

13. **The comment of `misplaced()` promises what it does not do** (`title.go:81-83`). "disko default is [slower|faster] with LUKS2" passes where the other thing is "disko default with LUKS2", since the two words split the longer name. Fix: correct the comment, and name the case in `README.md` beside "Read the title with each of the two words". No new list of words: that round is closed (ADR 0118). Minor. Reproduced. Found by critic A.

14. **The rows of an image of shares have no "%"** (`canvas.go:98-101`): "A: 95.5", when `.ai-docs/code/internal/result.md` says "'91' alone reads as no share". The signed drawing had the unit beside its value. Fix, tried: "%" in each row of shares. Minor. Reproduced. Found by critic A and by me.

15. **"each +2 ms, 3 pairs, lowest first"** (`foot.go:110-117`): an order for values said to be one. Fix, tried: no order there; one listed row changes. Minor. Reproduced. Found by critic A.

16. **The comment of `starts()` stands over `thing()`** (`results/random_test.go:548`). Fix, tried. Minor. Verified. Found by me and by critic B.

17. **Three docs are past the 300 lines of `.ai-docs/README.md`:** `code/internal/result.md` has 394, `code/results.md` 331, `topics/design/data.md` 308. The first two were past them before this commit. Fix: split them as "Limits" says, after the branch meets `main`, so that the split is done once. Minor. Verified. Found by me.

18. **Facts of the docs that the code proves wrong or leaves out,** corrected in this commit. Minor.
    - Of the 41 planted faults, the general test sees 38. The other three are seen by those found: the space that does not break, the two signs of micro, and T1. All 41 are red, but the report of the author gives them all to the general test. At the starts 2 to 6 the same three are green. Found by me.
    - What the generator never writes had no line for this piece: a second wrong name in a title, "s3" and `h` as units, a name with a full stop. Found by critic B.
    - The case of finding 13, among what a person reads.

**Right as it is:** the sign, the size and the word of a title; whose difference it is of three; the counts of an image; pairs, their direction and their signs; a unit that opens a sentence; each refusal by name, with a way out.

## To decide

Asked in one message to `manager-sessioni-claude`, who answers for the user by delegation, on 2026-12-26.

| Question | Recommended | Answer |
| --- | --- | --- |
| Finding 3: does an image say which thing has one run, or none? | yes, in the words of the page | yes |
| Finding 4: does an image name a thing as its row does? | yes, always | yes |
| A line for `.claude/skills/revisiona/checklist.md`, "Tests", below | add it | **proposed, not written: it waits for the yes of the user** |

The line proposed, after "A test that compares a text with the data goes both ways…":

> - Where two texts show the same value, a test compares them with each other too, not only each with the data: each can be true alone and differ in its decimals.

It would have caught finding 2 (row B3). No case can be seeded beside it yet: `.ai-docs/evals/` holds its README alone.

## Doors

- The code is a two-way door: nothing calls it, it keeps no state, and a revert of the one commit takes it back.
- **The rule of what a title may name is part of the contract, and becomes one-way at 1.0.0.** Until then "The shape may still change, with its line in the changelog" (`README.md`): the line is missing, finding 6. So are the words of findings 3 and 4, listed for the user in `.ai-docs/topics/design/data.md`.

## Since the last review

- `.ai-docs/reports/reviews/2026-12-25-random-sentences.md`, finding 12, left to this piece "in NixOS" with a space that does not break: fixed, with a listed row.
- `.ai-docs/reports/reviews/2026-12-25-result-words-and-kinds.md` found "disko default takes [more|less] time than monados" taken: `Title()` refuses it now. "monados saves [more|less] time" still says the contrary of the runs, and stands as an open point of `.ai-docs/code/results.md`.
- The known fault of the general test, "give each share whole" and "would do", is cured by #373, `f27b1b94` on `main`, and is not opened again.

## Checks

- `cmp AGENTS.md CLAUDE.md`, `git diff --check` and `task check`: exit 0 on `1823d3dc`, and again on the files of this commit. Of these `git diff --check` was run without `fix.diff`, whose lines of context start with a space, as in any diff.
- `task test:unit`: exit 0 on `1823d3dc`. This review changes `.ai-docs/` alone.
- `fix.diff` applies to `1823d3dc` with `git apply -p0`, from the root of the repository. In a scratch copy `gofmt` and `go vet` have nothing to say, the tests of `internal/result` and `results` are green, and so are 20 starts more, 160,000 random results. The linter did not run on it: `task check` reads it once it is written.
- `source/faults.py.txt` plants again the faults of findings 2, 9 and 10, on the commit and on the fix.
- `main`, fetched on 2026-12-26 at `0723db3d`: no decision that ends this work. **The branch does not merge clean:** it holds an earlier form of #373, and eight files conflict: `README.md`, `internal/result/digits.go`, `internal/result/testdata/verdicts.jsonl`, `results/levels_test.go`, `results/testdata/found.jsonl`, and three docs. `armorer-contratto-frase` resolves them when it realigns the branch.

## Independent critique

- Level: full, because the user named it.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist.
- Count A: 11 findings: 9 accepted, 0 rejected, 2 to decide; 0 withdrawn after the rebuttal. Cost: 176,957 tokens and 3.4 minutes, without the part before a usage limit stopped it, which nothing measured.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 167,415 tokens and 5.0 minutes, without the critic before it.
- The first critic B was stopped by the user together with this session, and could not be resumed. The user asked to launch it again: the second had the same brief, and the trials of the first to judge. So three were started, and two replied.
- Reply A arrived before my findings were in the draft. My search had already found 1, 7 and 11, and had told them to the session `manager-sessioni-claude`. Reply B arrived after the draft held all of mine.

### Brief

Whole in `2026-12-26-result-piece/critique.md`, "Brief A" and "Brief B".

### Reply

Whole in the same file, "Reply A" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | the same result printed by my own copy; 856 published and 92 drawn results looked at | `held:` `.claude/skills/revisiona/checklist.md`, "An assertion compares with the value its spec or decision states". The class came back; the next rung, a test, is a row in `fix.diff` |
| A2 | To decide, answered: finding 3 | printed again, with B of one run and with B missing | `held:` `.ai-docs/decisions/0114-a-piece-says-what-was-measured-and-the-one-reading-writes-its-sentence.md`, driver 1, "A piece met alone is true and can be understood" |
| A3 | To decide, answered: finding 4 | printed again | `held:` `.ai-docs/topics/design/data.md`, "says of which one the difference is when there are three" |
| A4 | Accepted: finding 5, by the second of its two fixes | printed again; two signed titles of one run in `titles.jsonl` rule out the first | `held:` `.claude/skills/implementa/SKILL.md`, "A rule written in two places is whole in both". The class came back. That line gives the words to `/revisiona`, since a test of a text fails at each rewording, and a case of an evaluation has no home yet |
| A5 | Accepted: finding 6 | the two descriptions read; the title that follows them refused by a listed row | as A4 |
| A6 | Accepted: finding 8 | printed again | |
| A7 | Accepted: finding 11 | printed again: "−3 to +1 point" | |
| A8 | Accepted: finding 12 | printed again; the signed step has no height there | |
| A9 | Accepted: finding 13 | printed again | |
| A10 | Accepted: finding 14 | printed again; `unitWords` of the signed `figure.mjs` read | |
| A11 | Accepted: finding 15 | printed again | |
| B1 | Accepted: finding 7 | printed again with 5, 5, 5, 9, 9, 9 | as A1 |
| B2 | Accepted: finding 8 | printed again; `taken.jsonl:141` read | `held:` `.claude/skills/implementa/SKILL.md`, "give each check one input of the size, place and kind it meets in real use". The class came back; the next rung, a test, is a row in `fix.diff` |
| B3 | Accepted: finding 2 | three faults planted by my script: green on every test before, red after | `bar:` the line of "To decide", proposed; the case is fault A of `source/faults.py.txt` |
| B4 | Accepted: finding 9 | six checks switched off by my script: green before, red after | `held:` `.ai-docs/code/results.md`, "A check that stops looking is seen too". The next rung, a test, is in `fix.diff` |
| B5 | Accepted: finding 10 | planted by my script: green on the listed cases and at three starts; red with the two rows | `held:` `.claude/skills/implementa/SKILL.md`, "Replace each with a near one too, narrower and wider". The class came back; the next rung, a test, is two rows in `fix.diff` |
| B6 | Accepted: finding 18, closed | the trials of the first critic read, 12 starts each | |
| B7 | Accepted: finding 16 | read | |

### Rebuttal

None: nothing was rejected.

## Sources

Read on 2026-12-26:

- The diff `752eddd6..1823d3dc`, whole, with each new file; the reviewed code beside it, in `internal/result/` and `results/`; `.ai-docs/code/internal/result.md`, `.ai-docs/code/results.md`, `.ai-docs/topics/design/data.md`; the design `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, its piece 8; ADRs 0111, 0114, 0115, 0116 and 0118.
- The signed code and its results, `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/`: `result.mjs`, `figure.mjs`, `cases.json`, `every.json`.
- `CLAUDE.md`, `README.md`, `CHANGELOG.md`, `results/result.schema.json`, `.ai-docs/principles.md`, `.ai-docs/critique.md`, `.ai-docs/skills/learning.md`, `.claude/skills/revisiona/checklist.md`, `.claude/skills/implementa/SKILL.md`; the author's report with its `source/faults.py`.
- *Personal Brand → Main*, through the Figma MCP, read only: Brand Foundations, `580:3077`, and Color Specification, `0:1`. Nothing there says otherwise than the docs.
- Tools: Go 1.27.5, `task` and Python 3, from the machine. No option of a dependency joins: nothing was read for one.

Not verified:

- How the words look: nothing draws them yet. The critiques of ADRs 0114 and 0115 stay `PENDING`, since each waits for the crit of what is built.
- The 41 faults of the author on `fix.diff`: it changes the lines that they are planted on. Who applies it runs that `faults.py` again, and none that is seen now may be lost.
- A name with a full stop in the generator, and the words of findings 5, 6 and 13: none is in `fix.diff`.
