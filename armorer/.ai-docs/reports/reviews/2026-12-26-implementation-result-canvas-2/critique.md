<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the fixes of the words of a canvas

Word for word, but for the paths of a machine, which stand as `<the worktree>`, `<the scratch copy>` and `<the Go of the project>`.

## Brief

You are the critic of a small change, at the normal level: the fixes of a review that said "ready with fixes". Find what is wrong. Each finding with evidence anyone can rerun.

The work: what is not committed in the git worktree <the worktree> (project folder `armorer/` inside it; every path below starts from there), branch `feat/write-the-words-of-a-canvas`, over its last commit `8fdb53b0`. Read `git -C <the worktree> diff 8fdb53b0 -- armorer` and the new file `.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas-2/source/faults.py`. Judge the changed lines alone: what stands around them has been read twice already, and is out of scope unless a new line makes it false.

What was agreed: the findings 1 to 16 of `.ai-docs/reports/reviews/2026-12-26-result-canvas.md`, with the five choices of its "To decide" (1A 2A 3A 4A 5A). In short: no phrase of a result names a thing of it (1); a slide and a sheet say what a run is made of, a cover does not (2); a title that compares with a thing before its two words is refused, "Before cargo" is left to a person, and a comma that "or" or "and" follows closes nothing (3); a unit is no number of times (4); more forms of the words that deny (5); the refusals say how an honest text is written (6); a listed case where two levels that differ are written alike (7); a phrase has no full stop at its end and no two spaces (8); a cover says its unit "per …" once (9); then 10 to 16, smaller. Read those findings, then see whether each is really closed, and whether closing it broke something that was right.

Read first, in this order: `CLAUDE.md`; `.ai-docs/principles.md`; from `.claude/skills/revisiona/checklist.md` the "Scale of gravity" and the sections that a change of a contract and of its tests touches; then the docs of the paths, before the code: `.ai-docs/code/internal/result.md` with `result/words.md`, `.ai-docs/code/results.md` with `results/random.md`, `.ai-docs/topics/design/data/contract.md`, ADR 0152 in `.ai-docs/decisions/`, and what the contract tells its users: `README.md` ("A result as data") and `results/result.schema.json`.

Look above all for:
- A false piece that still comes out, made by a phrase, a title or a unit that the new rules let pass, and that no doc says is let pass. Try the edges of each new pattern: other forms of the words, other scripts and hyphens, a name in the plural or with an apostrophe, a name that is a common word, a name inside another, capitals, a unit in the middle of a phrase, a comma with "or" and "and", two commas.
- An honest result that is refused now and was taken before, and whose refusal gives no way out, or a way out that is refused in its turn. Follow each refusal's advice to the letter and give the result again.
- A rule that the schema and the reader do not share, where the docs or `README.md` say that they do; a rule written in two places and whole in one only; a sentence of `README.md`, of the schema, of a doc or of the ADR that the code does not keep.
- The sentence of the basis, "Each run is the median of 3 moves.": can it be false, said twice, missing on one form, or without its space or its full stop?
- The label of a cover with a unit that starts with per: said twice, lost, or in another order of forms than the doc says.
- A new test that passes for the wrong reason, or that no fault would turn red.

The limits, which are hard:
- Change nothing in the working tree and nothing in git. Work in a scratch copy: `mkdir -p <the scratch copy>`, then copy `armorer/` there without its hidden folders. Delete nothing in that tmp folder.
- Go is `<the Go of the project>`: call that binary. A small program that prints every text of the results it is given is `.ai-docs/reports/reviews/2026-12-26-result-canvas/source/try.go.txt`: put it at `cmd/try/main.go` of your copy; its cases come from `cases.py` beside it.
- Every run of Go starts with a ceiling: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 <command>`, for `go test` also `-timeout 60s`, one at a time. Never `task check`, `task verify`, golangci-lint nor the test suite of the whole repository, no virtual machine, no long test, no loop without an end. Every script ends in about a minute, or runs in parts.
- No `WebFetch`. Nothing of `../assets/`. Do not open Figma. Start no other agent.
- Aim to reply within about ten minutes.

For each finding: a number C1, C2, …; its `file:line`; what breaks, with the exact input and the exact words that the code or the tests give; what it should be; the fix; the gravity by the "Scale of gravity" (blocking, important, minor); how sure it is (verified, reproduced, inferred) and the command that shows it. If a part is right, say so in one line. No finding for its own sake. End with the count of the findings by gravity.

## Reply

- Given: the uncommitted diff over `8fdb53b0`, the review with its five decisions, and the docs you listed. I read the diff in full, but some listed docs only in part: the long rows of `*.jsonl` were cut, and of `CLAUDE.md`, `.ai-docs/code/results.md` and `results/random.md` I read the start or the changed lines. I did not run `faults.py`, `task check` or the linter.
- Tools: Read, Bash, WebSearch, SubagentHandback. Only Bash and SubagentHandback were used.

**How to rerun.** Everything is in `<the scratch copy>`:
- `try` is built from the working tree, and `trybase` from `8fdb53b0`.
- The inputs are `in.jsonl` to `in5.jsonl`. Run for example `./try < in3.jsonl` and `./trybase < in3.jsonl`.
- The things are make 38, 39, 41 s and cargo 25, 24, 26 s, unless said otherwise.
- `go test ./internal/result/ ./results/` was green in the copy, before my trial edit of `a/internal/result/words.go` for C1.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| C1 | **A thing called "unit" or "word" cannot have the phrases of a canvas: the reader takes its own placeholder for the name.** `nameIn` runs on the raw phrase, and the braces of `{unit}` and `{word}` are word edges. | important | `internal/result/words.go:335`; `in3.jsonl`, `in2.jsonl` | reproduced | a phrase of a thing named "word" that is taken |
| C2 | **A cover can lose its unit when the name of a thing holds it.** `leavesRate()` searches the whole proof, names included, and not only the phrase and the values. | important | `internal/result/spoken.go:218-222`; `in5.jsonl` | reproduced | a "per second" on the first cover of `in5.jsonl` |
| C3 | **An honest count, "builds that fail to end", is refused now, and the advice does not fit.** | important | `internal/result/words.go:331-332` and `reworded()` at `:641`; `in3.jsonl` | reproduced | a refusal that tells how to write it |
| C4 | **Things named "A" and "B" lose every phrase with the article "a".** | important | `internal/result/words.go:335`; `in3.jsonl`, "A/B with article" | reproduced | a line of `README.md` that names the article or a one-letter name |
| C5 | **`README.md` says a comma before "or" closes nothing, but a list that ends in the thing passes, and says the contrary of the data.** | minor | `README.md:513` and `:521`; `upTo`, `internal/result/words.go:58`; `in3.jsonl` | reproduced | a refusal of that title |
| C6 | **A true title is refused with a reason that is false of it.** | minor | `checkWithout()` in `internal/result/title.go`; `in3.jsonl` | reproduced | the old code refusing it too |
| C7 | **The unit rule is too wide for a product and too narrow for a hyphen.** | minor | `multiplies`, `internal/result/words.go:82`; the unit pattern of `results/result.schema.json`; `in.jsonl`, "U2" | reproduced | a line of `README.md` about products |

**C1, detail**
- Input: things "integration" and "unit", `difference` "{word} {unit} time to build an image".
- Now: `/words/difference has "{word} {unit} time to build an image": say what was measured without "unit", the name of a thing: the reading says the names`. At `8fdb53b0` it was taken: "36% less | time to build an image with unit than with integration: 25 s, not 39."
- With the unit `%`, `{unit}` is compulsory, so "unit" is a dead end. For a thing called "word" every phrase is one, since each must start with `{word}`. Unit tests against integration tests is a natural pair.
- The author must rename the thing, and nothing says so.
- Fix, tried: empty the two places before the search, `result.nameIn(strings.NewReplacer(wordPlace, "", unitPlace, "").Replace(phrase.words))`. The four cases tried are taken again (`./tryfix < in3.jsonl`). Add one row to `taken.jsonl` for each word.
- Related, not cured by it: with unit "per second" and things "first" and "second", `whole` must hold "per second" and is refused for holding "second". It needs another name for the thing, or the unit taken out before the search too.

**C2, detail**
- Input: unit "per second", things "100 reads per second" and "free", `percent` "{word} reads", `difference` and `whole` "{word} reads per second".
- Now the first cover is: `36% | fewer reads: / free: 25, 100 reads per second: 39 | Median of 3 builds, laptop`. Nothing says what 25 and 39 are.
- At `8fdb53b0` the label was "Per second, median of 3 builds, laptop". So the fix of finding 9 broke something that was right.
- `.ai-docs/code/internal/result/words.md:159` says "never where the phrase or a value beside it has said it". A name is neither.
- The general test cannot be relied on for it: `howMeasured()` uses `strings.Contains(claim, whole.Unit)` on the claim it is given. I did not check whether that text holds the names.
- Fix: look for the unit in the phrase and in the written values, not in the names. Add a listed canvas with such a name.

**C3, detail**
- Input: unit "builds", `percent` and `whole` "{word} builds that fail to end". "packets that fail to arrive" and "services that stop being up" do the same.
- Now: `has "fail to": say what was measured, with no word that denies or multiplies, and no amount. What was not there is said with without, as "without a network"`. At `8fdb53b0`: "67% fewer | builds that fail to end with cargo than with make: 3 builds, not 9."
- Closing the form was decided (5A). The refusal was to say how an honest text is written (finding 6), and here "without a network" is no help. The way out exists: "{word} failed builds" is taken (`in4.jsonl`).
- `reworded()` gives the same default to "almost" and "a third". For "twofold" it says `Write another word for one that only ends in fold, as "scaffold"`, which reads as advice to write scaffold.
- Fix: a case of `reworded()` for fail and stop, `Say it before the noun, as "failed builds"`, with the same example in `README.md`. Give the "without" advice only to the words of absence. Write "such as scaffold, which only ends in fold".

**C4, detail**
- Input: things "A" and "B", phrase "in the time to build a file".
- Now: `say what was measured without "A", the name of a thing`. At `8fdb53b0` it was taken, and "in the time to build an image" still is.
- The search ignores case, so the article counts as the name. The refusal does not say that the article is what it found. `README.md:466` speaks of "a common noun of the phrase, as "read"", which does not lead anyone to an article.
- The change met this itself: the row "four things" of `refused.jsonl` had its things renamed from a, b, c, d to aa, bb, cc, dd.
- Fix: for a name of one letter compare the case too, so that "A" is not "a". Or say in the refusal and in `README.md` that an article counts, with the way out "build one file".

**C5, detail**
- "Without a network, a cache, or cargo, the image is built [slower|faster]" is printed "Without a network, a cache, or cargo, the image is built faster", of the faster cargo. The first comma has already closed the clause.
- It is minor because `README.md:521` does let pass "one inside a list". But its example has the thing in the middle, and the sentence at `:513` makes a reader expect this one to be refused.
- Fix: add "or at the end of a list of three" to `README.md`, to ADR 0152 and to the open point. Or read on through a list that ends in ", or" or ", and".

**C6, detail**
- "Without a network, and with cargo, the image is built [slower|faster]" is true, and was printed at `8fdb53b0`. Now: `say it by its name of the thing that the difference is of: without one, it is said of the other`. The title already names cargo, which is that thing, and is not said without it.
- That "and" closes nothing was decided (2A), so only the words are wrong.
- "cargo builds the image [slower|faster] without a network" is taken. Fix: say it in the refusal, "or write what was not there after the two words, with no thing beside it".

**C7, detail**
- "GB × s", "GB x h" and "core × hours" are products, not numbers of times. They were taken before, and are refused with `write the size in its unit, as MiB, or as a share, in %`, which does not apply. "GB-seconds" is taken (`in4.jsonl`), and no text says so.
- "ten-times" and "x-times" pass as units: "3 ten-times more | memory with cargo than with make: 6 ten-times, not 3." The list for titles closes "-times" past a hyphen, and this one does not.
- Fix: refuse × and x only where no word stands before them, or name "GB-seconds" in the refusal. Add the hyphen form of times to the reader and to the schema.

**Runner-up.** For finding 1, the strongest option not chosen is to refuse a name only after "with", "without", "of", "that" or "by", where it takes the difference. It would have kept "a file" with a thing "A" and `{unit}` with a thing "unit". It loses on "time make takes" and on any preposition left out, so the full ban is defensible once C1 and C4 are mended.

**Right as it is, tried and not broken**
- Finding 1: the four false texts of the review, a possessive, quotes, other capitals and an unseen hyphen in the name are all refused. A plural ("makes") and a hyphen ("make-side") pass, as a whole-word rule implies.
- Finding 2: the basis is said once, with its space and its full stop, on each slide tried: equal runs, runs that differ in number, and a noun that ends in a full stop. The cover leaves it out.
- Finding 3: "Compared with", "As compared with" and "Vs." before cargo are refused. The advice, "cargo builds the image [slower|faster] compared with make", is taken. "Compared with a cache, cargo …" passes.
- "Compared against", "In comparison with" and "failing to" pass. They are outside the forms decided, and `README.md` says that the lists are closed and that other words may turn a title round.
- Finding 7: the listed row gives "49 s with both", for 48.9 and 49.41.
- Finding 8: two spaces and a full stop are refused in all four phrases, and the schema has both rules.
- Finding 9: apart from C2, the label had "per second" exactly where the proof left it out, in every form printed. The order was the fullest first.
- Findings 10, 13, 14 and 15: the lines are there, and say what was agreed.
- Finding 12: the refusal names the words gone and those added, and its tests are green.
- Findings 11 and 16: their rows are in `refused.jsonl`, and green. I did not plant their faults.

**Count:** 0 blocking, 4 important (C1 to C4), 3 minor (C5 to C7).
