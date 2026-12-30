<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs

How to use Armorer, for a person or an agent who has only the package (ADR 0141). Three pages today:
`docs/colour.md`, a subject; `docs/web.md` and `docs/program.md`, each a thing one makes. `README.md`,
"Use it", leads to each. The pages to come, and their order:
`.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`, "Plan", but for one line of it.
**What a web page takes from the two style sheets is in `docs/web.md` since 2026-12-30,** its distances
and its edges too, which that plan left in `README.md` until increment 7 (the manager session, on the
user's delegation). The motion of a change, which no style sheet holds yet, and the data of a result
stay in `README.md`, and the page links to both. Until increment 1c gives a slide a page, `README.md`
sends who draws or prints one in a browser to "On paper" and to "Fonts" there. So pieces 3 to 6 of the
space write there (`.ai-docs/topics/design/space.md`), and increment 7 writes `docs/space.md` alone.

## Where a rule goes

- **One home.** A rule on one thing stands in its description. A rule that joins several stands in a
  page. Any other place links to it, `.ai-docs/` too, which keeps the reason and the rejected
  options.
- Which rule goes where, by its name in the inventory:
  `.ai-docs/reports/designs/2026-12-25-usage-rules-structure/source/homes.psv`. Two rows of colour
  are not out yet: C14 and C38, in "Open points".
- **No page says** `.ai-docs/`, an ADR, a report or a session: who reads it does not have them.
- Each page says that nothing checks its rules on the work of its reader.
- The names of the pages and their headings may change until 1.0.0. The tests see a link of ours
  that breaks, and none from outside.

## The tests

`docs/docs_test.go` reads the pages and the list of the roles, and holds what they take from the
data:

- `README.md` leads to each, and each link is there: a file, or a heading of a page. It refuses a
  web address and a heading with punctuation, as a path or a heading that is not there. A link is
  written `[words](path)`, in no other form, and words that are a path are the path it opens.
- Each name with a dot between backticks, outside a link and a block of code, is a token or a group,
  with a slash, a comma or a space beside it too. Three are not, and stand in the test:
  `org.gnome.desktop.interface`, a name of GNOME, `armorer.paper`, a layer, and `armorer.css`. So any
  other file is named in a link, never between backticks alone, and `colour.text.primary` fails too.
- A name that starts with a dot is a class, and stands in the style sheet or in a rule of the same page.
  A value with its minus, as `−7.66 s`, is no name.
- The table of the brand: the roles named where a colour stands are every role that takes it, in
  every view. The ring beside the node is the one exception, by its words.
- Lc 45 is the `nontext` of `contrast.json`, and the three numbers of the lines that miss it on one side
  are measured again in every view.
- The list of the roles: `.ai-docs/code/internal/roles.md`.

**`docs/web.md` is read by the tests of `tokens/` and of `fonts/`,** as when it was in `README.md`:
its rules, its page to copy and its code run in the pinned browser, and its names and numbers are held to
the data (`.ai-docs/code/tokens/tests.md`, `.ai-docs/code/internal/css.md`, `.ai-docs/code/fonts.md`).
The test that wants every property known, the one that spells it after its token, and those of a large
text, of the attributes and of the classes read `README.md` too, so a name written there again is seen.
What no test holds of it: `.ai-docs/code/tokens/unheld.md`.

`docs/program.md` is read by `tokens/views_test.go`. What stands before "The styles of the text" is
held sentence by sentence, as when it was a section of `README.md`
(`.ai-docs/code/internal/views.md`). There, each member of a colour in the schema has its row, but for
`colorSpace`; and the item of `CHANGELOG.md` on the views names each, its two files and the members of a
view, and nothing else. The styles are held by their names and values, both ways, there and in the
schema of the views:

- The rows are the members of the schema, the names of each row are a literal, and so are those of
  the text around.
- **Each example is worked out again from its rule,** and never copied: a `rem` in each case, a space
  on larger letters, where the letters stand in a line, a canvas. What a system or a font says is a
  literal of the test: Android's 30 for 18, the ascent of Barlow and of Inter.
- The kinds in the schema are those of the four faces. The four members that two schemas share have
  one text.
- Of the words alone, a test holds those that would draw a wrong text: the ink "of the same view", a
  line "never a multiple" of the one of the font, a space "with its unit", `liga` and `calt` "off".
  The rest: `.ai-docs/code/tokens/unheld.md`, "A style outside a web page".

**What no test holds, and a review reads:** all the other words. A rule turned round ("take away the
ring of focus"), the column "Never" of the brand, the notice that nothing checks the rules, and a
rule said twice in new words: seeded on 2026-12-25, for the design or here, each passed. So each
increment is read rule by rule against `homes.psv`, and its report says what it found. The test that
sees the same words twice comes with increment 1c.

## Open points

- **C14, "a state has no ground of its own",** waits for the choice of the user on space and shape:
  ADR 0080 may change. **C38, "equal series take a hue only beside their marker and their name",**
  waits for the roles of ADR 0131: today no role gives a series a hue, and who read the rule would
  invent one. Both decided on 2026-12-25 by the session `manager-sessioni-claude`, delegated by the
  user.
- **X11 and X12,** how a program finds a view and which theme a file takes, are provisional (ADR
  0117). They were public already, and moved as they were.
- **K21, the space between the groups of a label,** waits for the revision of the space. Increment
  1c moves `slide.md` without it, so its test of the values counts 19 of them and not 20.
- **What `docs/web.md` still says twice,** and which increment takes it away:
  - its two tables of properties, and the line on the widths of a window, repeat words of 15
    descriptions, by runs of seven words: eight of the space (7), seven of a drawn result (1c). The rows
    are held to the names of the sheet, so a row stays when its words go;
  - four phrases of those tables stand in "Foundations" of `README.md` too: the line of one run and
    the space to the next, the line of zero and those of a grid (1c), the thickness of a line, which
    says what happens, and what answers a click or a touch (7);
  - which role draws each part of a result stands in the descriptions of the roles too (1c);
  - "On paper" says again that a state is told by its sign and its words, C11, with a link to
    `docs/colour.md`: on paper its reason is another, and a test holds the sentence whole;
  - "a proof of one line has no claim" stands in "Foundations" of `README.md` too (3).
- **Rules of a web page that nobody outside can read yet,** for increment 3, by their names in the
  inventory: X17, a page works from 320 px and with text at 200%; T30, a claim grows with the text of its
  reader; T31, a table and a command are read whole in a narrow window; T35, what a face or a size says
  is in the markup too.
- Two lines on where a rule goes, for `CLAUDE.md` and `/implementa`, wait for the yes of the user:
  "To decide" of the design.
