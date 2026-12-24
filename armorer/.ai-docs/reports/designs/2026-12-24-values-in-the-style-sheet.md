<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of values in the style sheet, 2026-12-24

- Skill: `/progetta`, on increment 2 of "Plan" of `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-3.md`
- Commit: `6e7612f1` of the default branch. The code was read and tried with the resolved views on top, `084cb67b` of `feat/resolved-views`, which enters first.

Words used here. A *value* is what a token holds that is no colour: a length, a line, later a time or a style of text. A *medium* is what a view is read on: `wide` (a window), `narrow` (a window under 75 rem, not built), `sheet` (a page that prints), `slide` and `cover`. A *view* is one choice of theme, context and medium. The *trial* is the code kept beside the signed plan, `source/plan/` of that report. The *writer* is `internal/css`.

## Summary

- The writer learns lengths, lines and a narrow window, in one new file, `internal/css/values.go`. The two generated files do not change by a byte.
- A group of tokens enters a generated file with its form, or its name enters what that file leaves out. Tried with the signed tokens of the space, the type, the data and the motion: no work waits for the forms of another. **The exact lines of each are in `.ai-docs/code/tokens.md`, "The lines of each work".**
- It leaves the signed plan on three points: no third layer, a narrow window that never reaches paper, and a slide and a cover later. Level: **full**, for the public names that the plan opens. After the answers, this increment opens none.

## Goals

The problem: a token that is no colour and no primitive stops `task generate`, so four signed works stand still.

| Goal | Met when | Seen in the trial of this design |
| --- | --- | --- |
| G1. Every value is the signed one, in each context, inside each other context, on a screen and on paper | the browser reads the values of the tokens | 3328 of 3328 for the space; 6144 of 6144 with the data beside |
| G2. Today's pages do not change | `task generate:check` | both files, the same bytes |
| G3. What has no form stops, by name | the cases of the refusals | 9 new in the writer, 7 changed in the command |
| G4. The type, the data and the motion can go on | each signed set passes with its own lines | alone, and the four together in three orders |

The request, part by part:

| Part | Holds | Evidence, and what the design does |
| --- | --- | --- |
| Lengths and lines | yes, to do | nothing of it is built |
| A sheet by `@media print` | **in part done** | the print rules exist, for the states alone (ADR 0053) |
| The media in the document | **done but `narrow`** | `slide` and `cover` came with #267. The writer refuses all three |
| A canvas by `data-medium` | **not now** | below, Choice 5 |
| A third layer, `armorer.medium` | **no** | Choice 2 |
| `initial` for no value | **not now** | only a canvas needs it: Choice 5 |
| `window.*` in the rules, never a property | yes | `window.wide` is in the rule; the other two are left out by name |
| `armorer.css` does not change by a byte | yes | G2 |
| The branch of the views changes `internal/css` | **no** | that folder is the same there and on the default branch |
| The branch of the views moves the filter into `resolveRoles` | yes | one list serves both files: Choice 1 splits it |

The questions and their answers are in "To decide".

## Non-goals

- **The tokens.** They are increment 2 below, signed already.
- **A slide and a cover in the style sheet**, and with them `data-medium` and `initial`: the increment that draws the pieces.
- **The values in the JSON:** no program reads them there.
- **The styles of the type and the times of the motion:** each work brings the text of its types.
- **A dash in a name:** the data brings it, with `data.run-small`.
- **The generator reading the list of media** (ADR 0088): with no canvas drawn, every medium of the sheet is on every signed list, so it would change nothing.

## Choices

The criteria, by weight: the signed value or a stop (principle 11); few public names (principles 10 and 17); no work waits for another; the least to build (principle 10); the native mechanism (principle 8). Each option below was run in a scratch copy unless it says "read" or "inferred".

### 1. How a group enters the generated files

| Option | Value or stop | No work waits | Least to build |
| --- | --- | --- | --- |
| Status quo: one list for both files | yes | no: each of the four sets stops both files | nothing |
| **A form, or a name in the list of that file (chosen)** | yes | yes | one list becomes two |
| A form in both files at once | yes | no: the type waits for its styles in two files | a shape in the JSON nobody reads |
| Drop what is no colour | **no** | yes | the shortest |
| A mark on the token, in `$extensions` (inferred) | yes | yes | a public name for a matter of our files |

- **Why it wins**: it is the only one that never loses a token and never makes a work wait. It loses on nothing but a word that a later work takes out.
- **Runner-up at its best**: both forms at once, the choice of the independent design. The two files would always hold the same roles. It wins when a program reads the measures from the JSON.
- **Risk**: a group of lengths that nobody named is published, with no stop: a test of `tokens/` sees it, from increment 2 ("Pre-mortem", 1). And a group stays on the list for good. A hope: the JSON is on the list of what comes before 1.0.0.
- **Confirmation**: `TestRunRefusesFaultsAndWritesNothing`. ADR 0120, critique `PENDING`.

### 2. In which layer

| Option | Signed value | Public names |
| --- | --- | --- |
| **The layer of the context, as it stands (chosen)** | yes: no value shares a name with a colour | none |
| `armorer.medium`, the signed plan | yes | one, for good from 1.0.0 |

- **Why it wins**: the order of the rules does the work of the layer.
- **Runner-up at its best**: it would let a product put its rules between contexts and media. No product asks.
- **Risk**: a value and a colour with one name. The grammar gives each its own first word.
- **Confirmation**: `TestSheetOrdersItsLayersAndPrefersLight`, which holds two layers. ADR 0121, `PENDING`.

### 3. What a section writes

| Option | Right inside another context | A product's own value on `:root` reaches the sections |
| --- | --- | --- |
| The trial: a context writes only what differs from Evidence, and a medium every change on each section | **no: 8 of 3328** wrong. Evidence or Brand inside a page of Product keeps 20 rem for 33 | on a screen yes; on paper no value that paper changes |
| **`:root` holds all; what a context changes is written again on `[data-context]`, then on that context (chosen)** | yes | all but what a context changes, today `page.names` |
| Every value on each section (inferred) | yes | none |

- **Why it wins**: it is the only one with no wrong value that still follows a product.
- **What the trial does better**: on a screen, `--page-names` set by a product on `:root` alone reaches a section. Here it needs `:root, [data-context]`, and `README.md` says so with the tokens.
- **Confirmation**: `TestWriteGivesTheValuesOfEachMedium`.

### 4. The narrow window

| Option | Signed value | Native |
| --- | --- | --- |
| **`@media screen and (width < 75rem)` (chosen)** | yes | yes |
| `@media (width < 75rem)`, the trial | yes for the space, by luck: paper changes all that narrow changes. **No** for a value that paper leaves alone: planted, it printed the narrow one from a window of 1440 px | yes |
| `@container (width < 75rem)` | **no: 172 of 3328** wrong | not here: `:root` has no container above it, so the query is unknown (CSS Conditional 5) |
| An attribute set by a script (inferred) | after the first paint | no |

- The width is written as a literal taken from `window.wide`, since `var()` stands only in the value of a property (CSS Variables 1). It must be the same in every view, or the writer refuses.
- **Runner-up at its best**: a container follows the pane a page stands in, and the signed pages were drawn with containers. It can be added later beside this rule, for a part of a page.
- **Risk**: `rem` in a query is the text size of the browser, not the one of `html` (Media Queries 4, 1.3), and the tokens follow `html`. `README.md` says never to change it: a hope.
- **Confirmation**: the same test, which holds the literal of the rule. ADR 0121.

### 5. A slide and a cover

| Option | Signed value | Public names |
| --- | --- | --- |
| **Later, with the pieces (chosen, the manager session decided)** | nothing is drawn, so nothing is false | none |
| The trial, now | **no: a slide saved as a PDF has `--space-next` 25 px, for 56**, since the rules of paper come last and weigh the same | `data-medium` |
| Now, in an increment before this one, with print and states | yes, once designed | `data-medium`, which no page uses |

- **Why it wins**: a slide is mostly met as a PDF, and there its form is not designed: its states (ADR 0054), and a chosen dark that prints light today.
- **What it leaves**: this is a step away from the signed plan. The plan says of the trial "right in each", read on a screen. What the later increment takes over is in `.ai-docs/topics/design/composition.md`, "Canvases".
- **`initial`**, tried for it: the property reads as empty, and a width goes back to `auto`, with no error. `var(--nobody)` does the same with more words.

### 6. How a value is written

| Option | Signed value | Least to build |
| --- | --- | --- |
| **As the token has it: `0.875rem`, `12.5px`, `dashed` (chosen)** | yes | one function |
| In px (read) | loses the text size of the reader (ADR 0087) | a factor |
| Declared with `@property` (read by the `Plan` subagent) | yes, and a wrong type is refused | a block for each; it cannot say "no value" later |

- **Confirmation**: the literal of the test holds `75.5rem`, `12.5px` and `dashed`.

### 7. A type nobody wrote yet

`.ai-docs/code/internal/dtcg.md` promised `//sumtype:decl`, so that the lint names a type left out. **It cannot hold**: outside `internal/dtcg` the lint then asks for `number`, a private type. The writer refuses the token by name when it runs, and the doc is corrected.

## Conflicts

- **The signed plan against the signed values.** The values win: ADR 0121 says which lines of the plan no longer hold. The plan itself is not rewritten, as no report is.
- **One list for both files against works that ship alone.** The works win.
- **To follow a product against the right value inside another context.** The right value wins, for the one name where they meet.

## Pre-mortem

Six months later this was undone. The likeliest reasons:

1. **Two works merged, and one word of the list was lost.** Then `task generate` stops by name. Tried with the four together, each of the 13 words taken out: 11 stop a file. **Two do not**: without `window.seam` or `window.stack` the style sheet gains a property. Changed: increment 2 keeps both names out of the signed properties, so `TestSheetHoldsTheRolesAlone` refuses them.
2. **A page of a product at 62.5% text size went narrow at the wrong width.** Changed: the line of `README.md`, in increment 2.
3. **A value printed wrong, and nobody looked at paper.** Changed: the browser of increment 2 reads every value while it prints too, as the trial of the plan did not.

## Doors and blast radius

| Choice | Door | If it is wrong |
| --- | --- | --- |
| The lists of `cmd/generate`, the layer, the order of the rules | two-way | a revert |
| The names of the properties, `narrow`, and `wide` as 75 rem or more | one-way from 1.0.0, all signed before; they open with increment 2, not here | a deprecated alias for one major version |
| `data-medium` | one-way, **not opened** | — |
| The values out of the JSON | two-way until 1.0.0. After it, each group that enters is a major version | on the list of `.ai-docs/topics/design.md`, "Open points" |

Blast radius of increment 1: `task generate`. No page changes. What tells the owner: CI, red.

## Surface

None: no process, permission, network, secret or dependency.

## Data and code

One deployment. The names of groups, media and the width stay in `cmd/generate`; `internal/css` names none (principle 12).

## Tests

Unit tests, on the machine of the user and in CI. No long test.

| Test | Confirms |
| --- | --- |
| `TestWriteGivesTheValuesOfEachMedium`, new: the literal, in two orders of the views | G1, Choices 2 to 4 and 6 |
| `TestWriteGivesOneValueToEveryContextThatAgrees`, new: no narrow, no section | Choice 3 |
| `TestWriteRefusesAValueWithNoForm`, new, 9 cases: the theme, a type, a name, a value on paper alone, one missing in narrow, a colour of narrow, no narrow, no width, a width that changes | G3 |
| `TestWriteRefusesWhatTheSheetCannotSay`: three messages change | G3 |
| `TestRunRefusesFaultsAndWritesNothing`: a weight in place of a size, which now has a form; five cases name the view | G3, Choice 1 |
| `TestGeneratedFilesAreInLine` | G2 |

**Faults seeded**: 38, one at a time, `source/faults.txt`. **37 caught, 1 missed**: the views taking the list of the sheet, since the two lists are equal until a group enters one file alone. With the lines of the space, or of the data, the same fault stops the generator (tried). Three more faults did not compile, and were written again before they counted.

**A check of the trial that this design drops**: the writer refused a list with a medium nobody has. The fault, `narow` for `narrow`, now passes the generator. `TestEveryMeasureOfThePageNamesTheMediaOfThePage`, in `source/space.diff`, catches it, and a medium missing from the list, and `media` misspelt (tried, three of three). It comes with the tokens.

**Against this design**: the independent design would read that list in the generator. The browser reads no value in increment 1, as none is there. The Go of `values.diff` and `data.diff` passes the linter of the repository; the drafts of the space, the type and the motion do not yet (a line of 101 characters, words to make constants, the shape of one test).

## Plan

**Increment 1**: `feat(armorer): teach the style sheet lengths, lines and a narrow window`. After the resolved views. Its draft is `source/values.diff`, over `084cb67b`, with `patch -p1` from `armorer/`.

1. `internal/css/values_test.go`, `css_test.go`, `cmd/generate/main_test.go`: the tests above. They fail.
2. `internal/css/values.go`, new; `css.go`: the fields `Narrow` and `Width`, `ErrForm` for `ErrColor`; `sheet.css.tmpl`: the blocks.
3. `cmd/generate/main.go`: a list for each file, with what each has today.
4. Docs: `.ai-docs/code/internal/css.md` (how a value is written, what is refused; its open point on "no colour" goes), `.ai-docs/code/cmd.md` (two lists), `.ai-docs/code/tokens.md` (the writer is built), `.ai-docs/code/tokens/tests.md` if a case moves, `.ai-docs/overview.md` (what `internal/css` writes), the Confirmation of ADRs 0120 and 0121.

**Increment 2**: `feat(armorer): add the tokens of space and shape`, the third of the signed plan, with these changes. Its lines of code are `source/space.diff`; its tokens are those of `source/tokens/` of that plan, but that `slide` and `cover` exist already and gain only their `space`.

- 17 tests of `tokens/` stop on it (tried): those the plan names but `TestTokensAreDescribedAndInsideSRGB`, `TestEveryRoleHasPair` and `TestSheetOrdersItsLayersAndPrefersLight`, and seven that came since: `TestChangelogNamesTheChoices`, `TestEveryViewOfTheDocumentIsRead`, `TestReadersOfTheViewsAreToldEachChoice`, `TestTheViewsOfTheTestsAreEveryChoice`, and the three of `TestViewsSchema…`. What the plan calls `TestEachFileTypesItsColors` is `TestEachFileTypesItsGroups` today. An 18th, `TestSetsAndModifiersAreDescribed`, stopped only because the trial gave the new sets no description: the increment writes it. The sample folder of `cmd/generate/main_test.go` gains `narrow` and a width.
- `narrow` enters the JSON of the views by itself, with the colours of `wide`: its schema and the sentence of `medium` take it (ADR 0117).
- New: the test of the media lists; the 13 names of the properties in the signed list, and not `window.*`; the browser reads every value on a screen at 1199 and 1200 px and while it prints, as `source/read_values.py` does.
- `README.md`: the values, `--page-names` on `:root, [data-context]`, the text size of `html`. `CHANGELOG.md`: the names and `narrow`.

**For the others**: `.ai-docs/code/tokens.md`, "The lines of each work". The type and the motion can start before increment 1 (`source/type-before-values.diff`, `source/motion-before-values.diff`); the data starts after it. Whichever of the type and the space ships first brings `narrow`.

## Rollout

1. Increment 1 takes effect at the merge, and nothing generated changes. Check, from `armorer/`: `task test:unit` and `task generate:check`. Back: revert it.
2. Increment 2 adds properties and changes none. A page made before it draws the same. Same checks. Back: revert it, as long as no other work has put tokens in `narrow`; from then on, fix forward.

## To decide

Asked on 2026-12-24 to the session `manager-sessioni-claude`, and decided by it on the user's delegation.

| Asked | Its cost, as told | Recommended | Answer |
| --- | --- | --- | --- |
| A slide and a cover in the style sheet now, or with the increment that draws the pieces | a step away from the signed plan, on this point | later | **later**: "a delay, not a waiver", with what the composition takes over written there |
| A third layer, `armorer.medium`, as the plan has | needed only if a product puts rules between two layers | no | **no** |
| The measures in the JSON now, or when a program reads them | to do before 1.0.0, as the schema is closed | later | **later**, among what comes before 1.0.0 |

No line of a skill is proposed.

## Independent design

One `Plan` subagent designed the same change without seeing this one. Its role let it write no file, so it ran neither Go nor the browser: it read, and computed the cascade in memory. It found the same faults of the trial (the PDF of a slide, Evidence inside Product, the narrow rule on A4) and made the same choice of layers, of sections and of `screen`.

| Choice | It chose | Here |
| --- | --- | --- |
| A slide and a cover | in the sheet, first, for colours alone | later: no page needs them, and the dark slide has no answer |
| The JSON | a length as `{"unit","value"}`, now | later: no reader |
| The list of media | read by a package of its own, before both files | a test: today no signed list leaves out a medium that is drawn |
| No value | `initial` | the same, for the later increment |
| `@property` | weighed, refused | **added** to Choice 6: it was not on the list |
| `rem` and the text size of `html` | a line in `README.md` | **added** to increment 2 |

## Independent critique

- Level: full, by "a one-way door". No critic ran here: the two of `/revisiona` read the design. ADRs 0120 and 0121 are marked `PENDING`.

## Sources

Read on 2026-12-24:

- The code at `330e21c1`, then `6e7612f1`; the branch of the views at `053cdab2`, then `084cb67b`; the reader of the motion, #268.
- The signed tokens and the trial, in the reports of 2026-12-24: the space, third round; the type; the data, third round; the motion, second round, with the curves of its first.
- W3C: CSS Conditional 5, 30 October 2025; Media Queries 4, 19 February 2026, 1.3 and 4.1; CSS Variables 1, 16 June 2022, 2.2 and 3; CSS Cascade 5, 13 January 2022.
- Chrome headless shell 159.0.8154.112, Go 1.27.5 and golangci-lint 2.16.0, as pinned. `source/read_values.py` reads the browser: `python3 read_values.py BROWSER SHEET TOKENS`.
- The Figma file, the same day: Brand Foundations and Color Specification. Nothing in it changes this design.

Not verified:

- A sheet of paper, a second browser, a reader with a larger text size.
- The changes to the tests that increment 2 asks: which ones stop was tried, not their new text.
- The fast checks on the code of the drafts, but for the linter of Go and the Go tests; those of `fonts/` need the repository.
