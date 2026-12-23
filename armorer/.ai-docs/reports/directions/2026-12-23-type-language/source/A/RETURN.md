<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Route A: two lines, one size

**The idea in one line.** Two lines, one size: ours and the other.

What rises is a pair of lines of the same size, tone and weight, with less than one line of text between them: monados, and what it is measured against. The win has this form, and so has the loss.

## The chain, from the brief to the form

- **Fact.** The artwork is one field of identical lines. "Narrow gaps bring a ridge forward. Wider gaps let it recede into the dark."
- **Reading.** No line is drawn differently from the one beside it. A ridge is lines run close together, so it takes more than one line to make it.
- **Form.** What rises is never one line, one figure or one winner. It is two equal lines run close, and the second is the other system. The page around them stays open.
- **Alternative it beat.** Round 1: the same words, 112 on 112. The gap was closed by the numbers and open to the eye: 66 px in Brand, the widest gap in its type. Now the line is 6/7 of the size and the gap is 21 px.

Where the pair is in each application:

| Application | The two lines |
| --- | --- |
| Evidence, slide, cover | 7.34 s with monados, / 15 s with the NixOS default. |
| Evidence, the loss and its table | 83 ms with monados, / 35 ms with the NixOS default. Every row of the table is a pair too |
| Product | the chosen run opens on its pair; the task breaks in two lines on a phone |
| CV | Andrea / Zorzi, A over Z as in the monogram; each result ends its first line on our value and starts the second with "against" |
| Brand | Controlled / Performance; then the pair of the boot benchmark |

In Brand and in the name of the CV the pair is a form only: there is no other system to compare with.

## What changed, one line per finding

1. **The idea was not visible.** New idea line, the pair in every application, line height 6/7. Clear pixels between the inks of the two lines: Brand 21 (was 66), Evidence 15, slide 13 at 1280, CV 13, against a text line of 28.
2. **The cover did not prove.** Its riser carries both systems with their figures, 42 px at 390 (129 of canvas); the node is beside the first line.
3. **The limits fell outside the first view.** They are in the note under the riser, with the sample. GRUB is at y 711 of 900 (was 1092), and at y 619 of 844 on the phone (was 1289). The section "What this does not say" is gone, its words are not; the samples of the table are in its rows, and the slower case is said once.
4. **Brand showed only the tops of the initials.** 140 px in place of 224, 7.8 times the text in place of 12.4. The artwork starts at y 395 (was 631) and both initials are whole: about y 412 to 865 of 900.
5. **One step for all on the phone, and a loose node.** At 390 Brand is 56, Evidence 42, Product 35. The node hangs in the margin beside the first line of the riser, at every width; in Product it marks the chosen run.

## The scale

One line of 28 px. `n` is the size in lines, and a riser is set on 6/7 of its size. The step is the largest at which the pair still holds in two lines across the window.

| Size on line | Face, weight | Letter spacing | Use |
| --- | --- | --- | --- |
| 16 on 28 | Inter 500 | 0 | buttons and options in Product |
| 18 on 28 | Inter 400; Literata 400 where a person speaks; JetBrains Mono 400; Barlow 500 for labels | 0 | everything read |
| 28 on 28 | Barlow 500 | 0 | titles and sections |
| 28 on 24 | Barlow 400 | 0 | the pair of the chosen run |
| 35 on 30 | Barlow 400 | −0.01 em | task and loss on a phone |
| 42 on 36 | Barlow 400 | −0.01 em | result on a phone, cover |
| 56 on 48 | Barlow 400 | −0.01 em | task, second pair, Brand on a phone |
| 84 on 72, 98 on 84 | Barlow 400 | −0.02 em | result from 1024 px; slide |
| 112 on 96 | Barlow 400 | −0.02 em | result from 1272 px; Brand from 736 px |
| 140 on 120 | Barlow 400 | −0.03 em | Brand from 896 px |

| Context | Sizes on the page | Jump |
| --- | --- | --- |
| Evidence, 1440 / 390 / 320 | 18, 28, 56, 112 / 18, 28, 35, 42 / 18, 28, 35 | 6.2 / 2.3 / 1.9 |
| Brand, 1440 / 390 / 320 | 18, 28, 56, 140 / 18, 28, 42, 56 / 18, 28, 35, 42 | 7.8 / 3.1 / 2.3 |
| Product, 1440 / 390 and 320 | 16, 18, 28, 56 / 16, 18, 28, 35 | 3.1 / 1.9 |
| CV, A4, line of 24 | 16, 24, 96: 12, 18, 72 pt | 6.0 |
| Slide, canvas of 1920, line of 42 | 27, 42, 147: 18, 28, 98 at 1280 | 5.4 |
| Cover, canvas of 1200, line of 86 | 56, 129: 18, 42 at 390 | 2.3 |

**Spaces**, in lines: ½ (14 px) between a name and its text, between notes, in table rows; 1 (28) between paragraphs, from a riser to its note, and the margin of a phone; 2 (56) for the margin of a page; 3 (84) before a section and before the result; 4 (112) before a footer. Buttons and options are 1¾ lines high (49 px) for the finger. The CV also uses ¼ and 1½.

**Measure**: 23 lines wide (644 px); the longest line is 78 characters.

## What fell, and why

The wide sheets are from round 1 and show the first idea; numbers are those of `wide-1.html` and `wide-2.html`. Version 3 (Barlow, two lines from margin to margin) is the one that grew: round 2 kept its words, its size and its face, and closed its gap from 112 to 96.

| Version | Why it fell |
| --- | --- |
| 1. Barlow 84 on 84 | right form, but it stops at two thirds of the page and does not cross it |
| 2. Inter 84 on 84 | good to read, and anyone's |
| 4. One row, 56 | too near the text to be the main result; kept for the second crest and for Brand's result |
| 5. Barlow 100, 140 on 140 | the stroke of the text kept literally: elegant, but it recedes instead of coming forward |
| 6. Interval alone, 18 | quiet without size is not found first |
| 7. Riser on the edge of the text | breaks in three lines, and nothing leaves the field |
| 8. Growing by steps | an eye chart; four sizes compete, and the largest line is the comparison |
| 9. Barlow 600 | rises by weight, which principle 4 rules out |
| 10. 84 on 112 | open gaps: two separate lines, not one pair |
| 11. Second line shifted | the comparison loses its common edge, and the words must be cut |
| 12. Values on their unit | clear in a table, a stutter in a sentence |
| 13. Title with the result inside | long, and the two values no longer face each other |
| 14. Barlow 300, second tone | the comparison sinks in tone |
| 15. Crest first | no field before it, so nothing to come forward from |
| 16. Crest pushed right | the page loses its edge |

Barlow rather than Inter, because it is about 5% narrower and holds the pair in two lines on a smaller window. Weight 400, the weight of the text.

## A figure and its unit

- In a riser: same size, weight and tone. The space before the unit is closed by 0.03 em, so the unit stands nearer to its figure than to the next word. Figures are proportional, except in the loss, which is a row of the table.
- In the table: figures of equal width, monados first, the other under it, and each value followed by the words that say whose it is. No head of columns is needed, so none is lost on a phone.

## Notes

In the field, under the pair they serve, at 18 px in the first tone. Never beside.

## Shape, space, icons

- Hairlines only between rows. Radius 2 px on controls. No box, no tint but the hover.
- One node per view, in the margin beside the first line of the riser.
- One icon, the error: an open circle with a mark, always with its sentence. A disabled option has a dashed ring and its reason in words.
- The artwork is cut on a horizontal, almost parallel to its own lines. No type touches it.

## Motion

Type does not move. In Product the chosen run opens in place and the rows below make room, 160 ms, easing out; with reduced motion it opens at once. Proposed, not built and not seen.

## The voice, in three lines

- 7.34 s with monados, 15 s with the NixOS default.
- 83 ms with monados, 35 ms with the NixOS default.
- Choose the run to compare.

## Checks

`audit`, on the delivered files: 19 runs, 0 problems.

| Page | Runs | Problems | Lowest Lc |
| --- | --- | --- | --- |
| Evidence, light and dark, at 1440, 390, 320 | 6 | 0 | 77.9 |
| Product, light and dark, at 1440, 390, 320 | 6 | 0 | 77.9 |
| Brand, at 1440, 390, 320 | 3 | 0 | 78.5 |
| Slide, cover, CV, stylescape | 4 | 0 | 85.4 |

Evidence, Brand and Product also pass at 1280, 1024 and 768, in the theme each is written in. The three pages were looked at too at 1280 (Evidence and Brand), 1024 (Evidence and Brand), 768, 320, and at 200% text at 390 and 320. The wide sheets are half-size sketches and were not audited. `cv.pdf`: one page, A4, tagged, all 11 font subsets embedded.

## What is weak

1. **It lives on comparisons.** A page with nothing to compare has a pair in form only, as Brand and the name of the CV do. There the idea is a way to set two lines, not a truth.
2. **Without the pair the page is a good Swiss page.** The text column alone does not say Monad.
3. **It depends on the words.** The first line must have no descender but its comma, or the closed gap collides. A line holds at most 28 characters at 112, about 19 on a phone. Someone must write it, and "Choose the run to compare" already breaks as a pair only on a phone.
4. **At 200% text on a phone the pair becomes three or four lines**, and "Performance" is hyphenated at 320. It is readable, and it is no longer a pair.
5. **Many steps.** Each page has at most five sizes, but the web pages together use nine and the slide adds one, because the step follows the window.
6. **On a phone the jump is small**: 42 and 35 differ by one step, 1.9 to 2.3 times the text.
7. The first view of Brand is measured for 1440 × 900. On a lower window the feet of the initials fall below it.
8. The cover says the figures and not their conditions: at 390 px there is no room for them at 18 px.
9. The CV was not printed; its ground is the light tint of the page. The kit's fonts enter the PDF as Type 3.

## What it would cost to build

- Tokens: one line, one text size, one control size, `n` with its letter spacing, one ratio (6/7), the spaces. Small.
- One riser component: its breaks, the node, the shorter words on a phone, and optical corrections for the first letter of each line (by hand here; a table per glyph in a system). This is the real work.
- A row that opens in place, with its keyboard behaviour and motion.
- A table whose rows are pairs, with its roles kept by hand.
- An editorial rule: who writes the pair, how long, no descender above.
- Container queries in `rem`. Checked in Chromium only.

## Beyond the kit

Nothing is needed. Static files of Barlow and Inter in TrueType could be tried for the PDF, to see if they avoid Type 3.

## Files

`route.css`, the seven pages, `wide-1.html`, `wide-2.html`, and `r.sh <page>`, which renders a page again into `out/`.
