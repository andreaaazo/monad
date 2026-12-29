<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the type classes, 2026-12-29

- Skill: `/implementa`
- Commit: over `135af8ae`, in the worktree `type-classes`; the change is the one commit that brings this report.
- Answers: increment 2, the classes, of `.ai-docs/reports/designs/2026-12-25-type-styles.md`, with findings 5, 6, 9 and 10 of its review, `.ai-docs/reports/reviews/2026-12-25-design-type-styles.md`, "ready with fixes", and finding 7 of `.ai-docs/reports/reviews/2026-12-25-type-faces.md`, both links in the section for a reader.

Words used here. *A class*: `.type-body`, the name by which a page asks for a whole style of text. *A fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*. *The draft*: `2-styles.diff` of the review.

## Agreed

- Increment 2 of the design, "give each style of the text a class", from the corrected draft.
- Level: full. The thirteen names are a one-way door from 1.0.0, and the run makes the fixes of a review at the full level.
- Started by the session `manager-sessioni-claude`, on the user's delegation. The run stopped twice, for the Figma file, which was not connected, and for a restart of the computer. After the restart each file was compared with a copy made before: none was lost, cut or left with a fault in it.
- Asked of the manager session, which answered on the user's delegation on 2026-12-27:

| Question | Recommended | Answer |
| --- | --- | --- |
| Does the reading of Figma of 2026-12-25 do for this run? | yes | **No: `CLAUDE.md` asks to stop.** Read again, whole, on 2026-12-29 |
| Finding 5 gave `README.md` the words of each style; ADR 0141, which came after, gives a rule one home | the names in `README.md`, and a link to `tokens/type.tokens.json` for the words | the same |
| Where does the section go, with `docs/web.md` not there yet? | `README.md`, after "Fonts in a web page" | the same: increment 1b of the usage rules moves it |

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. Each style of a page has a class, which follows the window, paper and the nearest context | `internal/css/styles.go`, `values.go`, `css.go`, `sheet.css.tmpl`; `cmd/generate/main.go`; `tokens/generated/armorer.css` | one-way from 1.0.0: the thirteen names | `TestWriteGivesEachStyleAClass`, `TestBrowserGivesTheSignedColorsInEveryCombination`, `TestEachStyleOfAPageHasAClass` |
| 2 | Done. A style that the sheet cannot say is refused by name | `internal/css/styles.go` | two-way | `TestWriteRefusesAStyleWithNoForm`, `…ItCannotReadOrName`, `…ThatAViewLacksOrThatFollowsTheTheme` |
| 3 | Done, findings 6, 7, 9 and 10. How a page uses them: both links, one class for each element, a `::before`, a part with an ink of its own, a claim that nothing measures yet | `README.md`, `CHANGELOG.md` | two-way | `TestReadmeLinksBothFilesOfAText`, `TestReadmeCallsALargeTextOneOverTheSameSize`, `TestReadersOfTheStylesAreToldTheirNumbers`, `TestReadmeSaysWhatAClassTakesInsideAnother`, `TestReadersAreToldWhereATitleIsLarger` |
| 4 | Done, finding 5, in another way: `README.md` has no second text of the words of a style. The likeliest misuse of `type.name` (finding 6) is in its description, by ADR 0141 | `tokens/type.tokens.json`, `tokens/medium/` | two-way | `TestStylesMeanTheSameInEveryView`; the words, read |
| 5 | Done. The docs of each path | `.ai-docs/`: the overview, `code/`, `topics/design/type.md` | none | read against the code |
| 6 | Nothing to do. The limit of a claim, 7.1 to 7.4 | ADR 0134, `.ai-docs/topics/design/type.md` | none | on the default branch both already say 7.4, and 71, 43 and 38 px |

The door of point 1: nothing is released and no page links the sheet, so there is nothing to migrate or to back up. The test before the release is `TestEachStyleOfAPageHasAClass`, both ways. The user confirms the names before 1.0.0, with the two choices of ADR 0133.

**What differs from the draft:**

- **A class was not whole inside another class.** In a table with `.type-data` the caption, the headers and the text took its tabular figures; a label in a `.type-code` lost the ligatures of Inter; a `.type-voice` in a title was balanced. Of a class inside another, the design and its critics had tried `.type-code` and `.type-strong` alone. Now each class writes every part, and the browser test draws each inside a text that sets every inherited part otherwise.
- A `.type-strong` inside another class takes its figures too, so that a strong number stays in its column.
- `text-wrap-style` in the place of `text-wrap`, which made a title on a `<pre>` lose its line ends.
- **Found and not closed in the code:** a title with a `data-theme` of its own is dark on dark. `README.md` asks for the attribute on the page or on a section, as "Colours in a web page" already does, and `.ai-docs/code/internal/css.md` says why.
- Shorter code, a line of 0 or less refused, and the points of the linter closed.

**Each new test was seen to fail:** `source/reverts.txt` has each file put back alone as it was, and each rule of place broken alone in the sheet. Two tests came after it: `TestReadmeCallsALargeTextOneOverTheSameSize` fails with 37 px for 36, and `TestReadmeSaysWhatAClassTakesInsideAnother` with M2 and M5 below.

## Mutation trial

A subagent with an empty context, in its own copy, with the faults of the author unread. **Six faults, one seen, five survived. The five are accepted, and closed here.** The brief and the reply, word for word: `trial.md`, in the folder beside this report.

| # | Fault | Now |
| --- | --- | --- |
| M1 | a `.type-code` inside a `.type-strong` takes nothing from it, as `README.md` advises to write one | caught in the browser: that case is in the page |
| M2 | a `.type-strong` loses the spacing of the text around it | caught in the browser, in a title, and by `TestReadmeSaysWhatAClassTakesInsideAnother`, which is new |
| M3 | the ink of the page written as `inherit`: a class on the element that has a `data-theme` is dark on dark | caught in the browser: that case is in the page. Before, the literal of `internal/css` alone saw it |
| M4 | the title taken out of `narrow.tokens.json`, where it looks like a copy | seen from the start, by four tests |
| M5 | one nested case taken out of the browser test, and then the figures of a `.type-strong` | the second is caught by the test of `README.md` too, with no browser |
| M6 | `README.md` gives the larger title to every window | caught by `TestReadersAreToldWhereATitleIsLarger`, which reads that sentence too |

The reply names one more, what the two classes take, swapped in `README.md`: caught by the test of M2. All but M4 were seeded again here, from a copy that is green with no fault.

Faults seeded here, each alone in a copy, from the difference:

| Where | Faults | Caught | Do not build | Survive |
| --- | --- | --- | --- | --- |
| the code, `source/faults.txt` | 325 | 204 | 116 | 5, none of which changes what the code does |
| the names, links and numbers of `README.md` and `CHANGELOG.md`, `source/words.txt` | 81 | 67 | – | 14: the names of HTML elements and of CSS, and the two versions of a browser |
| the values of the classes in the generated sheet, `source/values.py` | 201 | 201 | – | 0 |

- The five of the code: a limit on a length of one byte, the tail of a message of the library of JSON, an empty item in a list, a `default:` that the linter asks for, and -2 for -1 where any number under 0 means the same.
- The 14 of the words are in `.ai-docs/code/tokens/unheld.md`, and `/revisiona` reads them.
- The first round found a branch that nothing could reach, now gone, and a limit with no value near it.
- **One round was wrong and was made again.** `TestReadmeLinksToWhatIsThere` was red in the copy with no fault, since a link of `README.md` leaves the folder: it hid the 14. The script now stops when its copy is not green.

**The old check and the new one:** the writer refused every style. It now refuses the ones it cannot say, and a style in a group of another name, which has no `type.` in front, is seen by `TestEachStyleOfAPageHasAClass`.

## Surface

None: one static file, which a page links.

## Rollout

- It reaches a page with the merge, when the page takes the new `armorer.css` and links `fonts/fonts.css`. Nothing is released and no product reads it: old and new never stand together. No line of the sheet that was there changed.
- After it, from `armorer/`: `task generate:check` shows no difference, and `task test:unit` is green.
- The signal to go back: CI red on the default branch, or a colour or a length that moves in `tokens/generated/armorer.css`.

## Checks

- **The fast checks of "Commands", on the whole repository:** green, the new files among them: formats, lints, licences and the generated files.
- **The unit tests of Armorer,** `task test:unit`: green, fourteen packages, the three that open the browser among them; `tokens/` takes 25 s.
- `lint:commits` on the whole history: green, with this commit.
- Only CI shows: the unit tests of every module of the repository together, and the long tests of the others. Nothing of this change waits for a long test.

## Verified

- **What is seen, looked at one by one,** on one page written as `README.md` says, in the folder beside this report: `evidence-before.png` with the sheet of before; after it, `evidence-after.png`, `product-dark-after.png`, `evidence-narrow-after.png` at 390 px, and `evidence-paper-after.png`, the first sheet as a reader prints it who changes nothing. The figures line up in the cells alone, a label and a strong word take the ink of their button, highlight and section, and a title is large in Product alone, with Evidence inside it small again. The highlight that prints pale is the page's own: it does not ask for its ground, as "On paper" says to.
- They were drawn by the pinned browser, through `internal/browser` with one method more, in a copy. The page is `source/page.html`.
- The sources of `text-wrap-style`, `text-box`, `@scope`, and what a scope does with its own root.
- The Figma file, read only: Brand Foundations and the five cards of Color Specification. As on 2026-12-25, nothing there says how a style reaches a page.

Not verified:

- Firefox and Safari, where nothing was drawn; a screen reader; a printed sheet; a phone.
- Italic: a class sets no `font-style`, so an `<address>` or a `<cite>` keeps the slant of the browser, which is an imitation. No signed style speaks of it.

## Way back

`git revert` of the commit, alone: no page reads the classes.

## Independent critique

- Level: full, because the thirteen names are a one-way door from 1.0.0.
- No critic ran here: at this level the two of `/revisiona` read the change. What is seen goes to `/direzione-critica` first.
- Trials: M1 to M6, above. Count M: 6 faults, 5 survived, 5 accepted, all now caught. Cost: 164,341 tokens; its ten runs took 4.9 minutes.

## Sources

- The design with its review and drafts; ADRs 0011, 0083, 0090, 0101, 0102, 0120, 0123, 0133, 0134, 0135 and 0141; the principles and the checklist.
- MDN browser-compat-data, branch `main` at `ce49519efbe8`, on 2026-12-29: `text-wrap-style` in Chrome from 130, Firefox 124, Safari 17.5; `text-box` from 133, 154, 18.2; `@scope` from 118, 146, 17.4, with two limits in Safari 26, inside a shadow tree and on a field.
- CSS Cascade 6, `css-cascade-6/Overview.bs`, branch `main` of `w3c/csswg-drafts`, on 2026-12-29: "Scoped Style Rules" and the order by proximity.
- Tools, as pinned: Go 1.27.5, golangci-lint 2.16.0, Chrome headless shell 159.0.8154.112. `pdftoppm` of the machine, for the drawing of the sheet.
