<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Route B: every claim has its proof on the same line

## The idea and its chain

**Every claim has its proof on the same line. Where nothing answers, there is no line.**

- Fact: the reader of Monad does not believe a claim until the unit, the sample and the method are in sight. The brief counts the distance between claim and proof as a way to sink; the pages it measured put the proof lower and smaller.
- Fact: in the monogram artwork the lines of the field run on, and the initials are those same lines, stepped where they pass.
- Reading: claim and proof are not two objects to join with a note. They are one line that changes voice at one place.
- Form: the claim is a sentence in Barlow. From its last word a hairline runs to a fixed joint, and on the same baseline the proof starts in Inter. One of the two rises: the result, or the name in Brand.
- A person speaking (Literata), a description, a label or a setting has no proof, so it has no line and the other side stays empty. The blank is information: the page shows which sentences are backed.

## Second round: what changed for each finding

1. **Two texts at the largest size.** The result rises alone, with its comparison: Evidence and slide 52 against a claim of 26, cover 36 against 18 (at use), Brand 112 for the name against 36 for the result, Product 26 for the task against 18. `data-one` wraps only what rises. The jump of Evidence went from 2.0 to 2.9.
2. **Tails.** None is left. On a phone the line starts at the left edge of the proof's own line, 33 px long with the node at its end (21 px in Product), and stops 9 px before the first figure (7 in Product). The cover does the same. The whole proof side is stepped in by those 42 px, so the two voices stay apart when folded.
3. **Brand opens.** The name is 112 px on two rows, jump 6.2, the largest of the route (Evidence and slide 2.9). The type band is 406 px high; the initials stand whole between y 430 and 880 of the first view.
4. **Lines only where a claim meets its proof.** Evidence 6, CV 5, Brand, Product, slide and cover 1 each. Gone: names to descriptions, labels to options, unchosen rows, "Run it again", "Each change passes the same checks" (a list, not a proof). In Evidence the paragraph of "Where monados is slower" became the claims of the table's rows; the one row without a claim has no line.
5. **The choice in Product.** The radio stands at the start of the row, the result opens in the chosen row on its line, with the only node of the view, the sample and "Chosen". The row is 113 px high, the others 57. The settings moved to the left side with their labels, the actions to the joint.

## The deciding choice

How claim and proof meet: **the proof starts on the line where the claim ends, and one of the two is twice the other**. This is version 12 of the wide sheet, grown up; in the first round 18 was chosen, with both sides at one size, and the sheets still mark it so. The claim does not sink next to the result because:

- it stands one step above the text (26), in SemiBold and in the full ink, while the result is Regular and, above 36 px, in the softer ink the brief asks for;
- nothing stands under it for two lines, so it is met first when reading from the left;
- line and node are one stroke from its last word to the result.

Fixed with it:

- **Joint**: at 58.6% of the measure, 1.414 to 1. The proof side holds 50 to 64 characters.
- **Side and voice**: claim left, Barlow 500 or 600; proof right, Inter 400 (600 for the result of the chosen row).
- **The node stands at the joint**, on the line of what matters most in the view.

`wide-1.png` and `wide-2.png` hold 18 versions. 10 gave the proportion, 9 the line and the node, 12 the result that rises.

| Version | Why it fell |
| --- | --- |
| 1 Two equal columns | The site of any documentation; nothing says that the sides belong together |
| 2 Rules over each row | A specification sheet; the rule separates rows, and does not join a claim to its proof |
| 3 Proof first | The figure is met before the reader knows what it measures |
| 4 Spine | The strongest runner-up as an image, but its claims are set to the end, against the brief, and the ragged left edge is slow to read down |
| 5 Run on | Truly one line, but the proof has no place of its own: one cannot read down or across |
| 6 Terrace | Claim and proof lose their common baseline |
| 7 Step, no line | Right order, but the eye must guess the crossing |
| 8 Line on the baseline | Reads as a blank to fill in on a form |
| 11 The claim rises | The result sinks next to it |
| 13 The whole title on one line | Beautiful once; the joint then moves, and the next title does not fit |
| 14 One face | The two voices become a bold and a regular |
| 15 Heavy proof | A page of bold text; the claim fades |
| 16 Sides change | The story can no longer be read down |
| 18 Both sides at one size | Chosen in the first round. Two texts share the largest size, and neither rises |
| 17 No fixed joint | Proofs do not line up, so figures cannot be compared |

## The scale

Six steps and no other. Sizes in CSS px at the size of use, all in `rem`.

| Step | Line | Letter spacing | Weight | Used for |
| --- | --- | --- | --- | --- |
| 16 | 24 | 0 | Inter 500 | Short text of controls; on A4, all text (12 pt) |
| 18 | 28 | 0 | Barlow 600 for headings and names, 500 for claims of rows; Inter, Literata, JetBrains Mono 400 | Everything that is read |
| 26 | 32, 39 in running text | 0 | Barlow 600; Inter 400 for the works in Brand | The claim beside a result; the task in Product |
| 36 | 42 | -0.01 em | Barlow 500; Inter 500 | The name in the CV; the result in Brand and on the cover (-0.02 em, line 39) |
| 52 | 56 | -0.02 em | Inter 400 | The result that rises in Evidence and on the slide |
| 112 | 112 | -0.03 em | Barlow 500 | The name that rises in Brand |

| Context | Sizes on the page | What rises | Jump |
| --- | --- | --- | --- |
| Brand | 18, 26, 36, 112 (62 at 390, 50 at 320) | The name | 6.2 (3.5, 2.8) |
| Evidence | 18, 26, 52 (42 at 320) | The result with its comparison | 2.9 (2.3 at 320) |
| Slide | 18, 26, 52 (27, 39, 78 on the canvas) | The result with its comparison | 2.9 |
| CV, A4 | 16, 36 | The name | 2.25 |
| Cover | 18, 36 (56, 111 on the canvas) | The result with its comparison | 2.0 |
| Product | 16, 18, 26 | The task | 1.44 |

- Up to 26, Barlow has `font-size-adjust: 0.532`: its x-height is smaller than Inter's, and on one baseline it looked a size down. The nominal 18 px renders at about 18.9.
- With the text at 200% on a phone, claim, result and name stop at 11.5, 15 and 17.8% of the width: the order of the sizes stays and nothing is cut.

**Space**: 7, 14, 28, 56, 84, 112, from the 28 px line. 14 inside a group and between rows, 28 between a claim and a passage, 56 before a new group, 84 (three lines) where the argument turns. On A4 the unit is the 24 px line. A few spaces inside controls are off this list (9, 10, 18).

## Figures and units

- A result is one phrase: "7.34 s against 15 s". Figure and unit have one size and one weight, and never break apart. The comparison is never cut.
- In a column, figures are tabular and start at the column, right after the line. Each row has its own unit, so there is no decimal point to share down the column: the comparison is across.
- In the line that rises figures are proportional: tabular ones open a hole in "15".
- monados comes first everywhere, in the table too: the order of its two columns is swapped from the content.

## Notes

There are none, as a separate object. Unit, sample, conditions and limits stand on the proof side, under the result, at 18 px and in the ink of the text. The line of samples under the table became its last column, one sample per row. On a phone the proof falls directly under its claim, before the next claim.

## Shape, space, icons

- Hairline of 1 px in `--color-border-structure`: it only ever joins a claim to what proves it. No row rules, no boxes, no cards. Radius of 2 px on controls and on the ring of focus.
- Marks are 14 px: the node at the joint, the radio and the cross at the start of a row. A state always has its word too: "Chosen", "Not loaded".
- The artwork is cropped to a rectangle and lies under the type, never behind it. The initials stay whole on Brand, computer and phone. The cover uses the open field.

## Motion

Not rendered, so not seen.

1. Type never moves.
2. When the choice changes, the line and its node leave one row and stand in the next, in about 120 ms.
3. With reduced motion it changes place at once.

## Voice

- "monados asks for the disk passphrase in half the time: 7.34 s against 15 s."
- "This is not the time to a usable desktop."
- "Milliseconds are off: Boot has only seconds."

"What this does not say" became the claim "This is not the time to a usable desktop". In the table, the measure "False clock on the network refused" is not written twice: the claim of its row has the same words. Every other fact and word that proves is kept.

## Audit

19 runs on the final pages: Evidence and Product in both themes at 1440, 390 and 320; Brand at the three widths; slide, cover, CV, stylescape. **19 with 0 problems.** On the way there it found four, all repaired: the result cut with the reader's own spacing at 390 and at 320, a negative spacing on the claim of the cover, and a paragraph gap on the stylescape.

- Lowest contrast Lc 73.1: the message of the failed row in dark, at weight 500, which passes at its size. Longest line: 64 characters.
- The three lines of the claim at 320 have a line height of 1.23; the check does not object, and no letters touch in the render.

- The wide sheets are sketches at half size and were not audited.
- `cv.pdf`: one page, A4, tagged (H1 to H3, P, Table with row headers), Barlow and Inter embedded and subset. Chromium embeds them as Type 3. Not printed. The PDF has no page tint: the paper is the surface.
- Hover and focus are drawn with a class in the renders; the real `:hover` and `:focus-visible` rules are in the page, but no keyboard run was made. Chromium only.

## What is weak

1. **The slide is the least of the set.** It has the jump of Evidence, 2.9, and more than half of it is empty. The proof side is 477 px wide at the size of use, so the result cannot grow without two rows or another joint.
2. **In Brand the line is short.** At 112 px the name leaves it about 60 px with the node: it reads as a dash, not as a crossing.
3. **It needs short claims.** Past two lines on a computer the step gets deep. Whoever writes must write a claim, not a label.
4. **Long prose is not solved.** An essay with little proof would leave the right side empty for whole screens. The shared content has no such page, so this is not seen.
5. **The page of Evidence is quiet** below its first line: its character hangs on one device.
6. **Only Boot opens in Product.** The content gives no result for the other runs, and the page has no script: another choice moves the radio, not the line. The row grows by 56 px when it opens, so in real use the rows below would move.
7. The initials were seen whole at 1440 by 900 and at 390 and 320 wide. A lower window cuts them.
8. In the CV the crossing of Armorer is weaker than the measured ones: a count, not a comparison.

## What it would cost to build

- Small in tokens: six sizes, six spaces, one joint, one hairline.
- One layout primitive, the line, with its fold on a phone; then table row, list row, field row and result as its uses. The step needs an inline block aligned on its last baseline, and the hairline a clipped inline rule: about 120 lines of CSS, no JavaScript.
- Needs `font-size-adjust`, container queries, `:has()`, `overflow: clip` and `text-wrap: balance`: to be checked in Firefox and Safari if they enter the list of what is supported.
- The largest cost is writing: each heading as a claim, each claim with its proof, and a lint that finds a claim with neither proof nor an explicit "no line".
- Not designed yet: charts, figures with images, long code blocks, forms with errors in fields, windows between 390 and 1440.

## Beyond the kit

Nothing is needed. A static cut of Inter would probably give the PDF ordinary embedded fonts instead of Type 3: not tried.
