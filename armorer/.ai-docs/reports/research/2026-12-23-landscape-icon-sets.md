<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of icon sets in design systems, 2026-12-23

- Skill: /ricerca-analizza
- Commit: `bf58af6` in the worktree `.claude/worktrees/icon-landscape`.
- Decision it serves: the brief of the icons of Armorer. Colour (ADR 0018), the four families (ADR 0028, ADR 0029) and the direction of the type (ADR 0030, ADR 0031, ADR 0032) are fixed (the user decided). The shell of monadOS and each application stay out (the user decided).

## Summary

- **The question:** how do design systems and open sets build their icons, which of them may a public AGPL repository hold, and what agrees with the type already signed? Landscape, normal level.
- **The canvas is not the size of an icon.** On the same canvas the circle of a set takes from 70% to 100% of it, and the stroke from 5% to 12.5%. Two sets with the same number on the label do not match.
- **A stroke near the signed stems exists at 16 or at 20 px.** Inter 400 at 18 px has stems of 1.56 px, Inter 500 at 16 px of 1.71. Octicons, Atlassian, Codex and Phosphor Bold come within 12% of both at 16 px, Lucide, Tabler, Material Symbols and Spectrum 2 at 20. That one icon size can then serve both texts is a reading, not a test with people.
- **The licence is in the file, not in the registry.** Fifteen of the 17 sets measured fit a public AGPL repository. Remix Icon and Polaris have terms of their own, and SF Symbols is for Apple products only.
- **The user's choices, in ADR 0041:** one open set with flat ends as the base, out of Material Symbols, Atlassian and Lucide; Armorer draws the four signs of state.

## Questions

| What must we learn? | What waits on it |
| --- | --- |
| How do the systems set grid, stroke, corners and sizes, and where do they agree? | The rules of drawing of the brief: what it follows and what it leaves |
| What makes an icon agree with the signed type? | The stroke, the size and the alignment beside text at 18 on 28 px and controls at 16 px |
| Which sets may a public AGPL repository hold and change? | Whether a set can be a base at all |
| Adopt a set, or draw one? | The scope and the cost of the icon foundations |

## Method

- **Terms.** *Canvas*: the square an icon is delivered in. *Live area*: the part of the canvas the drawing may fill. *Keylines*: the reference square, circle and rectangles that give icons of different shape the same visual size. *Stroke*: the thickness of a line; *end* (or cap): how a line finishes, round or flat; *join*: how two lines meet. *Stem*: the thickness of a vertical stroke of a letter. *Cap height*: the height of a capital. *Native drawing*: a file drawn for one size. *Optical size*: an axis of a font that redraws it for a size. *Scale 1 and 2*: one or two device pixels for each CSS pixel. *Lc*: the contrast that APCA gives.
- **The sets.** 17 were measured: nine made by a company or a project for its own design system (Material Symbols, Carbon, Fluent, Octicons of Primer, Atlassian, Polaris, Spectrum 2, Cloudscape, Codex of Wikimedia) and eight made to be adopted (Lucide, Tabler, Phosphor, Heroicons, Iconoir, Bootstrap Icons, Remix Icon, Radix Icons). SF Symbols and Font Awesome Free were read for their terms only. Chosen by hand: a set may be missing.
- **The sample.** The same 16 concepts in each set: search, settings, close, check, chevron, arrow, download, copy, delete, information, warning, file, external link, calendar, code, lock. Spectrum 2 has no plain arrow, so it has 15. The nearest icon was picked by eye; Polaris has no plain "copy", so its "duplicate" stands in. The space around the drawing was measured on up to 400 icons of each set, taken at random with a fixed seed.
- **The measures**, on each set's default outline drawing: *stroke*, the thickness along the centre line of the drawing at 1024 px: the median around its most frequent value in each icon, then the median of the 16, so a second thickness inside an icon does not show; *corner*, the radius of the lower left corner of the calendar and of the file; *blur*, an index of soft edges: the sum of 4a(1 − a) over the sum of a, where a is how much of a pixel is covered; it is 0 when every pixel is full or empty, grows with pixels covered in part, and can pass 1; *lost contrast*, the share of the length of the strokes whose fullest pixel drops under Lc 45 (ADR 0006) with the signed ink of an error on the page. The stems, heights and line boxes come from the font files.
- **What agrees with text** is read from two guides that ask for it: "match the weights of interface icons and adjacent text" (Apple), "Use the same optical weight for your symbol and text" (Material). Here it is the ratio of the stroke to the stem of a lowercase letter. It is a measure of thickness, not of perception.
- **The renders** use the signed colours and families, in Chromium 159, at scale 1 and 2, light and dark. They hold drawings of others, so they stay outside the repository, in `~/.local/share/armorer/research/2026-12-23-landscape-icon-sets/`; the 20 screenshots of the sources are in `~/.local/share/armorer/references/`, under `icons-*`.
- **Tools.** resvg through `resvg-py`, scikit-image 0.26.0, NumPy 2.5.5, fontTools, `apca-w3` 0.1.9, Chromium 159.0.8154.58. Scripts, results, versions and hashes: `source/`.
- **Limits.**
  - No reader took part: nothing here measures recognition, speed or taste. No source gives a tolerance for the ratio of stroke to stem: where this report says that a stroke agrees, it means a ratio from 0.88 to 1.12, a band chosen by the author on the renders.
  - The 16 concepts are common and simple; a set can be weaker on rare or detailed ones, and blur there was not measured.
  - Blur and lost contrast come from one renderer that covers pixels by area, with the icon on whole pixels; they are not seen on a real screen, on macOS or on Windows.
  - ARC takes the declared colour as the preferred measure, so lost contrast is stricter than conformity.
  - A4 in print was computed, not printed. Forced colours were not rendered.

## Evidence

### Licence and upkeep

Read on 2026-12-23. "Files" counts the outline icons of the size measured.

| Set | Version | Licence, read in its file | Last commit | Files |
| --- | --- | --- | --- | --- |
| Lucide | 1.95.0, 2026-12-22 | ISC, and MIT for the icons derived from Feather | 2026-12-22 | 2529, of which 2203 distinct |
| Tabler | 3.61.0, 2026-12-21 | MIT | 2026-12-22 | 5719 |
| Material Symbols | fonts at `10ecc1479061`, 2026-10-23 | Apache-2.0 | 2026-10-23 | 4304 names, 4004 distinct |
| Spectrum 2 | 1.9.0, 2026-12-02 | Apache-2.0 | 2026-12-22 | 412 |
| Carbon | 11.94.0, 2026-12-16 | Apache-2.0 | 2026-12-23 | 2644 |
| Fluent | 1.1.348, 2026-12-09 | MIT | 2026-12-14 | 2882 |
| Octicons | 19.44.0, 2026-12-17 | MIT | 2026-12-17 | 409 |
| Atlassian | 38.5.1, 2026-12-15 | Apache-2.0 | mirror, not read | 377 |
| Cloudscape | 3.0.1441, 2026-12-17 | Apache-2.0 | 2026-12-22 | 150 |
| Codex | 2.9.0, 2026-12-10 | MIT in the package; its mirror on GitHub says GPL-2.0 | 2026-12-18 | 332 |
| Phosphor | 2.1.1, 2024-03-29 | MIT | 2026-01-06 | 1512 |
| Heroicons | 2.2.0, 2024-11-18 | MIT | 2026-05-12 | 324 |
| Iconoir | 7.12.2, 2026-11-04 | MIT | 2026-11-04 | 1383 |
| Bootstrap Icons | 1.13.2, 2026-10-08 | MIT | 2026-12-07 | 2078, filled ones included |
| Radix Icons | 1.3.2, 2024-11-14 | MIT | 2025-12-17 | 332 |
| Remix Icon | 4.9.1, 2026-01-29 | Remix Icon License 1.0; the registry says Apache-2.0 | 2026-04-28 | 1539 |
| Polaris | 9.3.1, 2025-03-17 | its own, tied to Shopify | archived | 534 |

### Geometry, measured

Every length is a share of the canvas, so that sets compare; radii are in px on a canvas of 24.

| Set | Canvas | Stroke | Circle | Calendar, width × height | Corner, outer and inner | Ends |
| --- | --- | --- | --- | --- | --- | --- |
| Lucide | 24 | 8.4% | 92% | 83 × 88% | 3.0, 1.0 | round |
| Tabler | 24 | 8.4% | 83% | 75 × 83% | 3.0, 1.0 | round |
| Material Symbols, outlined | 24 | 8.4% | 83% | 75 × 83% | 2.0, 0 | flat |
| Remix Icon | 24 | 8.4% | 83% | 83 × 83% | 1.0, 0 | flat |
| Heroicons | 24 | 6.25% | 81% | 81 × 81% | 3.0, 1.5 | round |
| Iconoir | 24 | 6.25% | 89% | 81 × 85% | 2.8, 1.2 | round |
| Phosphor | 256 | 6.25% | 81% | 75 × 81% | 1.5, 0 | round |
| Carbon | 32 | 6.25% | 88% | 75 × 81% | 1.5, 0 | flat |
| Codex | 20 | 10.0% | 90% | 100 × 85% | 0, 0 | flat |
| Spectrum 2 | 20 | 7.5% | 88% | 80 × 84% | 2.7, 0.9 | round |
| Polaris | 20 | 7.6% | 70% | 65 × 67% | 4.5, 2.7 | round |
| Fluent | 20 | 5.1% | 80% | 70 × 70% | 3.0, 1.8 | round |
| Octicons | 16 | 9.4% | 100% | 88 × 100% | 2.6, 0.4 | round |
| Atlassian | 16 | 9.4% | 100% | 88 × 94% | 3.0, 0.8 | flat |
| Bootstrap Icons | 16 | 6.25% | 100% | 100 × 100% | 3.0, 1.5 | round |
| Cloudscape | 16 | 12.5% | 100% | 88 × 88% | 1.5, 0 | flat |
| Radix Icons | 15 | 6.6% | 88% | 87 × 87% | 2.5, 0.8 | round |

### What the guides ask

| System | Grid and live area | Stroke | Corners and ends | Sizes |
| --- | --- | --- | --- | --- |
| Lucide | 24; 1 px of padding | 2 px | round ends and joins; radius 2 px, 1 px in small shapes | one drawing |
| Material | 24; live area 20; square 18, circle 20, rectangles 20 × 16 | set by the weight axis, to match the type | radius 2, inner corners square in outlined | optical sizes 20, 24, 40, 48 |
| IBM and Carbon | 32; 2 px of padding | 2 px | radius 2 px or its multiples; "Based on details from the IBM Plex® typeface" | "scaled down linearly" to 24, 20, 16 |
| Primer | 16 and 24 | 1.5 px at both | round; radius 1 px | a drawing for 16 and one for 24; 12 only where 16 cannot work |
| Polaris | 20; live area 16; square 13, circle 14, rectangles 14 × 12 | 1.5 px | round; radius 1 to 3 px; "Sharp corners are not allowed, except for intersections and cutouts" | one |
| Atlassian | 16 | 1.5 px | "rounded corners with sharp interior corners and square line caps" | 16; 12 scaled down, "sparingly" |
| Spectrum 2 | 20 | 1.5 px | not stated on the page read | one; "leaving behind the problem of pixel-perfect snapping" |
| Cloudscape | 16 | 2 px, adjusted by the component to the size | join rounded where asked | 16, 20, 32, 48 |
| Codex | 20; a square leaves 1, a circle fills it | 2 px | sharp corners, squared ends | 20, 16, 12 |

Fluent's page gives no rule of geometry for system icons. Tabler's README gives the grid and the stroke (24, 2 px), Phosphor's the size it is designed at (16 px). For Heroicons, Iconoir, Bootstrap Icons, Remix Icon and Radix Icons no guide of geometry was found in what was read: their rows are the measures alone.

On size beside text the guides disagree. Material: "Use the same size for your Material Symbols and text". Carbon: "16px and 20px icons are optimized to feel balanced when paired with 14px and 16px IBM Plex", so 1.14 and 1.25 times. Atlassian: 16 px "balances harmoniously with body text".

Atlassian's guide says sharp inner corners; its files round them by 0.5 px on 16 (`calendar.svg`, `file.svg`, `page.svg`).

### Size and stroke, in the drawings that exist

| Set | Own drawings, each with its stroke |
| --- | --- |
| Fluent | 12: 1.0; 16: 1.0; 20: 1.0; 24: 1.5; 28: 1.5; 32: 2.0; 48: 2.5 px |
| Octicons | 16: 1.5; 24: 1.5 px; two of the 16 concepts also at 12 |
| Material Symbols, weight 400 | 20: 1.5; 24: 2.0; 40: 2.8; 48: 3.0 px |
| Carbon | 32: 2.0 px; 8 of the 16 concepts also at 16, with 1.0 px |
| Heroicons | outline at 24 only; 20 and 16 exist only as solid shapes |
| The other twelve | one drawing, scaled |

### The type it stands beside

| Text | Stem, lowercase and capital | Cap height | Middle of the capitals, and of the lowercase, from the middle of the line |
| --- | --- | --- | --- |
| Inter 400, 18 px | 1.56, 1.65 px | 13.1 px | 0, 1.7 px below |
| Inter 500, 16 px, controls | 1.71, 1.78 px | 11.6 px | 0, 1.5 px below |
| Inter 400, 12 px, secondary | 1.05, 1.11 px | 8.7 px | 0, 1.1 px below |
| Inter 400, 16 px, which is 12 pt | 1.40, 1.48 px | 11.6 px | 0, 1.5 px below |
| Inter 400, 24 and 30 px | 2.04 and 2.51 px, lowercase | 17.5, 21.8 px | 0, 2.4 and 3.1 px below |
| JetBrains Mono 400, 18 px | 1.62, 1.62 px | 13.1 px | 0.1 px above, 1.5 px below |
| Literata 400, 18 px | 1.67, 1.78 px | 12.6 px | 1.5 and 3.3 px below |
| Barlow 500, 59 px | 5.66, 5.66 px | 41.3 px | 3.0 and 8.6 px below |

Every stem of Inter, JetBrains Mono and Barlow ends flat; the dot of the "i" is round in all four families. Barlow rounds its corners by 0.01 em, 0.6 px at 59 px.

### Stroke against stem

The stroke in px at each size, and its ratio to the stem of Inter 400 at 18 px and of Inter 500 at 16 px.

| Stroke of the drawing | Sets | At 16 | At 18 | At 20 | At 24 |
| --- | --- | --- | --- | --- | --- |
| 2 on 24 | Lucide, Tabler, Material Symbols, Remix Icon | 1.33: 0.86, 0.78 | 1.5: 0.96, 0.88 | 1.67: 1.07, 0.97 | 2.0: 1.28, 1.17 |
| 1.5 on 20 | Spectrum 2, Polaris, Material Symbols at optical size 20 | 1.2: 0.77, 0.70 | 1.35: 0.87, 0.79 | 1.5: 0.96, 0.88 | 1.8: 1.15, 1.05 |
| 1.5 on 16 | Octicons, Atlassian, Phosphor Bold | 1.5: 0.96, 0.88 | 1.69: 1.08, 0.99 | 1.88: 1.20, 1.10 | 2.25: 1.44, 1.32 |
| 2 on 20 | Codex | 1.6: 1.03, 0.94 | 1.8: 1.15, 1.05 | 2.0: 1.28, 1.17 | 2.4: 1.54, 1.40 |
| 1 on 16, 1.5 on 24, 2 on 32 | Bootstrap Icons, Phosphor, Heroicons, Iconoir, Carbon | 1.0: 0.64, 0.58 | 1.13: 0.72, 0.66 | 1.25: 0.80, 0.73 | 1.5: 0.96, 0.88 |
| 1 on 15 | Radix Icons | 1.07: 0.68, 0.62 | 1.2: 0.77, 0.70 | 1.33: 0.85, 0.78 | 1.6: 1.03, 0.94 |
| 1 on 20 | Fluent | 0.8: 0.51, 0.47 | 0.9: 0.58, 0.53 | 1.0: 0.64, 0.58 | own drawing, 1.5: 0.96, 0.88 |
| 2 on 16 | Cloudscape | 2.0: 1.28, 1.17 | 2.25: 1.44, 1.32 | 2.5: 1.60, 1.46 | 3.0: 1.92, 1.75 |

The error sign drawn in the chosen type route (ADR 0032) is an octagon in 1.75 px on a canvas of 20, with flat ends and mitred joins (`.ai-docs/reports/directions/2026-12-23-type-language/source/C/product.html`): 1.12 and 1.02. It is a drawing of that route; no ADR fixes the shape.

### Blur and lost contrast, at scale 1

The mean of the 16 concepts. For comparison, a line of Inter measured in the same way gives 0.91 at 400 and 18 px, and 0.81 at 500 and 16 px.

| Drawing | Blur at 16 | At 18 | At 20 | At 24 | Lost contrast at 16, light and dark | At 20 |
| --- | --- | --- | --- | --- | --- | --- |
| Lucide | 0.93 | 0.84 | 0.82 | 0.38 | 0, 0 | 0, 0 |
| Tabler | 0.96 | 0.84 | 0.81 | 0.41 | 0, 0 | 0, 0 |
| Material Symbols, optical size 24 | 0.87 | 0.84 | 0.81 | 0.36 | 0, 0 | 0, 0 |
| Material Symbols, optical size 20 | 1.23 | 0.93 | 0.76 | 0.75 | 13%, 13% | 0, 0 |
| Spectrum 2 | 1.17 | 0.97 | 0.81 | 0.78 | 5%, 6% | 0, 0 |
| Octicons, drawing of 16 | 0.77 | 0.71 | 0.67 | 0.55 | 0, 0 | 0, 0 |
| Atlassian | 0.71 | 0.69 | 0.58 | 0.51 | 0, 0 | 0, 0 |
| Cloudscape | 0.39 | 0.57 | 0.49 | 0.36 | 0, 0 | 0, 0 |
| Codex | 0.79 | 0.61 | 0.32 | 0.55 | 1%, 1% | 0, 0 |
| Heroicons | 1.35 | 1.16 | 1.04 | 0.86 | 24%, 34% | 0, 0 |
| Iconoir | 1.32 | 1.19 | 0.94 | 0.92 | 13%, 28% | 0, 0 |
| Phosphor | 1.00 | 1.24 | 1.10 | 0.80 | 8%, 18% | 0, 0 |
| Carbon, drawing of 32 | 0.80 | 1.23 | 1.09 | 0.79 | 4%, 5% | 0, 0 |
| Phosphor Bold | 0.89 | 0.71 | 0.63 | not measured | 0, 0 | 0, 0 |
| Bootstrap Icons | 0.82 | 1.07 | 0.93 | 0.75 | 4%, 7% | 0, 0 |
| Polaris | 1.09 | 1.03 | 0.82 | 0.65 | 7%, 8% | 0, 0 |
| Remix Icon | 0.87 | 0.89 | 0.85 | 0.37 | 0, 0 | 0, 0 |
| Radix Icons | 1.28 | 1.25 | 0.93 | 0.85 | 5%, 6% | 1%, 1% |
| Carbon, drawing of 16, 8 icons | 1.06 | | | | 10%, 10% | |
| Octicons, drawing of 24 | | | | 0.79 | | |
| Fluent, own drawings of 16, 20 and 24 | 0.96 | not measured | 0.97 | 0.80 | 5%, 12% | 5%, 13% |

At 18 px, the sets with 1.13 px or 1.2 px (Bootstrap Icons, Carbon, Heroicons, Iconoir, Phosphor, Radix Icons) lose from 5% to 14%. At scale 2 no set loses contrast at 16, 18, 20 or 24 px.

### Signs of the four states

Read on a render of the candidates of each set (`signs.png`). All 17 sets draw the warning as a triangle with a mark, and the information as a circle with an "i". The error has three shapes:

- an octagon with a mark in eight sets: Lucide (`octagon-alert`, `octagon-x`), Tabler (`alert-octagon`), Phosphor (`warning-octagon`), Bootstrap Icons (`exclamation-octagon`, `x-octagon`), Octicons (`stop`), Material Symbols (`report`), Remix Icon (`spam-2`), and Codex (`error`), solid;
- a diamond with a mark in Atlassian, solid; Polaris and Spectrum 2 have an outline one too (`AlertDiamond`);
- a circle with a mark in the rest. Carbon and Iconoir have an octagon with no mark.

## Findings

Each finding states what was observed, then what it means for the brief.

1. **Grid: a shared number hides different sizes.** *Observed:* six of the 17 sets use a canvas of 24, four of 20, four of 16, and one each of 15, 32 and 256. On it the circle spans from 70% (Polaris) to 100% (Octicons, Atlassian, Bootstrap Icons, Cloudscape). Where a guide gives keylines, the square is smaller than the circle: 18 against 20 in Material, 13 against 14 in Polaris, 18 against 20 on Lucide's centre lines. *Means:* the brief must fix the live area and the keylines, not only the canvas; and icons of two sets cannot stand together, whatever their label says.
2. **Stroke: one thickness in most sets, never one across sets.** *Observed:* in 13 sets the 16 concepts share one stroke, within 3%. Bootstrap Icons goes from 1.0 to 1.5 px and Radix Icons from 0.85 to 1.25; Atlassian and Codex mix in solid shapes. Across sets the stroke goes from 5.1% to 12.5% of the canvas: five sets hold 1.5 on 24 or its equal, four hold 2 on 24. *Means:* a drawn icon beside a set must take the set's stroke, which `.ai-docs/craft.md` already asks.
3. **Accord in weight: the stroke and the size are one choice.** *Observed:* the band of 0.88 to 1.12 with both stems is reached at 16 px by Octicons, Atlassian and Phosphor Bold (0.96, 0.88) and by Codex (1.03, 0.94, the nearest there); at 20 px by the sets of 2 on 24 (1.07, 0.97) and of 1.5 on 20 (0.96, 0.88); at 24 px by the thin ones. What is seen differs: the circle is 16 px wide in Octicons at 16, 16.6 in Tabler at 20, 18.4 in Lucide at 20, 19.5 in Phosphor at 24, against capitals of 13.1 px. *Reading:* in `text-light.png` and `accord-2x.png`, strokes in the band look of one weight with the words, and at 20 px the thin sets (0.80, 0.73) look paler. *Means:* one size could stand beside both texts; the brief should set stroke and size together, and test the band on people or at least on more eyes than the author's.
4. **Accord in size: the guides disagree, and the ratio moves with the weight of the text.** *Observed:* Material asks for an icon of the size of the text, Carbon for 1.14 to 1.25 times. A drawing of 2 on 24 at 18 px gives 0.96 and 0.88; at 20 px, 1.07 and 0.97: both rules land in the band beside 18 px. When that icon grows with Inter 400 at 1.11 times, the ratio stays between 1.06 and 1.11 from 12 to 30 px; beside Inter 500 at 16 px it falls to 0.87. Beside the secondary text of 12 px its stroke is 1.11 px, under the floor of finding 8. *Means:* two rules are open to the brief: one fixed size for both texts, which then grows with zoom and medium; or a size tied to each text, with a heavier stroke for 500. With either, 12 px text has no icon that agrees and keeps the floor.
5. **Accord in place: centring agrees with the capitals, not with the lowercase.** *Observed:* in Inter the middle of the capitals is the middle of the line, and in JetBrains Mono within 0.1 px; the middle of the lowercase falls 1.7 and 1.5 px lower at 18 px. In Literata the capitals fall 1.5 px lower, in Barlow 3 px at 59 px (`align.png`). Carbon asks for centring and refuses the baseline; Material asks to lower the baseline of its font by about 11.5% of the size. *Reading:* in `accord-2x.png` centred icons sit well beside words in lowercase, which keep their ascenders. *Means:* beside Inter and JetBrains Mono centring on the line is a sound start, to be judged on real labels; beside Literata or Barlow it needs a correction, or no icon stands there. Cloudscape forbids icons with headlines.
6. **Corners and ends: two schools, and the signed letters belong to one.** *Observed:* eleven sets end their strokes round, six flat. Six have a sharp inner corner. The stems of Inter, JetBrains Mono and Barlow end flat, and so does the octagon of the type route. IBM takes its details from its typeface, and Atlassian ties its curves to its own. *Reading:* flat ends would make icons and letters speak in one hand; round ends are the common voice of the sets made to be adopted, seven of eight. This is a matter of character for the brief, not a fault of either.
7. **Sizes: at scale 1 the thickness counts more than the native drawing.** *Observed:* four sets have more than one outline drawing. Drawings made at 16 px go from 0.39 to 1.06, by their stroke: 2 px gives 0.39 (Cloudscape), 1.5 px 0.71 and 0.77 (Atlassian, Octicons), 1 px 0.82 to 1.06 (Bootstrap Icons, Fluent, Carbon). At an equal stroke of 1.5 px, a drawing of 24 shrunk to 18 gives 0.84 to 0.89. A drawing of 24 shrunk to 20 gives 0.81 to 0.85, near the line of Inter beside it (0.81 and 0.91). *Means:* on these simple icons a drawing for the size gains a little, a stroke of whole pixels gains more, and neither is worse than the text at 20 px. Nothing here tests detail, so the rule of `.ai-docs/craft.md`, "Each size has its drawing where detail would blur", stays as it is.
8. **Contrast: thin strokes lose the signed colour at scale 1.** *Observed:* with a stroke of 1.33 px or more, at most 1% of its length falls under Lc 45 in the ink of an error. From 0.8 to 1.22 px, from 4% to 36% does; at 1.25 px, up to 3%. Place counts too: at 16 px and 1.0 px, in dark, Carbon loses 5% and Iconoir 28%. *Means:* a floor of about 1.25 px for a stroke that carries a state. Under it fall the thin sets and Radix Icons at 16 and 18 px, Spectrum 2, Polaris and Material Symbols of optical size 20 at 16 px, and Fluent at 16 and 20.
9. **States: triangle and circle are settled, the error is not.** *Observed:* all agree on the warning and on the information; the error is an octagon in eight sets, a diamond in one, a circle in the rest. *Means:* the octagon of the type route has company, so it needs no invention; whether the four signs come from a set or from Armorer is a choice of the user ("To decide").
10. **Words: the guides ask for a label.** *Observed:* GOV.UK says "Avoid using icons in most cases", then that they "can be more useful in case working systems, where users are familiar with the interface and return to it frequently", and even there "it's still helpful to include a visible text label". Atlassian: "Use text labels to support icons wherever possible". Material: "Use caution if icons are displayed without labels". WCAG 3 lets an icon be a visible label, and calls an icon beside its text decorative. *Means:* the label is the rule and the icon alone the exception, as `.ai-docs/craft.md` asks; Product, which people return to, has the best case for it. An icon beside its word is hidden from assistive technology.
11. **Licences: fifteen in, three out.** *Observed:* the FSF lists Expat (MIT), ISC and Apache-2.0 as compatible with version 3 of the GPL; fifteen of the 17 sets are under these. Remix Icon 1.0 permits "Design systems or UI kits where Icons are a minor component", but the icons "remain governed by this License", it forbids a "competing icon library or icon set", and says it "may be incompatible" with "strong copyleft or share-alike terms". Polaris may be used only in applications that work with Shopify, or that are "dissimilar and visually distinct" from it. Apple licenses SF Symbols "solely for the purpose of developing Applications for Apple-branded products". *Means:* Remix Icon could not pass under the AGPL to those who take Armorer, so it stays out with the other two. The fifteen ask for their notice, and Apache-2.0 also for a mark on each changed file; `LICENSES/` holds none of these texts today.
12. **Files: what can be tuned without redrawing.** *Observed:* Lucide, Tabler, Heroicons and Iconoir ship every icon as live strokes, Cloudscape most of them: thickness and ends change by an attribute. Material Symbols changes weight by an axis and corners by its three styles; Phosphor has six weights. The others are outlines, whole or for the most part. Trial on the 16 icons of the four live sets (`trial-sets.png`): square ends and mitred joins keep the forms; the corners of the shapes stay round; the "i" of Tabler and Heroicons breaks into steps. With butt ends the dots vanish (`source/trial.py`), and 219 of Lucide's 2529 files have such dots. Lucide's guide refuses it: "Don't use butt or square line caps". Carbon, Fluent, Octicons, Polaris and Codex declare no colour, so they stay black on a dark page until the page gives one. *Means:* flat ends on a live set are possible, allowed by its licence, against its own guide, and would need a look at every icon used.
13. **What the systems hold.** *Observed:* the nine sets of systems hold from 150 (Cloudscape) to 4004 icons, for products of many teams. *Means:* nothing on how many Armorer needs, which is not known yet; that number decides whether drawing its own is a small work or a programme.

### The options compared

The cut has two rules. First, a licence that lets a public AGPL repository hold and change the set. Then a stroke in the band at 20 px or less, as shipped: at 24 px an icon stands about 1.5 capitals tall beside 18 px text, or more, which is a reading of the author. It leaves out the regular Phosphor, Bootstrap Icons, Carbon, Radix Icons, Heroicons and Iconoir, thin until 24 px (the last two could be thickened by their attribute), Fluent, and Cloudscape, whose 2 px at 16 give 1.28. The shape of the error does not cut, since Armorer may draw it. Each set is taken at the size where its stroke is in the band.

| Criterion | Lucide | Tabler | Material Symbols, outlined | Phosphor Bold | Spectrum 2 | Octicons | Atlassian | Codex | Drawn by Armorer |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Grid | 24, circle 92% | 24, circle 83% | 24, circle 83% | 256, circle 84% | 20, circle 88% | 16, circle 100% | 16, circle 100% | 20, circle 90% | 20 in the octagon |
| Size, and the circle seen | 20; 18.4 px | 20; 16.6 px | 20; 16 or 16.6 px | 16; 13.5 px | 20; 17.5 px | 16; 16 px | 16; 16 px | 16; 14.4 px | to define |
| Stroke there | 1.67, live | 1.67, live | 1.5 or 1.67, by axes | 1.5, other weights | 1.5, fixed | 1.5, fixed | 1.5, fixed | 1.6, fixed | 1.75 in the octagon |
| Corners and ends | round; ends can be squared | round; ends can be squared | flat, inner sharp; also a rounded and a sharp style | round | round | round | flat, inner softened | flat, sharp | flat in the octagon |
| Sizes | one drawing | one drawing | 20, 24, 40, 48 | one drawing | one drawing | 16, 24 | one drawing | one drawing | to define |
| Accord with 18 px and 16 px text | 1.07, 0.97 | 1.07, 0.97 | 0.96, 0.88 or 1.07, 0.97 | 0.96, 0.88 | 0.96, 0.88 | 0.96, 0.88 | 0.96, 0.88 | 1.03, 0.94 | 1.12, 1.02 |
| Blur there, scale 1 | 0.82 | 0.81 | 0.76 or 0.81 | 0.89 | 0.81 | 0.77 | 0.71 | 0.79 | not measured |
| Existing icons | 2203 | 5643 | 4004 | 1512 | 412 | 409 | 377 | 332 | 1 |
| Outline or solid, in the 16 | outline | outline | outline | outline | outline | outline | two solid | solid and outline mixed | outline |
| Error | octagon | octagon | octagon | octagon | diamond | octagon | diamond, solid | octagon, solid | octagon |
| Licence | ISC and MIT | MIT | Apache-2.0 | MIT | Apache-2.0 | MIT | Apache-2.0 | MIT | AGPL-3.0, its own |
| Upkeep, last commit | 2026-12-22 | 2026-12-22 | 2026-10-23 | 2026-01-06, last release in 2024 | 2026-12-22, in a component library | 2026-12-17 | not read; release of 2026-12-15 | 2026-12-18 | on Armorer |
| Voice, a reading | the common round line of today's products | the same, denser | Google's | friendly | Adobe's | GitHub's | Atlassian's | Wikipedia's | its own |

## Opportunities

- From 3 and 4: how might we set stroke and size together, so that one icon stands beside both texts?
- From 6 and 12: how might we have an adopted set speak with the flat ends of Inter and Barlow: one that ships them, or a live one that is changed?
- From 9 and 13: how might we draw only the signs that carry meaning, the four states first, and take the rest from one source?
- From 1 and 2: how might we refuse an icon from outside by a check: its canvas, live area, stroke and ends?
- From 10: how might we make the label the default, so that an icon alone has to be argued?

## Open questions

- How many icons does Armorer need, and which? An inventory of the three contexts answers, at the brief.
- Do people recognise the signs, the octagon first? Only a test with people can say.
- Do squared ends on a live set hold on every icon? Only 16 were seen, and two "i" broke. A render of the icons in use answers.
- Is the band of 0.88 to 1.12 the right one? A comparison by several people, on `weights-*` and `accord-2x.png`, answers.
- Does the accord hold on macOS and Windows, on a real screen and on paper?

## To decide

| Question | Recommendation | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| Where do the icons come from: one open set and four signs of ours, all from one set, all drawn by Armorer, or left to the brief? | one open set as the base, and the four signs of state drawn by Armorer on its grid and stroke: it keeps what carries a meaning, at a cost that does not depend on how many icons are needed | one open set and four signs of ours. In ADR 0041 |
| Which sets go to the brief? | Material Symbols, Atlassian and Lucide, three different ways: flat ends with a weight that can be set; flat ends at the right stroke already at 16 px, with 377 icons only; live strokes, with ends to square | those three. In ADR 0041 |
| How do the strokes end? | flat, as the stems of Inter, Barlow and JetBrains Mono and the octagon of the type route | flat. In ADR 0041 |
| A line for "Role and bar" of `.claude/skills/ricerca-analizza/SKILL.md`: "What a cited source says against a reading stands beside it; a count, or "none has it", is checked on each option, seen; a threshold of your own is called yours." It would have caught findings 1, 3, 4, 7, 8 and 17 of the critique | add it | add it; written in this run |

What the choices leave to the brief: the set; the stroke and the size, together; the alignment beside words in lowercase; whether 12 px text ever has an icon; the shape of the error; the count of the icons needed. With Lucide, squared ends go against its guide, and each icon used is looked at. With Atlassian, the solid signs and the small number of icons weigh; Armorer's four signs replace the first. With Material Symbols, the voice of Google weighs.

## Independent critique

- Level: normal, because a landscape informs the next brief (`.ai-docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 18 findings: 18 accepted, 0 rejected, 0 to decide; 0 withdrawn, since there was no rebuttal. Cost: 155,987 tokens, 3 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/research/2026-12-23-landscape-icon-sets/critique.md`. The critic read a draft that compared six sets and left Atlassian out.

### Verdicts

"The new line" is the one of "To decide", written in the skill in this run.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: eight sets, each seen; finding 9 and the table rewritten | rendered again for every set: `signs.png` shows the octagon in Octicons `stop`, Codex `error` and Remix Icon `spam-2` | `bar:` the new line, with this case: the draft had counted by the names of the files |
| 2 | Accepted: the shape of the error no longer cuts; the cut is the licence and the stroke, its own threshold named; Atlassian, Phosphor Bold, Spectrum 2 and Codex enter the table | `measures.json`, `sets.atlassian`; `grep -rn -i octagon .ai-docs/topics .ai-docs/decisions` printed nothing before ADR 0041 | `held:` `.ai-docs/README.md`, "An argued choice" |
| 3 | Accepted: both rules quoted, and what each gives at 18 px | Material, "Applying icons": "Use the same size for your Material Symbols and text"; Carbon's usage page, "Sizing" | `bar:` the new line |
| 4 | Accepted: the band is called the author's in the limits and in finding 3; Codex added | no source read gives a tolerance | `bar:` the new line; `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Observation apart from reading" |
| 5 | Accepted: finding 4 says where the ratio breaks, at weight 500 and at 12 px | recomputed: 17.8 px gives 1.48 px and 0.87 beside Inter 500 at 16 px; 13.3 px gives 1.11 px beside 12 px | `work:` |
| 6 | Accepted: finding 7 gives the whole range and compares at an equal stroke; the rule of `craft.md` is left as it is | `measures.json`: 0.387, 0.823, 0.961 and 1.064 for drawings at 16 px | `bar:` the new line |
| 7 | Accepted: the row of Polaris corrected | its page, lines 207 to 238: "Stroke weight is 1.5px", "Terminals are round" | `bar:` the new line |
| 8 | Accepted: the permission is quoted, and the case rests on section 9 | the licence, sections 3.1, 3.2 and 9 | `bar:` the new line |
| 9 | Accepted: finding 12 names the axis, the three styles and the six weights | `measures.json`, `sets.material-sharp.corner` | `bar:` the new line |
| 10 | Accepted: the trial was made on the four live sets and 16 icons, and Lucide's refusal is quoted | `trial-sets.png`; two "i" break into steps | `held:` `.ai-docs/principles.md`, principle 19 |
| 11 | Accepted: the middle of the lowercase is in the table and in finding 5 | `measures.json`, `type`: −1.70 and −1.53 | `bar:` the new line |
| 12 | Accepted: the heading and the "Means" say only what the sets hold | finding 13 | |
| 13 | Accepted: the full list, and the place of the stroke as a cause | `measures.json`, `thin` | |
| 14 | Accepted: the claim is gone | `measures.json`: 0.754, 0.758 and 0.772 | |
| 15 | Accepted: every set has its row | "Blur and lost contrast" | |
| 16 | Accepted: both definitions rewritten from the code | `source/measure.py`, `stroke` and `crisp` | |
| 17 | Accepted: the qualification is quoted | `web/govuk-images.txt`, line 199 of the text read | |
| 18 | Accepted: the silent guides and the ones not found are named | "What the guides ask" | |

Rows 2, 4 and 10 repeat classes that earlier research reports already held in words, so they ask the next rung of `.ai-docs/skills/learning.md`, a case of an evaluation. None can be seeded today: `.ai-docs/evals/` measures only `/revisiona` and `/direzione-critica`. The next `/staff-pianifica .ai-docs` can weigh one for `/ricerca-analizza`.

## Sources

All read on 2026-12-23.

- **The sets**: the npm packages and the repositories named in "Licence and upkeep", with version, address and SHA-256 in `source/sources.json`; `google/material-design-icons` at `10ecc1479061`; `radix-ui/icons` at `112af91ad275`; `adobe/react-spectrum` at `5b5b089cd856`; `cloudscape-design/components` at `e564e9e0d7bb`. Activity from `gh api`.
- **The guides**: Lucide, `docs/contribute/icons/design-principles.md` at `92e9f3192b35`; Material 3, `https://m3.material.io/styles/icons/designing-icons` and `/applying-icons`; Carbon, the usage page of `carbon-website` at `5e9cd1da43c3`; IBM Design Language, UI icons, `carbon-design-system/design-language-website` at `3f4e9299c5ac`; Primer, the design guide of `primer/octicons` at `29e4a4b83fd2`; Polaris, the page on creating icons in `Shopify/polaris-react-archive` at `3f7954ae42fa`; Fluent 2, `https://fluent2.microsoft.design/iconography`; Atlassian, `https://atlassian.design/foundations/iconography`; Spectrum 2, `https://s2.spectrum.adobe.com/page/iconography/`; Cloudscape, its iconography page; Codex, `https://doc.wikimedia.org/codex/latest/`; Apple, Human Interface Guidelines, "Icons" and "SF Symbols"; GOV.UK Design System, "Images".
- **The licences**: the licence file of each set; the Xcode and Apple SDKs Agreement, 2.10, `https://www.apple.com/legal/sla/docs/xcode.pdf`; the FSF's `https://www.gnu.org/licenses/license-list.html`.
- **Accessibility**: WCAG 3, Editor's Draft of 9 December 2026; "APCA in a Nutshell", `https://git.apcacontrast.com/documentation/APCA_in_a_Nutshell.html`; ARC, `https://readtech.org/ARC/`.
- **The fonts**: `google/fonts` at `ba5b6e57f9ba`, hashes in `source/sources.json`.
- **Main**, the Figma file, through the Figma MCP: Brand Foundations `580:3077`, Color Specification `0:1`, the metadata of the UI Kit `516:499`, and `707:37`. Its one line on icons, `707:79`, keeps them flat. No icon was found in them; the rest of Visual Exploration was not searched.

Not verified:

- That Atlassian's repository is active: only its npm package was read.
- The terms of Font Awesome Free: only the field of its package was read (CC-BY-4.0, OFL-1.1 and MIT).
- The licence of Codex at its origin: the package says MIT, the mirror on GitHub says GPL-2.0.
- That a lawyer would read the licences in the same way.
- Not examined: Ant Design, Elastic EUI, commercial sets, the icon themes of desktops.
