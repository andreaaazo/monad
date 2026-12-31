<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# cmd

The commands of the module. Today one, `cmd/generate/`, which derives the generated files.

## cmd/generate

- `generate DIRECTORY FILE` prints one generated file of that folder. `FILE` is its path inside it. Of
  the folder of the tokens: `generated/neutral.tokens.json` or `generated/chromatic.tokens.json`, the
  steps that one rule derives; `generated/armorer.css`, the style sheet; `generated/armorer.views.json`,
  the roles and the styles of the text resolved in every view; or `generated/roles.md`, the list of the
  roles to read. Of the folder of the results: `generated/texts.md`, the words that a person typed of the
  results of monados, to read. It writes no file: `scripts/generate` writes it, or compares it, so a
  failed run never leaves a half-written one.
- **It only wires,** and it is the one place of the code that knows the names of our files: the two
  rules, the resolver document, the generated files, the four modifiers, for the style sheet its layer,
  the media that are a narrow window and paper, the width of each form, its ground, its ink, and what
  `type.code` and `type.strong` take from the text around them, for the views the address of their
  schema and the names of the faces, for both the key of our `$extensions`, for the list its opening
  and its three columns, and for the words their opening and the name of the register. `internal/dtcg`
  reads and writes tokens, `internal/ramp` derives, `internal/css` writes the style sheet,
  `internal/views` the views, `internal/roles` the list, `internal/register` the words (principle 12).
- **The list is made from what the views hold,** by one function, `resolveWithoutMotion`: its
  colours alone, since it leaves out the styles, which are no colour. Its columns are the light and
  the dark theme in the default context, and Brand, each in the default medium. A new group of
  colours enters it by itself.
- **To derive the steps of one rule it opens neither file of steps,** so a broken or missing one is
  made again, in any state of the other, and its output is never its own input: with each leaving out
  itself alone, a families file broken by a merge stopped the neutrals too (tried). The test gives it
  a file that names one more step: the output stays the same.
- **What the generated files leave out is named here,** in one list for each file, by the start of the
  path (ADR 0120). What a work adds to each is in `.ai-docs/code/tokens.md`, "The lines of each work".
  The rest goes to `internal/css`, which writes a length, a line and a style and refuses by name any
  other type, and to `internal/views`, which refuses all that is neither a colour nor a style. A new
  medium is refused by `internal/css` alone; the views are written with it, and the tests of `tokens/`
  stop it. A new group of colours is written, and is seen; a group that only a slide or a cover has is
  dropped unseen from the style sheet, and `TestEachFileHoldsItsOwnKind` of `tokens/` refuses it. Each
  later work crosses its own word out. Left out are:
  - the primitives, which no product reads;
  - the motion, `motion.*`, until each file has a form for a time (ADR 0120);
  - no width of a window from the style sheet: `css.Sheet` takes `window.wide` as the width of a narrow
    window and `window.seam` as the one from which a claim stands beside its proof (ADR 0159), and writes
    no property for either, since a query reads none. A width more is published until it enters the list,
    and a name left there after its token goes is seen by no test;
  - from the views, the space whole, `edge.*`, `page.*`, `space.*`, `target.*` and `window.*`, and
    the measures of a drawn result, `data.*` and `mark.*`: they have no form for a length yet (ADR
    0120). This is provisional: `tokens` in the views is made to hold them;
  - the measures of a canvas, `layout.*` and `mark.tie`, on a sheet, a slide and a cover: they are of
    a page composed whole, and every web page that prints would get them. On those three alone, so
    that one with a value in a window stops the file and does not vanish. `mark.node` and `mark.ring`
    have one there (ADR 0113), and the style sheet writes them, with `mark.choice`, which is of no canvas;
  - from the style sheet alone, the views of a slide and of a cover, since it does not draw them
    yet. A colour that only they change would go unseen there, so a test of `tokens/` refuses it.
- **It names each face for the views as its file does** (ADR 0135): `nameFaces` writes `Inter Variable`
  for `Inter`, and leaves out the names that end in ` fallback`. A page defines both `Inter` and the
  substitutes itself; a program that loads the file finds neither, and Qt then draws another font and
  says nothing. The style sheet takes the names of the tokens as they are.
  - The ending has its space: a font named `Fogfallback` would stay.
  - A new version of Inter may call itself another name: `.ai-docs/code/fonts.md`, "Changing a font".
- **A narrow window starts under `window.wide`** (ADR 0121), named here for the style sheet. A group
  left out here may differ in a narrow window, and nothing says so.
- **`leaveOutChoice` takes the choice `motion` out with its tokens,** or each colour would be written
  twice (ADR 0120). It keeps the views of the default, takes `motion` out of their `input`, then asks
  that each view, those of less motion too, has among the kept ones a view of the same input and the
  same tokens. If one has not, the command stops and names it: a colour that only less motion changes
  would vanish. With no default nothing is kept, and it says that.
  `TestRunRefusesLessMotionThatChangesMore` plants each of these.
  - It compares the tokens whole, alias, words and `$extensions` too: the style sheet reads the alias
    for paper, two words for one name are a fault, and the ink of a style is in `$extensions`.
  - Each file calls it for itself, as each has its own list: the style sheet will take the reduced
    views back before the JSON does. The word `motion.` and the call leave together. For the style
    sheet either one alone stops the command. For the views the word alone does; with the call alone
    taken out the file is written, with 60 views and `motion` in each, and the tests stop it: they
    compare the views with the document, and the schema of the file is closed (tried).
- **`checkOldNames` asks that an old name stands, as an alias of the new one, in each view where the new one
  does** (ADR 0162), before any view or group is left out: `TestRunRefusesAnOldNameThatIsNoAliasInEachView` has
  one written in one theme alone, and one whose value a medium still changes. In a view with no new name the
  reader refuses the old one already.
- `TestEachNameOfTodayCanBecomeOld` gives an old name to each name of a copy of `tokens/`, but for
  `primitive.*` and the three roles that the sheet reads by itself: without their lines the sheet and the
  list are the ones of today, and in the views each old name holds what the new one holds. A role that can
  no longer change fails there, before the day it must.
- `TestTheReadmeNamesTheRolesThatCannotChangeTheirName` holds the three to "What a version promises" of
  `README.md`, and gives each an old name: the style sheet stops (ADR 0170).
- Dropping all that is no colour was shorter, and refused: a new kind of token would vanish.
- It reads the default context and the default medium, the screen, from the document, never
  from a copy here: evidence and product have the same colours today, so a wrong copy would give
  the same file.
- The views are every choice of the document but `motion`: a slide and a cover too.
- It prints nothing on a failure, and names the step that failed with its cause. `go run`
  turns every failure into exit 1, so the command has no other status.
- `run` takes the arguments and the output, so its tests need no process. One test runs
  `main`, as the test program started again: were its exit status 0 on a failure,
  `scripts/generate` would replace the file with an empty one.
- Of a step that fails the tests read the start of the message, up to the cause, never its end.
- A test compares each generated file with what its sources give, as `task generate:check`
  does: no test runs that script, and a check that never fails says nothing.
- Another holds the list of that script, and its order, against the files in every `generated/`: with the
  style sheet first, a role on a new step would stop `task generate` for good.

## Open points
