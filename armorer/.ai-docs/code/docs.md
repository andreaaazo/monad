<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs

How to use Armorer, for a person or an agent who has only the package (ADR 0141). Ten pages today:
`docs/colour.md`, `docs/type.md`, `docs/space.md`, `docs/motion.md` and `docs/results.md`, each a subject;
`docs/web.md`, `docs/program.md`, `docs/slide.md`, `docs/cover.md` and `docs/sheet.md`, each a thing one
makes. The last three have a page to copy, `docs/slide.html`, `docs/cover.html` and `docs/sheet.html`, each
with its render beside it. **A page on a canvas says only where it differs from the slide,** and links to
it for the rest. `README.md`, "Use it", leads to each page. No page of the plan,
`.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`, is to come.

Its parts, in `.ai-docs/code/docs/`, have the name of the page that each explains: which tests hold it, its
open points and, where there is something to say, what it holds and why. They are `colour.md`, `type.md`,
`space.md`, `motion.md`, `results.md`, `web.md`, `program.md`, `slide.md`, and `cover-and-sheet.md` for the
two that the same tests hold. How the three pictures are compared and drawn again is in `slide.md`. Here is
what holds for every page.

## Where a rule goes

- **One home.** A rule on one thing stands in its description. A rule that joins several stands in a
  page. Any other place links to it, `.ai-docs/` too, which keeps the reason and the rejected
  options.
- Which rule goes where, by its name in the inventory:
  `.ai-docs/reports/designs/2026-12-25-usage-rules-structure/source/homes.psv`.
- **No page says** `.ai-docs/`, an ADR, a report or a session: who reads it does not have them.
- Each page says that nothing checks its rules on the work of its reader.
- The names of the pages and their headings may change in any version (ADR 0170). The tests see a link of ours
  that breaks, and none from outside.

## The tests

`docs/docs_test.go` reads the pages and the list of the roles, and holds what they take from the
data:

- `README.md` leads to each, in the table of "Open the page of what you make", and each link is there,
  of the pages and of `README.md`: a file, a folder or a heading. It refuses a web address, a link with
  a title and a heading with punctuation, as a path or a heading that is not there, and a path that
  starts with a slash. A link is written `[words](path)`, in no other form, and words that are a path
  are the path it opens. Nobody asks that a link of `README.md` shows its path. The slash at the end of
  a folder and a `./` before a path are not looked at, and a comment in a block of code passes for a
  heading.
- Each name with a dot between backticks, outside a link and a block of code, is a token or a group,
  with a slash, a comma or a space beside it too. Four are not, and stand in the test:
  `org.gnome.desktop.interface`, a name of GNOME, `org.freedesktop.appearance`, one of the settings
  portal of Linux, `armorer.paper`, a layer, and `armorer.css`. So any other file is named in a link,
  never between backticks alone, and `colour.text.primary` fails too.
- A name that starts with a dot is a class, and stands in the style sheet or in a rule of the same page.
  A value with its minus, as `−7.66 s`, is no name.
- The list of the roles: `.ai-docs/code/internal/roles.md`.

**`docs/promise_test.go` holds "What a version promises" of `README.md`** to the files (ADR 0170):

- the layers, on both sides: those outside are the ones that the style sheet names inside `armorer`, and
  those promised are `armorer` and the one of the rules of `docs/web.md`;
- the attributes are those of the style sheet, and the choices those of the resolver document, no more
  and no fewer;
- each name between backticks, on both sides, is one that was decided, as many times as it was written, and
  each file, folder and class among them is there;
- the members that the Design Tokens format may take are those that a style of the views and
  `tokens/extensions.schema.json` both have (ADR 0172);
- `docs/web.md` and `docs/program.md` send there. The three names that are final are held in
  `cmd/generate/`, which refuses an old name for each.

**`docs/home_test.go` holds the one home** (ADR 0141):

- **No page, and not `README.md`, says seven words in a row that stand in another place, or in
  another part of itself.** The places are the descriptions of the tokens, those of the schema of a
  result, the pages and `README.md`. What is still said again is a list in the test, `waits`, by the
  name of the place, once for each paragraph, item or table: one more is red, and so is one that is
  gone and still on the list. A name between backticks or a link ends a run: "of `x` and of `y`, and the
  one" stands in any two pages and says no rule. The notice that nothing checks the rules does not count.
  The test does not see a rule said again in new words, nor one whose names leave no seven words in a row.
- **Two descriptions with the same words pass:** some twenty groups of them do so, most on purpose, as the
  series of a chart or a hover and its press. A description is read alone, beside its own token.
- A paragraph, an item or a table of `docs/colour.md`, `docs/type.md`, `docs/space.md`, `docs/motion.md`
  and `docs/results.md` that names a token names two or more: a rule on one stands in its description. This
  is how a row of `docs/colour.md` on the line that parts was found, and joined to the one on the edge.
- A description names one other token at most, but for the two that the test lists.

**What no test holds, and a review reads:** all the other words. A rule turned round ("take away the ring
of focus"), the column "Never" of the brand, the notice that nothing checks the rules, and a rule said
twice in new words: seeded on 2026-12-25, for the design or here, each passed, and so did three of
`docs/type.md` on 2026-12-30: "always justify", "and by how large", "one line of proof is a claim". So
each increment is read rule by rule against `homes.psv`, and its report says what it found.

## Open points

- **Two descriptions name two other tokens:** the pressed primary and destructive actions, which name
  `edge.rest` and `edge.pressed`. No increment has them yet.
