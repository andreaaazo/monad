<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Route C: how a sign stands on the line

Paths start from the folder of the route, `C/`.

**What holds stands on the line. What wavers leans on it. What failed stands on its point.**

## The chain

- Fact: a letter rests on the baseline. The lead read, in Wolfe and Horowitz (2017), that
  orientation is among the features that surely guide the eye, and shape only a probable one.
- Reading: in a line of text, what a reader sees first is not another outline but
  something that does not stand as the letters do.
- Form: one page, 10.5 wide and 12 tall on the 16, in three poses. Upright it informs;
  leaning 4.5 in 12 it warns; on its point it says that something failed. What succeeded has a
  shape of its own, an arch on the widest foot, 12.5. All stand on the baseline of their word.
- Alternative it beat: a triangle for the warning (`out/wide-1.png`, 2). It is the best
  known outline, but it stands on the widest foot of the four, so it says the opposite of
  the line, and at 18 px its mark clots.
- The comparison that decided: versions 2, 3, 4 and 10 of `out/wide-1.png`, at 18 px.

## The drawing

- Grid of 16, stroke 1.5, one colour, no fill, flat ends. The foot of three signs is at 13.75, on the
  baseline; their top is at 1.75, 0.4 above a capital of Inter (0.45 px at 18 px).
- Corners in the air have a radius of 2, as the sheet of `copy`; corners on the
  ground 0.75, as the lid of `delete`. So the base reads as a base.
- The error goes from 0.9 to 14.6: its point passes the line by 0.9 (1 px at 18 px), and its top
  passes the others by as much. With a smaller page the point passed by 0.5, but its cross
  clotted (`out/wide-5.png`, 2).
- Four marks, all different: cross, "!", check, "i". The square on its point says "warning" in some
  countries; the cross is there to settle it.
- No sign is a circle: in Armorer the circle is the choice, the ring and the node. No
  sign is a square with a check: that is the chosen box of a form.
- The drawings are in `signs.mjs`, as paths in `signs.json`.

## The place of an icon beside its word

One rule for the 18 icons, in `route.css`:

1. The icon is a letter as large as its text: `1em`, with `vertical-align: -0.140625em`. That puts
   13.75 of its 16 on the baseline, and its middle on the middle of the capitals.
2. After it comes the space of the text itself, one that does not break, plus the white a letter
   keeps at its side: 0.33 of the text, 6 px at 18 px.
3. A state opens its sentence, an action opens its label. A direction that leads on ends its words.
4. A long sentence goes back to the margin under its sign, as any sentence does. No indent.
5. In a cell the word stands on the line of its row; signs down a column share one axis.

Why (`out/place-1.png`, `out/place-2.png`):

- Half an em of space: the sign parts from its sentence. No space: it touches.
- After the word: the signs of a list no longer share a column.
- On the middle of the line, or a hair under it: the flat feet hang below the letters.
- Hung in the margin: the best axis of all, but in Product that margin holds the ring
  and the node, and a phone has no margin.
- A hanging indent (1): tidier under a sign, and the sign stays alone in its column. It
  makes a second axis 24 px from the first, and takes 24 px from each line of a phone.

## Why the others fell

`out/wide-1.png`:

| Version | Why it fell |
| --- | --- |
| 1 | two "!": without words, nothing says which is the error |
| 2 | the triangle stands firmest of the four; its mark clots at 18 px |
| 4, 15 | a narrow foot reads as a cup or a badge, not as something about to fall |
| 5 | the success is a chosen box; Product has two on the same page |
| 6 | the plinth is a bag, and warning and success are one shape upside down |
| 7 | a cut of 7 in 16 is not seen at 18 px: 0.87 with the information |
| 8 | the open base reads as a door |
| 9 | sunk 2.5 px, it reads as a fault of the layout; it also breaks criterion 7 |
| 10 | the truest fall, but its sides break into steps at scale 1 |
| 11 | with a wider foot the signs read as hats; error and information 0.77 |
| 12 | no outline: against the brief, and the "!" is thin |
| 13 | the point is seen, but the shape is a road sign, ground this route excludes |
| 14 | the low arch is a gauge |
| 16 | too narrow: 0.81 |

Version 3 grew. `out/wide-2.png` set the height, the corners and the marks; `out/wide-3.png` the
error; `out/wide-4.png` the lean and the width of the page; `out/wide-5.png` the point.

## What it gives

- An idea that explains the drawings, the place and the wrapped line with one word, "stand".
- Bad news is oblique, the rest is upright: with no colour the list still sorts
  (`out/a4-grey.png`, `out/a4-grey-300dpi.png`).
- One rule of place, with no value for a medium: it held at 16, 18 and 36 px, and at 200% text.
- In Evidence the last row of the table now stands on one line; in the draft its two states sat 3 px
  above their row.

## Its risk

- The warning has no triangle. Its outline must be learnt; the "!", the colour and the word carry it
  until then. Criterion 5, a critic who names the four in grey with no words, was not run.
- At 16 px and scale 1 the leaning "!" is soft (`out/a4.png` at 100%). On paper it is a vector and
  is clear.
- With no indent, a long list of wrapped sentences isolates its signs less.
- The arch is new for a success; it may be taken for a door or a dial.
- The signs are 12 tall; `copy` and `delete` are 15 and 16. Side by side in a specimen they look
  smaller (`out/signs.png`); on the pages they never share a label.
- The base is right on any face; the height is matched to the capitals of Inter.

## Its cost

Four drawings from one small generator, six lines of CSS, one no-break space in the markup of each icon. The 14 icons
of Atlassian are unchanged. `:has()` is used, and was seen only in Chromium.

## The checks on the final files

```
OK   signs warning/information 0.65 success/information 0.64 warning/success 0.55
  ink, share of the square: {'error': 0.259, 'warning': 0.258, 'success': 0.272, 'information': 0.253}
  drawn from x, y to x, y on 16: {'error': [1.4, 0.9, 14.6, 14.6], 'warning': [0.85, 1.75, 14.6, 13.75], 'success': [1.75, 1.75, 14.25, 13.75], 'information': [2.75, 1.75, 13.25, 13.75]}
icons product.html
{"icons":20,"lowestLc":76.6,"offTheLine":0.08,"page":"C/product.html","problems":0,"sizes":["18.0","16.0"],"strokeOverStem":["0.88"],"theme":"as authored","w":1440}
icons product.html --theme dark
{"icons":20,"lowestLc":73.1,"offTheLine":0.08,"page":"C/product.html","problems":0,"sizes":["18.0","16.0"],"strokeOverStem":["0.88"],"theme":"dark","w":1440}
icons product.html --w 390 --h 844
{"icons":21,"lowestLc":76.6,"offTheLine":0.08,"page":"C/product.html","problems":0,"sizes":["18.0","16.0"],"strokeOverStem":["0.88"],"theme":"as authored","w":390}
icons product.html --w 320 --h 844
{"icons":21,"lowestLc":76.6,"offTheLine":0.08,"page":"C/product.html","problems":0,"sizes":["18.0","16.0"],"strokeOverStem":["0.88"],"theme":"as authored","w":320}
icons evidence.html
{"icons":11,"lowestLc":77,"offTheLine":0.08,"page":"C/evidence.html","problems":0,"sizes":["18.0"],"strokeOverStem":["0.88","1.08"],"theme":"as authored","w":1440}
icons evidence.html --theme dark
{"icons":11,"lowestLc":74,"offTheLine":0.08,"page":"C/evidence.html","problems":0,"sizes":["18.0"],"strokeOverStem":["0.88","1.08"],"theme":"dark","w":1440}
icons evidence.html --w 390 --h 844
{"icons":11,"lowestLc":77,"offTheLine":0.08,"page":"C/evidence.html","problems":0,"sizes":["18.0"],"strokeOverStem":["0.88","1.08"],"theme":"as authored","w":390}
icons evidence.html --w 320 --h 844
{"icons":11,"lowestLc":77,"offTheLine":28.08,"page":"C/evidence.html","problems":2,"sizes":["18.0"],"strokeOverStem":["0.88","1.08"],"theme":"as authored","w":320}
  FAIL external "The script of the benchmark, o": 28.08 px off the middle of the capitals
  FAIL external "The script of the benchmark, o": touches its word
icons a4.html --w 794 --h 1123
{"icons":9,"lowestLc":76.6,"offTheLine":0.07,"page":"C/a4.html","problems":0,"sizes":["16.0"],"strokeOverStem":["0.88"],"theme":"as authored","w":794}
icons slide.html --w 1920 --h 1080 --factor 0.6667
{"icons":5,"lowestLc":76.6,"offTheLine":0.1,"page":"C/slide.html","problems":0,"sizes":["24.0"],"strokeOverStem":["0.88"],"theme":"as authored","w":1920}
icons stylescape.html --w 1920 --h 1080
{"icons":27,"lowestLc":73.1,"offTheLine":0.08,"page":"C/stylescape.html","problems":3,"sizes":["224.0","18.0"],"strokeOverStem":["0.88","1.08"],"theme":"as authored","w":1920}
  FAIL copy: there once
  FAIL retry: there once
  FAIL delete: there once
audit product.html
{"h":900,"height":1069,"jump":3.26,"longestLine":67,"lowestLc":76.6,"page":"C/product.html","problems":0,"sizes":{"18":42,"24":11,"58.71":1},"texts":54,"theme":"as authored","w":1440}
audit product.html --theme dark
{"h":900,"height":1069,"jump":3.26,"longestLine":67,"lowestLc":73.1,"page":"C/product.html","problems":0,"sizes":{"18":42,"24":11,"58.71":1},"texts":54,"theme":"dark","w":1440}
audit product.html --w 390 --h 844
{"h":844,"height":2334,"jump":1.67,"longestLine":35,"lowestLc":76.6,"page":"C/product.html","problems":0,"sizes":{"18":38,"24":11,"30":1},"texts":50,"theme":"as authored","w":390}
audit evidence.html
{"h":900,"height":1821,"jump":7.71,"longestLine":60,"lowestLc":77,"page":"C/evidence.html","problems":1,"sizes":{"18":39,"24":3,"30":2,"138.71":2},"texts":46,"theme":"as authored","w":1440}
  FAIL clipped: 320 px: Measure, medianNixOS defaultmo
audit evidence.html --theme dark
{"h":900,"height":1821,"jump":7.71,"longestLine":60,"lowestLc":74,"page":"C/evidence.html","problems":1,"sizes":{"18":39,"24":3,"30":2,"138.71":2},"texts":46,"theme":"dark","w":1440}
  FAIL clipped: 320 px: Measure, medianNixOS defaultmo
audit evidence.html --w 390 --h 844
{"h":844,"height":2496,"jump":7.71,"longestLine":43,"lowestLc":77,"page":"C/evidence.html","problems":3,"sizes":{"18":39,"24":3,"30":2,"138.71":2},"texts":46,"theme":"as authored","w":390}
  FAIL clipped: 320 px: Measure, medianNixOS defaultmo
  FAIL clipped: 200% text: Measure, medianNixOS defaultmo
  FAIL clipped: reader spacing: Measure, medianNixOS defaultmo
audit a4.html --fixed --a4 --w 794 --h 1123
{"h":1123,"height":1123,"jump":3,"longestLine":62,"lowestLc":76.6,"page":"C/a4.html","problems":0,"sizes":{"16":21,"24":8,"48":1},"texts":30,"theme":"as authored","w":794}
audit slide.html --fixed --factor 0.6667 --w 1920 --h 1080
{"h":1080,"height":1080,"jump":4.44,"longestLine":16,"lowestLc":76.6,"page":"C/slide.html","problems":0,"sizes":{"18":1,"24":6,"32":5,"80":2},"texts":14,"theme":"as authored","w":1920}
audit stylescape.html --fixed --w 1920 --h 1080
{"h":1080,"height":1080,"jump":12.44,"longestLine":54,"lowestLc":73.1,"page":"C/stylescape.html","problems":0,"sizes":{"18":45,"24":7,"36":2,"60":3,"224":1},"texts":58,"theme":"as authored","w":1920}
```

- `evidence.html` at 320 px, `external`: the link wraps, its icon follows the last word, and the
  check measures from the first line. Measured from the last line: 6.3 px after the word, 0.03 px off
  the middle of the line (`out/evidence-320-end.png`).
- `stylescape.html`, "there once": the board shows each action once, as a specimen.
- `evidence.html`, "clipped": the head of the table, the failure the kit names.
- The middle of what is drawn, computed: 0.2 px above the middle of the capitals at 18 px, for all four.
- `a4.pdf`: one page, tagged, no image inside: the icons are vectors.

## Not seen

Forced colours, a printed sheet, a real screen at scale 1, a browser other than Chromium, a critic
with an empty context.
