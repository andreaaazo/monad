<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The tests of tokens

A part of `.ai-docs/code/tokens.md`: how the decisions of `tokens/` are held. What is left to a
review is in `.ai-docs/code/tokens/unheld.md`. The families of colour have a part
of their own: `.ai-docs/code/tokens/rules.md`, "The tests of the families". A *view* is one choice of
theme, context, medium and motion: there are 60.

## The tests

- `tokens_test.go` holds the one table of the signed values, as literals: each primitive with its
  colour, each role with its primitive in light and in dark, and what Brand changes. It is compared
  whole with every view; on a sheet the four states take the ink of the text (ADR 0048), and each
  canvas has its seven measures. The motion has two columns, *still* and
  *moving*, and not one for each context: Evidence and less motion are one dose by construction (ADR
  0060). The table is signed too: whoever edits a value and its row together changes the form, and
  no test can tell.
- **Two witnesses for the steps, neutral and chromatic:** the check of the generated files, and the
  table, which holds the ends too: the steps are rounded, so a last digit of Paper White can change
  with no step moving. Together they say that the rules give the signed steps: no test derives them.
- What the table cannot tell, since it changes with a new role, has a test of its own:
  - a brand colour serves only the roles its card names. The test compares colours, not aliases, so
    a role that reaches the violet through another role is found too;
  - a name follows the grammar, with its categories, variants and states as closed lists, and holds
    no colour word (ADRs 0009 and 0013). A new state is added to the list with its role. No name
    holds a theme, a context, a medium or a choice of `motion`, nor a face, a weight or a size of a
    text, nor before `-small`, the one word that a dash adds, for the runs where they are many. The
    parts of a measure are open, as the roles are, and its sides are a closed list; an event of the
    motion is any word, and the parts of its lines are a closed list; so is a style any word, and the
    number of a claim is 2, 3 or 4;
  - a chromatic name says the rounded hue and the exact lightness;
  - what a description promises of two tokens: the ring of the node is the page in dark and in
    Brand, and the ink in light; the fill at rest, hovered and pressed comes nearer the page in
    order; one series is quieter than the ink; the raised surface is lighter than the page.
    The order of the four series is in `constraints.json`. The one of the fill stays here: its
    constraint says how far the states are, and swapped they would pass it;
  - a role, a measure or a motion that a description names exists, so a rename finds the words that
    keep the old name. How a name is read has a test of its own, one name of each group: no
    description names a motion today, so a group forgotten there would be seen by nothing;
  - the file of the primitives holds only primitives, one of a theme only colour roles, one of a
    context styles and the place of the text too, one of a medium the measures and the space too, one
    of the motion only motions, and the file of the styles only them: a map from the folder to what it
    may hold. The reader does not refuse a role beside the primitives that every theme covers: it would
    never be seen, and a tool that reads that file alone would show it;
  - each file types its own tokens, on the token or on a group above it. An alias with no type takes
    the one of its target, so the reader and the schemas let the type go, and a tool that reads that
    file alone would not know that its roles are colors.
- **The list of the views is written by hand, and a test compares it with the document:** a view
  that one of the two lacks, or that the list has twice, is refused by its whole input, so a choice
  more is seen with no edit of the test. Made from the document, the list would lose a medium with
  it, and every test would stay green.
- **The lengths:** `.ai-docs/code/tokens/lengths.md`.
- `pages_test.go` holds no test: it has the functions that the other files read `README.md`, a page of
  `docs/` or `CHANGELOG.md` with, whole or by a section, an item, the rows of a table or the names
  between backticks, and the one that finds the tokens whose description says some words.
- **`extensions_test.go`** holds each token to `extensions.schema.json`, as `schema_test.go` holds the
  other files, with the faults on both ends of each member; the media of the schema to the ones of the
  document; and the members that `CHANGELOG.md` names to those of the schema. The official schemas
  leave `$extensions` open, so a member spelt wrong is seen here, and by the table of the token that
  has it.
- **The motion** has tests for what its words promise, since a value changed with its row passes the
  table:
  - no wait, and no time under 0 or over 300 ms, 200 with less motion (ADR 0057): a style sheet drops a
    declaration whose time is under 0, and says nothing. The signature lasts longer, and will be
    named there as an exception;
  - in the still dose what comes and what leaves are cuts, and the short fade stays (ADR 0060); what
    leaves is never slower than what comes;
  - the nearest line rests as far as it is wide, the gaps narrow towards the edge, and a line travels
    in the moving dose alone, from 28 px at most (ADR 0056);
  - each motion names its curve, and writes none;
  - each motion stands in one file, by a literal list: the table cannot tell which file gave a value;
  - `reduced` is Evidence, on a trial slide that moves too: with `motion` before `medium` in the
    document it fails (ADR 0125);
  - **each limit is a function of its own, tried on literals on both sides of its edge:** read on the
    signed values alone, a limit could be cut with every test green (tried);
  - the farthest line starts one line of `type.body` away, in a wide and in a narrow window: that line
    is 28.0008 px high, so the test takes 0.01.
- **The styles of the text,** in `type_test.go`, have their signed rows there, by medium and in the
  unit of their file. What a value changed with its row would still break has a test, on a text *as
  it is seen*: a slide on a window of 1280 px, a cover on a phone of 390:
  - a claim is never taller than its proof, and is as tall side by side, on a wide window and on a
    slide. One that is not clear is smaller than a win;
  - all that is read is at least 18 px, 16 on a sheet; its line is a whole number of pixels, and at
    least 1.5 of it but on a cover; a line of `type.body` is `space.next` on each medium, so the
    distances stay counted in lines of the text; a heading stands on that line, and on a cover on 64 px;
    no text is taller than its line; up to 24 px nothing is tighter than its face;
  - up to 36 px the ink is `color.text.primary`, and `color.text.display` above. **Each ink that a
    style may take is measured at the size and weight of the style, on every ground of its pairs.** One
    pair misses, and the test expects it with its number: the label of
    `color.action.destructive.pressed` on a dark sheet, 73.8 for 75 (ADR 0126). Selected text is
    asked for the least alone, since in dark and in light it goes over the most of Lc 90 (ADR 0124);
  - the other inks of `type.label` and `type.strong` are a literal, held both ways to the table of
    `docs/type.md` by `TestThePageOfTypeNamesEachOtherInkOfAStyle` (in ADR 0124 it is the test of their
    two descriptions, which had them until 2026-12-30), and the pairs have the weights of the styles
    that take them. The inks of the pairs that no style takes are a literal too:
    `color.text.placeholder` alone;
  - **the limits that `docs/web.md` tells are worked out again from the colours of a sheet:** the label
    that misses, the hint of a field in light and in Brand, the text over 36 px on white paper, which
    no pair has, and the same text while it is selected;
  - `README.md` sends to the files that hold the styles and to no other: the folder of a choice that
    changes none, or another schema, is refused. A larger title is told in `docs/web.md` for each
    context and window that has one, and for no other;
  - a style writes neither a face nor a weight, and the faces are the four of `fonts/fonts.json`.
- **What a program is told of a style,** in the schema of the views and in `docs/program.md`:
  `.ai-docs/code/docs/program.md`. What `type_page_test.go`, `motion_page_test.go` and
  `space_page_test.go` hold: `type.md`, `motion.md` and `space.md` of that folder.
- **The faces of a page,** in `faces_test.go`: the families of the tokens, each with its substitute,
  are those of `fonts/fonts.css`, both ways; each style has a face of its weight in each view, by a
  limit tried on literals; `docs/web.md` and `CHANGELOG.md` name the file and the four substitutes,
  the first the one weight of Barlow, and `README.md` how the names end that a program with no page
  leaves out. The family that `docs/web.md` shows whole is one of the tokens, and its code asks for each
  face that a style takes, by a weight of a style; that the code works is a test of `fonts/`.
- The defaults are a literal (ADR 0025), and no input at all resolves as they do.
- Every `.tokens.json` in the folder is a source that the document names, and the other way round.
- **`official_test.go` holds each file to the official schema that its `$schema` names** (ADR 0023),
  so each file must name one, where the reader lets it be absent. The reader is our own reading of
  the format, and the schemas are the one of its authors.
  - **The validator is held too,** since an update of it may change what it does. Each keyword of
    the schemas that can reach our files was switched off, one at a time, in a copy of it at v0.4.4:
    a test failed for each. Not held: `format`, which it never applies, and `additionalItems`, which
    only an easing curve uses: `maxItems` refuses the same curve of five numbers.
  - An unknown flag, a member whose value is `true`, is tried in every object. The schemas take it
    only beside a `$ref`. They leave open three maps too, `sets`, `modifiers` and `contexts`, whose
    names are free: there it is refused for its value. A fourth, `$extensions`, takes any member, so
    the test takes it out first, and our schema closes it.
  - The digest of each schema is a literal of the test. A new edition of the format gets a folder of
    its own, and the user's yes: publishing files of others is a one-way door.
  - The schemas do not replace the reader. They take a member beside a `$ref`, an alias to nothing,
    a default that is no context, and a text in place of a color: they do not carry down the type of
    a group, so a text passes as a font family. The reader refuses each, and says where: a schema
    that refuses names only the file.
- **`contrast_test.go` holds the 112 signed rows,** each with its use, size, weight, least contrast
  and Lc in light, in dark and in Brand, and compares them whole with every view: 6600
  measures, 110 in each, since two rows are of light alone and two of dark and Brand. On a sheet a
  state has the Lc of the ink of the text on the same ground, and a ground with no row of that ink
  is said by its name. The Lc are those the user signed; the least ones were worked out apart, from
  ARC's page. A row and its value changed together pass, as in the table of the colours.
  - A sheet is measured at the size of a window, 18 px, which no style has there: at its 16 px a test
    measures each style, above (ADR 0124).
  - No row stands on white paper, where all but Brand stands once a browser leaves the grounds out:
    the text over 36 px is measured there, above. Tried by hand: a state has Lc 104.8 there, and the
    ink of a filled button or of highlighted words 0, so both keep their ground (`docs/web.md`, "On
    paper"). Brand asks the browser to keep its ground (ADR 0040): printed by the pinned Chrome with the
    grounds off, it does, and its text has 96.7 (2026-12-25). Without that request Chrome darkens the
    words by itself, to 53.4; one that did not would leave them at 7.6.
  - Every colour role of every view has a pair, as a token or as a ground: a new role fails until
    it has one, a colour with an `alpha` too, which no pair may name: it takes an exception by name.
  - Fifteen seeded faults change one token in memory, and the test expects exactly the pairs and the
    gaps they break: one that breaks nothing shows that the checks do not refuse too much. Three hold
    the weights: an error at 69.99 for 70, refused as a label alone, one at 59.77 for 60, refused as
    a strong word too, and a destructive fill that leaves its label 69.87 for 70. A fault on a token
    that is missing says its name and fails alone: a panic there stops the program, and hides the
    tests that had not ended, other ones at each run (tried).
  - The words of a role give the lightest weight of its uses `text` and `spot` at 18 px when it is over
    400, and no other "weight" with a number. On a sheet the words of a state give none: it has the ink
    of the text there.
  - So a rule taken away together with its rows is still seen, by those words or by the weights of the
    styles, for each ink that a style may take beside its own. For `color.text.primary` and
    `color.text.placeholder`, for the weight of `color.text.display`, and for one ground taken out of
    a rule, only the signed rows say so (tried).
  - The choices the schema allows in `when` are those of the resolver document, both ways, but for
    `motion`, which no pair depends on: a new theme, context or medium is added to both.
- **`constraints_test.go` holds the ten signed gaps** in every view. One is between the ink
  round the layer in front and the grey of a control, which a window behind keeps: without it the first
  could take the second, and every pair would pass (tried). Brand takes those of dark, and each other
  medium those of a window, since no state is in a gap. A row and its value changed together pass here
  too.
- **`schema_test.go` checks a file of ours against the schema we wrote for it, the same way for the
  rule of the neutrals, the one of the families, the pairs, the constraints and the resolved views:**
  the file passes, each edge passes, each fault is refused, and the schema describes each member. One
  test asks for the file and then for its edges, which start from it: it stops on the error of the
  file. Every fault changes one member of the real file, and stops the test when it changes nothing.
- `sheet_test.go` reads the style sheet as text: its properties are the 33 roles and the 29 lengths and
  no other, never a `--window-*`, the order of its layers, and `light` before `dark`. No browser shows
  that last one, since a browser always has a preference. It holds each `--color-` name in `README.md`
  and `docs/web.md` to a property of the sheet, and the one that the second says Brand leaves out to
  the block of Brand, and it closes the list of what the sheet does beside the roles: its plain
  properties, `!important` on a `color-scheme` with `only` alone, three conditions of `@media`, print,
  a narrow window and one where a claim stands over its proof, three of `@scope`, and one class for
  each style, which `docs/web.md` and the changelog name too, with a link to each of the two files that
  it needs. A ground kept for the screen, or a role that a product cannot set, passes in the browser.
  It holds the attributes of `docs/web.md` and of the changelog, and of the table that a product
  copies, to those of the sheet, both ways. It holds the roles that print in the ink of the text to the
  ones `docs/web.md` names there, and that ink to the one it names.
- **`browser_test.go` proves the style sheet in the pinned browser** (ADR 0039,
  `.ai-docs/code/internal/browser.md`), against the same table of signed values. A page that throws,
  or that lacks a file, fails it with the name of the fault. It escapes the path of its page, and a
  test of its own holds that: without it, a checkout in a folder `a%41b` read the page of the one in
  `aAb` beside it, and a broken style sheet passed (tried):
  - in each preference of the system, and in each again where the browser imposes a dark theme, 123
    combinations: 12 choices on the page, 105 of a page with a section, a theme inside Brand among
    them, and 6 beside the line of a product that sets `color-scheme: light dark` on `:root`. That
    line takes `only` away, so the page of a light system turns dark there: it is what shows that
    the browser does impose dark, and that the test is not asking for nothing;
  - in each one, the 33 roles, the ground and the ink that are drawn, and a native field, dark where
    it must be. A role that is no alias is not read here, and an alias whose colour has an
    `alpha` is red until `computed` can write one. The field is left out of a theme inside Brand, which
    is not supported: it follows its own section;
  - in each one, every custom property that is no colour, by name and value, against the signed
    lengths: a property more is refused, as a `--window-seam` that leaked. The window is 1200 px wide
    in two of the four systems, 1199 in the third, the two sides of 75 rem, and 895 in the last, under
    56, where a claim has its values of a narrow window. Paper is read after each. No
    context changes one, so a section has those of its page. On paper the rules of `docs/web.md` are drawn
    too, so a page and a section of Product have the 25 rem of its example there;
  - 117 of them again on paper, read while the browser prints: everything has the values of light, a
    page with no attribute on a dark system too, but for Brand, which keeps its own; the four states
    have the ink of the text; and only Brand prints its ground. The page reads them in a listener of
    `matchMedia("print")`, and keeps the whole report, which the test asks for after the print;
  - on paper too, in 24 combinations that differ, 12 of them in the layer that `docs/web.md` names (a
    count alone passed with half of them written twice, tried), a colour that a product gives the
    error on `:root` and on Brand, and an ink: the error prints as it was set, by its light value in
    a chosen dark too and by its dark one in Brand, and the other three states in that ink. So the
    rule of print stands in its layer, on `:root` and on Brand, not on every section, and names the
    ink, not its colour: with the literal of `internal/css` written again beside a fault in the
    template, nothing else saw it;
  - in as many, the way `docs/web.md` gives the PDF of a slide its state colours back, held to its
    words with the four lines of the sheet: every role prints as on the screen, in light and in
    Brand, but for an error that a product sets on `:root`, which stays its own;
  - a ground and an ink of a product, written before the link, win over the sheet outside a layer,
    and in a layer that the line of `docs/web.md` names; in a layer that no line names they lose.
    After the link they would win with no line at all, and prove nothing.
- **It holds the rules that `docs/web.md` gives a product,** read from the file itself, every block of
  CSS in its order, and drawn on real controls in the 12 choices of a section, on screen and on
  paper: each colour is the signed one of its role, a link takes the ink of the words around it, a
  highlight included, and keeps its underline, hovered too, a filled button has its three fills, its
  ink and its edge, a disabled control is dashed with no fill, a filled or a pressed one too, and a
  class of an error of the product wins over `.field`, but not once the field is disabled. A part
  with an ink of its own keeps on the screen the state colours of the theme; on paper it keeps its
  ground, and its states and its edge take that ink. In a second part, the state that it sets stays
  its own in both. The expected parts are a table in the test, so whoever changes a rule of
  `docs/web.md` changes it too.
  - `sheet_test.go` closes the list of the conditions and the layers of those rules: the pinned
    browser prints in colour alone, so a rule for colour printers only passed (tried). It closes the
    list of their selectors with a colon or an attribute too, in any order. In the browser these
    passed: `:focus` in place of `:focus-visible`, which draws the ring after a click too;
    `::selection` with no `:root`; a rule more for `:active`. It is a list of names: a rule with a
    new state enters it, and one with neither in its selector is not seen. The browser draws the
    rule of a context on a section alone, so `section[data-context]`, which leaves `<html>` out, is
    seen by the list only. It holds the four lines of the part to the ones of the sheet, and the
    words "After the link". It holds each border and outline of the rules as a literal, with the
    names it takes: `edge.gap` and `edge.attention` are both 2 px, and the browser passed with one in
    the place of the other, and with `thin` or `0.0625rem` by hand (tried). And it holds the classes that
    "In forced colours" calls the reader's own to those of its rule: all but the ones that "Links and
    native controls" gives, and none of the sheet.
  - Chromium draws a disabled `<select>` at an opacity of 0.7: its words had the right computed
    colour and were paler on the screen. A render showed it, and the test now reads `opacity`.
  - No page can press or hover a button: `:active` and `:hover` are read as classes. Chromium matches
    `:active` on a disabled button too.
  - A dialog is opened with `showModal()` while the parts are read, on the screen and on paper. Closed,
    its `::backdrop` has no ground even without the rule of `docs/web.md`, and the test passed with
    nothing to prove (tried).
  - The ring of focus of each control is the one that the browser draws with no rule of ours, in
    each section. A filled button has the ring of `color.focus.ring`, with its gap: the one of the
    browser has the colour of the fill, and on dark 7 pixels changed, against 308 now.
  - The rings are read on the screen, where a reader sees them: at the print they are those of paper
    in every run, and a rule for the screen alone passed. The page waits for the focus, which it did
    not have yet at 35 starts of 96 under load (2026-12-24): then no control has a ring. A page that
    never gets it gives no ring, and the test says so.
  - A run in forced colours holds the highlight, the bar, the node and the grey of a disabled
    control; on paper it wants the roles again, and the accent of the browser: Chromium keeps the
    track and the box of a native control in the palette of the system there, and an accent of ours
    was black on black, or white on white in Brand. Chromium drops the forced colours as it prints
    (`Document::InForcedColorsMode`), yet the media query still says that they are active. So the
    rule says `screen`: without it a bar of Brand prints black on Void Black. The 33 roles are read
    on paper there too, in the same 117 combinations: the states print in the ink of the text also
    for a reader with forced colours. The native field is not: it stays in the palette of the
    system.
- **`claim_test.go` draws a claim beside its proof** in the page of `docs/web.md`, 108 pairs in 14 runs
  of the browser: `.ai-docs/code/tokens/page.md`. It reads the signed sizes once for each
  medium: read again for each pair, they took 80 s of processor in the place of 8, before the files were
  loaded once for all the tests.
- **`texts_test.go` reads every text of the page to copy, not only the parts that have a name in a
  test,** in nine sights: wide in each context and in dark, just under 75 rem in Evidence and Product,
  just under 56, 320 px and paper. Until 2026-12-30 a paragraph added there in any size, face or ink
  passed: 23 of 40 faults tried did. It asks what `docs/type.md` and "Text" of `docs/web.md` say:
  - one class, its own on what a browser styles by itself, each value of that style, and one of its inks.
    **It starts from the class and not from what is drawn:** a body at 500 is drawn as a label, and an
    `<h2>` with no class as the text around it. `text-wrap-style`, which the page sets, has its own test;
  - never justified, with a soft hyphen, in capitals by a rule, small ones too, nor underlined out of a
    link; 80 characters a line at the most, no straight quotation mark but in a command. A line is counted
    in its block, and stands in the box of that block, which the style of a claim already trims;
  - in sight: no text on another, hidden, past the left or the top edge, nor changed as it is drawn, as by
    an `opacity`, a `zoom` or a `transform` around it;
  - **the mistakes are in the test,** with those that must pass, and each sight has one that no other
    sees. A page with a fault turns them red too: read the test of the page first;
  - **some honest texts are refused, since the page has none:** `.type-strong` and `.type-code` inside
    another size, which take that size; words highlighted in `color.text.inverse`; a straight mark in a
    `<kbd>` or a `<pre>` with no `<code>`; a `<script>` in the body; words kept for a screen reader alone.
    The first one that comes gives the test the rule of its page.
- A missing role would take the ink of the page, as some roles do: the page gives each a red of its own.
- It reads computed values, in OKLCH with six digits, as Chromium writes them. What a browser does
  after that, as it paints, it cannot see: an imposed dark over a chosen dark, a selection, and the
  sheet of paper itself. The digits past the sixth are held by the literal of `internal/css`.
- **The validator is `github.com/google/jsonschema-go`, in tests only.** It adds no other module to
  the build, where `santhosh-tekuri/jsonschema` brings `golang.org/x/text`; both gave the same
  answers. It is before version 1: an update may change what it does, and the faults show it.
- What the code that is not a test may import is in `.ai-docs/code/scripts.md`, "Go".
