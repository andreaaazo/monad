<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The tests of tokens

A part of `.ai-docs/code/tokens.md`: how the decisions of `tokens/` are held, and what is left
to a review. A *view* is one choice of theme, context, medium and motion: there are 60.

## The tests

- `tokens_test.go` holds the one table of the signed values, as literals: each primitive with its
  colour, each role with its primitive in light and in dark, and what Brand changes. It is compared
  whole with every view; on a sheet the four states take the ink of the text (ADR 0048), and each
  canvas has its seven measures, which no window has. The motion has two columns, *still* and
  *moving*, and not one for each context: Evidence and less motion are one dose by construction (ADR
  0060). The table is signed too: whoever edits a value and its row together changes the form, and
  no test can tell.
- **Two witnesses for the neutrals:** the check of the generated file holds the steps, and the table
  holds the ends too. The steps are rounded, so a last digit of Paper White can change with no step
  moving. The two together say that the rule gives the signed steps, so no test derives them again.
- What the table cannot tell, since it changes with a new role, has a test of its own:
  - a brand colour serves only the roles its card names. The test compares colours, not aliases, so
    a role that reaches the violet through another role is found too;
  - a name follows the grammar, with its categories, variants and states as closed lists, and holds
    no colour word (ADRs 0009 and 0013). A new state is added to the list with its role. No name
    holds a theme, a context, a medium or a choice of `motion`. The parts of a measure are open, as
    the roles are, and its sides are a closed list; an event of the motion is any word, and the parts
    of its lines are a closed list;
  - a chromatic name says the rounded hue and the exact lightness;
  - what a description promises of two tokens: the ring of the node is the page in dark and in
    Brand, and the ink in light; the fill at rest, hovered and pressed comes nearer the page in
    order; one series is quieter than the ink; the raised surface is lighter than the page; a
    chromatic step is quieter than Signal Violet, and the structure line has the hue of Flux Blue.
    The order of the four series is in `constraints.json`. The one of the fill stays here: its
    constraint says how far the states are, and swapped they would pass it;
  - a role, a measure or a motion that a description names exists, so a rename finds the words that
    keep the old name. How a name is read has a test of its own, one name of each group: no
    description names a motion today, so a group forgotten there would be seen by nothing;
  - the file of the primitives holds only primitives, one of a theme only colour roles, one of a
    context the place of the text too, one of a medium the measures and the space too, one of the
    motion only motions: a map from the folder to what it may hold. The reader does not refuse a
    role beside the primitives that every theme covers: it would never be seen, and a tool that
    reads that file alone would show it;
  - each file types its own tokens, on the token or on a group above it. An alias with no type takes
    the one of its target, so the reader and the schemas let the type go, and a tool that reads that
    file alone would not know that its roles are colors.
- **The list of the views is written by hand, and a test compares it with the document:** a view
  that one of the two lacks, or that the list has twice, is refused by its whole input, so a choice
  more is seen with no edit of the test. Made from the document, the list would lose a medium with
  it, and every test would stay green.
- **The measures** have tests that the table cannot stand for:
  - the sums of each canvas are literals: the axis, the label, the core that the ring leaves to the
    node, the thick part of the line. They catch a measure changed together with its row. So do the
    shape of a slide, 16 by 9, and of A4 at 96 px to the inch. **The height of a cover follows from
    nothing:** changed with its row, it passes, and a review reads it;
  - the file of each canvas holds the seven itself: once a window has a node, a canvas that forgot
    its own would take that one, and where the values are equal nothing else would tell;
  - a medium names one file at most, by its own name;
  - a measure has the same words on each canvas;
  - a narrow window, a slide and a cover have the colours of a wide window (ADRs 0054 and 0122). The
    generator leaves the last two out whole, so a colour that only they change would be dropped
    unseen; one that only a narrow window changes stops the style sheet too.
- **The space** (`space_test.go`). The table holds each value in each view, with its list of media.
  Beside it:
  - on each medium `space.within`, `.group` and `.part` are ½, 2 and 4 times `space.next`: a line
    changed with its row leaves the others behind;
  - at 75 rem, on A4 and at `window.seam`, the margins, the names, the half line of the seam and the
    whole measure stand in the width there is (ADR 0087). At the seam the measure is the 32 rem of a
    wide window: that of a narrow one, 36 rem, is for one column. `page.widest` holds the same sum, and
    `window.stack` is under `window.seam`, and that under `window.wide`;
  - a length has the same words in each view, but for `space.next` on a cover, whose words are signed;
  - `TestTheWordsSayWhereAWideWindowStarts` holds the 75 rem of each text to `window.wide`, and the
    1200 px too;
  - `README.md` names each property of the sheet, in its table, and no other; each group of the
    space, and no token that is not there. It names the four distances from half a line to four, the
    media of `page.*` and the member that lists them, the three widths of a window with the side each
    is for, the margin of a sheet, and the length that a context changes. `CHANGELOG.md` names the
    same media and member, and in what is not released yet each property and file it names is there.
- **`extensions_test.go`** holds each token to `extensions.schema.json`, and its media to the ones of
  the document. The official schemas leave `$extensions` open, so a member spelt wrong is seen here,
  and by the table of the token that has it.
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
  - each motion stands in one file, by a literal list: the views resolve the same with a token of
    `constant` copied in a dose, and the signed table cannot tell which file gave a value;
  - `reduced` is Evidence, on a trial slide that moves too: with `motion` before `medium` in the
    document it fails (ADR 0125);
  - **each limit is a function of its own, tried on literals on both sides of its edge:** read on the
    signed values alone, a limit could be cut with every test green (tried).
- The defaults are a literal (ADR 0025), and no input at all resolves as they do.
- Every `.tokens.json` in the folder is a source that the document names, and the other way round.
- **`schemas_test.go` holds each file to the official schema that its `$schema` names** (ADR 0023),
  so each file must name one, where the reader lets it be absent. The reader is our own reading of
  the format, and the schemas are the one of its authors.
  - **The validator is held too,** since an update of it may change what it does. Each keyword of
    the schemas that can reach our files was switched off, one at a time, in a copy of it at v0.4.4:
    a test failed for each. Not held: `format`, which it never applies, and `additionalItems`, which
    only an easing curve uses: `maxItems` refuses the same curve of five numbers.
  - An unknown flag, a member whose value is `true`, is tried in every object. The schemas take it
    only beside a `$ref`. They leave open three maps too, `sets`, `modifiers` and `contexts`, whose
    names are free: there it is refused for its value.
  - The digest of each schema is a literal of the test. A new edition of the format gets a folder of
    its own, and the user's yes: publishing files of others is a one-way door.
  - The schemas do not replace the reader. They take a member beside a `$ref`, an alias to nothing,
    a default that is no context, and a text in place of a color: they do not carry down the type of
    a group, so a text passes as a font family. The reader refuses each, and says where: a schema
    that refuses names only the file.
- **`contrast_test.go` holds the 107 signed rows,** each with its use, size, weight, least contrast
  and Lc in light, in dark and in Brand, and compares them whole with every view: 6300
  measures, 105 in each, since two rows are of light alone and two of dark and Brand. On a sheet a
  state has the Lc of the ink of the text on the same ground, and a ground with no row of that ink
  is said by its name. The Lc are those the user signed; the least ones were worked out apart, from
  ARC's page. A row and its value changed together pass, as in the table of the colours.
  - A sheet is measured at the size of a window, 18 px: right for a web page that is printed, until the
    style sheet holds the styles. The 16 px of a sheet get no row: a test measures each style at its
    own size, and comes with the styles (ADR 0124).
  - No pair is measured on white paper, where all but Brand stands once a browser leaves the grounds
    out. Tried by hand: there a state has Lc 104.8, and the ink of a filled button or of highlighted
    words 0, so both keep their ground (`README.md`, "On paper").
  - Every colour role of every view has a pair, as a token or as a ground: a new role fails until
    it has one.
  - Twelve seeded faults change one token in memory, and the test expects exactly the pairs and the
    gaps they break: one that breaks nothing shows that the checks do not refuse too much. Three hold
    the weights: an error at 69.99 for 70, refused as a label alone, one at 59.77 for 60, refused as
    a strong word too, and a destructive fill that leaves its label 69.87 for 70. A fault on a token
    that is missing says its name and fails alone: a panic there stops the program, and hides the
    tests that had not ended, other ones at each run (tried).
  - The words of a role give the lightest weight of its use `text` at 18 px when it is over 400, and
    no other "weight" with a number. On a sheet the words of a state give none: it has the ink of the
    text there. The disabled ink is a `spot`: signed at 500, it says no weight.
  - So a rule of a `text` at 500 taken away together with its rows is still seen, and the one of the
    error at 600 too. Those at 600 of the other three states, and the one of the disabled ink, are
    not (tried).
  - The choices the schema allows in `when` are those of the resolver document, both ways, but for
    `motion`, which no pair depends on: a new theme, context or medium is added to both.
- **`constraints_test.go` holds the nine signed gaps** in every view. Brand takes those of dark,
  and each other medium those of a window, since no state is in a gap. A row and its value changed
  together pass here too.
- **`schema_test.go` checks a file of ours against the schema we wrote for it, the same way for the
  rule of the neutrals, the pairs, the constraints and the resolved views:** the file passes, each
  edge passes, each fault is refused, and the schema describes each member. One test asks for the
  file and then for its edges, which start from it: it stops on the error of the file. Every fault
  changes one member of the real file, and stops the test when it changes nothing.
- `sheet_test.go` reads the style sheet as text: its properties are the 32 roles and the 13 lengths
  and no other, never a `--window-*`, the order of its layers, and `light` before `dark`. No browser
  shows that last one, since a browser always has a preference. It holds each `--color-` name in
  `README.md` to a property of the sheet, and the one that `README.md` says Brand leaves out to the
  block of Brand, and it closes the list of what the sheet does beside the roles: four plain
  properties, `!important` on a `color-scheme` with `only` alone, and two conditions of `@media`,
  print and a narrow window. A ground kept for the screen, or a role that a product cannot set,
  passes in the browser. It holds the roles that print in the ink of the text to the ones
  `README.md` names there, and that ink to the one it names.
- **`TestReadmeLinksToWhatIsThere` holds every inline link of `README.md`,** `[words](path)`, to a
  file, a folder or a heading of its own: the forms that it has today. It refuses a web address, a
  heading of another file, a link with a title and a heading with a hyphen or a colon, as a path or
  a heading that is not there: the first of these teaches it to the test. It does not see a link by
  reference, `[words][name]`, and takes a comment in a block of code for a heading.
- **`browser_test.go` proves the style sheet in the pinned browser** (ADR 0039,
  `.ai-docs/code/scripts.md`), against the same table of signed values:
  - in each preference of the system, and in each again where the browser imposes a dark theme, 123
    combinations: 12 choices on the page, 105 of a page with a section, a theme inside Brand among
    them, and 6 beside the line of a product that sets `color-scheme: light dark` on `:root`. That
    line takes `only` away, so the page of a light system turns dark there: it is what shows that
    the browser does impose dark, and that the test is not asking for nothing;
  - in each one, the 32 roles, the ground and the ink that are drawn, and a native field, dark where
    it must be. The field is left out of a theme inside Brand, which is not supported: it follows
    its own section;
  - in each one, every custom property that is no colour, by name and value, against the signed
    lengths: a property more is refused, as a `--window-seam` that leaked. The window is 1199 px wide
    in two of the four systems and 1200 in the others, the two sides of 75 rem, and paper is read
    after each. A section of Evidence or of Brand inside a page of Product takes its own column;
  - 117 of them again on paper, read while the browser prints: everything has the values of light, a
    page with no attribute on a dark system too, but for Brand, which keeps its own; the four states
    have the ink of the text; and only Brand prints its ground. The page reads them in a listener of
    `matchMedia("print")`, and sends the whole report through the console, since the browser prints
    after any other way out;
  - on paper too, in 24 combinations that differ, 12 of them in the layer that `README.md` names (a
    count alone passed with half of them written twice, tried), a colour that a product gives the
    error on `:root` and on Brand, and an ink: the error prints as it was set, by its light value in
    a chosen dark too and by its dark one in Brand, and the other three states in that ink. So the
    rule of print stands in its layer, on `:root` and on Brand, not on every section, and names the
    ink, not its colour: with the literal of `internal/css` written again beside a fault in the
    template, nothing else saw it;
  - in as many, the way `README.md` gives the PDF of a slide its state colours back, held to its
    words with the four lines of the sheet: every role prints as on the screen, in light and in
    Brand, but for an error that a product sets on `:root`, which stays its own;
  - a ground and an ink of a product, written before the link, win over the sheet outside a layer,
    and in a layer that the line of `README.md` names; in a layer that no line names they lose.
    After the link they would win with no line at all, and prove nothing.
- **It holds the rules that `README.md` gives a product,** read from the file itself, every block of
  CSS in its order, and drawn on real controls in the 12 choices of a section, on screen and on
  paper: each colour is the signed one of its role, a link takes the ink of the words around it, a
  highlight included, and keeps its underline, hovered too, a filled button has its three fills, its
  ink and its edge, a disabled control is dashed with no fill, a filled or a pressed one too, and a
  class of an error of the product wins over `.field`, but not once the field is disabled. A part
  with an ink of its own keeps on the screen the state colours of the theme; on paper it keeps its
  ground, and its states and its edge take that ink. In a second part, the state that it sets stays
  its own in both. The expected parts are a table in the test, so whoever changes a rule of
  `README.md` changes it too.
  - `sheet_test.go` closes the list of the conditions and the layers of those rules: the pinned
    browser prints in colour alone, so a rule for colour printers only passed (tried). It closes the
    list of their selectors with a colon or an attribute too, in any order. In the browser these
    passed: `:focus` in place of `:focus-visible`, which draws the ring after a click too;
    `::selection` with no `:root`; a rule more for `:active`. It is a list of names: a rule with a
    new state enters it, and one with neither in its selector is not seen. The browser draws the
    rule of a context on a section alone, so `section[data-context]`, which leaves `<html>` out, is
    seen by the list only. It holds the four lines of the part to the ones of the sheet, and the
    words "After the link".
  - Chromium draws a disabled `<select>` at an opacity of 0.7: its words had the right computed
    colour and were paler on the screen. A render showed it, and the test now reads `opacity`.
  - No page can press or hover a button: `:active` and `:hover` are read as classes. The states that
    the DevTools protocol forces, in the renders of the report of the change, gave the same buttons.
    Chromium matches `:active` on a disabled button too.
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
    rule says `screen`: without it a bar of Brand prints black on Void Black. The 32 roles are read
    on paper there too, in the same 117 combinations: the states print in the ink of the text also
    for a reader with forced colours. The native field is not: it stays in the palette of the
    system.
- A role that is missing would take the ink of the page, which is the colour of some roles: the page
  gives each one a red that no role has.
- It reads computed values, in OKLCH with six digits, as Chromium writes them. What a browser does
  after that, as it paints, it cannot see: an imposed dark over a chosen dark, a selection, and the
  sheet of paper itself. The digits past the sixth are held by the literal of `internal/css`.
- **What no test holds, all of it words,** and a review reads:
  - of the space, what each token and its groups say it is for, which of two edges a description
    names, the words of its set and of `media` in the schema, and in `README.md` what each property is
    for, that a slide takes the distances of a window and its PDF those of A4, that a page never
    changes the text size of `html`, that a query on a width asks for `screen`, that the margin of
    paper is on `@page` alone, and how far a value of a product reaches, on `:root` and on a context;
  - of the rules that `README.md` gives a product, the ones that only pixels show: the ground of
    `@page`, and a visited link, whose colour a browser hides from a page. A render of the report of
    a change draws them. The `opacity` of the placeholder is for other browsers: Chromium has it at 1
    already, as it already gives a disabled button the grey of the system in forced colours;
  - the advice of `README.md` in "Colours in a web page", and in the lists beside its rules, but for
    each name, value, link and selector in it: that nothing goes inside a Brand section, that a theme
    is never chosen with `color-scheme`, that a ring of focus is never taken away;
  - which of two roles of one colour a rule names, as the ink of a disabled control and of a
    placeholder: the test compares colours;
  - the meaning of a role changed in both themes: a test only asks the same words in light and in
    dark;
  - what the words of a measure say, as those of the node and of the ring swapped on every canvas;
  - what `README.md` says of the measures: where the node and the line stand, and the two sums; that
    the motion is among what `tokens/` holds, in its first lines;
  - of the paragraph on the motion, its words, as what `motion.leave` is for or that a slide never
    moves. **A test holds what they take from the data,** both ways: each name of a motion, the choice
    `reduced`, and which contexts move and which are still. The same for the words of `motion` in the
    resolver document: `reduced`, and the dose it names;
  - of the motion, what each token, its groups and the set `constant` say of it, as when no line is
    drawn or what may fade; and a value moved with its row inside its limits, as 240 to 241 ms, another
    curve, or the clearance, which nothing in the data ties to another value;
  - the name of the resolver document and its own words, as the order they tell, and the sentences of
    the changelog around the names, as the one that says the style sheet and the views have no measure
    and no motion yet, or what `reduced` takes; which choice stands when none is made has its test;
  - the words of the two roles of Brand, of the four of a sheet, of the set, of `context` and of
    the primitives;
  - what `README.md` says of paper beside what the tests read: that a PDF is a print; that a state
    colour of a product prints as it was set, and wants `light-dark()`, both true in the browser
    test; what a part sets, its `color`, its ink and its four states, and for which medium; that the
    lines of a PDF go in the document of the slides alone, and are copied again when one changes.
    And what `CHANGELOG.md` says of `medium`, but for where `narrow` starts: a test reads the only
    two entries that say it, the start of each, and its heading;
  - the presence of a description on a group and on the document itself;
  - a measure written in words, as "half the chroma": a test refuses only digits and `%`;
  - a colour word missing from the list of the test of the names.
- **Words get no test of their own:** a copy of a text turns red at each rewording, right or wrong,
  and says nothing of its meaning (the session `manager-sessioni-claude` decided on 2026-12-25,
  delegated by the user). A test holds the names, the values, the lists, the links and the selectors
  that a sentence takes from the data or the code. Six tests that compare whole sentences of
  `README.md`, of the schema of the views or of the resolver document are from before, and stay,
  since each is the only one to see a sentence of its own turned round:
  `TestReadmeTellsAProgramWhatTheFileCannot`, `TestReadmeOfPaperSaysWhatTheViewsSendTo`,
  `TestReadersOfTheTokensAreToldTheThemeOfASheet`, `TestReadersOfTheViewsAreToldEachChoice`,
  `TestViewsSchemaSaysHowAViewIsFound` and `TestViewsSchemaSaysWhatAColorHolds`.
- **The validator is `github.com/google/jsonschema-go`, in tests only.** It adds no other module to
  the build, where `santhosh-tekuri/jsonschema` brings `golang.org/x/text`; both gave the same
  answers. It is before version 1: an update may change what it does, and the faults show it.
- The rule `armorer` of `depguard`, in `../tools/checks/config/go/golangci.yml`, refuses every
  import outside the standard library and this module in code that is not a test.
