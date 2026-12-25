<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the full palette, 2026-12-25

- Skill: `/progetta`
- Commit: `6272340b` of the worktree `colour-families`. The two diffs start from `main` at `bc0afe2f`.
- Designs: increments 1 and 2 of `.ai-docs/reports/systems/2026-12-25-full-palette-2.md`, accepted and with its crit done. Where the two differ, on the words of the families, on the tests and on what each increment holds, this one wins.
- Takes the place of `.ai-docs/reports/designs/2026-12-25-chromatic-step-role.md`, which is not implemented (ADR 0130).

## Summary

- A second kind of rule in `internal/ramp`, a palette, gives ten families of colour their 133 steps. The eight steps written by hand leave; the same eight come out of the rule. No page, style sheet or view changes by a byte.
- Two pull requests: `feat(armorer): derive a palette from a rule`, 513 lines, then `feat(armorer): generate the ten families`, 947 lines and 1,492 generated. The linter of the repository finds nothing in either; the drafts of the system had 32 points in these two.
- Level: normal. The change is a two-way door that reaches the pipeline: no product reads a step, no role, value or pair of colours changes.

## Goals

The problem: the palette of ADR 0130 is decided and drawn, and `tokens/` still holds eight steps by hand. The drafts of the system work, but the linter refuses them and they came before the cleanup of the tests.

| Goal | Met when | Seen |
| --- | --- | --- |
| G1. Ten families, 133 steps, from one rule | the generated file is what the rule gives, and each value is the signed one | `TestGeneratedFilesAreInLine`, `TestTokensAreTheSignedOnes` |
| G2. The eight signed steps keep name and value | the same two tests, with the pairs measured on them | pass; `TestPairsAreTheSignedOnes` too |
| G3. Nobody who reads a role sees a change | `armorer.css` and `armorer.views.json` have the same bytes | SHA-256 `b23bcc8b671d…` and `66e2d02d80c9…`, before and after |
| G4. Who takes a step is known by name | a test lists the steps that a role takes, with the roles | 8 steps, 5 roles |
| G5. The violet stays the only strong signal, copper and violet stay for artwork | two tests | a role on `299.94`, on `59.94`, or on a new family of hue 290 is refused |
| G6. No point of the linter, each increment under 1,000 lines by hand | the linter of the repository, with its settings, on each increment | 0 and 0; 513 and 947 |

The request as a hypothesis:

| Part | Holds | What the design does |
| --- | --- | --- |
| "Close the 58 points of the linter" | the first round counted 58 in all four increments. The second counts 32 in these two and 65 in all four | closes the 32 of these two. The other 33 lie in increments 3 and 4, which wait |
| "Do not reopen the choices of the system" | but for one: the words of the families name roles, and the user had refused that on 2026-12-23 | Choice 3, asked to the manager session |
| "`worktree-test-suite-cleanup` comes in before" | it came in during this run, #298 | the diffs apply over it, with no change |
| "In `CHANGELOG.md` keep both lines" of `worktree-result-contract` | almost: the conflict also shows the old text on the primitives, which leaves | "Plan" says which lines stay |

## Non-goals

- The greys of the data in each kind of sight, and the four roles of equal series: increments 3 and 4 wait (the system report, "Plan").
- A way for an artwork to take a step: the first signed artwork writes it (ADR 0130).
- Taking out `TestChromaticNamesSayHueAndLightness`. The rule now makes each name, so the signed table sees what it sees. What leaves the suite is the subject of the cleanup of the tests.

## Choices

Drivers, in order: (1) a fault is seen, by name, before the merge (principles 4 and 11); (2) one source for each value (principle 9); (3) the least code to keep (principle 10).

### 1. How the code says a palette

| Option | 1 · Seen | 2 · One source | 3 · Least code |
| --- | --- | --- | --- |
| Status quo: eight steps by hand | yes | eight values by hand | none. Refused by the user (ADR 0130) |
| **`Palette` beside `Rule` in `internal/ramp`: both end in one `derive`** | yes: every refusal names its family | the ends, the round and the thirteen steps are written once | 126 lines changed in `rule.go`, 80 in `generate.go`; one new file of tests |
| One kind of rule for all: `Rule` with an optional hue and optional steps, in a list | optional members let a neutral rule with a fixed hue pass, unless the schema refuses each mix | in a list of plain rules the two ends, the round and the thirteen steps come ten times: 170 values in place of 17 | no second reader; the schema of the neutrals and their file change shape |
| A package of its own, `internal/palette` | yes | yes | it needs `findEnd`, `namedSteps` and `derive` of `ramp`, so three private functions become public |

- **Why it wins**: a palette is ten ramps that share their ends, and the code says that and no more: for each family it makes a `Rule` with the hue at both ends, and `New` and `At` do what they did. It loses on nothing here; it costs a second reader of twenty lines.
- **Rejected**: one kind of rule would win if a third ramp came with a hue that moves and a list of steps. A package of its own would win if something but a ramp needed families.
- **Risks**: a member left out of the file reads as its zero value in Go. Each is refused by name, tried one by one: no family or step (`ErrEmpty`), no description (`ErrDescription`), no hue (`ErrHue`), no peak (`ErrPeak`), no round (`ErrRound`), no path (`ErrPath`). A missing hue reads 0, so hue 0 is refused, in the code and in the schema: 0.01 says the same red. `$schema` is left to the schema, as for the neutrals. So is a step written twice: the code gives it once, as it does for a step that two roles name.
- **Confirmation**: the tests of `palette_test.go`; 25 faults planted in the three files of `internal/ramp`.

### 2. What "round" means

| Option | 1 · Seen | 2 · One source | 3 · Least code |
| --- | --- | --- | --- |
| Status quo: how many decimals | with three decimals, five of the eight signed steps move: `27.42` would be 0.088 and not 0.09 (tried) | one meaning | none |
| **What a step is a whole multiple of: 0.005, 0.0001** | the same tests | one meaning, for both rules | 19 lines changed in `ramp.go`; the neutral rule writes 0.0001 where it wrote 4 |
| Multiples for the families, decimals for the neutrals | yes | two meanings of one word, side by side | the neutral rule stays; two functions that round |

- **Why it wins**: the signed chromas are multiples of 0.005, which no number of decimals can say. One word keeps one meaning.
- **Rejected**: the third option loses on driver 2.
- **Risks**: a multiple as 0.003 divides 1 in no whole number of parts, so its last digit would depend on the division. The code and the two schemas take only a whole part of 1 from a billionth to a tenth, which are the one and the nine decimals of before. The 22 neutrals keep their bytes.
- **What it does not refuse**: a hue of a family finer than its round, 27.004 with 0.01, gives 27. The rule states the round of the hue as it states that of the chroma, and the signed table has 27.
- **Confirmation**: `TestNewRefusesRuleThatDoesNotFitItsEnds`, with 1/9 and 1/1,000,000,001 as the nearest values refused; the schemas refuse 0.101 and 0.99 billionths; the check of the generated file.

### 3. What a family says of itself

The system wrote "Red, the hue of an error and of Delete." and "Olive. No role takes it.", with a test that ties the words to the roles. **On 2026-12-23 the user had decided that "a primitive does not name the roles that use it: that would be false as soon as one moves"** (`.ai-docs/code/tokens.md`, "The descriptions"; `.ai-docs/reports/designs/2026-12-23-token-source.md`, "To decide", where option b named the roles). Neither the crit nor this session had seen it: this design did, reading the docs of the paths.

| Option | Decision of the user | 1 · Seen | 3 · Least code |
| --- | --- | --- | --- |
| The words of the system, with their test | broken | the words are compared with a copy of themselves | about 75 lines |
| **The hue, and what is true of it whoever takes a step** | kept | who takes a step is a list in a test, not a sentence | none |

- The ten: "Red.", "Copper, the hue of Resonance Ember, for artwork.", "Amber.", "Olive.", "Green.", "Teal.", "Azure.", "Slate, the hue of Flux Blue.", "Violet, the hue of Signal Violet, for artwork.", "Rose." Azure, and Slate as the hue of Flux Blue, stay as decided.
- **The facts under the words have a test**: the three hues that a brand colour gives (`TestThreeFamiliesHaveTheHueOfABrandColor`), and "for artwork", since no role may take the two. That is of the hues, not of the sentences. The schema holds the form: a capital, a full stop, no digit and no per cent.
- **What no test holds**: the words. Three false ones were planted, and all three pass: "Mint." for "Green."; "Teal, the hue of Flux Blue.", a brand colour on the wrong family; and "Red, the hue of an error.", a role, against the decision of the user. A person who reviews the rule reads them, ten lines, as for every other description since the cleanup of the tests ("Words get no test of their own").
- The plates of the system stay: `options.png` and `now.png` explain what a family serves today, in words of their own, and quote no description (looked at again).

### 4. How the tests hold the palette

| Option | 1 · Seen | 2 · One source | 3 · Least code |
| --- | --- | --- | --- |
| The tests of the system: 133 literal rows, 125 rows of HEX, the 125 steps with no role, the words, the rule derived again | yes | the generated file is derived twice; the same fact in two lists | 521 lines in the drafts of the system |
| **One row of signed chromas for each family; the 8 steps that a role takes, with the roles; no colour by hand but the brand** | yes: every fault that the first catches but the words | the signed table and the check of the generated file are the two witnesses, as for the neutrals | 343 lines |
| The check of the generated file alone | no: a peak changed with its file regenerated is seen by nobody, but where a role or a pair stands on it | yes | least |

- **Why it wins**: a list of 8 says who takes what and leaves the other 125 out by itself. ADR 0130 asked for the 125, so its line changes with this design.
- `TestOnlyTheColorsOfTheBrandAreWrittenByHand` is wider than what ADR 0130 asked, "a colour with no role outside the list is refused": it refuses a grey, a red and a role with a value of its own, with or without their signed row.
- The HEX table keeps the rows it has: a test asks one for each signed colour but the steps of the families, and the test of the views asks one for each colour that a role shows. The other 125 steps get none, since no file writes their HEX, and the conversion has tests of its own.
- **Each limit is a function, tried on both sides of its edge**: 75% of the violet, 15 degrees from copper and from violet, and the chroma of 0.03 under which a colour is a grey. Read on the signed values alone, any of the three could be loosened with every test green (tried).
- **Rejected**: the last option would win if nobody signed the families.
- **Risks**: the signed table makes the path and the lightness from the step, as the code does. A fault in both would hide: `TestChromaticNamesSayHueAndLightness` reads them apart.

### 5. What each pull request holds

| Option | Each part has who reads it | Lines by hand |
| --- | --- | --- |
| The cut of the system: the rule file and its schema in the first | no: for one pull request ten peaks stand in a file that no code reads and no test compares | 782 and 817, in the drafts of the system |
| **The code in the first, the data in the second** | yes: the reviewer sees the rule beside what it makes | 513 and 947 |
| One pull request | yes | 1,460: over the limit of the request |

- **Risk**: the first adds a function that nothing calls until the second. Its tests call it, and the second follows at once; if it never came, the first would be reverted.

### 6. What the command leaves out when it derives a file

`Declared` left out one file, the one being made. With two generated files of steps:

| Option | 1 · Seen | 3 · Least code |
| --- | --- | --- |
| Each leaves out itself alone | a families file broken by a merge stops the neutrals, and `task generate` cannot mend either (tried: "the families are broken") | none |
| **Each leaves out both** | a broken or missing one is made again, in any state of the other | `Declared` takes a list; 24 lines with `leaveOut` |
| One generated file for both ramps | the same | one file fewer, but the rule of the neutrals and of the families would share a header and a diff |

- **Confirmation**: the new case of `TestRunNeverReadsTheFileItMakes`; `TestDeclaredOpensNoneOfTheFilesLeftOut`. A name that the document does not have is still refused.

## Conflicts

A fault seen against the least code: seen wins, but where two tests saw the same fault, one leaves. The richness of the palette against principle 10 was settled by the user (ADR 0130).

## Pre-mortem

Six months later this was undone, because:

1. **Two branches changed a role, the generated files came out of the merge with marks of conflict, and `task generate` refused to run.** It was so in the draft when only one file was left out. Changed: Choice 6.
2. **A role that took another step asked for so many edits that people went round the palette.** Counted in a copy, with the success moved to `150.38` in light: the line of the theme, its signed role, its HEX, its six pairs and the list of the taken steps, then `task generate`. A step by hand asked for the same but the list, and for its value, its words and its signed row too. Nothing changed.
3. **Somebody changed a peak by taste, and 1,492 generated lines hid it in the review.** The signed table has one row for each family: the same change shows there as one row, and `TestTokensAreTheSignedOnes` names each step that moved.

## Doors and blast radius

- **One-way doors: none.** No product reads a step, a rule or the generated families. Nothing is released (ADR 0011). Each increment is reverted, the second before the first.
- Reached: the checks of a pull request, and who works on the tokens. If the generator were wrong, `generate:check` and the unit tests stop the pull request; the style sheet and the views would not move, since they hold the roles alone.

## Surface

None.

## Data and code

One deployment. The hues, the peaks, the steps, the round and the words are data, `tokens/rules/chromatic.json`; the shape of a ramp is code, and names no colour, group or role (principle 12).

## Tests

All unit tests, in seconds, on the machine of the user and in CI. **63 faults were planted in the rule, the roles, the generator, the command and the tests; 60 were caught.** The three that pass are the words of a family, as Choice 3 says. With none planted, nothing fails (`source/results/faults.txt`, by `source/faults.py`).

| Test | Holds | A fault it caught |
| --- | --- | --- |
| `TestGeneratePalette…`, four, and `TestReadPalette…`, two | Choice 1 | the steps that roles name are lost; the hue of the dark end stays its own; a whole turn is taken; one name for two families |
| `TestNewRefusesRuleThatDoesNotFitItsEnds`, `TestNewTakesRuleAtTheEdges` | Choice 2 | a round over a tenth, under a billionth, of 0, or no part of 1 |
| `TestNeutralSchema…`, `TestChromaticSchema…` | the form of the two files | each keyword of the schema of the families taken out, and each limit moved by 2%: 91 planted, 91 caught (`source/results/schema.txt`) |
| `TestTokensAreTheSignedOnes` | the 133 steps | a peak weaker or moved, a step more or less, a hue a degree away |
| `TestRolesTakeTheListedStepsOfTheFamilies` | Choice 4, G4 | a role takes a step that no role has |
| `TestOnlyTheColorsOfTheBrandAreWrittenByHand` | Choice 4 | a red by hand with its signed row, in a group of another name |
| `TestSignalVioletIsTheOnlyStrongColor` | no colour over 75% of the chroma of the violet | the peak of the violet family at 0.15 |
| `TestNoRoleTakesAHueOfTheArtwork` | no role on copper or violet, nor within 15 degrees of either | nine roles on the palest violet, near a grey; a new family of hue 290 |
| `TestLimitsOfTheColorsStandAtTheirEdge` | the limits of the two rows above | 76% for 75%; 14 and 16 degrees for 15; 0.031 for 0.03; the two families no longer refused by name |
| `TestSignedColorsHaveTheirSignedHex` | Choice 4 | the HEX of Resonance Ember or of Paper White is lost |
| `TestThreeFamiliesHaveTheHueOfABrandColor` | Choice 3 | the hue of Slate moved with its row |
| `TestDeclaredOpensNoneOfTheFilesLeftOut`, `TestRunNeverReadsTheFileItMakes` | Choice 6 | the second file left out is read |

Checks that leave, and what sees their fault now:

| It leaves | Its fault, planted | Seen by |
| --- | --- | --- |
| `TestChromaticStepsKeepToTheBrand`: a step as vivid as the violet; the line of structure with another hue | both | `TestSignalVioletIsTheOnlyStrongColor`, stricter; `TestThreeFamiliesHaveTheHueOfABrandColor` |
| of the system: `TestChromaticRuleGivesTheSignedSteps`, `TestEveryFamilyHasTheSameSteps` | a weaker peak; a step more, a step less | `TestTokensAreTheSignedOnes` |
| of the system: `TestStepsWithNoRoleAreTheListedOnes` | a role takes a waiting step | `TestRolesTakeTheListedStepsOfTheFamilies` |
| of the system: `TestFamiliesSayWhoTakesThem` | the green says it is the hue of an error | **nobody**: Choice 3 |
| `TestSignedColorsHaveTheirSignedHex`, which asked a HEX of every signed colour | a row of a brand colour, of a neutral or of a taken step is lost | the same test, and `TestViewsHoldTheSignedColorsOfTheRolesAlone`. A step that no role takes has no row |
| of the design of the step and its role: `TestEachColorStepHasARole` | a colour by hand with its signed row | `TestOnlyTheColorsOfTheBrandAreWrittenByHand` |

## Plan

The diffs hold the code, the data and the tests of each increment, not its docs. They apply from the root of the repository, on `main` at `bc0afe2f`, which holds the cleanup of the tests.

### 1. `feat(armorer): derive a palette from a rule`

430 lines added, 83 removed. `git apply armorer/.ai-docs/reports/designs/2026-12-25-full-palette/source/increments/1-rule.diff`.

| Files | What each gets |
| --- | --- |
| `internal/ramp/rule.go` | `Palette`, `Family`, `ReadPalette`; `Round` as multiples; `ErrRound` in place of `ErrDecimals`, and `ErrDescription`, `ErrEmpty`, `ErrHue` |
| `internal/ramp/generate.go` | `GeneratePalette`; `derive`, which it shares with `Generate` |
| `internal/ramp/ramp.go` | the round to a multiple |
| `tokens/rules/neutral.json`, `neutral.schema.json` | 0.0001 and 0.01 where they had 4 and 2 decimals; the same steps |
| `internal/ramp/palette_test.go`, new; `ramp_test.go`, `rule_test.go`; `tokens/neutral_test.go`; `cmd/generate/main_test.go` | the tests |

Docs: `.ai-docs/code/internal/ramp.md` (the two kinds of rule, the round and why a whole part of 1, the refusals); in `.ai-docs/code/tokens.md`, "The neutral rule", "the decimals each step keeps" becomes what each step is a whole multiple of; in `.ai-docs/overview.md`, the row of `internal/ramp/`, which gives "a token for each step the others name": a palette also makes those that nobody names.

### 2. `feat(armorer): generate the ten families`

741 lines added, 206 removed, and `generated/chromatic.tokens.json`, 1,492. `git apply armorer/.ai-docs/reports/designs/2026-12-25-full-palette/source/increments/2-families.diff`, then `task generate` in `armorer/`.

| Files | What each gets |
| --- | --- |
| `tokens/rules/chromatic.json`, `chromatic.schema.json`, with their `.license` | the ten hues with their peaks and words; the thirteen steps |
| `tokens/primitive.tokens.json` | the eight steps leave |
| `tokens/armorer.resolver.json` | the set `primitive` names the third file. Its description stays: "the chromatic steps" is still true |
| `cmd/generate/main.go`, `scripts/generate` | the fourth file, made after the neutrals and before the style sheet |
| `internal/dtcg/dtcg.go`, `open.go` | `Declared` leaves out a list of files |
| `tokens/theme/light.tokens.json`, `dark.tokens.json` | the corrected words of the filled Delete |
| `CHANGELOG.md` | the families, the primitives, and the words of Delete |
| `tokens/chromatic_test.go`, new; `tokens_test.go`, `views_test.go`; the tests of the command and of the reader | the tests |

Docs, each line that the increment makes false:

- `.ai-docs/code/tokens.md`: the table of the files; "The generated neutrals are the second source"; a section on the families beside "The neutral rule"; in "The descriptions", what a family says.
- `.ai-docs/code/tokens/tests.md`: the two witnesses, now of the families too; the line on the quiet steps and on the line of structure; the limits of the colours, beside those of the motion; the schema of the families in the line on `schema_test.go`; what derives the neutrals without the generated file; the words of a family among what no test holds.
- `.ai-docs/code/cmd.md`: the files it prints; what it leaves out when it reads. `.ai-docs/code/internal/dtcg.md`: `Declared`. `.ai-docs/code/scripts.md`: the row of `generate`, the order of the list, the time of the four files.
- `.ai-docs/overview.md`: "three files are generated", with their list, and the rows of `tokens/` and `cmd/generate/`.
- `.ai-docs/topics/design.md`, "Engine": the chromatic steps leave the authored list, the rule of the families joins that of the neutrals, and "decided, not built yet" goes; "The source": the rule of the families is by hand, and its steps are generated. The file is at its limit of 300 lines: what comes in takes the place of what goes. `.ai-docs/topics/colour.md`: "Decided, not built yet".
- `CLAUDE.md` and `AGENTS.md`, the same bytes: "What Armorer is" says "the generator of the neutrals", and "the docs" of "Commands" and the row of `tokens/` in "Map" name the neutral rule alone.

ADRs: none new. ADR 0130 is not on `main` yet, and this run changed its lines on the list, on the words and on the names of the tests, with its row in the register.

**Other works**, each merged over both increments, with the unit tests run after (`source/results/merges.txt`, by `source/merges.sh`):

| Work | What comes out |
| --- | --- |
| `worktree-type-tokens`, `a1fec9af`; `worktree-result-contract`, `30b1de11` | each a conflict in `CHANGELOG.md` alone; settled as below, every test passes |
| `worktree-render-command`, `18e6ee4e`; `worktree-person-and-machine-4`, `74b9b794` | no conflict; every test passes |
| the tokens of space and shape, `space-tokens` | started during this run, with nothing to merge yet: not tried. Its session has the list of the lines that the palette changes |

In `CHANGELOG.md` stay the new entries of each work, and one entry on the primitives: the old one, which starts "The primitives under the roles, which no product reads: the brand colours, the chromatic", goes. **No test sees it when both stay** (tried). With the type, the one that stays names "the four faces and their three weights" too: who comes second writes it.

**Later**: the draft of increment 3 of the system applies over these two as it is. That of increment 4 is to be made again: it stops on `cmd/generate/main.go`, `palette_test.go`, `chromatic_test.go`, `neutral_test.go` and `rules/chromatic.json`. Its words of the four families, "a series among equals", are no longer written (Choice 3).

## Rollout

Nothing is released and nothing runs. After each merge the owner runs `task generate:check` and `task test:unit` in `armorer/`. The signal to go back is a red check on `main`: revert the second, then the first. The first alone stays green.

## To decide

Asked to `manager-sessioni-claude`, on the delegation of the user, on 2026-12-25.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | The words of a family: A, its hue and what is true of it whoever takes a step, with a list of the 8 taken steps in a test; B, those of the system, as an exception to the decision of the user of 2026-12-23, on the user's own yes | A | **A**, by the manager session: "the decision of the user of 23 December stays: a primitive says its hue, not who uses it". It also asked to keep the plates, which explain, and to write that the crit and this session had missed it |

**What still waits for the user, from before this design**: how many families, and which (ADR 0130, "to be confirmed by the user"); the words of the filled Delete, which the design of the step and its role left to be signed, and which increment 2 ships. The manager session accepted both on the delegation of the user. They do not hold the work back: both are two-way doors, and it is the user who opens and merges each pull request, with the ten rows and the sentence in its diff.

**One line proposed for the bar of `/progetta`**, which waits for the yes of the user beside the seven of the system report. In "Phase 2" of `.claude/skills/progetta/SKILL.md`, after "each line it makes false is in the plan": "The plan lists each place that the search found, by file and line, and those it leaves as they are with the reason." It would have caught finding 4: a search on "neutral", "chromatic" and "no role" finds four of its five places, and the draft listed none.

## Independent critique

- Level: normal, because it is a two-way door that reaches the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 207,680 tokens, 3.9 minutes, counted after the pause that a usage limit made; what ran before it was not counted.
- Brief and reply, word for word: `.ai-docs/reports/designs/2026-12-25-full-palette/critique.md`. No critic saw the fixes: the planted faults did.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important: `isStrong` and `isOfTheArtwork` are functions, tried on both sides of each edge by `TestLimitsOfTheColorsStandAtTheirEdge` | five loosened limits planted, five caught: `faults.txt` | `held:` `.ai-docs/code/tokens/tests.md`, "each limit is a function of its own". The next rung is a test, and it is here |
| 2 | Accepted, important: a billionth is the least, in the code and in both schemas | 1/1,000,000,001 and 0.99 billionths are refused; the limit moved to 1e-10 is caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a check that is moved or removed keeps what it proved before. The next rung is a test, and it is here |
| 3 | Accepted, important: the test asks a HEX for each signed colour but the steps of the families | the two rows of the critic taken out, each caught; the row of a taken step, caught as before | `held:` the same line; the same |
| 4 | Accepted, important: the register is corrected in this run; the four other places are in the plan | each read; the search run again on "neutral", "chromatic", "three files", "decimals" and "no role" | `held:` `.claude/skills/progetta/SKILL.md`, "each line it makes false is in the plan". It came back (`.ai-docs/reports/reviews/2026-12-24-design-resolved-views-list.md`, A3), so the line above is proposed |
| 5 | Accepted, important: the description of the set `primitive` is left as it was, so one of the two conflicts goes; the other is in the plan, with the entry that stays | "Other works", run again on the commits of today: `merges.txt` | `work:` the branch moved between the draft and the critique |
| 6 | Accepted: the three false sentences are planted, and named as what no test holds. No test ties a name of the brand to its family: words get no test of their own | `faults.txt`, "in the words of a family" | — |
| 7 | Accepted: the lines are counted again by `git apply --numstat` on the final diffs, and the faults of `internal/ramp` are 25 | "Plan"; `faults.py` | — |
| 8 | Accepted: the test hands no family when the list is empty | an empty list planted: two tests of the schema and the generated file refuse it, and nothing panics | — |
| 9 | Accepted by saying why both stay: Choice 1 on the step written twice, Choice 2 on the hue finer than its round | the signed table holds the hue that comes out; the schema refuses a step written twice | — |
| 10 | Accepted: the paths start from the root of the repository, each file has its licence, and each script finds `env.sh` beside itself | both commands run as written, in a clone of `main` with this folder in it | — |
| 11 | Accepted: "What still waits for the user" | ADR 0130, "Decided by" | — |

## Sources

Read on 2026-12-25.

- The system and its first round, `.ai-docs/reports/systems/2026-12-25-full-palette-2.md` and `2026-12-25-full-palette.md`; its crit, `.ai-docs/reports/crits/2026-12-25-design-systems-full-palette.md`; the design it replaces, `.ai-docs/reports/designs/2026-12-25-chromatic-step-role.md`; the design where the user decided the words of a primitive, `.ai-docs/reports/designs/2026-12-23-token-source.md`, "To decide". The plates `now.png` and `options.png`, looked at again.
- ADRs 0011, 0020, 0022, 0023, 0024, 0035, 0038, 0120, 0129, 0130; the docs of each path the diffs touch.
- The cleanup of the tests, first as a branch at `debe82b2`, then in `main` as #298: its diff and its new lines in `.ai-docs/code/tokens/tests.md`. The faults were planted on the code with the branch in it, which is the same, file by file, as the one over `main` at `bc0afe2f` (`diff -r`).
- Go 1.27.5, by `go doc` of the pinned toolchain: `encoding/json/v2` (`Unmarshal`, `RejectUnknownMembers`), `math.Round`, `slices.DeleteFunc`.
- golangci-lint 2.16.0 with `../tools/checks/config/go/golangci.yml`; Biome, ShellCheck, shfmt and REUSE by the scripts of `../tools/checks/`.
- Chrome Headless Shell 159.0.8154.112 for the tests in the browser.

Not verified: `task check` and `task test:unit` on the two increments as `task` runs them, since mise does not trust the settings of a scratch copy. The same tests, linter and formats were run there one by one, and the four generated files compared with what the command prints. A package of its own for the palette (Choice 1) and one generated file for both ramps (Choice 6) were weighed and not built.
