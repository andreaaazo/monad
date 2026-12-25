<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the full palette, 2026-12-25

- Skill: `/sistema-progetta`
- Commit: `5b39ab69` of the worktree `colour-families`; the drafts of the code tried on `origin/main` at `a1f75564`; the commits after it, up to `933f2e1e`, touch no file of Armorer
- Asked: a full palette, after the user saw `.ai-docs/reports/systems/2026-12-24-chromatic-steps.md` and decided against its advice: «serve la palette piu ricca no? piu che come oggi. Non mi pare un design system completo con 8 colori no?»

## Summary

- Ten whole families, 133 steps, come from one rule, as the neutrals do. The eight steps signed before come out the same, and no product sees a step. The style sheet does not change by one byte when the families enter.
- Four hues are chosen, drawn and tried for two to four series that are equal. **Their roles, `color.data.category.1` to `.4`, wait for a signed chart that draws equal series together**: no component does today. The style sheet gives the hue only beside a marker and a name; without them the series keeps the grey of its place. The greys stay the first choice, and the only one when one series is the subject.
- Level: full, for the four published roles it designs. Nothing signed changes: 8 signed pages in two themes are the same, pixel by pixel (`source/results/real.txt`).

This report replaces the plan of 2026-12-24 and ADR 0129. **The design `.ai-docs/reports/designs/2026-12-25-chromatic-step-role.md` is no longer implemented.** Two of its parts are carried over here: the corrected words of the filled Delete, and its refusal of a colour step that nobody asked for, in any group.

## Goals

Terms. *Family*: all the steps of one hue. *Step*: one colour of a family, named by its hue and its lightness, as `primitive.chromatic.27.42`. *Role*: the token a product reads. *Tent*: a rule for the chroma that goes straight up to a peak and straight down after it. *Peers*: series of which none is the subject. Their meaning is equal; their strength on the page is not ("Categories"). *Lc*: the contrast by APCA. *Distance*: between two colours in OKLab. CSS Color 4 calls 0.02 one just noticeable difference.

| Goal | How it is told | Result |
| --- | --- | --- |
| A palette that is whole, from a rule | a rule file, its schema, a generator, tests | 133 steps from 10 rows of data |
| Signed colours do not move | the generated steps against those of the base commit; the generated files | 8 of 8 the same; sheet and views the same bytes |
| Products see roles, never steps | the style sheet and the views name no primitive | tests that exist already; unchanged |
| Data has hues that mean no state | a test on the families of the four roles | 110, 195, 245, 340: used by nothing else. In some kinds of sight two come near a state: "Categories" |
| The violet stays the only strong signal | a test on the chroma of every step and role | the most vivid step has 71% of its chroma |
| Everyone can read peers | distance in five kinds of sight; forced colours; paper; the marker and the name | "Categories" and "The guard" |
| The missing roles: now, or later with a reason | one row each | "What waits" |

The questions and their answers are in "To decide and sign-offs".

## Non-goals

- A change to a signed page, a ground behind a state, a second violet, colour on quiet data: each needs the user first (ADRs 0014, 0080, 0005).
- Roles for code, for added and removed lines, and for a heat map: "What waits" says what brings each one in.
- More than four peers, and hues for bars or areas.
- A limit on the distance from the states in every kind of sight: no set of hues has one ("Categories").

## Foundations

### What complete means, beside other systems

The study `2026-12-25-landscape-design-systems-colour.md`, of the worktree `design-systems-landscape`, read fifteen systems at their source today. What it changes here:

| Finding | What this design does |
| --- | --- |
| Most families have 10 to 16 steps; Armorer had 1 to 3 | 13 steps for every family |
| Nine palettes of ten hold coloured steps that no role takes | the same here, and a test lists them |
| Eight of nine tell series apart by hue, and no default list is clear of the hues of the states: the second colour of a chart is, for Atlassian, the colour of success | four hues that no state has |
| Five of fifteen hide the steps from products | the same here, by what the generated files hold |
| All twelve with roles paint a pale ground behind a state | not done: see "What waits" |
| Three have roles for code and changed lines; four have scales for a heat map | later, each with its condition |

The study advised about 35 steps, each with a job. This design goes further, for a reason of its own: a rule that makes 35 steps needs a list of the 35, and a new role would reopen the list each time. The whole families need ten rows.

### The two answers

`options.png` shows today, the first and the second, in light and in dark.

| Driver, in order | Today: 8 by hand | **First: 10 whole families, 133 steps** | Second: the same rule, only the steps that a role takes, 8 now and 16 later |
| --- | --- | --- | --- |
| The palette is rich (constraint: the user decided) | no | yes | 8 steps now, as today; 16 with the equal series |
| One source for each value (principle 9) | 8 values by hand | 10 rows, 13 lightnesses | the same rows, and a list of names |
| A new role finds its step ready | no | yes, already in the scale that was seen | no: each new role opens the primitives |
| Nothing speculative (principle 10) | yes | **no: 125 steps with no role, 117 once the equal series enter** | yes |

- **The first wins** on the constraint and on the third driver. It loses on the last, and that is accepted: the user chose the richness, the unused steps cost ten rows and no byte of the style sheet, and a test names each one of them.
- **The strongest case for the second**: it is the smallest palette that serves every role, and it cannot invite a colour that nobody asked for. Every chart of this report looks the same with it, since a product never sees a step. It would win if the user wanted richness only in the roles. It lists by hand what the rule already knows.

## Colour

### The rule

`tokens/rules/chromatic.json`. The hue of a family is constant. Its chroma goes straight up from Void Black (L 0.1015, C 0.0087) to the peak, then straight down to Paper White (L 0.9934, C 0.00448), and is rounded to 0.005. The steps are 24, 31, 38, 45, 52, 59, 64, 69, 74, 79, 84, 89 and 94.

| Family | Hue | Peak, L and C | Who may use it |
| --- | --- | --- | --- |
| Red | 27 | 0.58, 0.128 | error, Delete |
| Copper | 58.81, of Resonance Ember | 0.66, 0.095 | artwork alone |
| Amber | 80 | 0.70, 0.095 | warning |
| Olive | 110 | 0.62, 0.09 | a peer |
| Green | 150 | 0.71, 0.116 | success |
| Teal | 195 | 0.62, 0.09 | a peer |
| Blue | 245 | 0.62, 0.09 | a peer |
| Slate | 273.81, of Flux Blue | 0.62, 0.07 | structure |
| Violet | 298.81, of Signal Violet | 0.62, 0.13 | artwork alone |
| Rose | 340 | 0.62, 0.09 | a peer |

- 10 families of 13 steps, and 3 signed steps off the grid (`27.42`, `27.47`, `274.72`): 133. Every one is inside sRGB, so none needs a fallback.
- **The violet and the copper have a scale, and no role may take it.** Signal Violet itself, C 0.177, stays out of the scale: it is a colour of the brand, for the node alone. A test refuses a coloured role less than 15 degrees from either hue, and any colour over 75% of the chroma of the violet. `artwork.png` shows the two rows beside the node: the nearest steps, violet 64 and 69, are 0.086 and 0.074 from the signal, so on a page they would read as a weaker one.
- The neutral rule now says its rounding as a multiple too (`0.0001` and `0.01`, where it said 4 and 2 decimals), so one word means one thing in both rules. Its steps are the same.

### What each step can do

Contrast over the ten hues, on the page and on the raised surface. It is a map for the next role, not a permission.

| Step | In light | In dark |
| --- | --- | --- |
| 24, 31 | words, Lc 90 and more | a ground: ink on it keeps Lc 91 |
| 38, 45 | words at weight 500, Lc 77 and more | |
| 52 | large or strong words, Lc 68 | |
| 59, 64 | a line or a mark, Lc 51 to 62 | |
| 69 | | a mark, but for hues 27 and 340 (44.7) |
| 74, 79 | | a line or a mark, Lc 53 and 62 |
| 84, 89 | | words at weight 500, Lc 71 and 81 |
| 94 | a ground: ink on it keeps Lc 92 | words, Lc 92 |

### Categories

`series.png` shows the same four series in grey and as peers, `page.png` a page of evidence that needs peers, at 1440, 390 and 320 px, and `page-2x.png` the same at 390 px and scale factor 2.

**How the hues were chosen.** `source/rule/choose.py` tries 2,240 sets of four hues, with the chroma rounded as the rule writes it, in every order of the steps, in both themes. A set stays when each limit holds: any two are as far apart as two greys in four kinds of sight, each is as far from a state, the node and the lines as two states are from each other, a mark has Lc 45, and two are 0.04 apart with no colour. **392 sets stay, and this one is among them.** The best of them beats it by 0.007 at most, a third of one noticeable difference, so no measure decides. The pick is by hand: this set is 28.8 degrees or more from every hue that means something, the first of the list only 15. 21 sets are further, up to 33.8.

| Role | Light | Dark | Marker | Lc on page and raised, light | dark |
| --- | --- | --- | --- | --- | --- |
| `category.1` | `245.52` `#426D91` | `245.84` `#B6CEE3` | circle | 69.3, 75.3 | 74.3, 73.0 |
| `category.2` | `110.59` `#808243` | `110.74` `#ADAF7F` | square | 59.7, 65.6 | 56.5, 55.1 |
| `category.3` | `340.45` `#6E4761` | `340.79` `#D1AFC5` | triangle | 78.6, 84.5 | 63.7, 62.3 |
| `category.4` | `195.64` `#429C9C` | `195.69` `#5FAAAA` | diamond | 51.6, 57.5 | 49.2, 47.8 |

Every pair is over Lc 45, the least for a mark.

**The four are not equally strong.** They spread over Lc 27.0 in light and 25.1 in dark; the four greys over 32.1 and 28.8. In light September is the strongest line, in dark March; December is the faintest in both, and fainter than the grid behind it (51.6 against 56.5, 49.2 against 52.3), as the fourth grey is today. Equal strength and four series that everyone can tell apart exclude each other: with no colour, only lightness is left. What the hues take away is the order that a single ramp of grey reads as, first to last. Whether readers then rank the lines less was not tried with people.

The least distance between two of the four, with that of the four signed greys beside it (`vision.png`):

| Sight | Light | Greys, light | Dark | Greys, dark |
| --- | --- | --- | --- | --- |
| Typical | 0.123 | 0.080 | 0.082 | 0.049 |
| Deuteranopia | 0.081 | 0.080 | 0.052 | 0.048 |
| Protanopia | 0.112 | 0.080 | 0.060 | 0.048 |
| Tritanopia | 0.126 | 0.080 | 0.061 | 0.049 |
| **No colour** | **0.055** | 0.080 | **0.041** | 0.048 |

- **Without colour the peers are closer to each other than the greys.** That is why the marker and the name are asked for, and why paper takes the greys.
- **From a state the hues are clear in typical sight alone** (`states.png`). The least distance of any series from any state, with that of the signed states from each other beside it:

| Sight | Light | The states, light | Dark | The states, dark |
| --- | --- | --- | --- | --- |
| Typical | 0.076 | 0.074 | 0.065 | 0.045 |
| Deuteranopia | 0.049 | 0.023 | 0.065 | 0.004 |
| Protanopia | 0.064 | 0.031 | 0.058 | 0.027 |
| Tritanopia | **0.020**, rose and warning | 0.083 | **0.014**, blue and success | 0.028 |
| No colour | 0.007 | 0.001 | 0.002 | 0.005 |

- No other set does better: over 5,544 sets the best is 0.023 from a state in its worst sight (`source/results/sights.txt`). The signed states are as close to each other for some readers. A state is told by its icon and its word (ADR 0041), never by its colour alone, and no test holds these figures.
- Against the lines of the grid, the teal is 0.039 apart in dark with deuteranopia and 0.020 with no colour: the marker, the thickness of 2 px and the shape of the line tell it.
- Colour vision is simulated by the matrices of Machado, Oliveira and Fernandes, 2009, at full severity. No person took part.

### The guard

The manager session asked that the code enforce the marker and the name, not the document alone. A product does not get four colours. It gets one property, and the sheet fills it only inside a group that has both:

```css
:root, [data-category] { --color-data-category: var(--color-text-primary); }
[data-category="1"] { --color-data-category: var(--color-data-series-1); }
@media screen {
  [data-category="1"]:has(> [data-marker="circle"]:not([hidden]) > *):has(> [data-name]:not([hidden], :empty)) {
    --color-data-category: light-dark(oklch(0.52 0.075 245), oklch(0.84 0.04 245));
  }
}
```

- **Without its marker or its name a series takes no hue and keeps the grey of its place** (`guard.png`): still readable, and the only grey line among coloured ones. The first draft left the property empty: the line vanished and its marks were black on a dark page. The second drew it in the ink of the text, Lc 96.8 among lines of 51.6 to 78.6, and it read as the subject. The grey does not: only that of place 1 is stronger than its neighbours, by Lc 3.7 in light and 14.2 in dark. **A reader may still take the grey line for a choice**: nothing on the page says that it is a fault.
- On paper the four take the four greys. On a screen with forced colours the marks and the names take the ink of the system (`forced.png`). The lines of the grid are not in the reach of the sheet: a browser leaves the colours of an SVG as they are, and Flux Blue on a black ground has Lc 37.2, under 45. `README.md` tells the product to give them that ink, as `forced.png` does; no test holds it. In Brand they take the values of dark (`places.png`).
- The JSON of the views leaves the four out, since a program that reads it would get the hue without the guard. They enter it when a program draws peers and reads the marker and the name as fields.
- **What the sheet cannot see**: it reads the elements, not the drawing. Tried in the pinned browser, it still gives the hue to a name of spaces, a name with an empty `tspan` or `display="none"`, a circle of radius 0, and a marker of the wrong shape under the right word. It cannot tell two groups with one place, nor four peers where one is really the subject. A person reads those. An empty or `hidden` marker, an empty or `hidden` name, and either of them deeper than a direct child take no hue.
- `:has()` and nesting were run in Chrome Headless Shell 159.0.8154.112 alone. A browser that does not know `:has()` drops the rule, so the series keeps its grey: inferred from the rule for invalid selectors, not tried.

### What waits

`later.png` shows them drawn with the steps of this palette.

| Role | Now? | Why | It enters when |
| --- | --- | --- | --- |
| Series of peers | **chosen now, built later** | a ramp of grey reads as an order, first to last, which is wrong for equals. But the data language signed on 2026-12-24 gives each series its own small chart, on one scale (ADRs 0103, 0108): no signed component draws several together, and the one signed page that does has a subject | `/sistema-progetta` signs a chart with two to four equal series; then increment 4 |
| Coloured code | later | a word of code at weight 400 needs Lc 90: steps 24 and 31 give it in light, step 94 in dark. There three hues are at most 0.034 apart, and 0.002 with deuteranopia. At weight 500, on step 45 in light and 84 in dark, they are 0.055 and 0.034 apart, 0.007 and 0.003 with deuteranopia (`source/results/inks.txt`): decoration, not information | a signed page shows more than a few lines of code, after the type decides the weight of code |
| Added and removed lines | later | a sign and a bar already tell them. Two grounds, red and green, are 0.000 apart in light with deuteranopia, 0.009 in dark | the first page that shows a diff; the grounds also need ADR 0080 opened |
| Heat map | later | the steps exist: seven of hue 245, neighbours 0.094 apart in every sight. **Not shown to work yet**: on the sea ice the faintest band is lost on the page, and bands of 2 million km² hide the change from year to year | the first page that asks for one, tried on its own data |
| A ground behind a state | **no** | ADR 0080, signed by the user, stands. The words would hold: Lc 72 on step 94, 71.8 on step 24 | a test with readers, on one page with and without the ground, finds the state sooner and the result no later |
| Delete under the pointer and pressed | no change | one red and the lines (ADR 0092). Three reds tell fewer states apart than the lines do: the report of 2026-12-24 | |
| More than four peers | no | not tried; four was hard | a study with more than four series, which also opens ADR 0018 again |

## Tokens

- **Tiers**: `primitive.chromatic.<hue>.<L × 100>` as before, now generated in `tokens/generated/chromatic.tokens.json`; then the roles. No product reads the first.
- **Grammar**: `color.data.category.<place>`. The place is a number, as in `color.data.series.<n>`, but it means no order. The name holds no hue.
- **Themes and media**: a value in light and in dark; on a sheet an alias of the four greys; every other context and canvas keeps the value of its theme.
- **Constraints**: `tokens/constraints.json` gets `told`: tokens of which any two are at least 0.04 apart, twice the just noticeable difference, for typical sight, three deficiencies and no colour. It holds the four signed greys first, then the four hues. The two schemas describe every member.
- **Descriptions**: a generated step says its family and who may use it, as "Step 24 of primitive.chromatic.110. Olive: a series among equals."

## Patterns and guidelines

The section "A few equal series" of `README.md`, drafted in `source/increments/4-categories.diff`; its words go to `/copy-scrive`.

| Do | Do not |
| --- | --- |
| Four months of one measure, none the point: peers | Monad beside three other systems: Monad is the subject, so the greys (ADR 0018) |
| The name at the end of its line | a legend of colours far from the lines |
| Two peers: places 1 and 2 | a hue chosen because it recalls the thing |

`signed-page.png` is the signed page of the series, unchanged, beside a wrong use of the peers on the same page: its subject is the violet, so its lines stay grey. `page.png` is a right use: four months of one measure, none the point.

## Governance and doors

| Choice | Door | Why |
| --- | --- | --- |
| The rule, the families | two-way | products read no step; the file is generated |
| Four roles, `data-category`, `data-marker`, `data-name` | **one-way once 1.0.0 is out**, two-way today | nothing is published yet. After it, a role leaves with an alias, a migration and a version |
| ADR 0129 replaced | two-way | the family files can go, and the eight steps come back by hand |

- **How a colour enters now**: a role asks for it, by `/sistema-progetta`, and takes a step that exists. The test then fails until its line leaves the list of the steps with no role. A new hue is a new row of the rule, and needs the user.
- The whole draft adds nothing that listens, runs with privilege or keeps data.

## Pre-mortem

A year later the palette is fought or copied around. The likeliest reasons:

1. **Someone wants more colour on a page, and says "the palette has it".** The steps are in no file that a product reads. The rule for who may use a family is in its description and in two tests.
2. **Peers are used where there is a subject**, because four hues look livelier. No code can tell. `README.md` starts from the greys, and the crit of a page reads it. This stays a risk.
3. **125 steps wait for ever.** If in a year no role has taken one, the families that nobody used are cut: the rule loses a row, and nothing else changes.

## Tests

All are unit tests, in seconds, on the machine of the user; two of them open a pinned browser. Each was seen to fail on the draft with the fault beside it: 40 planted, 40 caught, and with none planted nothing fails (`source/results/faults.txt`).

| Test | What it holds | A fault it caught |
| --- | --- | --- |
| `TestChromaticRuleGivesTheSignedSteps` | the 133 values, written apart from the code | a weaker peak; a step rounded down |
| `TestGeneratedFilesAreInLine` | the generated file is what the rule gives today | a file edited by hand |
| `TestEveryFamilyHasTheSameSteps` | 13 steps in each family | one step more |
| `TestStepsWithNoRoleAreTheListedOnes` | the 125 steps with no role, by name, 117 after increment 4; any other colour with no role is refused | a role takes a waiting step; a red in a group of another name |
| `TestSeriesAmongEqualsTakeAHueWithNoMeaning` | a category never takes the hue of a state, nor the reverse | a category on the hue of the error, or of the success |
| `TestSignalVioletStaysTheOnlyStrongSignal` | no step near the chroma of the violet; no coloured role within 15 degrees of copper or violet | a family too vivid; the error on a violet a fifth of a degree from the signal |
| `TestGapsHold` with `told`, and `TestGapsAreTheSignedOnes` | 0.04 between any two of the four greys, and of the four hues, in five kinds of sight | two that a protanope alone cannot tell; two that nobody tells with no colour; two greys too near. The second alone catches a kind of sight left out, one at a time |
| `internal/vision` | the distances, against values worked out apart in Python | a wrong matrix; the least over typical sight alone |
| `internal/css`, `TestBrowser…` | the guard, on paper and in forced colours too | fifteen faults of the guard: an empty or hidden marker, an empty or hidden name, a broken series in ink |
| `TestReadmeGivesEachPlaceItsMarker` | `README.md` and the sheet ask for the same markers | two markers swapped |

What only a person can check: whether the four hues look like one family beside the violet, whether a chart has a subject, whether a marker is really drawn, and the ink of the grid in forced colours.

## Plan

Four increments, each a pull request that is green alone. **They are reverted from the last back**: the fourth, then the third, then the second were reverted in this order, and every test passed each time; the third alone, with the fourth in place, stops on conflicts. They were tried on `origin/main` at `a1f75564`, which holds the tokens of the motion: every unit test passes at each step, the two in the browser too. **The first three ship now; the fourth waits.** The lines are written by hand, added and removed; the generated files are counted apart.

| # | What ships | Files | Lines | Generated |
| --- | --- | --- | --- | --- |
| 1 | `feat(armorer): derive a palette from a rule`. The rule file and its schema, the reader and the generator of a palette, one meaning of "round" in both rules. Nothing is generated yet: with the second it would be 1,497 lines | `internal/ramp/`, `internal/dtcg/`, `tokens/rules/`, `chromatic_test.go` (its schema), `neutral_test.go` | 781 | none |
| 2 | `feat(armorer): generate the ten families`. They take the place of the eight steps by hand; the list of the steps with no role; the corrected words of Delete | `cmd/generate/`, `scripts/generate`, the resolver, `primitive.tokens.json`, `chromatic_test.go`, `tokens_test.go`, `views_test.go`, the words in `tokens/theme/` and `CHANGELOG.md` | 716 | `chromatic.tokens.json`, 1,492; sheet and views the same |
| 3 | `feat(armorer): hold the greys of data apart in each sight`. The distance in five kinds of sight, and the constraint `told` with its schema. It holds the four signed greys from its first day | `internal/vision/`, `internal/contrast/`, `constraints.json` and its schema, `constraints_test.go`, `contrast_test.go` | 460 | none |
| 4, **waiting** | `feat(armorer): give equal series a hue`. The four roles with their pairs, **the test of the distances between the hues**, the guard and its writer, the browser tests, `README.md`, `CHANGELOG.md` | `tokens/theme/`, `tokens/medium/sheet`, `contrast.json`, `constraints.json`, `internal/css/`, `cmd/generate/`, the tests of `tokens/` | 697 | `armorer.css`, 50 |

- **What starts increment 4**: a chart with two to four equal series, designed and signed. The commands, in order:
  1. `/sistema-progetta a chart that draws two to four equal series together, with the hues of .ai-docs/reports/systems/2026-12-25-full-palette.md`
  2. once the user has signed it, `/progetta .ai-docs/reports/systems/2026-12-25-full-palette.md 4`
- `source/increments/` holds each one as a diff. **They are drafts**: the linter of the repository finds 58 points in them: long functions, long lines, order of methods, names that hide another, and one type assertion in a test that is not checked. `/progetta` settles the form of the code.
- The words of `README.md` in increment 4 go through `/copy-scrive`.
- **Other works.** The motion entered `main` while this report was written; its three conflicts with increment 2 (`cmd/generate/main.go`, the resolver, `primitive.tokens.json`) and the one with increment 4 are settled in the diffs. Tried with `git merge-tree` that day, `type-tokens` at `bdd7415d`, `result-contract` at `cded14e3` and `person-and-machine` at `7bb7c578` do not conflict. The styles of type, not yet written, will meet increment 4 in `contrast.json`: inferred.
- ADRs 0130 and 0131, the register and the docs of the topics change with this report, before the first increment. The docs of each path in `.ai-docs/code/` change with their increment.

## To decide and sign-offs

Asked to `manager-sessioni-claude`, on the delegation of the user, on 2026-12-25, with `options.png`, `series.png` and the signed page before and after.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | The palette is richer than eight steps | | **yes: decided by the user**, in the words at the top |
| 2 | How rich: A, ten whole families, 133 steps; B, only the steps that a role takes, 16 | A | **A**, by the manager session: the rule makes them, the signed ones are the same, the style sheet does not change, and the user asked for richness |
| 3 | Hues for peers: A, now, four roles; B, later | A | **A**, by the manager session: only between equals, the grey first, ADR 0018 whole, the marker and the name enforced by the code. **Changed by answer 7** |
| 4 | A ground behind a state | no | **no**, by the manager session: the user signed ADR 0080 |
| 5 | Code, changed lines, heat map | later, each with a condition | **later**, by the manager session |
| 6 | Five lines for the bar of `/sistema-progetta` | add | **waiting for the yes of the user** |
| 7 | Found after answer 3, by me and by no critic: no signed component draws several series in one chart. Increment 4: A, waits for a signed chart of equal series; B, ships after the third | A | **A**, by the manager session: the user signed the small charts, so nobody would use the roles today, and a name is not published before its need |

**Answers 2 to 5 and 7 wait for the user to confirm them.** What the user signs, with its costs:

The palette, which ships now:

- 125 of the 133 steps have no role yet (`options.png`), in a generated file of 1,492 lines.
- **No page shows a new colour yet**: the charts stay grey until a chart of equal series is signed.
- No page signed before changes (`signed-page.png`, left).

The four hues, chosen and not built:

- A chart of peers has four colours where every chart was grey (`series.png`, `page.png`).
- **The four are not equally strong**, and the strongest changes with the theme: September in light, March in dark. The spread is Lc 27.0 and 25.1, where the greys have 32.1 and 28.8 (`series.png`).
- **Without colour they are closer than the greys**: 0.055 against 0.080 in light, 0.041 against 0.048 in dark (`vision.png`).
- **For a reader with no blue cones two of them look like a state**: rose like a warning in light, blue like a success in dark. The icon and the word tell the state (`states.png`).
- On paper and in forced colours the hues disappear, and the markers and the names stay (`places.png`, `forced.png`).
- A series without its marker or its name turns grey, and nothing says that it is a fault (`guard.png`).

The manager session gave answers 1 to 6 on the first draft, whose hues, steps and roles are these. After it changed: the grey in place of the ink, the parts of the guard, the order of the plan, and the costs in bold.

The five lines, word for word, for "Role and bar" of `.claude/skills/sistema-progetta/SKILL.md`. The first three are those of the reports of 2026-12-24 and of 2026-12-25, with no change; the last two come from this critique:

1. "- Where the runner-up has values to choose, they are the best by the very measure that judges it, found by a search the report keeps."
2. "- A planted fault, or a change that a test should let pass, prints what it changed before its result counts: one that never landed reads as a pass."
3. "- A limit used to refuse an option is first run on what is already signed: one that the signed work misses refuses nothing."
4. "- A plate says by itself what each part of it is, in its key and its titles, and holds the comparison its sentence claims: it is read once with the report closed."
5. "- A distance, a contrast or a limit is given for every kind of sight, theme and state the request names, or the sentence says for which one it holds."

## Independent critique

- Level: full, because the work adds four published roles. The critics of `/direzione-critica` read it next; these two came before the report was closed.
- Critic: `.claude/agents/critic-visivo.md` for the plates, numbers 1 to 12, and `.claude/agents/critic.md` for the design and the drafts of the code, numbers A1 to A12.
- Count: 24 findings: 24 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 369 thousand tokens, 6 minutes.

### Brief

Both, word for word, in `2026-12-25-full-palette/critique.md`.

### Reply

Both, word for word, in the same file. They read the first draft: the figures of the plan and the images they name are those from before the changes below.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the series keeps the grey of its place, and the sentence is gone. The whole group is not turned grey, so that the fault stays on the line that has it | `guard.png`; the fault "a broken series is in ink, as a subject" | `work:` the ink of the text is the strongest mark of a page |
| 2, A1 | Accepted: the spread, the strongest line of each theme and the grid are in "Categories" and among the costs. The steps stay: a narrower spread brings the four nearer with no colour | `results/taken.txt` | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "names each cost the report writes of what is signed" |
| 3, A3 | Accepted: five kinds of sight, a plate, and a wider search that finds no better set | `states.png`; `results/taken.txt`, `results/sights.txt` | `bar:` line 5 of "To decide and sign-offs" |
| 4 | Accepted: the key and the titles count the steps with no role | `options.png` | `bar:` line 4 of the same |
| 5 | Accepted: a title for each sight, the nearest two named, the greys beside the hues | `vision.png` | `bar:` line 4 |
| 6 | Accepted: a page with four peers at three widths and at scale factor 2; the other is called a wrong use | `page.png`, `page-2x.png`, `signed-page.png` | `held:` the same file, "Try each rule meant for reuse in every place a product can put it" |
| 7 | Accepted: Lc 37.2 measured again; `README.md` asks for the ink of the system, and the report says that no test holds it | `forced.png` | `held:` ADR 0018, `.ai-docs/decisions/0018-the-third-colour-foundations-are-measured-where-the-reader-meets-them.md`, "rules and bars in `CanvasText`" |
| 8 | Accepted: "not shown to work yet", with a key and the reason, on the plate too | `later.png` | `held:` the same file as 2, "A goal is met only on the renders, states and sizes where it was checked" |
| 9 | Accepted: the distance from the grid is written | `results/taken.txt` | — |
| 10 | Accepted: a plate with the node | `artwork.png` | — |
| 11 | Accepted: the citation is on the plates, on the page and in the sources | `page.png` | — |
| 12 | Accepted: one ground | `places.png` | — |
| A2 | Accepted: the search runs on rounded chroma and keeps its output; the report says that the pick among 392 equals is by hand | `results/choose.txt` | `held:` line 1 of "To decide and sign-offs", waiting since 2026-12-24 |
| A4 | Accepted: an empty or hidden part gives no hue; what still passes was tried and is listed | `results/faults.txt`; "The guard" | `held:` the same file as 2, "one fault for each way the criterion can break" |
| A5 | Accepted: the order of the reverts was tried and is written | "Plan" | `held:` the same file, "What the plan says the code lacks, takes or refuses is tried" |
| A6 | Accepted: the third increment now holds the signed greys, so nothing in it is unused; the first still brings a rule that generates nothing, and says so | "Plan"; `3-sights.diff` | — |
| A7 | Accepted: the output is kept | `results/real.txt` | `held:` the same file, "Each check it ran is reported whole" |
| A8 | Accepted: the sentence is corrected, and a script prints each number | `results/inks.txt` | — |
| A9 | Accepted: the fault has its right name, and a new one is caught by protanopia alone, in the test of the project too | `results/faults.txt` | — |
| A10 | Accepted: a range of 15 degrees; the case of the critic is refused | `results/faults.txt`, "a fifth of a degree" | — |
| A11 | Accepted: ADRs 0130 and 0131, the register and the docs come with this report | the commit of this report | `held:` `CLAUDE.md`, "a decision that passes the bar of an ADR gets its own, in the same turn" |
| A12 | Accepted: "whose direct children are" | `4-categories.diff` | — |

### Rebuttal

None: no blocking or important finding was rejected.

## Sources

Read on 2026-12-25:

- CSS Color Module Level 4, W3C Candidate Recommendation Draft, `https://www.w3.org/TR/css-color-4/`: the conversion to OKLab, and "one JND is an OkLCh difference of 0.02".
- Machado, Oliveira and Fernandes, "A Physiologically-based Model for Simulation of Color Vision Deficiency", 2009: the matrices at severity 1.0.
- APCA 0.1.9 and the ARC Gold levels, as `.ai-docs/topics/design.md` pins them; the project's own code measures.
- The study of fifteen systems, `.ai-docs/reports/research/2026-12-25-landscape-design-systems-colour.md`, commit `bf50f25f` of its worktree, not merged yet.
- Figma, *Personal Brand → Main*, read only: the five cards of the Color Specification `579:1150`. The card of Resonance Ember refuses functional meanings; Signal Violet names the node.
- The sea ice of the plates: Fetterer, F., Knowles, K., Meier, W. N., Savoie, M., Windnagel, A. K. and Stafford, T. (2025), Sea Ice Index, version 4, G02135, National Snow and Ice Data Center, `https://doi.org/10.7265/a98x-0f50`, read on 2026-12-24.
- ADRs 0005, 0014, 0018, 0024, 0041, 0080, 0103, 0108, 0092, 0110, 0116, 0129.
- Chrome Headless Shell 159.0.8154.112, Go 1.27.5: the versions the project pins.

Not verified: any browser but Chrome; whether readers rank four hues less than four greys; a reader with a deficiency of colour vision; a printed sheet of paper, only its PDF.
