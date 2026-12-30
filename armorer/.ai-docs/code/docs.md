<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs

How to use Armorer, for a person or an agent who has only the package (ADR 0141). Two pages today:
`docs/colour.md`, a subject, and `docs/program.md`, a thing one makes. `README.md`, "Use it", leads
to each. The pages to come, and their order:
`.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`, "Plan".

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
- Each name with a dot between backticks, outside a link, is a token or a group, with a slash, a
  comma or a space beside it too; `org.gnome.desktop.interface`, a name of GNOME, is the one
  exception. So a file is named in a link, never between backticks alone, and `colour.text.primary`
  fails too.
- The table of the brand: the roles named where a colour stands are every role that takes it, in
  every view. The ring beside the node is the one exception, by its words.
- Lc 45 is the `nontext` of `contrast.json`, and the three numbers of the lines that miss it on one side
  are measured again in every view.
- The list of the roles: `.ai-docs/code/internal/roles.md`.

`docs/program.md` is read by `tokens/views_test.go`. What stands before "The styles of the text" is
held sentence by sentence, as when it was a section of `README.md`
(`.ai-docs/code/internal/views.md`). The styles are held by their names and values, both ways, there
and in the schema of the views:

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
- **For increment 1b.** "Text in a web page" is new in `README.md`, and moves with the sections beside
  it (the manager session, on the user's delegation, 2026-12-27). What one style is for is in its
  description, and not there. Its page to copy is read by `tokens/example_test.go`, which finds it by its
  `<!doctype html>`, and `fonts/faces_test.go` reads the section before it by its heading. "On paper" of `README.md` says C11 again: a state is told by its sign and
  its words. And it says how to set a colour of yours, beside "No product has a colour of its own"
  (C9): the page of the web must say that this is how the sheet behaves, and link to the rule.
- Two lines on where a rule goes, for `CLAUDE.md` and `/implementa`, wait for the yes of the user:
  "To decide" of the design.
