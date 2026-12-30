<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critics of the claim beside its proof, word for word

The briefs and the replies of the two critics. The verdicts are in the report beside this folder. The paths of the computer are written `<repo>`, `<job>` and `<scratch>`, a folder that is not kept.

### Brief A

> You judge what is seen of one change of Armorer, the design system of Monad: how a claim, a measured value in large type, stands beside its proof, the lines that say how it was measured; and the whole page that README.md gives to copy. It entered the default branch as 81b372ec.
>
> Request as given: "a claim is never taller than its proof, nor wider than its column: it shrinks before it is cut", and a whole page to copy that shows it.
>
> Renders, in <scratch>/look/ (Chrome headless shell 159.0.8154.112, scale factor 1, light and context Evidence unless the name says otherwise; the number is the width of the window in px, look at each at 1:1; full page):
> - after-1440, after-1200, after-1000, after-390 and after-320 (phones), after-1440-dark, after-paper-1 (A4 at 96 px per inch, grounds printed): the page to copy, as built.
> - before-*: the same page at the commit before.
> - product-*, brand-*: the same page with data-context on <html>.
> - evidence-896, evidence-895: the two sides of the width where the pair stacks.
> - sheet-proofs: at 1440, the class of three lines beside a proof of one, two and four lines.
> - sheet-evidence, sheet-product: at 1440, the classes of two, three and four lines, with wide values.
> - widest-320, too-wide-1440, spacing-1440 and spacing-320 (the reader's own spacing of WCAG), text200-390 and text200-1440 (the text of the browser at 200%), forced-1440 (forced colours).
> - signed-boot-1440: the page of the design that the user signed, made again from its source, 1425 px wide. What is built is compared with it.
>
> Work from <repo>/armorer . Read CLAUDE.md first for the rules, then look, as your own rules say. The bar, after your first look: .ai-docs/crit.md, .ai-docs/craft.md, .ai-docs/agency.md, principles 19 to 21 of .ai-docs/principles.md, .ai-docs/topics/design.md, .ai-docs/topics/design/type.md, .ai-docs/topics/design/space.md, the brief .ai-docs/reports/briefs/2026-12-23-type-language.md and the route .ai-docs/reports/directions/2026-12-23-type-language.md. The level references are in ~/.local/share/armorer/references/, named in "Level references" of design.md: for this work type-distill-figure, type-gwern-design, type-atlassian-metric, type-owner-evidence.
> The rationale, only after your first look: "Text in a web page" and "A claim beside its proof" of README.md.
>
> Do not open: .ai-docs/reports/crits/2026-12-29-type-classes.md and its folder, .ai-docs/reports/reviews/2026-12-30-implementation-type-claims.md and its folder, .ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives and its files. Out of scope: the colours of lines, and the words about them.
>
> You can make more renders. <scratch>/bin/cases.mjs takes a JSON list of cases: see <scratch>/spec.json for its form and <scratch>/bin/spec.py for how it is made. Run it as: systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 60 nice node <scratch>/bin/cases.mjs <your spec.json> ; it writes to <scratch>/out/, so give your cases names that start with critA-. Never run anything longer than a minute, never two at once. The page is <scratch>/after/page.html: never change it; copy it beside itself under another name to try a fix.
>
> Question: find what is wrong. Each finding with evidence anyone can rerun. Your own time matters: be done in about ten minutes, at most eight findings, the gravest first.

### Reply A

> Given: the renders of `look/`, the scratch page, the bar, and the README rationale, which I opened only after my first look. Not given: Firefox, Safari, a device, a printed sheet or a screen reader. No author verdict was given, and I left `first-look.md` closed. The type brief, the type direction and `design.md` I read in part or by search, not whole.
>
> Order slip: I printed the source of the page and the claim's CSS in the same batch as the later renders, so the first look rests on the renders alone but was written down after the source was on screen.
>
> - **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
> - **First look:**
>   1. It says "7.34 s", large, with the method beside it at full reading size. The comparison that makes it "half the time" is a small table elsewhere.
>   2. It speaks to a technical reader who wants to check a number.
>   3. What sets it apart is a number exactly as tall as the three lines that prove it. On a wide window the pair floats in the middle, away from everything else on the page.
>
> Paths below are relative to `<scratch>/`. My renders are in `out/`; the specs are `<scratch>/critA.json` and `<scratch>/critA2.json`, run with `bin/cases.mjs`.
>
> | # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- | --- | --- |
> | A1 | **The page to copy drops the seam.** The title, table and command start at the left margin, while the claim floats 300 px in and its proof starts at a third place. The largest thing on the page lines up with nothing, and each page copied from this repeats it. ADR 0145 says that on a page that proves, the title and its text start on the seam. **Fix:** from 56 rem up, start `h1`, `table` and `pre` at `calc(var(--page-names) + var(--space-within))`, and give the title `max-width: var(--page-measure)`. **Cost:** the title takes two lines. | important | composition | `look/after-1440.png`, `after-1200.png`, `after-1000.png`, `after-paper-1.png`, against `look/signed-boot-1440.png` | Left edges at 1440: title, table and command 56; claim 355; proof 598. In the signed page, title, proof, table and command share one edge. Fix tried in `out/critA-fix2.png`, from 75 rem and with a 42 px gap: one edge at 626. | measured | A decision that this sample is a page "to read", not "to prove" |
> | A2 | **With text at 200% on a phone, the page is wider than the screen.** The table forces it to 482 px, so the reader scrolls sideways or sees it all shrunk. The project's target is text to 200% "with nothing lost", and a cut table must say that it is cut. I do not call it blocking because each value can still be reached. **Fix:** remove the end padding of the last column, and under 23 rem put each value under its row name. Not tried. | important | execution | `look/text200-390.png`, the table | `critA-200-390`: page width 482 in a 390 window. `critA-200-320`: also 482. `critA-200-390-notable`, with the table hidden: 390, so the table is the cause. | measured | A real phone at 200% with no sideways scroll |
> | A3 | **"In half the time" is only half proved.** 7.34 s has its sample, machine and conditions. The 15 s of the NixOS default has none, and nothing says it ran on the same machine. The type language says that two systems compared are two claims of one height, and the signed page draws them so. The sample teaches the opposite: a large winner and a footnoted rival. **Fix:** a second `.result`, "15 s", with the signed words "with the NixOS default, on the same machine. Median of 3 boots…", `--space-next` below the first. The table can then go, or hold other figures. | important | concept | `look/after-1440.png`, `after-390.png`: table row "NixOS default" | Read in the page; compare "7.34 s" and "15 s" in `look/signed-boot-1440.png`. Principle: `.ai-docs/topics/design/type.md`, "The route". | seen | The conditions of the 15 s stated anywhere on the page |
> | A4 | **"Never taller than its proof" is false under 75 rem for a proof of one line.** The claim stays at 58 px, hangs under its line and is taller than it. At 1440 the same markup shrinks to 18.7 px. README says without limit that beside fewer lines the claim shrinks. It also forbids a claim with a one-line proof, but nothing refuses one, so the author sees a harmless page on a computer and the fault on a tablet or a phone. **Fix:** from 56 to 75 rem, where the box still has a height, use the `100cqh` formula of the wide window, capped at 3.625 rem. On a phone, say in that README sentence that the claim does not shrink. | important | execution | `out/critA-one-1000.png`, `critA-one-390`, `critA-one-1440` | Claim and proof heights: at 1000, 40.6 and 28 px; at 390, 40.6 and 28; at 1440, 13.1 and 28. With two lines at 1000 it holds: 40.6 and 56. | measured | A render at 1000 px, one-line proof, with the claim at most 28 px tall |
> | A5 | **Without `text-fit`, the idea is lost even for a short value.** README says this is the case in Firefox and Safari. "7.34 s" fits its column easily, yet it is cut to 71 px in Evidence and 43 px in Product, because the fallback assumes 12 characters. In Product the claim is then smaller than the 58 px title and shares neither edge of its proof. The limit is written in README, and `type.md` leaves its confirmation to the user. **Fix:** let the page give the width of its value, as `100cqi / var(--claim-width, 7.4)`, so that a short value keeps its step. | important | execution | `out/critA-nofit-product.png`, `out/critA-nofit-1440.png` | Simulated in Chrome with `after/critA-nofit.html`, which removes `text-fit` and turns the fallback on. Claim height against a proof of 84: 49.9 in Evidence, 30.3 in Product. | measured in simulation; inferred for the real browsers | The page in Firefox or Safari with the claim at 98 px |
> | A6 | **The unit stands nearer to the proof than to its number.** At 98 px the word space is wider than the gap to the text, so the "s" drifts toward "with monados". The signed page has it the other way round. The half line is a decision in force (ADR 0145), so this goes to the user. **Fix:** a wider column gap for claims of three and four lines, one line (28 px) at least; or a narrower space before the unit, which the user has already removed once. | minor | composition | `look/after-1440.png`, between "4", "s" and "with"; stronger in `sheet-evidence.png`, third row | Ink gaps by `python3 -I <scratch>/ink.py`: built, 27 px inside the claim and 18 to the proof; signed, 24 and 46. | measured | Readers who see no drift at the size of use |
> | A7 | **The reader's own paragraph spacing pulls the claim off its proof on a phone.** The claim is a `<p>`, so a spacing of 2 em is counted on 58 px, and the pair looks like two unrelated things. **Fix:** make the claim a `<div>` in the page to copy. README already allows any block element. | minor | execution | `look/spacing-320.png`, between "7.34 s" and "with monados" | `critA-space320`: 130 px from claim to proof. `critA-space320-div`: 14 px, as designed. | measured | A reader's tool that also spaces `div` |
> | A8 | **The figures of the table do not line up.** "7.34 s" and "15 s" start at the left, so the 7 stands over the 1 and the sizes cannot be compared by eye. The signed table sets its figures at the end. **Fix:** `text-align: end` on the `.type-data` cells and on their column head. | minor | execution | `look/after-1440.png`, second column | Seen; `craft.md`, "numbers align on their decimal point". End alignment is tried in `out/critA-fix2.png`: the units line up, but the decimals do not, since the precision differs. | seen | A rule in force that starts figures at the left |
>
> - **Character:** the number is cut to the exact height of its proof, first line to last, and the proof is at full reading size in full ink. There is no box, rule or accent. Each fix must keep that shared top and bottom edge at 1440.
> - **Against the level references:** the pair alone holds beside `type-atlassian-metric`, and ties a number to its method better. The whole page stays behind `type-distill-figure` and `type-gwern-design`, where the text hangs on clear columns. It is correct but ordinary until A1 and A3 are fixed.
> - **Runner-up:** I was given no second option. The strongest alternative is the stacked form at every width, all at the margin. It has one edge, no jump at 896 px, no empty left half, and it already works at 390. It loses the equal height, which is the idea, so I would not take it.
> - **Right as it is:**
>   - Three-line proof at 1440: the claim shares its first and last line.
>   - Two-line proof beside the three-line class: the claim shrinks to fit (`sheet-proofs.png`).
>   - Wide values: "+1,234 MiB/s" at 320 px and "+123,456.7 MiB/s" at 1440 shrink, on one line and uncut.
>   - 896 to 895 px: the pair stacks cleanly, with the claim at the same size.
>   - Phone at default text: claim and whole proof are in one view at 390 and 320. The page before was laid out 980 px wide there.
>   - Reader's spacing at 1440: nothing is cut or overlaps.
>   - Dark and Brand: same composition, nothing lost. I did not compute contrast.
>   - Forced colours: all text is present, but the render looks the same as the normal one, so it proves little about a real contrast theme.

### Brief B

> You judge the system side of one change of Armorer, the design system of Monad: 81b372ec, "keep a claim whole beside its proof". Its diff: git diff 81b372ec^ 81b372ec -- . ':!.ai-docs/reports' , run from <repo>/armorer . A claim is a measured value in large type; its proof is the lines of text beside it.
>
> Request as given: "a claim is never taller than its proof, nor wider than its column: it shrinks before it is cut"; and README.md gives a whole page to copy that shows it, with its rules in "Text in a web page" and "A claim beside its proof".
>
> Read first, in this order: CLAUDE.md, the docs of the paths (.ai-docs/code/internal/css.md, .ai-docs/code/internal/browser.md, .ai-docs/code/tokens/tests.md, .ai-docs/topics/design/type.md), and write for yourself what they say the change does; then the code, and find where it does otherwise. The bar: the system rubric and "Gravity and the verdict" of .ai-docs/crit.md, .ai-docs/craft.md, .ai-docs/principles.md, .claude/skills/revisiona/checklist.md, .ai-docs/topics/design.md ("What is supported", "Accessibility target"), and the ADRs 0083, 0090, 0101, 0133, 0134 in .ai-docs/decisions/.
>
> What matters most: a person who has only the package and copies the page of README.md, then changes its words, its value, its class, its context, its number of claims. Take each sentence of "A claim beside its proof" as a promise, and try to break it in a browser. Try also: two claims compared, one under the other; an older layout of a product around it (flex, a table, a list, a figure); a phone; paper; dark; the text at 200%; the reader's own spacing; a browser without text-fit.
>
> Renders are in <scratch>/look/ (Chrome headless shell 159.0.8154.112; the number is the width of the window; before-* is the commit before; signed-boot-1440 is the page of the design that the user signed). To make more: <scratch>/bin/cases.mjs takes a JSON list of cases, see <scratch>/spec.json for its form and <scratch>/bin/spec.py for how it is made; it prints measures and writes to <scratch>/out/. Run it as: systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 60 nice node <scratch>/bin/cases.mjs <your spec.json> ; give your cases names that start with critB-, and keep your own files in <scratch>/critb/. The package of the change is <scratch>/after/, the one before it <scratch>/before/: never change their files; add a page under another name beside page.html.
>
> Do not open: .ai-docs/reports/crits/2026-12-29-type-classes.md and its folder, .ai-docs/reports/reviews/2026-12-30-implementation-type-claims.md and its folder, .ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives and its files. Out of scope: the colours of lines, and the words about them. Never run the whole test suite, nor anything longer than a minute, nor two browsers at once; change nothing in the working tree.
>
> Question: find what is wrong. Each finding with evidence anyone can rerun: a command and its output, or a render and the place in it. Give gravity by .ai-docs/crit.md, and for each finding its fix in one line. Be done in about ten minutes, at most eight findings, the gravest first; then one line for each promise you tried to break and could not.

### Reply B

> - Given: brief b.md, the diff of 81b372ec, the package before and after, the renders and the bar. Not given: any verdict of the author. I did not open the excluded reports. I read ADRs 0101 and 0134, the README sections, the generated CSS and the claim test in full. Of the docs of the paths I read only the parts on claims. ADRs 0083, 0090 and 0133, craft.md, principles.md and the checklist I opened but did not read whole, so do not count this as a check against them. I drew nothing on paper or in dark myself.
> - Tools: Read, Bash, WebSearch (not used), SubagentHandback.
> - To rerun, with `R=<scratch>` and `CLAUDE_JOB_DIR=<job>` exported: `node $R/bin/cases.mjs $R/critb/s1.json`, inside the `systemd-run` line of the brief. `s3.json` holds the trial of the B1 fix. `node $R/critb/nofit/cases.mjs $R/critb/s2.json` is the same with `text-fit` turned off. Renders are `$R/out/critB-<name>.png`. Heights are of the letters: `claimH` against `proofInk`.
>
> Every finding is of kind composition or execution, seen in the pinned Chrome 159. Unless a row says otherwise, the window is 1440 px.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | B1 | **A parent that stretches `.result` breaks "never taller than the lines that prove it".** `100cqh` measures the row, not the proof. If the page's own layout makes the row taller, the claim grows past its proof and slides under it. Two ordinary layouts do it: `body { display: grid; min-height: 100vh }`, and a flex row beside a taller navigation. README warns only of `align-items` on `.result`, never of the parent. **Fix:** add `align-content: start; align-self: start` to `.result`, and draw a stretched parent in `claim_test.go`. | important | `critB-bodygrid-2lines`: claim 68.6 px beside 41.1 px of proof, its top 35 px under the top of the proof box and its foot 48 px under the last line box (render: centre of the page). `critB-flexnav2`: the same 68.6 against 41.1. With the right class and three lines the claim still leaves its lines: `critB-bodygrid` has the claim top at 270.8 and the proof top at 224.8. With the fix (`critB-fix-grid2`), 41.1 against 41.1. `critB-fix-grid` and `critB-fix-flex` are aligned again. | reproduced, and the fix tried | the same cases giving `claimH <= proofInk` on the shipped page |
> | B2 | **In an article or a card the proof is crushed to a strip, and README does not say how much room a pair needs.** The column of the claim is fixed (`--page-names`, 33rem). The proof is `minmax(0, ...)`, and the fold asks the window, not the room. In a wide window, a column of 45rem or less, a common article width, destroys the proof, which should be the easy part to read. ADR 0145, by the "Window classes" row of `design.md`, already decided that a part changes form by the room it gets. **Fix:** fold on the room, with a container query on a wrapper of `.result`. Until then, write in README the least width of the parent. | important | Parent of 45rem: proof 178 px wide, 8 lines. 40rem: 98 px, 16 lines (render `critB-article40`, one or two words a line). 36rem: 34 px, 43 lines. At a window of 1000 px in a 36rem card: 242 px, 6 lines. README.md:433 and 438-440. | reproduced | a sentence of README that gives the least width, or a render at 40rem with a readable proof |
> | B3 | **Two compared claims come out at two sizes, and README instructs it.** The signed route says "two systems compared are two claims of one height" (`.ai-docs/topics/design/type.md:55`). README.md:525 says "Of two claims compared each has the class of its own proof". With proofs of 3 and 2 lines the first system is drawn 1.7 times as large as the second, for no reason in the data: the size says something false about the comparison. README shows no pair to copy. **Fix:** say that two compared claims take one class, that of the shorter proof, and show the pair. If the user prefers sizes that differ, change the signed line on their yes. | important | `critB-two`: "7.34 s" at 98 px over "15 s" at 58.7 px. `critB-two4v3`: 98 px over 138 px, so the slower system is the larger. In `signed-boot-1440` both are equal, beside 4 lines each. | reproduced | a later signed decision that lets a compared pair differ |
> | B4 | **A margin on the proof counts as its lines.** The row includes the margin of the `<p>`. An older product with `p { margin-block: 1em }` in no layer beats the page's reset, and the claim passes its proof. So does a reader's paragraph spacing. The suite's "spacing of a reader" sets letters, words and lines, but no space after paragraphs (`claim_test.go:26`), so its 12 runs cannot see this. It shows where a claim has fewer lines than its number, the case README promises will shrink. **Fix:** put the proof in a wrapper that carries no margin into the row, or state "no margin on the claim or the proof" in README. Add `margin-block-end: 2em` to `spaced`. | important | `critB-pmargin`, `.type-claim-4` on two lines: claim 77.1 px, proof 41.1. `critB-readerpar`: claim 96.6 px, proof 67.1, its foot 15 px under the last line box (render). | reproduced | the suite staying green with that margin in `spaced` |
> | B5 | **A second paragraph of proof falls under the claim, at the far left.** `.result` places its children by order, so a third child lands in the column of the claim. There it reads as a caption of the page, and its lines are not counted. README never says that the proof is one element. Changing the words is the first thing a copier does. **Fix:** say "the proof is one element; wrap two paragraphs in a `<div>`". | minor | `critB-twopar`: the second paragraph starts at x = 56, the proof at x = 598. In a `<div>` (`critB-proofdiv`) it stays in its column. | reproduced | a sentence of README that says it |
> | B6 | **Two pairs in one `.result` get two proof widths in a narrow window.** The 28rem limit is on `.result > :last-child`, so only the last proof has it, while README.md:518-519 promises it for the proof. **Fix:** select every proof, `.result > :not(.value)`, or say "one pair in each `.result`". | minor | `critB-twoinone-1000`: proofs 576 px and 448 px wide, one over the other. | reproduced | README saying one pair in each `.result` |
>
> - By the system rubric:
>   - Fidelity: FAIL (B3).
>   - Generativity: FAIL (B1, B2).
>   - Behaviour: FAIL (B4).
>   - Completeness: NOT SEEN for a compared pair on paper and in dark; a render of each would show it.
>   - Accessibility: NOT SEEN for the reader's space between paragraphs, which no test draws.
>   - Words: NOT SEEN, since I did not judge the copy against the voice.
> - Verdict on the system side: ready with fixes. Nothing here is blocking: no value was cut or lost in any case I drew.
> - Runner-up: the status quo size, the step alone, with a check that refuses a class with more lines than its proof. It does not depend on the height of a row, so B1 and B4 cannot change its size, and a wrong class is refused instead of quietly shrunk. It loses because that check is not built, and it cannot see a reader's enlarged text or a value wider than its column. The measured box is the better choice, but it must measure the proof and not the row.
> - Not seen: real Firefox and Safari. I tried the Firefox 158 of this machine, but its snap could not open a scratch profile, so "at the most 71 px" is proved only in Chrome with `text-fit` off.
>
> Right as it is, tried and not broken:
> - A claim beside fewer lines than its number shrinks to them when nothing stretches the row or adds a margin: 41.1 against 41.1 px (`critB-two`).
> - Never wider than its column: "+1,234 MiB/s" fits at 320 px, even inside a `<figure>` with its own margins (204 px of column), with no sideways scroll.
> - No `text-fit`: 71.4 px in Evidence and 43.2 in Product, as README says. "+1,234 MiB/s" stays on one line at 320 px, with the reader's letter and word spacing too.
> - A value longer than the rule, "+123,456.7 MiB/s", with no `text-fit` in Product: still on one line and inside its column.
> - Phone at 390 px: page as wide as the screen, claim over its proof, both in one view.
> - A `<figure>`, a table cell and a centred flex column around the pair, with room enough: size and alignment hold.
> - A `<span>` for the unit inside the claim: nothing is cut and the height holds.
> - Two separate `.result`, one under the other: both claims end on the same axis, and nothing overlaps.
> - A proof with more lines than the number: the claim stays small and centred, as README says.
>
> I changed nothing in the working tree. My files are in `<scratch>/critb/`, and my renders are `<scratch>/out/critB-*.png`.
