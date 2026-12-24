<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the space and shape foundations, third round, 2026-12-24

- Skill: /sistema-progetta
- Commit: `b5a435712f821f4c0f9ba3da506dd8229426d5c7`, in the worktree `.claude/worktrees/space-and-shape`.
- Answers: `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations-2.md`, findings 1 to 20. The second round is `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations-2.md`; what is not said again here stands as written there, or in the first.

## Summary

- The four distances, the seam, the square edges and the 16 tokens stand, with the same values. What changes is how things behave: a menu stays right after a scroll, a resize and at 200% of text, a dialog hides only the rows it touches, and what is pressed doubles its line.
- The checks now judge what a reader sees: each distance against its token, the size and ink of each text, overlaps, and what lies under a cover. They found six more faults in the design, one of which two rounds and two crits had missed: the figures of the cover were 56 px high where 158 were decided.
- Signed by the user on 2026-12-24, with its costs. All 20 findings are answered. One page of ten fails the audit, the cover: it is left to the composition. Level: full, that of the crit it answers; no critic ran in this run.

## Goals

Each finding, its answer, and how it is seen. In the pairs of images the second round is on the left, or above.

| Finding | Answer | Seen |
| --- | --- | --- |
| 1. A scroll with the menu open erases the first action | what is blank is counted at each frame in which the menu, the scroll or the window moved | `menu-scrolled.png`; 44 views after a scroll, a resize, End or a longer stay, 0 failed |
| 2. At 200% the menu leaves the window | it takes the side with more room, never passes it, and scrolls inside; its row comes into sight with it, after a resize too | `menu-text-200.png`; the last entry whole in the window at 320, 390, 844 and 1440 px, with real keys |
| 3. On a phone the dialog erases the page | it blanks the rows it touches, and is as wide as the list | `dialog-phone.png`, `dialog.png`, `dialog-dark.png`: 4 rows of 5 blank at 1440 px, 2 of 5 at 390 |
| 4. In forced colours the title behind a dialog looks live | it takes the grey of the system | `dialog-forced.png`; each text behind the dialog, 22 at 1440 px and 30 at 390, computes that grey. The same check names the title in the second round |
| 5. "More" does not say that its menu is open | it keeps `edge.active` while the menu is open | `menu.png`, `menu-dark.png`, `menu-forced.png` |
| 6. In forced colours the menu has sides of 4 px | the clear bar of an entry takes the ground of the system | `menu-forced.png` |
| 7. The first button tells hover and press by its ground alone | a line of 2 px inside its edge under the pointer, two when pressed | `states-light.png`, `states-dark.png`, `states-forced.png`, second row |
| 8. The first "Not this" gives a wrong reason | 28 px on both sides of the name | `distances.png` |
| 9. On paper four tenths of a sheet stay empty | a table may break, two rows at least on each side, its heading repeated | `print.png` |
| 10. The check of the menu's place cannot fail | taken out: the audit judges it, on `covered` | planted: `first-blank`, `invisible-first`, `row-left`, caught |
| 11. The audit passes faults a reader sees | ten judgments more, below; the 11 faults of the crit are on the planted list | 61 planted faults of 61, each caught by the judgment it was planted against |
| 12. The check of the tokens does not hold what the round added | the signed values written as they are, the type of each token, a closed set of media | 20 planted faults of 20, the six of the crit included |
| 13. Three allowances of `spacing` are not in the report | "What it lets pass" | there |
| 14. The second increment is not green | three increments tried on the default branch of today, each green | "Plan"; `results/go-tests.txt` |
| 15. The page of the distances | each distance names its token; a number stands outside its field; five edges, whole at both widths | `distances.png`, `distances-390.png` |
| 16. "Never the space under a title" is wrong | under a title the group decides: two lines over results, four over paragraphs in Literata | the page, and the description of `space.part` |
| 17. The CV pairs its text with "Zorzi" alone | the first line of the text stands on the baseline of "Andrea" | `cv.png` |
| 18. Two lists are made by the program that draws | the lists have a reader of their own, which shares no code with the drawing | a paragraph dropped from the drawing is named as missing on both pages: `results/dropped-paragraph.txt` |
| 19. A field hides the end of its value | the message counts for the reader: "it has 11 of 12 characters". What a field does with a long value is for its component | `dialog-phone.png`, third and fourth |
| 20. A pressed entry looks as a hovered one | two bars where the pointer has one | `states-*.png`, third row |

### Found in this run

By the new judgments, or on the way. Each is corrected and passes the audit; the first two have an image here:

| Fault, in the second round | Now |
| --- | --- |
| The figures of the cover are 56 px, not the 158 of the first round | 158 px (`cover.png`) |
| On a phone "Machine" stands 14 px over "Name", a group with a name of its own; the same in Evidence | `space.next`, 28 px (`settings-390.png`) |
| In the contributing guide a heading stands a line over its table, not half | `space.within` |
| A window made smaller leaves the open menu outside it | the row comes back into sight |
| What is blank follows the menu a frame late | the same frame |
| At 1024 px, with the reader's own spacing, a figure touches the edge of the window | it goes on to a second line |

One sentence of a token was false since the dialog took the width of the list: `page.measure` said that a dialog holds a whole measure; it holds 484 px of 512. The sentence is gone.

Asked in this run: the form of what is pressed, the sign-off, and a line of a skill. The answers are in "To decide and sign-offs". The Figma file was read again on 2026-12-24, the three frames this work uses: no pixel has changed since the reading of 2026-12-23.

## Non-goals

- **The composition of slides and covers.** Another work places them; from here they take the distances.
- **Components.** The fields, the buttons, the menu and the dialog are specimens. None is specified or signed.
- **The drawing of the icons.** The set signed on the default branch draws an error as a filled octagon; the specimens here keep the outlined one of before. `icon.gap` is the same.
- **Type, colours, motion, charts.** Each has its own work.

## Foundations

### What is pressed

A press told by a ground alone broke "a state is told by a form" (`.ai-docs/topics/design.md`). Four answers were tried side by side on five controls, in light, dark and forced colours:

| Option | Differs from the pointer without colour | Moves nothing | One rule for a button, an entry and a ring |
| --- | --- | --- | --- |
| The ground alone, the second round | no | yes | no |
| **The line doubles** (the user decided, ADR 0092) | yes | yes | yes |
| The line moves inside by 2 px | yes, by 2 px of place | yes | no: an entry has a single bar |
| The control turns over: its ink becomes its ground | yes | yes | no: an ordinary button pressed looks as the first button at rest |

- At rest 1 px, under the pointer 2 px, pressed two lines of 2 px with 2 px between them. It uses `edge.active` and `edge.gap`: no new token.
- The first button has no edge to double: it draws the same lines inside, in the ink of its words.
- The strongest case for the runner-up, the moved line: it is quieter, and one line stays one line. It would win if there were no menu.
- Its cost: a ring pressed, two thin circles, is near to a ring chosen, one thick circle. It lasts as long as the press.

### What covers

ADR 0091 decided it; this round makes it hold.

- **The blanks.** While something is open, its place, the scroll and the window are compared at each frame, and what is blank is counted again when one moved. The second round listened to the scroll and counted before the menu had moved.
- **The menu.** `position-try-order: most-height` gives the side with more room, and a greatest height keeps it there. When it opens, and when the window changes size, its row comes into sight, and to the foot of the window if the menu needs the room.
- **The dialog.** 540 px, the width of the list. At 390 px the title and the runs from "Disks" on stay.

Known and left as they are:

- At 1440 px the menu opens over its row, and "Unit of time" is blank.
- At 200% on a screen of 320 × 568 the menu shows a part of its entries, and one scrolls to the rest.
- An entry can stand cut at the edge of the menu until one scrolls.

## Colour

No role and no value changes. The pairs are now data, `source/src/pairs.json`, each with the least contrast it needs, its size and its use; the audit refuses an ink on a ground that is not there. 72 pairs, measured by Armorer's own Go (`internal/contrast`) in light, dark and Brand: 0 failed (`results/contrast.txt`). The new ones:

| Pair | Light | Dark | Brand | Needs |
| --- | --- | --- | --- | --- |
| `text.primary` and `border.control.hover` on `surface.pressed`, a button pressed | 91.0 | −96.4 | −96.4 | 70 |
| `text.inverse` on `action.primary.hover`, the line inside the first button | −101.1 | 85.6 | 85.6 | 70 |
| `text.inverse` on `action.primary.pressed`, its two lines | −95.3 | 78.3 | 78.3 | 70 |
| `text.secondary` on `surface.page`, the source of a slide at 36 px | 85.4 | −77.9 | −78.5 | 60 |

`text.disabled` behind a dialog still misses the 75 of a text to be read, in every theme, as both rounds said: it is content that does not answer now.

## Space, layout, shape and elevation

No distance and no width changes. What the fixes cost, measured on the pages before and now:

| Page | Before | Now |
| --- | --- | --- |
| Evidence at 390 px, height | 5714 px | 5728 px |
| Settings at 390 px, height | 1793 px | 1807 px |
| Contributing at 1440 px, height | 9314 px | 9300 px |
| Product, height and first action, at 1440 and 390 px | 1071 and 2333 px, y 823 and 2177 | the same |
| Evidence and the CV on paper | 4 sheets and 1 | the same |

On paper the last sheet of Evidence still ends with a third of it empty: it is the end of the document.

## Tokens

- **16 tokens, the same values, types and media.** `source/tokens/` holds them.
- **Four descriptions change**: `edge.active` and `edge.gap` say what is pressed; `space.part` says when it stands under a title; `page.measure` no longer speaks of a dialog.
- **A thing for the styles, not for the tokens**: `source/src/steps.json` says in 26 rows which token stands between two things, as "a field and what is wrong in it: `space.within`". It is what the audit reads, and the first draft of a rule for who builds a component.

## Patterns and guidelines

| Rule | Do | Not |
| --- | --- | --- |
| What is pressed doubles its line | two bars on an entry, two circles on a ring | a darker ground |
| What opened a cover keeps saying so | "More" at 2 px while its menu is open | a button as at rest beside its menu |
| Under a title the group decides | 56 px over results, 112 over paragraphs in Literata | one distance under every title |
| A message counts for the reader | "it has 11 of 12 characters" | "a commit has 12 characters", over a value cut by its field |

## Governance and doors

No new one-way door. The four descriptions sharpen meanings that no product reads yet. The doors of the two rounds before stand, with their plans.

## Pre-mortem

A year later the products copy around this part. Why:

1. **"The table of distances does not know my component."** Two things with no row are told by name, never passed in silence. A row is one line of data with its reason; a kind that needs many is a component to design here.
2. **"The double line flickers on a list of a hundred rows."** Only the row that is pressed draws it, and nothing moves. If a product shows it on a real device, the row can keep the form on its ring alone, as here.
3. **"Counting at each frame costs too much."** It runs only while something is open, and reads three places before it counts. The component measures it; the rule is what is seen, not how it is counted.

## Tests

### What the audit found

| List | Views | Failed |
| --- | --- | --- |
| `wide`: ten pages, 320 to 1920 px, A4 and canvases | 64 | 1: `cover` |
| `covers`: menu and dialog open | 14 | 0 |
| `after`: what opened, after a scroll, a resize, End, at 100 and 200% | 44 | 0 |
| `text200`: text at 200% | 32 | 0 |
| `spacing`: the reader's own spacing | 32 | 0 |
| `distances` | 10 | 0 |
| `natural`: words at the natural space | 64 | 1: `cover` |
| Planted faults | 61 | 61 caught |
| Walks with keys and clicks | 22 | 0 |
| Walks on planted faults | 5 | 5 caught |
| Controls at rest, under the pointer, pressed: six, in light, dark and forced colours | 18 | 0 |
| The same, on planted faults | 5 | 5 caught |

`cover` fails in both lists on two groups and one pair of texts:

- the two results stand 70 px from each other and 44 from "Monad" under them, 34.5 with the natural space of the words; the title over them stands 70 px away, as in the second round;
- the second figure stands 35 px from its own words and 44 from "Monad", 34.5 with that space;
- the two proofs are 140 px from line to line where 169.5 are asked.

Only the figures grew: every other thing stands where it stood. The second round had "Monad" as near, and its audit did not measure it. All three are for the composition of covers.

One run of the walks failed in this round, once: after Shift+Tab the menu closed and the focus stood for a frame on a choice still blank. The blanks are now counted in the same turn; three more runs of the 22 walks: 0 failed.

### What it judges now

| Judgment | Refuses |
| --- | --- |
| `steps` | a distance that is not the token its two things ask, too large as too small |
| `faults` | a face, a size, a weight or a line height outside the signed roles of the type |
| `pale` | an ink on a ground that is not a signed pair |
| `long` | a line over `page.measure` |
| `over`, `lost`, `margins` | texts one over the other, text cut by its box, text nearer than `page.margin` to the window |
| `backwards` | an order on the screen that is not the order of reading |
| `answers` | a dashed edge on what answers, a live one on what does not |
| `covered` | a cover out of the window or over something not blank; its row blank or out of sight; the focus out of sight |

- A planted fault counts only when the judgment it was planted against names it. A judgment with no planted fault makes the run fail.
- Three things failed on the way and were the checks, not the design: planted faults that the page put right before they were measured, one that no longer was a fault, and walks shot from a hidden tab. Each was corrected, and the faults that depend on time were run again ten times each: all caught.
- A page that draws no frames is refused: a hidden tab had given three false results of 40.

### What it lets pass, with its reason

The list of the second round stands in `source/src/allowed.json`, with the lines of what is pressed. More:

| Allowed | Reason |
| --- | --- |
| in `spacing`: a group with its inner gap once around it and not twice, distances that are no token, `steps`, declared values, line heights | the reader sets that spacing, and the page has to survive it, not to keep its rhythm |
| a claim fitted to one line, to one line less, or to its width | the first round fits it on purpose |
| in `after`: the row of the menu out of sight, when the reader scrolled it away | the reader's own movement |
| slides and covers, for `steps` | their composition places them |

### What no check reaches

- A link under the pointer or pressed has no form here, nor a box already ticked under the pointer. Both are for their components.
- What a field does with a value longer than itself.
- A finger, a screen reader, a real theme of forced colours, a second browser, a printer.

### In the project

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| The signed values, types and media of the tokens | unit, Go | CI and local | the scale; tried here, below |
| The media of `page.*`, and no value on a canvas | unit, Go | CI and local | ADR 0088; tried here |
| The generated style sheet, byte for byte | unit, Go | CI and local | one source; tried here |
| Contrast of each pair | unit, Go | CI and local | the edges and the inks |
| The audit, its planted faults, the walks and the forms | browser | CI | ADRs 0079, 0081, 0084 to 0092 |

For the owner: print the CV and an Evidence page; open the menu and the dialog with a screen reader, and with a finger.

## Plan

Each increment is a pull request, green and reverted alone. The first three were written and run on the default branch at `0179696`, with the two works it waits for: `source/plan/` holds the trial, `results/go-tests.txt` what it printed. It proves that the order holds; `/progetta` designs the code.

**Before it**: "one ink in print", which brings the modifier `medium` (`.ai-docs/decisions/` of the default branch, its ADR 0053), and the reader of the type, which brings `dimension` and `$extensions`. Whichever of the two ships second adapts `internal/css`: together, as they are, they do not compile.

1. **The reader learns a line.** `strokeStyle` by its eight names; its object form is refused by name. `internal/dtcg/tokens.go`, `value.go`, `read.go`, `read_test.go`, and `testdata/dtcg-2025.10.expected.json`, where 19 cases of the official suite change: 8 taken, 1 refused as a wrong value, 10 still not read. 5 files.
2. **The generator learns the lengths and the media.** `internal/css`, with a new file for the lengths and its test, and `cmd/generate`: a third layer, `armorer.medium`; a narrow window by `@media`, a canvas by `data-medium`, a sheet by `@media print`; `initial` where a token does not hold; `window.*` written in the rules and never as properties. `tokens/generated/armorer.css` does not change by a byte.
3. **The tokens.** `tokens/space.tokens.json`, `tokens/medium/{narrow,slide,cover}.tokens.json`, the lengths in `sheet` and in `tokens/context/product.tokens.json`, the resolver document, the enum of `tokens/contrast.schema.json`, `CHANGELOG.md`, the style sheet generated again, and `tokens/space_test.go`. These tests change, since they take only colours or name the three media of today:
   - in `tokens_test.go`: `TestTokensAreTheSignedOnes`, `TestTokensAreDescribedAndInsideSRGB`, `TestModifiersAreTheSignedOnes`, `TestRoleNamesFollowTheGrammar`, `TestChangelogNamesTheRoles`, `TestEachFileHoldsItsOwnKind`, `TestEachFileTypesItsColors`;
   - in `contrast_test.go`: `TestEveryRoleHasPair`, `TestContrastSchemaNamesTheChoicesOfTheDocument`;
   - in `schemas_test.go`: `TestOfficialSchemasTakeAnUnknownFlagOnlyBesideAReference`, which now skips what `$extensions` holds;
   - in `sheet_test.go`: `TestSheetHoldsTheRolesAlone`, `TestSheetSetsNothingElse`, `TestSheetOrdersItsLayersAndPrefersLight`.
4. **The audit in CI**, with its lists, its allowances, its planted faults, the keys, the forms and the print. It fails when it has nothing to judge. Not tried in Go: it is a browser suite, and `/progetta` chooses its form.

Six faults were planted in the trial of the third: a distance, a value of a slide, the style sheet changed by hand, a line with no such name, a medium nobody has, and a canvas that answers 0. All six fail at least one test. The generated values were read in the browser at 390, 1199, 1200 and 1440 px, and in a slide and a cover inside a page: right in each.

Two choices of the trial are left to `/progetta`: `@media` rather than a container for the narrow window, and `initial` as the way to have no value.

The rounds of the type and the composition take from here what the second round named.

## To decide and sign-offs

| To decide | Recommended | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| The form of what is pressed, told that a pressed ring is near to a chosen one | the line doubles | that (ADR 0092) |
| **Sign-off of the foundations, third round**, told its costs: the cover, "Unit of time" blank under the menu, the menu that scrolls at 200%, and what is left to the components | sign | signed |
| A line in "Role and bar" of `/direzione-critica`, after "Fidelity": "In a design too, the size, weight and ink of each text are read back from its renders and compared with the roles it declares." It would have caught the figures of the cover in the first crit. No case of an evaluation stands beside it: the project has no component to render yet | add it | added |

## Independent critique

- Level: full. No critic ran in this run. The two crits of this design are held, and there is no third: `/direzione-critica` reads these fixes in what is built. PENDING.

## Sources

- The two crits and the two rounds, by the paths above; the signed brief and the route; ADRs 0031 and 0079 to 0091.
- The default branch at `0179696`: the foundations of the icons, one ink in print, `internal/css`. Its ADRs 0033 to 0054 took the numbers this work was written with, 0033 to 0046, which are now 0079 to 0092. The type foundations on `worktree-type-foundations-landscape` at `8640ecf`.
- The Design Tokens modules 2025.10 and their official suite, as stored on the default branch.
- Figma, Main, read on 2026-12-24: the three frames of the first round.
- Content: the benchmarks of `../monados` and `../CONTRIBUTING.md`, as in the second round.
- Renders: Chromium 159.0.8154.58 without a window, by `source/src/shoot.mjs`; ImageMagick and Poppler for the sheets. Tests: Go 1.27.5. `source/README.md` says how to run them again.

Not verified: a sheet of paper; a screen reader; a finger; a real theme of forced colours, emulated here; a second browser; the displays of the owner; the fourth increment.
