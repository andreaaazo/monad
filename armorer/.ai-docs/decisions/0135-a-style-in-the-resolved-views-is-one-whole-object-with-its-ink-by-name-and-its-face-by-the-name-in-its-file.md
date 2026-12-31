<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0135. A style in the resolved views is one whole object, with its ink by name and its face by the name in its file

- Status: Accepted. The user confirmed it, 2026-12-31, but for its exception to ADR 0011 (ADR 0170), accepted the same day, by the manager session on the user's delegation (ADR 0172)
- Date: 2026-12-25
- Area: `tokens`
- Decided by: the manager session on the user's delegation, for the shape, the ink, the lengths, the size of a `rem` and the name of the face. The user confirms all of it before 1.0.0

## Context

- ADR 0117 keeps `tokens`, in each view, for "every type to come", and says that each type enters with its form. ADR 0120 leaves the styles out by name until then. The views are for a program that reads no CSS, such as one in Qt.
- DTCG 2025.10 writes a style with five members. Armorer adds five (ADR 0123), and the ink is the name of a colour (ADR 0102).
- A page takes its faces from `fonts.css`, which alone defines the substitutes, such as `Inter fallback`, and which calls `Inter` a file that calls itself `Inter Variable`.
- The analysis: `.ai-docs/reports/designs/2026-12-25-type-in-the-resolved-views.md`.

## Drivers

1. A program draws the right thing, or stops (principle 11).
2. One source for each fact (principle 9).
3. Essential only (principle 10).

## Options

| Option | Right, or a stop | One source | Essential only |
| --- | --- | --- | --- |
| Status quo: the styles left out by name | a program copies them by hand | no | nothing |
| **One flat object: the five of the format, ours beside** | a closed schema refuses a member it does not know | yes | one level |
| Ours nested in `$extensions`, as in the tokens | the same | yes | two levels more to reach the ink, in a file that is no token file |
| The ink resolved in each style | nothing to look up | a copy of each colour: 431 kB for 367 | the role is lost: 9 to 13 roles share the value of `color.text.primary` |
| Lengths in pixels at 16 too | a program that takes them ignores the text a reader enlarged | two values for one | one member more |
| The face as the tokens name it, `Inter` | no: Qt finds no such name in the file and draws another face, in silence | yes | nothing |

## Decision

- Chosen: `type.<role>` stands in `tokens`, beside the colours, as one flat object: `fontFamily`, `fontSize`, `fontWeight`, `letterSpacing` and `lineHeight` as DTCG 2025.10 writes them, with `ink`, and with `figures`, `ligatures`, `trim` and `wrap` where the style asks for them.
- The ink is the name of a colour of the same view. The generator stops when that view holds no such colour.
- A length keeps its unit, `rem` in a window and `px` on a canvas and on a sheet. A bare number is refused, but for the line, which counts in font sizes.
- **A `rem` is 16 px, enlarged as the system of the reader enlarges a text of that size.** Where the system has one number for every text, times that number, and 1 where it has none. Where it enlarges each size in its own way, the program gives it the size at 1 and draws what comes back. Where the toolkit has already enlarged the whole window, the scale is not counted again. It is never the size of the font of the system: Qt gives 12 or 15 px there, and the 18 px of ADR 0031 would be drawn as 13.5. The 75 rem at which a window is wide are enlarged as a text of 16 px.
- **A `px` is the one of CSS**, the `dp` of Android and the `pt` of iOS, as DTCG 2025.10 says, and never one of the display.
- The space between letters keeps its share of the size, and is never enlarged by itself.
- The first six are always there, a spacing of 0 too. The absence of one of the other four has a meaning, which the schema says member by member.
- A family is two names: the face, as its file calls itself (the name 16 of OpenType, or the name 1 where there is no 16), then its kind. `cmd/generate` leaves out the names that end in ` fallback` and writes `Inter Variable` for `Inter`.
- What a program must do that a toolkit leaves out stands in the schema, member by member, since a reader may have nothing else. `docs/program.md` says it again with what Qt does.
- **When the format takes one of our names.** The names of the format are its own. If a later version of DTCG gives `ink`, `figures`, `ligatures`, `trim` or `wrap` another meaning, ours takes another name when the file follows that version, which is a major version from 1.0.0. Until then nothing moves: the schema names 2025.10, a dated version. If the format gives the same meaning another form, the file takes the form of the format, a major version too.
- Why it wins: on the first driver, and on the third against the nested form. It loses one point of the second: the name of the face differs from the token, and only `cmd/generate` says so.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Nested | driver 3 | the file already mirrors the value of a colour, not its token | DTCG took one of our names before 1.0.0, or the user refuses the exception below |
| The ink resolved | drivers 2 and 3 | measured | the first reader took the styles and never the colours |
| Pixels too | driver 1 | the text of the system is not always 16 px | no reader could ask the size of the text of its system |
| A `rem` as 16 px times one scale, the first form of this decision | driver 1 | three systems have no such scale: "What the systems say", below | every system went back to one number for every size |
| `Inter` | driver 1 | Qt 6.10.2: an unknown name draws the default face of the machine | programs found Inter by the name under which others install it |

## What the systems say

Read on 2026-12-25. **Nothing was tried on Android, on iOS or on Windows:** what follows is their word.

| Source | What it says |
| --- | --- |
| DTCG 2025.10, `technical-reports/format/types.md` of `design-tokens/community-group` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`, "Dimension" | a px is "an idealized pixel on the viewport. The equivalent in Android is `dp` and iOS is `pt`"; "The equivalent of 1rem on Android is 16sp" |
| Android 14, `https://developer.android.com/about/versions/14/features`, "Non-linear font scaling to 200%" | "fonts are no longer scaled with a single scalar value"; "Avoid hardcoding equations using `Configuration.fontScale`" |
| Android 14, `core/java/android/content/res/FontScaleConverterFactory.java` of `platform/frameworks/base` at `android-14.0.0_r1` | at a scale of 2, 18 sp are 30 dp, 30 are 38 and 100 are 100 |
| Windows, `https://learn.microsoft.com/en-us/uwp/api/windows.ui.viewmanagement.uisettings.textscalefactor` | from 1 to 2.25; "Not all text is scaled by the same factor. Generally speaking, the larger text is, the less it's affected by scaling" |
| iOS, `https://developer.apple.com/design/human-interface-guidelines/typography`, the tables of Dynamic Type | from the default to the largest size, Body goes from 17 pt to 53, Large Title from 34 to 60 |

GNOME, GTK 3 and the web have one number, and there nothing changes.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A member absent is read as zero or as black | six members are always there; the other four say what their absence means | `TestViewsSchemaRefusesEachFaultOfAStyle`; the words are a hope |
| A sixth member of ours enters the tokens and not the views | the writer refuses a member it does not know | `TestWriteRefusesAStyleThatItCannotSay` |
| A program takes a `rem` from the font of the system, counts the scale twice, or gives every size one scale | the schema and `docs/program.md` give each case with its numbers | `TestAProgramIsToldTheSizeOfEachUnit` and `TestAProgramIsToldTheSizeOfARemInEachCase`, which work the numbers out again; no test sees the program |
| A new version of Inter calls itself another name | its SHA-256 is pinned, so the change is seen; the name is read again by hand | none: the standard library of Go reads no WOFF2 |

## Due before 1.0.0

Each of these holds 1.0.0 back.

- **An exception to ADR 0011, proposed and not in force.** ADR 0011, of the user, keeps a renamed name as an alias marked `$deprecated` for one major version. If DTCG took one of our five names, the flat form could not: the old name would already hold the new meaning. Proposed: in that case alone, the change has no alias, and `CHANGELOG.md` gives the migration. The user says yes or no.
- **If the user says no,** the five members move into `$extensions["io.github.andreaaazo.armorer"]` of each style, where the alias can stand. What changes: the form in `internal/views/views.go`, the definition `style` of the schema, the rows of `docs/program.md`, the literal file and the signed table of the tests, and the generated file. The values, the names and the two units stay.
- **The version of the file.** Neither the file nor its schema says which version of Armorer it is, so no program can see a major version. It is settled together with the version of `tokens/extensions.schema.json`.
- **The meaning of a `rem`,** which the user confirms with the rest, was read for Android, iOS and Windows and tried on none of them.
- **The name of the face on macOS and on Windows** was not tried.

## Confirmation

- `TestViewsHoldTheSignedColorsAndStylesAlone`, `TestViewsSchemaRefusesEachFaultOfAStyle`, `TestViewsSchemaAsksOfAStyleWhatTheTokensDo`, `TestRunNamesEachFaceAsItsFileDoes`, `TestWriteRefusesAStyleThatItCannotSay`, `TestAProgramIsToldTheSizeOfEachUnit`, `TestAProgramIsToldTheSizeOfARemInEachCase`, `TestAProgramIsToldTheShareOfTheSpace` and `TestAProgramIsToldWhatAToolkitLeavesOut`, all in place with the increment.

## Critique

- `.ai-docs/reports/reviews/2026-12-25-design-type-in-the-resolved-views.md`. The strongest objection, of both critics (A1, B3): a program that followed the draft took a `rem` from the font of the system, and drew the signed 18 px as 13.5. It held, and the decision above is the answer.
- `.ai-docs/reports/reviews/2026-12-25-type-in-the-resolved-views.md`, of the code. The strongest, of both critics and of the author: one scale for every text is what Android, iOS and Windows do not have, so a native program had to choose between this file and its system. It held: the meaning of a `rem` above is the answer, decided by the manager session on the user's delegation.

## Consequences

- From 1.0.0 the ten names, the flat shape, the ink by name, the two units and the family of two names are one-way. A new member, unit or kind is a major version, since the schema is closed; a new style, or a changed value, is a minor one (ADR 0099).
- The styles leave the list of what must enter the views before 1.0.0 (ADRs 0117 and 0120). The measures, the lines and the motion stay on it.

## Revisit when

- The first program that reads the styles is written, or DTCG publishes a version after 2025.10.
