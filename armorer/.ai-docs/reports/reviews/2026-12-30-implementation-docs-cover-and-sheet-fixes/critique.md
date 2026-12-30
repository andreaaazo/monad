<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Independent critique of docs-cover-and-sheet-fixes, 2026-12-30

`<repo>` is the worktree of the work, `<home>` the folder of who ran it. The words are those written and received, but for the paths. One critic, in two passes: A on the whole change, and B on the form of the reader that the first finding asked for.

## Independent critique

- Level: normal, because each door is two-way until 1.0.0, and nothing reaches a deployment.
- Critic: `.claude/agents/critic.md`
- Count: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 187,236 tokens, 8 minutes.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide.
- Count B: 4 findings: 4 accepted, 0 rejected, 0 to decide.

### Brief A

You are the independent critic of this project. Work in <repo>/armorer, a git worktree. Read first, whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `.ai-docs/critique.md`, "Design characteristics" of `README.md`.

The work: the changes not yet committed of this worktree. See them with `git diff` and `git status --short`; the new folder is `.ai-docs/reports/reviews/2026-12-30-implementation-docs-cover-and-sheet-fixes/`, which holds renders, the script that seeded faults with what saw each, and two patches of the scripts that filled the pages with real results. The report itself is not written yet.

What was agreed: the findings 1, 2, 3, 4, 6 and 7 of `.ai-docs/reports/crits/2026-12-30-docs-cover-and-sheet.md`, and nothing else. Two answers of the manager session, on the user's delegation, given while this was made:
- on finding 2: the number of runs stands one row over the words at zero, on the side where both have room, first the right and then the left, on all 23 covers whose label has no room for it; the words that the user decided (ADR 0114) stay whole; proposal D of the crit is noted as no longer needed, and the user closes it;
- on finding 1: with two studies, the line of the first result is also the link to the page of its study.
`docs/web.md` was not to be touched: other sessions work on it. Proposals A and C of the crit wait for the user.

The bar: `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, and the ADRs in force of the paths touched, by `.ai-docs/decisions/README.md` (0040, 0066, 0110, 0114, 0115 and 0141 among them).

The question: find what is wrong. Each finding with evidence anyone can rerun. Read first the doc of each path, `.ai-docs/code/docs.md` and `.ai-docs/topics/design/composition.md`: write what they say the change does, then find where the code, the pages and the tests do otherwise. Then: does the change do what was agreed, no less and no more? Follow `docs/cover.md` and `docs/sheet.md` as their reader does, with a result that is not the one shown, and say where the words alone lead to a wrong copy. Look at the renders too.

How: by reading, and by trying in a scratch copy under $TMPDIR or `mktemp -d`, never in the working tree. The tests of the pages: `go test ./docs -count=1` with the Go and the browser of `mise.toml` in PATH, `<home>/.local/share/mise/installs/go/1.27.5/bin` and `<home>/.local/share/mise/installs/http-chrome-headless-shell/159.0.8154.112`; they take a few seconds. Keep each command under about a minute, and run independent ones in parallel. No longer test, no `WebFetch`, no push, nothing written in the working tree. Never open the Figma file, and never write its key.

Reply in English, at most 900 words: what the docs say in short; then each finding with a number, its gravity by the "Scale of gravity" (blocking, important, minor), how sure it is (verified, reproduced, inferred), its place, its evidence, and a fix. Then what you checked and found right, in a few lines.

### Reply A

- Given: the uncommitted diff, the crit, the two answers of the manager session, the renders, the scripts and the bar. Not given: the implementation report, which is not written. I took no verdict of the author from the brief.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used. All trials ran in a scratch copy, and the working tree is unchanged.

**What the docs say, in short.**
- `docs.md` and `composition.md`: each result of a sheet names its study and its day, said once when they are shared.
- A sheet prints its node alone. Links are of a commit. No paragraph ends with a word alone.
- 23 covers say their number of runs one row over the zero: 18 at the right, 5 at the left.
- Of 6 values too near the words at zero, 4 change side and 2 cannot.

**Verdict: ready with fixes.** Nothing blocks. Two important findings, five minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The reader refuses the cover that `cover.md` now asks for, and no doc says so.** `contract.md` says one reading gives "every word" of a piece and "nobody types one" (ADR 0114). "10 runs" over the zero is in no form of `Pieces`. Whoever checks all the words of such a cover gets a refusal. The new test only looks for "10 runs" inside another form's label, and never gives the finished cover to `Check`. | important | In scratch: the last cover form of `lookup` passes `Check`. With `Zero` = `"10 runs", "0, lowest first", "0"` it returns "a piece of other words … it adds "10", "runs"". `Check` compares whole forms, `internal/result/canvas.go:48-79`. The open points of `docs.md` are silent. | reproduced | a form of the reader with these words, or a doc that names the gap |
| 2 | **`docs/sheet.md` never says that a link is of a commit.** The crit's finding 4 asks it of `slide.md`, `sheet.md` and `cover.md`; only the other two have it. The new item for two studies says "in an `a` that opens its page", with nothing on the commit. A second study needs a commit of its own. A reader can link it to `main`, or change the file name and keep `0603ee21`, the network's commit. | important | `grep -n commit docs/sheet.md` gives nothing; `cover.md:51` and `slide.md:115` have it. The general pointer to the slide's list is the only path to the rule. | verified | a line of `sheet.md` that says it |
| 3 | **The 41 px rule gives another drawing than the renders when it is read by its words.** The script counts the gap only where the value and the words at zero overlap sideways (`over()` returns 1000 otherwise). `cover.md` says only "less than 41 px from there down to the words at zero". | minor | The 126 filled again with the author's script. On 6 whole covers the value stands beside a "0", with a gap of −12 to −46 px. On 3 of them the other side is allowed, so the words say to flip it and the script does not: "67%" (CPU to read 1 GiB, no AES), "2.00" (One NVMe, CPU to write 1 GiB), "57%" (programs written, NVMe and HDD). | reproduced | a sentence that limits the rule to a value over those words |
| 4 | **The linked page does not have the sheet's second pair of numbers as written.** `slide.md` asks for a commit "where the page has your numbers", and `docs.md` says `git show` confirms it. The page rounds. | minor | `git show 0603ee21:monados/docs/benchmarks/network.md`: "22 ms \| 23 ms", where the sheet says 22.27 and 22.55. The upload, 151 and 298, is there. | verified | 22.27 and 22.55 on that page |
| 5 | **The colour renders have lost the violet.** They were reduced to 64 colours or so, and the node, the only accent, is grey. They cannot prove that the accent survived (principle 19). | minor | Pixel (364,199): `docs/sheet.png` is `177,132,255`; `sheet-before-after.png` and `sheets-two-studies.png` are `187,185,190`; `sheet-paper-off-on.png` is `174,176,188`. In `covers-values-before-after.png` the node is `166,170,188`. | verified | the same pixels in violet |
| 6 | **The two-study render has a false title.** Both sheets say "The network of monados, measured against NixOS" over boot and disk results. It comes from the script, not from the page, but it is the proof of finding 1 of the crit, whose fault was a false line over a result. | minor | `sheets-two-studies.png` | verified | a caption in the report, or a new render |
| 7 | **`docs.md:288` is out of line.** It still lists "what leaves the foot first" as a rule of the sheet that no test holds. The new point 5 removed that rule: nothing leaves, and the last result takes height. | minor | `docs.md:288` against `sheet.md`, point 5 | verified | a rule of the sheet on what leaves |

**Fixes**
1. Either add the form to the reader, with its test, or write an open point in `docs.md` and a line in `contract.md`: on 23 covers the number stands in the drawing, and `Check` does not know it. The first changes the contract, so it goes beyond what was agreed. The second is enough now.
2. In "With two studies, or two days", end with: "in an `a` that opens its page, [of a commit](slide.md#put-your-result-in) that has its numbers".
3. Write "Where it stands over the words at zero with less than 41 px between them, take the other side, if it is allowed."
4. Write "has your numbers, rounded or whole", and correct the sentence of `docs.md`.
5. Save the renders again without reducing the colours.
6. Draw it again with a true title, or say it in the report.
7. Delete the phrase.

**Runner-up.** For finding 2 of the crit, "0, 3 runs" (proposal D) would keep the whole drawing to one row, and would leave the row over the zero free. It loses because it removes words the user decided, and the left side made it unnecessary.

**Right as it is**
- `go test ./docs -count=1` passes in 2.5 s; `cmp AGENTS.md CLAUDE.md` and `git diff --check` are clean. I did not run `task check`.
- The counts hold when filled again: 91 of 126 covers whole; 23 with the number over the zero, 18 right and 5 left; 4 values moved; 2 that cannot, with 36 and 29 px.
- At 600 and at 320 px, "3 runs" is readable and touches nothing on the 23.
- `0603ee21` is on `origin/main`, and is the last commit that wrote the network page.
- "Boot benchmark, 14 December 2026" matches the title of its page and the date of its data.
- With backgrounds off the author's PDF render has white paper and a whole drawing, node included. That follows ADR 0040.
- No test sees the cover's own `print-color-adjust` go any more. `docs.md` says so, and why.
- Scope: `docs/web.md`, the tokens and the words of proposal A are untouched, and proposal D is left for the user to close. Apart from the line missing in finding 2, the six agreed findings are done and nothing else was added.

### Brief B

A second pass, on one part alone: the form that the reader now gives for your finding 1. The manager session chose, on the user's delegation, to add it to the reader ("the smallest that holds the 23 covers, with a test and contract.md, in a commit of its own before the one of the pages; the finished cover passes Check on all 23").

What to read: `git diff -- internal results .ai-docs/code/internal/result.md .ai-docs/topics/design/data/contract.md`, and in `docs/cover_test.go` the function `TestTheRunsOverTheZeroOfACoverAreInTheWordsOfTheReader`. Your other six findings are being fixed apart: leave them, and the folder of the report, which changes while you read.

The bar is the same: `.ai-docs/principles.md`, the checklist, ADRs 0110 and 0114. Read first what the two docs say the change does, then find where the code or a test does otherwise. Among what to try, in a scratch copy: a form that should be refused and is taken, or the other way round; two things with other numbers of runs; a level that is none; a result with no condition; a consumer of `Pieces` or of `Piece` that the new field or the new forms break or that reads them wrong; a value of the new code that you can change with `go test ./internal/result` and `go test ./results` both green (the second takes about 25 s and needs `docs/` and `../monados` in the copy); whether the change is the smallest one, and whether the golden rows of `canvases.jsonl` say what the contract says and not only what the code gives.

Same rules: nothing written in the working tree, each command under a minute, no push, no WebFetch. Reply in English, at most 500 words: each finding with number, gravity, how sure, place, evidence and fix; then what you found right.

### Reply B

- Given: the reader's diff, its two docs and the cover test, plus the choice of the manager session. I did not judge the other six findings or the report folder.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used. Trials ran in a scratch copy, now deleted; I wrote nothing in the working tree.

**What the docs say.** `result.md`: `Runs` is the number of runs that a cover says over its zero, and that form comes before the same one without it. `contract.md`: where the rows have no room for the number, the cover says it over the zero, "so that no hand types it".

**My finding 1 is closed.** "10 runs" over the zero now passes `Check`. Verdict: ready with fixes, one important and three minor.

| # | Finding | Gravity | Sure | Evidence |
| --- | --- | --- | --- | --- |
| 1 | **A cover that says its runs nowhere still passes `Check`, and the docs do not say when that is right.** This is the fault of finding 2 of the crit. `contract.md` and `cover.md` ("That number then stands…") give no exception, while the code keeps the bare form last. ADR 0110 allows it ("may give way"), so the form can stay, but who forgets the number gets no refusal. `cover.md` does not say what to do where neither side has room. | important | reproduced | `measured(lookup)`, last form of 28, `Runs` empty: `Check` returns nil. `spoken.go`, `measured()`, `{label: last}` |
| 2 | **`words.md` is out of line.** It still says that what gives way is "how many runs there are, which the page it leads to says". The number now goes over the zero first. | minor | verified | `.ai-docs/code/internal/result/words.md:143-145`, not in the diff; the comment of `covers()` has the new order |
| 3 | **`Runs` on an image or a page is seen by no test.** The golden test writes the claim, proof, label and zero of these two media, never `Runs`. Both would say a number that the contract gives to a cover alone. | minor | reproduced | `Runs: "3 runs"` added to the piece of `image()`, then to the second one of `pages()`: `./internal/result` and `./results` green both times. `says_test.go`, `sayPieces` |
| 4 | **Two comments are broken in the middle of a sentence,** with "how" and "none" alone on a line. | minor | verified | `canvas.go:39`, `results/slide_test.go:174` |

**Fixes**
1. In `contract.md` and `result.md`: "Where the drawing has no room for it either, the cover says it nowhere, and `Check` takes that too: it cannot see the room." In `cover.md`, point 5: "With room on neither side, it leaves the cover." To refuse the bare form instead would go against ADR 0110, so it is for the user.
2. "…then how many runs there are, which go over the zero, and then to the page it leads to; the conditions never do."
3. In `sayPieces`, add `form["runs"]` where `piece.Runs` is not empty. No golden row changes.
4. Wrap the two comments again.

**Right as it is**
- **Mutations:** nine other changes to the new code each turn `./internal/result` red: the two last forms swapped, either one removed, runs with an empty label, runs for things of different counts, runs said twice, `equals` or `words` without `Runs`, and `Runs` after the zero in `words`.
- **Different numbers of runs:** no form has `Runs`, and with no condition the cover is still refused by name.
- **No condition:** no form has `Runs`, since the label always keeps the number there. That is right: an empty label would say nothing.
- **A level that is none, or a run on the zero:** the zero is "0" alone. The golden row of 86,776 has "3 runs | 0", as the contract and ADR 0114 ask.
- **Golden rows:** 11 changed, only by added forms. Each has the number of its own data, and each stands beside a label that leaves it out. `results/` checks the same by hand-written rules, not by the code's output.
- **Consumers:** outside tests, nothing but `Check` reads `Pieces` or `Piece`. Slides and sheets have no `Runs`.
- **Size:** one field and one form more. A row inside `Zero` would be smaller, but `Zero` lists alternatives, so it would say something false. The small struct `counted` is needed to carry the two together.
- **Tests:** `./internal/result`, `./docs` and `./results` pass. I did not count the 91 covers again through `Check`; I read that claim only.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, and asked: the reader gives the form now, in a commit of its own (answer of `manager-sessioni-claude`, on the user's delegation: "Nobody types one is a rule of the user") | `Check` gave back `it adds "10", "runs"`. Now `Piece` has `Runs`. The words of the 91 covers that can be drawn were read back from the page, and `Check` takes each, the 23 with `Runs` too | bar: `.claude/skills/implementa/SKILL.md`, "Write and prove": "What a page tells its reader to make is given, whole, to the check of the project that judges it, when there is one." Proposed to the user, "To decide" of the report |
| A2 | Accepted | `grep -n commit docs/sheet.md` was empty. The part on two studies says now that each study has a commit of its own, with the link to where the rule is | held: `.claude/skills/implementa/SKILL.md`, "A rule written in two places is whole in both" |
| A3 | Accepted | `over()` of the script gives 1000 where the two do not meet. The page says now "where it stands over the words at zero with less than 41 px between them" | |
| A4 | Accepted | `git show`: 22 and 23 ms. `docs/slide.md` says "whole or rounded", and `.ai-docs/code/docs.md` which are which | |
| A5 | Accepted | no violet pixel in the six pictures. Saved again with all their colours: 84 to 1,704 of them | |
| A6 | Accepted | drawn again under "Two studies of monados, measured", which is true of both | |
| A7 | Accepted | the phrase is gone from `.ai-docs/code/docs.md` | |
| B1 | Accepted. The form with no number stays, by ADR 0110 | `docs/cover.md` says "With room on neither, it leaves the cover". `contract.md` and `result.md` say that the check cannot see the room | held: `.claude/skills/implementa/SKILL.md`, "A rule written in two places is whole in both" |
| B2 | Accepted | `words.md` has the new order | |
| B3 | Accepted | `Runs` put on a page and on an image: green before, `TestReadingSaysWhatIsListed` red now | |
| B4 | Accepted | the formatter had cut the two lines; written again | |

### Rebuttal

None: no finding was rejected.
