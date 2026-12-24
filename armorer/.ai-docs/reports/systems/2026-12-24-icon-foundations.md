<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the icon foundations, 2026-12-24

- Skill: `/sistema-progetta`
- Commit: 4ab95c2, with the tokens and the Go code of `origin/main` read on 2026-12-23
- Answers: `.ai-docs/reports/directions/2026-12-23-icons.md`, route A

## Summary

- An icon takes everything from its word: its size, its ink, its place on the line. The system adds one number, the distance between the two.
- 18 icons have one name each, by meaning. Four are drawn by Armorer, 14 come from Atlassian's set. On a sheet of A4 every state has one ink.
- Level: full, since it adds published names and a token. The user signed the foundations on 2026-12-24; no critic has read them yet.

## Goals

The ten criteria of the signed brief that this work must meet. "Critic" means that `/direzione-critica` still has to judge it.

| Criterion | Result | Seen in |
| --- | --- | --- |
| 1 · Nobody guesses | met: only Search and Close lose their word, on a phone, and both keep their name in the markup | the accessibility tree at 390 px |
| 2 · Each has a task | met: 18 icons, four tasks, none in Brand | `source/icons.json` |
| 3 · One meaning | met: 18 meanings, 18 drawings | the same |
| 4 · The weight of the letters | **missed by 0.003 beside Inter 500**: 0.877 where the band starts at 0.88; accepted by the user. Beside Inter 400 at 18 px, 1.08. Thinnest stroke 1.5 px | `source/measures/stems.txt` |
| 5 · Told apart | met by the measure: worst pair 0.66, limit 0.75. Critic: the four named in grey with no words | `source/measures/alike.txt`, `signs-grey.png` |
| 6 · Quiet | met: ink of the word in 24 combinations, box as tall as the text, no violet. Critic: never the first thing seen, but for an error | `source/measures/checks.txt` |
| 7 · On the line | met beside Inter at 16, 18 and 36 px: at most 0.38 px off at scale 1. **Missed by Barlow and Literata**, 1.02 px, so no icon stands beside them | `source/measures/middle.txt` |
| 8 · One hand | critic | `signs-beside-the-set.png` |
| 9 · The target holds | met: 104 pairs over Lc 45, no overflow at 320, 390 and 1440 px, with the text at 100 and 200% | `source/measures/pairs.txt`, `checks.txt` |
| 10 · In each medium | met on screen: tagged PDF, no raster image. To do: the owner reads a printed page | `sheet-one-ink.png`, `slide.png` |
| 11 · Licensed | waits for the first icon in the repository | increment 2 |

Questions asked to the user, all four on 2026-12-24: the names, the ink of a sheet, the weight beside Inter 500, the sign-off. The answers are in "To decide and sign-offs".

## Non-goals

- Components: a message, a button, a link, a table head. Each is designed when a product needs it.
- Moving icons, icons in Brand, logos of others, a second stroke.
- The shell of monadOS and any single application (the user decided).
- Right-to-left languages: the project supports English only.

## Foundations

Terms. *Em*: the size of the text an element stands in. *Cap height*: the height of the capitals; `1cap` in CSS. *Stem*: the upright stroke of a letter, here that of "n". *Tie*: the icon and the nearest word, kept on one line.

Pictures that show drawings of the set stay outside the repository until its licence is in it, in `~/.local/share/armorer/systems/2026-12-24-icon-foundations/`.

### Size: the size of the word

An icon is 1 em. So it is 18 px in a window, 16 on a sheet, 36 on a slide, and it grows with the reader's text. No token holds a size.

| Option | Stroke over stem, Inter 400 and 500 | Box over text, limit 1.15 | Seen |
| --- | --- | --- | --- |
| **1 em** | 1.08, 0.877 | 1 | as quiet as the word |
| 1.125 em | 1.21, 0.99 | 1.125 | the icon of a link is heavier than its text |
| 1.25 em | 1.35, 1.10 | 1.25, over | the icon is seen before the word |

- Strongest case for 1.125 em: in a button it has the weight of the letters. It fails beside a link, where the text is Inter 400.
- Two limits to know. Beside `strong`, Inter 600, the ratio is 0.74: no icon stands there. On a slide, beside `body` at 36 px, it is 1.13, over the band by 0.01; states there are `label`, 0.91.
- Picture: `size.png`, outside.

### Line: the middle of the capitals, on a whole pixel

`vertical-align: round((1cap - 1em) / 2, 1px)`. The browser reads the cap height from the font, so no value is set by hand.

![Three ways to set an icon on the line](2026-12-24-icon-foundations/line.png)

Distance between the two middles, in drawn pixels at scale 1. The worst of four positions of the text on the page, in Chromium 159:

| Way | Inter 18 | Inter 16 | Inter 36 | Barlow 24 | Literata 24 |
| --- | --- | --- | --- | --- | --- |
| **Capitals, to the nearest pixel** | 0.38 | 0.01 | 0.00 | 1.01 | 1.02 |
| Capitals, not rounded | 0.62 | 0.01 | 1.00 | 1.01 | 1.02 |
| Capitals, rounded up | 0.38 | 0.01 | 1.00 | 0.01 | 0.02 |
| By hand, -0.125 em | 0.62 | 0.01 | 1.00 | 0.01 | 0.02 |

- Why it wins: it is the only way under 0.5 px at the three sizes in use, wherever the text falls. Computed from the boxes, the way without rounding looked perfect, 0.01 px off; the drawn pixels showed 0.62.
- Firefox 158 gives the same results, within 0.02 px, at scale 1.
- What it misses: at other text sizes from 19 to 34 px it is off by up to 1 px, and 0.38 becomes 1.00 when the browser is zoomed to 125%. The project supports scales 1 and 2; at 2 it is off by 0.25 px beside Inter 18.
- Beside Barlow and Literata no icon stands. The brief allows that, and titles have no icons.
- It needs Chrome 125, Firefox 118 or Safari 17.2. An older browser drops the line, and the icon stands on the baseline.

### Distance: one number, in ems

`icon.gap` is 0.4444 em: 8 px beside a text of 18, 7.1 beside 16, 16 beside 36.

- Tried: 0.25 em, where icon and word touch in a button; 0.6667 em, where the icon leaves its word. Picture: `gap.png`, outside.
- The distance belongs to the pair, not to the icon: a lone Search or Close stays in the middle of its button. With a margin on the icon it stood 8 px to the left.
- Between two pairs the space is at least twice the gap, as the brief of the space asks.

### Tie: the icon never leaves its word

- An icon is tied to the nearest word: the first when it stands before, the last when it stands after. At 320 px with the text at 200%, "Menu" had its icon on one line and its word on the next.
- A sentence that wraps stays right of its sign.
- Before its word, always; after it, only what leads on: `next`, `external`, `ascending`, `descending`, `expand` (ADR 0045).

### The four signs

![The signs of the route and as signed](2026-12-24-icon-foundations/signs-light.png)

![The same on dark](2026-12-24-icon-foundations/signs-dark.png)

The route is unchanged: octagon, triangle, ring, board. Three details now follow the set:

| Detail | Route | Signed | Why |
| --- | --- | --- | --- |
| Corners of the octagon | 0.5 | 0.75 | the radius the set uses at its elbows |
| Check | short, mitred, at 45° | longer, the angle and the round elbow of `check-mark` | the set has a check already, and they stand in the same page |
| Cross | arms of 2.67 | arms of 2.9 | as long as the check |

- Six versions were drawn: `signs-tried.png`. The worst pair stays at 0.64 to 0.66 in all six, so the choice was made by eye.
- All four are now outlines filled with the ink, the form of the set's own files.
- Of the 153 pairs of the whole vocabulary one is over 0.75: `success` and `retry`, 0.80, two rings of the same size. The limit of the brief binds the four signs only. They never do the same task, and `retry` stands in a button with its word.

### `chevron-down`

Kept, as `expand`. Atlassian refuses it at 16 px in buttons "to maintain visual cohesion with ADS which uses 12px chevrons". Armorer has no 12 px icon to agree with, and a smaller one would have a stroke of 0.59 of the stem. Its ink stands 0.7 px under the middle of its box; beside its word it looks right.

### Delivery: the drawing in the page

| Form | Takes the ink of the word | Forced colours | PDF | Read from a file, with no server |
| --- | --- | --- | --- | --- |
| **SVG in the page** | yes | yes | vectors | yes |
| One file, used by name | yes | yes | vectors | only with a flag of Chromium |
| CSS mask | yes | **no: the icon disappears** | vectors | yes |
| Image | **no: black on dark** | black on white only | vectors | yes |

- Strongest case for one file: an icon that repeats is sent once. The page of the runs holds 22 icons in 7.4 kB, before compression.
- This is a proposal for `/progetta`, and can change with no change to a name. Pictures: `forms-light.png`, `forms-dark.png`, `forms-forced.png`, outside.

## Colour

No new colour. An icon has the ink of its word, by the same role.

- Measured with Armorer's own `internal/contrast`: 104 pairs of ink and ground, both themes, Evidence and Product. **None is under Lc 45.** The lowest is a disabled control in dark on `color.surface.raised`, 59.7; the lowest state is the error in light on `color.surface.pressed`, 70.8.
- Under forced colours an icon has the forced ink of its word: that of the text, of a button or of a link. ADR 0044 said `CanvasText` for all.
- **On a sheet every state has the ink of the text** (the user decided). Whoever makes the sheet does not know the printer. In grey, a coloured error is lighter than the text around it:

![A sheet in colour and in one ink, then both printed in grey](2026-12-24-icon-foundations/sheet-colour-or-one-ink.png)

- This removes a need of the type foundations, not merged yet: there a state word on a sheet takes `strong`, because its colour is too light at 16 px. In one ink it has Lc 91 or more, and stays `label`.

## Icons and motion

- Grid 16, stroke 1.5, flat ends, corners of 0.75 outside a line and 2 on a frame, as the set. Only what stops the reader is solid.
- Nothing moves: moving icons are a non-goal of the brief.

| Task | Names |
| --- | --- |
| State | `error`, `warning`, `success`, `info` |
| Action | `copy`, `retry`, `delete`, `search`, `close`, `menu` |
| Direction | `external`, `download`, `ascending`, `descending`, `previous`, `next` |
| Part of a control | `checked`, `expand` |

## Tokens

- **One token**, `icon.gap`, type `number`, 0.4444, in ems of the word. A `dimension` holds only px and rem, so it would need a value for each medium. The runner-up is a step of the space system: that step is in px, and would not grow with a slide.
- No token for the size, the line or the ink: they are read from the word.
- **On a sheet**, `color.state.error`, `.warning`, `.success` and `.info` point to `color.text.primary`. This waits for `medium`, the modifier that the type foundations add.
- The reader in `internal/dtcg` knows only colours today: it must learn `number`.
- **Grammar of the names of icons**: one word, the meaning; never the picture, a colour, a size or a product. Where a role has a word already, the same word: `info`, as in `color.state.info`.

```json
{
  "icon": {
    "gap": {
      "$type": "number",
      "$value": 0.4444,
      "$description": "The space between an icon and its word, in ems of the word."
    }
  }
}
```

```css
.icon { inline-size: 1em; block-size: 1em; vertical-align: round((1cap - 1em) / 2, 1px); }
.icon-tie { white-space: nowrap; }
.icon-tie > * + * { margin-inline-start: calc(var(--icon-gap) * 1em); }
.icon-hang { display: block; padding-inline-start: calc((1 + var(--icon-gap)) * 1em); text-indent: calc((1 + var(--icon-gap)) * -1em); }
```

## Patterns and guidelines

| Do | Do not |
| --- | --- |
| "Not loaded: the file of this run was not found." after `error` | the sign alone, or a sentence that does not say it failed |
| Copy on each row, with its icon | an icon on "Compare the run", a button that is there once |
| "The script of the benchmark, on GitHub" before `external` | "The script" and the icon to say that the link leaves |
| Search and Close alone on a phone, named in the markup | Menu, Copy or Delete alone |
| `delete` for the act, `error` for a failure | the cross of the error for Delete |
| A caption that says "largest difference first" | `descending` as the only word of the order |

Every icon is hidden from assistive technology, since its meaning is always in words. A lone button has its name.

## Governance and doors

- **How a need enters.** It names its page, its task and why the word alone fails. First the set is searched. If it has no such meaning, Armorer draws one on the same grid. `/sistema-progetta` judges, the user signs. An icon enters the repository with the first page that uses it (ADR 0042).
- **Version.** 0.x until the first consumer (ADR 0011). A new icon is an addition. A new drawing with the same meaning is a changed value: it gets a line in the changelog and is measured for likeness again.

| One-way door, from 1.0.0 | Plan |
| --- | --- |
| The 18 names | an alias marked deprecated for one major version |
| `icon.gap`, its name and its unit | the same; its value may change |
| One ink on a sheet | a change of meaning of `color.state.*`: a major version |

The update of the set is a two-way door: each file has its hash, and a new version is taken file by file.

## Pre-mortem

It is a year later, and the products copy around the icons. The likeliest reasons:

1. **A product needs an icon that is not here, and adds a local file.** The rule asks one sentence and the page, not a study. The names left out are easy to see in `icons.json`.
2. **Someone sets the icon in a title or beside `strong`, and it looks low or thin.** The guideline names both. The browser test fails only where Armorer's own rule is used: this part is a hope.
3. **The unmerged works change under it**: 18 px controls, `medium`, the generated CSS. Nothing here holds a size, and each increment names what it waits for.

## Tests

| Test | Level, where | Confirms |
| --- | --- | --- |
| `icons.json` follows its schema; each name has one file, each file one name | unit, Go | the names |
| Each file of the set has the hash of its origin; any other file is refused | unit, Go | the licence, the base |
| Each sign has the hash that was signed; a new drawing fails until it is measured and signed again | unit, Go | the four signs |
| Each ink of an icon on each surface, over Lc 45 | unit, Go, with `internal/contrast` | the target |
| With `medium` = `sheet`, the four states equal `color.text.primary` | unit, Go | one ink |
| The middle of an icon and of an H, in drawn pixels, at 16, 18 and 36 px: at most 0.5 px | browser, CI | the line |
| `reuse lint` with the first file of the set | the fast checks | the licence |

For a person: the owner names the four signs on a printed page, and a study of recognition when studies are allowed.

## Plan

None can start today: each has its trigger. Each is a green pull request, reverted alone.

1. **The first sign.** Trigger: the first page with a state. `icons/` with the signs that page uses, `icons.json` and its schema; `icon.gap` in `tokens/`, and `number` in `internal/dtcg`; the four CSS rules; the changelog. Tests: names, signs, contrast, the line.
2. **The first icon of the set.** Trigger: the first page that needs one. The file as it is at its origin, its hash and version, `LICENSES/Apache-2.0.txt`, a block in `../REUSE.toml`. Tests: hash, `reuse lint`. The files of the open fonts, not merged yet, already work this way.
3. **One ink on a sheet.** Trigger: `medium` is merged. The four states in the sheet's file. Test: the four equal the primary ink. Tell the type foundations that `strong` is no longer needed there.

## To decide and sign-offs

| Question | Recommended | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| The names of the 18 icons, a one-way door from 1.0.0 | flat, by meaning; against `state.error`, and against the names of the drawings | as recommended (ADR 0047) |
| The ink of the states on a sheet | always one; against always in colour, and one ink on request | as recommended (ADR 0048) |
| 0.877 beside Inter 500, where the brief asks 0.88 | accept it; against an icon of 18.1 px, blurred, and a second stroke | accepted (ADR 0046) |
| The foundations: size, line, distance, tie, signs, forced colours, how a need enters | sign | signed (ADR 0046) |

## Independent critique

- Level: full, because it adds published names and a token. `PENDING`: no critic ran here; `/direzione-critica` reads this design. ADRs 0046, 0047 and 0048 say so too.

## Sources

- Figma, *Main*: Brand Foundations and Color Specification, read on 2026-12-23. The five frames are identical, pixel by pixel, to those read for the brief.
- `@atlaskit/icon` 38.5.1, Apache-2.0: the drawings in `svgs/core/`, and the use of each icon in `metadata-core`.
- Design Tokens Format Module 2025.10, "Number" and "Dimension", at commit `882ebd6` of its repository.
- MDN browser-compat-data, read on 2026-12-23: `cap`, `round()`.
- The type foundations, the space brief, the token outputs (`99c55f1`) and the open fonts, read in their worktrees on 2026-12-23. None is merged.
- Tools: Chromium 159.0.8154.58, Firefox 158.0, resvg-py for the likeness, fontTools for the stems, Poppler for the PDF, Go through mise. `source/README.md` says how to run them.

Could not be verified:

- Safari was not tried: its support is read, not seen.
- Forced colours were emulated in Chromium, not tried on Windows.
- The page was not printed on paper.
- At scale 2 only the line was measured; the pages were rendered at scale 1.
- The reports of the research, the brief and the route of the icons measured contrast with `apca-w3`. The rule that nobody opens its code reached `origin/main` after this work began. Every contrast here comes from Armorer's own Go.
