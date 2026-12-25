<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of type tokens, 2026-12-24

- Skill: `/progetta`, on increment 2 of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`
- Commit: `dc3158de`, the default branch with the writer of the style sheet in it. The drafts that were reviewed are in `source/` of this report's folder, `narrow.diff` then `type.diff`.
- **Changed on 2026-12-25 by its review,** `.ai-docs/reports/reviews/2026-12-25-design-type-tokens.md`, on five answers of the manager session on the user's delegation: "After the review" says what, and the Plan follows it. **The drafts to build are in `.ai-docs/reports/reviews/2026-12-25-design-type-tokens/source/`.** The rest of this report is as it was reviewed.

Words used here: a *style* is a token that holds the face, the weight, the size, the line and the spacing of a text, as `type.body`. A *medium* is what a view is read on, a choice of the resolver document: `wide`, `sheet`, `slide`, `cover`, and with this design `narrow`. A *view* is one choice of theme, context and medium. The *proof* is the smaller text beside a claim. *Lc* is the contrast of APCA. *DTCG* is the format of the tokens, 2025.10.

## Summary

- `narrow`, a window under 75 rem, becomes a value of `medium`, alone and with no token of its own. Then the 14 signed styles enter `armorer/tokens/`, with their faces, the closed schema of what the format lacks, and the tests of their sizes and contrast.
- Two pull requests: `narrow` first, since the space and the data wait for it; the styles next. The style sheet does not change by a byte in either.
- Level: **full**, since both publish names that are a one-way door from 1.0.0.

## Goals

The problem: the styles are signed and live only in a report. A page has to copy 14 styles by hand, for five media. And three works, the type, the space and the data, all need `narrow`, which the generator refuses.

| Goal | Met when | Seen in the trial |
| --- | --- | --- |
| G1. A narrow window is a choice, and nothing else changes | the views of `narrow` hold the colours of `wide`; `armorer.css` and the neutrals keep their bytes; a value that `narrow` changes and the style sheet cannot draw is refused by name | 30 views for 24; the same bytes; `leave out narrow: data.gap in brand, dark: the style sheet has no rule for a narrow window` |
| G2. The next work finds `narrow` ready | the signed tokens of the space, of the data and of the motion, laid over it, keep every value | 0 values differ; the tests that stop are their own ("Tests") |
| G3. The signed styles, in each view, and nowhere else | the signed table equals each view, whole, both ways | 30 views, 0 differences |
| G4. A style is fit to read where it is used | size as seen, line, ink and contrast are tested for each style in each medium | 2136 pairs of a style, an ink and a ground: all hold |
| G5. The words are true | a test ties the lines and the inks in the words to the data | 6 false claims found and corrected |
| G6. What the format lacks has one closed shape | the schema refuses an unknown member | 23 faults of the schema, all caught |

The request, part by part:

| Part | Holds | Evidence, and what the design does |
| --- | --- | --- |
| `narrow` comes with the first of the three works | yes | alone, as the first increment (answer 2) |
| "as tall as they are, never taller", the words of the claims | **not in 6 cases of 15** | on `narrow`, `sheet` and `cover` the claim of three and of four lines has the size of that of two. Its capitals are 42 to 61 % of its proof. The words change, never the measures (answer 1) |
| "The only role that may take the secondary ink", the words of `label` | **no** | a label also takes `color.text.inverse` and the ink of a state (second round, 1) |
| 36 px between `color.text.primary` and `color.text.display` | **not as written** | ADR 0102 counts the size as it is seen. The words now say so |
| Every text of a state at weight 600 | **no** | no ADR asks for it: it comes from the foundations of the colour of 2026-12-20, before the type (answer 3) |
| The signed files as they are | **no** | five later decisions change them: the open points of `.ai-docs/topics/design/type.md` |

Questions asked, in two rounds, both answered by the manager session on the user's delegation, on 2026-12-24: they are in "To decide".

## Non-goals

- **The styles in the style sheet:** increment 3 of the foundations. It waits for `window.wide`, of the space, and for a form of its own in the writer.
- **The styles in the resolved views:** increment 5. Until then both files leave them out by name (ADR 0120).
- **A rule for a narrow window in the style sheet:** no value changes there yet.
- **The form:** names, sizes and faces are signed.
- **A tracking, an underline, a case:** no signed style has one (principle 10).

## Choices

The drivers, in order of weight: no silent value (principle 11), few names that are a one-way door (principle 17), one source (principle 9), the least to build (principle 10). Each cell was tried in the scratch copy, unless it says inferred.

### 1. How `narrow` enters

| Option | No silent value | Few doors | Least to build |
| --- | --- | --- | --- |
| Status quo: the first of the three works brings it | yes: it is refused by name, `medium narrow: none of wide, sheet` | the same names | 10 tests stop, inside a larger pull request |
| **Alone and first, with no token (chosen)** | yes, with the refusal of Choice 2 | one value of a choice | 10 tests and 10 files, and the refusal |
| With the styles | yes | the same | the space and the data wait for 29 files more |
| After the styles | **no**: until then a phone is `wide`, and takes a claim of 138 px where 58 px are signed (inferred) | the same, and `type.claim.3` changes meaning once published | the same |
| With `window.wide`, so that the style sheet knows the width at once | yes, with no refusal to build | the same: the user already signed that name (ADR 0087) | a token of the space leaves its own work; the same style sheet, byte for byte, and 7 tests more |

- **Why it wins**: it ties on the first driver and wins on the others: two works start at once from a small difference. It loses to the status quo on one point: a public value exists for some days with nothing of its own. Accepted: the changelog says so, and `README.md` says that two views that are equal today may differ tomorrow.
- **Rejected**: the last one is the strongest. It ties the 75 rem of the words to a token from the first day, and the style sheet draws what `narrow` changes. It loses on the last driver, and the order is answered (answer 2). It would win if a value changed in a narrow window today.
- **Risk**: `narrow` with nothing in it goes unread, and the first page shows a claim of a wide window. The rule for whoever chooses is in `README.md` and in the schema of the views, held by a test. No page exists to prove it: a hope.
- **Confirmation**: `TestModifiersAreTheSignedOnes`, `TestTheViewsOfTheTestsAreEveryChoice`. ADR 0122.

### 2. What the generated files do with `narrow`

| Option | No silent value | Few doors | Least to build |
| --- | --- | --- | --- |
| Status quo: the style sheet stops | yes | none | nothing is generated |
| In the views; out of the style sheet by name, with no refusal: the first draft | **no**: a length that `narrow` changes is dropped, and the phone gets the one of a wide window | one | one word in `isUndrawn` |
| **In the views with the colours of `wide`; out of the style sheet by name, once it holds what `wide` holds (chosen)** | yes: any other value stops the style sheet, with its name | one | two functions, 40 lines, that go when the space gives the rule |
| Out of both | **no**: a reader who asks for `narrow` finds no view | none now; after 1.0.0 the value would be a major version (ADR 0117) | a filter, and 2 tests that say every choice has its view |

- **Why it wins**: `narrow` enters the views with the colours of `wide`, while `motion` stays out, because `narrow` is a value of a choice that a reader already names, and `motion` would be a new choice (ADR 0120).
- **Rejected**: "out of both" saves 39,377 bytes, 197,100 for 157,723. It would win if the file reached a phone; no page loads it.
- **Risk**: the data ships before the space, with a value of its own in `narrow`. Tried: `data.gap`, 1 rem and then 2 in `narrow`, stops the style sheet by name. The first draft wrote 1 rem and said nothing. Both critics found it.
- **Confirmation**: three cases of `TestRunRefusesFaultsAndWritesNothing`; `TestEachScreenKeepsTheColorsOfAWideWindow`, for the colours in the views; `TestGeneratedFilesAreInLine`, `TestViewsAreEveryChoiceOfTheDocument`. ADR 0122.

### 3. The shape of `$extensions`

The format has no member for the ink, the figures, the ligatures, the trim and the balance of a text. The official schema leaves `$extensions` open.

| Option | No silent value | One source | Least to build |
| --- | --- | --- | --- |
| Status quo: the map is open | **no**: `"figure"` for `"figures"` passes | — | nothing |
| **A closed schema of the object, `extensions.schema.json`, that a test lays on each token (chosen)** | yes, at the test | yes: its words are the only doc of the members | 43 lines |
| A schema of a whole token file, on top of the official one (the independent design) | yes, in the editor too | two schemas for one file | a file names one `$schema`, which today is the official one, and a test asks for it (inferred) |
| Checks in Go alone | yes, at the test | the words live in the code | about as much, and no reader outside Go |

- **Why it wins**: on the third driver over the whole file, and on the third over Go. It loses to the whole file on one point: the editor does not mark the mistake while it is typed. Accepted: the test runs in about a second.
- **Rejected**: the schema of the whole file would win when people outside this repository write tokens.
- **Risk**: the space and the data add `media`. Tried: one test stops, `TestExtensionsSchemaDescribesEveryMember`, until its list names `media` and its items, each with words of its own in the schema.
- **Confirmation**: the four tests of `extensions_test.go`. ADR 0123.

### 4. Where the faces and the weights live

| Option | One source | No silent value | Few doors |
| --- | --- | --- | --- |
| Status quo, each style writes them | **no**: a family is written 59 times | a typing mistake gives another face, seen by the signed table alone | none |
| **Primitives, `primitive.family.*` and `primitive.weight.*`, in `primitive.tokens.json` (chosen)** | yes | an unknown name is refused by the reader | none: no product reads a primitive |
| Primitives in a file of their own | yes | the same | none; a file and an entry more in the set |

- **Why it wins**: on the first driver that tells them apart. The file of the primitives exists, and has one licence file. It loses nothing measured.
- **Rejected**: a file of its own would win if a tool made the faces from `fonts/fonts.json`.
- **Risk**: a face that the project does not ship. `TestFacesAreTheOnesOfTheProject` compares both ways with `fonts/fonts.json`. A style that writes a face as a value is refused by `TestStylesAliasTheirFaceAndTheirWeight`.
- **Confirmation**: those two tests. ADR 0123.

### 5. How the contrast of a style is held

| Option | No silent value | One source | Least to build |
| --- | --- | --- | --- |
| Status quo: the rules at 18 px | **no**: a sheet has text of 16 px, which asks for more, and no rule sees it | yes | nothing |
| **A test measures each style, at its size as seen and its weight, on the grounds that `contrast.json` gives its ink (chosen)** | yes: a style whose ink has no ground fails too | yes: grounds in the pairs, sizes in the styles | one test, and the row of 16 px of the table of ARC |
| A rule in `contrast.json` for each style, medium and ink | yes | **no**: each size is written twice | over 100 rules more (inferred) |

- **Why it wins**: on the second driver. It loses one point to the rules: a reader of `contrast.json` alone does not see the sizes of the styles.
- **What it leaves out, and says**: on a sheet, the fills of an action hovered or pressed: nothing is pressed on paper. With them, 4 pairs of 2154 miss, all `color.text.inverse` on `color.action.destructive.pressed`, 73.8 for 75.
- **Rejected**: the rules would win if a program outside Go measured the contrast.
- **Risk**: a style takes an ink that its words do not name. `TestDescriptionsNameEachInkOfTheirStyle` compares them both ways.
- **Confirmation**: `TestTextHasTheContrastOfItsSize`, `TestTableIsTheOneOfThePage`. ADR 0124.

### 6. The weights of the pairs

| Option | No silent value | One source |
| --- | --- | --- |
| Status quo: the states and the inverse at 600 | **no**: a `label` is set at 500, where 18 px ask for Lc 70, not 60 | no |
| **The inverse at 500; each state at 500 and at 600 (chosen, answer 3)** | yes | yes: the weights of the styles that take them |
| Everything at 500 | yes, stricter than needed | no: `strong` is 600, and no rule says so |

- **Why it wins**: the inverse is only ever a `label`, so its rule moves. A state is a `label` or a `strong` word, so it keeps both.
- **The tightest pair holds, and is tight**: `color.state.error` on `color.surface.pressed` in light at 500, **70.8 for 70**. A slightly paler red breaks it, and the test says so.
- **Confirmation**: `TestPairsAreTheSignedOnes`, 107 rows for 95, and `TestPairsHold`. ADR 0124.

### 7. The words

| Token | Signed or shipped | Now | Why the old one was false |
| --- | --- | --- | --- |
| `type.claim.2`, `.3`, `.4` | "A measured result with a proof of four lines: as tall as they are, never taller." | "A measured result, or what a slide decides, with a proof of four lines: never taller than they are." | 6 cases of 15, below; and a slide has decisions too (ADR 0069) |
| `type.label` | "… The only role that may take the secondary ink." | "The name of a small thing: a control, a column, a state, a byline. It may also take color.text.secondary, color.text.inverse or the ink of a state." | it takes six inks more than its own |
| `type.strong` | "The words a reader looks for inside running text, and the name of a part inside a part." | the same, and "A word that names a state may take its ink." | four inks were nowhere said |
| `color.text.primary` | "… up to 36 px; above 36 px, color.text.display." | "… up to 36 px as it is seen; above, color.text.display." | a slide of 48 px is seen at 32 (ADR 0102) |
| `color.text.display` | "Ink for text larger than 36 px, on the page: …" | "Ink for text larger than 36 px as it is seen, on the page: …" | the same |

The 15 cases, in px. *Claim* is the height of its capitals, 0.7 of the size of Barlow. *Proof* is the height of its lines, from the top of the first capitals to the last baseline. "As tall" is false where the claim is under 99 % of it.

| Medium | `claim.2` | `claim.3` | `claim.4` |
| --- | --- | --- | --- |
| `wide` | 40.6 for 41.1 | 68.6 for 69.1 | 96.6 for 97.1 |
| `narrow` | 40.6 for 41.1 | **40.6 for 69.1** | **40.6 for 97.1** |
| `sheet` | 36.4 for 36.6 | **36.4 for 61.6** | **36.4 for 86.6** |
| `slide` | 81.9 for 82.2 | 137.9 for 138.2 | 193.9 for 194.2 |
| `cover` | 110.6 for 110.7 | **110.6 for 180.7** | **110.6 for 250.7** |

- **Confirmation**: `TestClaimsAreNeverTallerThanTheirWordsSay` reads the number of lines in the words and compares it with the computed height in each medium. `TestDescriptionsNameEachInkOfTheirStyle` compares the inks. No ADR: the reason stays in `.ai-docs/topics/design/type.md`.

## Conflicts

- **Ship early, against publish whole.** `narrow` is public before it holds anything. Early wins: two works wait for it, and nothing reads it yet.
- **True words, against short words.** `label` gains a sentence of three inks. True wins (principle 15): the words are what a reader of the tokens has.

## Pre-mortem

Six months later, this was undone. The likeliest reasons:

1. **The width drifted.** The space moved `window.wide` to 80 rem, and four texts still said 75. Changed: `README.md`, the schema of the views, the document and the changelog are held word for word by tests. Increment 3 of the space brings the test that reads the number from the token.
2. **A phone had the value of a wide window.** Someone gave `narrow` a value of its own, and the style sheet never drew it. Changed: the generator refuses it by name.
3. **A product used `type.label` for a paragraph**, since the name says no size. Not changed: the names are signed, and the words say what each is for.

## Doors and blast radius

| Choice | Door | If it is wrong |
| --- | --- | --- |
| `narrow`, a value of `medium`, public in the `input` of the views; `wide` from 75 rem | **one-way from 1.0.0** (ADR 0053) | the order of ADR 0053, "Consequences": both names for one major version |
| The 14 names `type.*` | **one-way from 1.0.0** (signed; ADRs 0097 and 0076) | an alias with `$deprecated` for one major version |
| The five members of `$extensions`: `ink`, `figures`, `ligatures`, `trim`, `wrap` | **one-way from 1.0.0** (signed) | the old member beside the new one, for one major version |
| Primitives, schema file, tests, generator, words | two-way | a revert |

- **Migration**: none now. The version is 0.x, "not released yet", and no product reads the files. **Backup**: git. **Test before 1.0.0**: the reader refuses `$deprecated` today, so until it reads it the alias is a hope.
- **The yes of the user** on the three doors is due before 1.0.0. The manager session answered on the user's delegation; it is an open point of `.ai-docs/topics/design/type.md`.
- **Blast radius**: the pipeline, and the works that follow. No page and no deployment. What tells the owner: CI, red.

## Surface

None: no process, no permission, no network, no secret, no dependency.

## Data and code

One deployment. Sizes, faces, media and pairs are data. The code holds only the words that each generated file leaves out.

## Tests

All are unit tests, on the machine of the user and in CI: about five seconds with four processors. No long test.

| Test | Choice it holds |
| --- | --- |
| `TestEachScreenKeepsTheColorsOfAWideWindow`, in the place of `TestCanvasesKeepTheColorsOfTheScreen`: what it checked, and `narrow` | 2 |
| `TestRunRefusesFaultsAndWritesNothing`: "a size that a narrow window changes", "a size in a narrow window alone", "a size in a wide window alone" | 2 |
| `TestReadersOfTheViewsAreToldEachChoice`, `TestReadersOfTheTokensAreToldTheThemeOfASheet`, and `TestChangelogSaysWhereANarrowWindowStarts`, new: the rule and its 75 rem | 1 |
| `TestTokensAreTheSignedOnes`: each style in each view, whole | G3 |
| `TestClaimsHaveTheSizeOfTheirProof`, `TestClaimsAreNeverTallerThanTheirWordsSay` | 7 |
| `TestTextIsLargeEnoughToRead`, `TestLinesLeaveRoomToRead`, `TestHeadingStandsOnTheLineOfTheText`: the floors of ADRs 0031 and 0095 | G4 |
| `TestInkFollowsTheSizeAsSeen`, `TestTextHasTheContrastOfItsSize` | 5 |
| `TestDescriptionsNameEachInkOfTheirStyle`, `TestStylesMeanTheSameInEveryView` | 7 |
| `TestFacesAreTheOnesOfTheProject`, `TestStylesAliasTheirFaceAndTheirWeight` | 4 |
| the four of `extensions_test.go` | 3 |

**Faults, one at a time.** `source/faults.py` seeds them, and `source/faults.txt` is its whole output.

| Draft | Seeded | Caught | Not caught |
| --- | --- | --- | --- |
| `narrow` | 23 | 23 | none. Before the critics, 17 of 19: two faults of the changelog passed, and the refusal was not there |
| the styles | 74 | 73 | `type.claim.unclear` at 157 px, with its signed row changed too: it is under a win, 158, by one pixel, and no signed rule says by how much it must be |
| each member of each style, face and weight | 531 | 531 | none; 270 are held by the signed table alone |

**The other works, laid over the drafts.** Their signed tokens, with the lines of code that `.ai-docs/code/tokens.md` gives them, each test run alone.

| Over | The space | The data | The motion |
| --- | --- | --- | --- |
| `narrow` | 10 tests stop | 10 stop | its own draft: 0 stop |
| `narrow` and the styles | 10 stop | 10 stop | its own draft: 0 stop |

- What differs between the two rows: over the styles, the space and the data no longer stop `TestOfficialSchemasTakeAnUnknownFlagOnlyBesideAReference`. They stop `TestExtensionsSchemaDescribesEveryMember` in its place, whose list gains `media` and its items.
- All three together over both drafts: 13 stop. Two were in no list before: `TestRunLeavesOutTheMotionAndItsChoice`, of the motion, whose sample folder has no `narrow` once the space draws it; and `TestListsOfMediaAreTheSignedOnes`, of the space, which wants the rows of the data.
- The draft of the motion merges with 6 meeting points in 3 files over `narrow`, and with 15 more in 5 files over the styles. In all but one the words of both stay. The one is `TestEachFileTypesItsGroups`, which the motion replaces with `TestEachFileTypesItsTokens`: the table of types that the styles add goes with it, and `TestTokensAreTheSignedOnes` still holds the type of each style.
- Every value of each work, compared in each view: 0 differ, from the styles too. Against the signed files of the space, 0 of 450. Of the data, 4 of 330 differ, and they are not of this design: `mark.node` and `mark.ring` on a slide and a cover, which the canvases already publish in px.

## After the review

Where this section and one above it differ, this one wins.

- **The refusal of `narrow` is in the writer of the style sheet, not in the generator** (Choice 2). `internal/css` already compares each medium with the screen, so it takes `Narrow` with no `Width`, and refuses what then has no rule: 6 lines, in the place of the 50 of `checkNarrow`, `valuesOn` and `errNarrow`. The style sheet is the same, byte for byte. The refusal holds for what the style sheet holds: a style, left out by name, may differ in `narrow`, and does.
- **What takes the place of the five faults that `checkNarrow` let pass.** With it, five edits of nine left every test green: the comparison mixed the two themes, mixed the contexts, read the dark theme alone, skipped one context, or took the word `wide` for the medium that the document gives by default. The code that they broke is gone. What they stood for stays as tests:

| What passed unseen | The test that now stops it |
| --- | --- |
| a value that a narrow window changes in one context alone | `TestWriteAsksAWidthForWhatANarrowWindowChanges`, each narrow view alone; "a size that a narrow window changes in one context alone", of `TestRunRefusesFaultsAndWritesNothing` |
| a value that it changes in one theme alone | the same test, with a colour, since a value that is no colour never follows the theme; "a color that a narrow window changes in one theme alone" |
| a document whose default medium is not `wide` | the same case: its default is `tall`, and the message names it |

- **Three increments:** `narrow`, the weights of the pairs, the styles. The weights stand alone, so a revert of the styles keeps the stricter contrast.
- **`type.label` may also take `color.text.disabled`** (Choice 7). It holds at 16 px: 59.7 for 55. The list of ADR 0102 is the user's, so this one more is **to be confirmed by the user** (ADR 0124).
- **`color.text.placeholder` has no style, and a test says so by name.** At 16 px on a sheet it would miss: 69.8 for 70 in light, 59.7 for 70 in Brand. On a screen it holds 4.5:1 of WCAG 2.2 in each theme and context: 4.94 at the least. It is an open point for `/sistema-progetta`.
- **Text over 36 px, while it is selected, goes over the most of 90:** 95.0 in dark and in Brand, 104.7 in light. It is a limit, accepted: it lasts as long as the selection, whose only cue is the reverse. A test holds the least. So "the inverse is only ever a `label`" (Choice 6) is false: on a fill it is, and that rule moves to 500; on the highlight it stays `body` at 400.
- **The other works over the corrected drafts,** tried again with their signed tokens. The space and the data stop 10 tests each, as before, over `narrow` and over the three. Of `TestRunRefusesFaultsAndWritesNothing` the space now stops two cases, where the first draft left it seven more to rename. The draft of the motion tokens meets `narrow` in 4 points of 3 files, the words of both stay, and four of its own cases of that test change one word: the first view they name is of `narrow`, no longer of `sheet`. With it, all is green.

## Plan

### Increment 1: `feat(armorer): name the narrow window`

The draft is `.ai-docs/reports/reviews/2026-12-25-design-type-tokens/source/narrow.diff`, with `git apply` from the root of the repository, then `task generate`. In this order:

1. **The tests.** `tokens/tokens_test.go`: the choice, 30 views, `TestEachScreenKeepsTheColorsOfAWideWindow`, `TestChangelogSaysWhereANarrowWindowStarts`. `tokens/views_test.go`: the two texts. `internal/css/values_test.go`: `TestWriteAsksAWidthForWhatANarrowWindowChanges` and `TestWriteTakesANarrowWindowThatChangesNothingWithNoWidth`. `cmd/generate/main_test.go`: the sample folder gains `"narrow": []`, so the messages that name the first view say `narrow`; "a medium with no form" takes the name `poster`; five new cases with a window that differs. They fail.
2. **The data.** `tokens/armorer.resolver.json`: `"narrow": []` and the words. `tokens/contrast.schema.json` and `tokens/armorer.views.schema.json`: the value, and the rule for a reader.
3. **The writer.** `internal/css/values.go`: with no `Width` there is no width to take, and a value that `narrow` changes is refused. `internal/css/css.go`: the words of `Sheet`.
4. **The generator.** `cmd/generate/main.go`: `narrowName`, given to `css.Sheet` as `Narrow`. Then `task generate`: the views alone change.
5. **The words.** `README.md`: the row of `medium`. `CHANGELOG.md`: the choice, and under "Changed" that `wide` was every window.
6. **The docs, in the same change**, each line that becomes false:
   - `.ai-docs/code/tokens.md`: the bullet on `medium`; "The lines of each work" and "The tests that stop", where the rows of `narrow` go. In the row of the motion there, the name of the test of the canvases and its 48 views, now 60. The counts of the tests that stop: "After the review".
   - `.ai-docs/code/tokens/tests.md`: 24 views, now 30; 2232 measures, now 2790; the name and the reach of the test of the canvases.
   - `.ai-docs/code/internal/css.md`: "With no `Narrow` in `Sheet`", and that `cmd/generate` gives none; in "What it refuses", a narrow window that changes a value with no width; the tests of `values_test.go`.
   - `.ai-docs/code/cmd.md`: what the style sheet is given. `.ai-docs/code/internal/views.md`: "a slide and a cover as a window", and the example of a new value.
   - `.ai-docs/topics/design.md`, "What the project supports": the media of the modifier, which gain `narrow`. `.ai-docs/topics/design/type.md`, `space.md` and `data.md`: "all but `narrow`", and who brings it. ADR 0122: its Confirmation is now the code.

It is green alone, and is reverted alone until the space, the data or the styles stand on it.

### Increment 2: `feat(armorer): hold each ink at the weights of the text`

The draft is `.ai-docs/reports/reviews/2026-12-25-design-type-tokens/source/pairs.diff`, over increment 1. It needs no style, and no file is generated from it.

1. **The tests.** `tokens/contrast_test.go`: 107 signed rows for 95. They fail.
2. **The data.** `tokens/contrast.json`: 43 rules for 39. The inverse on a fill at 500; each state at 500 and at 600.
3. **The docs, in the same change**: the 39 rules in `.ai-docs/code/tokens.md`, and the 95 rows in `.ai-docs/code/tokens/tests.md`. ADR 0124: this half of its Confirmation is now the code.

### Increment 3: `feat(armorer): add the styles of the text`

The draft is `.ai-docs/reports/reviews/2026-12-25-design-type-tokens/source/styles.diff`, over increment 2, then `task generate`: no generated file changes. In this order:

1. **The tests.** `tokens/type_test.go` and `tokens/extensions_test.go`, new. `tokens/tokens_test.go`: the grammar, the kinds of files, their types, the signed rows. `tokens/schemas_test.go`: it skips what `$extensions` holds. `internal/contrast/least_test.go`, `pairs_test.go`. `cmd/generate/main_test.go`: a group with almost the name of `type`, for each of the two files. They fail.
2. **The table.** `internal/contrast/least.go`: the row of 16 px.
3. **The data.** `tokens/primitive.tokens.json`: 4 faces, 3 weights. `tokens/type.tokens.json`, `tokens/context/product.tokens.json`, `tokens/medium/narrow.tokens.json` and `tokens/extensions.schema.json`, new, each with its licence. The other media and `context/brand.tokens.json`: the styles they change. `tokens/armorer.resolver.json`: the set `type`, the files, and the words of `context`. The words of `color.text.primary` and `color.text.display`.
4. **The generator.** `typePrefix`, in both lists of `isLeftOut`.
5. **The words.** `README.md` and `CHANGELOG.md`, held as literals by `TestReadersOfTheStylesAreToldHowToChoose`.
6. **The docs, in the same change**: `.ai-docs/code/tokens.md` (the files, "18 px is the only size for now", `$extensions`, the names read in the changelog, "The lines of each work"); `.ai-docs/code/tokens/tests.md` (the kinds of files; the sheet at 18 px); `.ai-docs/code/internal/contrast.md` (the rows from 18 px; the open point on a text larger than its rule closes); `.ai-docs/code/internal/dtcg.md` (the test of the families); `.ai-docs/code/cmd.md`; `.ai-docs/overview.md`; `.ai-docs/topics/design.md` (the sizes of ARC), `design/type.md`, `design/composition.md`; `CLAUDE.md` and `AGENTS.md` (what `tokens/` holds). ADRs 0123 and 0124: the Confirmation is now the code.

**For the others**:

- **The space, 3**: gives the style sheet `Width: "window.wide"`, one member, and the same comparison starts to draw what it refused. The two cases of the generator with a size that a narrow window changes then ask for another end. It brings the test that ties the 75 rem of the words to `window.wide`. A narrow window with no width is then a case that nobody has: its lines and its two tests of the writer can go (principle 10).
- **The data, 2**: adds nothing for `narrow`. Its kept draft, `data.diff`, no longer applies in `cmd/generate`: its two lines there are laid by hand (tried). A value that `narrow` changes waits for the space, or the writer refuses it. The first of the space and the data adds `media` and its items to the schema of `$extensions`, each with its words, and to the list of `TestExtensionsSchemaDescribesEveryMember`, if the styles are there (tried).
- **The motion**: stands last in the document, after `medium`. Nothing here takes `medium` as the last. With `narrow` its tests read 60 views, and four cases of its generator name `medium:narrow` for `medium:sheet` (tried).
- **The type, 3 of its foundations**: the family inside the shipped file of Inter is "Inter Variable", so a page that asks for "Inter" needs a rule that names the file.

## Rollout

No increment reaches a user: a pull request lands on the default branch, and nobody loads the files yet. Increment 2 changes data that only a test reads: the owner runs `task test:unit`, and a revert is enough.

| | Increment 1 | Increment 3 |
| --- | --- | --- |
| While old and new coexist | a branch that holds `narrow` in its own way meets this one in `medium` of the document: one stays | a branch with the lists of `isLeftOut` keeps both words |
| The owner checks, from `armorer/` | `task generate:check`; `grep -c '"medium": "narrow"' tokens/generated/armorer.views.json` gives 6 | `task generate:check`; `grep -c -e '--type' tokens/generated/armorer.css` gives 0 |
| The signal to roll back | CI red on the default branch, or the space and the data that cannot stand on it | CI red on the default branch |
| Roll back | revert the pull request, unless another already uses `narrow` | revert the pull request |

## To decide

Answered by the manager session on the user's delegation, on 2026-12-24.

| Asked | Recommended | Answer |
| --- | --- | --- |
| **1. The words of the claims are false in 6 cases of 15**: change the words, or the measures | the words | **the words.** The report holds the table before and after, and a test compares the lines in the words with the computed ones, in each medium |
| **2. `narrow`**: alone and first, or with the styles | alone, first | **alone, first; the styles follow at once.** The ADR says in one sentence why it enters the views while `motion` stays out |
| **3. The rules at 600**: move them to 500, or keep both | the inverse to 500, the states at both | **yes**, once checked that 600 comes from no ADR of the user. The report says that 70.8 for 70 holds and is tight |
| Second round, **1. The inks of `label` and `strong`** in their words | yes | **yes**, with a test that compares them both ways |
| Second round, **2. Who reads `narrow` before it is built** | two critics here | **two critics with an empty context, here, on the whole checklist.** The first answer let increment 1 go to `/implementa` with no `/revisiona`, which read the styles alone. **Changed on 2026-12-25 by the manager session, on the user's delegation:** no exception to the skill; `/revisiona` reads the whole design before `/implementa` takes any of it |

The one-way doors stay as signed: the names `type.*`, the five members of `$extensions`, and `narrow`. **The user's own yes, before 1.0.0, is still due.**

## Independent design

A `Plan` subagent designed the same change on its own. It read and computed, and ran nothing.

- **Taken from it**: the faces and the weights among the primitives; the grounds of the contrast test read from `contrast.json`; the test of the floors of ADR 0031; the words of the claims; the faces compared both ways with `fonts/fonts.json`.
- **It wanted a schema of a whole token file.** Choice 3 keeps the object alone.
- **It wanted the styles first and `narrow` after.** Choice 1, and answer 2.
- **It computed 3 misses of 1836 pairs** of `color.text.inverse` on the pressed destructive fill of a dark sheet. Run here over 30 views: 4 of 2154, the fourth in Brand with a light theme, which is dark. Choice 5 leaves them out, and says why.
- **It found** the name inside the file of Inter: "Plan", "For the others".

## Independent critique

- Level: full, because "a one-way door".
- Critic: `.claude/agents/critic.md`, twice, as the answer 2 of the second round asks: A with the first half of the checklist, B with the second. Both were asked to attack `narrow` first and hardest. `/revisiona` reads both increments next.
- Count A: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 146,146 tokens, 3.4 minutes.
- Count B: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 155,041 tokens, 3.7 minutes.
- Plan: "Independent design". It changed Choices 4, 5 and 7.
- The briefs and the replies, word for word: `.ai-docs/reports/designs/2026-12-24-type-tokens/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: the generator refuses by name a value that `narrow` changes, Choice 2 | rerun: exit 0 and `--data-gap: 1rem;` with 2 rem in `narrow`; with the refusal, exit 1 and the name | `held:` `.claude/skills/progetta/SKILL.md`: "each claim of what a check sees ... was tried with one case outside it". Not the first of its class: the next rung is a test, and the fix is one. The line below |
| A2 | Accepted: "Plan", increment 1, step 5 | rerun: lines 188 and 209 of `code/tokens.md` | |
| A3 | Accepted: "For the others", and `code/tokens.md` | rerun: one hunk fails, one is already there; `space.diff` applies | |
| A4 | Accepted: ADR 0122, Context | rerun: no `narrow.tokens.json` in the signed files of the data | |
| A5 | Accepted: ADR 0122 names the two lines of ADR 0053 it wins on | the two lines, read | |
| A6 | Accepted: "1200 CSS pixels", in `README.md` and in the schema | the words, read | |
| B1 | Accepted: as A1. The three cases are in `TestRunRefusesFaultsAndWritesNothing`, as it asks | as A1 | as A1 |
| B2 | Accepted: Choice 1 and ADR 0122 no longer count `window.wide` as a door more. The option loses on what it asks to build | ADR 0087, line 34, read | |
| B3 | Accepted: `TestChangelogSaysWhereANarrowWindowStarts` | rerun on the first draft: the two swapped, every test green. Now it is seeded and caught | |
| B4 | Accepted: the changelog says "in the views", and that a page changes nothing; the report no longer says that every text says it | rerun: one hit in five files. `README.md` says already that two equal views may differ tomorrow | |
| B5 | Accepted: the slide and the cover come first, "in a window of any width"; the size of the text is given | the words, read. The 16 is the size of the browser or of the system, not the 18 px of the text of Armorer | |
| B6 | Accepted: as A2 | as A2 | |

**One proposal, waiting for the yes of the user.** The delegation does not cover the skills. For `.claude/skills/progetta/SKILL.md`, Phase 4, after "Try it in a scratch copy; one that no test holds is said in the report.":

> A "yes" of an option on a driver is tried with one value of each kind that the option lets through, not only of the kind this change brings.

It would have caught A1 and B1: the first draft was tried with a colour, and what the next works bring are lengths. No case of `.ai-docs/evals/` goes with it: it is a line of `/progetta`, which has none.

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-24:

- The code at `dc3158de`, and the docs of `.ai-docs/` that "Plan" names. ADRs 0011, 0031, 0053, 0069, 0076, 0078, 0083, 0088, 0090, 0095, 0097, 0102, 0117, 0120 and 0121.
- The signed tokens, in the reports of 2026-12-24: the type; the space, third round; the data, third round. The draft of the motion tokens in its own worktree, not on the default branch yet, with ADR 0125.
- ARC, "Visual Readability Contrast", table "Sorted by Font Size", last modified on 22 May 2022: `https://readtech.org/ARC/tests/visual-readability-contrast/`. The row of 16 px: 90 at 400, 75 at 500, 70 at 600, 60 at 700 and 800, none at 900, and 300 only for a logo or a copyright line.
- DTCG 2025.10, the format, the resolver and their official schemas, as `testdata/` holds them.
- The Figma file, the same day: Brand Foundations and Color Specification. Its page Typography was not opened (ADR 0029).
- Go 1.27.5, golangci-lint and Biome, as pinned.

Not verified:

- A page in a browser: neither increment gives the style sheet a value.
- The cells marked inferred.
- `narrow` with a real reader of the views: there is none yet.
