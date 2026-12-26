<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of the type faces, 2026-12-25

The brief and the reply, word for word but for the level of the headings. The report is
`.ai-docs/reports/reviews/2026-12-25-implementation-type-faces.md`.

## Brief

You run a mutation trial on a change of the project Armorer, a design system in Go. You did not write it. Your job is to find what its tests do not see.

Read first, in the worktree <repo>/.claude/worktrees/type-style-sheet/armorer (read only, never write there): `CLAUDE.md`, then the change itself: `git diff 48b6b642 6e103c4c -- . ':!.ai-docs/reports'`, then whole: `fonts/fonts.css`, `fonts/faces_test.go`, `tokens/faces_test.go`, the section "Fonts in a web page" of `README.md` and the item "A program that finds a font" above it, `.ai-docs/code/fonts.md`, and the entry "The faces of a page" of `.ai-docs/code/tokens/unheld.md`, which lists what is already known to be held by no test. Do not open `.ai-docs/reports/`: the author's own faults are there, and yours must not start from them.

What to do:
1. Make your own scratch copy in <scratch>/trial-n: `git clone --quiet <repo>/.claude/worktrees/type-style-sheet <scratch>/trial-n/copy`, and check it stands at commit 6e103c4c. Some tests need a git repository and the whole monorepo beside `armorer/`: the clone has both. Set `MISE_TRUSTED_CONFIG_PATHS=<scratch>/trial-n` so that the pinned tools run there.
2. Run the tests once with no fault, to see them green. From `copy/armorer`: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 mise exec -- go test -count=1 -timeout 100s ./fonts ./tokens`. Use this same cap for EVERY test run, and never more than one at a time: runs with no cap have closed the user's terminal before.
3. Make six small faults, one at a time, each in the copy, each undone before the next: a value changed, a condition inverted or made narrower or wider, an element left out, a sentence of README.md that a reader would follow turned wrong. Choose the ones you judge most likely to pass unseen AND to do harm to someone who copies the sheet or the README. Aim at the code of the change (the sheet, the JavaScript block of README.md, the helpers and conditions of the two test files), not only at words. Do not spend a fault on something that unheld.md already names, unless you show that its description there is wrong.
4. For each: run the tests, and note which test failed, or "survived". Check with `git diff` that the fault is really in the file while the tests run.

Rules: no WebFetch, no network, no long test, nothing written outside your scratch folder, no commit, no push. Stop only programs you started.

Return, in English, for each fault M1 to M6: the file, the exact change (before and after), why it matters to a reader, the result (the names of the tests that failed, or "survived"), and for a survivor the smallest test or the change that would catch it. Then anything else you saw that is wrong in the change, each with evidence anyone can rerun. No verdict on the whole.

## Reply

#### Mutation trial on 48b6b642..6e103c4c: M1 to M6 all survived

**Setup**
- The copy is `<scratch>/trial-n/copy`, at 6e103c4c, clean again at the end. With no fault, `./fonts` and `./tokens` are green, and `-v` shows the browser tests really run.
- Every run used your cap, one at a time. `git diff` was printed before and after each run, and the fault was in the file both times.
- To rerun, from `<scratch>/trial-n`: `python3 -I fault.py M1 && ./run.sh`, then `git -C copy checkout -- .`. The names are M1, M2, M3c (reported here as M3), M4, M5, M6, and M3, M3b, P7, P8, M5b for the extra runs.
- `guards.py` adds the tests I propose below. They are green with no fault, and each is red on its own fault.
- The harm of M1 to M4 was measured in the pinned browser with a probe of mine (`probe.sh`).

##### The six faults

**M1. `README.md`, JavaScript block: survived**
- Before: `await Promise.all(faces.map(…` and `found.some((face) => face.length === 0)`
- After: `await Promise.allSettled(faces.map(…` and `found.some((face) => face.value?.length === 0)`
- **Why it matters:** a font file that is missing or refused no longer stops the page. With `Barlow-Medium.woff2` or `InterVariable.woff2` deleted, the real block stops with `NetworkError`; the changed one goes on.
- **Why no test sees it:** `TestThePageCheckStopsWithoutAFace` only renames the family in the sheet (the empty-list case). No test runs the block on a page where the rule is there and its file does not arrive, which is the case README names for another origin or a content policy.
- **What catches it (tried, red):** at the end of that test:
  ```go
  openPage(t, opened, `url("`, `url("data:,`)
  if opened.Evaluate(readmeCheck(t), nil) == nil { t.Error("…goes on where no file arrives") }
  ```
  Use `data:,` and not a deleted file. `Evaluate` also returns the browser's "Failed to load resource" log, so a deleted file gives an error whatever the block does.

**M2. `README.md`, JavaScript block: survived**
- Before: `const found = await Promise.all(`
- After: `found = await Promise.all(`
- **Why it matters:** README says to put the block in a `<script type="module">`, which is strict. There every page stops with `ReferenceError: found is not defined`, even with all its faces.
- **Why no test sees it:** `readmeCheck` wraps the block in a sloppy `async () => {}`, so the test does not run it the way README says. By the same reasoning a top-level `return` would pass too, though it is a syntax error in a module (not run). `unheld.md` names the words `type="module"`, not this difference.
- **What catches it (tried, red in both browser tests):** `"(async () => { 'use strict';" + …` in `readmeCheck`. Running the block in a real module of `page.html` would also catch the `return`.

**M3. `fonts/fonts.css` and the same literal in `fonts/faces_test.go`: survived**
- Before: the two `Inter fallback` rules, `font-weight: 100 599` and `600 900`
- After: `100 499` and `500 900` (the border moved)
- **Why it matters:** `type.label` is Inter 500, so its substitute becomes Arial Bold. On one line at 100 px the ink goes from 31156 to 40710; Inter 500 itself has 33622. Labels look bold until the face arrives, and for good where it is refused.
- **Why no test sees it:** `TestEachStyleHasAFaceOfItsWeight` checks `FontFamily[0]` only. Nothing compares a substitute's weights with the styles. At 6e103c4c `unheld.md` names the `size-adjust`, heights and `local()` of a substitute, not its weights.
- **What catches it (tried, red):** for each Inter style, exactly one `Inter fallback` rule covers its weight, and its first `local()` ends in ` Bold` only from 600. This is `TestTheSubstituteOfInterIsBoldWhereInterIs` in `guards.py`.
- **Two earlier tries don't count:** moving only one number (`600`→`500`, or `599`→`900`) also survives, but the drawing did not change in the pinned browser. I did not try other browsers.

**M4. `fonts/fonts.css` and the same literal: survived**
- Before: the `Inter` rule ends at `src: …;`
- After: one more line, `unicode-range: U+0000-00FF;`, as sheets of subset fonts have
- **Why it matters:** `–`, `…` and `ł` come from the next font of the list in the middle of Inter text. At 16 px their widths go from 8, 14 and 4 to 9.6 each.
- **Why no test sees it:** the browser test draws only `&`, and `document.fonts.load` asks for a space. Both are inside the range. `unheld.md` does not name it.
- **What catches it (tried, red):** in `TestAPageDrawsWithEachFile`, want this true: `[...document.fonts].every((face) => face.unicodeRange === "U+0-10FFFF")`.

**M5. `tokens/faces_test.go`, `TestEachStyleHasAFaceOfItsWeight`: survived**
- Before: `style, isStyle := token.Value.(dtcg.Typography)`
- After: `token.Value.(*dtcg.Typography)`
- **Why it matters:** this is a fault of the test, not of what ships. If the reader's type changes, the test looks at no style and stays green. I then cut Inter to `100 499` in the sheet and its literal. Without M5 this test is red ("no Inter of weight 600"); with M5 everything is green, though `type.label` and `type.strong` have no face.
- **What catches it (tried, red):** loop over the existing `styledFaces(t)` instead of a second walk. The same fault there turns `TestThePageCheckAsksForEachFaceOfAStyle` red. The cost is the token path in the message, unless `styledFaces` carries it.

**M6. `README.md`, first sentence of "Fonts in a web page": survived**
- Before: `A page takes the four families with a link of its own, to [fonts/fonts.css]`
- After: `A page takes the four families with the link to armorer.css, from [fonts/fonts.css]`
- **Why it matters:** a reader who follows it never links the sheet, so there is no face and no substitute. `unheld.md` does not name this sentence.
- **What catches it:** a check of that opening sentence (tried, red). Stronger, not tried: README shows the `<link rel="stylesheet" href="…">` line, and `openPage` builds its page from it.

##### Two extra runs
- **P7, caught:** the target of that README link changed to `fonts/fonts.json`. `TestReadmeLinksToThePathsThatItShows` fails.
- **P8, survived:** "A face that never arrives gives **no** error" → "gives **an** error". `unheld.md` does not name it. It is the reason a reader runs the block at all.

##### Other things in the change itself (no fault added)

1. **README says to wait for the block before saving to PDF, but not how, and the browser's own command saves anyway.** I put the README block in a page, removed `Barlow-Medium.woff2`, and ran `chrome-headless-shell --print-to-pdf`. It exits 0 and writes the PDF, and `pdffonts` lists `LiberationSans` in place of `Barlow-Medium`. The only sign is a console line, `Uncaught NetworkError`. The pages are in `tmp/print/good` and `tmp/print/lost`. So "stops with an error" holds for the script, not for the save.

2. **"A face that never arrives gives no error" is too strong for a missing file.** The browser logs `Failed to load resource: net::ERR_FILE_NOT_FOUND` with the address, and the project's own `internal/browser` reports it as a fault. What is true is that no script is told. "A page that lost a face says nothing" in `fonts.md` has the same problem.

3. **The block's own message covers only one case.** `no fonts/fonts.css` appears when the family is not declared. For a file that is missing or refused, the reader gets `NetworkError: A network error occurred.`, with no face named.

4. **The content policy bullet is incomplete in two ways** (`probe.sh TestXX`):
   - A policy with no `font-src` also refuses the four faces when its `default-src` leaves them out. README speaks only of a "policy whose `font-src` leaves them out".
   - A policy that forbids inline scripts blocks the README block itself if it is pasted as shown ("Executing inline script violates…"). The check then never runs, and README does not say so.

5. **Minor: `README.md`, lines 86-87, says a program finds the font files in `fonts/fonts.json`.** That list has their paths at the origin (`docs/font-files/InterVariable.woff2`); here the file is `fonts/inter/InterVariable.woff2`. Only the descriptions in `fonts.schema.json` explain the step.

**Checked and true:** the claim in `fonts.md` that the `&` has a different width and right edge in all 24 files. I measured 24 files and got 24 different pairs.

##### The worktree changed during my trial, not by me
`internal/browser.md`, `tokens/tests.md` and `tokens/unheld.md` under `.ai-docs/code/` have uncommitted changes from 21:00:07. My trial is against the committed text. The new `unheld.md` adds "one of the two rules of `Inter fallback` left out", which is close to M3 but still does not name the weights of those rules.
