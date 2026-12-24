<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the data step role, 2026-12-24

- Skill: /progetta
- Commit: `51e2abc`, in the worktree `.claude/worktrees/data-language`. Its code is old, so the code read here is `origin/main` at `5564b69`, joined in a scratch copy with three works that land first: `1838a50` (the colour of the line that marks a change), `555c05a` (the order of the roles) and `7719bdf` (one ink in print).
- Designs: increment 1 of `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`, called "the foundations" here.
- Decision: ADR 0035 of this worktree, by the user. It takes another number at the delivery.

## Summary

- The colour roles get `color.data.step`, the ink of the line that shows a difference that holds. The name and the values are the ones the user signed: the ink of the text, by a name of its own.
- It lives in `tokens/theme/`, with its rule in `tokens/contrast.json`, and the style sheet is generated again. The plan of the foundations named three files; it takes seven, and five docs.
- One small pull request, about 24 lines, after the documents of the data. Level: full, because it adds a published token.

## Goals

Terms. A *role* is a token, a named value kept as data, that says what a colour is for. A *run* is one execution of a measurement, drawn as a thick level line. A *level* is what stands for a group of runs, its median or its mean. The *step* is the thin line from one level to another. *Lc* is lightness contrast: above 0 for dark on light, below 0 for light on dark, and what is no text needs 45. The *style sheet* is `tokens/generated/armorer.css`, one CSS property for each role.

The problem: the signed drawings already ask for `color.data.step`, on a page and on a canvas (a slide, a cover, a composed A4 sheet), and no token has that name. Each source writes the value by hand.

| Goal | Met when |
| --- | --- |
| G1. The step has its role, with the signed values in every view | `TestTokensAreTheSignedOnes`; `TestBrowserGivesTheSignedColorsInEveryCombination`, on a page |
| G2. It keeps at least Lc 45 where data is drawn, on the page and on the raised surface | `TestPairsHold`, and the values by `TestPairsAreTheSignedOnes` |
| G3. It stays stronger than the runs it joins | `TestRolesKeepTheOrderTheirDescriptionsSay`, with one new line |
| G4. Its words cover each mark the signed drawings make with it | the review, against ADR 0035 |
| G5. A product learns of the name | `TestChangelogNamesTheRoles` |

The request, part by part:

| Part | Holds | What the design does |
| --- | --- | --- |
| The name and the value are chosen here, after reading the line that marks a change | no: the user signed both in ADR 0035. The two roles have the same colours and different meanings, and nothing asks two roles to differ | keeps them |
| The new colour respects `tokens/constraints.json` | yes, and today that proves little: the file names neither the step nor its runs, `color.data.series` | all its gaps hold; Choice 4 |
| "Waits for: nothing" | in part: the code needs no other work, but the works below move the same counts | "Rollout" |
| Three files; tests "contrast, schemas" | no: the style sheet, two tables of the tests and the changelog are missing | "Plan" |
| The words of the role, in the first round of the foundations | no, in three places: Choice 2 | new words |

Asked of the session `manager-sessioni-claude`, to which the user delegated the answers. They are in "To decide".

## Non-goals

- **The thickness of the step and every other measure:** increment 2 of the foundations.
- **The drawings:** increments 4 to 7. Nothing on a page changes now, so there is no render and no crit.
- **The colour of a level on a canvas:** the signed canvases draw each level in `color.border.structure`, and a page draws in the colour of the step the level that no run holds. Both are signed. Increment 5 meets it.
- **`$deprecated` in the reader:** ADR 0023 asks for it before the first product.

## Choices

Drivers, in order of weight: 1. a fault is caught early and named (principles 3 and 11); 2. one source for each fact (principle 9); 3. essential only (principle 10); 4. the patterns that exist (principle 13). The name, the values and the drawings are the user's: a constraint.

### Choice 1: where the value comes from

| Option | Fault caught | One source | Essential | Pattern |
| --- | --- | --- | --- | --- |
| An alias of a primitive in each theme: `neutral.20`, `neutral.95` (chosen) | yes: the two signed tables and the browser | yes | yes | as every other role |
| An alias of `color.text.primary` | refused by `TestTokensAreTheSignedOnes` | ties two uses that ADR 0035 parts | yes | no role does it |
| An alias of `color.mark.change` | refused by the same test | ties the step to a line that "passes, and is gone" | yes | no role does it |
| A value of its own in `context/brand.tokens.json` | refused by the same test | a copy: Brand takes dark already | no | only for what Brand changes |
| Status quo: no role | nothing to catch | each drawing writes the value | yes | |

All but the last tried on the copy. The strongest case is for the alias of the text: one ink that never drifts. It loses because the role exists so that the ink of the words can change alone. Both neutrals exist, so `neutral.tokens.json` does not change.

### Choice 2: the words of the role

The words of the first round: "The step that joins the medians of two groups when their difference holds, and the short one that stops at what the rule asked: the ink of the text, by a name of its own." The second and the third round never repeated them. They fail today in three places:

- a level may be a mean: the contract of a result, signed since, says so;
- "the ink of the text" would be false the day that ink changes, and that day is the reason for the role;
- they leave out a mark. On a page a level that no run holds has a line in this colour: `source/src/data.css` of the foundations, `.d-level::before`, and `source/src/check.js` demands it.

| Option | True today | True after a change | Essential |
| --- | --- | --- | --- |
| "The step from one level to another where the difference holds, the short one that stops at what the rule asks, and the line of a level that no run holds. A level is the median or the mean of a group." (chosen) | yes | yes: it names no other role | two sentences |
| The words of the first round, the status quo | no | no | one sentence |
| The step alone, and another colour for the line of a level | only if a signed drawing changes | yes | one sentence |

- The strongest case for the third: one role, one use. It loses because it changes what the user signed.
- Risk: a product takes the role for any strong line. Its words name three marks of the data and no other. Only the review of that product sees it.
- **The name and the words are a one-way door from 1.0.0. Until then both can still change,** with a line in the changelog.

### Choice 3: the grounds of its rule

| Option | Fault caught | Essential | Pattern |
| --- | --- | --- | --- |
| Page and raised, every view, `nontext` (chosen) | yes | yes | the grounds of the five series |
| Pressed too, as `color.mark.change` | one more ground | no: no component of the data takes a touch, and its runs are not measured there either | |
| The step on a run | it would fail: Lc −11.1 in light, 41.9 in dark | no | no rule puts a mark on a mark but the node on its ring |
| Status quo: no rule | `TestEveryRoleHasPair` refuses it | | |

The strongest case for pressed: a row of a results table may one day be pressed. It would read Lc 91.0, −96.4 and −96.4, so nothing would fail. It loses until a component asks for it, and then the runs need it in the same change. The step on a run is a risk the foundations accepted: weight, place and direction tell them apart.

### Choice 4: what keeps the step from melting into its runs

Today the step is stronger than a run by Lc 14.5 in light and 46.9 in dark, on the page. The first round rejected runs in the ink of the step because "the step melts into them". The words of `color.data.series` already say "quieter than the ink of the result", and a test reads that with the ink of the text alone.

| Option | Fault caught | Essential | A number someone looked at |
| --- | --- | --- | --- |
| One line in `TestRolesKeepTheOrderTheirDescriptionsSay`: the step is farther from the page than a run (chosen) | the step as weak as a run, or weaker, in each theme | one line | needs none |
| A gap in `constraints.json`, at least Lc 14 | that, and a step that comes near: 0.02 of lightness is refused | a group, a signed row, a seeded fault | no |
| The same at Lc 10, the number of the texts | that, and a step at a lightness of 0.30 or more | the same | no: it was signed for words |
| Status quo: no guard | a step as weak as its runs, signed in every table, passes every test: tried | nothing | |

- Why it wins: the foundations say the two are told apart "by weight, place and direction, never by contrast". A least gap would be a number that nobody measured.
- The strongest case for 14: the constraints were made for this, each just under its signed value (ADR 0024). It would win if a render showed at which distance the step melts.
- **Its limit:** a step at `neutral.38` in light, only Lc 3.1 over its runs and signed in every table, passes every test: tried. "Plan" writes it in the list of what no test holds.

### Choice 5: the changelog

The name joins the "data" list of "Added" (chosen, as every role), against a line of its own with the meaning, which the other names do not have. Nothing goes under "Changed": no name, value or meaning of today changes.

### Choice 6: one pull request or more

| Option | Reverted alone | One idea to review |
| --- | --- | --- |
| The documents of the data with this design, then the colour (chosen) | yes | yes |
| All in one | no: undoing the colour takes the ADRs away too | no |
| The colour first: the composition waits for it too | yes | yes, but its ADR would not be on the default branch |

## Conflicts

- **A fault caught against essential:** a least gap catches more. Essential wins, since nobody can say today which number is right; the limit is written where the tests are described.
- **One source against a fault caught:** the values stand in the data and in the signed tables. The tables win, as everywhere in `tokens/`: they are the witness.

## Pre-mortem

Six months later this was undone. The three likeliest reasons:

1. **The words forbade a mark the drawings make,** and increment 4 had to change a published meaning. It held: the line of a level was in no report. Changed for it: Choice 2.
2. **The step melted into its runs after somebody moved a grey.** It holds in part: the order is tested, the distance is not. Changed for it: Choice 4, and its limit in the docs.
3. **The counts of the docs were false after five merges.** It held: three works before this one move the same numbers. Changed for it: "Plan" gives each as a difference too, and `task generate` is the last step before the checks.

## Doors and blast radius

| Choice | Door | Why |
| --- | --- | --- |
| The names `color.data.step` and `--color-data-step`, and the words | one-way from 1.0.0; today they can still change | a published interface |
| The rule, the signed rows, the order, the changelog | two-way | a revert |

- **Migration plan:** no product uses Armorer. Until 1.0.0 a rename is a line under "Removed", one under "Added", and `task generate` (ADR 0011). From then on the old name stays as an alias marked `$deprecated` for one major version. **The reader refuses `$deprecated` today:** ADR 0023 plans it before the first product.
- **Backup:** none needed, no data is kept.
- **Test before the release:** the signed tables and the browser.
- **Approval:** the name and the values by the user, ADR 0035; the words by the session, on the user's delegation.
- **Blast radius:** no deployment reads the tokens. When it is wrong, the unit tests of `armorer/` stop the pull request.

## Surface

None.

## Data and code

None: no deployment. The role is data; the only lines of Go are in the tests.

## Tests

No new test: those that exist take the new rows, and one takes a new pair. All are unit tests, run on the machine of the user and in CI by `task test:unit`, the browser too.

| Fault seeded, one at a time | What fails |
| --- | --- |
| role missing in one theme | `task generate` refuses, "other tokens than the rest"; `TestRolesMeanTheSameInBothThemes` and more |
| role missing in both | `TestTokensAreTheSignedOnes`, `TestChangelogNamesTheRoles` and more |
| light or dark on another step; the two swapped; another value in Brand; violet | `TestTokensAreTheSignedOnes`, `TestPairsAreTheSignedOnes`, the browser |
| alias of the ink of the text, or of the line that marks a change | `TestTokensAreTheSignedOnes` |
| no words; other words in one theme | `TestTokensAreDescribedAndInsideSRGB`; `TestRolesMeanTheSameInBothThemes` |
| rule missing, for light alone, without raised, or with pressed and no row | `TestPairsAreTheSignedOnes` |
| rule and rows missing | `TestEveryRoleHasPair` |
| rule twice, as a text, or on no ground | `TestPairsHold` and more |
| reason empty or left out | `TestContrastSchemaTakesTheRules` |
| a signed row off by 0.1, or a least of 44 | `TestPairsAreTheSignedOnes` |
| no row in the table of the colours | `TestTokensAreTheSignedOnes`, `TestSheetHoldsTheRolesAlone` |
| not in the changelog, under "Removed", or misspelt there | `TestChangelogNamesTheRoles` |
| sheet not generated again, or edited by hand | `TestGeneratedFilesAreInLine`, the browser |
| as weak as a run in light, or in dark, signed in every table | `TestRolesKeepTheOrderTheirDescriptionsSay` alone |

37 faults and a control with none: 32 are caught. **Five pass every test, and are for the review:**

- other words in both themes;
- a reason that says nothing;
- raised taken away from the rule together with its signed row;
- the step just stronger than a run, signed in every table: Choice 4;
- the step as weak as a run, with the new line of the order taken out: it shows that no other test holds G3.

`source/faults.txt` has what each one gave. It was made from the joined copy with the change, an empty folder, and a program that runs a command with the pinned Go and browser:

```sh
/usr/bin/python3 -I faults.py <the copy> <an empty folder> <the program>
```

Of the copy, `armorer/` alone is enough. The package `fonts` is left out, since its tests need the whole repository: they passed on the whole copy. Two first rounds were thrown away: in one the `fonts` tests failed on every fault, which the control showed; in the other the rows signed for `neutral.38` were wrong by 0.1, and hid that it passes.

### The expected values

They never come from the Go code that they check. The two rows are those already signed for `color.text.primary`, the same colours on the same grounds, and they were worked out again in Python with the program of `.ai-docs/reports/designs/2026-12-24-change-mark-role.md`:

| On | Light | Dark | Brand |
| --- | --- | --- | --- |
| page | 96.83 | −96.04 | −96.71 |
| raised | 102.77 | −94.68 | −94.68 |
| a run, on the page, for the distance | 82.33 | −49.14 | −49.81 |

At one decimal, the foundations give the same six values, and the signed composition of the canvases the same three on the page.

### The other works laid over it

| Work | With this change |
| --- | --- |
| `origin/main` alone; `1838a50`, `555c05a` and `7719bdf`, each alone | every test passes |
| `origin/main` and the three together, the order of the delivery | every test passes; all the gaps of `constraints.json` hold |
| `8382a8a`, the resolved views in JSON, still open | every test passes; `task generate` also writes the step in `generated/armorer.views.json` |

Their code merges with no conflict; two docs do, `.ai-docs/code/tokens.md` and `.ai-docs/topics/design.md`, and one skill, `implementa`.

## Plan

One increment, in a new worktree made from the default branch once the documents of the data are there. Title: `feat(armorer): add the colour of the step`.

`source/step.diff` holds points 1 to 6. On the joined copy `git apply --unidiff-zero` takes it, from the root of the monorepo. It has no lines of context, so on any other base use the texts below.

1. **`tokens/theme/light.tokens.json` and `dark.tokens.json`,** in `data`, after the group `series`; in dark the value is `{primitive.neutral.95}`:

   ```json
   "step": {
     "$description": "The step from one level to another where the difference holds, the short one that stops at what the rule asks, and the line of a level that no run holds. A level is the median or the mean of a group.",
     "$value": "{primitive.neutral.20}"
   }
   ```

2. **`tokens/contrast.json`,** after the rule of `color.data.series.4`:

   ```json
   {
     "on": [
       "color.surface.page",
       "color.surface.raised"
     ],
     "token": "color.data.step",
     "use": "nontext",
     "why": "The step and the line of a level, against the page and a figure plate."
   }
   ```

3. **`tokens/tokens_test.go`.** In `signedRoles`, after `color.data.series.4`; and in `TestRolesKeepTheOrderTheirDescriptionsSay`, after the pair of the ink of the text:

   ```go
   "color.data.step":                  {light: "neutral.20", dark: "neutral.95"},

   {"data.step", "data.series.$root"},
   ```

4. **`tokens/contrast_test.go`,** at the end of `signedPairs`:

   ```go
   {"data.step", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
   {"data.step", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
   ```

5. **`CHANGELOG.md`:** `color.data.step` at the end of the "data" list of "Added".
6. **`task generate`:** `tokens/generated/armorer.css` gets two lines, one in the theme and one in Brand; and `armorer.views.json`, if it is there.
7. **The docs.** The numbers are those after the three works; on another base, add the difference:

   | Doc | Becomes |
   | --- | --- |
   | `.ai-docs/code/tokens.md`, the rules | 38 → 39 |
   | the same, the signed rows | 93 → 95 |
   | the same, the measures | 1116 → 1140, twelve views for each row |
   | the same, the roles, in three places | 31 → 32 |
   | the same, "one series is quieter than the ink" | "one series is quieter than the ink of the text and than the step" |
   | `.ai-docs/code/internal/css.md`, the colours Brand writes | 30 → 31 |
   | `.ai-docs/code/internal/contrast.md`, "210 of the 273 signed values" | "215 of the 279": five of the six new ones change without the rounding |
   | `.ai-docs/topics/colour.md`, "Of the 273 pairs measured" | 279, the 6 of the step in the foundations of the data |
   | the same, the line on the data | "The step between two levels takes `color.data.step`, in the ink of the text by a name of its own", with the number its ADR has by then |
   | `.ai-docs/topics/design/data.md`, "Nothing of it is built yet." | "Of it only the colour of the step is built: the role is in `tokens/`." |
   | the same, "The files are in `source/src/tokens/`" | "The colours are in `tokens/`. The files of the measures are in `source/src/tokens/`" |

   In `.ai-docs/code/tokens.md`, the list "What no test holds, all of it words," starts "**What no test holds,** and a review reads. All of it is words, but for the first:", and its first item is:

   ```markdown
   - how near the step comes to its runs. `tokens_test.go` asks only that it is the stronger, so
     one hundredth of lightness passes. The signed drawings tell the two apart by weight, place
     and direction, and no one has looked at how near they may come;
   ```

8. **No ADR:** 0035 already holds the decision, with the words and the distance written in this run.

Nothing else changes: not `README.md`, `constraints.json`, the schemas, the resolver document, `internal/` nor `cmd/`.

For the increments after it:

- **4 and 5,** the comparison and the canvases, take the colour from the style sheet and no longer by hand.
- **Their test asks who set the colour.** With an older sheet `border-color: var(--color-data-step)` alone falls back to the ink of the text, which is the same colour, so a test that compares colours passes. Tried in the pinned browser.

## Rollout

- **The order,** by the session: the order of the roles; the documents of the type; the line that marks a change; one ink in print; the documents of the data with this design, in one `/consegna`; then this increment, alone.
- **How it reaches its users:** by the merge. No release, no deployment, no product.
- **Old and new together:** a page linked to an older sheet, with the signed style of the step, draws no step at all: `border-top` with an unknown property is dropped whole. Tried in the pinned browser. No page asks for it before increment 4.
- **The checks of the owner,** in `armorer/`:
  - `task test:unit`;
  - `git grep -c -e '--color-data-step' -- tokens/generated/armorer.css` says 2;
  - `jq -r '.color.data.step."$description"' tokens/theme/light.tokens.json` gives the words of "Plan".
- **The signal to go back:** one of those three. The way back is a revert of the one commit. Tried on the copy: it gives back the tree of before.

## To decide

All answered on 2026-12-24 by the session `manager-sessioni-claude`, on the user's delegation. None changes a pixel.

| What | Recommended | Answer |
| --- | --- | --- |
| The words of the role, one-way from 1.0.0 with its name | the new words, with the line of a level | the new words |
| The distance between the step and its runs | the order alone, with no number | the order alone, its limit written in the list of what no test holds |
| The order of the deliveries | the documents with this design, then the colour alone | so, after the works "Rollout" names |

## Independent design

The `Plan` subagent designed the same change on its own. It could write no file, so it ran no test: its faults are read from the code.

- **The same choices:** the name and the values as signed, the primitives, nothing in Brand, page and raised, `nontext`, the list of "Added", no new ADR, the documents first. The same gaps in the plan of the foundations, the same counts, and the same missing mark in the words.
- **Where it differs:**
  - it asks a least gap of Lc 14 in `constraints.json`, with its signed row and a seeded fault. Weighed in Choice 4, asked, not taken;
  - its words end "Stronger than color.data.series, whose runs it joins." Not taken: the words of the series already promise that order, and a second promise would be a second source;
  - it leaves "median" out of the words. Kept here: a reader of the token alone does not know what a level is.
- **What it added:** the older sheet and the lone `border-color`, checked here in the browser.

## Independent critique

- Level: full, because it adds a published token.
- The two critics of `/revisiona` read this design next. No ADR was written in this run. ADR 0035, not yet on the default branch, got two lines on the step, marked `PENDING` in its "Critique".

## Sources

Read on 2026-12-24:

- The three rounds of the foundations, with their sources; ADRs 0033 to 0046 of this worktree; on `origin/main`, ADRs 0009, 0011, 0018, 0023, 0024, 0053 and 0061, and the signed composition of the canvases.
- `tokens/`, `cmd/generate`, `internal/css`, `internal/contrast` and `scripts/` at the commits of the header; the design and the reviews of the change mark role; the branch of the order of the roles at `af0ef40`, which only merges the default branch.
- Tools, all as pinned: Go 1.27.5, Chrome headless shell 159.0.8154.112, golangci-lint 2.16.0 and Biome 2.6.11, the last two with no finding on the change; Python of the machine for the second calculation and the trials.

Not verified:

- **`task generate`, `task check` and `task test:unit` as written, on the change.** A scratch copy is not trusted by mise, and trusting it was not mine to do. What they run was run with the pinned programs: the generator, every package of the tests, the format and the lint of the files that change. The checks of the whole repository were not run on the change.
- **The Figma file,** not read in this run. The change takes no value from it: the colours are already in `tokens/`.
- **The counts of the docs after the merges,** which are sums from the three branches: whoever lands the change counts again.
- The step on a page: it comes with increment 4.
