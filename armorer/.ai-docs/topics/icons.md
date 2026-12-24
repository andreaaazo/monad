<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Icons

The facts of today of Armorer's icons, from the brief and the route signed on 2026-12-23,
`.ai-docs/reports/briefs/2026-12-23-icons.md` and
`.ai-docs/reports/directions/2026-12-23-icons.md`, and from the foundations signed on
2026-12-24, `.ai-docs/reports/systems/2026-12-24-icon-foundations.md`, corrected the same day
in `.ai-docs/reports/systems/2026-12-24-icon-foundations-2.md` after their crit. No icon is in
the repository.

## The language

Proposition: in Monad's work nobody has to guess what a sign means. Idea: **an icon is a
word you already know** (the user decided, ADR 0042). It has the weight of the letters,
their flat ends, the size of the text, the ink of its own word, and its middle on the
middle of their capitals.

- The word over the icon: with no room for both the icon leaves. A state keeps its sign,
  and an icon of the closed list may stand alone.
- A task over a decoration: no icon on a menu entry, a title, or a button that is there
  once.
- One meaning for each icon over a smaller set.
- Told apart over the shape everyone draws.
- As quiet as its word over an icon that calls: never in violet.

Icons live in Product and Evidence, never in Brand; no logos of others; GitHub, LinkedIn
and email are words (the user decided). The ring and the node of the choice are not icons.

## When an icon enters

It marks a state, an action that repeats, or where something leads or how it is ordered.
It enters the repository with the first page that uses it.

| Task | Icon, by its name in the code | How its meaning is said |
| --- | --- | --- |
| State | `error`, `warning`, `success`, `info` | the sentence, or a word before it, says the kind of message |
| Action, on each row or block | `copy`, `retry`, `delete` | its word |
| Action, at the same place in every view | `search`, `close`, `menu` | its word; search and close may stand alone |
| Direction | `external`, `download` | the link names the place, or the file |
| Direction | `ascending`, `descending` | the caption of the table says the order |
| Direction | `previous`, `next` | its word |
| Part of a control | `checked`, `expand` | the control holds its state |

A need names its page, its task and why the word alone fails. The set is searched first;
if it has no such meaning Armorer draws one, on the same grid.

## The names

One flat list, one word for each, the meaning (the user decided, ADR 0047). A name never
holds the picture, a colour, a size or a product; where a colour role has a word, it is the
same word. Names are a one-way door from 1.0.0. The words people read are not these.

The closed list of icons that may stand alone, in Product and only where the word does not
fit: **search and close** (the user decided, ADR 0042).

## The base

Atlassian's set, `@atlaskit/icon`, Apache-2.0, measured at version 38.5.1 (the user
decided, ADR 0043): a grid of 16, a stroke of 1.5, flat ends of its own. Its icons are
outlines: the stroke does not change without a new drawing. Its guide refuses
`chevron-down` at 16 px in buttons, to agree with its own icons of 12 px; Armorer has none,
and keeps it as `expand`.

## Size, line and distance

An icon takes everything from its word (the user decided, ADR 0046).

- **Size**: 1 em, so 18 px in a window, 16 on a sheet, 36 on a slide. No token holds it.
- **Weight**: its stroke is 1.08 of the stem of Inter 400, 0.877 of that of Inter 500. The
  brief asks 0.88 to 1.12; the user accepted 0.877. Beside `strong` it is 0.74, so no icon
  stands there.
- **Box**: the drawing stands in a `span` that has the line of its text (ADR 0051). So size
  and line hold in a line of text, a block that hangs, a flexible row, a grid, a button and a
  cell.
- **Line**: `vertical-align: round((1cap - 1em) / 2, 1px)`. In drawn pixels it is at most
  0.38 px off the middle of the capitals beside Inter at 16, 18 and 36 px, in Chromium 159
  and Firefox 158, at scale 1 and 2. A test measures a browser at its own scale: emulated,
  Firefox showed 0.75. A measure of the boxes hides the error: the browser moves
  the text to a whole pixel. Beside Barlow and Literata it is 1 px off, so no icon stands
  there.
- **Distance**: the semantic token `icon.gap`, 0.4444 em, 8 px beside a text of 18. It
  belongs to the pair: a lone icon has none, and stays in the middle of its button.
- **Tie**: the box does not wrap, and CSS writes a word joiner between it and the word. Each
  alone fails in Chromium. The words may be plain text.
- **Hang**: an icon that starts a block or a control hangs, by a margin on the icon; inside a
  sentence it is only tied.
- **Where it does not hold**: the icon is not the first child of the block that hangs; the
  row adds its own `gap`; a row centres a sentence that wraps; a browser zoomed to 125%, or a
  text of 19 to 34 px, up to 1 px off.
- Needs Chrome 125, Firefox 118 or Safari 17.2; Safari was not tried.

Proposed for `/progetta`: the drawing goes in the page as SVG. A CSS mask disappears under
forced colours, and an image does not take the ink of the text.

## The signs of state

Armorer draws error, warning, success and information on the grid, the stroke and the
corners of the set (the user decided, ADR 0041), with four different outlines and the
known marks inside (the user decided, ADR 0042). At 18 px an octagon beside a circle
measures alike at 0.84 to 0.94 of 1; the limit is 0.75, by the brief's `source/states.py`.
The drawings of the colour foundations are drafts, and fail it.

Route A, "Stop, danger, notice: you know them from the road" (the user decided, ADR 0045).
Only what stops you is solid, for a new state too. No mark appears twice.

| State | Sign | Where people learnt it |
| --- | --- | --- |
| Error | a solid octagon, a cross cut out | the stop sign |
| Warning | a triangle in line, "!" | the danger sign |
| Success | a ring in line, a check | screens: the road has no sign for all is well |
| Information | a low, wide board in line, "i" | the notice board |

The foundations gave them the corners and the check of the set (ADR 0046). The worst pair
measures 0.66, error and success. The drawings are written by `source/signs.py` of the
report that corrects the foundations. In the whole list one pair is over 0.75, `success` and
`retry`, 0.80: they never do the same task, and `retry` stands in a button with its word.

The four are a family of their own (the user decided, ADR 0049): a reader with no context
finds all four among the 18. Stroke, ends and corners must not tell another hand; the
outlines may. In `warning` and `info` the dot stands 1.5 of the grid from its stem: at 1 the
two run together at scale 1.

## The place of an icon

Before its word; a wrapped sentence stays right of its sign. After its word only what leads
on: next, leaves the site, the order of a column, what a control opens. In a column of
numbers, set to the right, the arrow of the order stands before its word (the user decided,
ADR 0052).

The word of `search` or `close` leaves only when that keeps its row on one line; a row that
can wrap keeps every word. So on the sample page of Product "Search" stands alone from 286 to
356 px of window, and "Close" never.

On a sheet of A4, printed or as a PDF, and on a web page that is printed, every state has
the primary ink (the user decided, ADRs 0048 and 0050): in grey a coloured error is not
lost, but it is lighter than the text around it. The PDF of a slide or a cover keeps the
colours of its screen (the user decided, ADR 0054). The browser test and the table of the
signed values hold the first two (`.ai-docs/code/tokens/tests.md`). The tokens of a slide and of
a cover have the colours of a window; no code draws either yet.

## Accessibility

The target of `.ai-docs/topics/design.md`, and for icons (the user decided, ADR 0044):
Lc 45 against each adjacent colour; no stroke under 1.25 px at scale 1; the control of an
icon alone at least 44 × 44 px; an icon that repeats its word is hidden from assistive
technology, and one that adds a meaning has it in visible words and in the markup; the
icon grows with its text to 200%. Under forced colours it takes the ink of its word, that of
the text, a button or a link (ADR 0046). Every ink of an icon was measured on every surface
on 2026-12-24, 52 pairs: none is under Lc 45, the lowest is a disabled control in dark, 59.7.

## Level references

In `~/.local/share/armorer/references/`, seen on 2026-12-23; the jumps are in the brief.

| Medium | Ordinary | Good | Excellent |
| --- | --- | --- | --- |
| Icons in an interface | `icons-use-grafana` | `icons-use-cloudscape` | missing |
| Signs of state | the banners of `icons-use-cloudscape` | `icons-use-primer-octicons` | `icons-use-govuk-warning` |
| Icons on a page that proves | `icons-use-cloudflare` | `icons-use-nature` | missing |
| A specification of icons | `icons-set-heroicons` | `icons-use-primer-octicons` | `icons-atlassian` |

## Open points

- The insight is assumed: no technical reader was asked. The recognition test of the icons
  waits for the user, as every study with people.
- Ten of the 18 icons are assumed: no signed page shows them yet.
- A critic with no context named the four signs in one grey, with no words, on 2026-12-24;
  the information with the least certainty, 60% at scale 1.
- At 18 px and scale 1 the strokes fall between pixels (the user decided, ADR 0046). A
  second drawing for that size would mend it, and cost 18 files.
- No page was printed on paper: the renders are PDFs, of Chromium 159 and Firefox 158.
- One ink in print and on a sheet is built: the choice `medium` (ADR 0053), and the rule of
  print of the style sheet (`.ai-docs/code/internal/css.md`). That rule reaches every PDF of the
  browser, so the increment that gives a slide and a cover their style sheet gives them their
  colours back there (ADR 0054). The other increments of the foundations wait: the first sign,
  which needs Inter and a page with a state, then the first icon of the set, for a page that needs
  it.
- Safari was not tried, nor forced colours on Windows.
- `LICENSES/` holds no text of Apache-2.0: it enters with the first icon. Until then a render that
  draws an icon of the set stays outside the repository: `product.png` and `product-grey.png`,
  which the crit of one ink in print names, are in
  `~/.local/share/armorer/crits/2026-12-24-one-ink-in-print/`.
