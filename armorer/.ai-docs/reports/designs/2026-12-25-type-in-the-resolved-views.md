<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the type in the resolved views, 2026-12-25

- Skill: `/progetta`
- Commit: `debb0a9b`, in the worktree `type-resolved-views`. The draft starts from there.
- Designs: increment 5, "The resolved views in JSON", of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`, signed by the user.

## Summary

- The resolved views, `tokens/generated/armorer.views.json`, are the file for a program that reads no CSS, such as one in Qt, a toolkit for desktop programs. They hold the colours alone. With this change each view also holds the styles of the text, each one whole object: its measures, its face, and its ink by the name of a colour of the same view.
- `internal/views` writes them, `cmd/generate` gives each face the name inside its file and leaves out the substitutes, `tokens/armorer.views.schema.json` closes the form, and `README.md` tells a program what a browser does by itself.
- One pull request: 683 lines added by hand and 97 taken out, and 7,014 generated. The draft is `source/1-views.diff`, beside this report; its tests and its lint pass.
- Level: full. It adds published names, a one-way door from 1.0.0.

## Goals

The problem: a program that draws a text has to copy its style by hand. `README.md` says "The style sheet and the JSON file do not hold the styles yet".

| Goal | Met when | Seen in the draft |
| --- | --- | --- |
| G1. Each view holds each signed style, whole, and no other | 396 styles in 30 views equal the signed table | `TestViewsHoldTheSignedColorsAndStylesAlone` |
| G2. Each ink is a colour of its view, or no file is written | a wrong name stops the command | `TestWriteRefusesAStyleThatItCannotSay` |
| G3. No name that only `fonts.css` defines, and each face by the name in its file | 4 cases, with and without a substitute | `TestRunNamesEachFaceAsItsFileDoes` |
| G4. A program that follows `README.md` draws what a browser draws | lines at the same distance, widths within 1 px | tried in Qt 6.10.2, "Tests"; by hand, no test keeps it |
| G5. The order in which the parallel works enter does not matter | the same bytes in each order | tried, "Tests" |

The request as a hypothesis:

| Part | Holds | What the design does |
| --- | --- | --- |
| "With the ink of each style" | yes, by its name | Choice 2 |
| No substitute names in the JSON | yes. Asked for `Inter fallback`, Qt draws the default face of the machine and says nothing, as for `sans-serif` | Choice 4 |
| The same reason stops there | no: it also reaches `Inter`, a name that `fonts.css` gives and that the file does not have. It calls itself `Inter Variable` | Choice 4 |
| "Its reader resolves nothing and converts nothing" (`.ai-docs/code/internal/views.md`) | no longer: an ink is one lookup, a `rem` one product | the doc changes with the increment |

Figma was read first, as `CLAUDE.md` asks: nothing there says how a style reaches a program. Its pages on type stay closed (ADR 0029).

Questions, asked to the manager session, which answers on the user's delegation: "To decide".

## Non-goals

- The measures, the lines and the motion in the views: the rules of the space and of the shape are in review, and each group enters with its own form (ADR 0120).
- A description of each style in the file. It is in the tokens, as for the colours.
- A reader for Qt, or a check that a program found its faces. No product reads the file yet (principle 10).
- The names that a style may take beside its ink, as data. They stay in the words of `label` and `strong` (ADR 0102).

## Choices

Drivers, in order: (1) a program draws the right thing, or stops (principle 11); (2) one source for each fact (principle 9); (3) the least to build and to read (principle 10). ADR 0135 argues choices 1 to 4 in full.

### 1. The shape: one flat object

| Option | 1 · Right, or a stop | 2 · One source | 3 · Least |
| --- | --- | --- | --- |
| Status quo: left out by name | the program copies by hand | no | nothing |
| **Flat: the five members of the format, ours beside** | a closed schema | yes | one level |
| Ours in `$extensions`, as in the tokens | the same | yes | two levels more |
| A map of its own, `styles` | the same | yes | rejected by ADR 0117, whose context stands |

- It wins on the third driver. The strongest case for the runner-up, the nested form: the format may one day take one of our names. Then the format wins, and ours takes another name when the file follows that version: a major version from 1.0.0. Nothing moves before, since the schema names 2025.10, a dated version.
- Proved wrong if the format publishes such a name before 1.0.0.
- **Absence.** The six that a style cannot do without are always there, and the schema refuses a style with one less: a spacing of 0 is written. Each of the other four says what its absence means: the digits as the font draws them, the letters joined as the font joins them, a box as high as the line, each line filled before the next. The four sentences stand in the schema of the tokens too, and a test compares the two schemas.

### 2. The ink: the name of a colour of the same view

| Option | 1 · Right, or a stop | 2 · One source | 3 · Least |
| --- | --- | --- | --- |
| **The name** | the command stops on a name that the view does not hold as a colour | yes | 367 kB |
| The colour, resolved | nothing to look up | a copy in each style | 431 kB |
| Both | the two may differ | no | more |

- It wins on the second. A colour alone also loses the role: in each view 9 to 13 colours have the value of `color.text.primary`, and a label on a filled button has to know which one it replaces.
- Proved wrong if the first program takes the styles and never the colours.

### 3. The lengths: each with its unit

| Option | 1 · Right, or a stop | 2 · One source | 3 · Least |
| --- | --- | --- | --- |
| **As the tokens: `{"unit": "rem", "value": 1.125}`** | a text enlarged by the reader stays so | yes | one product |
| Pixels at 16 beside it, as the HEX stands beside OKLCH | a program that takes them ignores the reader | two values | one member more |
| `letterSpacing` in font sizes, as the style sheet writes it | the same | a second form of one value | a division in the writer |

- It wins on the first. The schema refuses a size or a spacing that is a bare number, and a length with no unit. The line is a number on purpose, and says its unit: font sizes.
- Proved wrong if programs write 16 by hand all the same.

### 4. The family: the face by the name in its file, then its kind

| Option | 1 · Right, or a stop | 2 · One source | 3 · Least |
| --- | --- | --- | --- |
| The names of the tokens, substitutes too | Qt draws another face, in silence | yes | nothing |
| **Without the substitutes, `Inter Variable` for `Inter`** | the name that the file has | one line of `cmd/generate` differs from the token | a function of 14 lines |
| Without the substitutes, `Inter` kept, and `README.md` explains | only for who reads that line | yes | a little less |
| Both names of Inter in the list | a program with one name, as QML, takes the first | no | the same |

- It wins on the first. The strongest case for the runner-up: `Inter` is the one name of the face in the system, and who installs the static Inter of others knows it by that name. But the views are for a program that loads the files of `fonts/`, and all of them would have to make the same change by hand.
- Which names go is the rule that increment 1 of the styles gives in `README.md`: those that end in `fallback`. If the suffix changes, the schema refuses the leak: it takes a face, then `serif`, `sans-serif` or `monospace`, and nothing else.
- The schema says that a program has to notice a missing face by itself.
- Proved wrong if the first program finds its faces by the names of an installer. It is a changed value then, a minor version.

### 5. Where the code does it

| Option | 1 · Right, or a stop | 2 · One source | 3 · Least |
| --- | --- | --- | --- |
| **`internal/views` reads `$extensions` in a closed type; `cmd/generate` names the faces** | an unknown member stops the command, by name | the five names stand in the writer of the sheet too | about 80 lines |
| A package that both writers share | the same | yes | ties two works that are in parallel |
| Copy each member as it is, unread | a new member is published unseen | yes | fewer lines |

- It wins on the first and on the third. The runner-up is right as soon as both writers are in the default branch and a third reader appears: then the reading moves to one package.
- `ErrColor` becomes `ErrForm`, the name that `internal/css` uses.

### 6. The schema: the name decides the form

- `patternProperties`: a name that starts with `color.` has the form of a colour, one with `type.` that of a style, and nothing else enters. The runner-up is one list of two forms for any name: shorter, but it takes a style named `color.text.body`.
- The words and the values of `figures`, `ligatures`, `trim` and `wrap` are copied from `tokens/extensions.schema.json`, and a test compares them. A reference between the two files asks every program to have both.

### 7. What a program is told

`README.md` gets a section, "Text outside a web page", with a row for each member. Four rows say what a browser does by itself and a toolkit does not. Each was measured in Qt 6.10.2:

| Member | Left to Qt | By the row of `README.md` |
| --- | --- | --- |
| `lineHeight`, 28 px | 34.2 px: a proportional height counts from the line of the font | 28.0 |
| `fontWeight` 600 of a loaded file | drawn as 400, while Qt says 600 (`qt-leaves-unset.png`, rows 1 to 3) | 600, on the axis `wght` |
| `ligatures: none` | `liga` alone leaves the arrows joined (rows 6 to 8) | `calt` off too |
| `fontSize`, the optical size | body 180.6 px wide | 177.4, as the browser |

An axis is a scale inside a variable font file; the optical size is the axis `opsz`, which draws a letter for the size at which it is read. The runner-up is to say nothing, since the file is for any toolkit. It loses on the first driver: each of the four is silent.

## Conflicts

- **One name for a face, against the right face.** The right face wins: Choice 4.
- **A complete file, against a small one.** Complete wins, as ADR 0117 decided: 197 kB become 367, and 3.7 become 8.1 once compressed. The styles are the same in both themes and are written twice.
- **The text a reader enlarged, against a number ready to use.** The reader wins (principle 21).

## Pre-mortem

1. **The first screen in Qt has lines a fifth too tall, or strong words as light as the rest.** Both are silent. The rows of `README.md` came from this; a program that skips them is not stopped, and no test can be. If it happens, the first reader ships with Armorer.
2. **A sixth member of ours enters the tokens after 1.0.0 as a minor version.** The writer refuses it by name, and its form in the schema is a major version. ADR 0135 says so.
3. **Inter changes the name inside its file.** Its SHA-256 is pinned, so the update is seen, but no test reads the name: Go has no reader of WOFF2 in its standard library. `.ai-docs/code/fonts.md` gets the line that asks for it, with the command.

## Doors and blast radius

| Choice | Door | If it is wrong |
| --- | --- | --- |
| The flat shape and its ten names; the ink by name; the two units; a family of two names; absence as it is written | **one-way from 1.0.0** (ADRs 0011 and 0135) | a program reads a style wrong, or its copy of the schema refuses the file |
| The value `Inter Variable` | two-way: a changed value is a minor version (ADR 0099) | a program draws another face for Inter |
| `internal/views`, `cmd/generate` | two-way | the command stops, and no file changes |

- Migration and backup: none is needed. No version is released and no product reads the file. Until 1.0.0 a change is a line of `CHANGELOG.md`.
- The test before the release: a real program that reads the styles, or the user's yes without one.
- What stops if it is wrong: `task generate` and `generate:check`, in CI, before a merge. No deployment is reached.

## Surface

None: one generated file grows. Nothing listens, runs, gets a permission or keeps data.

## Data and code

None: Armorer has no deployment. The names of the faces are in `cmd/generate`, with the other names that only Armorer has, so that `internal/views` names none (principle 12).

## Tests

All are unit tests, on the machine and in CI. There is no long test.

| Test | Holds |
| --- | --- |
| `TestWriteGivesTheWholeFile`, `TestWriteDoesNotDependOnTheOrderOfTheTokens` | the bytes of a full style and of the least one |
| `TestWriteRefusesAStyleThatItCannotSay` | 9 forms of `$extensions`, and a style with no font |
| `TestRunNamesEachFaceAsItsFileDoes`, two cases of `TestRunRefusesFaultsAndWritesNothing` | the names of the faces; no file when a style is refused |
| `TestViewsHoldTheSignedColorsAndStylesAlone` | each value in each view |
| `TestViewsSchemaTakesTheEdgesOfAStyle`, `TestViewsSchemaRefusesEachFaultOfAStyle` | 7 edges and 43 refusals, each one part away from what is accepted |
| `TestViewsSchemaAsksOfAStyleWhatTheTokensDo` | the two schemas agree |
| `TestReadmeTellsAProgramEachMemberOfAStyle` | the rows of `README.md` are the members of the schema |

**Faults.** 33 were seeded in a scratch copy, one at a time: 13 in the writer, 6 in the command, 9 in the schema, 3 in the tokens, 2 in `README.md`. All 33 were caught by a test of this table, by `TestViewsSchemaDescribesEveryMember`, by `TestGeneratedFilesAreInLine` or by the command. In that copy the browser test failed on every run, because the copy did not trust the configuration of `mise`; it is not counted.

**Held by no test:** that the file of Inter still calls itself `Inter Variable`; the advice of `README.md` in Qt; the words of the schema, but for the four that two schemas share.

**A second validator.** `jsonschema` 4.19.2, for Python, takes the file and refuses four faults: a bare spacing, a third name, a size of 0, a style named as a colour.

**A reader, tried.** `source/reader.qml` reads the draft with Qt 6.10.2 by the rows of `README.md`; `source/reader.html` shows the same text in the pinned browser, 159.0.8154.112, by the classes of the parallel work. Product, light, wide window, "Hamburg 0123 != 1111":

| Style | Qt, wide | Browser, wide | Lines apart, both |
| --- | --- | --- | --- |
| `body`, `proof` | 177.4 | 177.4 | 28 |
| `label` | 179.3 | 179.3 | 28 |
| `strong` | 181.4 | 181.4 | 28 |
| `data` | 201.3 | 202.1 | 28 |
| `code` | 215.9 | 215.0 | 28 |
| `heading` | 210.4 | 210.8 | 28 |
| `voice` | 233.5 | 233.6 | 36 |
| `title`, `claim.2` | 497.2 | 497.4 | 64, 58 |
| `claim.3` | 820.6 | 820.8 | 98 |
| `claim.4`, `name` | 1155.6 | 1155.8 | 138, 140 |

- `qt-reads-the-draft.png` shows it. Where the line is tighter than the one the font asks for, the box of a text in Qt is taller than its lines: 128 px for two lines of `claim.2`, not 116. The lines are 58 apart all the same.
- At one pixel for each point, the browser rounds each letter: `body` is 174.0. The widths above are at a scale of 8.

The commands, from `armorer/` of a copy that has the draft and the parallel work:

```sh
S=.ai-docs/reports/designs/2026-12-25-type-in-the-resolved-views/source
export QML_XHR_ALLOW_FILE_READ=1 QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software
timeout 60 qml6 $S/reader.qml -- "file://$PWD" "$PWD/reader.png"
timeout 60 qml6 $S/unset.qml -- "file://$PWD" "$PWD/unset.png"
timeout 60 mise exec -- chrome-headless-shell --no-sandbox --allow-file-access-from-files \
  --force-device-scale-factor=8 --window-size=1400,1400 --virtual-time-budget=4000 \
  --dump-dom "file://$PWD/$S/reader.html"
```

**With the parallel work**, in branch `worktree-type-style-sheet`, laid over the draft:

| Together with | Merge | Tests | The views |
| --- | --- | --- | --- |
| increment 1, the faces, as committed in `04af09ac` | no conflict | pass | the same bytes as without it |
| the draft of increment 2, the classes | two sentences, one of `README.md` and one of `CHANGELOG.md` | pass | the same bytes |
| the draft of increment 3, the claims, on top | none | pass | the same bytes |

A merge gives the same tree in both orders. With increment 2, the constant `typePrefix` of `cmd/generate` is left with no use: who comes second takes it out.

**Time.** The tests of `tokens/` take 75.5 s of processor time with the draft and 75.4 without.

## Plan

One increment, one pull request, green and reverted alone. The schema first, then the writer, the command and the data (principle 3). Its title: `feat(armorer): give a program the styles of the text`.

| File | What it gets |
| --- | --- |
| `tokens/armorer.views.schema.json` | `length` and `style`, the two patterns of names, and its first sentence |
| `tokens/extensions.schema.json` | what the absence of four members means |
| `internal/views/views.go`, `views_test.go` | the form of a style, `Extension`, `ErrForm` |
| `cmd/generate/main.go`, `main_test.go` | `type.` leaves the list of the views; the names of the faces |
| `tokens/views_test.go` | the tests above; the case on "almost the name of type" goes, since that name is no longer left out |
| `tokens/generated/armorer.views.json` | `task generate` |
| `README.md` | the introduction, the item on the styles, the line "The file holds the colours alone", and the section "Text outside a web page" |
| `CHANGELOG.md` | the item of the styles, and one of the views |

If increment 1 is there already, its item of `README.md` on "a program that finds a font by the name it is installed with" gets one sentence more: the JSON file does both by itself. If it is not, increment 1 adds it.

Docs of `.ai-docs/`, in the same change: `overview.md` (what the generated files hold, two rows), `code/internal/views.md` (the form of a style, `ErrForm`, the open point on colours alone, "resolves nothing"), `code/cmd.md` (the list, the names of the faces), `code/tokens.md`, `code/tokens/tests.md`, `code/tokens/unheld.md`, `code/fonts.md` (read the name again when Inter changes: `fc-scan --format '%{family}\n' fonts/inter/InterVariable.woff2`), `topics/design/type.md`, `topics/design.md` (the styles leave the list of what must enter before 1.0.0). ADR 0135 is written.

## Rollout

- It reaches its users with the merge: no package is published, and a program takes the file from the repository.
- Old and new: a program that reads the colours by name finds them where they were, with the same bytes. One that walks all of `tokens` and takes each for a colour breaks; none is known.
- Checks after the merge, from `armorer/`: `task generate:check` ends with no difference shown, and `jq '.views[0].tokens["type.body"]' tokens/generated/armorer.views.json` prints a style with its `ink`.
- Back: revert the pull request. The signal is a program that cannot read the file.

## To decide

All three are one-way from 1.0.0. They were put to the manager session on 2026-12-25, which decided on the user's delegation. **The user confirms them before 1.0.0**, with the name of the face.

| Question | Recommended | Answer |
| --- | --- | --- |
| The shape of a style: flat, or ours in `$extensions`? | flat | flat, with what happens when the format takes one of our names, and with the absence of each member said in the schema |
| The ink: the name of a colour, or the colour? | the name | the name |
| The lengths: as the tokens, or pixels too? | as the tokens | as the tokens, and the schema refuses a number with no unit where one is needed |

The manager session also asked that the schema tell a program to notice a missing face. The draft does all four.

## Independent design

One `Plan` subagent designed the same change with no sight of this one. It chose the same shape, ink, lengths, schema and place in the code. What differs:

| Its choice | Here |
| --- | --- |
| The views write `Inter Variable` | taken: this design kept `Inter` and a line of `README.md`. Its reason is the one that leaves out the substitutes |
| The schema takes exactly a face and a kind | taken: this design took any list, which let a renamed substitute through |
| The list of names is copied before it changes, since views share it | taken |
| The optical size and `calt` in `README.md` | taken, measured again. The weight on its axis is of this design: the subagent did not see it |
| `File` gets the suffix and the names as fields | not taken: `cmd/generate` already decides what each file leaves out, and the writer stays with one field more |
| The section "Colours outside a web page" becomes "Outside a web page" | not taken: a section of its own leaves the first one, and its test, as they are |

## Independent critique

- Level: full. No critic ran here: the two critics of `/revisiona` read this design. ADR 0135 is `PENDING` until then.

## Sources

Read or run on 2026-12-25:

- This repository at `debb0a9b`; the branch `worktree-type-style-sheet` at `ccba80df` and `04af09ac`; ADRs 0011, 0099, 0101, 0102, 0117, 0120, 0123.
- Design Tokens format 2025.10, by its schemas and its official tests in `tokens/testdata/` and `internal/dtcg/testdata/`.
- Go 1.27.5, `encoding/json/v2`: `RejectUnknownMembers`, `omitzero`. `github.com/google/jsonschema-go` v0.4.4: `patternProperties`, in `jsonschema/schema.go` and `validate.go`.
- Qt 6.10.2 of the machine, `6.10.2+dfsg-7`: `plugins.qmltypes` of QtQuick, `qfont.h`, and the trials. `fc-scan` 2.17.1, for the names inside the files of `fonts/`. golangci-lint 2.16.0.

Not verified:

- Qt on another system, or with a screen: every trial ran off screen, on Linux. Qt after 6.10.2 may set the weight by itself.
- Any toolkit but Qt, and any typed reader.
- The words of CSS Fonts 4 on the optical size: the browser was measured instead (Inter at 36 px: 542 px wide by itself, 582 with the optical size off).
- The checks of the whole repository on the draft, which `/implementa` runs. On the three packages of the draft, the tests and the lint pass.
