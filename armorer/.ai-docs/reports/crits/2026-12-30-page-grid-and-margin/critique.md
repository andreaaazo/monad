<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critics of the page grid and its margin, word for word

The briefs, the replies and the one rebuttal. The verdicts are in the report beside this folder. The paths of the computer are written `<repo>`, `<job>`, `<home>` and `<scratch>`, a folder that is not kept.

### Brief A

> You are judging what is built: the grid and the margin of a web page of the design system Armorer. Find what is wrong. Each finding with evidence anyone can rerun.
>
> The repo is <repo>/armorer, a git worktree. Read CLAUDE.md there. The work is its last two commits, HEAD~1 and HEAD, on top of HEAD~2 (c011b247). Do not open the diff, an ADR, a design or a review before your first look is written.
>
> The renders are PNG files at scale factor 1, each to be judged at its own size in pixels, light theme unless its name says otherwise. They were made with chrome-headless-shell 159.0.8154.112, the pinned browser of the project. A name that starts with "before" is the commit before the work, "after" is the work.
> - <scratch>/out/first/: {before,after}-{evidence,product,brand}-{320,390,895,896,1024,1199,1200,1440,1920}.png, the page to copy of docs/web.md, whole, in the three contexts and at nine widths of the window.
> - <scratch>/out/stress/: {before,after}-long-{390,896,1024,1200,1440}.png, the same page with the longest values, a long title, a paragraph, and a table of six columns with no rule of its own; -long-table-{1024,1200}: that table with the rule that docs/web.md gives for one that does not fit; -names-{390,896,1024,1440}: a list of names and values on --page-names; -prose-{768,895,896,1440}: paragraphs on --page-measure; -sections-{896,1024,1440}: sections of Product and Brand inside a page of Evidence.
> - <scratch>/out/more/: -dark-{evidence,product}-{390,1024,1440}, -text200-{320,1440,1792,1920,2400} with the text of the browser at 32 px, -paper-{page,long,names}-1 at 96 dpi, -bar-{896,1199,1200,1215} with a scrollbar that takes room, -forced-1024.
> The words of the pages under stress are not part of the work: they are there for their length. Neither are the styles that the page under stress adds for h2 and p.
>
> You may make more renders: <scratch>/src/cdp.mjs drives the browser, <scratch>/src/first.mjs shows how, and the sites are <scratch>/site/before and <scratch>/site/after. Write only in a folder of your own, <scratch>/critic-a. Put a limit on each command: systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 60 <command>. No long test, nothing downloaded.
>
> After your first look, read the bar: .ai-docs/crit.md, .ai-docs/craft.md, .ai-docs/agency.md, principles 19 to 21 of .ai-docs/principles.md, .ai-docs/topics/design.md, .ai-docs/topics/design/space.md, .ai-docs/topics/design/type.md, .ai-docs/topics/design/composition.md. The level references that they name are in ~/.local/share/armorer/references/: for this page "A page that proves", "A figure or result" and "An interface" of "Level references". Then the rationale of the author: .ai-docs/decisions/0160-*.md and .ai-docs/reports/designs/2026-12-30-page-grid-and-margin.md.
>
> Never open .ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives* or the crit of the same name, nor ../assets/. The brand lives in a Figma file that you cannot reach: .ai-docs/topics/design.md says what it holds.
>
> Judge by the creative rubric and the craft: the composition at each width, the balance of the page, the alignments, the sizes of the claims beside their proof, the margin as the window grows, what changes at 896 px and at 1200, and the page beside the level references. Judge each context. Give each finding its gravity by "Gravity and the verdict" of crit.md, its render and place, the evidence, a concrete fix, and what that fix may cost the character of the page. Say what gives the work its character. Say where the change made the page worse than before, if it did. Return your reply in the shape your own instructions give.

### Brief B

> You are judging what is built: the grid and the margin of a web page of the design system Armorer, by its system: tokens, generated files, code, tests, docs. Find what is wrong. Each finding with evidence anyone can rerun.
>
> The repo is <repo>/armorer, a git worktree. Read CLAUDE.md there first. The work is its last two commits, whole: git diff HEAD~2 HEAD, on top of c011b247. They were rebased on it today: docs/type.md, docs/motion.md and changes to docs/slide.md and docs/web.md entered main after the work was written, so a doc, a test or a number of the work may no longer agree with them.
>
> The bar: the system rubric and "Design QA of what is built" of .ai-docs/crit.md; the checklist of .claude/skills/revisiona; .ai-docs/principles.md whole; the "Design characteristics" of README.md; the ADRs in force on the page, its measures and its style sheet, by .ai-docs/decisions/README.md; .ai-docs/topics/design.md and .ai-docs/topics/design/space.md. The design it implements: .ai-docs/decisions/0160-*.md and .ai-docs/reports/designs/2026-12-30-page-grid-and-margin.md. The doc of each path the diff touches: read what it says the change does, then find where the code does otherwise.
>
> Do not trust what the reports of the author say was checked: rerun what you can. Look at the fidelity of each number that docs/web.md, docs/program.md, docs/type.md, docs/slide.md, README.md, CHANGELOG.md and the ADR give, on the built page; at who else read a token that changed or left (page.names, page.measure, window.stack), in the whole repository and in the docs; at each sentence that is no longer true; at a page that copied the example before; at the formula of the margin in tokens/generated/armorer.css, at a window with a scrollbar, at a text of 200%, inside an iframe or a part narrower than the window; at the new code of internal/css, its errors and its tests, and at a fault that no test would see; at the views for a program that reads no CSS.
>
> Renders are in <scratch>/out ({before,after}-… PNG, scale factor 1), the pages of the renders in <scratch>/site/before and <scratch>/site/after, and <scratch>/src/cdp.mjs drives the pinned browser. Work only in a folder of your own, <scratch>/critic-b, with a scratch copy of the repo if you need to change something. Put a limit on each command: systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 100 <command>. No long test: at most one test at a time, by -run, and never task check or the whole of task test:unit. Nothing downloaded.
>
> Never open .ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives* or the crit of the same name, nor ../assets/.
>
> For each finding: gravity by "Gravity and the verdict" of crit.md, file and line, the command that shows it, and the fix. Return your reply in the shape your own instructions give.

### Reply A

> - Given: the before and after renders in `out/first`, `out/stress` and `out/more`, the bar, the level references, and the two rationales, which I opened only after my first look. Not given: the diff, which I did not open, the Figma file, any real device, and any second browser. The brief carried no verdict. I opened one contact sheet of my own and none of yours. I read principles 19 to 21, not the other 18.
> - Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used. The worktree is unchanged. My renders and scripts are in `<scratch>/critic-a/`.
> - First look, before the bar and the rationale:
>   1. It says one measured thing: a claim in large figures, hung on a vertical axis, with its proof beside it, then a table and the command that reruns it.
>   2. It speaks to a technical reader who wants to check, not to be sold to. Product and Brand only raise the voice of the title.
>   3. What sets it apart is the axis: values end on it, words start on it. The cost is a large empty left side, and at 1024 to 1200 px a page that leans right.
>
> To rerun my measures: `cd <scratch>/critic-a && CLAUDE_JOB_DIR=<job> systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 60 node a.mjs`. The same command with `b.mjs` runs the second script.
>
> **Findings**
>
> | # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- | --- | --- |
> | 1 | **A list of names no longer shares the axis of the claims. Worse than before.** Names take `--page-names` (20 rem) and claims take `--claims` (up to 33). On one page the eye now meets two seams 208 px apart, and the list looks misplaced. `space.md` says that on a page that proves "claims and names end on the seam". `docs/web.md` calls `--page-names` "the column of names" and never says to use `--claims` there. | important | composition | `critic-a/mix-product.png` (before left, after right), `mix-after-evidence-1440.png`, under "15 s". Across two pages: `stress/after-names-1440.png` against `first/after-evidence-1440.png` | At 1440 the names' text starts at 390 px, and the title, proof and table at 598. In Product before, all of them start at 390. At 1024 it is 368 against 478, where before both were 352. I placed the list myself, using the property as `docs/web.md` names it. | seen, measured | a sentence in `docs/web.md` that already gives names the column of the claims on such a page |
> | 2 | **A wide table that follows the documented rule loses its heading and cuts across the axis.** The heading stays on the seam and the table goes to the margin, so the heading stands over the fourth column and seems to name "Difference". The rule also has no width, so it pulls the table off the seam at 1440, where it fits. | important | composition | `stress/after-long-table-1024.png` and `-1200.png`, "Each disk, in one pass" | At 1024 the heading is at 478 px and the table at 34. At 1200 they are at 598 and 56, 542 px apart. The seam runs through "−106 MiB/s". At 1200 before is identical (difference of 0 pixels). At 1024 the distance grew from 334 px to 444. | seen, measured | a heading rule in `docs/web.md` for this case |
> | 3 | **Without that rule, the six-column table now overflows at every width from 896 to 1284 px. Worse than before.** Before, it fitted from about 1013 to 1199. The page scrolls sideways, and the last two columns are cut with no sign. | important | execution | `stress/after-long-1024.png` against `before-long-1024.png`, right edge; `more/after-bar-1199.png`, new horizontal scrollbar | `a.mjs`, each 4 px: 98 widths overflow after, 59 before. The author knows it and answers with a sentence in `docs/web.md`. An author who misses that sentence gets a silent cut. | seen, measured | a page to copy that holds such a table with no added rule |
> | 4 | **In Product and Brand the title grows to three lines of 58 px from 1200 to about 1316 px. Worse than before.** It becomes the largest mass on the page, above the claims it introduces, and pushes the first claim down 64 px. This works against "one thing rises". Crossing 1199 to 1200 also takes the title from two small lines to three large ones. | important | composition | `first/after-product-1200.png` against `before-product-1200.png` | Title ink height is 198 px after and 134 before, at 1200 and at 1280. It is back to 134 at 1366. The two-line title needs 663 px, and the seam leaves 546 at 1200. | seen, measured | a Product render at 1200 to 1300 with this title on two lines |
> | 5 | **From 896 to 1200 px almost all the new width goes to an empty left side.** A short claim gains nothing from a wider column, so the page drifts right. At 1024 it was nearer to balance before. | minor | composition | `first/after-evidence-1024.png`, `-1199.png`, `-1200.png` | Left of the claim and right of the proof, in px. At 1024: 232 and 65 after, 106 and 191 before. At 1200: 352 and 121. At 1440: 352 and 361, balanced. The claim is 232 px wide in a column of 430 at 1024 and 528 at 1200. | measured; that it looks unbalanced is a judgement | people who prefer the 33 rem version side by side |
> | 6 | **With text at 200%, the smaller result is drawn much larger than the one it is compared with.** 7.34 s looks far bigger than 15 s, which reverses the relation. `type.md` says two systems compared are two claims of one height. **Older than this work, and not worsened by it.** | important, inherited | execution | `more/after-text200-1920.png` and `before-text200-1920.png`, the two claims | The first proof has three lines and the second two, so the second claim shrinks. `b.mjs`: unequal at all 152 widths tried from 1792 to 3000, before and after. With default text of 20 and 24 px it does not happen. | seen, measured | equal heights at 1920 with 32 px text |
> | 7 | **The command breaks inside an option at 1024 px, where before it fitted on one line.** A reader sees `--` and then `runs 5`. `type.md` already lists the break as an open point; this work brings it to a common width. | minor | execution | `stress/after-long-1024.png`, last line, against `before-long-1024.png` | Room on the seam at 1024 fell from 654 px to 512. | seen | the command on one line at 1024 |
> | 8 | **From 390 to 895 px the page keeps a phone margin on a tablet.** At 895 everything but the title hugs the left 460 px, with 18 px at the edge. Unchanged by this work, and already an open point to try with people. | minor | composition | `first/after-evidence-895.png`, `stress/after-prose-768.png` and `-895.png` | Before and after are identical on the page to copy at 895 (difference of 0). The longest proof line ends at 459 px of 895. | seen | people at 768 px who do not find it tight |
>
> **Fixes, and what each may cost the character**
>
> 1. In `docs/web.md`, say that on a page with claims a list of names takes `grid-template-columns: var(--claims) minmax(0, var(--page-measure))`, and that `--page-names` is for a page with none. Correct the words of `page.names` the same way. Cost: short names stand far from the left margin. The single axis gets stronger. See it by rendering `mix-*` again.
> 2. Move the heading with its table, and only where the table does not fit. For this table: `@media screen and (56rem <= width < 80.5rem) { h2, table.wide { margin-inline-start: 0; } }`. The selector must name only the heading of that table, and 80.5 rem belongs to that table, as 23 rem does to the fold. I drew it in `critic-a/tfix-1024.png`: the heading and its table read as one group, with no overflow at 1024, 1200 or 1440. Cost: one more start line in that band, still within the four allowed.
> 3. Put the rule of fix 2 in `docs/web.md` as code, with how to find the width, instead of a sentence with a bare `margin-inline-start: 0`. Cost: none to the character.
> 4. and 5. Give the claims 25 rem where the values are short: `[data-context] { --page-claims: 25rem; }`. `docs/web.md` already shows this for Product, so the least change is to put it in the page to copy, whose claims are short, and to say that 33 is for a value as wide as `+1,234 MiB/s`. In `critic-a/c25-product-1200.png` the title is back to two lines, with 224 px on the left and 249 on the right of the proof. Costs:
>    - a wide value in `.type-claim-3` shrinks;
>    - at 1440 the page leans left (`c25-evidence-1440.png`: 224 and 489);
>    - two pages with different claims no longer share a seam.
>
>    If one seam for all pages matters more, keep 33 and hold the Product title at 30 px until about 82.5 rem.
> 6. Give the second proof enough words to hold three lines at 200% too, and add a test that two compared claims have equal height at 32 px text. I did not try the new words. Cost: a slightly longer sentence.
> 7. Keep each option whole, for example with `white-space: nowrap` on a span around `--runs 5`. Cost: a more ragged command.
> 8. No change before people see it. The drawn way back, a margin that grows to 43 px and falls at 896, is a fair one.
>
> **Where the change made the page worse:** findings 1, 3, 4 and 7, and the balance at 1024 in finding 5. **Where it made it better:** the claims and the proof no longer jump at 1200; the margin has no step; a wide claim is larger at 1024; all three contexts share one seam.
>
> **By context**
> - Evidence: the strongest. The title stays quiet and the claims rise. It is best at 1440.
> - Product: gains the shared seam, visible in `stress/after-sections-1440.png` against before. It loses the title between 1200 and 1316 px, and its alignment with lists of names.
> - Brand: the same geometry as Evidence before and after from 1200 up, so findings 4 and 5 are not new there at 1200. The black section aligns with the page around it at 1024 and 1440.
>
> **Creative rubric**
> - Idea: strong and nameable. The claim is as tall as its proof, on one axis (`after-evidence-1440.png`, the two pairs).
> - Distinctiveness and specificity: the pair passes the swap test. The small table and the command under it are plain.
> - Fit: right for a technical reader.
> - Simplicity: nothing to remove.
> - Coherence: holds inside the page to copy, and breaks where names or a wide table enter (findings 1 and 2).
> - Craft against the references: above the ordinary `form-page-danluu` by its name; I did not open that image. In alignment it is level with the good `form-brief-oxide-rfd`, whose names, title and text share one axis, which finding 1 loses here. It is behind the excellent `form-page-distill` and `type-owner-evidence`: there the whole width is composed and a figure carries the evidence, while here the left third is often empty. As "A figure or result" it beats `type-atlassian-metric`, since the number and its proof read as one thing. As "An interface" it cannot be judged: no control is shown. Good, not excellent.
>
> - Character: the half-line seam, with figures ending on it and words starting on it; the claim that shares the first and last line of its proof; the quiet Evidence title; the emptiness at 1440. These must survive. Do not fill the left side, centre the page or add boxes.
> - Runner-up: a margin that grows from 20 rem and falls to 18 px at 896. It gives 37 px of air at 768 and 43 at 895, keeps the proof whole, and hides its fall in the one moment when the whole page changes form anyway. It loses only on one more name and one more rule. For a reader on a tablet it is the better page. For the grid, the strongest rival is a cap of 25 rem: it balances 1200 and saves the Product title.
> - Right as it is:
>   - The proof keeps its three lines and its width at every width I measured from 896 to 1440.
>   - 1199 to 1200 is seamless in Evidence: the two renders look the same.
>   - 896 px: the change of form is large but clean, and both forms are composed.
>   - 320 and 390 px: identical to before in all contexts, and nothing is cut on the page to copy.
>   - Claim sizes at default text: equal for the compared pair, and never taller than the proof.
>   - Prose on 32 rem, for 36: shorter lines, still comfortable.
>   - Dark, forced colours and Brand: the same geometry, with no new fault seen.
>   - Paper: the three printed pages are identical to before (difference of 0).
>   - A scrollbar that takes room: no new fault but the overflow of finding 3.
>
> Verdict by the bar: ready with fixes. Nothing is blocking. Findings 1 to 4 belong to this work; finding 6 is inherited.

### Reply B

> - **Given:** the brief `B.md`, and the last two commits (`git diff HEAD~2 HEAD`, over `c011b247`) with their design, ADR, docs, renders and trial pages. I also opened the author's two implementation reports. I treated their "checked" lines as claims and reran what I could. **Not given:** a second browser, people, a real device. I did not run `task check` or the whole of `task test:unit`, and did not open the forbidden files.
> - **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
> - **Scratch:** `<scratch>/critic-b`, with `m.mjs`, `n.mjs`, `shrink.png` and a copy of the repo. The worktree is still clean.
>
> To rerun the browser measures, from that folder: `CLAUDE_JOB_DIR=<job> systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 100 node m.mjs` (or `n.mjs`).
>
> No finding is blocking. Paths are under `<repo>/armorer/`.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **A pair in any box that shrinks to its content loses its proof, and `docs/web.md` warns of one case only.** `--claims` holds a `100%`, which has no meaning there. The proof falls to 192 px and the claim's column to 320, with no error. The page names only a flex row and gives `flex: 1`. In a flex **column** with `align-items: flex-start` that advice does nothing. The seven-line proof also stands 208 px left of the title. The old fixed column kept 512 px in all these boxes, so this is a regression. The design knew of the inline block ("What the old form got right"), but the page does not say it. **Fix:** put `inline-size: 100%` on `.result` in the page to copy. Tried: it restores 512 px in a flex row with no `flex: 1`, and in the flex column, at 896 and 1200 px, and changes nothing on the plain page. It does **not** mend a `fit-content` parent, so rewrite the bullet: "Give the box around `.result` a width of its own: in one as wide as its content the proof shrinks". Extend the flex test to the column. **Seen by:** `shrink.png` drawn again. | important, execution | `docs/web.md:334` (the formula) and the bullet "`.result` is as wide as the part it stands in". `m.mjs` at 1200 px, before → after: flex column, inline-block, fit-content, grid `justify-items: start` and float all go from 528/512 to 320/192. `n.mjs`: "flexcol with advised flex:1 192". `TestAPairInAFlexRowKeepsItsProofByTheRuleOfTheWebPage` draws the row alone | reproduced | a sentence in the page covering these boxes, or a run where the proof keeps 512 px |
> | 2 | **A program that reads no CSS is told how the margin grows, but not how the column of the claims does.** `docs/program.md` puts the claim beside its proof from 56 rem. It never says that the column is what the half line and the measure leave, between `page.names` and `page.claims`. That formula is only in the CSS of `docs/web.md`. The token says only "The most the column of claims takes". A program that takes 33 rem at 56 needs 33 + 0.875 + 32 = 65.875 rem, and has 53.75. Before this work the narrow file gave the right fixed answer, `page.names` 20 rem. So the change took a usable number away from this reader. **Fix:** one more sentence beside the margin's: "There the column of the claims is what `space.within` and `page.measure` leave of the page inside its margins, never under `page.names` nor over `page.claims`." Hold its names and widths in `TestAWebPageAndAProgramAreToldHowTheMarginGrows`. **Seen by:** reading the page. | important, execution | `docs/program.md:81-85`; `grep -n "claims\|column" docs/program.md` finds nothing. `tokens/space.tokens.json`, `page.claims` and `page.names`. The views hold no `page.*` either: `grep -c 'page\.' tokens/generated/armorer.views.json` gives 0 | verified for the text; the overflow is worked out, no program was drawn | a place a program is sent to that states the rule |
> | 3 | **Following the rule for "any other value" makes the page jump at 75 rem, the fault for which `--page-claims` was taken out of the query.** With `--page-measure: 40rem` inside the advised query, the claims go from 528 px at 1199 to 434 at 1200, and the text goes back from 597.9 to 504. With `--page-margin: 2rem` the margin grows to 55.9 px, then falls to 32. This breaks driver 2 of ADR 0160: "no margin smaller, while a window grows". The page names the jump only for the claims. **Fix:** say that a value of one's own for the measure or the margin steps at that width, and that a margin under 3.5 rem gets smaller there. Or give a margin a form that grows to its own end. **Seen by:** a sweep over 1199 and 1200 px. | minor, execution | `docs/web.md`, end of "Space and shape": "Any other value goes inside the query of a wide window". `m.mjs`, "own measure40 in query" and "own margin2 in query". `TestEachLengthOfYourOwnMovesTheColumnOfTheClaims` draws 75 rem alone, so it cannot see the jump | reproduced | the same widths with no step back |
> | 4 | **The changelog does not tell a product what to do with its own `--page-names`.** The old page advised `--page-names: 25rem` in the wide query. On the new page that line only raises the least, so the column is 528 px and not 400. The changelog says to take the column of `.result` again, but not to rename this override. The line "One more shows a product how to set a `--page-claims` of its own" does not say it replaces anything. **Fix:** add to the "Changed" entry: "A `--page-names` of your own that was for the claims becomes `--page-claims`, outside the query." | minor, execution | `CHANGELOG.md:215-218` and `:136`. `m.mjs`, "old override names25, new page": 528 px at 1200 and 1440 | reproduced; nothing is released, so few can meet it | a line of the changelog that says it |
> | 5 | **The refusal of a length that grows does not say where the fault is, and its text changes from run to run.** `grow` walks a Go map with no order, while `takeWidth` and `compare` beside it sort their keys. It also blames the growing length when a **width** is wrong: with the width in px it says `b.room grows by "1208px"`, and never names the width. The other refusals name the medium and the context. This falls short of principle 5: "every message says what failed and where". **Fix:** walk `slices.Sorted(maps.Keys(…))`, and put the medium, the context and the path of the wrong length in the message. Add a test with two contexts that are wrong in two ways. | minor, execution | `internal/css/values.go`, `grow` and `slopeOf`. In the scratch copy, two contexts at 11 and 22 px, 200 runs: 173 messages said "11px" and 27 "22px". The existing test puts one same value in both contexts, so it cannot see this | reproduced | 200 runs with one message |
>
> **The system rubric**
>
> | Criterion | Judgment |
> | --- | --- |
> | Fidelity | PASS on the page to copy |
> | Completeness | PASS for the page in its contexts and widths, by numbers; I looked at few renders myself |
> | Generativity | FAIL: findings 1 and 2 |
> | Accessibility | PASS for reflow at 320 px and text at 200%; NOT SEEN with people |
> | Behaviour | FAIL on finding 3; PASS for the smallest window and the largest text |
> | Words | FAIL on findings 1, 2 and 4 |
>
> By `crit.md` this is "ready with fixes": findings 1 and 2 stand, each with its fix.
>
> - **Runner-up:** the margin that grows from 20 rem to 43 px, then falls to 18 at 56 rem. It gives a tablet held upright 37 px of air at 768 instead of 18. The proof stays whole, and the fall comes where the whole page changes form anyway. It loses on one more public name and one more rule, not on what is seen, and ADR 0160 says so. The choice holds, and the air can be added later without breaking anything.
>
> **Right as it is**
> - **The numbers of ADR 0160 and the design.** The column is 334 px at 896, 430 at 1024 and 528 at 1155. The margin is 34 px at 1024 and 55.9 at 1199. The text jumps by 348 px at 896. The title has 512 px at 1024, for 654 before. All measured again and equal.
> - **The formula of the margin.** It is continuous at both ends: 18 px at 896, 55.875 at 1199, 56 at 1200.
> - **An iframe.** The page follows the frame's width: at 700, 896 and 1024 px in a 1440 window it draws as in a window of that size.
> - **Text at 200%.** Margin 36 px at 320 with nothing scrolling sideways; the form changes at 1792; margin 112 px at 2400.
> - **A scroll bar of 15 px.** The proof has 511 px at 896 and 512 from 900, as the ADR accepts.
> - **An old copy of the page with the new style sheet.** It does not break: the proof keeps 512 px, and the column stays at 320 from 1200 px, as the changelog warns.
> - **Readers of `window.stack`, the old `page.names` and the 36 rem measure.** I searched the whole repository outside the history. No reader is left, and `type.md`, `motion.md`, `slide.md` and `README.md` do not contradict the work.
> - **`docs/type.md` after the rebase.** Its 28 rem, its "count them as a wide one draws them" and its margin rule still hold.
> - **Generated files.** The style sheet, the views and the list of the roles come out byte for byte the same.
> - **Tests run by name.** The page to copy, the phone, the value of one's own, each length of one's own, the two sentences on the margin, the sum of the widths and the three on growth in `internal/css` are green.
> - **Counts in the docs.** 20 tokens in `space.tokens.json`, and the eleven widths of `.ai-docs/code/tokens/page.md`, are true.

### Rebuttal, to A

> One rebuttal round, on finding 4 alone (the title of Product and Brand on three lines from 1200 to about 1316 px). I reran your numbers and they hold: 198 px of ink against 134 before in Product at 1200, 72 at 1199. I reject it as a defect of this work, for this reason: the cost was put to the person who decides and accepted. ADR 0160, "Consequences": "In Product it has less from 1200 too, since the column of the claims takes 33 rem there, for 20"; and `.ai-docs/reports/reviews/2026-12-30-design-page-grid-and-margin.md`, finding 3, names the third line of this very title in this very band. By the precedence of the crit, a choice already taken is named as a decision and not counted as a defect, unless its context changed. In Brand nothing changed at 1200: it had three lines before.
>
> Answer in under 200 words: do you withdraw it, or can you show something seen in a render that the review and the ADR did not have in front of them when they accepted it? If you hold it, give the render, the place, and the one change you would make. Change nothing in the worktree.

### Rebuttal, the answer of A

> **Finding 4: withdrawn as a defect of this work.**
>
> I checked your sources:
>
> - Finding 3 of the review names this title and this band, 1200 to 1317 px. It records the render `product-1200-today-draft.png` as seen, "three whole lines, and nothing is cut", and says "The cost stays accepted".
> - My evidence is the same view with the same three lines. I have nothing they did not have in front of them.
> - I was also wrong to call it worse in Brand. `before-brand-1200.png` already has three lines, and it differs from after by 0 pixels.
>
> Count it as a decision already taken, not a defect. One precision for the record: ADR 0160 was decided by the manager session on the user's delegation. The precedence line of `/direzione-critica` speaks of "a choice of the user", so name it as delegated.
>
> My judgement of the picture stays, as a preference that holds nothing back: at 1200 in Product the title outweighs the claims. If the user ever reopens it, the change to try is `--page-claims: 25rem` on Product, drawn in `<scratch>/critic-a/c25-product-1200.png`. It costs the shared seam with Evidence.
>
> The verdict does not change: ready with fixes, now on findings 1 to 3 for this work, with 6 inherited. Nothing in the worktree was changed.
