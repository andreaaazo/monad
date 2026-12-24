<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tokens

The decisions of the system, as data, with the tests that hold them: the colours in DTCG
2025.10 (ADR 0023), the rule that derives the neutrals (ADR 0024), the pairs of colours with
the contrast each must have (ADRs 0024 and 0034), and the gaps the roles keep between them
(ADR 0024).

## The files

| File | What it holds | Written |
| --- | --- | --- |
| `armorer.resolver.json` | which files make the tokens, and the choices: `theme`, then `context`, then `medium` | by hand |
| `primitive.tokens.json` | the brand colours and the chromatic steps | by hand |
| `theme/light.tokens.json`, `theme/dark.tokens.json` | the roles, each an alias of a primitive | by hand |
| `context/brand.tokens.json` | the two roles that Brand changes, over dark | by hand |
| `medium/sheet.tokens.json` | the four states on a sheet, each an alias of the ink of the text | by hand |
| `rules/neutral.json`, `rules/neutral.schema.json` | the rule of the neutrals, and its schema | by hand |
| `contrast.json`, `contrast.schema.json` | which role sits on which ground, for which use, and its schema | by hand |
| `constraints.json`, `constraints.schema.json` | which roles grow fainter in order, which stay apart, and by how much, and its schema | by hand |
| `generated/neutral.tokens.json` | the neutral steps that the roles name | by `task generate` |
| `generated/armorer.css` | the roles as custom properties, for a web page (`.ai-docs/code/internal/css.md`) | by `task generate` |
| `testdata/browser/` | the page of the browser test, and its script | by hand |
| `testdata/dtcg-2025.10/` | the two official schemas of DTCG, byte for byte | by the authors of the format (`.ai-docs/sources.md`) |

- The values and the roles are signed: changing one is a change of form, for
  `/sistema-progetta`.
- Evidence and Product name no file: they take the theme as it is. So their list is empty in
  the document, and Brand brings the dark file itself, whatever the theme.
- **`medium` is what the view is read on** (ADR 0053): `wide`, a window, which names no file, or
  `sheet`, a page of A4 or a web page that is printed. It comes last in the order: before `context`,
  Brand would bring its own states back over it, and the generator refuses that. `narrow`, `slide`
  and `cover` come with the foundations of the type; the generator refuses each until then.
- Two of the twelve views, a dark sheet in Evidence and in Product, are never printed by a page: on
  paper a chosen dark takes the light scheme (ADR 0040). They are signed and measured as the rest,
  for whoever reads the tokens without the style sheet.
- **The generated neutrals are the second source of the set `primitive`,** not a set of its own: a
  set of its own would add an entry to the order and change no colour, since a token that two files
  of the sets declare is refused either way.
- JSON holds no comment: each file written by hand has its licence in a `.license` file beside it,
  the generated ones and the official schemas in `../REUSE.toml`.
- Biome formats the files written by hand. It skips `generated/`, whose one owner is the command
  (`.ai-docs/code/cmd.md`), and the official schemas: never format or edit them. Their folder has
  the name of the one of the test suite (`.ai-docs/code/internal/dtcg.md`), so one pattern of the
  JSON scripts skips both. The pattern starts from the root of the monorepo: given this folder
  alone, the formatter rewrites the official schemas, and the test of their digests fails.

## The neutral rule

- `rules/neutral.json` says how the neutrals are derived: their two ends, by the paths of two
  primitives; the group that holds them; the peak of chroma; the decimals each step keeps.
- `rules/neutral.schema.json` checks the file alone, and its descriptions document each member. It
  is draft-07, as the official schemas of DTCG: editors support it whole. What depends on the two
  ends is checked by `internal/ramp`.
- The rule names its group, so that the code names none (principle 12), and holds no list of steps:
  a role that names a step is what makes it (`.ai-docs/code/internal/ramp.md`).
- Paths have no braces: braces are an alias of DTCG, and this file is ours.
- The hue has no setting: it always runs straight, so there is nothing to choose.
- **A role that names a new step** makes `task generate:check` and the tests fail until `task
  generate` runs. Then the step takes its row in the table of the tests.

## The pairs

- `contrast.json` holds the 38 signed rules: a role, its grounds, its use and, for a text, its
  smallest size and lightest weight. `internal/contrast` measures them, and says how much contrast
  each use needs (`.ai-docs/code/internal/contrast.md`).
- **18 px is the only size for now.** The schema starts there, so the first smaller size must bring
  its row of the table and its test. The sizes of ADR 0031 come with the foundations of the type.
- `when` names the inputs a rule is for, by the names of the resolver document. Two rules have it:
  in light the ink ring is the edge of the node, in dark and in Brand the ring is the ground and the
  core is what shows (the user decided). Any other pair holds in all twelve views.
- A path is the one the reader gives, `.$root` included, so a renamed role is refused by name.
- `why` says what the pair protects. No test reads its words.

## The constraints

- `constraints.json` holds the signed gaps, which `internal/contrast` measures. On the page the four
  series lose at least Lc 8 from one to the next, and primary, secondary and placeholder text at
  least 10. The primary action at rest, hovered and pressed differs by at least 0.04 of lightness,
  any two of them.
- **Each `least` sits at the smallest signed gap or just under it,** so a small change of a colour
  can break one: the tightest, both in dark, are series 2 to 3, 8.7 for 8, and hover to pressed,
  0.04 for 0.04.
- A gap that fails is a question for the user, never a colour to correct (ADR 0024). A gap the user
  wants smaller changes in the file, with its `why`.

## The descriptions

- A primitive says its intent, never a measure nor its origin: both go to the generated provenance,
  a later increment (ADR 0024). A role keeps its requirements, as Lc 45 or 36 px.
- A primitive does not name the roles that use it: that would be false as soon as one moves (the
  user decided on 2026-12-23).

## The changelog

- `CHANGELOG.md` takes a line for each change to a name, a value or a meaning (ADR 0011). A test
  holds it to the roles both ways: the newest release that names a role, under "Added" or "Removed",
  does not remove it, and a name that is no role any more is under "Removed" there.
- **Only "Added" and "Removed" say whether a name stands.** So a role taken out of "Added" is found
  even when another heading names it. Anywhere else a name must stand: its release adds it, or it
  already stood.
- The tests read each name in backticks that starts with `color.`, in the words of a line too. These
  pass, and stay for the review: a name removed and changed in one release, one removed that no
  release added, and a role that is only in the words of another line of "Added".
- **A rename is written as a removal and an addition:** the old name under "Removed", the new one
  under "Added". A name replaced in place in an old line passes the test, and stays for the review;
  so does a changed value or meaning with no line.
- It takes a line for each change to a CSS rule that `README.md` gives, too: a product keeps a copy,
  and nothing else tells it. It names no primitive: no product reads one. A review holds both.
- Keep a Changelog 1.1.0: on 2026-12-23 the site still serves it as the default, and calls 2.0.0 a
  preview.

## The tests

- `tokens_test.go` holds the one table of the signed values, as literals: each primitive with its
  colour, each role with its primitive in light and in dark, and what Brand changes. It is compared
  whole with the twelve views; on a sheet the four states take the ink of the text (ADR 0048). The
  table is signed too: whoever edits a value and its row together changes the form, and no test can
  tell.
- **Two witnesses for the neutrals:** the check of the generated file holds the steps, and the table
  holds the ends too. The steps are rounded, so a last digit of Paper White can change with no step
  moving.
- What the table cannot tell, since it changes with a new role, has a test of its own:
  - a brand colour serves only the roles its card names. The test compares colours, not aliases, so
    a role that reaches the violet through another role is found too;
  - a name follows the grammar, with its categories, variants and states as closed lists, and holds
    no colour word (ADRs 0009 and 0013). A new state is added to the list with its role;
  - a chromatic name says the rounded hue and the exact lightness;
  - what a description promises of two tokens: the ring of the node is the page in dark and in
    Brand, and the ink in light; the fill at rest, hovered and pressed comes nearer the page in
    order; one series is quieter than the ink; the raised surface is lighter than the page; a
    chromatic step is quieter than Signal Violet, and the structure line has the hue of Flux Blue.
    The order of the four series is in `constraints.json`. The one of the fill stays here: its
    constraint says how far the states are, and swapped they would pass it;
  - a role that a description names exists, so a rename finds the words that keep the old name;
  - a file of a set holds only primitives, one of a theme or a context only roles. The reader does
    not refuse a role beside the primitives that every theme covers: it would never be seen, and a
    tool that reads that file alone would show it;
  - each file types its own colors. An alias with no type takes the one of its target, so the reader
    and the schemas let the type go, and a tool that reads that file alone would not know that its
    roles are colors.
- The defaults are a literal (ADR 0025). `evidence` is held by that literal alone: it resolves as
  `product` does today.
- Every `.tokens.json` in the folder is a source that the document names, and the other way round.
- **`schemas_test.go` holds each file to the official schema that its `$schema` names** (ADR 0023),
  so each file must name one, where the reader lets it be absent. The reader is our own reading of
  the format, and the schemas are the one of its authors.
  - **The validator is held too,** since an update of it may change what it does. Each keyword of
    the schemas that can reach our files was switched off, one at a time, in a copy of it at v0.4.4:
    a test failed for each. Not held: `format`, which it never applies, and `additionalItems`, which
    only an easing curve uses.
  - An unknown flag, a member whose value is `true`, is tried in every object. The schemas take it
    only beside a `$ref`. They leave open three maps too, `sets`, `modifiers` and `contexts`, whose
    names are free: there it is refused for its value.
  - The digest of each schema is a literal of the test. A new edition of the format gets a folder of
    its own, and the user's yes: publishing files of others is a one-way door.
  - The schemas do not replace the reader. They take a member beside a `$ref`, an alias to nothing,
    a default that is no context, and a text in place of a color: they do not carry down the type of
    a group, so a text passes as a font family. The reader refuses each, and says where: a schema
    that refuses names only the file.
- `neutral_test.go` derives the neutrals from the files, without the generated one, and compares
  them with the same table.
- **`contrast_test.go` holds the 93 signed rows,** each with its use, size, weight, least contrast
  and Lc in light, in dark and in Brand, and compares them whole with the twelve views: 1092
  measures, 91 in each, since two rows are of light alone and two of dark and Brand. On a sheet a
  state has the Lc of the ink of the text on the same ground. The Lc are those the user signed; the
  least ones were worked out apart, from ARC's page. A row and its value changed together pass, as
  in the table of the colours.
  - A sheet is measured at the size of a window, 18 px: right for a web page that is printed. The
    smaller text of a sheet of A4 brings its own rows, with the foundations of the type.
  - No pair is measured on white paper, where all but Brand stands once a browser leaves the grounds
    out. Tried by hand: there a state has Lc 104.8, and the ink of a filled button or of highlighted
    words 0, so both keep their ground (`README.md`, "On paper").
  - Every role has a pair, as a token or as a ground: a new role fails until it has one.
  - Eight seeded faults change one token in memory, and the test expects exactly the pairs and the
    gaps they break: one that breaks nothing shows that the checks do not refuse too much.
  - The choices the schema allows in `when` are those of the resolver document, both ways: a new
    theme, context or medium is added to both.
- **`constraints_test.go` holds the eight signed gaps** in the twelve views. Brand takes those of
  dark, and a sheet those of a window, since no state is in a gap. A row and its value changed
  together pass here too.
- **`schema_test.go` checks a file of ours against the schema we wrote for it, the same way for the
  rule of the neutrals, the pairs and the constraints:** the file passes, each edge passes, each
  fault is refused, and the schema describes each member. Every fault changes one member of the real
  file, and stops the test when it changes nothing.
- `sheet_test.go` reads the style sheet as text: its properties are the 31 roles and no other, the
  order of its layers, and `light` before `dark`. No browser shows that last one, since a browser
  always has a preference. It holds each `--color-` name in `README.md` to a property of the sheet,
  and the one that `README.md` says Brand leaves out to the block of Brand, and it closes the list
  of what the sheet does beside the roles: four plain properties, `!important` on a `color-scheme`
  with `only` alone, and one condition of `@media`, print. A ground kept for the screen, or a role
  that a product cannot set, passes in the browser. It holds the roles that print in the ink of the
  text to the ones `README.md` names there, and that ink to the one it names.
- **`browser_test.go` proves the style sheet in the pinned browser** (ADR 0039,
  `.ai-docs/code/scripts.md`), against the same table of signed values:
  - in each preference of the system, and in each again where the browser imposes a dark theme, 123
    combinations: 12 choices on the page, 105 of a page with a section, a theme inside Brand among
    them, and 6 beside the line of a product that sets `color-scheme: light dark` on `:root`. That
    line takes `only` away, so the page of a light system turns dark there: it is what shows that
    the browser does impose dark, and that the test is not asking for nothing;
  - in each one, the 31 roles, the ground and the ink that are drawn, and a native field, dark where
    it must be. The field is left out of a theme inside Brand, which is not supported: it follows
    its own section;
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
    browser prints in colour alone, so a rule for colour printers only passed (tried). It holds the
    four lines of the part to the ones of the sheet, and the words "After the link".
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
  - `:focus` in place of `:focus-visible` passes: it would draw the ring after a click too.
  - A run in forced colours holds the highlight, the bar, the node and the grey of a disabled
    control; on paper it wants the roles again, and the accent of the browser: Chromium keeps the
    track and the box of a native control in the palette of the system there, and an accent of ours
    was black on black, or white on white in Brand. Chromium drops the forced colours as it prints
    (`Document::InForcedColorsMode`), yet the media query still says that they are active. So the
    rule says `screen`: without it a bar of Brand prints black on Void Black. The 31 roles are read
    on paper there too, in the same 117 combinations: the states print in the ink of the text also
    for a reader with forced colours. The native field is not: it stays in the palette of the
    system.
- A role that is missing would take the ink of the page, which is the colour of some roles: the page
  gives each one a red that no role has.
- It reads computed values, in OKLCH with six digits, as Chromium writes them. What a browser does
  after that, as it paints, it cannot see: an imposed dark over a chosen dark, a selection, and the
  sheet of paper itself. The digits past the sixth are held by the literal of `internal/css`.
- **What no test holds, all of it words,** and a review reads:
  - of the rules that `README.md` gives a product, the ones that only pixels show: `:root` before
    `::selection`, the ground of `@page`, and a visited link, whose colour a browser hides from a
    page. A render of the report of a change draws them. The `opacity` of the placeholder is for
    other browsers: Chromium has it at 1 already, as it already gives a disabled button the grey of
    the system in forced colours;
  - which of two roles of one colour a rule names, as the ink of a disabled control and of a
    placeholder: the test compares colours;
  - the meaning of a role changed in both themes: a test only asks the same words in light and in
    dark;
  - the words of the two roles of Brand, of the four of a sheet, of the set, of `context`, of
    `medium` and of the primitives; of `theme`, a test asks only that light comes last;
  - what `README.md` says of paper beside what the tests read: that a colour alone, as an edge or a
    dot, no longer says which state it is; that a PDF is a print; that a state colour of a product
    prints as it was set, and wants `light-dark()`, both true in the browser test; what a part sets,
    its `color`, its ink and its four states, and for which medium; that the lines of a PDF go in
    the document of the slides alone, and are copied again when one changes. And what `CHANGELOG.md`
    says of `medium`;
  - the presence of a description on a group and on the document itself;
  - a measure written in words, as "half the chroma": a test refuses only digits and `%`;
  - a colour word missing from the list of the test of the names.
- **The validator is `github.com/google/jsonschema-go`, in tests only.** It adds no other module to
  the build, where `santhosh-tekuri/jsonschema` brings `golang.org/x/text`; both gave the same
  answers. It is before version 1: an update may change what it does, and the faults show it.
- The rule `armorer` of `depguard`, in `../tools/checks/config/go/golangci.yml`, refuses every
  import outside the standard library and this module in code that is not a test.

## Open points

- No role sets text larger than 36 px on a surface other than the page. `color.text.display`
  is Lc 85.4 on the page in light, and 91.4 on the raised surface, past its Lc 90, so its
  words say "on the page" (the user decided on 2026-12-23). A figure that needs it goes to
  `/sistema-progetta`.
