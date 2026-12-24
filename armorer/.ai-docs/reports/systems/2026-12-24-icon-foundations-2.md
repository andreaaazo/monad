<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the icon foundations, corrected, 2026-12-24

- Skill: `/sistema-progetta`
- Commit: 083ff4b, with the style sheet of the token outputs at `f2fa873` and the Go code of `origin/main` at `9813993`
- Answers: `.ai-docs/reports/crits/2026-12-24-design-systems-icon-foundations.md`, findings 1 to 4, 6 to 9, 11 to 16, 19 and 20, "ready with fixes"
- Corrects: `.ai-docs/reports/systems/2026-12-24-icon-foundations.md`, which stays as the photo of the first round. What is not named here is unchanged.

## Summary

- The idea is unchanged: an icon takes its size, ink and line from its word. Now it stands in a small box with a line of its own, so the rule also holds in a flexible row, a cell, a list and beside a very long word.
- "!" and "i" are open at small sizes; Search loses its word only when that keeps its row on one line; a printed web page has one ink for the states.
- Level: full, as the crit it answers, with no new crit. The user signed on 2026-12-24.

## Goals

Terms. *Flexible row*: a CSS `flex` container; its direct children are its *items*. *Tie*: icon and nearest word on one line. *Hang*: the lines after the first start under the word, not under the icon.

| Finding | Fix | Seen in |
| --- | --- | --- |
| 1 · Shrinks and leaves the line in a flexible row | the box: size and line hold in eight places | `places.png`; `source/measures/line.txt` |
| 2 · Moves a second paragraph, a control, a list | hang by a margin on the icon, no longer by an indent that children inherit | `places.png`, 3 and 4 |
| 3 · Needs the first word in an element of its own | none needed: the words may be plain text; a long word breaks inside | `places.png`, 5 and 6; `target.txt`, "The tie" |
| 4 · "!" and "i" close up | a gap of 1.5 in place of 1 (ADR 0049) | `marks-enlarged.png` |
| 6 · Search and Close lose a word that fits | the word leaves only if its row then stays on one line | `target.txt`, "The header of Product" |
| 7 · The test of the line passes on rejected ways | four positions, eight places, and four wrong ways that must fail, and do | `line.txt` |
| 8 · Most of the target has no test | one check, proved on a page of 12 seeded faults | `source/target.js`; `target.txt` |
| 9 · Increment 1 does not say what it waits for | each increment names it; one ink on paper comes first | "Plan" |
| 11 · "Met" for less than was run | 68 combinations in Chromium, 16 in Firefox: 0 faults. 52 different pairs of colours, not 104 | `target.txt`, `pairs.txt` |
| 12 · `icon.gap` has no tier, grammar or origin | semantic; `icon.<property>`; 8 px beside a text of 18 | "Tokens" |
| 13 · A state in a cell needs a rule of the page | part of the rule: the row stands on the first line of the state | `places.png`, 7 and 8 |
| 14 · A printed web page | one ink (ADR 0050) | `target.txt`, "On paper" |
| 15 · A download link runs back under its icon | it hangs, as a state does | `evidence-320-*.png`, outside |
| 16 · The arrow takes the edge of a column of numbers | there it stands before the word (ADR 0052) | `arrow.png`, outside |
| 19 · A picture with no source | made by `source/montage.py` | `sheet-colour-or-one-ink.png` |
| 20 · The chosen run under forced colours | the sample page fills the node with `Highlight` | `product-forced-*.png`, outside |

Pictures that show drawings of Atlassian's set stay outside the repository until its licence is in it: `~/.local/share/armorer/systems/2026-12-24-icon-foundations-2/`.

## Non-goals

- Components. The header, the message and the table of the sample pages are samples.
- A second drawing for 18 px at scale 1: the user accepted that strokes fall between pixels (ADR 0046).
- What the first design left out: moving icons, icons in Brand, the shell of monadOS, right-to-left languages.

## Foundations

### The box

![The rule in eight places](2026-12-24-icon-foundations-2/places.png)

The icon is a `span` that holds the drawing. The box has the line of its text, so when a flexible row makes it an item, its line and that of the sentence still agree.

| Option | In a flexible row | What a product must write | Tie |
| --- | --- | --- | --- |
| **A box with its line** (chosen) | size and line hold: at most 0.38 px off | the box, then the words as they are | holds |
| The fixes the crit tried | the size holds, not the line, so the row is forbidden to icons | the first word cut out into its own element | holds |
| A grid of two columns | holds | all the words in one element: a loose `<code>` becomes a column | not needed |

- Why it wins: a ban is a hope, and cutting out the first word fails when it is code or a link. Here plain text works.
- Strongest case for the crit's fixes: no element is added. But the first word needs one there, so the count is the same.
- Cost: one `span` for each icon.

### Line

Distance between the middle of the icon and that of the capitals, in drawn pixels. Worst of four positions on the page, at 16, 18 and 36 px. The limit is 0.5.

| Place | Chromium, scale 1 | Chromium, scale 2 | Firefox, scale 1 | Firefox, scale 2 |
| --- | --- | --- | --- | --- |
| All eight, each alike | 0.00, 0.38, 0.00 | 0.00, 0.25, 0.12 | 0.00, 0.38, 0.00 | 0.00, 0.25, 0.11 |
| *Must fail*: not rounded | 0.00, 0.62, 1.00 | fails | fails | fails |
| *Must fail*: by hand, −0.125 em | 0.00, 0.62, 1.00 | fails | fails | fails |
| *Must fail*: no box, centred | 1.00, 0.62, 0.00 | fails | fails | fails |
| *Must fail*: no box, on the baseline | 2.00, 2.38, 5.00 | fails | fails | fails |

- The eight places: a line of text, a block that hangs, a flexible row on the baseline, centred and stretched, a grid, a flexible button, a cell.
- A trap for the test: with the scale emulated by its protocol, Firefox showed 0.75 px. With its own scale it shows 0.25. A browser is measured at its own scale.

### Tie

Two parts, and neither is enough alone: the box does not wrap, and an invisible character on the side of the word (U+2060, the word joiner) joins them. The character is written by CSS, so it is never copied.

Widths, of the 401 from 60 to 460 px, at which the icon leaves its word:

| Way | A long word, Chromium and Firefox | A link before, in a sentence | A link after |
| --- | --- | --- | --- |
| **Both** | 0, 0 | 0, 0 | 24, 0 |
| The box alone | 384, 0 | 21, 0 | 91, 0 |
| The character alone | 384, 384 | 37, 37 | 70, 70 |
| Neither | 384, 384 | 21, 37 | 91, 91 |

- The 24 are the widths of 60 to 83 px, where "GitHub" and its icon do not fit together. The narrowest column of Monad is 256 px.
- Safari was not tried. The public tests say that the box holds there (`line-breaking-atomic-nowrap-001`, passed by Safari 27.3) and that the character alone does not (`-005`, failed by all three browsers).

### Hang

- An icon that starts a block or a control hangs: a state, a link on its own line, the words of a button. In the middle of a sentence it does not; it only stays tied.
- The space is a padding of the block, and the icon goes back into it with a margin. Nothing is inherited.

### Where the rule does not hold

| Place | What happens | What to do |
| --- | --- | --- |
| The icon is inside a paragraph of the block that hangs | the icon starts 26 px in, and nothing hangs | the icon is the first child of the block |
| A flexible row with its own `gap` | the distance doubles, 16 px | the row has no gap: the icon brings it. The check sees it |
| A sentence that wraps in a row that centres | the icon goes to the middle of the paragraph, 28 px down on three lines | align on the baseline. The check sees it |
| Beside Barlow, Literata, or a weight over 500 | off the line, or too thin (ADR 0046) | no icon. The check sees it |
| A browser zoomed to 125%, or a text of 19 to 34 px | up to 1 px off, as measured in the first design | accepted; no such text carries an icon |

### The word that leaves

The word of `search` or `close` leaves only when leaving keeps its row on one line. A row that can wrap keeps every word.

- In the header of Product, "Search" stands alone from 286 to 356 px of window. Narrower, the header goes on more lines, and the word comes back. The first design hid it under 1248 px.
- "Close" never loses its word: the sentence wraps beside it, or the button goes under. `close` stays in the closed list for a row that cannot do that.
- The limits are in `rem`, so they follow the text of the reader. At 200% the word leaves from 572 to 713 px, and would fit from 699: 15 px too early, half a rem, accepted.

### The four signs

![Before and now](2026-12-24-icon-foundations-2/signs-light.png)

![The same on dark](2026-12-24-icon-foundations-2/signs-dark.png)

![The marks at 16 and 18 px, scale 1, enlarged six times: before on the left, now on the right](2026-12-24-icon-foundations-2/marks-enlarged.png)

- `warning`: stem from 6 to 9, dot from 10.5 to 12. `info`: dot from 5 to 6.5, stem from 8 to 11.
- An empty row now parts dot and stem at 16 px in both, and at 18 px in "i". At 18 px "!" is better, not open: accepted with ADR 0049.
- The worst pair is still `error` and `success`, 0.66 of a limit of 0.75, drawn by the browser at 16, 18 and 20 px. Of the 153 pairs of the whole list one is over, `success` and `retry`, 0.80, as before.

### The arrow of the order

In a column of numbers, set to the right, the arrow stands before the word: "↓ Times". Word and numbers end on one edge.

| Option | Word on the edge of its numbers | Whose arrow it is | Edge of the table |
| --- | --- | --- | --- |
| As signed: after, on the edge | no, 26 px in | clear | kept |
| After, outside the edge | yes | doubtful: "monados ↓ Times" | crossed by the last column |
| After, with a slot in each row | yes | clear | lost, and moves with the order |
| **Before** (the user decided, ADR 0052) | yes | clear | kept |

## Colour

- No new colour. 52 different pairs of ink and ground, 26 in each theme: **none is under Lc 45**, the lowest is a disabled control in dark, 59.7.
- **On paper** the four states take the ink of the text: 18 of 18 combinations of theme, system and context, Brand included, and on a screen all 18 keep their colours.

![A sheet in colour and in one ink, then both in grey](2026-12-24-icon-foundations-2/sheet-colour-or-one-ink.png)

- Under forced colours each icon has the ink of its word, on both pages, light and dark.

## Tokens

- `icon.gap`: tier semantic, type `number`, 0.4444, in ems of the word. Its origin is 8 px beside a text of 18, or 4/9; the token says it in its description.
- The grammar gains a line: `icon.<property>`. A property is a word, never a size.
- The four aliases of one ink are written once, `color.state.* → color.text.primary`. The style sheet uses them when a page is printed, and `medium` = `sheet` will use the same ones.

```css
.icon { white-space: nowrap; }
.icon > svg { inline-size: 1em; block-size: 1em; vertical-align: round((1cap - 1em) / 2, 1px); }
.icon-before { margin-inline-end: calc(var(--icon-gap) * 1em); }
.icon-after { margin-inline-start: calc(var(--icon-gap) * 1em); }
.icon-before::after, .icon-after::before { content: "\2060"; }
.icon-hang { display: inline-block; vertical-align: top; text-align: start; padding-inline-start: calc((1 + var(--icon-gap)) * 1em); }
.icon-hang > .icon-before:first-child { margin-inline-start: calc((1 + var(--icon-gap)) * -1em); }
```

```html
<p class="icon-hang"><span class="icon icon-before" aria-hidden="true"><svg>…</svg></span>Not loaded: the file was not found.</p>
<a href="…">The script, on GitHub<span class="icon icon-after" aria-hidden="true"><svg>…</svg></span></a>
```

The names of the classes are a sketch, and `/progetta` fixes them. The markup should be generated, so that nobody writes it by hand.

## Patterns and guidelines

Added to those of the first design:

| Do | Do not |
| --- | --- |
| the icon, then the words as they are | cut the first word out |
| no `gap` in a row that holds an icon | a second distance beside `icon.gap` |
| let the control go under its sentence | hide a word to save a line that can wrap |
| "↓ Times" over numbers, "Name ↓" over words | the arrow between a word and the edge of its numbers |

## Governance and doors

- The doors of the first design stand. Two rows change, both from 1.0.0:

| One-way door | Plan |
| --- | --- |
| One ink on a sheet and in print | a change of meaning of `color.state.*`: a major version |
| The names of the classes and the shape of the markup, once built | an alias marked deprecated for one major version |

- A new drawing with the same meaning, as the two of this round, is a changed value: a line in the changelog, and a new measure of likeness.

## Pre-mortem

It is a year later, and the products copy around the icons. The likeliest reasons:

1. **A drawing is pasted with no box**, from the site of the set. It shrinks in the first flexible row. Changed for this: the markup is generated, and the check says "not the size of its word".
2. **A row adds its own gap.** It looks only a little wide. Changed for this: the check measures the distance.
3. **The works not merged yet change under it.** Each increment names the ones it waits for.

## Tests

| Test | Level, where | Confirms |
| --- | --- | --- |
| `icons.json` follows its schema; one file for each name, one name for each file | unit, Go | the names |
| Each file of the set has the hash of its origin; any other file is refused | unit, Go | the licence, the base |
| Each paint of a file is `currentcolor` or `none` | unit, Go | the ink of the word |
| Each ink on each surface, over Lc 45 | unit, Go, with `internal/contrast` | the target |
| The four signs at 16, 18 and 20 px: no pair over 0.75, written in the test as a number | the pinned browser, with the unit tests | ADR 0045, ADR 0049 |
| The line: eight places, four positions, three sizes, at most 0.5 px; "not rounded" and "no box" must fail | the same | ADR 0046, ADR 0051 |
| The target, by `target.js`: size, ink, distance, tie, face, weight, hidden from assistive technology, name of a lone control, 44 px, a state in words, nothing sideways, no word away with room. In light, dark and forced colours, at 320, 390, 1200 and 1440 px, text at 100 and 200% | the same | ADR 0044, ADR 0042 |
| The page of 12 seeded faults: each one is seen | the same | that the test above can fail |
| Printed, in each theme and context, the four states equal the ink of the text | the same | ADR 0050 |
| With `medium` = `sheet`, the same | unit, Go | ADR 0048 |
| `reuse lint` with the first file of the set | the fast checks | the licence |

- The whole run, all pictures included, takes under 30 seconds on the machine of the user.
- For a person: the owner names the four signs on a printed page.

## Plan

Each is a green pull request, reverted alone. None can start today; each says what it waits for.

| # | Increment | Waits for | Touches | Tests |
| --- | --- | --- | --- | --- |
| 1 | **One ink in print** | the token outputs, with their browser, merged | the four aliases in `tokens/`; the generator of the style sheet; `tokens/generated/armorer.css`; the changelog | printed states |
| 2 | **The first sign** | 1; Inter, from the open fonts; the first page with a state | `icons/` with the signs of that page, `icons.json`, its schema; `icon.gap`, and `number` in `internal/dtcg`; the seven rules; the changelog | names, paints, contrast, likeness, line, target, faults |
| 3 | **The first icon of the set** | 2; the first page that needs one | the file as at its origin, its hash; `LICENSES/Apache-2.0.txt`; `../REUSE.toml` | hash, `reuse lint` |
| 4 | **One ink on a sheet** | 1; `medium`, from the type foundations | the four aliases in the file of `sheet` | equal inks |

- No sheet carries a state before increment 4.
- Told to the type foundations: once a sheet has one ink, a state word there needs no `strong`.

## To decide and sign-offs

| Question | Recommended | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| Where the arrow of the order stands in a column of numbers | before the word; against outside the edge, a slot, and as signed | before the word (ADR 0052) |
| The corrected foundations | sign | signed (ADR 0051) |

Answered in the crit, and drawn here: the gap of 1.5 and the four signs as a family (ADR 0049), one ink in print (ADR 0050).

## Independent critique

- Level: full, as the crit it answers. No subagent ran: this run makes the fixes of a crit "ready with fixes", which asks no new crit.

## Sources

- The crit with its folder, the first design with its source, the brief, ADRs 0042 to 0050, `topics/icons.md`, `topics/colour.md`.
- Figma, *Main*: Brand Foundations and Color Specification, read again on 2026-12-24. The five frames are identical, pixel by pixel, to those of the first design.
- Web Platform Tests at `38815ba`, `css/css-text/line-breaking/`, and their results on wpt.fyi, read on 2026-12-24: Chrome 159, Firefox 162, Safari 27.3.
- The token outputs at `f2fa873`, read in their worktree; not merged on 2026-12-24.
- Tools: Chromium 159.0.8154.58 and Firefox 158.0, driven by `source/shoot.mjs` of the first design and `source/firefox.mjs`; Pillow and NumPy; Go through mise. `source/README.md` says how to run them.

Could not be verified:

- Safari, forced colours on Windows, a page printed on paper, a real screen of scale 1.
- In Firefox the target was run with the text at 100%, at scale 1, with no forced colours.
- The four signs were not shown again to a reader with no context: the crit already showed them corrected.
