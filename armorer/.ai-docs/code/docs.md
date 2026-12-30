<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# docs

How to use Armorer, for a person or an agent who has only the package (ADR 0141). Ten pages today:
`docs/colour.md`, `docs/type.md`, `docs/space.md`, `docs/motion.md` and `docs/results.md`, each a
subject; `docs/web.md`,
`docs/program.md`, `docs/slide.md`, `docs/cover.md` and `docs/sheet.md`, each a thing one makes. The
last three have a page to copy, `docs/slide.html`, `docs/cover.html` and `docs/sheet.html`, each with
its render beside it. **A page on a canvas says only where it differs from the slide,** and links to it
for the rest. `README.md`, "Use it", leads to each page. No page of the plan,
`.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`, is to come. **What a web page takes from the
two style sheets is in `docs/web.md` since 2026-12-30,** its distances and its edges too (the manager
session, on the user's delegation). `README.md` sends who draws or prints a slide, a cover or a sheet in a
browser to "On paper" and to "Fonts" there. So what the space still builds writes its properties there
(`.ai-docs/topics/design/space.md`), and its rules in `docs/space.md`.

**`docs/results.md` has the rules of a drawing and of a claim, and since 2026-12-30 those of the data
too:** "A result as data" left `README.md` for its section "Write it as data", which says only what
joins several members of the contract, since each member is described in the schema. The rules whose
home is a page of a result, by their names in the inventory: in `docs/results.md` D1 to D4, D6 to D8,
D10 to D21, D24 to D30, K10, K15, K18, K23, K24, K29, R8, R24 and W2; in `docs/slide.md` K1, K3 to K9,
K14, K17, K19, K22, K28 and K30; in `docs/cover.md` K2, K11, K13, K16, K25, K26 and K27; in
`docs/sheet.md` K12. D5, a trend that leaves zero, waits for the user.

**`docs/type.md` has what joins several styles of the text since 2026-12-30,** for each medium. Three
rules left the home that the structure gave them (the manager session, on the user's delegation): T34, a
slide seen at two thirds and a cover at a third, holds for two media; T36, the other inks of a style,
joins two styles; T35, what a face says is in the markup too, holds in a program and in a PDF, and
`docs/web.md` keeps the elements of HTML. A page for every medium loses the exception that stood beside
the example: so read each of its rules against `docs/slide.md`, `docs/slide.html`, the page to copy of
`docs/web.md` and the values of a sheet and of a cover, and name there the media where it does not hold.
Two critics found eleven rules that had lost one. Why, with the options rejected:
`.ai-docs/reports/designs/2026-12-30-usage-rules-type.md`.

**`docs/motion.md` has the motion since 2026-12-30,** for a window alone, and says once that a cover, a
slide and a sheet never move. It has the paragraph that stood in "Foundations" of `README.md`. Two rules
of the plan had changed: M21, since the first line round a dialog is now its own edge (ADR 0143), and
M11, which goes there and not in `docs/slide.md`. **Its table of values goes** when both the style sheet
and the JSON file hold the motion. Until then it is the one place where who reads no token file finds
them, as in `docs/slide.md`. What is not in the page, and where it will go: "Open points". The
agreement, with its eight answers:
`.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-motion.md`.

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

## Where a rule goes

- **One home.** A rule on one thing stands in its description. A rule that joins several stands in a
  page. Any other place links to it, `.ai-docs/` too, which keeps the reason and the rejected
  options.
- Which rule goes where, by its name in the inventory:
  `.ai-docs/reports/designs/2026-12-25-usage-rules-structure/source/homes.psv`. One row of colour is not
  out yet, C38, in "Open points", and C14 never will be: a ground may help to tell a state, as the raised
  one of what is chosen (ADR 0142), and never tells it alone, S20, which is in `docs/space.md`. The plan
  gave C14 to the user, by ADR 0080: that ADR does not hold it.
- **No page says** `.ai-docs/`, an ADR, a report or a session: who reads it does not have them.
- Each page says that nothing checks its rules on the work of its reader.
- The names of the pages and their headings may change until 1.0.0. The tests see a link of ours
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
What no test holds of it: `.ai-docs/code/tokens/unheld.md`. `web_test.go` here holds the numbers of its
page to copy, each with its name, its statistic, its sample and its condition, to the entry of the boot
copied in `results/testdata/monados/`, as the reader writes them, and never to `../monados/docs/`, where
a robot writes new ones; and "half the time", within five in a hundred. Its mistakes are made on a small
page of the test, so other words in the page to copy turn nothing red.

`docs/program.md` is read by `tokens/program_test.go`. What stands before "The styles of the text" is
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

`docs/type.md` is read by `tokens/type_page_test.go`, since what it says is held to the styles as they are
resolved:

- the face of each style, in every view, `type.claim.unclear` of a cover too; the style of a name in each
  of its places, a literal, with a word that the description of that style has; the claim of each number
  of lines; the other inks of each style, both ways; the two texts at 600; the one style that a single
  medium has; and, by their descriptions, the inks that change at 36 px and those of a highlight and of an
  empty field;
- the limits, as numbers and with their direction, "80 characters at most": the window of a slide, the
  phone of a cover, the 36 px, the least size on a screen, on a sheet and in a control, the line height,
  the 28 rem. The 80, 45 and 75, and the 16 px and the 500 of a control, are literals: no token has
  them;
- that a slide is seen at two thirds and a cover at a third, worked out from the two canvases.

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

`docs/space.md` is read by `tokens/space_page_test.go`, by the values as they are resolved:

- **each count of lines beside its distance, in every medium and on the whole page,** "two lines,
  `space.group`": the count that stands nearest before the name. And the two ends of the five distances, by
  their size;
- that two texts of one kind stand one line apart in Inter and two in Literata, and on a cover two in Inter
  too: worked out from 250% of the single line of the face (ADR 0079), the size and the line of
  `type.body`, `type.proof` and `type.voice` in each view. The single lines, 1.21 and 1.485, are literals;
- the space between the groups of a label, and over a result of a sheet, by the rules of `docs/slide.html`,
  `docs/cover.html` and `docs/sheet.html`;
- the four edges in their order, each a pixel more, and no edge left out; the 44 and the 36 px of a row, in
  a wide and in a narrow window;
- the names of seven sentences and of the table of the three tasks, in their order, each by what the
  description of its token says.

**The ground between the lines of a dialog is the page** (ADR 0143), so `docs/web.md` takes away the
black that a browser puts behind a `<dialog>`: with it `color.border.structure` goes in light from Lc
56.5 to 42.6, under the 45 it needs. The rule says nothing of a veil on the page behind, which waits for
the user: if one comes, its rule takes the place of this one.

**`docs/slide_test.go` holds the slide,** in the pinned browser where it must be seen:

- `docs/slide.md` gives 19 values, each worked out again from the tokens of a slide that its row names,
  with its sums and its multiples. A row whose last cell is no such value fails.
- Each length that `docs/slide.html` sets by the name of a token is the one of that token, on a slide,
  and so is the size of its sheet when it prints. Three are its own, by name: the height of one Mbit/s,
  the white before the first letter of the claim, and the white between a level and its word.
- Its scale is the largest, to a hundredth, that leaves under the claim the 99 px that `docs/slide.md`
  asks. They are the signed rule: a blank line as the eye sees it, 86 px from the foot of one line to
  the top of the next, and the 13 px that a word keeps above it as below (`fit` and `gap.seen` in the
  sources of `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`).
- What `docs/slide.md` tells who copies the slide to set, or to take away, is in the slide, by name, and
  so is the name with its lowest and its highest that it gives as an example.
- The highest run leaves the same 99 px less the white over a word, 86, and both hold at once.
- **The place of what is drawn, measured in the browser:**
  - a name stands at the first place that the rule of `docs/slide.md` leaves free: its level, then each
    run under it, from the nearest. It starts with its runs, ends before the drawing does, and is 2.9
    capitals from its level at most, nearer than to a line of the other that passes there: the signed
    rule ("Where a word may stand", `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`).
    The 76 px of `docs/slide.md` are those 2.9 capitals. The two names of the slide are two cases, one
    at its level and one under a run;
  - a name put in the row of its value, as `docs/slide.md` says for the third case, keeps its weight and
    its line, clears a higher run, and the words at zero then stand at the start. The test moves them
    there: the slide itself has no such name;
  - the same row under its level, the fourth place, clears the level and the run over it, and is nearer
    to its own than to one under it. The test puts the two spans as the page says, by its words "before"
    and "lowest", so turning them round is red. The words of a row never break: one with no room passes
    the drawing, where a person sees it, and then ends with it, by the two properties that the page
    gives;
  - "Not clear" keeps its tie alone, from the middle of the node that is gone to the lower level, once
    the test has taken away what the page names;
  - the step goes from one level to the other with its two values in either order, and the line from
    the node ends at the higher;
  - the claim is one line of its column, and each of the two ways in which `docs/slide.md` parts a claim
    with no room is a form of the reader, of 90 against 298 Mbit/s;
  - the source stands apart from what is above it, one blank line over "Monad", whose last line is on
    the bottom margin. Its address is one line of its own and the start of the link. The link opens a
    page of `../monados/` that is there, at a commit and on no branch, since each run writes the page
    again: `0603ee21` is the last that wrote the one of the network.
- Its words are set in the family, weight, size, line and spacing of the styles of a slide, as the
  browser computes them; a value is `type.data` at 600.
- **The result that `docs/results.md` shows is the one measured:** the entry of the network in
  `results/testdata/monados/`, with the words, the rule and the conditions that `results/monados.json`
  gives it. The slide says its date. A newer entry there asks for a new page and a new picture.
- **Its words are those of the reader:** the title, the claim, the first three parts of the label
  and the words at zero are given to `Check` of `internal/result`, with the result that
  `docs/results.md` shows. So a change of the contract that would leave the slide behind is red. The
  lanes, the values and the names of the drawing, and its words for who does not see it, are worked
  out from the same result, the lowest and the highest beside each name too.
- The roles that `docs/results.md` gives to the parts are those of the rules of `docs/slide.html`,
  and the differences it says are those that the reader says.
- **`TestTheSlideIsDrawnAsItsPicture` draws the slide again and compares each pixel** with
  `docs/slide.png`, with no tolerance. This can hold because nothing of the machine reaches the
  drawing: the browser is the pinned one, the letters are ours, and two switches take away the
  hinting and the colours of the screen that the machine asks for. Tried on 2026-12-30: the same
  bytes with four configurations of the fonts of a machine, with one font installed, and in virtual
  machines on processors from SSE4.2 to AVX-512:
  `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-results-page/source/processors.txt`.
  Without the two switches the configuration of the fonts did change the pixels. The one that asks
  for letters with no smoothing at all still does.
- **When it is red,** the page, a token, a font or the browser changed, or that machine draws
  otherwise: the same test on another machine says which. Its message gives the command, which
  leaves the new picture in a folder: look at it, and put it in the place of the old one. The pinned
  Go and browser come first in `PATH`. With no `-outputdir` the image lands in `docs/_artifacts/`,
  in the tree. An update of the browser that changes how letters are drawn holds back its pull
  request until then.
- It is not one of the files of `task generate`: who has the package runs that, and nothing it runs may
  open a browser (ADR 0155).

**`docs/canvas_test.go` holds the canvases that differ from the slide,** a cover and a sheet, in the
pinned browser where it must be seen. Each test runs on every canvas of `canvases()`, with the numbers
of its own page, so a canvas more is a row there:

- the values of the page, worked out again from the tokens of its medium, and each length that the copy
  sets by the name of a token. What it sets of no token stands in the row, by name;
- the styles of its texts, the weight of a value read from the page; the roles of its parts, as
  `docs/results.md` gives them; its one theme and context, that its page says too, and its one node;
- the words, by `Check` of the reader; the runs, the levels, the lanes and the words for who does not
  see it, from the entry of the network that the slide shows: a sheet has its upload and its search of a
  name, which is "Not clear";
- the scale, the largest that leaves both whites of the page, to the claim from the highest word and from
  the highest run;
- the place of the tie, of the node, of the step and of the label, by the sums of the page, with the two
  levels in either order; that a claim keeps to its column, and the label to the margins;
- that each word is at most 2.9 capitals from its level, nearer to it than to the other, over nothing, and
  cannot break;
- each part that "Copy it" names is in the copy, as a class, an element or a property;
- what paper does with each ground: a cover keeps all, and a sheet its node alone, so with backgrounds off
  the paper stays white (ADR 0040 keeps the grounds of Brand alone). Every other part that a sheet draws is
  a border: one more ground is red. Compared once with a real PDF, on 2026-12-30. The style sheet gives
  Brand the same `print-color-adjust` that the cover sets, so no test sees the line of the cover go;
- the picture, pixel by pixel, as for the slide.

`docs/cover_test.go` holds what a cover alone has: its rows, as many as the reader writes at most; its
address, the start of the one of the study; its title, by the reader; the two claims that the page gives,
of 151 and of 90 against 298 Mbit/s, and one too wide for its column; the four places of a value, set by
the words of the page, and the capital that it leaves over the words at zero; the number of runs one row
over those words, from either end of their line, in a form that `Check` takes; "Not clear", made as the
page says, in one row and with its tie under it.

`docs/sheet_test.go` holds what a sheet alone has: its study, by the title of its page, with its day and
its address, said once over who signs, since both results are of one study; the same words, of another
study, at the end of the first label; no paragraph that ends with a word alone, tried with a longer one of
the reader; the height that one result takes from the other, with the last still on
the bottom margin; a second result that holds, given the parts that the page names; the four lines over
each result; one title, in the tab and on the page; a row that ends with its drawing.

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
each increment is read rule by rule against `homes.psv`, and its report says what it found. Of the slide:
that at the commit of its link the page has its numbers, which `git show` says, 298 and 151 whole and
those of the sheet rounded, 22 and 23 for 22.27 and 22.55, and the job of the tests cannot, with no
history there; the name of its source and who signs are typed, and seen in the picture alone, as the ink
of the address is; the words of `docs/slide.md` on where each part stands, on the row over its level, on
what leaves first, on why the link is of a commit, on the PDF and on a small window, and the word of
`docs/results.md` that parts a page from a slide; the four places of a value and its name, on any result
but that of the slide; that the address answers on the web; and that its PDF has no margin, keeps its
ground and opens the address, tried by hand on 2026-12-30. Of the cover: which of its two kinds a page
takes, what leaves the label first, that a condition never does, the initials on a wallpaper, which side
of its level a value takes, first the right and then the left for the number of runs, a white over a run
larger than the page asks, that its runs are small from nine lanes on, and the words that an image
needs beside it. Of the results: which form a result
takes, from how many runs on a value is written alone, and all that "Write it as data" says beside its
lists of words. Of the sheet: on which result the node is, when the words at zero are shorter, that the
study is under the last result, that the one of the first is a `p` with a commit of its own, and what
paper keeps with backgrounds and without, with its PDF of one page of A4, tried by hand on 2026-12-30.

## Open points

- **C38, "equal series take a hue only beside their marker and their name",** waits for the roles of ADR
  0131: today no role gives a series a hue, and who read the rule would invent one. Decided on 2026-12-25
  by the session `manager-sessioni-claude`, delegated by the user.
- **X11 and X12,** how a program finds a view and which theme a file takes, are provisional (ADR
  0117). They were public already, and moved as they were.
- **What `docs/web.md` still says twice:** "On paper" says again that a state is told by its sign and its
  words, C11, with a link to `docs/colour.md`: on paper its reason is another, and a test holds the
  sentence whole.
- **The table of the page to copy of `docs/web.md` has no line between its two rows,** and `docs/space.md`
  says that one "can" be needed there: two rows a line apart say nothing false. A longer table has no
  example yet.
- **Two items of one line: a line apart, or half?** The description of `space.next` gives two items of a
  list in Inter one line; ADR 0085, "Risks", says that items of one line keep half. `docs/space.md` speaks
  of texts longer than a line, and for the others the description stands, as built.
- **What the user has not signed is public:** the rules of ADRs 0142 to 0151 and 0160 were decided by the
  manager session on the user's delegation, and `docs/space.md` gives them to who uses Armorer.
- **Two descriptions name two other tokens:** the pressed primary and destructive actions, which name
  `edge.rest` and `edge.pressed`. No increment has them yet.
- **Two rules of the text are not in the guide:** T24, 12 px for a byline, since no style has it and the
  page would send its reader to break "no product has a size of its own" (the manager session, on the
  user's delegation); and T6, a quotation in one paragraph, which waits for the user
  (`.ai-docs/topics/design/type.md`, "Open points").
- **Three rules of the motion are not in the guide.** What may fade, M6, and the veil behind a dialog
  wait for the user (the open points of `motion.md` and of `space.md` in `.ai-docs/topics/design/`): the
  first goes in "What moves" of `docs/motion.md`, beside "no word does", the second there, in "What is in
  front" of `docs/space.md` and, for its CSS, in `docs/web.md`. The signature of Brand, M23, and the 5 s of
  M8 wait for a calmer picture (ADR 0057): "How they close" then names it as the one that lasts longer.
- **How strong the edge of what does not answer is** waits for the user too (the open points of `space.md`
  there): `docs/space.md` says that it is dashed, and nothing of its strength.
- **On the runner of CI the picture is not tried yet:** it draws it for the first time when this
  reaches it, and keeps no image of a red run. If it differs there and nowhere else, that test goes
  and the picture stays (the manager session, on the user's delegation). The others hold the
  lengths, the styles, the words, the values, the lanes, the roles and the scale. What nothing would
  hold then: the place of each part, and that the picture is of the page as it is.
- **What the crit of the slide leaves to the user** (`.ai-docs/reports/crits/2026-12-30-docs-slide.md`):
  the words of the upload, which say a file that the study does not send (1), and "Each line is a run",
  beside lines that are no runs (5). The short condition proposed there does not fit a cover: the crit
  below has the new one.
- **The slide was filled by its own rules with the 71 differences of `results/testdata/monados/` that
  hold,** by a script on 2026-12-30: `.ai-docs/reports/reviews/2026-12-30-implementation-docs-slide-fixes.md`.
  No test does it. What does not fit whole:
  - two have no free place for the words at zero, as in the signed composition: 122 against 6,023
    random writes, and the clock one hour ahead. By the page they have no drawing;
  - seven have a label too long for the canvas, by 10 px or by 66, with the study already gone from
    the source, and were so before. By the page the drawing leaves and then the key, three lines: much
    for 10 px. Their conditions take three or four lines.
- **The slide was filled again on 2026-12-30 with all the 126 comparisons,** the 55 that are "Not clear"
  too. By the three places that it gave until then, 23 of these had none for the second value: over the
  lower of two close levels it is nearer to the line of the higher. The fourth place is theirs, for the
  value and its name together. 22 take it, and one ends its row with the drawing. Two still have none,
  those above; and seven more labels are too long, 14 in all, from four conditions. When results are
  added, the scripts of `.ai-docs/reports/designs/2026-12-30-cover-and-sheet-to-copy.md` fill the page
  again: no test does.
- **The cover was filled too:** 91 of the 126 are whole. 34 have a row wider than its 614 px in each
  form that the reader writes, from six phrases, for `/copy-scrive`; the clock one hour ahead has no
  place for its zero. 23 of the 91 have no room for the number of runs in their label: it stands over
  the words at zero, on 18 at the right and on 5 at the left. On 6 a value came less than a capital over
  those words: 4 take the other side of the level, and 2 cannot, "38%" with 36 px and "37%" with 29.
- **The sheet was filled with each of the 126,** once as its first result and once as its last: 124 are
  whole. The same two of the slide have no place. In 99 the last result takes height from the first. In
  seven the two results are of two studies, and each says its own. "Disks of a server benchmark" takes two
  lines with its day, which never breaks.
- **What the crit of the cover and of the sheet leaves to the user**
  (`.ai-docs/reports/crits/2026-12-30-docs-cover-and-sheet.md`): the simulated line in the words of the
  network (5). Its proposal D is no longer needed: `.ai-docs/topics/design/composition.md`, "Open points".
- Two lines on where a rule goes, for `CLAUDE.md` and `/implementa`, wait for the yes of the user:
  "To decide" of the design.
