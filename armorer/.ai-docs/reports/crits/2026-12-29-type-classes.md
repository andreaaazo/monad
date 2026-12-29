<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the type classes, 2026-12-29

- Skill: /direzione-critica
- Commit: `4c226706`, in the worktree `type-classes`; it entered the default branch the same day as `6b87d8a6`.
- The work: increment 2 of `.ai-docs/reports/designs/2026-12-25-type-styles.md`, as `.ai-docs/reports/reviews/2026-12-29-implementation-type-classes.md` built it: thirteen classes of text in `tokens/generated/armorer.css`, and the section "Text in a web page" of `README.md`.
- **The author of the work and the writer of this crit are the same session.** So the judgment rests on two critics that started with an empty context.
- Parts: `2026-12-29-type-classes/critique.md`, the briefs and the replies word for word.

Words used here. *Signed*: the four pages of the type foundations that the user signed, `boot`, `network`, `product` and `brand`, made again from their source. *Built*: the same four pages with the classes in the place of their own styles of text; their layout is untouched. *A reset*: the common rules by which a page takes the styles of the browser off its elements.

## Verdict

- **Ready with fixes.** No blocking finding. What the classes draw is what was signed: in 211 texts matched one by one, every face, and every size, line and spacing but those of one claim.
- Seven important findings stand, six of them in what `README.md` says or leaves out. A page made to its letter would lose what makes it Monad.
- Level: full, since the thirteen names are a one-way door from 1.0.0. First crit of this work.

## First look

Written on the built pages, before any rationale. The reader also wrote the classes: the look is not fresh, and those of the critics count for more.

- What it says: here is a number, and here is exactly how it was got. The number is as tall as the lines that prove it.
- To whom: a person who checks before believing. In the page of a product, a person with one thing to choose.
- What makes it different: large grey numerals with their proof at reading size beside them, four faces and no box. Nothing shouts but what was measured.
- What disturbed it: the head of the table is as light as its rows.

Critic A: "a violet full stop closes it. But the large figures hang a little under their text". Critic B: "Everything else is quiet and one size", and "the heads of the table columns lost their weight".

## Against the references

- **A page that proves.** The proof is read at full size, where `type-distill-figure`, the good level, sets it small and grey. It stays behind `type-gwern-design`, the excellent one, in the wealth of its hierarchy, by choice.
- **A figure or result.** Above `type-atlassian-metric`, whose "93%" stands with no conditions. Behind `type-owner-evidence` in how exactly things align, until finding 2 is fixed.
- **An interface.** As legible as `govuk-table`, and under it in one visible place: there the head of a table and the names of its rows are bold (finding 1).
- **A title in a brand composition.** "Controlled Performance" has the scale of `type-owner-composition`.

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong, and one can repeat it: "7.34 s" beside its four lines (`built-boot-1440.png`). Finding 2 harms exactly this. |
| Distinctiveness | Good at the claim with its node. Low in `built-product-1440.png`, where the text is competent and could be of another product. |
| Specificity | The pages that prove pass the swap test: their conditions are the design. The page of the brand passes less. |
| Fit | Right: sober and exact. The voice in Literata is the one warm moment, and it works. |
| Simplicity | Nothing to take out. One size for all that is read. |
| Coherence | Broken in one place, the heads of the tables (finding 1). |
| Craft | Holds in sizes, faces and columns of figures. Fails at the last line of a paragraph (finding 4). |

The defaults: Inter for reading is the common neutral sans, and has its written reason. No other was found.

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL, in two places | `source/compare.py` on what the browser gives each text: `wrap` from `pretty` to `auto`, and 22 heads of tables from 500 to 400 (findings 1 and 4). One claim of 211 texts differs in size, "405 ms", for the wrong class in the built page (finding 10). 74 cells of tables were not matched: there the built page writes the name of the column in an element. |
| Completeness | FAIL | Light, dark, 1440, 390, 320, 200%, paper and forced colours were seen and hold. It fails with a long word in a table, and in a browser without `text-box` (findings 3 and 7). |
| Generativity | FAIL | A page made from `README.md` alone needs rules that it does not give: findings 1, 2, 3, 5 and 6. |
| Accessibility | FAIL | At 320 px a path in a table, or a command, makes the page scroll to the side; nothing is lost (finding 3). Contrast: `tokens/type_test.go`. The reader's own spacing: no scroll on the four pages. A screen reader: NOT SEEN. |
| Behaviour | FAIL | The longest content in the smallest window: finding 3. Keyboard, focus, motion: NOT APPLICABLE, the classes set none. |
| Words | FAIL | Three sentences promise more than the sheet gives: findings 3, 5 and 8. |

## Findings

The fixes of 1, 2, 3, 4, 9 and 10 were tried here; the others are words, or are to be seen. None touches the character: the claims stay as large, and the proof as readable.

1. **A reset takes a class apart, and nothing says so.** Important, execution; the author, A3, B1. `cmp-reset.png`: a page as `README.md` asks, with `h1, h2 { font-size: inherit }` and `button { font: inherit }`. The title of 58 px comes out at 18. `cmp-table.png`: the signed page itself has `th { font-weight: inherit }`, and 22 heads of tables lost their weight. The classes stand in a layer, so that a product wins; "Colours in a web page" says so, and its order, `@layer armorer, app;`, puts a reset on the wrong side.
   - Fix: in "Text in a web page", a reset goes in a layer named before, `@layer reset, armorer, app;`, with that example. A test draws a title, a head of a table and a button beside a reset.
   - Seen in: `cmp-reset.png`, on the right.
2. **A claim no longer shares the first and the last line of its proof,** the form of the signed route. Important, composition; A1. `cmp-network-top.png`: "38 ms" ends 7.5 px under its proof. The claim is cut to its letters and the proof is not (ADR 0090), so what aligned them in the signed pages does not. `README.md` never says how to place the two.
   - Fix: the pair stands in a row with `align-items: center`, `--space-within` apart. `pair.png`, measured: 0.2 px at both ends, with two, three and four lines.
3. **A path in a table and a command make the page scroll to the side at 320 px,** against a decision of the user, that a command wraps (ADR 0098). Important, execution; B4, B5. A path of 60 characters in a cell makes the page 726 px wide, in a flex row 732, a command of 45 characters 524. `README.md` says "a word longer than its line breaks". The signed pages had both rules.
   - Fix: `overflow-wrap: anywhere` in `.type-code`, as signed, and the rule `pre { white-space: pre-wrap; }` in `README.md`. With both the three pages are 320 px wide. Look again at the columns of a table at 320 px. The indent of a wrapped line waits for the component of the command.
4. **A paragraph ends with one word alone.** Important, execution; the author, A4, B2. `cmp-pretty.png`: "yours.", where the signed page has "of yours." The signed pages asked for `text-wrap: pretty`; no token says it, and no document says that it was dropped.
   - **To decide, answered.** A rule in `README.md`, or a value `pretty` in the member `wrap`? Recommended: the rule. Decided by the session `manager-sessioni-claude` on the user's delegation, on 2026-12-29: **the rule now. The value is the better home, since a rule that each page copies is forgotten: it is the first open point of the one review before 1.0.0** (`.ai-docs/topics/design/type.md`).
   - Fix: the rule `p, li, dd, td { text-wrap: pretty; }`, with one sentence: it leaves no word alone on a last line, and Firefox ignores it. Safari has it from 26. It can move a line of a proof, so the claims are looked at again.
5. **"Put `.type-body` on `<body>`, and the rest of the page takes it" is not true.** Important, execution; B6, B7, A5. A button, an input and a select with no class are Arial at 13.3 px, under the least size of the brief; `<pre>`, `<code>` and `<kbd>` have the face of the machine; an `<h2>` is Inter 700. With a class, a control keeps the ink of the browser, black or white, and not the one around it.
   - Fix: name what needs a class of its own, headings, heads of tables, controls and code, and send the controls to "Links and native controls" for their ink.
6. **The section has no example.** Important, composition; A8. It is a list of rules and thirteen names. Who has only the package never sees the claim beside its proof, the one form that is Monad's own.
   - Fix: one snippet of about fifteen lines, a title, a claim with its proof, a small table with its heads, a command, with the rules of 1, 2 and 3. The browser test draws it as it is written, and holds the claim to its proof within a pixel. The test of `fonts/` that asks for one block of HTML in all of `README.md` reads its own section instead.
7. **`README.md` names the browsers with no `@scope`, and not those with no `text-box`,** which are more: Firefox before 154 and Safari before 18.2. Important, execution; B3. There the box of a claim beside four lines is 138 px for 112, so the row grows and the value stands lower.
   - Fix: one sentence. No fallback: the project keeps no old browser (principle 10).
8. **A class is not whole for the slant.** Minor, execution; B8. `<cite class="type-voice">` and `<address class="type-body">` are drawn in an imitated italic. Fix: `font-style: normal` in each class, since no signed style has an italic.
9. **The rule for a link takes the ink of a title.** Minor, execution; B9. `a { color: inherit }` wins over the class on `<a class="type-title">`. Fix: a sentence: the class goes on the element around the link, where the ink is right.
10. **Two claims compared, with proofs of four and three lines.** Minor, composition; A2, A7, B10. The built page of the network gave "405 ms" the class of four lines, by hand and wrong. The signed page answers: each takes the class of its own proof. Fix: that sentence, and "look at it at 320 px and at 200% too", where "405 ms" breaks in two.
11. **The names of the rows are spaced as figures.** Minor, execution; A6. Inter's tabular set widens the hyphen, so "link-local" opens. The signed pages have it too. Fix: `.type-data` on the cells that hold figures, and not on the table.
12. **With the reader's own spacing the name of a page of Brand breaks inside its words at 320 px.** Minor; B11. Nothing is lost and nothing scrolls. No fix: a limit, noted here.

What was raised and does not stand:

- The width of the space before a unit (A9): the user decided on 2026-12-24.
- The empty node in forced colours (A10), and the one on paper: the built page does not take the rules that `README.md` gives for them. The renders prove nothing on the node.
- The name of a row in a stacked table does not rise over its values (`cmp-network-320.png`): it waits for the component of the table (ADR 0133).
- The large title of a product is lighter than its headings: the user decided (ADR 0102).

## Character

What must survive the fixes: the number as tall as its evidence; the violet stop; the proof never smaller nor greyer than the rest; the few lines in Literata. No fix shrinks a claim to make it safe, nor a proof to line it up.

## Before and after

| Page | Against the commit before | Against the signed one |
| --- | --- | --- |
| all | before, a page had no text of Armorer: `evidence-before.png` of the implementation is in the serif of the browser | |
| `boot` | from nothing to the signed hierarchy | the same, but for findings 1, 2 and 4 (`signed-boot-1440.png`, `built-boot-1440.png`) |
| `network` | the same | the same, and "405 ms" at 138 px for 98.7 (`cmp-network-top.png`) |
| `product` | the same | 1,619 pixels of 1.35 million differ, all in the ink of two buttons (critic A) |
| `brand` | the same | the same, but for one paragraph |

Dark, 390, 320, 200%, paper and forced colours hold the same hierarchy: `built-boot-1440-dark.png`, `built-boot-390.png`, `built-boot-paper-1.png`, `built-product-1440-forced.png`. The character held; it is the reader of `README.md` who could lose it.

## Independent critique

- Level: full, because the thirteen names are a one-way door from 1.0.0.
- Critics: `.claude/agents/critic-visivo.md`, A, with the creative rubric and the craft; `.claude/agents/critic.md`, B, with the system rubric, the tokens and the tests.
- Count A: 10 findings: 9 accepted, 1 rejected, 0 to decide; 0 withdrawn. Cost: 202,753 tokens, 4.1 minutes.
- Count B: 11 findings: 11 accepted, 0 rejected, 1 of them to decide, answered; 0 withdrawn. Cost: 193,826 tokens, 6.4 minutes.
- Author: findings 1 and 4 were written before either reply arrived.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 2 | measured: 7.5 px at the end of the row, 0.2 at its centre (`source/pair.js`) | `held:` `.claude/skills/revisiona/checklist.md`: "A rule that a doc gives to copy is tried as its reader copies it" |
| A2 | Accepted: finding 10 | the sizes read: 98.7 and 138 | `held:` `README.md`, "Text in a web page": "take the class of those" |
| A3 | Accepted: finding 1 | the page drawn with the reset in its layer: whole | as A1 |
| A4 | Accepted: finding 4 | drawn with the rule: the signed break | `held:` `.ai-docs/craft.md`, "Finishing" |
| A5 | Accepted: finding 5 | the ink read: `rgb(255, 255, 255)` in dark | |
| A6 | Accepted: finding 11 | its enlargement, looked at | |
| A7 | Accepted: finding 10 | `405 / ms` at 200% on a phone, seen | |
| A8 | Accepted: finding 6 | the section, read | `held:` `.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`: "only a page holds a table and an example that a test reads" |
| A9 | Rejected | the natural width is the user's decision, `.ai-docs/topics/design/type.md`, "The tokens"; a narrower space in the text would undo it | |
| A10 | Accepted, on the renders of this crit alone | the built page has no rule for `.node` | |
| B1 | Accepted: finding 1 | as A3 | as A1 |
| B2 | Accepted: finding 4, answered | as A4 | as A4 |
| B3 | Accepted: finding 7 | run again: 138 px for 112 | `held:` `.ai-docs/code/internal/css.md`, which has the versions |
| B4 | Accepted: finding 3 | run again: 726 and 732, then 320 | `held:` `.claude/skills/revisiona/checklist.md`: "the layout holds at the smallest window, with the longest content" |
| B5 | Accepted: finding 3 | run again: 524, then 320 | `held:` ADR 0098 |
| B6 | Accepted: finding 5 | run again: Arial, 13.3333 px | as A1 |
| B7 | Accepted: finding 5 | as A5 | |
| B8 | Accepted: finding 8 | run again: `style italic` on four | |
| B9 | Accepted: finding 9 | run again: 0.2 for 0.38 of lightness | |
| B10 | Accepted: finding 10 | as A2 | |
| B11 | Accepted: finding 12 | drawn again: "Performan / ce" | |

**A proposal, which waits for the yes of the user in person.** A line for `.claude/skills/revisiona/checklist.md`, "Design system", since the same fault came five times: "What a doc says that a class or a component does is tried before it is said: on each element that a page would put it on, alone and beside a common reset, with the longest word in the smallest window." It would have caught findings 1, 3, 5, 8 and 9.

### Rebuttal

None: the one finding rejected was a preference.

## Sources

- The four signed pages, from `source/` of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`; the design, the review, ADRs 0083, 0090, 0094 to 0102, 0133, 0134 and 0141; `.ai-docs/crit.md`, `.ai-docs/craft.md`.
- The Figma file, read on 2026-12-29 by this session before the implementation: nothing there says how a style reaches a page.
- The references of level, read on 2026-12-23 at their origin, looked at again on 2026-12-29.
- MDN browser-compat-data, `main` at `ce49519efbe8`, on 2026-12-29.
- The renders: scale 1, light unless named, by Chrome headless shell 159.0.8154.112, the pinned one, through `internal/browser` with one method more, in a scratch copy; Poppler for the paper; Pillow for the pieces side by side. `source/port.py` writes the built pages from the signed ones.

Not seen:

- Firefox, Safari, scale 2, a screen reader, a printed sheet, a real theme of contrast.
- A page made by a person who has only the package.
