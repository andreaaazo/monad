<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the full palette, second round, 2026-12-25

**No page changes with what ships now; a page changes the day a chart with two to four equal series is signed, and that chart alone.**

- Skill: `/direzione-critica`, which made the fixes in its own run, as the manager session asked for the user
- Commit: `789f5dc7` of the worktree `colour-families`; the drafts of the code tried on `main` at `4f1d2c39`
- Answers: `.ai-docs/reports/crits/2026-12-25-design-systems-full-palette.md`, all 20 findings
- First round: `.ai-docs/reports/systems/2026-12-25-full-palette.md`. It stands for what this one does not repeat: "What complete means, beside other systems", "The two answers", "Categories", "The guard", "What waits". Where the two differ, this one holds, and **this one alone holds the plan**.

## Summary

- Ten whole families of colour, 133 steps, from one rule; the eight signed steps come out the same. No value and no token name differs from the first round.
- What changed: which increments ship, the words, the plates, and what the first round left unsaid. **Increments 1 and 2 ship now. Increment 3 waits, and ships just before the fourth.**
- Level: full, as the first round.

## What changes, for whom, and when

`now.png` shows it. Checked file by file between `main` and the drafts:

| Who | With increments 1 and 2 | With the chart of equal series, increments 3 and 4 |
| --- | --- | --- |
| The reader of a page | **nothing**: the style sheet is the same bytes | that chart may have four quiet colours; every other page stays |
| Who builds a product | the style sheet and the JSON of the views: the same bytes. `README.md`: the same. `CHANGELOG.md`: ten families are named, and "no page changes" | one property more, `--color-data-category`, with its section in `README.md` |
| Who makes Armorer | `tokens/generated/chromatic.tokens.json` in place of eight steps by hand; the rule and its schema; one corrected sentence on the filled Delete, in both themes | four roles, their pairs, the distances between series |

The colour that a page shows is a role. A family is what a role is chosen from: it reaches a page only when a role takes one of its steps, and each such role is designed and signed by itself.

## Goals

The seven of the first round, with two corrected:

| Goal | How it is told | Result |
| --- | --- | --- |
| Data has hues that mean no state | a test on who takes each family | the hues 110, 195, 245 and 340 have no role today. **The test that a state never takes them comes with increment 4**, not before |
| Who opens the tokens reads what is true | a test holds the words of each family to the roles that take it | new, in increment 2 |

## Non-goals

Those of the first round. Two more:

- A hue moved so that two families stand further apart: four of the five hues in the two nearest pairs are signed or belong to the brand. Moving azure to 235 would take its nearest distance from slate, over steps 38 to 79, from 0.023 to 0.031, and that from teal from 0.042 to 0.033, as the visual critic measured.
- A route for artwork to take a step, before there is an artwork: "Artwork", below.

## Colour

### The families, their names, and what they say

The name in words is for people, on a plate and in a description. The name in the tokens is the number: `primitive.chromatic.245.52`. `options.png` prints both.

| Family | Number | The description that ships with increment 2 |
| --- | --- | --- |
| Red | 27 | Red, the hue of an error and of Delete. |
| Copper | 59 | Copper, the hue of Resonance Ember. For artwork: no role takes it. |
| Amber | 80 | Amber, the hue of a warning. |
| Olive | 110 | Olive. No role takes it. |
| Green | 150 | Green, the hue of a success. |
| Teal | 195 | Teal. No role takes it. |
| **Azure** | 245 | Azure. No role takes it. |
| Slate | 274 | Slate, the hue of Flux Blue and of structure. |
| Violet | 299 | Violet, the hue of Signal Violet. For artwork: no role takes it. |
| Rose | 340 | Rose. No role takes it. |

- **Azure was "Blue".** The blue of the brand is Flux Blue, whose family is Slate: who looked for it took the wrong row, the more vivid of the two. Only the word changes.
- **A description says what is true with the increment that ships it.** Four families said "a series among equals", a role that does not exist before increment 4, which now brings those words with the roles.
- The generated file says it at its top: "No product reads a step: take a role."
- "Every family has the same steps" is true of the thirteen on the grid. Red has two more and slate one, which roles named before the rule: `27.42`, `27.47`, `274.72`.

Hues, peaks and the shape of the chroma are those of the first round, "The rule".

### Which families tell two things apart

Distance in OKLab between two families at the same step, in typical sight, on the colours as sRGB shows them (`source/results/near.txt`). 0.02 is one just noticeable difference; 0.04 is the least the project asks of two series.

| Neighbours | 24 | 38 | 45 | 52 | 64 | 74 | 84 | 94 | Steps under 0.04 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Copper, amber** | 0.011 | 0.017 | 0.024 | 0.026 | 0.033 | 0.030 | 0.020 | 0.008 | 13 of 13 |
| **Azure, slate** | 0.015 | 0.023 | 0.032 | 0.036 | 0.042 | 0.032 | 0.019 | 0.007 | 11 of 13 |
| Amber, olive | 0.016 | 0.026 | 0.032 | 0.039 | 0.045 | 0.043 | 0.024 | 0.010 | 9 of 13 |
| Red, copper | 0.026 | 0.045 | 0.053 | 0.066 | 0.058 | 0.044 | 0.026 | 0.011 | 6 of 13 |
| The other six | | | | | | | | | 4 or 5 of 13 |

- Of all 585 pairs of families at one step, 116 are under 0.04 and 27 under 0.02. At step 94, 44 pairs of 45 are under 0.04; at 24, 17; at 89, 15; from 45 to 79, four at most, and none under 0.02.
- **The rule that follows: two neighbours never tell two things by colour alone, and a ground or a pale mark never says which family it is.** The plate says it. No test can hold it, since it is about how a page uses two roles; the test of increment 3 holds it for the series of a chart, the one place where several hues stand together.
- The four hues chosen for equal series are not touched by this: at the steps chosen for them the nearest two are 0.123 apart in light and 0.082 in dark.
- **Ten families are ten hues, not ten signs.** They serve a role that needs a hue; they do not promise ten categories.

### Artwork

Copper and violet hold 26 steps for artwork, and no role may take one. What the first round left open:

- **How an artwork gets a value.** No product file holds a step, so today it has no way. The first artwork that is signed writes that way in its own design: whether a drawing copies the value and names its step, or a file is generated for it. It is not built before (principle 10).
- **When they leave.** A family with neither a role nor a signed artwork a year from now leaves the rule. The first round counted roles alone, which would always have removed these two.
- **The refusal has no hole any more.** The test refused a role within 15 degrees of either hue, but let pass a colour nearly grey: `299.94` and `59.94` went through. It now refuses by name any role on a step of the two families.
- Beside a state: copper 45 is 0.024 from the warning in light, amber 45, and copper 84 is 0.020 from the one in dark (0.018 before the rounding to 8 bits). ADR 0129 had refused the family for that reason. An artwork with copper never stands beside a warning without its icon and its word, which ADR 0041 asks of every state.

### What each step can do

The table of the first round, now on `options.png` under the steps, for the page in light and in dark. It is a map for the next role, never a permission.

## Tokens

As the first round, but for the words above. No role enters now: `color.data.category.1` to `.4` are chosen and wait.

## Governance and doors

| Choice | Door | Why |
| --- | --- | --- |
| The rule, the families, their words | two-way | products read no step; the file is generated |
| A year for a family with no role and no artwork | two-way | its row leaves the rule |
| Four roles, `data-category`, `data-marker`, `data-name` | one-way once 1.0.0 is out | they wait: nothing of them ships now |

## Pre-mortem

The first and the third reason of the first round, corrected:

1. **Someone wants more colour on a page, and says "the palette has it".** The steps are in no file that a product reads, and the generated file says to take a role. **Until increment 4 a test refuses a family by meaning for copper and violet alone.** For the others a role that takes a new step fails on two lists, the steps with no role and the words of its family: its author has to change both by hand, and a person sees it.
2. Peers where there is a subject: as before.
3. **The steps wait for ever.** 125 have no role: 99 of the other eight families, 26 for artwork. After a year the families that nobody took are cut.

A fourth, from this crit: **the user signs a rich palette and sees no colour.** The sentence at the top, `now.png` and the heading of `options.png` say it before anything else.

## Tests

Unit tests, in seconds. Each increment passes every test alone, on `main` at `4f1d2c39`. Every fault below was planted in a copy:

- **The first two increments: 15 planted, 15 caught**, and nothing fails with none planted (`source/results/faults-two.txt`).
- All four: 45 planted, 45 caught (`source/results/faults-four.txt`).

What the crit added, all in increment 2:

| Test | What it holds | A fault it caught |
| --- | --- | --- |
| `TestFamiliesSayWhoTakesThem` | the words of each family, and the roles that take it | green says "the hue of an error"; violet says "any page may use it": **no other test sees either**; a family with "no role takes it" is taken |
| `TestSignalVioletStaysTheOnlyStrongSignal`, by name too | no role on a step of copper or violet | nine dark roles on `299.94`; the same on `59.94` |

What only a person can check is what the first round says, and one thing more: whether an artwork uses copper beside a warning.

## Plan

Each is a pull request that is green alone; they are reverted from the last back. Lines by hand, added and removed; the generated files apart. The diffs are in `source/increments/`: drafts, whose form `/progetta` settles. The linter of the repository finds 32 points in the first two and 65 in all four.

| # | When | What ships | Files | Lines | Generated |
| --- | --- | --- | --- | --- | --- |
| 1 | **now** | `feat(armorer): derive a palette from a rule`. The rule file and its schema, the reader and the generator of a palette, one meaning of "round" in both rules. It generates nothing yet: with the second it would be 1,599 lines | `internal/ramp/`, `internal/dtcg/`, `tokens/rules/`, `chromatic_test.go`, `neutral_test.go` | 782 | none |
| 2 | **now** | `feat(armorer): generate the ten families`. They take the place of the eight steps by hand; the words of each family and their test; the list of the steps with no role; the corrected words of Delete; the changelog says that ten families exist and that no page changes | `cmd/generate/`, `scripts/generate`, the resolver, `primitive.tokens.json`, `chromatic_test.go`, `tokens_test.go`, `views_test.go`, the words in `tokens/theme/`, `CHANGELOG.md` | 817 | `chromatic.tokens.json`, 1,492; sheet and views the same bytes |
| 3 | waits, just before 4 | `feat(armorer): hold the greys of data apart in each sight`. The distance in five kinds of sight, and the constraint `told` | `internal/vision/`, `internal/contrast/`, `constraints.json` and its schema, two tests | 460 | none |
| 4 | waits for a signed chart of equal series | `feat(armorer): give equal series a hue`. As the first round, with the words of the four families | as the first round, and `tokens/rules/chromatic.json` | 717 | `armorer.css`, 50; the 52 descriptions of the four families |

- **Why the third waits.** It would catch nothing today. Of the 154 sets of four greys that the order of the roles (Lc 8 between neighbours) and the least of a mark (Lc 45) let pass, 100 in light and 54 in dark, none has two greys under 0.04 in any sight: the nearest are 0.060 and 0.041 (`source/results/greys.txt`). It works only on hues, so it ships with them.
- The docs of each path in `.ai-docs/code/` change with their increment. The second also changes "Engine" of `.ai-docs/topics/design.md`, which still says that the chromatic steps are authored by hand, and "Decided, not built yet" of `.ai-docs/topics/colour.md`.
- **Commands.** Now: `/progetta .ai-docs/reports/systems/2026-12-25-full-palette-2.md 1`, then `2`. Later: `/sistema-progetta a chart that draws two to four equal series together, with the hues of .ai-docs/reports/systems/2026-12-25-full-palette-2.md`; once the user has signed it, `/progetta .ai-docs/reports/systems/2026-12-25-full-palette-2.md 3`, then `4`.
- **Other works**, tried with `git merge-tree` today against the first two increments and against all four. Two conflicts, both small: `worktree-result-contract` at `908ff892` in `CHANGELOG.md`, where both add a bullet; `worktree-test-suite-cleanup` at `debe82b2` in `neutral_test.go`. None with `worktree-type-tokens` at `bdd7415d`, `feat/keep-secrets-with-their-person` at `4ac9e992`, `docs/study-large-design-systems` at `1cc04b45`, `docs/audit-the-armorer-tests` at `2d913173`, `worktree-quality-audit` at `b2980bf4`. The second to enter `main` settles them.

## To decide and sign-offs

Asked to `manager-sessioni-claude`, on the delegation of the user, on 2026-12-25.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | Which increments ship now: A, 1 and 2, the whole palette, and 3 waits with 4; B, 1 to 3, with 460 lines that catch nothing until 4 | A | **A**, by the manager session |
| 2 | The word for hue 245: A, "Azure", and the row Slate says "the hue of Flux Blue"; B, "Blue" stays | A | **A**, by the manager session |
| 3 | Two lines more for the bar of `/sistema-progetta`, 6 and 7 below | add | **waiting for the yes of the user**, with the five of the first round |

The manager session also agreed to the route for artwork and to its exit after a year. The answers of the first round stand: the richness **decided by the user**; 133 steps, the four hues that wait, no ground behind a state, and code, changed lines and heat map later, by the manager session. **All but the first wait for the user to confirm them.**

What the user signs now, with each cost and its plate:

- **No page, chart or style sheet changes** (`now.png`). The colour of charts waits for a chart that no one has asked for yet.
- 125 of the 133 steps have no role, and 26 of them may never have one (`options.png`).
- Copper and amber, azure and slate are hardly told apart (`options.png`, the four rows and the sentence under them).
- Eight steps by hand leave, the same eight come back from the rule.
- A generated file of 1,492 lines more.

The costs of the four hues are signed with their chart, not now: they are in the first round, and each of their plates here says "Not in what ships now".

The two lines, word for word, for "Role and bar" of `.claude/skills/sistema-progetta/SKILL.md`:

6. "- What an increment ships is true with that increment alone: a description, a changelog line or a doc never names a use that a later one brings."
7. "- An ADR that replaces another answers each reason the old one gave, and quotes each line of an ADR in force that it wins on."

## Independent critique

- Level: full. The two critics of the crit read the first round; their 22 findings, with briefs, replies and verdicts, are in `.ai-docs/reports/crits/2026-12-25-design-systems-full-palette.md`. This round makes the fixes of a crit "ready with fixes": no new critic reads it (ADR 0016).
- No subagent ran on this round.

## Sources

- The first round and its sources. The crit named above.
- `rule/near.py` and `rule/greys.py`, run on the generated tokens of the drafts on 2026-12-25.
- ADRs 0009, 0016, 0018, 0024, 0041, 0080, 0129.
- Chrome Headless Shell 159.0.8154.112 for every plate, Go 1.27.5: the versions the project pins.

The colours of the plates were read back: each of the 133 steps, the 22 neutrals and the five colours of the brand is on `options.png` in both themes with the value of its token; the two families of `now.png` and the eight steps of `artwork.png` too.

Not verified: what the first round lists; whether a reader who knows the brand finds Flux Blue under Slate now that the row says it; how copper looks beside a warning in a real artwork, since there is none.
