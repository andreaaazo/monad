<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs/motion.md

A part of `.ai-docs/code/docs.md`. The reasons of its rules: `.ai-docs/topics/design/motion.md`.

## What it holds

**`docs/motion.md` has the motion since 2026-12-30,** for a window alone, and says once that a cover, a
slide and a sheet never move. It has the paragraph that stood in "Foundations" of `README.md`. Two rules
of the plan had changed: M21, since the first line round a dialog is now its own edge (ADR 0143), and
M11, which goes there and not in `docs/slide.md`. **Its table of values goes** when both the style sheet
and the JSON file hold the motion. Until then it is the one place where who reads no token file finds
them, as in `docs/slide.md`. What is not in the page, and where it will go: "Open points". The
agreement, with its eight answers:
`.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-motion.md`.

**What may fade, M6, has its home in the description of `motion.fade`,** which says "holds no words" and
"nothing else fades": the user confirmed it on 2026-12-31 (ADR 0168). The page says beside it that no word
travels and that what arrives is whole from the first instant.

## The tests

`docs/motion.md` is read by `tokens/motion_page_test.go`, by the values as they are resolved:

- its table has each token of the motion once, and no other, with its value still and its value moving,
  in every view; the curve and the wait of each time;
- which contexts move and which is still, in each of the four places that say it, the order of the two
  columns too; the names of the transitions; the 300 and the 200 ms, which are those of the test of the
  tokens;
- **four sentences by their names in their order,** since a set of names passed with two of them swapped
  (the critic of 2026-12-30): what draws a dialog, its edge, its two other lines and the ground between,
  by what the description of each token says; the choice `reduced` of `motion`, by the document; what is
  left with less motion, the one time that is not 0 and the starts that point at a rest; and what says
  how much room a line needs. The two colours of a line are held each to its own words;
- three names are literals: `prefers-reduced-motion`, tried once in the pinned browser, with the
  preference and without; `reduced-motion` and `org.freedesktop.appearance`, read in the settings portal
  1.21.1 of XDG, and asked once on a desktop with GNOME 50. No program was built, and nothing was read
  of Android, iOS, macOS and Windows.

What no test holds of it: `.ai-docs/code/tokens/unheld.md`, "The motion".

## Open points

- **Two rules of the motion are not in the guide.** The veil behind a dialog waits for the user (the open
  points of `.ai-docs/topics/design/space.md`): it goes there, in "What is in front" of `docs/space.md` and,
  for its CSS, in `docs/web.md`. The signature of Brand, M23, and the 5 s of M8 wait for a calmer picture
  (ADR 0057): "How they close" then names it as the one that lasts longer.
