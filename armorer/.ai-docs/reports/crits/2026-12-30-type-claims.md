<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the type claims, 2026-12-30

- Skill: /direzione-critica
- Commit: `81b372ec`, on the default branch, against `bc233feb` before it.
- The work: the claim that is measured on its proof, and the whole page to copy, as `.ai-docs/reports/reviews/2026-12-30-implementation-type-claims.md` built them. What `.ai-docs/reports/crits/2026-12-29-type-classes.md` judged is not judged again.
- Parts: `2026-12-30-type-claims/critique.md`, the briefs and the replies word for word; `2026-12-30-type-claims/source/page-fixed.html`, the page with every fix of the list below, and `claims.css` beside it, the rules of the style sheet that finding 15 changes.
- The page is moving from `README.md` to `docs/web.md`, in another work. So each fix gives the words of today and the words that should be, never a line.

Words used here. *A claim*: a measured value in large type, as "7.34 s". *Its proof*: the lines beside it. *The seam*: the line where claims end and all that is read starts (ADR 0082). *Signed*: the page of the boot benchmark that the user signed, `2026-12-29-type-classes/signed-boot-1440.png` in this folder. *The reader's own spacing*: more space between letters, words, lines and paragraphs, set by who needs it (WCAG 2.2, 1.4.12).

## Verdict

- **Ready with fixes.** Nothing blocks. The claim does what was asked: in every view drawn it is whole, and beside its proof it has the right height.
- The page around it does not. Eight important findings stand, each with a fix that was tried. No question is left open.
- Level: full, since what a claim asks of the box around it is a one-way door from 1.0.0. First crit of this work.

## First look

Written on the renders, before the report of the author. The CSS and the text of the section had been seen, since the page lives in them.

- What it says: one value, 7.34 s, and exactly how it was measured, side by side; then the table it comes from, and the command that measures it again.
- To whom: a technical reader who checks before believing.
- What makes it different: the number is as tall as the three lines that prove it, top to top and foot to foot, in one ink, with no box and no colour. A phone keeps the pair whole, one over the other.
- What disturbed it: at 1440 px the pair floats. Title, table and command hang from the left edge; the claim starts 300 px further in, on a line that nothing else touches. At 1000 px the number no longer fills its three lines, and the hole stays. At 320 px the table breaks two of its names.

Critic A, alone: "On a wide window the pair floats in the middle, away from everything else on the page."

## Against the references

- **A figure or result.** The pair is above `type-atlassian-metric`, whose "93%" says nothing of how it was measured.
- **A page that proves.** The page is behind `type-distill-figure`, where text and figures share clear columns, and behind the signed page. It is correct and ordinary. What raises it is findings 1 and 2: with them it is the signed page again (`page-1440.png`, below).

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong at the pair, `page-1440.png`, above: the height says "this much is proved". Weak from 896 to 1199 px, where it is lost (finding 15). |
| Distinctiveness | The pair is Monad's own. The rest of the page could be anybody's. |
| Specificity | The pair passes the swap test. The page passes it once the comparison is proved (finding 2). |
| Fit | Right: sober, exact, nothing to sell. |
| Simplicity | Nothing to take out. |
| Coherence | Broken: three left edges in one page, 56, 355 and 598 px (finding 1). |
| Craft | Holds in sizes, faces and inks. Fails in the column of figures (finding 9). |

Of the defaults, none was found.

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | The page leaves the seam of ADR 0145 (finding 1); two claims compared may have two sizes, against the signed route (finding 6). The sizes, faces and inks are those of the tokens. |
| Completeness | PASS | Light, dark, Evidence, Product, Brand, 320 to 1920 px, 200%, paper, forced colours, and Firefox 158. |
| Generativity | FAIL | In a layout of the product around it the pair breaks (findings 3, 4, 5, 10, 11). |
| Accessibility | FAIL | On a phone with the text at 200% the page is 482 px wide in 390 (finding 7). Nothing is lost. A screen reader: NOT SEEN; in the tree of Chrome the table keeps its rows, heads and cells once stacked. |
| Behaviour | FAIL | The reader's own spacing between paragraphs (finding 4). Longest value, smallest window: PASS. Keyboard and motion: NOT APPLICABLE. |
| Words | FAIL | One sentence contradicts what was signed (6), one promises more than the sheet does (8), and the first thing to do comes fifth (14). |

## Findings

Every fix is in `source/page-fixed.html`, drawn in 224 views: 16 windows from 320 to 1920 px, the text at 100% and 200%, and seven cases (as it is, a parent that stretches, a margin on each `<p>`, the reader's own spacing, Product, the widest value, a proof of two lines). **2 faults, for 35 of the page of today.** All are a page wider than its window. The 2 left are at 320 px with the text at 200%, and with the reader's spacing or a stretched grid on top of it. A proof of one line was drawn apart, since the text forbids it. Finding 15 also changes the style sheet: with `source/claims.css` on top, the same 224 views have the same 2 faults.

No fix touches the character: none makes a claim smaller beside the proof it is named for.

### Important

1. **The page to copy leaves the seam.** Composition; the author of this crit, A1. `page-1440.png`, above: title, table and command start at 56 px, the proof at 598. ADR 0145 says of a page that proves that "the title and its text start on it"; `space.tokens.json` says of what is read that it "starts on the seam"; the signed page has one edge. It was so before `81b372ec` too. Each page copied from it repeats the fault.
   - Rule, today: none. To be, before `.result`: `h1, table, pre { margin-inline-start: calc(var(--page-names) + var(--space-within)); }`, and under 56 rem `h1, table, pre { margin-inline-start: 0; }`.
   - Words to add: "On a page that proves, all that is read starts on one line: the title, the proof, the table, the command. Only the claim stands before it."
   - Seen in: `page-1440.png`, below; `paper.png`, on the right.
2. **"In half the time" is half proved.** Concept; A3. `page-1440.png`, above, the last row of the table: 7.34 s has its sample, its machine and its conditions, and 15 s has none. The route says "two systems compared are two claims of one height", and the signed page draws both.
   - Markup, today: one `.result`. To be: a second one after it, "15 s", with "with the NixOS default, on the same machine. Median of 3 boots. In both, GRUB is not started: its menu would wait 2 seconds more." The facts are those of `../monados/docs/benchmarks/boot.md` and of the signed page.
   - Rule to add: `.result + .result { margin-block-start: calc(var(--space-next) - var(--space-group)); }`, one line between two results.
   - The table then says the two values again. It stays, as the example of a table.
3. **An element that stretches the pair makes the claim taller than its proof.** Execution; B1. `around-1440.png`, the first piece, with `body { display: grid; min-height: 100vh }`: 68.6 px beside 41.1 px of letters, and lower than its proof. The box measures the row, not the proof.
   - Rule, today: `.result` has `display`, `grid-template-columns` and `gap`. To be: also `align-content: start;` and `align-self: start;`.
   - Words, today: "`.value` is as tall as its row, by `container-type: size`, so `.result` takes no `align-items`". To be, after that sentence and the one it starts: "It starts at the top, by `align-content` and `align-self`: stretched by the element around it, the row would be taller than the proof, and so would the claim."
   - Test: the pair in that body.
4. **A margin on the proof counts as lines of it, and one on the claim parts the two.** Execution; B4, A7, and the author for the second half. `around-1440.png`, the second piece, with `p { margin-block: 1em }` of a product, which wins over the reset: 68.6 px beside 41.1, down to the head of the table. With the reader's own spacing at 320 px the claim stands 128 px over its proof, for 14.
   - Markup, today: the claim and its proof are each a `<p>`. To be: each a `<div>`, and the rule `.result > *, .value > * { margin: 0; }`.
   - Rule, today: `p, li, dd, td { text-wrap-style: pretty; }`. To be: `p, li, dd, td, .result > :not(.value) { text-wrap-style: pretty; }`.
   - Words, today: "The claim is a `<p>`, or another element that is a block: a `<strong>` stands lower than its proof, and may cover it." To be: "The claim and its proof are each a `<div>` with no margin: a margin would count as lines of the proof, and a reader may set one on each `<p>`. A `<strong>` stands lower than its proof, and may cover it."
   - Test: `spaced`, the reader's own spacing in `tokens/claim_test.go`, takes the space between paragraphs too, `p { margin-block-end: 2em }`.
5. **In an article or a card the proof is crushed.** Composition; B2. `around-1440.png`, the last piece: with 40 rem of room the proof is a strip of 98 px on 16 lines. The columns ask the window, not the room. ADR 0145 has decided that a part changes form by the room it gets; it is not built.
   - **To decide, answered.** Words now, or a container query in the page now? Recommended: words now, and the form with ADR 0145. The session `manager-sessioni-claude` on the user's delegation, 2026-12-30: **as recommended.**
   - Words to add: "The pair wants 66 rem of room, and 53 in Product. In a part of the page that has less, as an article or a card, set `--page-names: 20rem` on that part, down to 53 rem. Under 53 write there the two rules of the narrow window, one over the other, and take `.type-claim-2`." Tried at 66, 53 and 40 rem.
6. **Two claims compared may come out at two sizes, and the text asks for it.** Execution; B3. `pair-1440.png`, above: "7.34 s" at 98 px over "15 s" at 58, for the lines of their proofs and not for the values. **This corrects our own sentence, and is no new choice:** the user signed "two systems compared are two claims of one height" (ADR 0032), and the check of ADR 0101 refuses "two claims of one pair with two sizes". The sentence came from finding 10 of the crit of 2026-12-29.
   - Words, today: "Of two claims compared each has the class of its own proof. Take a class whose column holds the value, too: a wider one shrinks, and is then smaller than another claim of its class." To be: "Two claims compared have one size: both take the class of the shorter proof. Take a class whose column holds both values, too: a wider one shrinks, and is then smaller than the other."
   - Answered by the same session, the same day: **yes.**
7. **On a phone with the text at 200% the page is wider than the screen.** Execution; A2, and the author at 320 px. `phone-text-200.png`, on the left: 482 px in 390, for a table of two columns. `phone.png`, on the left: at 320 px it breaks "NixOS default" and "Passphrase after". The text on the space already says it: "Under 23 rem, `window.stack`, a value stands over the next one and not beside it". The page does not do it.
   - Rule to add: `@media screen and (width < 23rem) { tr { display: grid; padding-block: var(--space-read-row); } td, th { padding-block: 0; } td.type-data, th.figures { text-align: start; } }`.
   - Test: the page on an emulated phone, with the text at 200%, is as wide as the screen.
   - Seen in: `phone-text-200.png` and `phone.png`, on the right.

### Minor

8. **"Beside fewer lines than its number" the claim shrinks only from 75 rem.** Execution; A4, important for the critic. `claim-1000.png`, the last piece: 40.6 px beside one line of 28. Minor here, since the text gives no claim to a proof of one line, and beside two the size holds. Finding 15 closes it from 56 rem, and the words of 14 say it.
9. **The figures of the table start at the left,** so 7.34 looks longer than 15. Execution; the author, A8. The signed table ends them.
   - Rule to add: `td.type-data, th.figures { text-align: end; }`, with `class="type-label figures"` on the head of that column.
10. **A second paragraph of proof falls under the claim.** Execution; B5. `pair-1440.png`, below.
    - Words to add: "The proof is one element: two paragraphs go inside its `<div>`."
11. **Of two pairs in one `.result` only the last proof has the 28 rem.** Execution; B6.
    - Rule, today: `.result > :last-child { max-width: 28rem; }`. To be: `.result > :not(.value)` in its place, with the widths of finding 15.
12. **Past 90 rem the page stays at the left,** where `--page-widest` is "the widest that the page grows". Composition; the author, at 1920 px.
    - Rule, today: `@media screen { body { padding: var(--page-margin); } }`. To be: `@media screen { body { box-sizing: border-box; margin-inline: auto; max-width: var(--page-widest); padding: var(--page-margin); } }`.
13. **A number may part from its unit at the end of a line,** as "3 / boots" in `pair-1440.png`, above. Execution; the author. To be: `&nbsp;` in "7.34 s", "15 s", "3 boots" and "2 seconds".
14. **What to do first comes fifth.** Execution, words; the author.
    - Today: "A claim, a measured value in large type, is never taller than the lines that prove it, and never cut. Its class measures the box around it, `.value` in the page above: beside fewer lines than its number, or in a narrower column, the claim shrinks. Copy the rules of `.result` and of `.value` whole:"
    - To be: "A claim, a measured value in large type, is never taller than the lines that prove it, and never cut. Count the lines of its proof, as a wide window draws them, and take the class of that number. The class also measures the box around the claim, `.value` in the page above: in a narrower column the claim shrinks, and from 56 rem it shrinks beside fewer lines too. Copy the rules of `.result` and of `.value` whole:"
    - Then the item "The number of a class is the lines of its proof in a wide window. Count them as the page draws them, and again after a translation: beside more lines…" starts at "Count the lines again after a translation: beside more lines…".

### The three points that were open

This crit had left three points to the user. On 2026-12-30 the user left them to the session `manager-sessioni-claude`, in the words it reports, "decidi tu i tre punti" ("you decide the three points"). It decided the same day, on that delegation.

15. **From 56 to 75 rem a claim stands beside its proof and is not as tall.** Important, concept; the author, A4. `claim-1000.png`, the first piece: 40.6 px beside 69.1 of letters; at 1200 px it jumps to 68.6. **Decided: build it.** The one step of 58 px under 75 rem (ADR 0096) was there because a wide value broke in two lines. Since ADR 0134 it shrinks, so the reason is gone.
    - Style sheet, today, under 75 rem, for the three classes: `clamp(1em, (1lh + 1cap) / 0.7, 3.625rem)` and `letter-spacing: -0.01em`. To be: those only under 56 rem, `window.seam`. From 56 rem the rules of the wide window, `clamp(1em, (100cqh - 1lh + 1cap) / 0.7, <step>)`:

      | Class | Lines | Step | Letter spacing |
      | --- | --- | --- | --- |
      | `.type-claim-2` | 2 | 3.625rem, 58 px | -0.01em |
      | `.type-claim-3` | 3 | 6.125rem, 98 px | -0.02em |
      | `.type-claim-4` | 4 | 8.625rem, 138 px | -0.02em |

    - Rule of the page, today: `@media screen and (width < 75rem) { .result > :last-child { max-width: 28rem; } }`. To be: `@media screen and (width < 75rem) { .result > :not(.value) { max-width: 32rem; } }` and then `@media screen and (width < 56rem) { .result > :not(.value) { max-width: 28rem; } }`. With 28 rem a proof of four lines took five there, and the claim was short of it. 32 rem is the measure of the wide window, so the lines are the ones that were counted.
    - Words, today: "In a wide window a claim that does not shrink shares the first line and the last of its proof. In a narrow one, and on paper, it has one size, less than three lines, and in a narrow one its proof is at most 28 rem wide, so that it keeps two." To be: "From 56 rem a claim that does not shrink shares the first line and the last of its proof, whose lines are as wide as in a wide window. Under 56 rem, and on paper, it has one size, less than three lines; under 56 rem its proof is at most 28 rem wide, so that it keeps two."
    - `space.tokens.json`: "and a claim of three or four lines at its full size" goes from the description of `window.wide` to that of `window.seam`.
    - Test: `tokens/claim_test.go` takes a width between the two, where each class is as tall as its lines; "at most 28 rem" holds only under 56.
    - ADR 0159, written with the code. It changes one line of ADR 0096, "A window under 75 rem has one step, 58 px", to 56 rem. It says what the views in JSON give for `narrow`, one size today for both forms.
    - Tried at 896, 1000 and 1199 px, "7.34 s" beside 2, 3 and 4 lines: 40.6, 68.6 and 94.8 px beside 41.1, 69.1 and 97.1. "+1,234 MiB/s" beside three lines: whole, 44.6 px, for 40.6 today. In Firefox 158 nothing changes, 43 px.
    - Seen in: `claim-1000.png`, the second piece. The character gains.

- **B. In a browser without `text-fit` a short value is smaller than its room.** Closed, no fix. `firefox-1440.png`, Firefox 158: "7.34 s" was 98 px before `81b372ec`, and is 71 now, and 43 in Product. A property that says how wide the value is, `--claim-width`, was tried and gives 98 again. **Decided: no property.** The claim is whole and right, only smaller, and the fault goes away by itself when those browsers have `text-fit`. The property would be a public name for ever, and a number written by hand, which breaks the value over the text around it when it is too small. This confirms the limit of ADR 0134.
- **C. At 98 px the unit is nearer to the proof than to its number.** Closed, no fix; A6. `page-1440.png`: 26 px between "7.34" and "s", 16 between "s" and the proof. **Decided: it stays as signed.** The user took the narrow space away on 2026-12-24. A whole line in place of the half would give about 30 px against 26, for a seam moved in every page and a change to ADR 0083. The size and the weight hold the number and its unit together, and the proof shares neither.

For who builds, in `.ai-docs/`: "The user also confirms that, in a browser without `text-fit`…" leaves the open points of `topics/design/type.md`, and ADR 0134 says that its limit is confirmed; "On a narrow window" there, and in ADR 0101, "where the proof stands under the claim", means under 56 rem.

## Character

What must survive the fixes: the number exactly as tall as its proof, first line to last; the proof at full reading size, in full ink; no box, no line, no colour. Finding 6 is the one to watch: with the class of the shorter proof, a claim beside a longer one stands centred and shares neither edge. When both proofs can truly say as much, as here, both claims keep it.

## Before and after

| Where | Improved by `81b372ec` | Worsened by it |
| --- | --- | --- |
| A phone | The page is as wide as the screen; before it was laid out at 980 px and shrunk | Nothing |
| A wide value | "+1,234 MiB/s" stays whole on one line, in its column; before, it broke in two | Nothing |
| A proof of two lines beside the class of three | 41.1 px beside 41.1; before, 68.6 | Nothing |
| The page as it is, 1440 px, light, dark and on paper | The same, pixel by pixel | Nothing |
| The same page at 1000 px | The proof fills its three lines; before, the third was "not started." alone | Nothing |
| Firefox 158 | A wide value no longer breaks in two lines | A short value: 98 to 71 px, 98 to 43 in Product, 58 to 43 at 1000 px (closed point B) |

The character held in Chrome. In Firefox it is weaker than before.

With the fixes: `page-1440.png` and `paper.png`, today and fixed; `phone.png` and `phone-text-200.png`, the same; `fixed-1440-dark.png`.

## Independent critique

- Level: full, because what a claim asks of the box around it is a one-way door from 1.0.0.
- Critics: `.claude/agents/critic-visivo.md`, A, with the creative rubric and the craft; `.claude/agents/critic.md`, B, with the system rubric, the promises of the text and the tests.
- Count A: 8 findings: 6 accepted, 0 rejected, 2 to decide, answered; 0 withdrawn. Cost: 136,569 tokens, 2.1 minutes.
- Count B: 6 findings: 4 accepted, 0 rejected, 2 to decide, answered; 0 withdrawn. Cost: 98,543 tokens, 3.1 minutes.
- Author: findings 1, 9, 12, 13 and 14, finding 15 and point B, and the break at 320 px of finding 7 were written before either reply arrived. The two critics alone found 2, 3, 4, 5, 6, 10 and 11, and point C.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | the edges read, 56 and 598; drawn on the seam | `held:` `.ai-docs/crit.md`, "Design QA of what is built": nobody laid the page beside the signed one |
| A2 | Accepted: finding 7 | run again: 482 in 390; 390 with the rule | `held:` `.claude/skills/revisiona/checklist.md`, "Text scales to the largest size", held yesterday for the same class: the next rung is the test of finding 7 |
| A3 | Accepted: finding 2 | the page and `boot.md`, read | `held:` `.ai-docs/craft.md`, "Data": "names what was measured, what it compares and the condition that makes the result true" |
| A4 | Accepted: findings 8 and 15 | run again: 40.6 beside 28 | `held:` ADR 0101, which gives a proof of one line no claim |
| A5 | To decide, answered: point B, no fix | drawn in Firefox 158, before and after | `held:` ADR 0134, which says it and had not seen it |
| A6 | To decide, answered: point C, no fix | measured again: 26 and 16 | |
| A7 | Accepted: finding 4 | run again: 128 px, then 14 | |
| A8 | Accepted: finding 9 | seen, and drawn at the end | |
| B1 | Accepted: finding 3 | run again: 68.6 beside 41.1; 41.1 with the rule | `bar:` the proposal below |
| B2 | To decide, answered: finding 5 | run again: 98 px, 16 lines | `held:` ADR 0145 |
| B3 | To decide, answered: finding 6 | run again: 98 and 58 px | `held:` `.ai-docs/topics/design/type.md`, "The route" |
| B4 | Accepted: finding 4 | run again: 68.6 beside 41.1; 41.1 with the rule | `bar:` the proposal below |
| B5 | Accepted: finding 10 | drawn again: the second paragraph at 56 px | |
| B6 | Accepted: finding 11 | the selector, read | |

**A proposal, which waits for the yes of the user in person.** The delegation of the manager session does not reach the skills. A line for `.claude/skills/revisiona/checklist.md`, "What is seen", after "Text scales to the largest size the platform offers without loss":

> A part that takes its size from what is around it is drawn too in a parent that stretches it, in one narrower than it needs, and with a margin of the product on its elements.

It would have caught findings 3, 4 and 5. The case can be seeded: the page of today inside `body { display: grid; min-height: 100vh }`. The proposal of the crit of 2026-12-29, on each element beside a common reset, is another class and does not cover it. Recommended: yes.

### Rebuttal

None: no finding was rejected.

## Sources

- The report of the implementation; the crit of the classes; ADRs 0083, 0096, 0101, 0134 and 0145; `.ai-docs/topics/design.md` with its parts `type.md` and `space.md`; `.ai-docs/code/internal/css.md` and `.ai-docs/code/tokens/unheld.md`; `../monados/docs/benchmarks/boot.md`: all at `81b372ec`.
- The Figma file, read only, on 2026-12-30: Strategic Foundations, Visual Alignment, the five cards of colour and the selected direction. It says nothing of a claim or of a page to copy, and nothing here differs from it.
- The references of level, read on 2026-12-23 at their origin, looked at again on 2026-12-30: `type-distill-figure`, `type-atlassian-metric`, `type-owner-evidence`.
- The renders: scale 1, light and Evidence unless named, in the pinned Chrome headless shell 159.0.8154.112, driven by `source/cdp.mjs` with Node 22.22.1; `firefox-1440.png` in Firefox 158.0 of the machine, by `source/firefox.mjs`. Paper by Poppler, without the grounds. The pieces side by side by ImageMagick, parted by a violet line that is not of the page.
- To run them again: put a copy of `page-fixed.html`, or of the page of `README.md`, beside `fonts/` and `tokens/`, then `node source/views.mjs <page>` counts the faults (for finding 15, with the rules of `source/claims.css` at the end of its last `<style>`), and `node source/around.mjs <page> <folder>` draws findings 3 to 6 on the page of today. `node source/firefox.mjs <cases> <folder>` takes a list in JSON, each with `name`, `page` and `w`.

Not seen: Safari; a real phone; a screen reader; scale 2; a printed sheet; a real theme of contrast; how Safari reads the table once stacked.
