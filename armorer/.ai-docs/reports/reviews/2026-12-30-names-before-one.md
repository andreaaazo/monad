<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the names changed before 1.0.0, 2026-12-30

- Skill: /revisiona
- Commits: `f6a2d952`, `fc10f7ba` and `beb27c3a`, on `d772c9ad`. During the run they entered `main` as `9865412c`, `6c34ee54` and `fa6a133b`, each with the same patch. Before the verdict `main` was read at `bd67ed8f`: it adds commits of monados and of the repository, and the design of an old name and of what a version promises, which ends nothing here.
- Reviews: what answers findings 7, 11, 12, 13 and 14 of `.ai-docs/reports/reviews/2026-12-30-published-names.md`, and ADR 0161. The names that the user signed, `edge.gap` among them, are out.
- The fixes of the findings below ship in the same commit as this report, by order of the session `manager-sessioni-claude`, on the user's delegation.

## Verdict

- **Ready with fixes, and the fixes are made here.** Findings 7, 11 and 12 are answered whole. 13 had moved its clash to another name, and 14 had left three texts behind.
- One finding is important, seven are minor. None is blocking, and none is left to decide.
- Level: full, because a published name is a one-way door from 1.0.0. It is the second review of this work.

## Findings

1. **`.claim` meant two things in the code to copy.** (`docs/web.md:344`, `docs/slide.html:48`, `docs/cover.html:48`, `docs/sheet.html:59`, at `beb27c3a`)
   - In the web page it was the box around one number, with `container-type: size`. In the slide, the cover and the sheet it is the whole row of the claim, with `position: absolute; display: flex`. It was the only class that the web page shared with any of the three: the class selectors of the four pages were compared.
   - What breaks: who joins two of these pages takes the box out of the grid of `.result`, and gives the row of the canvas no height. No error says so. The changelog said "as in the slide, the cover and the sheet to copy", which was false.
   - The fault is in the first review, which recommended `.claim` "as those call that box". Theirs is not that box.
   - Fix: `.claim-box`, which none of the four pages had. Asked of the session `manager-sessioni-claude` with two other ways, `.value` again or a new name for the row of the three canvases; decided by it on the user's delegation, 2026-12-30. `TestThePagesToCopyShareNoClassOfTheirOwn` fails on any class that the web page and one of the three both rule. It was asked to spare two equal rules: it does not, since there is none today, and to compare the rules would cost more than the check.
   - Important. The two rules are verified; the broken page is inferred, and was never drawn. Critics A and B (who called it minor). The author of this review missed it.

2. **What is read started "on the seam" in one text and "after" it in another.** (`tokens/space.tokens.json:87`, `tokens/medium/sheet.tokens.json:232`)
   - `docs/space.md` now says that the seam is a gap, the half line between a claim and its proof. By the description of `page.measure` a text would start where the claims end.
   - Fix: "starts after the seam" in both, and in two notes of `.ai-docs/topics/design/space.md`. `TestWhatIsReadStartsAfterTheSeam` holds the page and the token.
   - Minor, verified. Critics A and B.

3. **`window.seam` still counted "three or four lines".** (`tokens/space.tokens.json:196`)
   - `type.claim.4` is now for "four lines or more", so a proof of five lines had no rule there. Fix: "three lines or more", in the description alone. `TestTheLastClaimHasNoMostLinesWhereverItIsSaid` holds it.
   - Minor, verified. Critics A and B.

4. **The changelog wrote `white-before-9` with no `--`.** (`CHANGELOG.md:190`)
   - Who searches it for `--white-before-9`, as it stands in their page, finds nothing. The two signs were left out because `TestChangelogNamesWhatIsThere` took each `--name` for one of the style sheet.
   - Fix: the whole names. The test now takes a property of the sheet, of the slide or of the cover, and an old name only where its line says "is now" and none of them holds it.
   - Minor, reproduced. The author, before the replies, and both critics.

5. **"Tools that colour code use the old name" is as true of the new one.** (`CHANGELOG.md:187`, `.ai-docs/code/docs/web.md`)
   - Shiki gives `highlighted` to a line, and Sphinx to the words that were looked for. There the rule fits, while `.highlight` of Pygments is a whole block. The name stays, and the two texts say the difference.
   - Minor, verified on the sources. Critic B.

6. **No test held how wide the seam is said to be.** (`docs/space.md:94`)
   - With "the quarter line" in place of "the half line" every test without a browser stayed green: the test of the counts knows five of them, and skips another in silence. Fix: `TestThePageOfSpaceSaysWhatTheSeamIs` asks for "the half line between a claim and its proof".
   - Minor, reproduced. Critic B.

7. **`TestTheWebPageSaysWhichBoxIsAsTallAsItsRow` took any declaration of the box.** (`tokens/example_test.go`)
   - With "by `text-align: end`" in the page it stayed green. Fix: it asks for `container-type: size`, a literal.
   - Minor, reproduced. Critic B.

8. **The check of a refusal gave the wrong reason.** (`results/agree_test.go`)
   - With the direction quoted twice it said "nobody wrote" of two words that the result holds. What was wrong is that the ways were missing. Fix: a message of its own, "the refusal quotes …, and not …".
   - Minor, reproduced. Critic B.

### The four things that the request names

- **An old name where a product reads:** none. `git grep` finds the old names in the changelog, and in the cases and the lists of the tests that refuse them. Critic A looked too.
- **M3,** a wrong white before the claim of the cover: tried now, no longer only read. With 9 px for 7 in `docs/cover.html`, `TestACanvasIsDrawnAsItsPicture/cover` fails: 3,921 pixels. With 7 px for 9 in `docs/slide.html`, `TestTheSlideIsDrawnAsItsPicture` fails: 10,689 pixels. The first value of the sheet falls too, by critic B. The pictures alone hold the three.
- **M1, M2 and M5 in their final form:** each was seen red again, on the fault it names, before and after findings 7 and 8 changed two of them.
- **The four PDFs whose bytes differed:**
  - Known: it is not the date of creation. The program took `/CreationDate` and `/ModDate` out of both files, and the PDFs of the same browser that are in this repository write them in the form that it looked for. The rest of the bytes had the same length, 87,552.
  - Probable: the number of each node of the page. Chrome tags the PDF when nobody says otherwise, and a cell of a table names its heading by the number of its node. That number comes from a counter of the process, so the second page printed has higher ones; Skia writes each on eight digits, so the length does not change. The page to copy has a table with headings, and the old one was always printed first.
  - Not proved on the bytes: the PDFs were not kept, and printing again was refused. That one process served both pages is inferred. The two pages and their style sheets are equal byte for byte once the names are mapped, so nothing points to the change.

### The report of the implementation

`.ai-docs/reports/reviews/2026-12-30-implementation-names-before-one.md` is closed. Three of its facts do not hold, by critic A, and were read again:

- "only the pictures show" the property that the `h1` takes: true of the cover. For the slide, `TestThePageOfASlideSaysWhichWhiteMovesItsClaim` shows it with no browser.
- "five files of tokens" for point 14: they are seven.
- Point 13 "Done": not whole, finding 1.

## Doors

- One name more changes, the class `.value`, now `.claim-box`. It is a two-way door until 1.0.0, since nothing is released, and a one-way door after it, as the names of the three commits. Way back: a revert.

## Since the last review

- `.ai-docs/reports/reviews/2026-12-30-published-names.md`, "not ready". Findings 7, 11, 12, 13 and 14 are now answered whole. Findings 1 and 2 have a design, `.ai-docs/reports/designs/2026-12-30-what-a-version-promises.md`, not built yet; 3 waits for one. Findings 4, 5, 6, 8, 9 and 10 are names that the user signed, and 15 stays as that report left it.

## Checks

- On the tree of this commit: `task lint` 0 issues, `task fmt:check` and `task generate:check` green, and every test that opens no browser green in the 15 packages that have one.
- In the pinned browser, the ten tests of the page to copy of `docs/web.md`: green with the new class.
- Each new or changed check was seen red on its fault, and green after.
- Left to CI on `main`: `task check` and the other tests in the browser. On the three commits CI was green in all its 29 jobs, as the session `manager-sessioni-claude` says.

## Independent critique

- Level: full, because the names are published, and a review has at least the level of the one it follows.
- Critic: `.claude/agents/critic.md`, twice, with an empty context: A with the first half of the checklist, B with the second. Neither was given a conclusion of the author.
- Count A: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 176,201 tokens, 3.5 minutes.
- Count B: 6 findings, 8 rows: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 216,501 tokens, 13.3 minutes.
- The author wrote its own findings before either reply arrived: finding 4 alone.
- The author is the session that made the three commits. The verdict rests on the findings of the critics, each with its evidence rerun.

### Brief

Word for word in `.ai-docs/reports/reviews/2026-12-30-names-before-one/critique.md`, "Brief A" and "Brief B".

### Reply

Word for word in the same file, "Reply A" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | the four rules read; `claim` is the one class in both sets, by a script over the four `<style>` | `held:` `.ai-docs/code/docs/web.md` said "one meaning in all the pages", and no test held it. The next rung, a test, is made here, as the manager session asked |
| A2 | Accepted: finding 2 | `git grep 'seam'` over the tokens and `docs/` | |
| A3 | Accepted: finding 3 | the one "three or four lines" left out of `.ai-docs` | |
| A4 | Accepted: finding 4 | with the two signs the old test fails, "which the sheet does not hold" | |
| B1 | Accepted: finding 1, at the gravity of A1 | as A1 | |
| B2 | Accepted: finding 5 | the class read in Shiki, Sphinx and VitePress at the versions below | |
| B3 | Accepted: finding 6 | "quarter" in the page: red now | |
| B4 | Accepted: finding 7 | "by `text-align: end`": red now | |
| B5 | Accepted: finding 8 | the direction quoted twice: the message now names each missing word | |
| B6a | Accepted: finding 3 | as A3 | |
| B6b | Accepted: finding 2 | as A2 | |
| B6c | Accepted: finding 4 | as A4 | |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-30:

- Chromium 159.0.8154.112, the version that `mise.toml` pins: `headless/lib/renderer/headless_print_render_frame_helper_delegate.cc` (`ShouldGenerateTaggedPDF`), `components/printing/renderer/print_render_frame_helper.cc` (`generate_tagged_pdf`), `printing/common/metafile_utils.cc` (`GetDOMNodeId`, `fCreation`), `third_party/blink/renderer/core/dom/dom_node_ids.cc` (`NextId`), `DEPS` (`skia_revision`).
- Skia `9512aca3e71f1f5b9d8148e3936b43e7213d3c91`: `src/pdf/SkPDFTag.cpp` (`node%08d`), `src/pdf/SkPDFDocument.cpp` (`fPDFA`).
- chromedp v0.24.8, `pdf.go`; cdproto v0.161.4, `page/page.go` (`GenerateTaggedPDF`).
- The eight PDFs under `.ai-docs/reports/`, all by Skia m159.
- Sphinx v8.2.3, `sphinx/themes/basic/static/sphinx_highlight.js`; Shiki v3.13.0, `packages/transformers/src/transformers/notation-highlight.ts`; VitePress v1.6.4, `vp-doc.css`: `highlighted`.
- By critic A alone: Pygments 2.19.1, `html.py`, and the README of fontaine on its default branch.

Not verified:

- the page that joins two of the pages to copy: never drawn;
- the cause of the PDFs on their own bytes;
- `next/font`: no source of it was read in this run;
- the newest releases of Sphinx, Shiki and VitePress.
