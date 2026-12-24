<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the change mark role, 2026-12-24

- Skill: /progetta
- Commit: `aa12e67`, the merge of the default branch at `213b7f1` into the worktree `.claude/worktrees/motion-landscape`.
- Designs: increment 1 of `.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md`, called "the foundations" here. Its crit said "ready with fixes", and the foundations made them.
- Decision: ADR 0047, taken by the user on 2026-12-24. The foundations call it 0042: see "What the default branch changed".

## Summary

- The colour roles get `color.mark.change`, the ink of the line that shows where something has just changed, and `color.border.structure` gets its wider meaning. Both live in `tokens/theme/`; the style sheet is generated again.
- The plan of the foundations fell short in three places, corrected here: the style sheet, which is new; the line that stays on a pressed ground, signed and measured by no rule; the wider meaning, with no line in the changelog.
- One small pull request, after the documents of the motion have shipped. Level: full, because it adds a published token.

## Goals

A *token* is a named design value kept as data; a *role* is a token that says what a colour is for. A *pair* is a role on a ground it may sit on. *Lc* is lightness contrast, above 0 for dark on light and below 0 for light on dark; what is no text needs 45. The *style sheet* is `tokens/generated/armorer.css`, with one CSS property for each role.

The problem: the signed motion draws two kinds of line. The one that passes has no colour of its own, and the words of the one that stays forbid it, since they say "Evidence structure only".

| Goal | Met when |
| --- | --- |
| G1. The line that passes has its role, with the signed values in every view | `TestTokensAreTheSignedOnes`; `TestBrowserGivesTheSignedColorsInEveryCombination`, on the page |
| G2. The words of structure let the lines stay beside an answer and round a dialog | the same words in both themes, by `TestRolesMeanTheSameInBothThemes`; that they are the signed ones, by the review |
| G3. Each line keeps at least Lc 45 on page, raised and pressed, as ADR 0047 says | `TestPairsHold`, and the values by `TestPairsAreTheSignedOnes` |
| G4. A product learns of both changes | `TestChangelogNamesTheRoles` for the name; the review for the meaning |

The request, part by part:

| Part of the increment | Holds | What the design does |
| --- | --- | --- |
| The role, its values and its words | yes | takes them as signed |
| "Waits for: nothing" | no: the style sheet reached the default branch on 2026-12-24 (#243) | generates it again. Without that, four tests fail |
| Its seven files | no: `tokens/generated/armorer.css` and three docs are missing | "Plan" |
| "The lowest is structure on pressed, 50.71" | measured, but held by nothing: the rule of structure names page and raised alone | adds the ground, Choice 2 |
| The patch beside the foundations | in part: it leaves out the sheet, that ground and the changelog of the meaning, and its reason for the role leaves out a removal | the texts of "Plan" replace it |

### What the default branch changed

- **The numbers of seven ADRs.** The default branch took 0036 to 0040 for other decisions. The ADRs of the motion, never published, went from 0036–0042 to 0041–0047 in the merge. The reports keep the old numbers, as photos of their date, and each ADR says its own.
- **The style sheet.** It is generated from the roles, and a pinned browser proves it in the unit tests. So the role gives a second published name, `--color-mark-change`.

Asked of the user, each with a recommendation:

| Question | Answer |
| --- | --- |
| Do the documents of the motion ship before the colour, or with it? | before, as a pull request of their own (recommended) |
| A rule for ADR numbers that two works took | added to "Order" of `.ai-docs/README.md` (recommended) |

## Non-goals

- **The motion tokens, their reader and the lines themselves:** increments 2 to 5 of the foundations. Nothing on a page changes now, so there is no render and no crit.
- **The veil behind a dialog:** no role names it, so no pair can measure a line on it. It is for who designs the dialog.
- **An order between the two lines,** as "the one that passes is stronger": no description promises it. The work on the orders of the roles, not merged yet, is where it would go.
- **`$deprecated` in the reader:** ADR 0023 asks for it before the first product.

## Choices

Drivers, in order of weight: 1. a fault is caught early and named (principles 3 and 11); 2. one source for each fact (principle 9); 3. essential only (principle 10); 4. the patterns that exist (principle 13). The names, the values and the words are the user's, ADR 0047: a constraint.

### Choice 1: where the value comes from

| Option | Fault caught | One source | Essential | Pattern |
| --- | --- | --- | --- | --- |
| An alias of a primitive in each theme file: `neutral.20`, `neutral.95` (chosen) | yes: 3 tests fail one step off | yes | yes | as the 30 other roles |
| An alias of `color.text.primary` | yes, `TestTokensAreTheSignedOnes` refuses it | ties two uses, which ADR 0047 parts | yes | no role does it |
| A literal colour | yes | a copy of the step | yes | no role does it |
| A value of its own in `context/brand.tokens.json` | yes, 3 tests | a copy: Brand takes dark already | no | only for what Brand changes |
| Status quo: no role | nothing to catch | the motion would borrow the ink of text | yes | |

All reproduced on a copy but the literal, inferred. The strongest case for the alias of the text: one ink, never two that drift. It loses since the role exists so that one can move alone. Steps 20 and 95 exist, so `neutral.tokens.json` does not change.

### Choice 2: the ground that no rule measures

| Option | Fault caught | One source | Essential |
| --- | --- | --- | --- |
| Add `color.surface.pressed` to the rule of structure (chosen) | yes | yes | one line, one signed row |
| A second rule, for the lines that stay, on the three grounds | refused: "pair measured twice" | no | no |
| Correct the ADR: page and raised alone | no | yes | yes, the least |
| Status quo, the patch | no | the ADR says one thing, the data another | yes |

- **What it catches, tried:** Flux Blue lightened to L 0.67, and signed in every table. Page and raised hold, at 49.2 and 55.1; pressed falls to 43.3. With this rule `TestPairsHold` refuses it by name. Without it every test passes.
- The strongest case for correcting the ADR: in the trial the lines at rest sit on page and raised, never on pressed. It loses because the user signed the three grounds, and a line may stay beside a row that is pressed.
- The reason in the rule changes too: "on the page and on a figure plate" would be false.

### Choice 3: the rule of the new role

- **Three grounds, every view, `nontext`** (chosen). A removal draws its lines across the next row, which may be hovered or pressed.
- `when` for Product and Brand alone: true today, since Evidence draws no line that passes. Rejected: a value that changes in Evidence would go unmeasured.
- A use of its own for lines of 1 px: ADR 0018 chose 45 for all that is no text. It would win if the renders of increment 5 showed the line too thin.
- Its place is before the rules of `color.mark.node`, in the data and in the table. No test holds the order: it is for who reads.

### Choice 4: the wider meaning in the changelog

| Option | A product learns of it | Pattern |
| --- | --- | --- |
| A line under `### Changed` (chosen) | yes | Keep a Changelog 1.1.0: "for changes in existing functionality"; the first lines of the file promise every change of a meaning |
| Inside the list of "Added" | hidden in a list of 31 names | the list says no meanings |
| Status quo, the patch: nothing | no | breaks ADR 0011 |

The strongest case for "Added": nothing is released, so the first release will show a name both added and changed. Accepted: who reads the default branch today sees the change. `TestNewestReleaseSaysWhichNamesStand` and `TestChangelogNamesTheRoles` take it, tried.

### Choice 5: who holds the words

- **The review, against ADR 0047** (chosen, the status quo). `.ai-docs/code/tokens.md` already lists words among what no test holds.
- A literal of the two descriptions in a test: it would catch both sets of words changed in both themes, which survives today. Rejected: a copy of the text (driver 2), and whoever changes the words changes the copy. It would win if a meaning were ever lost.
- A test that the line that passes has the ink of the text: rejected. No description promises it, and ADR 0047 parts them.

### Choice 6: one pull request or more

| Option | Reverted alone | One idea to review |
| --- | --- | --- |
| The documents of the motion, then this whole increment (chosen, the user decided) | yes | yes: about 35 lines of code and data |
| All in one | no: undoing the colour takes the ADRs away too | no: about 18,000 lines |
| The role and the wider words apart | yes | half of ADR 0047 each: a line that passes with a role, and one that stays without |

## Conflicts

- **One source against a fault caught:** the values stand in the data and in the signed tables. The tables win, as everywhere in `tokens/`: they are the witness.
- **Essential against complete:** a ground that nothing draws yet is measured. Complete wins, since the user signed it.

## Pre-mortem

Six months later this was undone. The three likeliest reasons:

1. **A product took `color.mark.change` for any mark,** as a badge or a check, and the motion could not change its ink. Its words say "it passes, and is gone", and its two neighbours, `node` and `ring`, say what they are for. It holds in part: only the review of that product sees it.
2. **The style sheet fell out of line in a merge.** Six other works are open on `armorer/`. Changed for it: the order of the steps in "Plan" ends with `task generate`, and `task generate:check` fails in CI. Tried with the open work on the orders of the roles: the code of the two merges with no conflict, and all the tests pass.
3. **The next increment stopped here.** The motion adds a third choice, `motion`, to the resolver document, and the writer of the style sheet refuses it: "not one theme and one context" (tried). It touches nothing now, but it is a task of increment 3 that the foundations did not know. Written in `.ai-docs/topics/design/motion.md`.

## Doors and blast radius

| Choice | Door | Why |
| --- | --- | --- |
| The names `color.mark.change` and `--color-mark-change`; the wider meaning | one-way from 1.0.0 | a published interface |
| The rules, the signed rows, the changelog | two-way | a revert |

- **Migration plan:** no product uses Armorer, so until 1.0.0 a rename is a line under "Removed", one under "Added", and `task generate` (ADR 0011). From then on the old name stays as an alias marked `$deprecated` for one major version. **The reader refuses `$deprecated` today:** ADR 0023 plans it before the first product.
- **Backup:** none needed, no data is kept.
- **Test before the release:** the signed table and the browser.
- **Approval:** the user's, ADR 0047, 2026-12-24. The CSS name follows from the token by the rule of `internal/css`.
- **Blast radius:** no deployment reads the tokens. When wrong, the unit tests of `armorer/` stop the pull request.

## Surface

None.

## Data and code

None: no deployment. The role is data; no line of Go changes but the signed tables.

## Tests

No new test: the ones that exist take the new rows. All are unit tests, run on the machine of the user and in CI by `task test:unit`, the browser one too.

| Fault seeded, one at a time | What fails |
| --- | --- |
| role missing in dark, or in light | `task generate` refuses, "other tokens than the rest"; `TestEveryRoleHasPair`, `TestRolesMeanTheSameInBothThemes`, `TestGeneratedFilesAreInLine` |
| role missing in both | `TestTokensAreTheSignedOnes`, `TestChangelogNamesTheRoles`, `TestSheetHoldsTheRolesAlone` and six more |
| light or dark one step off; another value in Brand | `TestTokensAreTheSignedOnes`, `TestPairsAreTheSignedOnes`, the browser |
| alias of `color.text.primary` | `TestTokensAreTheSignedOnes` |
| no words | `TestTokensAreDescribedAndInsideSRGB` |
| words of the role, or of structure, changed in one theme | `TestRolesMeanTheSameInBothThemes` |
| rule of the role missing, for light alone, or without pressed | `TestPairsAreTheSignedOnes` |
| rule and rows of the role missing | `TestEveryRoleHasPair` |
| rule of the role as text | `TestContrastSchemaTakesTheRules` and five more |
| empty reason | `TestContrastSchemaTakesTheRules` |
| structure without pressed in the rule | `TestPairsAreTheSignedOnes` |
| a signed row off by 0.1, or a least of 44 | `TestPairsAreTheSignedOnes` |
| no row in the table of the colours | `TestTokensAreTheSignedOnes`, `TestSheetHoldsTheRolesAlone` |
| name not in the changelog, or under "Removed" | `TestChangelogNamesTheRoles` |
| sheet not generated again, or edited by hand | `TestGeneratedFilesAreInLine`, the browser |

31 faults seeded on a copy, beside two controls with none. **Six pass every test, and are for the review:**

- the words of the role, or those of structure, changed in both themes;
- a reason that says nothing;
- no changelog line for the wider meaning;
- pressed taken away from a rule together with its signed row, for the role or for structure.

A first round of these trials was thrown away: the browser did not start in the copy, so its two tests failed on every fault. The control showed it.

### The expected values

A new expected value never comes from the Go code that it checks. The three rows of the role are those already signed for `color.text.primary`: the same colours on the same grounds. The row of structure on pressed is new, and was worked out a second time in Python, from the sample code of CSS Color 4 and the published document of the formula:

| | On page | On raised | On pressed |
| --- | --- | --- | --- |
| `color.mark.change`: light, dark, Brand | 96.83, -96.04, -96.71 | 102.77, -94.68, -94.68 | 91.02, -96.44, -96.44 |
| `color.border.structure`: light, dark, Brand | 56.53, -52.30, -52.97 | 62.47, -50.95, -50.95 | **50.71, -52.70, -52.70** |

No pair is under 45, and all 18 are those that the foundations measured in Go. The program, run by `/usr/bin/python3 -I`:

```python
from math import cos, pi, sin

ink = {"light": (0.2, 0.0121, 278.34), "dark": (0.95, 0.0055, 312.81)}
structure = {"light": (0.619587963, 0.072021312, 273.81), "dark": (0.72, 0.05, 273.81)}
grounds = {
    "page": {"light": (0.96, 0.0053, 313.27), "dark": (0.19, 0.0118, 277.88), "brand": (0.1015, 0.0087, 273.81)},
    "raised": {"light": (0.99, 0.0046, 314.65), "dark": (0.24, 0.0135, 280.18)},
    "pressed": {"light": (0.93, 0.006, 311.9), "dark": (0.16, 0.0107, 276.5)},
}


def times(matrix, vector):
    return [sum(a * b for a, b in zip(row, vector)) for row in matrix]


def channels(lightness, chroma, hue):
    lab = (lightness, chroma * cos(hue * pi / 180), chroma * sin(hue * pi / 180))
    lms = times(((1, 0.3963377773761749, 0.2158037573099136), (1, -0.1055613458156586, -0.0638541728258133), (1, -0.0894841775298119, -1.2914855480194092)), lab)
    xyz = times(((1.2268798758459243, -0.5578149944602171, 0.2813910456659647), (-0.0405757452148008, 1.112286803280317, -0.0717110580655164), (-0.0763729366746601, -0.4214933324022432, 1.5869240198367816)), [c**3 for c in lms])
    linear = times(((12831 / 3959, -329 / 214, -1974 / 3959), (-851781 / 878810, 1648619 / 878810, 36519 / 878810), (705 / 12673, -2585 / 12673, 705 / 667)), xyz)
    return [1.055 * c ** (1 / 2.4) - 0.055 if c > 0.0031308 else 12.92 * c for c in linear]


def luminance(color):
    y = sum((round(c * 255) / 255) ** 2.4 * w for c, w in zip(channels(*color), (0.2126729, 0.7151522, 0.0721750)))
    return y + (0.022 - y) ** 1.414 if y < 0.022 else y


def contrast(front, back):
    text, ground = luminance(front), luminance(back)
    if ground > text:
        scaled = (ground**0.56 - text**0.57) * 1.14
    else:
        scaled = (ground**0.65 - text**0.62) * 1.14
    if abs(scaled) < 0.1:
        return 0.0
    return (scaled - 0.027 if scaled > 0 else scaled + 0.027) * 100


for name, front in (("mark.change", ink), ("border.structure", structure)):
    for ground, back in grounds.items():
        row = [contrast(front["light"], back["light"]), contrast(front["dark"], back["dark"]), contrast(front["dark"], back.get("brand", back["dark"]))]
        print(f"{name:17}{ground:8}", *(f"{value:9.4f}" for value in row))
```

## Plan

One increment, in a new worktree made from the default branch once the documents of the motion are there. Title: `feat(armorer): add the colour of the line that marks a change`.

1. **`tokens/tokens_test.go`,** in `signedRoles`, before `color.mark.node`:

   ```go
   "color.mark.change":                {light: "neutral.20", dark: "neutral.95"},
   ```

2. **`tokens/contrast_test.go`,** in `signedPairs`. The first row after structure on raised, the others before `mark.node` on `mark.ring`:

   ```go
   {"border.structure", "surface.pressed", shape, 0, 0, 45, 50.7, -52.7, -52.7},

   {"mark.change", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},
   {"mark.change", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},
   {"mark.change", "surface.pressed", shape, 0, 0, 45, 91, -96.4, -96.4},
   ```

3. **`tokens/theme/light.tokens.json` and `dark.tokens.json`,** in `mark`, before `node`; in dark the value is `{primitive.neutral.95}`:

   ```json
   "change": {
     "$description": "The line that shows where something has just changed: it passes, and is gone.",
     "$value": "{primitive.neutral.20}"
   },
   ```

   In both, the `$description` of `border.structure` becomes: "Structure: section rules, chart grids and axes, the frame of a cover, and the lines that stay beside an open answer or round a dialog."

4. **`tokens/contrast.json`.** The rule of `color.border.structure` gets `"color.surface.pressed"` as its third ground, and the reason "Rules, grids and axes, and the lines that stay beside an open answer or round a dialog." Before the rule of `color.mark.node` on `color.mark.ring`:

   ```json
   {
     "on": [
       "color.surface.page",
       "color.surface.raised",
       "color.surface.pressed"
     ],
     "token": "color.mark.change",
     "use": "nontext",
     "why": "The line that marks a change, beside what is new or where something is gone."
   },
   ```

5. **`CHANGELOG.md`.** In "Added", the marks become `color.mark.change`, `color.mark.node`, `color.mark.ring`. After "Added":

   ```markdown
   ### Changed

   - `color.border.structure` is no longer for Evidence alone: it also draws the lines that stay
     beside an open answer or round a dialog. Its values are the same.
   ```

6. **`task generate`:** `tokens/generated/armorer.css` gets two lines, one in the theme and one in Brand.
7. **The docs:**
   - `.ai-docs/code/tokens.md`: 37 rules become 38; 89 signed rows, 93; 522 measures, 546; 30 roles, 31, in two places.
   - `.ai-docs/code/internal/css.md`: the 29 colours that Brand writes become 30.
   - `.ai-docs/code/internal/contrast.md`: "201 of the 261 signed values" becomes "210 of the 273": 9 of the 12 new ones change without the rounding.
   - `.ai-docs/topics/design/motion.md`: the colour is in `tokens/`, the motion tokens are not; its rules hold the contrast.
   - No ADR: 0047 already names what confirms it, since on the default branch its text can no longer change.

Nothing else changes: not `README.md`, the schemas, the resolver document, `internal/`, nor `cmd/`.

On a clone with this change: `task generate`, `task generate:check`, `task check` and `task test:unit` of `armorer/`, the JSON check and the title check pass.

## Rollout

- **How it reaches its users:** by the merge. No release, no deployment, no product.
- **Old and new together:** a page linked to the older sheet has no `--color-mark-change`, and draws no line in that colour. No page asks for it before increment 5.
- **The checks of the owner,** in `armorer/`:
  - `task test:unit`;
  - `git grep -c -e '--color-mark-change' -- tokens/generated/armorer.css` says 2;
  - `jq -r '.color.border.structure."$description"' tokens/theme/light.tokens.json` gives the words of ADR 0047.
- **The way back:** a revert of the one commit. Tried on the clone: the tree is the one before, the sheet is in line, the tests pass.

## To decide

| What | Recommended | Answer |
| --- | --- | --- |
| The names and the wider meaning, one-way from 1.0.0 | as signed | signed on 2026-12-24, ADR 0047 |
| The order of the pull requests | the documents first | the documents first |
| The rule for ADR numbers, word for word in "Order" of `.ai-docs/README.md` | add it | added |

## Independent design

The `Plan` subagent designed the same change on its own. It could write no file, so it ran no test: it modelled the faults, and those that it modelled agree with the ones run here.

- **The same choices:** the primitive, Brand by dark, the three grounds for both lines, no `when`, `nontext`, `### Changed`, no test of the words or of the ink, the place in the lists, the documents first. It found the same gaps in the patch.
- **What it added:** the reader refuses `$deprecated` (checked: `internal/dtcg/tokens_test.go`, "deprecated token"); the counts of `css.md` and of the 30 roles; the veil, which no pair can measure.
- **Where it differs:**
  - it would ask the user about pressed under structure. Not asked: the user signed that ground, with its measure;
  - its reason for the role is "The line that passes, against the surface it crosses". This design says when the line is there, as the other reasons do.

## Independent critique

- Level: full, because it adds a published token.
- The two critics of `/revisiona` read this design next. No ADR was written in this run, so none is `PENDING`.

## Sources

Read on 2026-12-24:

- The foundations, their first round and their crit; ADRs 0009, 0011, 0023, 0034, 0044 and 0047; `tokens/`, `cmd/generate`, `internal/css` and `scripts/` at `aa12e67`; the open work on the orders of the roles, at `52734ec`.
- CSS Color 4, Candidate Recommendation Draft of 2026-12-17, sample code for the conversions, by `curl`.
- The document of the contrast formula at `40da6ee29cbe`, in the copy the user keeps, SHA-256 `0df8759e6b0a…`. Nothing else of its repository was opened (ADR 0034).
- Keep a Changelog 1.1.0, as served, by `curl`.
- Tools: Go 1.27.5, Chrome headless shell 159.0.8154.112, golangci-lint 2.16.0 and Biome 2.6.11, all as pinned; Python of the machine for the second calculation and the trials.

Not verified:

- **The Figma file.** Its server is not reachable in this session, and `CLAUDE.md` asks to say so. It was read on 2026-12-23. The change takes no value from it: the colours are those already in `tokens/`.
- The check of the whole repository with the change: only its parts for `armorer/` ran on the clone. It ran whole on `aa12e67`, before the change, and passed.
- The lines on a page: they come with increment 5.
