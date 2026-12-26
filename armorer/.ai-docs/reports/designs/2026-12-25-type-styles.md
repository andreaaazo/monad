<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the type styles, 2026-12-25

- Skill: `/progetta`
- Commit: `0bd82f3e`, in the worktree `type-style-sheet`. The three diffs start from there.
- Designs: increment 3, "The style sheet", of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`, signed by the user. Its "print of the canvases" is out: a slide and a cover wait for the increment that draws them (ADR 0121).

## Summary

- A page asks for a style of text with one class, `.type-body`, `.type-claim-3`: thirteen names, the whole style in each. `internal/css` writes them in `tokens/generated/armorer.css` from the tokens there today. The open fonts reach a page by a second file, `fonts/fonts.css`.
- A claim, a measured result in large type, is never taller than the lines that prove it, and is never cut: when it is wider than its column, it shrinks.
- Three pull requests: the faces (about 170 lines), the styles (about 760, and 268 generated), the claim beside its proof (about 620, and 42 generated).
- Level: full. It adds published names, a one-way door from 1.0.0.

## Goals

The problem: thirteen styles are data and no page can use them. `README.md` says "The style sheet and the JSON file do not hold the styles yet".

| Goal | Met when | Seen in the draft |
| --- | --- | --- |
| G1. One name gives a page a whole style | the browser gives each part of each class its token, in 12 combinations, two windows and two themes of the system | `TestBrowserGivesTheSignedColorsInEveryCombination` |
| G2. The style follows the window, paper and the context, nested too | the same test; the golden sheet | pass |
| G3. The text is legible on a filled button, in a highlight, in a section with its own theme, in forced colours | the ink of a class is that of the text around it | the same test, and `TestBrowserKeepsTheRulesOfTheReadmeInForcedColors` |
| G4. A claim is never taller than its proof, never cut, never over other text, and makes no page scroll | 3,240 claims on a screen, 432 on paper | `TestAClaimIsWholeAndNeverTallerThanItsProof` |
| G5. Before the fonts arrive, and where they are missing, lines break about where they did | the width of each substitute is measured | Choice 6; approximate |

The request as a hypothesis:

| Part | Holds | What the design does |
| --- | --- | --- |
| "for each role its properties and one class" (the system report) | the class does, the properties do not | classes alone, ADR 0133 |
| The formula of the trial, the height of the proof over 0.7 | no longer: ADR 0090 came after it | ADR 0134. The rule of the user, ADR 0101, is unchanged |
| 4.9 em as the widest value | no: measured with a word space since removed. "+1,234 MiB/s" is 5.30 em, "+1234 Mbit/s" 5.33 | 5.38, and only without `text-fit` |
| The substitutes at 101, 107, 102 and 116% | the browser gives other widths | 97, 105, 100 and 117% |

Figma was read first, as `CLAUDE.md` asks. It says how quiet Product and how dense Evidence are, and nothing on how a style reaches a page. Its pages on type stay closed (ADR 0029).

Questions, asked to the manager session, which answers on the user's delegation: "To decide".

## Non-goals

- Slides and covers (ADR 0121); the styles in the JSON file, increment 5; the check of the pages, increment 4.
- A component for the claim and its proof: nobody has designed it yet.
- `text-size-adjust`, for the text that a phone enlarges by itself: no phone was tried.
- Italic faces: no signed style has one.

## Choices

Drivers, in order: (1) nothing is lost in silence (principle 11); (2) the text stays legible in every place and at every size (`README.md`, "Design characteristics"); (3) the fewest names and the least code (principle 10).

### 1. What a page writes: one class for each style

ADR 0133 argues it. The runner-up is a class and a property for each part. Its strongest case is a pseudo-element, or HTML that others write; the ADR says what to do there. A real case that neither covers would prove the choice wrong, and a property added later is a minor version.

### 2. How a value that changes reaches the class

| Option | 1 · Nothing lost | 2 · Legible | 3 · Least |
| --- | --- | --- | --- |
| Status quo: the writer knows lengths, not styles | the styles are left out by name | no style | none |
| **The class written again in each medium, and inside `@scope` for a context** | yes | right in every nesting, tried both ways | 13 names |
| A property for each part, read by one class rule | yes | right in every nesting | about 65 names that a page sees |
| `[data-context="product"] .type-title` | no: Evidence inside Product takes the title of Product | wrong when nested | 13 names |

- `@scope` is a CSS rule that holds under the nearest element of a kind. Only the title needs it: 58 px in Product and Brand in a wide window, 30 elsewhere. A browser without it (Firefox before 146, Safari before 17.4) draws the title at 30 px, in the ink of the page.
- It wins on the third driver. Risk: a title with its own `data-context` takes the size of the context above; `README.md` says where to put the attribute, and no test holds that.
- Every rule stands in the layer of the context, as the lengths do (ADR 0121). The spacing is in em, so it follows a claim that shrinks. Each class breaks a word longer than its line: tried at 320 px with a German word of 68 letters.

### 3. The ink of a style

| Option | 1 · Nothing lost | 2 · Legible | 3 · Least |
| --- | --- | --- | --- |
| Status quo: a part names its ink | yes | yes | nothing new |
| Always written | yes | no: a label on a filled button takes the ink of the page | simplest |
| `color: inherit` on every class | yes | no: tried, `<section data-theme="dark" class="type-proof">` is dark on dark, and a strong word in a yellow `<mark>` is light on yellow | one line |
| **Written only where it is not the ink of the page** | yes: the browser test compares the ink of each class with its token | yes | a pass over the values |

The title is the only one whose ink changes with the context: there the class writes `inherit` or its own.

### 4. The size of a claim

ADR 0134 argues it. The drawing is `claims-in-product.png`, in the folder beside this report: Product at 1200 px, on the left as a signed step alone would draw it, in the middle the choice, on the right a browser without `text-fit`.

- The runner-up is one limit for every browser, with one mechanism less. It draws every four-line claim of Evidence at 98 px for the signed 138, "−51%" too.
- What went against the first draft of the choice, all found by its test:
  - with the claim as wide as its words, `text-fit` drew each fitting value 4.7% smaller: the claim now fills its column;
  - with a fifth of the column as the limit, "+1,234 MiB/s" left its column by up to 31 px and stood on its proof, 14 px away: the limit is 5.38;
  - with the reader's own spacing and no `text-fit`, one line covered the proof: there the claim breaks at its space;
  - `text-fit` does not shrink the space between letters. With the reader's own spacing "+1,234 MiB/s" in Product comes down to about the size of the text. It is whole and legible;
  - with letters fitted to the pixels, the default of the browser of the tests, one value of 36, "+1,234 MiB/s" at 138 px in Evidence, stands 9 px over the first line of its proof. The test draws without that fitting, as the design of the render command does.

### 5. The box around a claim

| Option | 1 · Nothing lost | 2 · Legible | 3 · Least |
| --- | --- | --- | --- |
| Status quo: no word on it | no: the claim takes its step beside any proof | no | none |
| **A rule of `README.md`, tried in the browser** | yes, for who copies it | yes | no public name |
| A class of the sheet, `.type-beside` | yes | yes | a name and a grid to keep, before the component exists |

The strongest case for the class is that pages would copy the numbers of the formula. They do not: 0.7 and 5.38 are in the classes, and the rule holds none. The component, once designed, takes the rule's place.

### 6. The faces

| Option | 1 · Nothing lost | 2 · Legible | 3 · Least |
| --- | --- | --- | --- |
| Status quo: `README.md` says "name it `Inter` in your `@font-face`" | no: a wrong weight or name shows a font of the machine | by hand | none |
| **`fonts/fonts.css`, by hand, with a second link** | a test holds each face, whole | yes | 63 lines |
| Inside `armorer.css`, generated | yes; one link | yes | a data file, its schema and a writer; a product that hosts its fonts cannot leave it out |

- Four files, the upright ones: Barlow 500, and Inter, Literata and JetBrains Mono with all their weights. The text is drawn at once in a substitute and changes when the font arrives (`font-display: swap`).
- A substitute is a font of the machine, drawn wider or narrower so that lines break about where they will. `"Barlow fallback"`, `"Inter fallback"`, `"JetBrains Mono fallback"` and `"Literata fallback"` enter the families in the tokens, after the name of the font.
- Measured on six texts in English, German and French, in Chrome headless shell 159.0.8154.112 without the fitting of letters to pixels, against Liberation Sans, Serif and Mono, which have the widths of Arial, Times New Roman and Courier New:

| Face | Width against its substitute | Written |
| --- | --- | --- |
| Barlow 500, 24 and 30 px | 97.3% | 97% |
| Inter 400, 18 and 16 px; Inter 500, 18 px | 104.7, 105.7; 105.9% | 105% |
| Inter 600, 18 px | 99.7% of the bold | none |
| Literata 400, 24 px | 116.7% | 117% |
| JetBrains Mono 400, 18 px | 100.0% | none |

- Confirmation: the list of the faces in `fonts/faces_test.go`. Risk: Arial itself was not on this machine.

## Conflicts

- The signed size against the whole value: the value wins (ADR 0134).
- Fewest names against every place: fewest names, since a name can come later and not leave.
- One link against freedom to host the fonts: two links.

## Pre-mortem

1. *A page of Product shipped claims of two sizes under one class.* `README.md` has a table of what each column holds, and the browser test reads that table. Increment 4 must refuse a claim that shrank. Until then nobody does.
2. *Chrome renamed `text-fit`, and claims got smaller.* `@supports` turns the limit on by itself. The test runs with the property off too, so that road is green today.
3. *A product put `.type-body` on `<html>`, and every distance grew by an eighth.* `README.md` says never there. No test can see it.

## Doors and blast radius

- **One-way, from 1.0.0:** the thirteen class names (ADR 0133). Nothing is released and no product links the sheet, so there is nothing to migrate or to back up. Its test before the release is the one that holds the names both ways. The user confirms the names before 1.0.0.
- **Two-way:** all the rest. The names of the substitutes are in the data; a page reads them only through a class.
- **To confirm by the user before 1.0.0:** in a browser without `text-fit` the sizes they signed (ADR 0096) are ceilings. In a wide window 138 px is drawn at 98 in Evidence and Brand, and 138 and 98 at 59 in Product; at 320 px, 58 at 53.
- Reached: who links `armorer.css`, today the tests alone. No colour and no length of it changes.

## Surface

None: two static files that a page links. The faces come from the folder beside them, never from the network of others.

## Data and code

One deployment. The styles, the families and their substitutes are data in `tokens/`. The names of Armorer that the writer needs, `type.code`, `type.strong` and `type.claim.`, with 0.7 and 5.38, are in `cmd/generate`; `internal/css` names no role (principle 12).

## Tests

All run on the machine of the user and in CI; the new ones in the browser take about a second. In the final draft 38 faults were seeded one at a time, 24 on the claims and 14 on the styles and the faces, each round with a copy without faults that stays green: all were caught.

| Test | Level | Holds |
| --- | --- | --- |
| `TestWriteGivesEachStyleAClass` | unit, `internal/css` | the form of a style in each medium and context; the floor of a claim; the two lines of a narrow window |
| `TestWriteRefusesAStyleWithNoForm`, `TestWriteRefusesAStyleThatAViewLacksOrATheme` | unit | an unknown member or value of `$extensions`, no ink, a size of zero, two units, a style that a view lacks or that a theme changes: each refused by name |
| `TestSheetHoldsAClassForEachStyleOfAPage` | unit, `tokens` | the names in the sheet, `README.md` and `CHANGELOG.md` |
| `TestSheetSetsNothingElse`, `TestReadmeRulesHoldUnderTheseConditionsAlone`, `TestTheWordsSayWhereAWideWindowStarts` | unit | their closed lists, made longer |
| `TestTheFacesAreTheseAlone` | unit, `fonts` | each face: file, weights, substitute |
| `TestBrowserGivesTheSignedColorsInEveryCombination`, with its twin in forced colours | browser | each part of each class against its token; code and strong inside another style |
| `TestAClaimIsWholeAndNeverTallerThanItsProof` | browser | six values, three classes, two to four lines, Evidence and Product, five windows and paper; at 100% and 200%, with the reader's own spacing; with and without `text-fit`; the table of `README.md` |

No test holds: the place of `data-context` and of `.type-body`, and a page that forgets the box.

## Plan

The diffs hold the code, the data and the tests, with the words of `README.md` that the tests read; the generated sheet is left out. Each step was run alone and is green. They apply from the root of the repository, in order, with `git apply armorer/.ai-docs/reports/designs/2026-12-25-type-styles/source/<file>`, then `task generate` in `armorer/`. **They are drafts:** the linter of the repository finds 116 points in them, 82 in the tests, mostly long functions and repeated words. `/implementa` closes them.

### 1. `feat(armorer): give a page the faces of the text`

About 170 lines. `1-faces.diff`.

- `fonts/fonts.css` and `fonts/faces_test.go`, new; `tokens/primitive.tokens.json`, the four substitutes; `tokens/type_test.go`, the signed families.
- Not in the diff: a test that each family of the primitives has its face and its substitute; in `README.md`, the second link in place of the advice on `@font-face`; `CHANGELOG.md`.
- Docs: `.ai-docs/code/fonts.md` ("Nothing reads the fonts yet but their tests"), `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/unheld.md` (the name of the files of Inter).

### 2. `feat(armorer): give each style of the text a class`

About 760 lines, and 268 generated. `2-styles.diff`.

- `internal/css/styles.go` and `styles_test.go`, new; `values.go`, `css.go`, `sheet.css.tmpl`; `cmd/generate/main.go`, where the sheet stops leaving out `type.`; the tests of the sheet and of the browser with their page; `README.md`, "Text in a web page"; `CHANGELOG.md`.
- Not in the diff: in `README.md`, that a part with its own ink sets `--color-text-display` too, for a claim or a title inside it; and that a claim is not yet measured on its proof.
- Docs: `.ai-docs/overview.md` (line 26 and two rows), `.ai-docs/code/internal/css.md` (what the sheet holds; a style as the example of `ErrForm`), `.ai-docs/code/cmd.md` (what is left out), `.ai-docs/code/tokens.md` ("No generated file holds the styles"), `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/tokens/unheld.md`, `.ai-docs/topics/design/type.md`.

### 3. `feat(armorer): keep a claim whole beside its proof`

About 620 lines, and 42 generated. `3-claims.diff`.

- `internal/css/styles.go`, `css.go`; `cmd/generate/main.go`, the two numbers; `tokens/claim_test.go`, `claims.html` and `claims.js`, new; `tokens/space_test.go`, which learns the window of 56 rem; `README.md`, "A result beside its proof"; `CHANGELOG.md`.
- Docs: `.ai-docs/code/internal/css.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/topics/design/type.md`.

**Other works:**

| Work | What was tried | What it does |
| --- | --- | --- |
| The render command, branch `worktree-render-browser` | its first diff under this whole draft: they merge with no conflict, and the tests of `tokens` and of `internal/browser` pass | its first pull request goes in before increment 2, as agreed with that session. `claim_test.go` then starts the browser through `internal/browser`, about 40 lines less |
| Increment 5, the styles in the JSON file | the line that leaves `type.` out of the views taken away: the command stops, "type.body … holds a value that is no color" | gives `internal/views` and its schema a form for a style. It shares one block of `cmd/generate/main.go` with increment 2 |
| Increment 4, the check of the pages | inferred | comes after increment 3 and after the render command. It refuses a claim that shrank to its column, a claim beside one line, and a claim without its box |

**Increments 4 and 5 can go together:** they share no file but `README.md` and `CHANGELOG.md`. Increment 5 needs nothing of this design and can start at once.

## Rollout

- Each increment reaches a page when the page takes the new files. Nothing is released, and Armorer has no product yet: old and new never stand together.
- After each: `task generate`, then `git diff --exit-code -- tokens/generated`, and `task test:unit`, in `armorer/`.
- To go back: revert the pull request, the last one first. The signal is a red browser test, or a colour or a length that moves in `tokens/generated/armorer.css`.

## To decide

Asked together on 2026-12-25; answered by the manager session on the user's delegation.

| Question | Recommended | Answer |
| --- | --- | --- |
| 1. The public names: classes alone, or classes and properties? One-way from 1.0.0 | classes alone | classes alone, thirteen and closed; the user confirms them before 1.0.0 |
| 2. The box around a claim: a rule of `README.md`, or a class? | the rule | the rule, tried in the browser, and it says when the box is needed |
| 3. A claim wider than its column in a wide window? | first: it leaves its column, and increment 4 refuses it. That was measured and cut the value, so: it shrinks to the column, with a limit where `text-fit` is missing | it shrinks. Conditions: no letter leaves the window, also at 200% and on paper; the limit has its own test; the signature on the sizes stays, and there they are ceilings |

The answer gave the numbers of a limit of a fifth, 105 and 64 px. The test then found that limit too large: they are 98 and 59.

### After the review, for increments 2 and 3

Added on 2026-12-25 by the run of increment 1. Decided by the manager session on the user's delegation, never signed by the user; the lines above stay as they were.

- **Names (increment 2):** the classes keep the words of the styles, which the user decided (ADRs 0093, 0096, 0097): `.type-claim-2`, `-3`, `-4` and `.type-name`, until the user says otherwise.
- **The limit without `text-fit` (increment 3) is 7.4,** where this design says 5.38 and its review 7.1. With the reader's own spacing "+1,234 MiB/s" is 7.29 em wide in the substitute of Barlow, and at 7.1 it covered the text around it. The sizes: 71 px for 74, 43 for 45, and 38 for 40 at 320 px (ADR 0134).
- The draft `3-claims.diff` of the review still has the old numbers, in three places: `widestClaim` in `cmd/generate/main.go`, the 7.1 of `wanted` in `tokens/claim_test.go`, and 74 and 45 px in `README.md`.

## Independent design

One `Plan` subagent designed the same change, without a browser.

| It chose | This design | Why |
| --- | --- | --- |
| properties `--type-<style>-<part>`, read by one class rule | classes and `@scope` | about 65 names less, for the same result in every nesting |
| `.type-beside`, a class for the box | a rule of `README.md` | Choice 5 |
| the faces in `armorer.css`, from a data file with a schema | `fonts/fonts.css` | Choice 6 |
| 0.7 and the widest value in `tokens/rules/claim.json` | in `cmd/generate` | one reader and two numbers: a file, a schema and its tests would serve nobody else (principle 10) |
| no `text-fit`, since two claims could take two sizes; a claim too wide is left to the check of the pages | `text-fit`, with the limit | it had not seen that the value is cut |
| the rule of `code` in `README.md` | in the sheet | a page cannot forget it |

Taken from it: the size of the proof as the floor, or a box with no height makes the claim vanish; the 28 rem of a proof in the whole narrow range; `.type-body` never on `<html>`; the true width of the longest values.

## Independent critique

- Level: full, because it adds published names, a one-way door.
- No subagent ran as critic: at this level the two critics of `/revisiona` read the design. ADRs 0133 and 0134 say `PENDING`.
- Plan: its options that were not on the list were `text-fit`, `font-size-adjust`, `@mixin`, `@container` and an attribute `data-type`. It chose otherwise on the six points above.

## Sources

- The tokens, the writer, the tests and `README.md` of Armorer at `0bd82f3e`; ADRs 0011, 0029, 0090, 0094 to 0102, 0121 to 0124; the system report and its trial; the Figma file, on 2026-12-25, read only.
- Chrome headless shell 159.0.8154.112, the browser that `mise.toml` pins, for every measure; Go 1.27.5; golangci-lint 2.15.0 with the settings of the repository.
- MDN browser-compat-data, branch `main`, read on 2026-12-25: `text-fit` in Chrome from 150, in no Firefox and no Safari, marked experimental; `@scope` from Chrome 118, Firefox 146, Safari 17.4; `text-box` from 133, 154, 18.2; the unit `cap` from 118, 97, 17.2; the units of a container from 105, 110, 16.
- Chromium 159.0.8154.112, `runtime_enabled_features.json5`: `CssTextFit`, "stable". CSS Text 5, editor's draft, "Text fitting: the 'text-fit' property".
- Not verified: Firefox and Safari, where nothing was drawn, the limit without `text-fit` included; Arial, Times New Roman and Courier New; a phone; a printed sheet; a screen reader.
- The drawings: `claims-in-product.png` and `page-evidence.png`, Evidence at 1440 px, in the folder beside this report.
