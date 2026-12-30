<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Motion

A part of `.ai-docs/topics/design.md`: the language of motion, by its signed brief,
`.ai-docs/reports/briefs/2026-12-23-motion-language.md` (ADRs 0055 to 0057), and its
route (ADR 0058) and its foundations, `.ai-docs/reports/systems/2026-12-24-motion-foundations.md`
with its fixes in `2026-12-24-motion-foundations-2.md` beside it (ADRs 0059 to 0061), all signed
by the user. The colours of its lines and its tokens are in `tokens/`, but for the signature
(`.ai-docs/code/tokens.md`, "The motion"). No generated file holds the tokens yet, so nothing moves:
the style sheet and the lines are the next increments. What the design and the review of those
colours call ADR 0047, `.ai-docs/reports/designs/2026-12-24-change-mark-role.md`, is ADR 0061 here.

**How to use it is in `docs/motion.md`** since 2026-12-30, for who has only the package: what moves,
when the lines come, who sees them move, the words, the values. Here are the reasons, what is not built,
and what waits: the signature, the fade of M6 and the veil.

To *move* is any change spread over more than one frame: of place, size, shape, colour or
opacity. A *cut* is made in one frame, and is no motion.

## The language

- Main asks it, in "Motion With Meaning" (`596:861`): "Use motion to show a change, guide
  attention or explain how parts connect. The meaning should stay clear when motion stops."
- Proposition: in Monad's work, what moves is what changed. The attention goes to a
  change, and a connection shows in where a thing comes from: neither moves anything alone.
- Idea: **the field holds, one line moves.** The field is all that did not change; the line
  is what changed, whatever its form. Its test: stop it anywhere, it still reads. What
  changes can be named, no word shows through another, and what arrives has its words from
  its first frame.
- One set of durations and curves by role. No springs, and no chart that moves between two
  states for now (ADR 0055).

## Principles

- One change moves over the whole view moves: a new page, a theme or a new set of data is
  a cut, and nothing enters on scroll or one line after the other.
- In place over from afar.
- Nothing moves while nothing changes over a sign of life: no spinner, no shimmer, no
  pulse. A wait is said in words, with its measure or the time passed.
- Every frame reads over a soft entrance: what carries words arrives whole and opaque.
  Only a veil, a border, a mark, a fill, or words over empty ground may fade.
- The reader's hand over the animation: an act is answered in the next frame and never
  waits; what leaves is never slower than what came; what a key moves, the focus and the
  text typed are cuts.

## The dose

It changes how often, how long and how far, never the curve.

| Context | What may move | How long | How far |
| --- | --- | --- | --- |
| Evidence | the answer to an act of the reader | the shortest step | no travel |
| Product | the answer to an act, and what the system changed | up to 300 ms | up to one line of the text, 28 px |
| Brand | as Product, and the signature | as Product | as Product |

The signature is the one exception to the proposition. On the opening page, once in a
visit, the lines gather into the monogram within 5 s of the load, then rest; the words are
whole from the first frame, and any act of the reader takes it to its last one. The moving
artwork has to be made, since in Main it is a picture. It stays outside the repository,
which holds only its duration, its curve and its rule.

Covers, slides and A4 pages never move: they tell a change by one line out of its place,
and by intervals that close up where it goes.

## The route

Route A, **the lines close on what changed** (the user decided on 2026-12-24, ADR 0058).
The artwork raises a ridge by narrowing its gaps; here three lines of 1 px come from the
empty margin and close their gaps on the edge of what is new. No word ever moves.

- What comes is whole in its first frame. Three upright lines, as tall as it is, start 8,
  17 and 28 px from its left edge and close on it.
- What leaves is gone at once. Three level lines, as wide as the list, close into the seam,
  the line where its neighbours now meet, from the empty space under it (the user decided).
- On a list the lines reach the edge and are gone: the page at rest has nothing added.
  Beside an open answer and round a dialog they stay, at 1, 4 and 10 px, in the colour of
  structure (the user decided): a dialog has no shadow, its lines raise it. The first of the three,
  round a dialog, is ink of 2 px while it answers (ADR 0143). It is the edge of the dialog: whole from
  its first instant, it neither travels nor fades, in any context. Only the two outside it do, and
  between the three is the ground of the page (the manager session, on the user's delegation,
  2026-12-30).
- A line that passes is ink, a line that stays is Flux Blue; the ink ring is the focus.
- A failure or a result marks its message, never its run a second time.
- The signature: the lines of the artwork gather over the first 70% of the time while
  their light grows, then the artwork takes their place, unchanged.
- In a still page, lines a unit apart close from one measure to the other. The height is
  the measure, to scale, and the figure says so.

## The tokens

Signed on 2026-12-24, and again with the fixes of their crit. Each `transition` holds a time, a
wait and a curve (ADR 0059). A distance goes from the edge of what changed to the far side of
the line. The two doses are data: *still* is Evidence, and every
context when the reader asks for less motion; *moving* is Product and Brand (ADR 0060).

| Token | Still | Moving | For |
| --- | --- | --- | --- |
| `motion.arrive` | 0 ms, a cut | 240 ms | something new is here |
| `motion.leave` | 0 ms, a cut | 160 ms | something is gone |
| `motion.fade` | 100 ms | 100 ms | a veil, an edge, a mark: what may fade and holds no words |
| `motion.line.start.1` to `.3` | 1, 4, 10 px | 8, 17, 28 px | where the lines start |
| `motion.line.rest.1` to `.3` | 1, 4, 10 px | 1, 4, 10 px | where they end, when they stay |
| `motion.line.clearance` | 4 px | 4 px | the space a line keeps from a letter, an icon, a focus ring, an edge not its own |
| `motion.line.width` | 1 px | 1 px | each line |
| `motion.signature.gather`, `.light`, `.settle` | 0 ms | 1820 ms; 1560 after 260; 780 after 1820 | the signature, in Brand alone |

- Curves, both primitives: `arrive` is `cubic-bezier(.2, .7, .2, 1)`, for all but the
  signature; `gather` is `cubic-bezier(.25, 0, .2, 1)`, for the signature.
- Colours: `color.mark.change`, ink, for the line that passes; `color.border.structure` for the
  one that stays (ADR 0061). The rules of `tokens/contrast.json` hold both to Lc 45 on page,
  raised and pressed; the lowest is 50.71.
- **One rule for the code:** where the start is the rest, a line that stays fades in where it
  is, and a line that passes is not drawn; anywhere else both travel, at full strength. The
  code asks neither the context nor the setting. The data stop the movement, the rule gives
  the fade, so each platform tests the rule. A signature of 0 ms is its last frame.
- The lines are borders, never grounds: forced colours hide a ground.
- **In a narrow space** the three starts shrink together to fit what is empty beside the edge, or
  under the seam, rounded to whole pixels of the screen (the user decided): 4.5, 9 and 15 px on a
  phone at scale 2. Under 11 px, `rest.3` and one width, there are no lines: a cut, and its words.
- The page settles first, focus and scroll, then the lines are measured: measured before, they
  fall on another row.

## When, and when not

- Lines: a row added, a result, a message, an answer that opens, a dialog, a thing removed.
- **An answer that closes has the lines of a thing removed, in Product as in Brand** (the manager
  session, on the user's delegation, 2026-12-30). The signed drawing is of a note of Brand alone
  (`.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md`, "A gap that shuts"). Product
  follows by the rule of the dose, Brand "as Product, and the signature", and not by a drawing:
  nobody has seen it.
- A text that comes a bit at a time has none until it has ended.
- A cut: hover, pressed, focus, a key; a menu, a tooltip, a tab; a list in another order, a
  filter, a page, a theme; a dialog that closes.
- One mark at a time in a view, and a new act ends the one before. When several things change
  at once none gets lines: the words say how many.
- A wrong field: the lines close on its message, not on the field. A change out of view is said
  in words where the reader is, and draws no lines.
- The words of a row added or removed say where, as "Boot, between Audio and Disks, is no longer
  in this list": with less motion, or out of the window, nothing else does. The place is always a
  link, which brings the row beside it into the window and gives it the focus (the user decided).
- What a motion says is in the words too, and reaches a screen reader once, by the name, the state or a
  message (ADR 0057): an answer that opens by its state, a dialog by its name, the rest as a status
  message.
- A need with no token goes to `/sistema-progetta`, never a time of its own. Known and left
  out: a thing that goes from one place to another.

## Accessibility

- 5 s at most for the signature, 300 ms for everything else; no loop, no flash, no blink.
- Reduced motion follows the setting of the system, with no switch of our own: no movement
  and no scale, a fade of at most 200 ms on what may fade, the rest a cut, the signature at
  its last frame from the start. A setting that changes takes what runs to its last frame.
- What a motion says is also in the picture at rest and in the markup.
- A still field of lines may seem to move, which WCAG 3 explores as "pseudo-motion". **The one
  of the opening page does, says the owner** (2026-12-24): by ADR 0057 a calmer picture takes
  its place, and until then the signature is not built. The field stays in Brand, never under
  words that are read.
- Not met yet: the single flash and visual stimulation, both exploratory in WCAG 3.

## Level references

In `~/.local/share/armorer/references/`, seen on 2026-12-23; the jumps are in the brief.

| Medium | Ordinary | Good | Excellent |
| --- | --- | --- | --- |
| A moment of the brand | `motion-home-github` | `motion-home-stripe`, `motion-home-linear` | `motion-home-arc` |
| A change in an interface | `motion-landscape-dialog-material-web` | `motion-landscape-dialog-radix-themes`, `motion-panel-vaul` | missing |
| A page that proves | `type-danluu` | `motion-landscape-guide-sp-fund` | `motion-figure-distill` |
| A movement in a still picture | `type-cover-cloudflare` | `motion-owner-behaviour` | `motion-still-marey` |
| A specification | `motion-landscape-guide-antd` | `motion-landscape-guide-atlassian` | `motion-landscape-guide-sp-fund` |

The one that is missing was looked for before the routes were drawn, and not found.

## Open points

- The calmer picture of the opening page: the owner's artwork, so the owner's choice. The covers,
  whose lines are as close, were not asked about.
- The owner has seen the motions at real speed on a computer, and understood what changed. A
  phone and a screen above 60 Hz are not seen yet (criterion 11 of the brief).
- For who designs the dialog: its lines need the content to scroll in a box of its own, and with
  text at twice its size on a phone it opened at the button, with the question out of sight. ADR 0143
  answers it: the text scrolls, the answers stay in sight, and the focus is on the title.
- For who designs the dialog: no rule measures its lines on the page under a veil. In light a
  black veil of 5% takes `color.border.structure` on the page from Lc 56.5 to 49.5, and one of
  10% to 42.6, under the 45 it needs. In dark it does not, nor does a veil of the colour of the
  page, as in the trial. So its lines are measured on the ground that the veil gives.
  Since 2026-12-30 a rule of `docs/web.md` takes away the faint black of the browser, 10%.
- For the increment that draws the lines: a line that is seen does not prove that the style sheet
  has the role. With a missing `--color-mark-change`, `border-left-color` alone falls back to the
  ink of the text, the same colour in every view. So its test asks who set the value.
- For who designs the question and the chosen row: with forced colours their plus, minus and
  filled mark vanish, since they are grounds.
- A dense table may have no space under the seam: then a removal is a cut. To see with a real table.
- For the increment of the style sheet: its writer takes three choices, `theme`, `context` and
  `medium`, and no time nor curve, so both generated files leave out `motion.` and the choice by name
  (ADR 0120, `.ai-docs/code/cmd.md`). That increment gives the reduced views back to the style sheet,
  and teaches it a fourth choice, under `prefers-reduced-motion`. Each half step stops (tried): with
  the word alone taken out, the guard names the view; with its call out too, the writer refuses the
  choice.
- For the increment of the signature: `motion/still.tokens.json` gains it at 0 ms, and goes first in the
  list of Product, then `moving`; Brand names `still` with the signature of its own. Four tests stop
  (tried): the signed table, which gains a third column, the grammar, the changelog, and
  `TestMotionsStartAtOnceAndEndInTime`, which takes the signature as its one exception.
- `motion` goes last in the resolver document, after `medium` (ADR 0125): less motion holds even
  on a medium with a motion of its own. The user has yet to confirm it before 1.0.0, with the
  names `motion.*` and the choice `motion`, `full` or `reduced`, which close then.
- **For the user: may words over empty ground fade,** as ADR 0056 says, or nothing that holds words, as
  the description of `motion.fade` does? `docs/motion.md` says neither: it says that what arrives is
  whole from its first instant and that no word moves, which both keep. The advice of the plan is that
  no word fades ("To decide" 4 of `.ai-docs/reports/plans/2026-12-25-usage-rules.md`).
- For who draws a slide, a cover or an A4 page: it never moves, but no token says so. The data give
  Product and Brand the values that move on every medium, a slide too. So a piece takes no start
  and no time from them.

## How it is checked

By the criteria of the brief. Two run today, in the folder beside it: `source/rest.mjs`
with `source/rest.py` say what still changes in a page nobody touches, and
`source/panel.mjs` stops a panel at named times. In the folder of the report of the routes,
`source/make.sh check` stops 12 acts and fails words that are not whole, a motion that is
too long, and any travel of the words in Evidence or with reduced motion; in the folder of
the foundations the same command does it with the tokens. Both follow the words, so neither
sees a line that travels. In the folder of the fixes, `source/make.sh checks` follows the
lines: the values against a table written by hand, the still dose, the distances, the space
to the letters read from the pixels, the setting that changes, the place in the words.
`source/make.sh faults` seeds 15 faults, and each check fails on its own.
