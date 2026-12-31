<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs/space.md

A part of `.ai-docs/code/docs.md`. The reasons of its rules: `.ai-docs/topics/design/space.md`.

## What it holds

**`docs/space.md` has the space and the shape since 2026-12-30,** as short as one reading: what who draws
decides. The foundations changed after the plan was written (ADRs 0142 to 0160), so the page follows them
and not the list. Of the list S5, S12, S19, S24, S25 and S26 hold no more, and S1, S10, S16, S18, S27 and
S28 say something else now. The agreement (the manager session, on the user's delegation):

- **What a component will need stays in `.ai-docs/topics/design/space.md`** until one is built: a menu cut
  through its letters, the stops of the arrows, the row that never moves under the finger, the forms in
  forced colours, the widths at which a part changes form, the focus after a removal, what the head of a menu
  says, a dialog with no "Close", a button that waits, and how a column of a table is sorted, kept in sight
  or ended.
- **A line that parts two groups starts from ADR 0080,** which the user decided: space parts them. The page
  then gives the two cases in which a line is added, one of them of ADR 0145.
- **One density, X18, is there with its two heights.** X19, that Evidence wins, is for who changes Armorer.

The run, with where each clause of those ADRs is:
`.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-space.md`.

## The tests

`docs/space.md` is read by `tokens/space_page_test.go`, by the values as they are resolved:

- **each count of lines beside its distance, in every medium and on the whole page,** "two lines,
  `space.group`": the count that stands nearest before the name. And the two ends of the five distances, by
  their size;
- which distance the seam is, "the half line between a claim and its proof": the one whose words say "the two
  sides of the seam". The page is where the word is said, since `window.seam` and four descriptions use it.
  The page and `page.measure` both say that what is read starts after it, and not on it;
- that two texts of one kind stand one line apart in Inter and two in Literata, and on a cover two in Inter
  too: worked out from 250% of the single line of the face (ADR 0079), the size and the line of
  `type.body`, `type.proof` and `type.voice` in each view. The single lines, 1.21 and 1.485, are literals;
- that `type.voice`, `space.group` and `space.part` give several paragraphs in Literata to a quote alone (ADR
  0166), and that no other description speaks of them: `TestOnlyAQuoteInLiterataHasMoreThanOneParagraph`;
- the space between the groups of a label, and over a result of a sheet, by the rules of `docs/slide.html`,
  `docs/cover.html` and `docs/sheet.html`;
- the four edges in their order, each a pixel more, and no edge left out; the 44 and the 36 px of a row, in
  a wide and in a narrow window;
- the names of seven sentences and of the table of the three tasks, in their order, each by what the
  description of its token says.

What no test holds of it: `.ai-docs/code/tokens/unheld.md`.

## Open points

- **Two items of one line: a line apart, or half?** The description of `space.next` gives two items of a
  list in Inter one line; ADR 0085, "Risks", says that items of one line keep half. `docs/space.md` speaks
  of texts longer than a line, and for the others the description stands, as built.
- **What the user has not signed is public:** the rules of ADRs 0142 to 0151 and 0160 were decided by the
  manager session on the user's delegation, and `docs/space.md` gives them to who uses Armorer.
- **How strong the edge of what does not answer is** waits for the user (the open points of
  `.ai-docs/topics/design/space.md`): `docs/space.md` says that it is dashed, and nothing of its strength.
- **The veil behind a dialog,** which would go in this page too: `.ai-docs/code/docs/motion.md`, "Open points".
