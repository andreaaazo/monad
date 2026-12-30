<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of how a paragraph breaks into lines, 2026-12-30

- Skill: /progetta, on finding 3 of `.ai-docs/reports/reviews/2026-12-30-published-names.md`
- Commit: `715afc01`, main.
- ADR 0163 records it.

## Summary

- **No signed page changes.** Each signed file carries its own CSS, and what the repository gives to copy is drawn as before: no line moves in the page of `docs/web.md`, and the slide, the cover and the sheet are the same pixels. **If the signed pages are one day made again with the classes, some last lines move:** 26 blocks of 16,504 in the pages of the type, listed under "What moves"; more in the pages of the space, which were signed with no such rule, and which today's copied rule would already move.
- **The member `wrap` of a style gains the value `pretty`,** and `type.body`, `type.proof` and `type.voice` hold it in every medium. The style sheet writes it in their three classes, the views say it to programs, and the rule goes from `docs/web.md`. One rule more in the sheet, `:read-write { text-wrap-style: stable; }`, keeps still what a reader is writing.
- Level: **full**, by "The level of a run" of `.ai-docs/critique.md`: a published interface, and a door that closes with 1.0.0. It is small: 76 lines by hand added and 33 taken away, 187 generated, one increment. The draft is whole and tried, `2026-12-30-how-a-paragraph-breaks/source/draft.diff`.

`pretty` is the word of CSS for a break that avoids a last line of one word alone; `stable` the one that never moves what stands before the cursor. A *block* is a paragraph, a cell or a label measured by itself.

## Goals

The problem: every page copies `p, li, dd, td, .result > :not(.claim-box) { text-wrap-style: pretty; }` from `docs/web.md`. Who forgets it loses it in silence: in the signed pages made again without it, 809 blocks move, and the paragraphs that end on one word go from 156 to 507. A program that reads no CSS is never told. And from 1.0.0 the closed schemas would ask a major version for the word (ADR 0135).

| Goal | How it is told | On the draft |
| --- | --- | --- |
| A page has the break by its class, with nothing copied | `TestThePageToCopyHoldsWithThePackageAlone`, with the rule gone from the page | green |
| What people see does not change | each line of the page to copy, at 129 widths from 320 to 1600; the three pictures by pixel | 1548 blocks, 0 moved; 0 pixels differ |
| Who does not know the word reads the text, with no jump | the same pages with an unknown word in its place | as `auto`, as Firefox draws it today |
| What a reader writes does not move | the text typed letter by letter in a field | 0 jumps; 8 of 144 letters without the rule |
| A program is told | `TestThePageOfAProgramGivesTheValuesOfEachMember`, and the views | green |

**The request, held up to the facts.**

- **"It costs more than it is worth" does not hold:** one value, one rule of the sheet, and one rule less in each page.
- **The review feared that a line moves in a proof, and so the number of its claim.** In the pinned Chrome it cannot: `score_line_breaker.cc` goes back to the plain break when the count of the lines would differ. Tried on 3,537 boxes, none gained a line. Safari was not seen.
- **"With no jumps" does not hold by itself.** The copied rule never reached a field; a class on `<body>` does, by inheritance. Hence the rule for what is written.

Asked to the manager session, on the user's delegation, 2026-12-30: "To decide".

## Non-goals

- **`docs/slide.html` and `docs/cover.html` do not say it.** Their labels have their own CSS, and are the same pixels with it and without. A longer label of a product could end on one word: a limit, in the doc of the path.
- **No value for a caption, a label or a figure.** Nobody asked, and it changes signed tables (choice 2).
- **No `stable` in the format.** It is of a field and not of a style, and no program asked for it.
- **No no-break space** in a date or a number: the words of a page are not of this work.

## Choices

Weights, in this order: 1. what people see does not change (principles 17 and 19); 2. nothing copied by hand (principle 9); 3. a fault is loud (principle 11); 4. the least to keep (principle 10).

### 1. Where the break is said

| Option | Nothing moves | Nothing copied | Loud | To keep |
| --- | --- | --- | --- | --- |
| Status quo: a rule in `docs/web.md` | yes | **no** | no: 809 blocks move in silence | one rule in each page |
| **`"wrap": "pretty"` in three styles** (chosen) | yes, but 26 of 16,504 | yes | the schemas and the tests | 12 places in the tokens, one word in two schemas |
| No member means `pretty` | the same | yes | **no:** a style with no member would change meaning, and a program cannot see an absence | the least |
| A constant of the generator, as `overflow-wrap` | the same | on the web alone | a program is told nothing | one line |
| A rule on elements in the sheet, `:is(p, li, dd, td)` | yes | yes | a program is told nothing; a `<div>` is forgotten | one rule, and the sheet would style elements that wear no class |
| `avoid-short-last-line` of CSS Text 4 | **no:** no browser has it | yes | yes | the same |
| `balance` for prose | no: it shortens every line | yes | yes | the same |

It wins on drivers 2 and 3. It loses on driver 4 against the turned default, which is the smallest: accepted, since after 1.0.0 a style that wants the plain break would then need a new word, a major version. The strongest case against it is the constant, which closes no door: it wins the day no program reads the views.

### 2. Which styles

Blocks that move in seven signed pages of the type, made again with today's classes, at 35 widths from 320 to 1600, against today's rule:

| Styles | Blocks moved of 16,504 |
| --- | --- |
| none: the rule forgotten | 809 |
| **body, proof, voice** | **26** |
| and label | 322 |
| and label and data | 315 |

With label the names of the rows move, 159 of them in `network` and 97 in `contributing`: they were signed with the plain break. So three styles are the most faithful to what the user signed. What moves is under "What moves".

### 3. What a reader is writing

| Option | Jumps, of 144 letters typed | Copied |
| --- | --- | --- |
| Nothing | 8; 18 in a field that wears `.type-title`, as today | nothing |
| A sentence in `docs/web.md` | 0 for who reads it | **a rule to copy again** |
| **`:read-write { text-wrap-style: stable; }` in the sheet** (chosen) | 0, in a title too | nothing |

Without it Armorer would be worse for who writes than it is today: words already written would change line under the cursor. A sentence in the guide would be again a rule that each page copies, what this work takes away. CSS Text 4 made `stable` for this. The rule stands last in its layer: `:read-write` weighs as a class, so it wins by its place. It is the first rule of the sheet that asks for no class; it is written only beside the styles, and it says one property. A page can still say otherwise, since what is in no layer wins.

### 4. What the schemas say

`"enum": ["balance", "pretty"]` in both, with one text: "How a text breaks. balance: in as many lines as without it, all of about one length. pretty: with no word alone on its last line, where a program can. With no member, each line is filled before the next." It promises what is seen and not a keyword. "Where a program can" keeps true a program, or a browser, that has no such break.

## What moves

If the signed pages of the type are made again with the classes, against today's copied rule, at 35 widths:

| Page | Blocks | What | Where |
| --- | --- | --- | --- |
| `contributing` | 17 | captions in `.type-label` | several widths |
| `product` | 7 | "with monados. Median of / 3 boots.", in a `<dd>` of `.type-data` | 320 to 480 px |
| `boot`, `short` | 1 each | "Andrea Zorzi, 14 December / 2026" | 320 px alone |

No height changes. By `docs/type.md` that text of `product` is a proof: marked so, it does not move. A no-break space in the date would keep the other two.

**Measured by the `Plan` subagent alone, and not repeated:** the signed pages of the space of 2026-12-24, third round, were drawn with no such rule. Made again with the classes, their last lines move at 320, 390 and 1440 px: `contributing` 19, 13 and 11 blocks, `distances` 8, 5 and 2, `network` 3, 3 and 4, `brand` 1, 4 and 1, and one or two in `cv`, `voice`, `parts`, `product` and `settings`. Today's rule already does it. In its slide "waits for / 2 s more." becomes "waits / for 2 s more.". In the signed data pages the names of rows with no class, that take the break of the page, move 67 times.

**On paper:** of the page to copy and the seven pages, printed by the pinned browser, no line differs between today's rule and the draft. Without either, 35 lines of 702 differ: paper does take the value.

**In a command:** a `<pre>` takes the value from `<body class="type-body">`. Of 360 blocks at 45 widths, 43 move a word on their last lines, with never a line more. What is copied from it is unchanged.

## Conflicts

- **What was signed against one rule for all:** what was signed wins, so the value is of three styles and not of all.
- **The least to keep against who writes:** who writes wins, for 4 lines of the sheet.

## Pre-mortem

1. **"A proof got a line more in Safari, and its claim is wrong."** Its source has no limit on the count of the lines, says the subagent; the copied rule already allows it today. Nothing changes here, and nobody has seen it: open.
2. **"A product put `.type-body` in a title, and in Firefox its text is balanced."** A browser that drops the word leaves what is inherited. Only there; said, not solved: `auto` before `pretty` would write two values for one name.
3. **"The rule for fields surprised a page that wanted another break there."** One line of the page wins on it, since it is in a layer. `docs/web.md` says what the sheet does in a field.

## Doors and blast radius

| Choice | Door | Blast radius |
| --- | --- | --- |
| `pretty` in the closed schemas | two-way until 1.0.0, by a revert; **one-way from then:** to add it later, or to take it away, is a major version | each program that reads the views |
| Which styles hold it | two-way: a value, a minor version (ADR 0099) | each page with the class |
| The rule for what is written | two-way: a minor version | each field of a page |

For the one-way door: no migration, since no version is published; the way back is the revert; the test before the release is `TestViewsSchemaRefusesEachFaultOfAStyle` with the page of a program. The user signs 1.0.0.

## Surface

None: nothing listens, runs, or keeps data.

## Data and code

One deployment. Which style breaks how is data, in the tokens; the word of CSS is code, in `internal/css/styles.go`.

## Tests

All in the unit tests, on the machine of the user; no long test. On the draft 483 of 483 pass, those in the browser too.

| Test | Level | Holds |
| --- | --- | --- |
| `TestTokensAreTheSignedOnes`, `TestViewsHoldTheSignedColorsAndStylesAlone` | unit | the three styles in each medium, and no other |
| `TestExtensionsSchemaRefusesEachFault`, `TestViewsSchemaRefusesEachFaultOfAStyle`, `TestViewsSchemaAsksOfAStyleWhatTheTokensDo` | unit | the two words alone, in both schemas; the refused example is now `stable` |
| `TestWriteGivesEachStyleAClass`, `TestWriteRefusesAStyleWithNoForm` | unit | the form in the sheet, and the rule of what is written, last |
| `TestThePageToCopyHoldsWithThePackageAlone` | browser | `dd`, `li`, `p` and `pre` with the class alone; `textarea`, an editable box and an editable title stay `stable` |
| `TestThePageOfAProgramGivesTheValuesOfEachMember` | unit | `docs/program.md` names both words |

32 faults were seeded one by one: each of the 12 places without the value, four other styles with it, its form wrong or missing, the rule of what is written taken away, narrowed, moved first or said otherwise, each schema wider and narrower, the copied rule put back, the page of a program without the word. 31 fall by a test, and one by the generator, which refuses a word with no form.

Held by no test: the words of the docs; that the break is seen, since the tests read the computed value and not the lines; the time to lay out.

## Plan

One increment, `feat(armorer): keep the last word of a paragraph in company`:

1. `source/draft.diff`, applied from the root of the repository: the schemas, the tokens, `styles.go`, `values.go`, the tests, `docs/web.md`, `docs/program.md`. Then `task generate`.
2. `CHANGELOG.md`, under the version not yet released: the value, the three styles, and the rule of what is written.
3. The docs whose lines become false: `.ai-docs/code/tokens/page.md` (the page writes `text-wrap-style`), `.ai-docs/code/internal/css.md` (the value, and the first rule with no class), `.ai-docs/code/tokens/tests.md` (its own test), `.ai-docs/code/tokens/unheld.md` (twice), and the open point of `.ai-docs/topics/design/type.md`.
4. `tokens/testdata/browser/page.html` gives `pretty` to its own `.around` paragraphs. No fault was hidden by it; look at it again (the `Plan` subagent).

Not run on the draft: the linters and the check of the whole repository.

## Rollout

- It reaches a page with the next version of the package. A page that copied the rule keeps working: its rule, in no layer, wins and says the same.
- To see it: `grep -c 'text-wrap-style: pretty' tokens/generated/armorer.css` says 3.
- To go back: a proof whose last line gained or lost a line, or words that move while one writes. Revert the commit.

## To decide

Answered by the manager session, on the user's delegation, 2026-12-30:

| Question | Recommendation | Answer |
| --- | --- | --- |
| The rule for what is written, in the sheet, or a sentence in the guide? | the sheet | the sheet: without it Armorer would be worse for who writes, and a sentence would be again a rule to copy |
| Build it now, before 1.0.0? | yes | build it. It tells the user of the 26 blocks |

The word itself is one-way from 1.0.0, which the user signs.

## Independent design

- Plan: one subagent, in the background, given the request, the files to read first, the rules it keeps and the question; never an option or a choice of this design.
- **It chose the same:** the word, the three styles, the schemas, the page to copy with no rule, and before 1.0.0. Its runner-up is the constant of the generator.
- **It differs on fields:** a sentence that advises `stable`. It saw 2 screens of 18 jump; here 8 letters of 144. The sheet wins, since a sentence is a rule to copy.
- **It found what this design had not:** the signed pages of the space, drawn with no such rule. It is in the Summary, as measured by it alone.
- **It offers one line in the slide and the cover.** Left out: the same pixels, and nobody asked.
- **Its text of the schema** says "where the lines before can give it another". Ours says "where a program can", true also of a program that has no such break.

## Independent critique

- Level: full. `PENDING`: no critic has read it. The manager session asked to build it at once, on the user's delegation; the two critics of the full level read the design, ADR 0163 and the code together, in the run that builds it, as for ADR 0162.

## Sources

Read on 2026-12-30:

- CSS Text 4, Working Draft, and csswg-drafts `ad2cc762`: `pretty`, `stable`, `avoid-short-last-line`.
- MDN browser-compat-data `07742e70`: `text-wrap-style: pretty` in Chrome and Edge 130, Safari 26, **not in Firefox** (162.0.2 the latest); `stable` in Chrome 130, Firefox 124, Safari 17.5. So a browser without `pretty` fills each line, as today.
- Chromium 159, `score_line_breaker.cc`: it works on the last 4 lines, when the last holds one word and is under a third of the width.
- WebKit `13b8fa69`: `pretty` is on.
- The pinned `chrome-headless-shell` 159.0.8154.112, for every measure. To lay out 2000 paragraphs takes 17.5 ms with the value and 15.2 without (medians of 9, on a busy machine).
- The Figma file, read only: Strategic Foundations and Visual Alignment. Neither speaks of how a line breaks. Its page Typography was not opened.
- `.ai-docs/reports/crits/2026-12-29-type-classes.md`, finding 4, and ADRs 0011, 0099, 0123, 0133, 0134, 0135.

**Not verified:** Safari and Firefox, which nobody here has seen draw it; the source of Firefox, whose support rests on MDN alone; how other toolkits break a paragraph; the signed pages of the space and of the data, measured by the subagent alone; the signed canvases of the composition, which neither measured. The scripts that measured are not kept: each wrote the words of each line of each block at each width, and compared two copies of a page.
