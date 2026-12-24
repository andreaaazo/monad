<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of one ink in print, 2026-12-24

- Skill: `/progetta`
- Commit: 43acf94. The code is read at `origin/main` `3d1dd03`, merged in a scratch copy with the style sheet of the colour roles, the worktree `token-outputs` at `889cb19` and its files not committed yet
- Designs: increments 1 and 4 of the "Plan" of `.ai-docs/reports/systems/2026-12-24-icon-foundations-2.md`

## Summary

- When a web page is printed, the four states (error, warning, success, information) take the ink of the text. On a screen nothing changes.
- The rule is data: a third choice of the tokens, `medium`, with a window (`wide`) and a sheet (`sheet`). One file gives the four states their ink on a sheet, and the generator writes the difference under `@media print`.
- It goes in `tokens/medium/`, `internal/css/` and `cmd/generate/`. The reader of the tokens does not change. Level: full, because a pair of colours changes and a published name is added. One pull request, after `token-outputs` is merged.

## Goals

The problem: in grey a coloured error is lighter than the words around it, so what should be seen first is seen last (ADRs 0048 and 0050). Today a printed page keeps the four colours.

Terms. *Role*: a token that says what a colour is for. *Alias*: a token whose value is the name of another. *Modifier*: a choice that the token document offers, as `theme`. *View*: one value for each modifier.

| Goal | Met when |
| --- | --- |
| G1. On paper the four states are the ink of the text, in each theme and context, Brand included | the pinned browser reads all 30 roles while it prints, in 117 combinations, and each has the value of the view `sheet` |
| G2. On a screen nothing changes | the same test on 123 combinations, and the CSS changes by 10 lines, all inside `@media print` |
| G3. The rule is written once, for a printed page and for a sheet of A4 | the four aliases stand in one file, and the table of signed values holds the 12 views |
| G4. Each pair still meets its contrast | the test of the pairs runs on the 12 views |

The request, part by part:

| Part | Holds | What the design does |
| --- | --- | --- |
| One set of four aliases, for print now and for `medium` later | the one source, yes. A set apart, no: our reader refuses a set outside the order | they are the file of `sheet` from the start (Choice 1) |
| Increment 4 waits for the `medium` of the type foundations | not needed: two of its five values are enough here | increments 1 and 4 become one (the user decided) |
| It waits for the token outputs | yes: `internal/css` and the browser test are only there | the same |

![A page printed with the style sheet of today, on the left, and with the new one, on the right](2026-12-24-one-ink-in-print/printed-before-and-after.png)

The render: a real PDF of the pinned browser, 105 × 148 mm, drawn at 192 dots an inch, by `source/render.py`. It takes the browser, the folder of the four signs, the two style sheets and the folder to write; the signs come from `source/signs.py` of the foundations. The second part of each page has a chosen dark, which prints in light by a decision of the style sheet. The form is the signed one: the generated rule has the selectors, the layer and the values of `print.css` of the foundations.

## Non-goals

- **`narrow`, `slide` and `cover`:** the other values of `medium` belong to the type foundations. No colour needs them.
- **An attribute that chooses the sheet on a screen:** a PDF is already a print. An attribute waits for the first canvas that needs one.
- **The JSON of the resolved views:** designed, not written. See "Conflicts".
- **The signs:** the next increment of the icons.

## Choices

The drivers, in order of weight:

- **D1**, one source, as data (principles 9 and 12).
- **D2**, a mistake stops the build (principle 11).
- **D3**, only what is needed (principle 10).
- **D4**, it agrees with what is already signed (principle 13).

### 1. Where the four aliases live

| Option | D1 | D2 | D3 | D4 |
| --- | --- | --- | --- | --- |
| `medium`, last of the three modifiers, with `wide` and `sheet` (chosen) | yes: print, a sheet and every later reader | yes: each of 12 views is compared with the signed ones | one file, one modifier | yes: the type, the space and the composition of the pages use this name, this place and this file |
| The four names in Go, in `cmd/generate` | no: a decision in code, and a sheet writes it again | yes | the least: no new name | no |
| A set outside the order, that the generator reads by name | yes | yes | the reader must learn two forms it refuses (`internal/dtcg/document.go`, "set outside the order", "set reference") | no |
| A modifier of its own, `print` | yes | yes | yes | no: two names for one thing |
| `$extensions` on each token | in part: each value in two forms | the reader refuses it today | a form of ours | no |
| A file that the document does not name | no | `TestDocumentNamesEveryTokenFile` refuses it | yes | no |
| Status quo, until the type brings `medium` | yes, later | — | yes | yes, but pages print in colour until then |

- **Why it wins:** on D1 and D4. The format has a mechanism for this, and the reader already takes it: `internal/dtcg` has no change.
- **What it loses:** D3. It publishes three names before the type does.
- **The strongest case for the names in Go:** about 60 lines less, by estimate, and nothing published. It would win if no sheet were ever made.
- **`medium` comes after `context`:** Brand brings the whole dark theme with it, so before it the sheet would lose. The generator refuses that order.

### 2. What the CSS says

| Option | In Brand | When a product changes the ink on `:root` |
| --- | --- | --- |
| `var(--color-text-primary)`, on `:root` and on each context with colours of its own (chosen) | right | the states follow (tried) |
| The colours written out, as in the rest of the sheet | right | the states keep the ink of Armorer, beside a text of another ink |
| `:root` alone | wrong: Brand writes its own states (tried) | they follow |
| Every `data-theme` and `data-context` | right | they follow, but a state colour that a product sets on `:root` is lost inside a section (tried) |
| A second file, linked with `media="print"` | right | they follow; a page that forgets the link prints in colour |

```css
  @media print {
    :root,
    [data-context="brand"] {
      --color-state-error: var(--color-text-primary);
      --color-state-info: var(--color-text-primary);
      --color-state-success: var(--color-text-primary);
      --color-state-warning: var(--color-text-primary);
    }
  }
```

- **Where:** in the layer `armorer.context`, after the sections. In the layer of the theme, or before Brand, Brand keeps its colours (tried). A layer of its own would publish a name, and can still be added later.
- **No `!important`:** a product may set a state colour of its own, and it prints as set.
- **A limit, accepted:** an ink that a product sets on a part of the page, and not on `:root`, is not followed there.

### 3. How the generator finds them

It compares each view on paper with the same view on a screen. A role whose alias or colour differs is written as `var()` of its alias. The names `medium` and `sheet` stand in `cmd/generate`, as those of the other modifiers do; `wide` is read from the document, where it is the default.

- **Both the alias and the colour are compared.** Information already has the ink of the text on a screen. By colour alone its line would be missing, and no browser could tell.
- **Runner-up:** the generator reads the file of the sheet and copies its aliases. Shorter, but the order of the document would no longer count: a sheet placed before Brand would look right, and the next reader of the tokens would print Brand in colour.

It refuses, by name:

| What | Error |
| --- | --- |
| a medium that is neither `wide` nor `sheet`; none; one more modifier | `ErrViews` |
| a view, a context or a token on one medium only | `ErrViews` |
| on paper, a colour of its own, or an alias of what is not a role | `ErrPaper`, new |
| on paper, other roles in one view than in the rest | `ErrPaper` |
| on paper, nothing that changes | `ErrPaper` |

`ErrPaper` guards forms that nobody has designed yet. The first change that needs one designs it.

## Conflicts

- **One source against the smallest change:** one source wins. The change is larger than four names in Go, and most of it is tests.
- **With the JSON of the views,** the next increment of `token-outputs`: it was designed for six views and refuses a third modifier. It must choose: the six of `wide`, or a shape that takes twelve. Its own design says that a list of views wins if a third modifier comes.
- **With the type foundations:** adding `narrow`, `slide` or `cover` to the document stops the generator, by name (tried with `slide`). Their increment on the style sheet changes `internal/css` anyway.

## Pre-mortem

It is six months later, and this was undone. The likeliest reasons:

1. **The type foundations gave `medium` another shape.** Then two works would fight over one file. Changed for this: the name, the default, the place in the order and the path of the file are those of their prototype. They add values, and change none.
2. **The printed rule stayed behind when a role was added.** Changed for this: nothing in the CSS names a state by hand, and the 12 views are compared whole.
3. **`README.md` still said "in colour".** Changed for this: a test holds its four names to the printed rule.

## Doors and blast radius

| Choice | Door | Plan |
| --- | --- | --- |
| `medium`, `wide`, `sheet` | two-way today; one-way from 1.0.0, since a product may read them | before 1.0.0, a line in the changelog. After it, the old name stays for one major version. The test of the modifiers holds the three names |
| One ink on paper, a meaning of `color.state.*` | the same | a major version (ADR 0050) |
| The rule in the CSS, the refusals | two-way | revert |

- Backup: none needed, no data is kept.
- Blast radius: this repository. No product links the style sheet yet. If it is wrong, a printed page has the wrong ink, or `task check` stops a pull request.

## Surface

None: nothing listens, runs or is trusted that was not before.

## Data and code

One deployment, none yet. Data: the aliases, the modifier. Code: how a difference is written, and the two names in `cmd/generate`.

## Tests

All run on the machine of the user, with the unit tests, in a few seconds.

| Test | Level | Confirms |
| --- | --- | --- |
| `TestTokensAreTheSignedOnes`, on 12 views in place of 6 | unit | G3, Choice 1 |
| `TestModifiersAreTheSignedOnes` | unit | the names, the order, the default |
| The tests of the pairs, on 12 views; on a sheet a state has the signed contrast of the ink | unit | G4 |
| `TestBrowserGivesTheSignedColorsInEveryCombination`: on paper it expects `sheet` | the pinned browser | G1, G2, Choice 2 |
| The literal sheet of `internal/css`, with a role that paper changes in name and not in colour | unit | Choices 2 and 3 |
| Nine more refusals in `internal/css` | unit | Choice 3 |
| `TestPaperInksTheRolesTheReadmeNames`, new | unit | the words of `README.md` |
| `TestSheetSetsNothingElse`, `TestGeneratedFilesAreInLine`, as they are | unit | no `!important`, no other `@media`; the file in line |

**The faults.** 41 were seeded in the final code, each alone, with the CSS generated again after each. 40 were seen:

| Fault | Seen by |
| --- | --- |
| A state left out, or given another ink; a fifth role | the table and the words of `README.md`, and the browser when the colour changes |
| Information left out | the table and the words of `README.md`; not the browser |
| `medium` before `context`, or first; `sheet` with no file; a state from a primitive | the generator refuses, and the table |
| Another default, none, or a third value | the generator refuses, and the test of the modifiers |
| A description left out | the tests of the descriptions |
| `contrast.schema.json` without `medium` | two tests of that schema |
| The rule left out, for the screen, for every medium, without `:root`, without Brand, before Brand, in the layer of the theme | the browser and the literal |
| The rule outside the layers, or on every section | the literal alone |
| `!important` | `TestSheetSetsNothingElse` and the literal |
| Each check of the generator removed (10), and `sheet` misnamed or equal to `wide` | the tests of `internal/css` and `cmd/generate` |
| The old CSS left in place | `TestGeneratedFilesAreInLine`, the browser, and the comparison that `task generate:check` makes |
| A name missing or added in `README.md`, or its line gone | `TestPaperInksTheRolesTheReadmeNames` |
| The line of `medium` taken out of the changelog | **no test**: a review reads it |

Two more limits. No test reads the states on paper under forced colours; tried by hand, they have the ink. And no test holds that a product's ink is followed; the literal holds the `var()` that does it.

## Plan

One increment, `feat(armorer): print the states in the ink of the text`. It starts once `token-outputs` is on the default branch.

| File | What it gets |
| --- | --- |
| `tokens/medium/sheet.tokens.json`, `.license` | the four states, each `{color.text.primary}`, with a description that says "on a sheet" |
| `tokens/armorer.resolver.json` | the modifier `medium`: `sheet` names that file, `wide` is empty and the default; last in the order; the description of the document |
| `tokens/contrast.schema.json` | `medium` among the choices of a rule: a test asks that it names every modifier |
| `internal/css/css.go` | `Medium`, `Screen` and `Paper` in `Sheet`; the comparison; `ErrPaper` |
| `internal/css/sheet.css.tmpl` | the rule above, after the sections |
| `cmd/generate/main.go` | the names `medium` and `sheet`; the default of a modifier read by its name |
| `tokens/generated/armorer.css` | by `task generate`: 10 lines more |
| `README.md`, "On paper" | the four states print in the ink of the text; one shown by its colour alone is lost; a colour of your own prints as you set it |
| `CHANGELOG.md`, "Added" | the choice `medium`, and what a sheet changes |
| the tests | as in "Tests": `tokens/` (4 files), `internal/css/`, `cmd/generate/` |

- The whole change is about 420 lines added, more than half of them tests. It passes the Go lint of the repository with no issue, and was applied again on the files of `token-outputs` as they stood at the end of this run.
- It is kept as a patch outside the repository, `~/.local/share/armorer/designs/2026-12-24-one-ink-in-print/increment.patch`.
- Docs, in the same change: `.ai-docs/code/internal/css.md`, `.ai-docs/code/tokens.md`, `.ai-docs/code/cmd.md`; `.ai-docs/topics/icons.md` and `.ai-docs/topics/design.md`, for what is now built; "Confirmation" of ADRs 0048, 0050 and 0053.

## Rollout

- It takes effect at the merge. No version is released, and no product links the file, so nothing runs old and new together.
- After the merge: `task generate:check` and `task test:unit`, both read-only. Then print any page that links the sheet: the error is as dark as its text.
- To go back: revert the commit. Nothing is left behind.

## To decide

| Question | Recommended | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| Does `medium` come now, with `wide` and `sheet`, so that increments 1 and 4 of the icons become one? Its names are a one-way door from 1.0.0 | yes; against the names in Go, and against waiting for the type | yes, now (ADR 0053) |

## Independent design

- `Plan` designed and built the same change, without seeing this one. It agrees on every choice: `medium` last, the file, the comparison of the views, `var()`, the selectors, the layer, one increment. The CSS is the same, line by line.
- Adopted from it: a paper that changes nothing is refused; the test on the words of `README.md`; the note for the JSON of the views.
- Its option that was not here, a layer of its own for the print, is weighed in Choice 2.
- It differs in one thing, the size: 142 lines added in `css.go`, against 112 here.
- It broke one rule of its brief: it ran `git log` and `git status` in four other worktrees. Both only read.

## Independent critique

- Level: full, because a pair of colours changes and a published name is added.
- Plan: adds one option, a layer of its own; changes two choices, the refusal of an empty paper and the test of the words.
- No critic ran here: at this level the two critics of `/revisiona` read the design.

## Sources

- The code: `origin/main` at `3d1dd03`; the worktree `token-outputs` at `889cb19`, with `README.md` and the browser test as edited there on 2026-12-24.
- DTCG 2025.10, resolver, at `882ebd6`: `technical-reports/resolver/syntax.md`, on sets, modifiers, contexts and the order; `resolution-logic.md`, on aliases, which are followed last.
- `medium`: the decision on the names of the type in the worktree `type-foundations-landscape` (its ADR 0037), with its prototype of the document; those of the space and of the composition, in `space-and-shape` and `level-references`. All signed, none merged.
- The design of the two outputs, `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md` in `token-outputs`.
- Tools: Go 1.27.5 and Chrome headless shell 159.0.8154.112, the pinned ones, through mise; golangci-lint and Biome with the files of `../tools/checks/config/`; Poppler and Pillow for the render.

Could not be verified:

- The checks of the whole repository on this change (`task check`, `reuse lint`, `task generate:check`): the scratch copy is not a Git repository. In it the package `fonts` fails for that reason alone, before and after the change. They run with the increment.
- Firefox, Safari, and a page printed on paper.
