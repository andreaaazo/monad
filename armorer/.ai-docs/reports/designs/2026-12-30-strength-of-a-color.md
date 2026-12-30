<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the strength of a colour, 2026-12-30

- Skill: /progetta
- Commit: `edcc6140`, main. `5fa58570`, which came after, adds only a crit and its docs.
- Designs piece 4 of `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, "Plan"; ADR 0151.

## Summary

- **One commit: the reader takes `alpha`, and each output says it.** The style sheet writes `oklch(0.96 0.0053 313.27 / 0.75)`, a view has a member `alpha`, the list of the roles says `` `#F3F1F4`, alpha 0.75 ``. No token has one yet, so no generated file changes by a byte.
- **A colour that lets something through is a Go type of its own,** `dtcg.Translucent`. Who asks for a whole colour, as the contrast does, refuses it by name with no line added.
- Where: `internal/dtcg/`, `css/`, `views/`, `roles/`, `contrast/`; the schema of the views; `docs/program.md`; `CHANGELOG.md`. The draft is whole and tried, in `2026-12-30-strength-of-a-color/source/alpha.patch`.
- Level: **normal**, by "The level of a run" of `.ai-docs/critique.md`: a two-way door. "Full" also names a published interface that gains a member; ADR 0151 already took that choice, after a crit, and no version is released. The manager session agreed ("To decide", 4).

*Alpha* is how much of what is behind it a colour covers: 1 is all, 0.75 lets a quarter through. A *whole* colour covers all. The *veil* is the translucent colour behind a dialog, `color.surface.veil`, which piece 5 adds.

## Goals

The problem: the veil lets the page through, and today the reader refuses such a colour. Were it only let in, an output that ignores the alpha would paint it whole, over the page.

| Goal | How it is told | On the draft |
| --- | --- | --- |
| The reader takes an `alpha` over 0 and under 1, and refuses 0, 1 and 1.2 | `TestLoadReadsAColorThatLetsSomethingThrough`, `TestLoadRefusesTokenFileByItsFault` | green |
| Each output says it: style sheet, views, list of the roles | `TestWriteSaysHowMuchAColorCovers`; `TestWriteGivesTheWholeFile` of the views; `TestWriteGivesTheWholePage` | green |
| A view is refused when a colour that is not whole has no `alpha`, and when a whole one has it | `TestWriteGivesTheWholeFile`; `TestViewsSchemaRefusesEachFault`; `TestViewsHoldTheSignedColorsAndStylesAlone` | green. The second refuses an `alpha` of 1, the third any on the colours of today. On the real file, the first half waits for the veil |
| Both ends stand in the schema | `TestViewsSchemaRefusesEachFault`, `TestViewsSchemaTakesItsEdges` | green |
| No contrast is measured on it | `TestMeasureRefusesEachFaultByName`, `TestMeasureRefusesEachFaultOfAConstraintByName` | green |
| The changelog says in one line what a reader of `hex` alone sees | read by a review: words get no test (`.ai-docs/code/tokens/unheld.md`) | written |
| Nothing changes for the tokens of today | `task generate`, then `git diff --exit-code tokens/generated results/generated` | the same bytes |

**The request, held up to the facts.** It names five places. Three more take a colour, and were left out:

- **`internal/roles/`,** the third output. Left as it is, it stops `task generate` when the veil comes (tried).
- **`internal/ramp/`,** which would drop the alpha of an end. The type refuses it; only a test is added.
- **Six tests of `tokens/`** skip whatever is not a `dtcg.Color`. They skip no colour today: all are whole. The one they would skip is the veil.

`source/veil.py` lays the veil on a copy, then one that breaks the rule of each test, then takes it away:

| Laid on the copy | Red with the tests of today | Red with those of the patch |
| --- | --- | --- |
| nothing | none | none |
| the veil of piece 5 | **none** | `TestEveryRoleHasPair`, `TestOnlyTheColorsOfTheBrandAreWrittenByHand`: the two that piece 5 names as its exception |
| one outside sRGB | none | and `TestTokensAreDescribedAndInsideSRGB` |
| one with a value of its own on a slide | none | and `TestEachScreenKeepsTheColorsOfAWideWindow` |
| one as strong as Signal Violet | none | and `TestSignalVioletIsTheOnlyStrongColor` |
| one of a hue of the artwork | none | and `TestNoRoleTakesAHueOfTheArtwork` |
| nothing again | none | none |

The questions and their answers: "To decide".

## Non-goals

- **The veil,** its role, its values and its exceptions: piece 5.
- **The contrast of what stands on such a colour:** it depends on what is behind. It is refused, never calculated.
- **An `alpha` of 1 in a token,** which the format allows and means "whole": left out, so that one colour is written one way.
- **`$ref`, `none` and a named number** as an alpha: no file uses them, and ADR 0023 refuses each unused feature.

## Choices

Weights, in this order: no silent mistake (principle 11), less code to keep (10), the change it asks of piece 5.

### 1. How Go holds such a colour

- **Drivers:** 1. who does not know the alpha is stopped, not wrong; 2. few lines; 3. `==` between two colours goes on, since the style sheet compares with it.

| Option | Who does not know it | Lines | `==` |
| --- | --- | --- | --- |
| Status quo: the reader refuses it | stopped (tried) | none | yes |
| **A type of its own, `Translucent{Color; Alpha}`** (chosen) | stopped by name in contrast, ramps, `Write`, the ink of a style and each output (tried). **But a test that skips what is not a colour skips it too:** the six above, and one in the browser (tried) | 1 type, 1 function, 6 tests that follow | yes |
| A field `Alpha`, where 0 means whole | **silent** (tried): with the veil in, a pair on it measures Lc 58.9 and passes, and the style sheet and the list paint it whole, while the tests of the five packages stay green. The tests that skip would see it | 1 field, and a check in 4 places that nobody reminds of | yes |
| A field `Alpha`, where 1 means whole | silent, the same (tried) | the same, and each `Color{…}` written in Go, 143 lines in 23 files, lets all through until it says 1: 18 tests of `dtcg` fail (tried) | yes |
| A pointer to an alpha | silent, the same (inferred) | 1 field | **no:** two equal colours differ (inferred, by the language) |

- **Why it wins:** on the first driver. With the reader alone changed, each output stopped on the veil by name: `color.surface.veil holds a value with no form in the sheet`, `… a value with no form in the file`, `… holds a value that is no color`.
- **Where it loses:** the silence moves to the tests that skip. The six follow here, through `dtcg.WithAlpha`; the one in the browser is of piece 5, which has a value to give it ("Tests").
- **Rejected:** the fields, on driver 1; they would win if most colours let something through. The pointer, on 1 and 3.
- **Risks:** a new test asks for a `dtcg.Color`, and skips the veil. Nothing sees it; the doc of the reader says it. *A hope.* And a writer takes any alpha that Go code gives it, 0 and 1.2 too: the reader alone guards the range, and the schema refuses both in the file.
- **Confirmation:** `TestMeasureRefusesEachFaultByName`, `TestMeasureRefusesEachFaultOfAConstraintByName`, `TestGenerateRefusesWhatItCannotDerive`, `TestWriteRefusesAnInkThatLetsSomethingThrough`: each failed when its package was made to take such a colour.
- **Critique:** "Independent critique". Its strongest objection is the runner-up, the field with 0: it agrees with the choice, at a cost "a little larger than six tests".

### 2. What the list of the roles shows

- **Drivers:** 1. nobody takes the HEX for the whole truth; 2. one word for it, that of the views.

| Option | Nobody is misled | One word |
| --- | --- | --- |
| Status quo: such a role stops `task generate` | yes, with no list (tried) | – |
| The HEX alone | **no:** the veil reads as the page (tried) | – |
| **`` `#F3F1F4`, alpha 0.75 ``** (chosen) | yes, and the HEX is still a code of its own to copy | yes |
| `75%` after the HEX | yes | no: one number, written two ways |
| `#F3F1F4BF` | **no:** Qt reads another colour (tried in ADR 0151) | no |

- **Why it wins:** on both drivers; it loses on none.
- **Rejected:** `75%`, on driver 2; it would win if the views gave percents. The others, on 1.
- **Risks:** a reader does not know the word. The opening of the list explains it in piece 5, when a row has one; today it would explain nothing.
- **Confirmation:** `TestWriteGivesTheWholePage`, which failed with the alpha left out, and with `alpha 1` on each colour.
- **Critique:** finding 6.

### 3. Where a program is told

- **Drivers:** 1. a member of the schema is never without its words; 2. no sentence is false today.

| Option | Words with the member | True today |
| --- | --- | --- |
| Status quo: nothing until piece 5 | no: the schema has it, the page does not | yes |
| **One row in the table of `docs/program.md`, now** (chosen) | yes | yes: "Only a colour that lets something through has it" |
| The schema and the changelog alone | half: who writes a program in Qt starts from the page | yes |

- **Why it wins:** on driver 1. It loses on none, and costs one row beside another open work on that page.
- **Rejected:** the other two, on driver 1; they would win if the page were not the first thing a program's author reads.
- **Risks:** the page says what no colour has yet. The row says "only", and the changelog "no colour has one yet".
- **Confirmation:** `TestThePageOfAProgramTellsWhatTheFileCannot` holds the page, from before; the new test wants a row for `alpha`, `components` and `hex`. `colorSpace` has none, as today.
- **Critique:** findings 1 and 7.

### Small choices

- **0 and 1 are `Unsupported`, under 0 and over 1 are `Range`,** at `<token>.alpha`, with the number. The first two are valid in the format and left out by us; the others are no alpha.
- **`ErrPath` of the contrast keeps its name and says "path that names no whole color".** The other option, an error of its own, needs a second map of what is refused, for a message that already names the token.
- **The mix is said to be in sRGB,** since a program in linear light would get another colour. Drawn, the veil of light over ink is `#BBBABD` in the pinned browser and `#BCBABE` in Qt 6.10.2; mixed in linear light it would be `#D6D4D7`.
- **`internal/css` does not refuse an alpha on the page or on the ink of the page.** Nor does it check their contrast: a page at 0.75 was refused by `TestPairsHold`, `TestGapsHold`, `TestEveryRoleHasPair` and `TestPairsAreTheSignedOnes` (tried). A second check there would say it twice.

## Conflicts

- **Nothing silent against little code:** nothing silent wins. The field is shorter by a type and a function.
- **The words now against the words when they serve:** now, since a program finds the schema before the first veil.

## Pre-mortem

1. **The veil entered with no pair, and nobody chose it.** It held: the six tests follow.
2. **A program in Qt painted the page away,** since it read `hex` alone. The changelog, the page and the schema say it; nothing can check a program. ADR 0151 accepts it.
3. **`alpha: 1`, written by hand, stopped the generation, and nobody knew why.** The refusal says `Unsupported`, the token, `alpha` and the number.

## Doors and blast radius

- Every choice is a two-way door: internal types, a page to read, and a member that ADR 0151 decided, which closes at 1.0.0.
- If it is wrong: no user, no deployment. `task check` and `task test:unit` tell it.

## Surface

None: nothing listens, runs or keeps data.

## Data and code

None: the alpha of a colour is in `tokens/`; the code names no token.

## Tests

All are unit tests, in `task test:unit`.

| Test | What it holds |
| --- | --- |
| `TestLoadRefusesTokenFileByItsFault`: eleven cases, for the one of today | 0, 1, `1.0`, just under 0, just over 1, `1e999`, `null`, two texts, an alias, `$ref` |
| `TestLoadReadsAColorThatLetsSomethingThrough`, new | just over 0, just under 1, by an alias in its file and by a role |
| `TestWithAlphaTakesColorsAlone`, new | a whole colour gives 1; a weight and nothing give none |
| `TestSuiteFixturesEndAsExpected`: six rows of the official suite | five name what is refused next, the space or `hex`; `color-curly-brace-in-subvalue.json`, an alias as an alpha, is now `MemberType` |
| in `css`, new: `TestWriteSaysHowMuchAColorCovers`, `TestWriteComparesHowMuchAColorCovers`, `TestWriteRefusesAnInkThatLetsSomethingThrough` | the text in light, dark and a context; two alphas are two colours; no ink |
| in `views`: `TestWriteGivesTheWholeFile`, `TestWriteRefusesAStyleThatItCannotSay`; in `roles`: `TestWriteGivesTheWholePage` | the member; no ink; the cell |
| in `contrast`: the two of "Goals"; in `ramp`: `TestGenerateRefusesWhatItCannotDerive`; in `dtcg`: the refusals of `Write` | five cases, one, one |
| `TestViewsSchemaTakesItsEdges`, `TestViewsSchemaRefusesEachFault`, `TestViewsSchemaDescribesEveryMember` | 0.0001 and 0.9999; 0, 1, 1.2, −0.0001, a text, `null`; that it has words |
| `TestThePageAndTheChangelogNameEachMemberOfAColor`, new | the names, against the schema |
| the six of `tokens/` | as in "Goals" |

**Faults planted,** one at a time, by `source/faults.py`: 42, and 41 were caught. The one that passes makes `dtcg.Write` take such a colour: it reads its file back, and refuses it all the same.

**On the way, three things proved nothing, and changed:**

- a check of the kind of the number, which did nothing, is out;
- the three new cases of the gaps in `contrast` passed only because their fixture had no `veil`: it has one now, and they fail with the fault;
- a test held the sentence of the changelog word for word, against a rule of `.ai-docs/code/tokens/unheld.md`: it is out, and the words of `alpha` go on that list.

**Tried on the whole:** the tests of the module in a copy, and the Go linters: 0 issues, and one test red, `TestTheRepositoryHoldsNoOtherFont`, which needs the git repository that a copy has not. The two scripts, from `armorer/`, each into an empty folder outside the repo:

```sh
mise exec -- python3 .ai-docs/reports/designs/2026-12-30-strength-of-a-color/source/faults.py . <scratch>
mise exec -- python3 .ai-docs/reports/designs/2026-12-30-strength-of-a-color/source/veil.py . <scratch>
```

**Piece 5, laid over it** (tried):

- its three values give the text of ADR 0151 in the style sheet, an `alpha` in each of the 30 views with the HEX and the components of the page there, and the row of the list. A pair on the veil is refused by name;
- **eight tests fail, and piece 5 changes them:** `TestTokensAreTheSignedOnes`, `TestViewsHoldTheSignedColorsAndStylesAlone`, `TestSheetHoldsTheRolesAndTheLengthsAlone`, `TestBrandWritesEveryRoleButTheOneTheReadmeNames`, `TestChangelogNamesTheRoles`, `TestEveryRoleHasPair`, `TestOnlyTheColorsOfTheBrandAreWrittenByHand`, `TestTheListOfTheRolesHoldsEachLookOfAScreen`;
- **one stays green and never reads the veil:** the proof in the browser. `checkRoles` walks `signedRoles()`, the aliases, and `computed` asks for a whole colour. With the veil in both, and in the names that the page is asked for, the browser gives the right value in every view, and an alpha of 0.1 in the style sheet turns it red;
- the opening of the list of the roles says what alpha is.

**The open work on the web page,** as it was on 2026-12-30, not committed: the change goes in and its tests are green, but for one line of `CHANGELOG.md`, on the list of the roles. It stands beside a line they changed: a patch refuses it, and a hand puts it in.

## Plan

**1. `feat(armorer): say how much a colour covers in every output`** — `source/alpha.patch`, 25 files, then `task generate`, which changes nothing.

| File | What it gets |
| --- | --- |
| `internal/dtcg/color.go`, `read.go`, `value.go` | `Translucent`, `WithAlpha`, `readAlpha` |
| `internal/css/css.go`, `values.go` | the alpha after a slash |
| `internal/views/views.go`, `tokens/armorer.views.schema.json` | the member |
| `internal/roles/roles.go` | the cell |
| `internal/contrast/pairs.go` | the words of `ErrPath` |
| `docs/program.md`, `CHANGELOG.md` | the row; the member, what a reader of `hex` alone sees, and the list of the roles |
| the tests beside each, `internal/ramp/generate_test.go`, `internal/dtcg/testdata/dtcg-2025.10.expected.json`, and `tokens/{contrast,tokens,chromatic,views}_test.go` | "Tests" |

Docs, in the same commit, all in `.ai-docs/code/`:

- `internal/dtcg.md`: `:11`, `:26`, `:29` and `:91`, nine types, now ten; `:26-32`, who wants a colour asks for a `Color`, and so refuses this one, or for `WithAlpha`, with the reason of the type, that a test which skips what is no `Color` skips it, and that the reader alone guards the range; `:96`, `alpha` leaves the list; the row `color` of "The types". The line on who switches on the types, false before this work, is right since the commit of this report;
- `internal/contrast.md:79`, the words of `ErrPath`; `internal/css.md:161` and `internal/views.md:28` and `:55`, the member and the ink; `internal/roles.md:10`, the cell; `internal/ramp.md:56`, an end;
- `tokens/tests.md:145`, the pair is asked of such a colour too, and `:188`, what the browser does not read; `tokens/unheld.md`, "The colours", the words of `alpha` in the schema and in the changelog.

No ADR: 0151 decided the member, and the rest is a two-way door whose reason goes in the doc of its path. 0158 stays free.

## Rollout

- Nothing is released, and no generated file changes. After it, `task check` and `task test:unit` are green.
- To go back, revert the commit: until piece 5 no token needs it.
- **Left to main,** after the push: the checks of the whole repository.

## To decide

Asked of the session `manager-sessioni-claude`, which decided on 2026-12-30, delegated by the user.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | Where is a program told of `alpha`? | a row in `docs/program.md`, now | the same |
| 2 | How does the list of the roles say it? | `` `#F3F1F4`, alpha 0.75 `` | the same |
| 3 | Do the six tests that skip such a colour follow here, or in piece 5? | here | here, with the proof of what each skips ("Goals") |
| 4 | The level: normal, with one critic, or full? | normal, and no ADR 0158 | the same |
| 5 | A line for `/progetta`, below | add it now | **left out: a line of a skill needs the user's own yes.** The manager session takes it to them |

**The line proposed,** after finding 3 of the critic, which it would have caught. It goes in `.claude/skills/progetta/SKILL.md`, "Phase 4: decide", the last point, "What the design says of another work". Where it now reads "and each test that fails named, with what that work changes; all of it again after the last change of any draft", it would read:

> and each test that fails named, with what that work changes; then a wrong value is put in that data, and each test of its subject that stays green is named too; all of it again after the last change of any draft

No one-way door is left: ADR 0151 decided the member.

## Independent critique

- Level: normal, because every choice is a two-way door, and the one that closes at 1.0.0 was taken by ADR 0151.
- Critic: `.claude/agents/critic.md`.
- Count: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 163,778 tokens, 8 minutes.
- The brief and the reply, word for word: `2026-12-30-strength-of-a-color/critique.md`. The fixes are in the patch and in this report, and every check above is from after them. No critic read them.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the test of the sentence is out, and so are the words of `alpha` in `TestViewsSchemaSaysWhatAColorHolds`; the names stay | the rule and its six exceptions are in `.ai-docs/code/tokens/unheld.md`, "Why"; the sentence is a seventh | `held:` `.ai-docs/code/tokens/unheld.md` |
| 2 | Accepted: the fixture has a `veil`. Found here too, by the planted faults, while the critic read | `contrast takes a translucent` now fails in both tests of `contrast`, and before in one alone; the faults were planted again on the last patch: 42, 41 caught | `held:` `.claude/skills/progetta/SKILL.md`, "Each example a test refuses differs from an accepted one in one part alone" |
| 3 | Accepted: named for piece 5, with the change that makes the browser read the veil, tried | with the veil signed, `Browser` is green; with an alpha of 0.1 in the style sheet it is still green, and red once `checkRoles` and `computed` look at it | `bar:` the line proposed in "To decide", 5; no answer yet |
| 4 | Accepted: "The color and what is behind it are mixed in sRGB, as a browser does." | the old text, read again: "the two" follows "its components nor its hex" | `work:` one sentence of this schema |
| 5 | Accepted: the line of `dtcg.md` is corrected in the commit of this report, and the plan says so | `internal/css/values.go:108` switches on the types | |
| 6 | Accepted: the changelog names the `alpha` in the item on the list; the opening of the list is of piece 5 | `CHANGELOG.md`, "The list of the roles of colour", in the patch | |
| 7 | Accepted: the sentence is corrected | the test leaves out `colorSpace`, which has no row today | |
| 8 | Accepted: choices 2 and 3 have every part, and a cell says what was tried or inferred. The small choices keep one reason each | "An argued choice" of `.ai-docs/README.md` | |
| 9 | Accepted: the section is here | | |
| 10 | Accepted: "Summary" answers the clause, and the manager session took the level | "To decide", 4 | |
| 11 | Accepted, by the second of its two ways: the doc of the reader says that it alone guards the range | a second result beside the colour would give the style sheet two values to compare in place of one | |

### Rebuttal

None: no finding was rejected.

## Sources

Read or run on 2026-12-30:

- The system design; ADRs 0006, 0023, 0038, 0135, 0141, 0143 and 0151; the code, the tests and the docs of each path named here.
- Design Tokens, Color module 2025.10, at the commit the project pins, `882ebd67`, `technical-reports/color/color-type.md`: "alpha" is a number from 0 to 1, and 1 when it is left out; `hex` is of six digits "to avoid conflicts with the provided alpha value". Its schema, `tokens/testdata/dtcg-2025.10/format.json`.
- CSS Color 4, Candidate Recommendation Draft of 17 December 2026, at w3.org: the alpha of `oklch()` after a slash.
- Chrome Headless Shell 159.0.8154.112, which the project pins, and PyQt6 6.10.2: a translucent colour drawn over ink; in the browser, the computed value inside `light-dark()` too.
- The Figma file, read only: Brand Foundations and the five colour cards. Nothing there speaks of a transparency.
- Go 1.27.5 and golangci-lint, by `tools/checks/scripts/go/check`.

Not verified: a second browser; a program that reads the views with an alpha, beyond the mix drawn in Qt; `task test:unit` in the repository itself with the patch, run only in a copy.
