<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the random results of the sentence, 2026-12-25

- Skill: /revisiona
- Commit: `aa93e6d9`, one commit over `c236309c`, on the branch `test/read-the-sentences-of-random-results`. Begun on 2026-12-25, ended on 2026-12-26.
- Report of the author: `.ai-docs/reports/reviews/2026-12-25-implementation-random-sentences.md`, read after my own look at the code.

Words used here: the *random results* are the 8,000 that `FuzzEveryWordIsTrue` makes and reads at each run; the *listed cases* are those of `internal/result/testdata/`; *those found* are the whole results of `results/testdata/found.jsonl`; a *fault* is a change planted in a scratch copy, which a test should see.

## Verdict

**Ready with fixes.** The reader judges almost all of a sentence by itself, and it calls no true sentence false. But three kinds of false sentence pass every test: "0" for 0.07 where the runs mix, "10 runs" for twelve, and "12.35%" for 12.345%. The fixes are tried in one diff, `2026-12-25-random-sentences/source/fix.diff`: the lint has no issue, and every fault of findings 1 to 8 and 10 is red.

Level full, that of the piece. First review of this work.

## Findings

"Reproduced" means in a scratch copy. Which test sees each fault, before and after the fix: `source/faults.txt`; `source/faults.py.txt` plants them again. Findings 1 to 11 wait for `/implementa`; 12 is closed by this review, in the docs.

1. **Where no difference is told, nothing judges the decimals of a sentence** (`results/page_test.go:484`, `values()`).
   - The test asks that a level rounds from its runs and has as many decimals as the one beside it. "0" rounds from 0.07. So levels written whole pass the random results where the runs mix, where there is one run of each, where a result is missing and where one thing stands alone. So do decimals other than the `digits` that the study typed.
   - **Where the runs mix, the listed cases are green too: no test of either package sees it** (`source/every_test.py.txt`). The other three are red there.
   - It matters soon: piece 10 is to change just these decimals ("Open points" of `.ai-docs/code/internal/result.md`).
   - Fix, tried: `level()` and `decimals()` in `fix.diff`. All the numbers of a sentence have as many decimals, and those typed where they are typed. None writes as none what was measured. With no difference told, they are no fewer than the least level needs, and one more than those of the runs at most.
   - **The test that makes it red by itself** is a listed row, in `fix.diff`: "mixed, by levels that are none without decimals", 0.06, 0.07, 0.09 against 0.05, 0.08, 0.09, which wants "0.08 ms with two, 0.07 with one". The random results are red on it too.
   - Why not the listed row alone: it holds one form, and the random results meet the ones that nobody listed. Why not the exact number of decimals at random: it would copy `digitsOf()` into the test, and pass its mistakes.
   - Important: it fails silently. Reproduced. Found by me and by critic A.

2. **The doc gave this check to this piece, and the piece wrote it back as not held** (`.ai-docs/code/results.md:261`).
   - At `c236309c`: "How many decimals a level has … 7b, the first to read a sentence, holds both". Now the line stands among what no test holds, with no owner, and the report of the author does not say so.
   - Fix, with that of finding 1: the line becomes "**How many decimals a level has,** between those that the least level needs and one more than those of its runs; in pairs and outcomes, any that are alike and write nothing as none." The listed cases see which of them.
   - Important: with finding 1 the gap had no owner left. Verified. Found by me and by critic A.

3. **More than ten runs, and a percent of three decimals, are held by no test** (`results/random_test.go:467` and `:408`; `.ai-docs/code/results.md:256`).
   - "Medians of 10 runs each" for twelve runs, and "12.35%" for a rule of 12.345%, missed or met, are green in every test of both packages (`source/every_test.py.txt`). The doc names both as never written by the generator, and says that the listed cases see them. They do not.
   - Fix, tried: a group of 12 in place of 10, 12.345 in place of 12.5, and three listed rows. Then the doc says "more than twelve runs" and "more than three decimals", and its sentence on the listed cases is true.
   - Important: a test missing, and the doc says that it exists. Reproduced. Found by critic B.

4. **The plural of a run is always the singular and an "s"** (`results/random_test.go:372`).
   - `noun + "s"` is what a fault would write. A program that builds the plural by itself, as "the passs mix", passes the random results and the listed cases. One result of those found sees it, by chance.
   - Fix, tried: `each()` gives "run" with "runs" or "results", and "pass" with "passes"; a listed row "mixed, of passes".
   - Important: the generator could tell them apart before this change. Reproduced. Found by critic A.

5. **A part of the sentence can leave the generator, and every test stays green** (`results/truth_test.go:87`, `seen()`).
   - It counts the outer form alone. The basis, the conditions, the typed names, the least, the typed `digits`, the points, the rules that are not `apart` and the phrases with a capital were each taken out: all green, and their checks never run.
   - "Before rounding" shows it: none in the 8,000 of the start 1, 0 to 3 elsewhere. Left out of the code, it is green at random; the listed cases and those found do see it.
   - Fix, tried: eleven names more in `seen()`, counted by `parts()`; and `thirds()`, two means exactly 10% apart, which brings "before rounding" to 70 at least. Over 40 separate starts the rarest name comes 12 times (`source/counts.txt`), so no red by chance.
   - Important: it fails silently, at the next change of the generator. Reproduced. Found by critic A; "before rounding" by me too.

6. **Decimals are not compared inside pairs, inside outcomes, nor in "10% of 91%"** (`page_test.go:96`, `:377`, `:402`). The doc says "all with as many decimals". The listed cases see each. Minor. Reproduced. Closed by the fix of finding 1. Found by both of us.

7. **Every missing thing has one reason** (`random_test.go:478`), so the reason of one given to another passes at random. Fix, tried: a second reason. Minor: a listed case sees it. Reproduced. Found by critic A.

8. **No phrase has a capital past its first word** (`random_test.go:369`), so a rule that looks for one anywhere passes at random. Fix, tried: "in eMMC, in". Minor: a listed case sees it. Reproduced. Found by critic A.

9. **The reader would call some true sentences false** (`page_test.go:20-24`).
   - A unit that ends in a digit, as "m2" or "g CO2": `endsInFigure` takes "+2 m2" for a number with its unit left out.
   - A word that a hyphen joins: "in the real-time load" in MiB/s is read as a time, and "in the frame-rate test" in ms as a speed. The contract joins them on purpose.
   - Fix, tried: the claim must not end in the unit; the bounds of a word count the hyphen; three results in `found.jsonl`.
   - Minor here, important for the critic: the generator writes none of them, so no run of CI can be red for it. Who adds one sees the red at once, in the test that they are changing. Reproduced. Found by critic B.

10. **The way back to fewer decimals in points is not reached at random.** Taken out of the code, the listed cases alone see it. Fix, tried: the listed case "points, and more decimals would only hide them" stands in `found.jsonl` too. Minor. Reproduced. Found by critic B.

11. **A comment is broken** (`page_test.go:228-230`): "never both. // A // least is". Fix in `fix.diff`. Minor. Found by me and by critic A.

12. **Facts of the docs that the code proves wrong or leaves out,** corrected in this commit. Minor.
    - Five rules, not three, are the same steps in the test as in the code: `fewest()` and `opens()` too. Critic A.
    - The space before a unit is now held in a sentence, but in a claim, a short form and a miss. Critic B.
    - In pairs, `fewest()` counts each difference, not the level alone. Critic B.
    - A narrow wrong refusal of the typed `digits` passes: 1.41% and 1.55% with one decimal, refused with "write 2", is green (`source/refused.py.txt`). Kept as a limit, among what no test holds: a wide one is red. Critic B.
    - A new unit of time or of rate needs its line in `lasts()` or `runs()`. Critic B.
    - A phrase whose first space does not break, "in NixOS", starts a sentence in small letters. Here the reader is right and `upper()`, older than this work, is wrong. It joins the first thing of piece 8, which changes both functions. Critic B.

### The questions of `manager-sessioni-claude`

- **Does the reader judge the sentence by itself?** Yes for its form, which difference leads, each level, the difference, what the rule asks, the counts, the names, the conditions and the reasons: all worked out from the data. Not for the decimals (1, 6), and five rules are the same steps as in the code (12).
- **Are the 73 faults left to the listed cases seen there?** Yes, each planted again: `source/left.txt`. It says 75, as the author does, since two only fail `go vet`, "redundant or", and change nothing. The fault that the author gives to `TestReaderRefusesByName` is seen by nothing: letters added at the end of a refusal, which that test looks for inside the text. The doc already names the words of a refusal among what no test holds. The other 14 are green too, and change nothing by the author's report.
- **Is the time still short?** Yes: the package takes 3.5 to 3.6 s before the fix and with it, and the general test about half a second.

### To decide

None.

## Doors

None one-way. The change is tests and docs, and nothing that ships moves: a revert of the one commit gives back all of it.

## Since the last review

- `.ai-docs/reports/reviews/2026-12-25-result-sentence.md` read the sentence and left this part out, in writing. Its fixes are in `c236309c`, approved, and not read again here.
- Its random results printed the sentences and I read them; now a test does.

## Checks

- `cmp AGENTS.md CLAUDE.md`, `git diff --check` and `task check`: exit 0, on the files of this commit.
- `task test:unit`: exit 0, on `aa93e6d9`. This review changes `.ai-docs/` alone.
- Random results on the code under review: 220 rounds, 1.76 million, and 44 starts more of critic B, 352,000: no red.
- `fix.diff`: applies to `aa93e6d9`; the strict lint of `tools/checks/config/go/golangci.yml` on `results` and `internal/result` has no issue; the tests of both are green; 1.2 million random results with no red, before two names of `seen()` were made narrower, and 320,000 after.
- The default branch, fetched on 2026-12-26 at `4b430a71`: 14 commits since the branch left it, none in `armorer/`, no decision that touches this work, and the two merge with no conflict.

## Independent critique

- Level: full, that of the piece, whose level the user asked. It began as normal, with critic A on the whole of the checklist, since the change is tests alone. The author's report says full, and in doubt the higher holds: critic B then read the second half, where "Tests" is.
- Critic: `.claude/agents/critic.md`, both. Neither saw the other, nor my findings.
- Count A: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 130,788 tokens, 5.2 minutes.
- Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 148,003 tokens and 5.2 minutes, without the part before it was stopped, which nothing measured.
- Reply A arrived before my findings were in the draft; my trials had already found 1, 2, 6, 11 and "before rounding". Reply B arrived after the draft held 1 to 8 and 11.

### Brief

Whole in `2026-12-25-random-sentences/critique.md`, "Brief A" and "Brief B".

### Reply

Whole in the same file, "Reply A" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | planted again in the four forms; its trial fix grew into `decimals()` | `held:` `.claude/skills/implementa/SKILL.md`, "Replace each with a near one too, narrower and wider". The class came back; the next rung, a test, is here |
| A2 | Accepted: finding 2 | the two texts of the doc compared | `held:` `.claude/skills/revisiona/checklist.md`, "A check that is moved or removed keeps what it proved before, or the change says what it gives up". The next rung, a test, is that of finding 1 |
| A3 | Accepted: finding 4 | "s mix" planted: random and listed green, one of those found red | `held:` `.claude/skills/revisiona/checklist.md`, "A fixture never gives the value that the fault would give". The next rung, a test, is here: a row and `each()` |
| A4 | Accepted: finding 5 | none at the start 1; 70 to 115 with `thirds()` | `held:` `.claude/skills/revisiona/checklist.md`, "A test that evaluates a configuration sees only the conditions its fixture meets". The next rung, a test, is here: the names of `seen()` |
| A5 | Accepted: finding 5 | eight parts taken out one by one, all green | as A4 |
| A6 | Accepted: finding 6 | three faults planted | |
| A7 | Accepted: finding 7 | planted | |
| A8 | Accepted: finding 8 | planted | |
| A9 | Accepted: finding 12 | `fewest()` and `opens()` read beside `digitsOf()` and `upper()` | |
| A10 | Accepted: finding 11 | read | |
| B1 | Accepted: finding 9, as minor: no run can meet it today | "m2" and "g CO2" read as whole results: red on a true sentence | `held:` `.claude/skills/implementa/SKILL.md`, "give each check one input of the size, place and kind it meets in real use". The next rung, a test, is here: three results in `found.jsonl` |
| B2 | Accepted: finding 9, as minor, for the same reason | "real-time" and "frame-rate": red on a true sentence | as B1 |
| B3 | Accepted: finding 3 | three faults planted: green on the random results, on those found and on the listed cases | `held:` `.claude/skills/implementa/SKILL.md`, "one that no test holds goes into the report". The next rung, a test, is here: three rows |
| B4 | Accepted: finding 12, for piece 8 | "in NixOS, the load" printed in small letters | |
| B5 | Accepted: finding 12, as a limit | refused with "write 2", and the test green | |
| B6 | Accepted: finding 10 | planted in points, and in points and the unit | |
| B7 | Accepted: finding 12 | `numbers()` read; a lower bound by `fewest()` gave me false reds on pairs, for this reason | |
| B8 | Accepted: finding 12 | the space planted in `amount()` and `counted()`: over 1,200 results red | |
| B9 | Accepted: finding 12 | "min" and "GB/s": red on a true sentence | |

### Rebuttal

None: nothing was rejected.

### Proposals

No new line for a skill: each class has its line already.

## Sources

Read on 2026-12-25 and 2026-12-26:

- The diff `c236309c..aa93e6d9`, whole; `internal/result/` and `results/`; `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md`, at both commits; the report of the author with its `source/faults.py` and `source/faults.txt`; the review of the sentence.
- `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/critique.md`, `.ai-docs/skills/learning.md`, `.claude/skills/revisiona/checklist.md`, `.claude/skills/implementa/SKILL.md`.
- Tools: Go 1.27.5, golangci-lint of `tools/checks`, `task` and Python 3, from the machine. No option of a dependency joins.

Not verified:

- The 997 faults of the author's script on `fix.diff`. It changes what the generator writes, so who applies it runs `source/faults.py` of that report again: none of the 527 seen now may be lost.
- That the 14 faults left green change nothing: the word of the author.
- The 2,000 rounds of the author: mine are 220.
