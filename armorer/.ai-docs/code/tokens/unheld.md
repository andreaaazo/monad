<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What no test of tokens holds

A part of `.ai-docs/code/tokens.md`. All of it is words, but for a few values named here, and a
review reads it. How the rest is held: `.ai-docs/code/tokens/tests.md`.

## Why

**Words get no test of their own:** a copy of a text turns red at each rewording, right or wrong,
and says nothing of its meaning (the session `manager-sessioni-claude` decided on 2026-12-25,
delegated by the user). A test holds the names, the values, the lists, the links and the selectors
that a sentence takes from the data or the code. Six tests that compare whole sentences of
`README.md`, of the pages of `docs/`, of the schema of the views or of the resolver document are from
before, and stay, since each is the only one to see a sentence of its own turned round:
`TestThePageOfAProgramTellsWhatTheFileCannot`, `TestTheWebPageSaysOfPaperWhatTheViewsSendTo`,
`TestReadersOfTheTokensAreToldTheThemeOfASheet`, `TestReadersOfTheViewsAreToldEachChoice`,
`TestViewsSchemaSaysHowAViewIsFound` and `TestViewsSchemaSaysWhatAColorHolds`.

## The list

- **"Choose the view" of `README.md`,** the sentences beside its table, as that a slide in a web page is
  still a slide and takes its own distances, but for the one on Brand. Until 2026-12-25 they stood in
  the section on the views, which a test read whole: a sentence more failed there, and passes now. The
  rows of the table are held both ways.
- **"What a version promises" of `README.md`:** which version a name asks for and how long an old one
  works; that a layer has no second name; when a member of a style has none; what an old name gives in the
  files of the tokens; that a claim asks for a `container-type`, which `docs/web.md` gives; the words
  beside a name, as "and their values"; and the items with no name between backticks: the tokens, the
  properties, the classes, the shapes, the families, the sets of the resolver, how the files are cut, the
  list of the roles, the font files. The names are held by `docs/promise_test.go`
  (`.ai-docs/code/docs.md`) and by `cmd/generate/` (ADR 0170).
- **The colours:**
  - why a name ends in `$root` in the files of `tokens/`, in `docs/colour.md` and `docs/program.md`. Which
    names do, a test holds;
  - the meaning of a role changed in both themes: a test only asks the same words in light and in
    dark;
  - which of two roles of one colour a rule names, as the ink of a disabled control and of a
    placeholder, or `color.border.layer.front` and the edge of a control under the pointer: the test
    compares colours;
  - which role `docs/web.md` advises for the edge of a range and of a checkbox, and for the scale of a
    progress bar; and in `docs/colour.md`, which line may fall short, and on which side;
  - a colour word missing from the list of the test of the names;
  - the word of a family: `.ai-docs/code/tokens/rules.md`, "The tests of the families";
  - what `alpha` means, in the schema of the views and in `CHANGELOG.md`, and that a program which reads
    `hex` alone hides what is behind; and there, that the list of the roles gives an `alpha`. The first
    lines of that list are a literal of the test of `cmd/generate`;
  - what an old name is and how long it stays, in the schema of the views and in `CHANGELOG.md`;
  - the words of the three roles of Brand but the veil, which has the ones of light, of the four of a
    sheet, of the sets and of the primitives.
- **The measures:** what their words say, as those of the node and of the ring swapped on every canvas;
  and what `README.md` says of them: where the node and the line stand, and the two sums.
- **The space:** what each token and its groups say it is for, which of two edges a description names, as
  in `page.margin`, `page.names`, `page.claims` and `window.seam`, `mark.choice`, `edge.focus-gap` and an
  `edge.current` over 4 px, changed with their row, since no rule ties them to anything, the words of its
  set and of `media` in the schema, and in `docs/web.md` what each property is for, as the names and the
  claims swapped in its table, that a page never changes the text size of `html`, that a query on a width
  asks for `screen` and that a sheet of A4 is why, that the margin of paper is on `@page` alone, that a
  value of a product goes on `:root` too and reaches the sections inside, that one in a query takes a step
  at 75 rem, measured once (2026-12-30), and what happens at that width.
- **`docs/space.md`,** all its words but for the names, the counts and the heights that a test reads
  (`.ai-docs/code/docs/space.md`): twice the widest gap and three levels, that space comes before a
  line and in which two cases one is added, what has a frame, which three things are round, that no shadow
  stands outside the artwork, the order of the states, that nothing moves, one filled button, what an error
  has, that dashes say nothing else, where a menu hangs, the 36 rem and the place of a dialog, which no
  token has, what each key does, what each of the three forms of a page puts where, the four lines of
  alignment, what a title counts and where its proof goes, and what a table to compare and one to act do. Nor
  whether `page.claims` is a most or a least, where the ring of the focus stands, which part holds in a
  window alone, nor a sentence added that says the contrary of a true one.
- **A drawn result:** the words of its measures, and in `docs/web.md` what each property is of, what is
  drawn as a border, that a narrow window keeps the values of a wide one
  and no context changes one. And `data.scale.thickness`, and the node and the ring of a window,
  changed with their row.
- **The motion:**
  - of `docs/motion.md`, all its words but for the names, the numbers and the lists that a test reads
    (`.ai-docs/code/docs/motion.md`): that a cover, a slide and a sheet never move, when the lines
    come and when none does, that no word moves, that what leaves is gone at once, that the page settles
    before the lines are measured, that the edge of a dialog neither travels nor fades, that the lines
    are borders, that the setting wins over the context, what the words say and how they reach a screen
    reader, what a line does where it starts at its rest, and which value of the portal asks for less.
    Nor a sentence added that says the contrary of a true one. Nor that the table goes once the style
    sheet and the JSON file hold the motion;
  - of the words of `motion` in the resolver document, all but `reduced` and the dose it names, which a
    test holds;
  - what each token, its groups and the set `constant` say of it, as when no line is drawn or what may
    fade; and a value moved with its row inside its limits, as 240 to 241 ms, another curve, or the
    clearance, which nothing in the data ties to another value.
- **The styles of the text:**
  - of the paragraph of `README.md`, which window the first file is for, a link whose words are right and
    whose target is another file that exists, that the last file that holds a style gives the whole of
    it, and which generated file holds them. **A test holds** that each name, choice and file there
    exists, and which contexts have a larger title in which window;
  - of `docs/type.md`, all its words but for the names and the numbers that a test reads
    (`.ai-docs/code/docs/type.md`). Of its tables a test reads the names, and one word of each
    place of a name: the rest of the place, and on which word an ink goes, may be turned round. Nor is
    it held that a style is chosen by what a text is, that a proof of one line has no claim, in which
    medium two values are two claims or one, that two take the style of the shorter proof, where a claim
    is drawn smaller and where it keeps its size, which lines of a slide are counted, which edge a text
    and a figure stand on, that only a link is underlined, which marks are curly and which straight, and
    what the structure says;
  - of the limits told there, which text, which fill, which theme and which advice each number goes
    with. A test holds each number;
  - of `CHANGELOG.md`, beside the names of the styles and of the members: `medium`, `$extensions`, another
    file that exists in the place of the schema, the cover that alone has `type.claim.unclear`, and how
    many faces and weights the primitives have. In the line on the inks, which role says what;
  - what the words of a style say it is for, those of our schema on each member, as `tabular` and
    `proportional` swapped, and the 40 px of `type.claim.unclear`, which the composition gives;
  - a value moved with its row inside its limits, as the 112 px of that claim to 113, or the line of a
    label, which stands on one line.
- **What stands around the classes in `testdata/browser/page.html`** has, in each part, a value that no
  style gives: with `pretty` there, a class silent on its break passed until 2026-12-30.
- **A style outside a web page** (`.ai-docs/code/docs/program.md`):
  - of the table of `docs/program.md` and of the schema of the views, the words around each name: "half
    above the letters and half below", what the absence of a member means; that JetBrains Mono joins its
    signs with `calt`, the 400 that a toolkit may draw, on which canvas a px is counted, and what is 0
    or below it, what `balance` and `pretty` do (the two said one for the other passed, 2026-12-30). The
    members that two schemas share are held to be equal, so one wrong word in both passes, but for `liga`
    and `calt` off, and a value with no words at all;
  - what Qt 6.10.2 did in the trials of 2026-12-25, which no test can do again: the weight that it
    reports and does not draw, the 12 or 15 px of the font of a system, and where QML and
    `QTextDocument` put the letters. The numbers beside them are worked out again;
  - of the list under it, which toolkit each name belongs to, the version of Qt, the systems not tried;
  - the head of the table; of the first lines of `README.md` and of "The styles of the text are data
    there too", which generated file holds what; any link there taken out whole, but for the names of a
    row; in `CHANGELOG.md`, what a family is, that a `rem` is enlarged, that "a wide claim gets smaller", what
    a title and a table lose, the two ends between which the margin grows, a path outside `tokens/`, a class,
    a member of a result, which name of two that exist takes the place of which,
    the name of what is removed, and the one of the property in "One more shows a product";
  - that `Inter Variable` is the name inside the files of Inter: the standard library of Go reads no
    WOFF2 (`.ai-docs/code/fonts.md`).
- **The faces of a page:** in `fonts/fonts.css`, a value written wrong there and in the literal of its
  test alike: the `size-adjust`, the three heights and the `local()` of a substitute, one of the two
  rules of `Inter fallback` left out, the weight where the second takes over, `swap`, a weight that no
  style takes, and a line more, as a `unicode-range` that leaves letters out. In `README.md`
  and `docs/web.md`, `Inter Variable`, the name inside the files of Inter, and that a page never asks for
  it, that the folder is taken whole, that the names of the files may change, where the four are and how
  the list writes them, what another origin and a policy refuse, that a file which did not arrive is a
  `NetworkError`, that the sheet is never pasted, nor linked beside a face of one's own or of a build,
  as `next/font` and fontaine write one, and that code can lose its columns there, that only the
  console tells of a lost face, `type="module"`, when to run the code and that the command line of a
  browser does not wait for it, that the sheet holds the upright faces alone, at which sizes a
  substitute is as wide as its face, that who writes their own `@font-face` uses the same names, that a
  program leaves out the names that a test reads there, and what a browser draws of an italic or of a
  bolder Barlow. In `CHANGELOG.md`, that the substitute comes after the face, which the signed table of
  the primitives holds in the data.
- **What `docs/web.md` tells a product:**
  - of the veil: that the one of the browser is black, that ours stays in forced colours, that it takes the
    theme and the context of its dialog, where the dialog goes, and that a page printed under one is
    blank. In forced colours no test reads it: the browser gives it the ground of the system;
  - of its rules, the ones that only pixels show: the ground of `@page`, and a visited link, whose colour
    a browser hides from a page. A render of the report of a change draws them. The `opacity` of the
    placeholder is for other browsers: Chromium has it at 1 already, as it already gives a disabled
    button the grey of the system in forced colours;
  - the advice in "Colours", and in the lists beside its rules, but for each name, value,
    link and selector in it: that nothing goes inside a Brand section, that a theme is never chosen with
    `color-scheme`, that the choice of a reader is kept from one visit to the next, and that the page
    gives no leave to have a colour of one's own;
  - of "Text", beside the names of the classes, the two links and the 36 px: that a class goes on no
    `<html>`, that one element has one class, that a text is drawn in another font without the sheet of
    the faces, where the class goes in `<pre><code>`, which elements need one, that a class goes around
    a link, that neither attribute goes on a title and why, from which version a browser has `@scope`
    and `text-box`, which fill each line of a paragraph and which word is short, that `.type-data` goes on cells, what a `::before` and
    the HTML of a program do, that no text has a height, that a table folds where its columns no longer
    fit and what may be cut in a narrow window, and the names of the HTML elements. **A test holds** the 320 px and the 200%, at which the
    page to copy is drawn, and the 23 rem where its table folds; what `.type-code` and `.type-strong`
    take, to the sheet both ways, and in which contexts and window a title is larger; the browser, that
    a label follows its highlight, and the page to copy, drawn as it is written. Its texts and its
    numbers are held since 2026-12-30 (`.ai-docs/code/tokens/tests.md`, `texts_test.go`;
    `.ai-docs/code/docs/web.md`). Of that page nothing holds the space of its title and of
    its table, the `screen` of its rule for 23 rem, which only a very small sheet would show, and its words,
    by "Why" above: one taken out or changed, as "from the login" for "from the power
    on", passes, and so do a number written in letters, words typed in capitals, which look as UEFI
    does, whether an element says what its class draws, and two lines that cover each other by
    less than a pixel. Nor is a text seen there that is cut by the height of its box, struck through,
    with a shadow or an outline, or in an allowed ink that its ground hides; nor a rule for
    `prefers-color-scheme`, since the test sets `data-theme`, for the widths between 320 and 895 px,
    or for Brand under 75 rem and Product and Brand on paper;
  - of "A claim beside its proof": from which version a browser has `text-fit`, what one with no
    `text-box` draws, that the lines are counted again after a translation, that the proof is one
    element with a `<div>` for each paragraph, what else a page adds to the rule of the line where the
    reading starts, that none of it goes inside a proof, that a phone scrolls a table of six columns, what to
    do in a part with less than 53 rem, drawn once at 40 (2026-12-30), and that a value wider than the
    widest may break over the text around it, which was seen once, in the pinned browser without
    `text-fit` (2026-12-30), as was a `<strong>` that covers its proof. The limit of 7.4 leaves room for
    the substitute of Barlow, 7.29 em wide with the spacing of a reader (ADR 0134): the test draws
    Barlow alone. **A test holds** the table of what each column holds, each number in rem, the 71 and
    43 px, the widest value with its letters and its space, that each rule it names stands in the page,
    the column and the two boxes by name, what a claim does with no box, and what a pair in a box as wide as
    it, the names beside claims and a table too wide for the line are given. The names of a property alone, as
    `align-items` and `text-wrap`, and of the HTML elements are not held;
  - of paper, beside what the tests read: that a PDF is a print; that a state colour of a product prints
    as it was set, and wants `light-dark()`, both true in the browser test; what a part sets, its
    `color`, its ink and its four states, and for which medium; that the lines of a PDF go in the
    document of the slides alone, and are copied again when one changes;
- **The first lines of `README.md`:** which groups `tokens/` holds and which of them each generated file
  has.
- **The pages of `docs/`:** `.ai-docs/code/docs.md`, and its part on each page.
- **The other texts:**
  - **two descriptions that cancel each other,** each true alone: `type.nameplate`, when it was
    `type.name`, gave `type.strong` to every name in a list, where `type.strong` marks the one that is
    chosen, and a pressed row had two grounds. Whoever writes what a token is for lists every `$description`, and every `why` of the
    pairs, that has the same noun, as "name" or "row", and reads them one under the other;
  - in `CHANGELOG.md`, which old name became which new one; there, in `README.md` and in `docs/web.md`,
    which existing token or property a sentence speaks of;
  - what `CHANGELOG.md` says of `medium`, but for where `narrow` starts, which a test holds to
    `window.wide`; and its sentences around the names, as the one that says the style sheet and the
    views have no motion yet, or what `reduced` takes. Which choice stands
    when none is made has its test;
  - the name of the resolver document and its own words, as the order they tell;
  - the presence of a description on a group and on the document itself;
  - a measure written in words, as "half the chroma": a test refuses only digits and `%`.
