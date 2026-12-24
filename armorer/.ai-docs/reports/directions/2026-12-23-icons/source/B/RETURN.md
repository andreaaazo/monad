<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Route B: a sign weighs what it asks of you

## The idea and its chain

**A sign weighs what it asks of you.** Solid asks, line tells; each has a whole and a half.

| | Whole | Half |
| --- | --- | --- |
| Solid: it asks | error, "act now": the whole square, 71% ink | warning, "take care": the triangle, half of that square, 38% |
| Line: it tells | information, "know this": the whole ring, 27% | success, "nothing to do": half of that ring with its check, 19% |

- **Fact.** The four states do not ask the same of a reader (Carbon, "Status indicators", quoted in the brief of this route), and size is among what undoubtedly guides the eye, luminance polarity probably (Wolfe and Horowitz, 2017, same place). The drafts have one weight of line: in a list blurred by 4 px their signs are faint outlines, all as light as each other (`squint.png`, left).
- **Reading.** What a state asks can be said by the one thing an icon always has, its ink; outline and colour then confirm it.
- **Form.** Two solid signs and two in line. The outlines come from the ink: the square holds the most, a triangle on the same base and height is half of it, the ring is the shortest line that closes round a mark, half a ring does not close. The "!" stands only in the signs that ask.
- **The alternative it beat.** Four even steps of ink (`wide-1.png`, 4 and 5). At 18 px three weights are told at a glance, full, half and line; between 27% and 19% the eye reads the opening of the ring and the place of the sign, not the weight. So the system is two pairs, not a scale of four.
- **The comparison that decided.** `squint.png`: on the right the two errors stay as two dark masses, the warning as a smaller one, and the success sinks into its line.

The construction: box of 16, shapes on 14, stroke and cut mark 1.5, flat ends, corner 2 on the square and 0.75 on the points of the triangle, the radius of the tips of the arrows in the set. The triangle is 14.5 wide before its corners are rounded: an optical correction.

## The place of an icon beside its word

1. **Before its word, what you need first**: what asks (error, warning), what says how to read the words (information), what you can do (copy, try again, delete, search, close, menu, download) and the way back (previous).
2. **After its word, what follows from it**: where it leads (leaves the site, next), its order, what it opens, and that it is done (success).
3. **The distance is half the icon**: 9 px at 18, 8 at 16, 18 at 36. One distance for all.
4. Before, the sign stands on the first line and the words hang beside it. After, it is tied to the last word and never wraps alone.

So down a column of results the left edge holds a letter or a sign that wants reading (`a4.png`). The same rule holds in a list, a note, a cell, a message and a hint, and on a phone.

**Paper in one ink.** In greys the four signs stay apart (`a4-grey.png`), but the words of the error print lighter than those of the information. So the route has a one-ink mode, `data-ink="one"`: the states take the primary ink, and only weight, outline and words are left (`a4-ink.png`). There the two solid signs stand out more than in colour.

## Why the others fell

`wide-1.png`, the steps and the outlines:

| Version | Why it fell |
| --- | --- |
| 1 two steps, known outlines | works, but the octagon reads as a circle at 18 px, and its four outlines have no reason from the ink |
| 2 error alone solid | success and information 0.85 alike: fails the limit |
| 3 warning in line | the warning weighs as little as the information |
| 4 a line under the check | the runner-up: quiet and sharp, but the line belongs to no other sign, so the four are not one system |
| 5 one square filled by level | 0.80 alike; the half-filled sign breaks its mark; success looks like Download |
| 6 solid foot | the triangle fills up at 18 px |
| 7 smaller as it asks less | the small signs look like mistakes of size |
| 8 cross for the error | a cross is Close in this vocabulary |
| 9 solid circle | near the violet node and the chosen radio; the corner of success looks like the link that leaves the site |
| 10 brackets | nearly the ink of the information (23% against 26%), and close to a checkbox |
| 11 parentheses | breaks into three pieces at 18 px |
| 12 as many lines as it asks | the double ring closes into a grey spot |
| 13 broken ring | noisy: the state that asks least vibrates most |
| 14 marks alone | the calmest, but its check is the check of a chosen option: two meanings |
| 15 half a square lying down | does not read as a warning |
| 16 half a ring | kept |

`wide-2.png`: 17 is small; 19 crowds the ring; 20 and 23 lose the outline; 21 leans; 22 is 4 again; 24 looks like Menu; 25 brings back the checkbox and Download; 26 and 27 do not read as a warning; 18 grew, with the narrower triangle of 28.

`wide-3-place.png`, the place: P1, all before, is the safe one, but four ticks stand in the same column as the failure. P3 puts the "i" after its word, where interfaces put a help button. P4, in the margin, is the finest on A4, but a phone has no margin and in the list the margin belongs to the choice. P5 keeps success as loud as the rest. P6 finds the error last. P7 breaks the edge of the words. P8 crowds the words against the solid signs. P2 grew.

`wide-4-refine.png`: the check was raised out of the half ring (S2), the "!" cut longer (E3), the "i" longer (I2). The final triangle lies between W3 and W4.

## What it gives, its risk, its cost

- **Gives.** The rows that need work still show when the list is too blurred to read; the most frequent state stops repeating itself; the signs hold with no colour; the known ring of the "i" can stay, since the solid square cannot be taken for it (0.56).
- **Risk.** (1) Success after its word is unusual, and in a column the words no longer share one edge; whoever wants P1 can have it with these same drawings. (2) Many warnings make a heavy page: a warning must stay rare. (3) At 18 px the half ring with its check is the least sharp of the four. (4) The ring of the information is 0.81 like the arrow of Try again by the same measure; the limit binds only the four signs, and the two never stand in the same place. (5) The triangle is also what the references of Atlassian and Octicons draw for a warning; here its reason is the half of the square.
- **Cost.** Four drawings, one rule of place, one distance and one mode for paper. A sign after its word needs the last word tied to it in the markup.
- **Not seen.** Real paper, a real screen at scale 1, a reader other than the author. Whether people find an error sooner is not measured.
- No source or face outside the kit was needed.

## The checks on the final files

`signs.py B/signs.json`:

```text
OK   signs error/warning 0.65 success/information 0.56 error/information 0.56
  ink, share of the square: {'error': 0.708, 'warning': 0.381, 'success': 0.192, 'information': 0.268}
  drawn from x, y to x, y on 16: {'error': [1.0, 1.0, 15.0, 15.0], 'warning': [1.2, 1.15, 14.8, 15.0], 'success': [1.0, 1.05, 15.0, 15.0], 'information': [1.0, 1.0, 15.0, 15.0]}
```

`sh B/checks.sh`, then the audit of the stylescape. The clipped head of the table of `evidence.html` is the known failure of the shared page.

```text
{"icons":20,"lowestLc":76.6,"offTheLine":0.05,"page":"B/product.html","problems":0,"sizes":["18.0","16.0"],"strokeOverStem":["0.88"],"theme":"as authored","w":1440}
{"icons":20,"lowestLc":73.1,"offTheLine":0.05,"page":"B/product.html","problems":0,"sizes":["18.0","16.0"],"strokeOverStem":["0.88"],"theme":"dark","w":1440}
{"icons":21,"lowestLc":76.6,"offTheLine":0.05,"page":"B/product.html","problems":0,"sizes":["18.0","16.0"],"strokeOverStem":["0.88"],"theme":"as authored","w":390}
{"icons":21,"lowestLc":76.6,"offTheLine":0.05,"page":"B/product.html","problems":0,"sizes":["18.0","16.0"],"strokeOverStem":["0.88"],"theme":"as authored","w":320}
{"icons":11,"lowestLc":77,"offTheLine":0.05,"page":"B/evidence.html","problems":0,"sizes":["18.0"],"strokeOverStem":["0.88","1.08"],"theme":"as authored","w":1440}
{"icons":11,"lowestLc":74,"offTheLine":0.05,"page":"B/evidence.html","problems":0,"sizes":["18.0"],"strokeOverStem":["0.88","1.08"],"theme":"dark","w":1440}
{"icons":11,"lowestLc":77,"offTheLine":0.05,"page":"B/evidence.html","problems":0,"sizes":["18.0"],"strokeOverStem":["0.88","1.08"],"theme":"as authored","w":390}
{"icons":11,"lowestLc":77,"offTheLine":0.05,"page":"B/evidence.html","problems":0,"sizes":["18.0"],"strokeOverStem":["0.88","1.08"],"theme":"as authored","w":320}
{"icons":5,"lowestLc":76.6,"offTheLine":0.06,"page":"B/slide.html","problems":0,"sizes":["24.0"],"strokeOverStem":["0.88"],"theme":"as authored","w":1920}
{"icons":9,"lowestLc":76.6,"offTheLine":0.18,"page":"B/a4.html","problems":0,"sizes":["16.0"],"strokeOverStem":["0.88"],"theme":"as authored","w":794}
{"icons":9,"lowestLc":96.8,"offTheLine":0.18,"page":"B/a4-ink.html","problems":0,"sizes":["16.0"],"strokeOverStem":["0.88"],"theme":"as authored","w":794}
{"h":900,"height":1069,"jump":3.26,"longestLine":67,"lowestLc":76.6,"page":"B/product.html","problems":0,"sizes":{"18":45,"24":11,"58.71":1},"texts":57,"theme":"as authored","w":1440}
{"h":900,"height":1069,"jump":3.26,"longestLine":67,"lowestLc":73.1,"page":"B/product.html","problems":0,"sizes":{"18":45,"24":11,"58.71":1},"texts":57,"theme":"dark","w":1440}
{"h":844,"height":2334,"jump":1.67,"longestLine":35,"lowestLc":76.6,"page":"B/product.html","problems":0,"sizes":{"18":41,"24":11,"30":1},"texts":53,"theme":"as authored","w":390}
{"h":900,"height":1821,"jump":7.71,"longestLine":60,"lowestLc":77,"page":"B/evidence.html","problems":1,"sizes":{"18":40,"24":3,"30":2,"138.71":2},"texts":47,"theme":"as authored","w":1440}
  FAIL clipped: 320 px: Measure, medianNixOS defaultmo
{"h":900,"height":1821,"jump":7.71,"longestLine":60,"lowestLc":74,"page":"B/evidence.html","problems":1,"sizes":{"18":40,"24":3,"30":2,"138.71":2},"texts":47,"theme":"dark","w":1440}
  FAIL clipped: 320 px: Measure, medianNixOS defaultmo
{"h":844,"height":2496,"jump":7.71,"longestLine":43,"lowestLc":77,"page":"B/evidence.html","problems":3,"sizes":{"18":40,"24":3,"30":2,"138.71":2},"texts":47,"theme":"as authored","w":390}
  FAIL clipped: 320 px: Measure, medianNixOS defaultmo
  FAIL clipped: 200% text: Measure, medianNixOS defaultmo
  FAIL clipped: reader spacing: Measure, medianNixOS defaultmo
{"h":1080,"height":1080,"jump":4.44,"longestLine":16,"lowestLc":76.6,"page":"B/slide.html","problems":0,"sizes":{"18":1,"24":6,"32":5,"80":2},"texts":14,"theme":"as authored","w":1920}
{"h":1123,"height":1123,"jump":3,"longestLine":62,"lowestLc":76.6,"page":"B/a4.html","problems":0,"sizes":{"16":21,"24":8,"48":1},"texts":30,"theme":"as authored","w":794}
{"h":1123,"height":1123,"jump":3,"longestLine":62,"lowestLc":85.4,"page":"B/a4-ink.html","problems":0,"sizes":{"16":21,"24":8,"48":1},"texts":30,"theme":"as authored","w":794}
{"h":1080,"height":1080,"jump":4.89,"longestLine":58,"lowestLc":73.1,"page":"B/stylescape.html","problems":0,"sizes":{"18":40,"24":10,"28":2,"88":2},"texts":54,"theme":"as authored","w":1920}
```

The PDF: one page of A4, tagged, 0 images inside by `pdfimages`, so the signs are vectors.
