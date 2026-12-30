<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the design of the page grid and its margin, 2026-12-30

A part of `.ai-docs/reports/reviews/2026-12-30-design-page-grid-and-margin.md`: the brief and the reply of
each critic, word for word, but for the paths of the machine, which are `<repo>` and `<scratch>`. The
reply C calls its findings V1 to V5, and the verdicts keep those names.

## Brief A

> Repo: <repo> (the project is its folder `armorer/`). Work from `armorer/`.
> Your scratch folder, yours alone: <scratch>/a. It holds `problem.md` and three whole copies of the repo: `today` (main), `grid` (the first increment of the work laid on it) and `both` (the two increments).
>
> The work is a design, before any code is in the project. Go in this order, and do not open the design before step 3:
>
> 1. Read `CLAUDE.md`, then `.ai-docs/principles.md`, whole.
> 2. Read `problem.md` in your scratch folder, then the code and docs of today that the problem touches: `docs/web.md` from "## Text" on, `tokens/space.tokens.json`, `tokens/medium/`, `tokens/context/`, `internal/css/`, `cmd/generate/`, and ADRs 0145 and 0159 in `.ai-docs/decisions/` (read them at `git show 3a04afa0:armorer/.ai-docs/decisions/<file>`, the text before this work). Write, in five lines at the most, what you would do and what would make it fail. Put these lines first in your reply, as "Before the design".
> 3. Only then read the design, `.ai-docs/reports/designs/2026-12-30-page-grid-and-margin.md`, its folder beside it (two patches, two scripts, renders), and ADR 0160.
>
> The bar: `.ai-docs/principles.md`; "Design characteristics" of `README.md`; the ADRs in force of the area `design`, by `.ai-docs/decisions/README.md`; and, of `.claude/skills/revisiona/checklist.md`, the sections "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system" and "Scale of gravity". Another critic has the other sections.
>
> The question: find what is wrong, each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more? Is each option checked at its source and the runner-up argued, is an option missing, does each goal have its measure, is the plan complete, cut in increments that ship apart, and in order? Does it contradict a decision in force that it does not name? Then the patches: what will they write that is wrong?
>
> The requester asks you to look in particular at two points, with no opinion given: the margin of 18 px between 390 and 895 px of window; and, at a window of 1024 px, the 512 px that a title or a wide table gets where today it has 654. Say of each whether it holds, whom it hurts, and what you would do instead, tried if you can.
>
> Rules: read only in the repo; trials only in your scratch folder. No WebFetch: a source is read at its origin with curl, as `.ai-docs/sources.md` says. No trial over two minutes, one trial at a time, and always under a cap: `source <scratch>/env.sh` gives `cap <command>` (memory and time), `CHROME` (the pinned browser) and the variables that mise needs; Go through `mise exec -- go test -count=1 -timeout 100s ...` in the `armorer/` of a copy. Never open `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives` nor anything under it, never `../assets/`, never Figma. Do not start subagents. In your reply write `<repo>` and `<scratch>` in place of the paths of this machine.

## Brief B

> Repo: <repo> (the project is its folder `armorer/`). Work from `armorer/`.
> Your scratch folder, yours alone: <scratch>/b. It holds `problem.md` and three whole copies of the repo: `today` (main), `grid` (the first increment of the work laid on it) and `both` (the two increments).
>
> The work is a design, before any code is in the project. Go in this order, and do not open the design before step 3:
>
> 1. Read `CLAUDE.md`, then `.ai-docs/principles.md`, whole.
> 2. Read `problem.md` in your scratch folder, then the code, the tests and the docs of today that the problem touches: `docs/web.md` from "## Text" on, `tokens/space.tokens.json`, `tokens/medium/`, `internal/css/`, `tokens/space_test.go`, `tokens/claim_test.go`, `tokens/example_test.go`, `.ai-docs/code/tokens/unheld.md`, and ADRs 0145 and 0159 in `.ai-docs/decisions/` (read them at `git show 3a04afa0:armorer/.ai-docs/decisions/<file>`, the text before this work). Write, in five lines at the most, what you would do and which tests would hold it. Put these lines first in your reply, as "Before the design".
> 3. Only then read the design, `.ai-docs/reports/designs/2026-12-30-page-grid-and-margin.md`, its folder beside it (two patches, two scripts, renders), and ADR 0160.
>
> The bar: `.ai-docs/principles.md`; "Design characteristics" of `README.md`; the ADRs in force of the area `design`, by `.ai-docs/decisions/README.md`; and, of `.claude/skills/revisiona/checklist.md`, the sections "Services", "Security", "Dependencies and cost", "Tests", "What is seen" and "Scale of gravity". Another critic has the other sections.
>
> The question: find what is wrong, each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more? Is each claim it makes of what a test or a script sees true? Which value, condition or sentence of the two patches can change with every test green? Are the numbers of its tables and of its renders right, measured again by you? Is what is seen shown in enough forms (contexts, themes, text enlarged, a scroll bar, long content)?
>
> The requester asks you to look in particular at two points, with no opinion given: the margin of 18 px between 390 and 895 px of window; and, at a window of 1024 px, the 512 px that a title or a wide table gets where today it has 654. Say of each whether it holds, whom it hurts, and what you would do instead, tried if you can. And one question more: the design says that no test holds the words of `window.seam` nor the sentence of `docs/web.md` on `flex: 1`. Does a simple test exist for either, by the rules of `.ai-docs/code/tokens/unheld.md`? If so, write it and see it fail and pass in your scratch copy.
>
> Rules: read only in the repo; trials only in your scratch folder. No WebFetch: a source is read at its origin with curl, as `.ai-docs/sources.md` says. No trial over two minutes, one trial at a time, and always under a cap: `source <scratch>/env.sh` gives `cap <command>` (memory and time), `CHROME` (the pinned browser) and the variables that mise needs; Go through `mise exec -- go test -count=1 -timeout 100s ...` in the `armorer/` of a copy. Never open `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives` nor anything under it, never `../assets/`, never Figma. Do not start subagents. In your reply write `<repo>` and `<scratch>` in place of the paths of this machine.

## Brief C, of what is seen

> Repo: <repo> (the project is its folder `armorer/`).
> The renders: <scratch>/see. All are a window of a web page at scale 1, light theme, context Evidence, shown at its size of use; the file name ends with the width of the window in px. The page proves a measured result: who reads it wants to find the result, its units and the conditions that produced it.
>
> - `m-east-*` and `m-west-*`, at 390, 600, 768 and 895 px (from a phone to a tablet held upright and a small window): one page with two forms of its margin.
> - `w-north-*` and `w-south-*`, at 1024, 1199 and 1280 px: one page with a long title, a table of five columns and a long command, with two forms of its columns.
>
> The names mean nothing, and nobody tells you which form is of today, which is proposed or which was signed.
>
> Look first, as your instructions say, and write your first look. Then read `CLAUDE.md`, and the bar: `.ai-docs/crit.md`, `.ai-docs/craft.md`, principles 19 to 21 of `.ai-docs/principles.md`, "Design characteristics" of `README.md`, and "The language", "Principles" and "The route" of `.ai-docs/topics/design/space.md`. Do not open "Three compositions" of that file, the ADRs, nor any report dated 2026-12-30: they name the forms.
>
> The questions:
> 1. For each width of the first pair: which margin serves the reader better, how much it matters, and whether the tighter one is a fault, a cost one can accept, or not seen. Compare them side by side.
> 2. For each width of the second pair: what the title, the table and the command gain or lose in each form; which form serves the reader better; whether any loss is a fault. If you would place the table or the title otherwise, say exactly where, and draw it if you can.
> 3. As the window grows, look at each pair in the order of its widths: what jumps, what holds.
>
> Rules: read only in the repo; what you compose goes in a new folder beside the renders, <scratch>/visual. The HTML of the pages is in <scratch>/html, with links to the style sheets: open it only after your first look, and only to try a form of yours, with the browser that `source <scratch>/env.sh` gives as `CHROME`, under `cap <command>`, one at a time, never over two minutes; `node <the folder of the renders>/../tall.mjs $CHROME <profiles folder> <folder of the html> <folder of the output> <widths, by comma> <names of the pages>` draws one. Do not read the scripts that made the pages, nor other folders of that place. No WebFetch, no Figma, no subagents, never `../assets/`, never `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`. In your reply write `<repo>` and `<scratch>` in place of the paths of this machine.

## Replies

### Reply A

> - Given: `problem.md`, the design with its patches, scripts and renders, ADR 0160, and three scratch copies. Not given: who asked for a wide table in practice, any test with people, or a second browser. The brief carried no verdict to ignore.
> - Tools: Read, Bash, WebSearch (not used), SubagentHandback.
>
> **Before the design** (written after steps 1 and 2, before I opened it)
> 1. Remove `window.stack`, keep `window.seam`, add `page.claims`, and let the claim column take what the proof leaves, between 20 and 33 rem.
> 2. At 56 rem the pair needs 52.875 rem, so the margin can be at most 1.5625 rem (25 px) there. The signed slope gives 43 px and cuts the proof.
> 3. So I would grow the margin in two pieces that meet at the seam, or accept that it drops where the page changes form anyway.
> 4. It fails if the column is worked out in one place and read in another, if a scroll bar takes the last 15 px, or if text at 200% breaks the sums.
> 5. It also fails for whatever is wider than the measure: a title or a wide table loses exactly the room the claims gain.
>
> **Verdict by the scale of gravity: ready with fixes.** Nothing blocks. Findings 1, 2 and 3 each have a fix that I tried in part or in full. Finding 4 is a choice for the requester.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **After patch 1, the one example `docs/web.md` gives for "a value of your own" does nothing on the page to copy.** Two causes. (a) The example still sets `--page-names: 25rem` from 75 rem. That is now only the least of the column, and in a whole page there the room is 35 rem, so the column is always 33. (b) `--claims` is declared on `body`, so its `var()` are resolved there. A section that sets `--page-names`, or even `--page-claims`, changes nothing inside it, yet the patched text says the value "reaches the sections inside too". The tests are green because they check the custom property, not the column. **Fix:** declare `--claims` on `h1, table, pre, .result`, where it is read; make the example `--page-claims`; test the drawn column of a section. | important | `1-grid.diff`, hunks on `docs/web.md`; `tokens/browser_test.go:295`. Page to copy plus a `<section data-context="product">` holding one pair, at 1440 px, with the doc's rule. Column in the section: today 400 px, draft **528**. With `--page-claims: 25rem` in the draft: still 528. With both parts of the fix: 400. With the declaration moved, the `Page` and `Claim` tests of `tokens/` and `docs/` stay green. | reproduced | a page where the documented rule moves the claim column |
> | 2 | **A wide table loses its room and makes the page scroll sideways where today it does not. This contradicts a line of ADR 0145 that nobody names.** ADR 0145, "Decision", says "in all three … a wide table takes the whole width", and ADR 0160 does not list that line among those it wins on. The page puts every `table` on the seam. The design records "512 px at 1024, for 654" as a cost, but never draws such a table. `page.measure` still says a title or a table "may pass it, up to the margin": from 896 to about 1155 px there is nothing to pass into. **Fix:** see "Point 2" below. | important | A six-column result table (System, Median, Lowest, Highest, Spread, Boots). At 1024 px: today 588 px wide, heads on one line, no overflow; draft 549 px, heads wrapped, page 3 px too wide. At 960: 0 today, **11 px** too wide in the draft. At 896: 5 today, **19** in the draft. | reproduced | that table with no sideways scroll in the draft at 960, or a decision that withdraws the line of ADR 0145 |
> | 3 | **The cost to titles is understated.** The design says the title "has two lines there, as before". That is true at 1024 px, not across the range: today the title of the page to copy is on one line from about 1080 to 1199 px, and in the draft it has two there. In Product at 1200 and 1280 px it goes from two lines to **three**. The design says only "the same loss, there", and shows no render of Product with its title. **Fix:** state both facts in the design, ADR 0160 and the changelog, and look at Product at 1200 before the first increment ships. | important | `h1` height at 1080, 1090, 1150 and 1199 px: 36 px today, 72 in the draft. With `data-context="product"` on `body`, at 1200 and 1280: 128 px today, 192 in the draft, with a line of 64. | reproduced | the same measure with equal heights |
> | 4 | **The comparison of margins is not complete.** (a) The option "signed slope, then down to 18 px at 896" is rejected on "no margin smaller while a window grows". ADR 0145's driver is "No **text** gets narrower while a window grows, and a name changes place once at most"; ADR 0160 adds the margin clause. That option was also never drawn: the design says "inferred from its values". (b) A fifth option is missing: 18 px at 320, 25 at 896, 56 at 1200. It meets every driver as the design writes them, without a scroll bar. | important, for the decision and not for the code | "Point 1" below; ADR 0145 "Drivers" 2 against ADR 0160 "Drivers" 2 | reproduced | an earlier decision in force that forbids a margin to shrink |
> | 5 | **The doc list of increment 1 misses a file that names `window.stack`.** `.ai-docs/code/internal/css.md:219` says "under `window.stack` a value stands under its name". The plan lists `css.md` only in increment 2, and only for `Growing` and `Beside`. | minor | `grep -rn 'window\.stack' .ai-docs --exclude-dir=reports` | verified | the plan naming that line |
> | 6 | **A token description is false on paper.** Patch 2 writes "It grows with the window, up to window.wide" in `tokens/medium/sheet.tokens.json` too, where the margin is a fixed 48 px. It also leaves out that nothing grows under `window.seam`. The checklist wants a description true in every medium that draws with it. **Fix:** "In a window it grows from window.seam to window.wide." | minor | `2-margin.diff`, hunk on `sheet.tokens.json` | verified | none needed: read the hunk |
> | 7 | **The writer ignores `Growing` silently when there is no `Narrow`.** `grow` loops over `held[sheet.Narrow]`, which is empty, so it returns no error and writes no slope (principle 11). The real generator sets both, so nothing is wrong today. **Fix:** refuse it by name, with a case in `TestWriteRefusesALengthThatCannotGrow`. | minor | A probe test in scratch, with `Narrow` empty and its views removed: `err=<nil> grows=false` | reproduced | an error from that call |
> | 8 | **`faults.py`, run as the design prints it, is a long test on the user's machine.** One run of its four packages took 13.5 s here. It does 36 runs, about 8 minutes, against the "couple of minutes" of `CLAUDE.md`. The script can split itself (`<part>/<parts>`), but the printed command does not. | minor | `time` of the four packages; `FAULTS` has 36 entries | time of one run reproduced, total inferred | a whole run under two minutes |
> | 9 | **The "other views" have no command to rerun them.** Text at 200%, a scroll bar, `overflow-y: scroll` and the wide claims are "tried once". `sweep.mjs` always hides scroll bars, takes no text size, and measures only the first pair, so it could not see findings 2 and 3. | minor | `source/sweep.mjs`: `--hide-scrollbars`, and `measured` | verified | the script or flags that produced those numbers |
>
> **Point 1: 18 px between 390 and 895 px**
>
> It holds. It is no worse than today, which has 18 px at each of those widths, and the reason is sound: with the signed slope the proof is cut at 896.
> - **Whom it hurts:** readers on a tablet held upright, 768 to 834 px. On a phone the loss is 3 to 5 px against the signed design. At 768 the text is 448 px wide against the left edge, with about 300 px empty on the right, so the tight side is the left one only.
>
> I tried two alternatives as CSS over the `both` copy, looking at the first pair:
>
> | | 390 | 768 | 895 | 896 | 1024 | Proof at 896 | Proof at 896 with a 15 px scroll bar |
> | --- | --- | --- | --- | --- | --- | --- | --- |
> | Chosen | 18 | 18 | 18 | 18 | 34 | 512 | 511 (the design's figure) |
> | A: signed slope under the seam, chosen slope from it | 21 | 37.3 | 42.8 | **18** | 34 | 512 | as chosen (inferred) |
> | B: 18 to 25 at the seam, then to 56 | 18.9 | 23.4 | 25 | 25 | 38.1 | 512 | **497**, still three lines |
>
> - **What I would do:** ship the chosen margin, and put A to the requester as a real option, with its render at 768, 895 and 896. A gives back all the signed air. Its only cost is that the margin drops at the one pixel where the whole page already changes form and the text moves by about 320 px. I looked at A at 895 and 896: the drop reads as part of that change.
> - A also needs a start, 20 rem: either the token `window.least` or a number in the writer. It also puts the title of the page to copy on two lines at 768, as the signed render shows.
> - B is not worth it: 5 px at 768, paid with 14 px of proof under a scroll bar.
>
> **Point 2: 512 px at a window of 1024, where today there are 654**
>
> It holds for the proof, and for a title as a stated cost. It does not hold for a wide table.
> - **Why the title can stay:** today it has 546 px at 1200, so 512 at 1024 is in line with what the system already accepts, and the room no longer shrinks at 1200 as it does today.
> - **Whom it hurts:** whoever compares more than about four columns, on a small laptop or a tablet held sideways (finding 2); and long titles, most of all in Product (finding 3).
> - **What I would do:** apply ADR 0145 as written. Give the page a rule for a wide table that starts at the margin, `table.wide { margin-inline-start: 0; }`, with one line in `docs/web.md` on when to use it. Tried on the same six-column table: 588 px, heads on one line and no overflow at 896, 1024, 1199, 1200 and 1440. It also mends the overflow of 5 px that today has at 896. Add that table to `TestThePageToCopyHoldsWithThePackageAlone`, at the seam and halfway.
> - If the requester prefers one line for everything, ADR 0160 must say that it wins on that sentence of ADR 0145.
>
> **Runner-up:** the strongest case is A, not the margin as signed. The proof is whole at every width I measured, the text jumps once, no text gets narrower beyond what already happens at 896, and tablets get the air the signed design drew. It loses only on a clause that this work added, and on one width to name.
>
> **Right as it is**
> - One design for the two pieces: the sum 20 + 0.875 + 32 = 52.875 rem ties the margin to the grid at 56 rem. The signed margin does cut the proof there.
> - Two increments in the right order: patch 1 gives exactly the `grid` copy, and patch 2 on it gives exactly `both`. I did not run the tests of the first alone.
> - On `both`, the tests of `tokens/`, `docs/`, `internal/css/` and `cmd/generate/` are green, without `TestPagesLinkToWhatIsThere`, which I left out.
> - `source/sweep.mjs`, rerun on `both`: one jump, 348 px at 896; no proof or margin narrower from 320 to 1920.
> - `window.stack` can go. Its description also names a dialog, which the design does not mention, but the third system design leaves the inside of a dialog to its component. No code but the page and its tests reads the token.
> - 56 rem and not 53: 53 stays the room of a part, and the text says so.
> - `clamp()` in the page over a grid track: the title and the table stand outside the grid and could not read a track.
> - The slope in the style sheet writer, from the four values: no number is copied by hand into the writer.
> - The edits to ADRs 0145 and 0159 touch only their `Details:` line, as `.ai-docs/README.md` allows. The requester should still know that ADR 0160 wins on one line of 0159, the 20 rem column under 75 rem, since they said 0159 is not touched.
> - Doors: all two-way before 1.0.0. Removed names and changed meanings have their lines in the changelog.
> - State and data, start and storage, deployment: nothing here reaches them.
>
> **Files**
> - Design: `<repo>/armorer/.ai-docs/reports/designs/2026-12-30-page-grid-and-margin.md`
> - ADR: `<repo>/armorer/.ai-docs/decisions/0160-on-a-page-that-proves-the-claims-take-what-the-proof-leaves-and-the-margin-grows-from-the-seam.md`
> - My probe: `<scratch>/probe.mjs`, run as `node probe.mjs $CHROME <copy>/armorer <out or -> <widths> "<css>" "<html>" [bar]`. The last word shows the scroll bar.
> - Renders: `<scratch>/o/` (`m1` is option A, `m2` is option B, `fix` is the wide table at the margin). In `both` and `fix` the wide table is below the fold of the picture, so its proof is the measures and not the image.
> - Copy with the moved `--claims` and the probe test of finding 7: `<scratch>/t/b`
>
> Nothing in the repo was changed.

### Reply B

> - **Given:** the design, ADR 0160, two patches, two scripts, renders, `problem.md`, and three copies of the repo. **Not given:** the author's verdict, a real tablet, a second browser, people. I did not open the crits, the Figma file or `../assets/`. The other critic has the other sections of the checklist. "Services", "Security" and "Dependencies and cost" have nothing to judge here: no service, input, key or dependency is added.
> - **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
>
> **Before the design** (formed after step 2, before I opened the design)
>
> 1. The pair needs 20 + 0.875 + 32 = 52.875 rem, so at 56 rem the margin can be 1.5625 rem at the most. The grid and the margin are one problem.
> 2. Let the claims column take what the proof leaves, from 20 to 33 rem. Grow the margin so that it never takes from the proof.
> 3. Make the fold a number of the one table that uses it, and drop `window.stack`.
> 4. Tests: the sum of the widths at 56 and 75 rem; the start, proof and margin as drawn at the edges and halfway; 200% text; a scroll bar.
> 5. Also draw Product, a wide table, and a value a product sets for itself, since those read the column that changes.
>
> ## Findings
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **The rule `docs/web.md` gives to copy for a value of your own stops working, and its new sentence is false for the claims.** The page still shows `[data-context="product"] { --page-names: 25rem; }` from 75 rem. That value is now only the least of a clamp that is already at its most, so nothing moves. The right property, `--page-claims`, also does nothing on a section. `--claims` is declared on `body`, so its `var()`s are resolved there, and the section inherits the result. The patch writes "It reaches the sections inside too, whatever their context". A product that follows the doc gets no effect and no error. The checklist asks that a rule given to copy be tried as its reader copies it; the design does not report that trial. | important | Page to copy, at 1200 and at 1440 px. Today with `--page-names: 25rem`: column 400 px, on `<html>` and on a section. Draft, same rule: 528 on both. Draft with `--page-claims: 25rem`: 400 on `<html>`, **528 on a section**. **Fix, tried:** the example names `--page-claims`, and the page declares `--claims` on `body, [data-context]`. That gives 400 px on both, and still 334 at 896 and 430 at 1024. The suite does not see the fault: `TestBrowserGivesTheSignedColorsInEveryCombination` reads the example's property and not what it draws. | reproduced | the example, copied as written, moving the column in the draft |
> | 2 | **A wide table loses its room, against a line of ADR 0145 that is still in force.** It says "a wide table takes the whole width". ADR 0160 lists the lines it wins on, and this is not one of them. The page's own rule puts every `table` on the seam. The design records the loss as a cost and compares no way out. | important | See "1024 px" below. With 7 columns the page scrolls sideways from 896 to 1372 px. Today it does so from 896 to 1126 and from 1200 to 1372, so **1127 to 1199 is new**. With 5 columns the heads wrap from 896 to 1356, where today they fit from 1073 to 1199. Source: `0145-…md:44`. | reproduced | a line of ADR 0160 that wins on that sentence, or a rule in the page for a wide table |
> | 3 | **Product changes most, and the report shows no render of it.** From 1200 px the column goes from 320 to 528 px and the title's room from 754 to 546. The title of the page to copy goes from two lines to **three**, from 1200 to 1317 px. The design says only "the same loss, there". The four comparison renders are Evidence in light. The wide claims are said to be drawn in Product, but the two images kept are one at 896 and one of Brand. | important | Page to copy with `data-context="product"` at 1200: title 128 px high today, 192 in the draft; 128 again from 1318. Principle 19; checklist, "What is seen". | reproduced | a Product render at 1200 in the report's folder |
> | 4 | **"The title of the page to copy has two lines there, as before" is false for part of the range it speaks of,** 896 to 1199 px. Today the title is on one line from 1075 to 1199. In the draft it has two lines from 896 to 1358. | minor | A sweep of the title's height at each pixel. Today: 72 px from 896, 36 from 1075, 72 from 1200, 36 from 1359. Draft: 72 from 896, 36 from 1359. | reproduced | the same sweep giving two lines today at 1100 |
> | 5 | **"Two pass" is true of the 36 entries of `faults.py`, not of the patches.** Eight more changes pass with every test green; they are listed below. Seven are words, which `unheld.md` allows, but it asks for them to be named. `/implementa` would name only two. | minor | My own script on a copy of `both`, one fault at a time, over the same four packages. | reproduced | any of the eight turning a test red |
> | 6 | **The words of `page.margin` leave out where it grows from, and are untrue on paper.** The new description says "It grows with the window, up to window.wide". It does not say that it is still up to `window.seam`, which is the choice this design makes. The same words go into the token of a sheet, where 48 px never grows. The system design's own words had "In a window it grows from … to …". | minor | `2-margin.diff`, the three token files; system design, line 191. Suggested: "In a window it grows from window.seam to window.wide." | verified | – |
> | 7 | **"The file of ADR 0159 keeps its text" is not exact.** The commit changes its "Details" line, and ADR 0160 wins on one of its sentences, the column of 20 rem under 75. The register's rules allow both. But the requester said "la ADR 0159 non si tocca", so tell them in one line. The threshold and `window.seam`, which their sentence was about, are untouched. | minor | `git show 9ef830ee -- '*0159*'`; `.ai-docs/README.md:135`; ADR 0160, "Context" | verified | the requester saying they knew |
> | 8 | **An option is missing from choice 1:** a margin that grows in two slopes, 18 px at 320 to 25 at 896, then to 56 at 1200. It never falls and, with no scroll bar, keeps the proof whole. | minor | Tried: 23.4 px at 768, 25 at 895 and 896, proof 512. **It loses:** with a 15 px scroll bar the proof is 497 at 896, and it needs one more number for 5 px of air. Write it down as rejected. | reproduced | – |
>
> **What can change with every test green (finding 5)**
>
> - `docs/web.md`: the names and the claims swapped in the table of the properties.
> - `docs/web.md`: "folds where its words **still** fit".
> - `space.tokens.json`: `window.seam` saying "a claim of **two** lines has its full size".
> - `page.claims` described as "the **least**".
> - `page.names` described as "the **most** of the column of claims".
> - `page.margin` described as growing "up to window.**seam**".
> - `CHANGELOG.md`: the two ends of the margin swapped.
> - The page itself: `--claims` moved from `body` to `:root`. This one is not words.
>
> Also green, and worth less: "twice its wide one" in `docs/program.md`, and "a wide claim gets larger" in the changelog. Turned red as they should: the `screen` of the 56 rem rule removed, and the text of the writer's error.
>
> ## The two points
>
> **The margin of 18 px from 390 to 895 px: it holds.**
>
> - **Whom it hurts:** nobody on a phone, where the difference at 390 is 3 px (18 for 21). It is seen on an upright tablet: 18 for 37.3 at 768, and 18 for 42.8 at 895. Nothing is cut and nothing scrolls. It is today's margin, so nobody loses anything they have.
> - In the 768 render the proof ends at 466 px, so there are about 300 px empty on its right. The tightness is at the left edge and above the title, not in the reading.
> - **What I would do:** keep it. The signed slope cuts the proof to 476 px at 896. The two slopes give 5 px and lose the proof under a scroll bar. The design is right to call it a judgement to try with people.
>
> **The 512 px at 1024, for 654: it holds for the title, not for a wide table.**
>
> - **Title:** at 1024 it has two lines in both. It loses its single line only from 1075 to 1199, which is acceptable once finding 4 is corrected.
> - **Wide table:** the room stays at 512 px from 896 to 1155, however much the window grows. It hurts whoever compares more than three or four measures on a small laptop, or on a larger one with enlarged text.
> - **What I would do:** apply ADR 0145. From 56 rem a table wider than the measure starts at the margin, by a class of its own in the page to copy; a small table stays on the seam. I tried it with `margin-inline-start: 0` on the table:
>
> | Table | Today | Draft | From the margin |
> | --- | --- | --- | --- |
> | 5 columns, heads on one line | 1073 to 1199, then from 1357 | from 1357 | from 896 |
> | 7 columns, page scrolls sideways | 896 to 1126, 1200 to 1372 | 896 to 1372 | never from 896 |
>
> At 1024 the table then has 956 px. Its cost is that this table leaves the line where the rest starts. If you do not want it in this work, ADR 0160 must say that it wins on that sentence of ADR 0145.
>
> ## The two sentences that no test holds
>
> **`flex: 1`: a simple test exists, and it is within the rules.** The sentence takes a rule from the code and its effect can be drawn, as `TestAClaimWithNoBoxHasTheSizeThatTheWebPageSays` already does for two others. I wrote it in `<scratch>/both2/armorer/tokens/claim_test.go`; it takes about 0.4 s. I ran it alone after its last edit, and have not run the linters on it.
>
> ```go
> func TestAPairInAFlexRowKeepsItsProofByTheRuleOfTheWebPage(t *testing.T) {
> 	t.Parallel()
>
> 	const advice = "In a flex row give it `flex: 1`: it would shrink, and its proof with it."
> 	if !strings.Contains(webPageSection(t, aboutClaims), advice) {
> 		t.Errorf("docs/web.md does not say %q", advice)
> 	}
>
> 	lengths := lengthsOf(t, sight{medium: "wide"}.view())
> 	measure, wide := pixels(lengths["page.measure"]), int(pixels(lengths["window.wide"]))
> 	opened := openPage(t, fileAddress(t, exampleSite(t)), nil, wide)
>
> 	for rule, isWhole := range map[string]bool{"flex: 1": true, "flex: initial": false} {
> 		var proof float64
>
> 		err := opened.Evaluate(fmt.Sprintf(`(() => {
> 			const pair = document.querySelector(".result");
> 			const row = document.createElement("div");
> 			row.style = "display: flex";
> 			pair.before(row);
> 			row.append(pair);
> 			pair.style = %q;
> 			const { width } = pair.lastElementChild.getBoundingClientRect();
> 			row.replaceWith(pair);
> 			return width;
> 		})()`, rule), &proof)
> 		if err != nil || (math.Abs(proof-measure) < 0.5) != isWhole {
> 			t.Errorf("in a flex row with %s a proof is %v px wide, of %v: %v",
> 				rule, proof, measure, err)
> 		}
> 	}
> }
> ```
>
> - Green on the draft.
> - Red with `flex: 2` in the text: "docs/web.md does not say …".
> - Red when the page goes back to a fixed column, so the advice is no longer needed: "with flex: initial a proof is 512 px wide, of 512".
> - It must open at 1200 px and not at 896, where this browser's scroll bar leaves 511 and the test is red for that alone.
> - So the design's "no test holds that sentence" is true today, but it should not stay on the list of `unheld.md`.
>
> **The words of `window.seam`: no test, by the rules.** The description holds no name, value, list, link or selector. A test could only copy the sentence, which `unheld.md` forbids. The facts behind it are held already: the page is drawn at the seam and one pixel under it, and `TestTheWebPageGivesTheWidthsOfAWindow` holds "Under 56 rem" to the token. Name it in the list, as the design says.
>
> ## Runner-up
>
> The strongest case for the signed margin, from 20 rem to 75:
>
> - It costs at most 36 px of proof, only from 896 to 937 px, a band few windows stop in. In the page to copy the claim there keeps its full 68.6 px.
> - In return every upright tablet gets twice the margin, and "generous space" is, by the design's own sources, what the brand file asks for.
> - It loses because one more line of proof in that band breaks ADR 0159 with nothing to say so, and because it needs one more public name. I would not choose it.
>
> ## Right as it is
>
> - **The four points of the requester:** `window.seam` stays; `window.stack` goes, and the page to copy was its one real reader; 56 rem, with the reason 53 falls; one design, because the two pieces do share the room at 56 rem.
> - **The patches** apply to today's copy and give `grid` and `both` byte for byte.
> - **The sweep table:** every cell I measured again is right, for today, signed and chosen, at 768, 895, 896, 938, 1024, 1155, 1199 and 1200. `sweep.mjs` gives one jump of 348 px for the draft, and 334 and 246 for today.
> - **The first increment alone:** the text moves from 560 to 598 at 1200, the 38 px it says.
> - **Text at 200%:** margin 36 px at 320 and 112 at 2400; two columns from 1792; nothing scrolls sideways at the widths I tried.
> - **Scroll bar:** 511 px at 896, whole again by 900. With a bar always there the margin grows from 911, and goes from 54 to 56 at 1200.
> - **Flex row with no `flex: 1`:** 192 px, as written; 512 today.
> - **`faults.py`:** I reran 4 of its 36 entries. Nothing planted, nothing red; the two it says pass do pass; the signed slope turns five tests red. The other 32 I did not rerun.
> - **The suite** of `tokens`, `docs`, `internal/css` and `cmd/generate` on the draft is green, but for the test of the links out of the folder, which I left out of the fault runs.
> - **`100%` inside `--claims`** follows the part it is used in, as choice 2 says; only its `var()`s do not (finding 1).
> - **The dates** of CSS Sizing 3, CSS Grid 2 and Media Queries 4 are right at w3.org. I could not confirm the sentence cited from CSS Values 4, though the behaviour it is cited for is reproduced.
>
> **Files to look at:** `<scratch>/h/wide.png` (5 columns at 1024: today, draft, from the margin) and `<scratch>/h/prod.png` (Product at 1200: today, draft). Scripts: `<scratch>/t.mjs`, `t2.mjs`, `t3.mjs`, `t4.mjs`, `mut.py`. `t.mjs` stops with an error at its last part, the flex row; `t2.mjs` has that measure.

### Reply C

> - **Given:** 14 renders (light theme, scale 1, context Evidence), your three questions, and the bar you listed. Also the HTML of the pages, opened after my first look.
> - **Not given or not opened:** a signed brief, level references, a rationale, other themes, print. I did not open `.ai-docs/topics/design.md`, which my instructions name, because your list left it out and it may name the forms. So "Craft" is judged without level references.
> - **The blind broke for the second pair.** The style sheet links in the HTML run through folders named `today` (north) and `both` (south). I saw this after my first look, but before I wrote these judgments. Both pages of the first pair link to `both`, so nothing leaked there. Nobody told me what to conclude.
> - **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
> - **First look**, written before any other file:
>   1. It says that monados asks for the disk passphrase in 7.34 s, against 15 s for the default, with the conditions beside each figure and the command that reruns the measure.
>   2. It speaks to an engineer who doubts the claim and wants the figure, then the unit, then the conditions.
>   3. What makes it different is the big figures hanging left of one hard axis, with no box and no rule. Below the wide form that axis is gone, and only the size of the figures remains.
>
> **In short**
> - **First pair:** west is better from 600 px up. East's tighter margin is never a fault: not seen at 390, an acceptable cost at 600, a visible minor weakness at 768 and 895.
> - **Second pair, as drawn:** north serves this page better at 1024 and clearly at 1199. At 1280 the two files are identical, byte for byte.
> - **What decides it is the table, not the columns.** Hang the names of the rows on the left of the seam (drawn below). South then loses only one line of title and one of command, and it is the form that holds as the window grows. With that change I would take south.
>
> ## Findings
>
> | # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- | --- | --- |
> | 1 | The table breaks its heads and the name "NixOS default" over two lines while the space left of it stays empty. The row being compared is the one that gets broken. **Fix:** put the names of the rows in the claims column, ending on the seam, and start the figures on the seam. | important | composition | `w-south-1199`; `w-south-1280` and `w-north-1280` (same image); milder in both at 1024 | On one line the table needs 675 px of ink (352 to 1027 in `w-north-1199`). South gives about 545 px at 1199, and both forms give about 626 px at 1280. The left of the table is blank for about 540 px. With the fix the figures need about 530 px. | measured | a real table of this kind that still wraps with its names on the left of the seam |
> | 2 | The command breaks inside an option: `--` ends one line, and `boots 3` or `compare` starts the next. This command already has a bare `--` that means something else, so the break reads as a second separator. `nixos-` / `default` also splits. **Fix:** keep each option and its value unbroken, and let lines break only between options. | important | execution | every render of the second pair, both forms | `w-north-1024` "3 --" / "compare"; `w-south-1024` and `w-south-1199` "2 --" / "boots 3"; `w-north-1199` "nixos-" / "default"; at 1280 "3 --" / "compare" | seen | nothing on screen; a copy and paste should stay right, since the wrap is soft (not tested) |
> | 3 | North jumps between 1199 and 1200 px. The seam moves 246 px to the right and the top margin goes from 18 to 56 px. The table, whole at 1199, is broken again at 1280: a larger window gives a worse table. | important | composition | `w-north-1199` against `w-north-1280` | Seam at x = 352, then 598; first ink from the top at 25, then 63. My drawings of north at 1199 and 1200 place the jump on that single pixel. | measured | evidence that nobody resizes or compares windows here; the worse table at 1280 would still stand |
> | 4 | East's margin stays at 18 px while the window more than doubles. At 768 and 895 the page sits against the corner: 18 px outside, against 56 px between its own groups. The edge is closer than the parts are to each other. **Fix:** let the margin grow with the window, as west does. | minor | composition | `m-east-768`, `m-east-895` | Left ink at 18 in all four widths. West: 21, 30, 37, 43. | measured | a reader who loses or misreads something because of the 18 px; I found none |
> | 5 | At 1024 and 1199 south sets the title on three lines, not two, and moves the results down. | minor | composition | `w-south-1024`, `w-south-1199` | The last ink of the page is at 751 against 670 (1024), and 773 against 614 (1199). All of it still fits the 860 px window. | measured | a shorter window, where the command would leave the first view: that would raise it |
>
> ## 1. The margin, width by width
>
> | Width | East / west, left ink | Better | How much | The tighter one is |
> | --- | --- | --- | --- | --- |
> | 390 | 18 / 21 px | neither | Nothing. Every line breaks at the same word. | not seen |
> | 600 | 18 / 30 px | west, slightly | Same line breaks. I notice it only side by side. | an acceptable cost |
> | 768 | 18 / 37 px | west, with a trade | East looks pushed into the corner: 18 px left of its title, 46 right. But it keeps the title on one line, where west needs two. | an acceptable cost, visible |
> | 895 | 18 / 43 px | west | The clearest case. The title is on one line in both, and west gives nothing up but 25 px of height. | a minor weakness, not a fault |
>
> - West's second line of title at 768 is no loss. It reads "monados asks for the disk / passphrase in half the time", two even lines closer to the width of the text below. By the formula of the margin, west has two lines and east one only from about 742 to 781 px.
> - No width changes how the result, the unit or the conditions are read. This is comfort and composition, not access.
>
> ## 2. The columns, width by width
>
> | Width | Title | Table | Command | Better as drawn |
> | --- | --- | --- | --- | --- |
> | 1024 | North 2 lines, south 3. South keeps "in half the time" whole; north splits it at "half / the time". | Broken in both: heads and "NixOS default" on two lines. South only has tighter columns. | North 2 lines, south 3. Both split an option. | north, slightly |
> | 1199 | The same | **North whole, on single lines; south broken** | North 2 lines, south 3. Both break badly. | north, clearly, because of the table |
> | 1280 | Same | Same, broken in both | Same, option split in both | identical |
>
> - **The title is no fault in either form.** I would leave it on the seam. Moving it to the left margin saves one line and costs the page its one axis.
> - **South's table at 1199 is a fault** (finding 1). It is a fault of where the table sits, not of the wider claims column: north has it too at 1024 and at 1280.
> - **The command is a fault in both forms** (finding 2). Its third line in south is only a cost.
>
> **Where I would place the table.** From 896 px up:
> - The first column is as wide as the claims column. "System", "monados" and "NixOS default" are aligned right and end on the seam, under "7.34 s" and "15 s".
> - The first column of figures starts on the seam.
> - The last column drops its trailing space.
> - The names of the rows never wrap.
>
> This is the rule "The route" already gives: names and claims end on the seam, and what is read starts on it.
>
> What my drawings show:
> - **1199 and 1280, south:** the table is whole, on single lines.
> - **896 and 1024, south:** the names are whole, and three heads still take two lines, because 512 px is less than the 530 needed. I accept that.
> - **1024 and 1199, north:** whole at both.
> - **Its cost:** "System" and "Passphrase after" stand 14 px apart and can read as one phrase. Up to 14 px more before the first figures should just fit at 1199; I did not draw that.
> - **For who builds it:** a percentage inside `--claims` resolves against the cell when it is used in a table. My first drawing of south put the table in the wrong place for that reason. I used the width of the window instead.
>
> Drawings, as drawn above and mine below:
> - `<scratch>/rev/visual/s-1024.png`, `s-1199.png`, `s-1280.png` (south)
> - `<scratch>/rev/visual/n.png` (my form on north, 1024 and 1199)
> - single pages in `<scratch>/rev/visual/out/seam-*`, sources in `<scratch>/rev/visual/html/`
> - the given pairs side by side: `<scratch>/rev/visual/m-*.png`, `w-*.png`
> - Ignore `<scratch>/rev/visual/e.png`, and `seam-south-1100` and `seam-south-1200` in `out/`: they hold the misplaced first drawing.
>
> ## 3. As the window grows
>
> - **East:** the left edge holds at 18 px throughout. The title goes from 3 lines to 2 to 1. The empty space gathers only on the right, so the page looks less and less placed.
> - **West:** the margin glides (21, 30, 37, 43). The title goes 3, 2, 2, 1. Nothing jumps.
> - **Both, 390 to 600:** the paragraphs settle at one width, then hold.
> - **North:** nothing moves from 1024 to 1199 except the table, which becomes whole. Then everything jumps at 1200: seam, top margin and table (finding 3).
> - **South:** the seam glides (478, 598, 598) and the first ink from the top goes 41, 63, 63. The paragraphs keep the same line breaks at all three widths. Only the title and the command change, from 3 lines to 2 at 1280. The table stays broken at every width, which is the one thing to fix.
> - **At 896** the figures move from above their text to beside it. That is a recomposition, and right.
>
> ## Character, runner-up, what is right
>
> - **Character:** the large figures ending on one blank seam, with their conditions starting on it. No box, no rule, no accent. Every fix above keeps it, and the table on the seam strengthens it.
> - **Runner-up, north:** it gives the proof the most room exactly where laptops and half screens are. The table is whole at 1199 with no new rule, the title and the command are one line shorter, and the page ends 81 to 159 px higher. If the table cannot move to the seam, north is the better form for pages with wide tables below 1200 px.
> - **Runner-up, east:** one constant margin is simpler, and it keeps the title on one line at 768.
> - **Right as it is:**
>   - The result is found first at every width, in all four forms.
>   - Units never leave their number, in the claims, the text or the table.
>   - Method, sample size and limits sit beside each figure and need no colour.
>   - "Half the time" is true: 7.34 / 15 = 0.49.
>   - Figures align right under their heads, and the paragraphs keep a comfortable length.
>   - Nothing is cut or overflows in any of the 14 renders.
> - **Not checked:** contrast, dark theme, print, enlarged text, windows shorter than 860 px.
