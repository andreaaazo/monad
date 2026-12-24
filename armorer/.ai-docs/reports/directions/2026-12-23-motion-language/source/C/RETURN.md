<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Route C: light, as what remains

**The change comes first; a line stays to show where.**

- **Truth**: readers look at a change after it happened.
- **Evidence**: the brief's section on the eye that comes late. Beyond it, how late the eye comes is an assumption, not tested here.
- **Idea**: the change is a cut, whole in the next frame. Only the mark of its place takes time.
- **Form**: the plus and minus sign already on the page. What came leaves an upright line, as tall as it is. What went leaves a level line, where it closed. The level line is for what leaves the page: a run removed, an answer closed.

The line is ink, 2 px, the weight of the plus sign, on empty ground; 1 px in Evidence. No fill, no violet, no glow, no old words. That is what separates it from the highlight that fades.

## Tokens

| Token | Value | Reason |
| --- | --- | --- |
| `--duration-answer` | 140 ms | Evidence: one line, still again before reading goes on |
| `--duration-leave` | 200 ms | what closes, and the cap of reduced motion |
| `--duration-trace` | 300 ms | Product and the Brand note: the longest the brief allows |
| `--duration-signature` | 2600 ms | the signature only |
| `--curve-leaves` | `cubic-bezier(.5, 0, .75, .5)` | holds, then goes: 95, 79, 47, 20% left at 25, 50, 75, 90% of the time |
| `--curve-arrives` | `cubic-bezier(.25, .5, .5, 1)` | the same curve read backwards, for the veil |
| `--curve-gathers` | `cubic-bezier(.6, 0, .3, 1)` | the signature only |

In `route.css`: `--trace-weight` 2 px; `--trace-off` 20 px from the list, 8 px on narrow pages.

## Each act

- **Note opens**: the answer is whole; the line stands under the minus, beside the answer. Evidence 140 ms, Brand 300.
- **Note closes**: a level line under the question. Evidence 140 ms, Brand 200.
- **Another run is chosen**: an upright line beside the new one, and nothing else: one act, one mark. 300 ms. By keyboard: nothing.
- **The wait becomes a result or a failure**: upright beside the new words. 300 ms.
- **Dialog opens**: whole at once, upright outside it, 20 px off, on the side of the button that asked; the veil arrives. 300 ms.
- **Dialog closes**: gone at once, the veil lifts whole. 200 ms.
- **A run leaves**: level line at the seam, upright beside the message. 300 ms.
- **The run comes back**: upright beside it. 300 ms.
- **Signature**: the lines gather into the initials over the first 55% of the time while their old places stay lit; the old places go out from 30 to 80%, and the artwork takes over from 60%. The one thing that travels, as the brief's exception.
- **Reduced**: the same lines, 200 ms at most; the signature shows its last frame.
- **Cover, slide, A4**: a mass exactly 7.34 tall, the ink line at 7.34, a hairline at 15, to scale. The hairlines between are equal instants of `--curve-arrives`.

## What fell (`out/wide-1` to `wide-4`)

1 new place filled: the web's highlight. 2 outlined: reads as focus. 3 old fill: unchanged rows look chosen. 4 old rules: strike words. 5 rules in the margins: eight marks. 6 bar, new and old: the new half kept. 7 brackets: group what did not change. 8 seam at 1 px: kept at 2 px. 9, 10 line round a row: unseen, or repeats the fill. 11 ring: too small. 12 ring and line: three marks. 13 dim the rest: the whole view changes. 14 ruled, 16 dashed: cross words. 15 underline: reads as a link. **17 upright and level: kept.**

Also fell: four curves, three other marks for what closed, a dialog whose place clears last (it cut words), ten forms of the signature.

## Measured

- `check`, motion on: 0 faults; 140, 200, 300 ms; two curves. A second choice, a close while opening and an open while closing are all answered; nothing left, nothing running.
- `check --reduced`: 0 faults; 140, 200 ms; the same answers.
- `key`: 0 animations.
- Share of the 1440 × 900 window that differs between the first and the last frame, light, any pixel that differs: choose 0.018%, read 0.010%, fail 0.007%, remove 0.150%, Evidence note 0.009% and 0.040% (opens, closes), Brand note 0.013% and 0.099%; the dialog changes the tone of the whole page by its veil.

APCA, Lc:

| Pair | Light | Dark | Brand |
| --- | --- | --- | --- |
| line on page | 96.8 | -96.0 | -96.7 |
| line in the dialog | 102.8 | -94.7 | |
| structure hairline on page | 56.5 | -52.3 | -53.0 |
| "Monad" on the ink mass (slide) | -104.7 | | |

The line as it goes, at 75, 150, 225, 270 ms: light 95, 85, 54, 23; dark -89, -68, -31, -8. In dark it is gone to the eye sooner.

## Risks

- 300 ms may end before a late eye. The new state must say everything alone; the line only helps.
- It is quiet: under 0.2% of the window outside the dialog. It may be missed.
- On a phone, removing a run moves the focus and the page scrolls: the level line is off the screen, the upright one is seen.
- The hairlines of the stills may read as decoration without the caption.
- Upright and level is a code; nobody was asked whether they read it.

**Cost as a system**: small. One line with two forms, opacity only, no copy of old content; about 6 kB of source with the signature. It needs a layout rule, 8 to 20 px of empty margin beside every list, and a rule for a resize during the act: today the line would stay out of place.

## Not verified

Movement at real speed on a real screen, at 60 Hz or on a phone: I judged held frames only. Real readers. Forced colours. Browsers other than Chromium. "Try again": the tool has no act for it. Arrow keys other than down.

## Faults of the kit

- `shot --full` at 390 px often loses the large titles and figures: 7 of 14 shots with this route, 6 of 14 with an empty one; 0 of 28 without `--full`, and 0 of 12 loads of the live page. I retook the pages at rest in a window as tall as the page. Check the narrow full-page shots of every route.
- The flat field kept traces of the letters. Fixed after the critique: the field was built again.
- For `read` and `fail`, the frame before is the page before the choice, not the wait.
- `linear` is refused as a curve.
- KIT advises `first: "picture"` for a signature over the picture; I use `first: "field"` on purpose.

## What more I would have needed

A way to see the acts at real speed.

## To know

- Twice I wrote a temporary file outside this folder (`/tmp/claude-curve.py`, empty, and `/dev/shm/x`, output of `check`); both deleted at once.
- A list of running programs showed me a command line of route B: file names only. I opened nothing.
- `route/scripts/` and `route/wide/sheet.mjs` are the record of how the sheets were made. I moved them at the end and did not run them again from there; the first expect their frames in `route/work/`, which I removed.
