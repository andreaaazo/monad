<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the chromatic steps, 2026-12-24

- Skill: `/sistema-progetta`
- Commit: 61256d5f; the armorer folder of `origin/main` did not change until the end of the run
- Asked: whether part of the colours is missing, now that only the neutrals come from a rule

## Summary

- Nothing signed lacks a colour. The eight chromatic steps of today stay as they are, each with a role that uses it, and no family is generated. No colour, name or value changes.
- A new test refuses a step that no role takes, and the words of the filled Delete say what its states do. Route C, the full families, is kept ready in case the user wants it.
- Level: normal. No published token or pair of colours changes.
- **The sign-off of the user is pending.** The manager session chose A on the user's delegation, but the first impression of the user was the opposite ("Sembra che manca parte dei colori"), so the user sees the images first.

## Goals

Terms. *Step*: one primitive colour of a hue, named by its lightness, as `primitive.chromatic.27.42`. *Family*: all the steps of one hue. *Role*: the token a product reads, as `color.state.error`. *Tent*: a rule for the chroma that rises straight to a peak and falls straight after it, as in the neutrals. *Lc*: the contrast by APCA. *Distance*: between two colours in OKLab; larger is easier to tell apart.

| Goal | How it is told | Result |
| --- | --- | --- |
| Know what is missing | one row for each signed use and each coming component, with its role or "none" | "What the colours must say": no signed use without a role, three later needs without one |
| Judge the families at their best | the same words, data and lines in A and in C; the steps of C searched | `families.png`, `delete.png`, `states-*.png`, `series-*.png` |
| Move no signed colour | the steps of the rule against the signed ones | 8 of 8 the same, 0 HEX moved |
| A larger palette must not invite more colour | who may use a step, and what stops the others | "Who may use a step" |

The questions and their answers are in "To decide and sign-offs".

## Non-goals

- A colour for each product, or a second meaning for the violet: the user refused both (ADR 0005).
- New roles for code, for a diff and for a heat map: no signed page asks for them. "Open points" says what starts each.
- Tokens for the terminal of monadOS: outside the brief of the colour.
- A change to `tokens/contrast.json` or to the tokens of the type and of the motion: other works hold them.

## Foundations

### What the colours must say

Read in the token descriptions, in `.ai-docs/topics/design.md` and its parts, in the signed briefs and in the reports of the foundations. The table was read by a person: no check can find a need that nobody wrote.

| Use | Said today by | Missing? |
| --- | --- | --- |
| Error, warning, success | `color.state.*`, with an icon and a word | no |
| Information | `color.state.info`, which is ink | no |
| A ground behind a message, or a badge | none, on purpose: the gap draws the form (ADR 0080), and states stay quieter than the signal (brief, principle 3) | no |
| Delete at rest, pressed, in its confirmation | ink with an error edge; `color.action.destructive.pressed`, with the lines of ADR 0092 | no: `delete.png` |
| First button, field, box, row, menu | `color.action.primary.*`, `color.border.control.*`, `color.surface.*` | no |
| Disabled, placeholder | `color.text.disabled`, `color.text.placeholder` | no |
| Focus | `color.focus.ring`, ink | no |
| One choice, several choices | the node; the raised face with a check in ink | no |
| Link | ink with an underline (ADR 0036) | no |
| Highlighted text | `color.surface.highlight` | no |
| Runs, up to four series, the step of a result | `color.data.*`, in greys (ADR 0014) | no: `series-*.png` |
| More than four series | small charts, one beside the other | no |
| Better or worse in a result | the step, the node and the words, up or down alike | no: a colour would judge twice |
| Grid, axes, section rules, frame of a cover | `color.border.structure` | no |
| Slide, cover, composed sheet | the same roles; the Brand context changes the ground | no |
| Paper | the inks of `sheet`, one ink for the states (ADR 0050) | no |
| Something that has just changed | `color.mark.change` | no |
| Words of code, coloured by kind | none | **later**: no signed page shows code in colour |
| Lines added and removed in a diff | none | **later**: no signed page shows a diff |
| A scale of values, as in a heat map | none | **later**: relations between two measures are outside the brief of the data |

`source/scan.py` holds each literal colour of the eight signed sources to the roles: 23 are a role, 40 are not, and all 40 are planted faults, the grounds of tools, or comparisons. The pages take their colours from the variables of the roles. This proves that no signed page had to invent a colour. It does not prove that nothing is missing: that is the table.

### The three routes

![The steps of today and the full families, in light and dark](2026-12-24-chromatic-steps/families.png)

Drivers, in order: (1) no colour without a meaning, from the brief ("any colour in a Monad artefact will be read as a meaning") and its first criterion; (2) nothing speculative, principle 10; (3) one source for each value, principle 9; (4) what a person can tell apart, principle 21.

| Option | 1 · Meaning | 2 · Need | 3 · Source | 4 · Told apart |
| --- | --- | --- | --- | --- |
| **A. The eight steps of today, and a test** | each step has a role | nothing unused | eight values written by hand, held by a signed table | four greys at least 0.080 apart in light, 0.048 in dark |
| B. The same eight, from a rule | the same | a rule for steps that exist | 8 numbers in place of 8 values: the rule decides nothing | the same as A |
| C. Full families from the same rule | a red, ochre or green series reads as error, warning or success | 28 of 36 steps with no role | one rule | the best four hues: at least 0.105 in light, 0.034 in dark |

A wins on drivers 1 and 2, the heaviest. It loses to C on driver 4: in light with every kind of vision, in dark with all but no colour at all. That is accepted, since each series also has its name at the end of the line and its marker, and no signed page puts more than four lines in one drawing.

**The strongest case for C.** The rule is ready and gives back the eight signed steps exactly. The generator could write only the steps a role takes, as it does for the neutrals, so nothing unused would exist. Its hues are told apart better than the greys with typical vision and with each of the three deficiencies tried. It still loses: three of its four hues already mean a state, the card of Flux Blue limits its use to structure, and no signed page needs it.

### Why the violet and the ember have no family, in C either

![A family of the violet and one of the ember, beside Flux Blue, warning and error](2026-12-24-chromatic-steps/brand.png)

It is the first thing one sees in the image of the families: hue 299 and hue 59 hold one disc each.

- **The violet, 299.** Its card keeps it for rare focal signals, and the user gave it one meaning in each view (ADR 0005). Nine violets would put it on grounds, edges and text, and the node would no longer be the only one. It is also at the edge of sRGB: with the same rule, steps 74, 84 and 92 ask for more chroma than sRGB holds (`source/results/brand.txt`).
- **The ember, 59.** It is "a rare warm response to the main signal" (`.ai-docs/topics/colour.md`), its card refuses functional meanings, and no role takes it today. A family would also sit between the warning and the error: at one lightness its steps are 0.009 to 0.033 from those of the warning, less than the 0.048 that separate the closest greys of today. A reader would take an ember label for a warning.

What the two hues may do in a work of the brand is a matter of artwork, by their cards, and asks for no step. If the user misses them on the pages, that is a question for `/direzione-esplora`, since it changes the route "ruled in blue, written in ink, marked once" (ADR 0007), not for a rule of steps.

## Colour

### The rules tried

On the eight signed steps, with the chroma rounded to 0.005 as signed (`source/results/rule.txt`).

| Rule | Numbers | Signed steps given back |
| --- | --- | --- |
| One share of the gamut for each hue | 4 | 5 of 8 |
| One tent for all, a strength for each hue | 5 | 7 of 8 |
| **A tent for each hue** | 8 | **8 of 8, 0 HEX moved** |
| A tent for each hue, chroma rounded to 0.001 | 8 | 7 of 8 |

Hue 274 has one step, and 654 different tents hold it: there the rule would be a choice, not a result.

### The pairs

All in `source/results/pairs.txt`. The least is Lc 70 for words of 18 px at weight 500, and Lc 45 for a line.

| What | Light | Dark |
| --- | --- | --- |
| A, words on Delete, in every state | −92.1 | 73.8 |
| A, error, warning, success on the page | 76.6, 77.9, 77.0 | −73.1, −74.0, −75.4 |
| A, the four series on the page | 82.3 to 50.2 | −77.9 to −49.1 |
| C, words on Delete, pointer and pressed | −87.2, −77.0 | 81.1, 89.1 |
| C, today's words of error, warning, success on a tint | **68.4, 69.9**, 70.2 | **−69.3**, −70.1, −71.2 |
| C, the same with a step of their own | 73.7, 77.5, 70.2 | −85.8, −70.1, −71.2 |

Every pair of A holds. The pairs that miss are of C, and are repaired: the error on its tint in both themes, the warning on its tint in light. A pressed fill of C that goes toward the dark page, `27.74`, misses with 56.4: in dark the fill must go lighter.

### The series

![Four greys and four hues, light](2026-12-24-chromatic-steps/series-light.png)

![Four greys and four hues, dark](2026-12-24-chromatic-steps/series-dark.png)

The least distance between two of the four series (`source/results/apart.txt`). *Best*: the four steps of the families that win over all five kinds of vision, found by trying every set.

| Theme | Set | Typical | Deuteranopia | Protanopia | Tritanopia | No colour |
| --- | --- | --- | --- | --- | --- | --- |
| Light | A, today | 0.080 | 0.080 | 0.080 | 0.080 | 0.080 |
| Light | C, as in the image | 0.136 | 0.091 | 0.108 | 0.127 | 0.013 |
| Light | C, best | 0.117 | 0.110 | 0.114 | 0.105 | 0.107 |
| Dark | A, today | 0.049 | 0.048 | 0.048 | 0.049 | 0.048 |
| Dark | C, as in the image | 0.110 | 0.078 | 0.110 | 0.100 | 0.019 |
| Dark | C, best | 0.088 | 0.077 | 0.073 | 0.059 | 0.034 |

So the greys are not chosen because they are told apart better. They are chosen because a hue would say something the data does not.

## Tokens

- Added, renamed, removed, revalued: none.
- One description changes, in both themes: `color.action.destructive.pressed`. The meaning is the one signed on 2026-12-20; the text now says what the states do, and loses the icon that ADR 0042 took away.

> The only destructive fill: while pressed, or inside its confirmation. There it is the same at rest, under the pointer and pressed, and the lines inside its edge tell which. Elsewhere a destructive action at rest is ink with an error edge.

## Patterns and guidelines

### Delete in its confirmation

![Delete in seven states, light, dark and forced colours](2026-12-24-chromatic-steps/delete.png)

One red. The pointer adds a line inside the edge, the press doubles it, the focus draws its ring outside (ADR 0092). All 21 pairs of the seven states differ in light, in dark and in both forced modes. With the lines taken away, the planted fault, only 11 or 15 pairs differ. Three reds with the same lines tell the same 21 pairs and no more, and cost three steps and two or three roles.

It is an exception: the first button also changes its fill. The description of the role now says so.

### States without a ground

![The same page, today and with a tint behind each state, light](2026-12-24-chromatic-steps/states-light.png)

![The same page, today and with a tint behind each state, dark](2026-12-24-chromatic-steps/states-dark.png)

| Do | Do not |
| --- | --- |
| "Not loaded: the file of this run was not found." in error ink, with its octagon, then "Try again" | the same words in a pink box: the boxes become the loudest thing of the page, over the result |
| Four months of sea ice in four greys, each with its name at the end of its line | March in blue, June in red: June looks like an error |
| Ask for a role: "the row that a person is editing" | Read `primitive.chromatic.27.56` in a product because the red is nice |

### Who may use a step

A role alone. What stops the rest, from the first to the last:

1. The style sheet and the resolved views hold roles only, so a product never sees a step (`TestSheetHoldsTheRolesAlone`, `TestViewsHoldTheSignedColorsOfTheRolesAlone`).
2. A new step fails `TestTokensAreTheSignedOnes` until its row is written.
3. A step that no role takes fails the new `TestEachChromaticStepHasARole`. Today it passes: an unused red, `27.60`, with its row in the signed tables, left every test green.
4. A new role fails `TestEveryRoleHasPair` until its contrast is measured.
5. The gate that counts is a person: a role enters by `/sistema-progetta`, with the signature of the user. The tests see a step without a role; they cannot see a role without a reason.

## Governance and doors

- One-way doors: none. Nothing a product reads changes.
- A step enters with the role that takes it, in the same change, by `/sistema-progetta` and the user's signature. A step leaves with its last role.
- The rule for each hue is tried again when a signed role asks for a step that nobody has chosen. This takes the place of the words of ADR 0024, "a family of chromatic steps per hue", which do not say when that happens (ADR 0129).

### Route C, ready to take

If the user wants the families, start here, not from zero:

- **The rule**: a tent for each hue, from Void Black to Paper White, chroma rounded to 0.005. Peaks, as lightness and chroma: hue 27 at 0.58, 0.128; hue 80 at 0.70, 0.095; hue 150 at 0.71, 0.116; hue 274 at 0.62, 0.07.
- **The 36 steps**, with OKLCH and HEX, in `source/rule/families.json`, made by `families.py`. The file holds one more, `27.88`, tried for the pointer on Delete in dark. The violet and the ember, if ever wanted, are in `source/rule/brand.json`.
- **The steps its uses need** are 12, not 28: `27.30`, `27.56`, `27.88`, `27.92`, `80.30`, `80.38`, `80.65`, `80.92`, `150.30`, `150.74`, `150.92`, `274.20`.

| What it would cost | How much |
| --- | --- |
| Code | a rule file, its schema and a second kind of ramp. The same for the neutrals is about 1000 lines with its tests |
| Roles | three grounds for the states; two or three for Delete; the four series change value |
| Signed decisions to open again | 0014 (quiet data), 0080 (no tint) and, in the brief, principle 3 |
| Process | the full level: a crit by `/direzione-critica`, the pairs measured again, the sign-off |
| Risk | a colour that already means a state would also name a series |

The three uses are separate: the user may take the grounds of the states without the coloured series.

## Pre-mortem

A year later, the products fight this decision. The likeliest reasons:

1. **Someone needs a tint and writes a HEX by hand.** The road to ask is in "Governance and doors", and the steps are already computed, so the answer takes one session. No test reads the products yet: this part is a hope until the first product has its check.
2. **Four greys are too close on a poor projector, in dark.** Holds in part: 0.048 is the smallest distance of the system. The name at the end of the line and the marker carry the series, and a projector is among the things not tried.
3. **The user expected a richer palette and never saw the choice.** Holds: the sign-off stays open, and the images are the first thing to show.

## Tests

| Test | Level | Where | Planted fault | What it said |
| --- | --- | --- | --- | --- |
| `TestEachChromaticStepHasARole`, new | unit | `tokens/tokens_test.go`, in CI | a red `27.60` with no role; a role moved away from `27.42` | "no role takes primitive.chromatic.27.60"; the same for `27.42` |
| `TestRolesMeanTheSameInBothThemes`, exists | unit | the same | the new words in light alone | fails, and names the role |
| The states of Delete are told apart | render, in this report | `source/told.sh` | the lines taken away | 11 of 21 pairs in light and dark, 15 of 21 in forced colours |
| The images hold the colours of the tokens | render, in this report | `source/kept.py` | the images one per cent brighter | 19 of 27 pixels differ; without the fault, none |

`rules.py` checks itself against the signed steps. `apart.py`, `pairs.py` and `brand.py` had no planted fault: the critic found the same distances, and the same contrasts within 0.4, with a script of its own; the numbers of `brand.py` rest on the formula alone.

What only a person can check: whether a need is missing from the table.

## Plan

One increment, tried whole in a scratch copy (`source/results/increment.txt`, `source/plan/`).

1. **A step has a role, and Delete says its states.**
   - `tokens/tokens_test.go`: `TestEachChromaticStepHasARole`, 20 lines, ready in `source/plan/1-step-has-a-role.patch`.
   - `tokens/theme/light.tokens.json` and `tokens/theme/dark.tokens.json`: the description in "Tokens", the same in both.
   - `CHANGELOG.md`: one line, that the description says the states of the filled Delete and no longer asks for an icon.
   - `.ai-docs/code/tokens/tests.md`: what the new test holds.
   - The three generated files stay the same, byte for byte. Every test of `tokens/` passes but the one in a browser, which did not start in the scratch copy: it runs in the real one.
   - Green and reverted alone. It touches no file of the type or motion works, but `tokens/tokens_test.go` may be shared: read the other works before the merge.

## Open points

Three needs with no role. Each starts `/sistema-progetta` when its event happens, never before.

| Need | What starts it | What is known today |
| --- | --- | --- |
| Words of code in colour | the first signed page that shows code of more than a few lines, or a product that has an editor | the brief says its readers map hues to syntax, so the colours would be read. First try weight and the two inks |
| Lines added and removed | the first page or product that shows a diff | red and green would take the hues of error and success: first try "+" and "−" with a rule at the side |
| A scale of values, as a heat map | a signed brief that takes in the relation between two measures, or a result with a grid of values | one hue from light to dark is the neutrals or Flux Blue, whose tent is the freest: 654 of them hold |

## To decide and sign-offs

Asked to `manager-sessioni-claude`, to which the user delegated the choices ("Ora vai gestisci tutto tu, fai valutare e decidi tu."), on 2026-12-24.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | The steps: A, as today with a test; B, the same from a rule; C, full families | A | **A**, by the manager session on the user's delegation, after it looked at `families.png`, `series-light.png` and `states-light.png` |
| 2 | Who may use a step, and when the rule is tried again: A, a role alone, and the new trigger; B, the words of ADR 0024 | A | **A**, by the manager session on the user's delegation (ADR 0129) |
| 3 | Delete in its confirmation: A, one red with the lines; B, three reds with the same lines | A | **A**, by the manager session on the user's delegation |
| 4 | Two new lines for the bar of `/sistema-progetta`, below | add both | **waiting for the yes of the user** |
| 5 | The sign-off: the eight steps and their roles stay as they are | sign | **the signature of the user is pending**; no colour changes, so the work goes on |

One figure of question 3 was wrong when it was asked: three reds cost three new steps and two or three roles, not four and four. The choice does not rest on it.

The two lines, word for word, for "Role and bar" of `.claude/skills/sistema-progetta/SKILL.md`:

1. "- Where the runner-up has values to choose, they are the best by the very measure that judges it, found by a search the report keeps."
   It would have caught finding 1: the four hues were drawn at one lightness, 0.010 apart with deuteranopia, and that was used against them; chosen well they reach 0.110.
2. "- A planted fault, or a change that a test should let pass, prints what it changed before its result counts: one that never landed reads as a pass."
   It would have caught a fault of this run, seen by its author before the critic: the first planted steps never reached the files, and the green tests looked like proof.

## Independent critique

- Level: normal, one `critic-visivo`. Brief and reply, word for word: `.ai-docs/reports/systems/2026-12-24-chromatic-steps/critique.md`.
- Count: 12 findings: 12 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 176,604 tokens, 2.7 minutes.
- The critic saw the first drawing. No critic saw the second one, the table of the needs or `brand.png`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: C drawn again with its hues spread, and its best set searched; the argument on deuteranopia is gone | `apart.txt` | `bar:` line 1 of "To decide and sign-offs" |
| 2 | Accepted: C has three fills with the signed lines, lighter in dark | `delete.png`; `told.txt` | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "The runner-up the user is shown is drawn at its best layout" |
| 3 | Accepted: the table of the needs; the scan holds to roles and leaves out the copies of the tokens | "What the colours must say"; `scan.txt` | `work:` |
| 4 | Accepted: the ground of a message and Delete are answered in the table; code, diff and scale are open points | the same table | `work:` |
| 5 | Accepted: no octagon on Delete | `delete.png` | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "The ADRs in force of the area `design`" |
| 6 | Accepted: the same words in the same places; only the tint and the ink of the words change | `states-*.png` | `held:` the same file, "The runner-up the user is shown is drawn at its best layout" |
| 7 | Accepted: a tint is refused by the brief and by ADR 0080, and its contrasts are shown repaired | "The pairs" | `work:` |
| 8 | Accepted: both hues in the image, and why they have no family | `families.png`, `brand.png` | `work:` |
| 9 | Accepted: real data with neutral names, the sea ice of four months | `series-*.png` | `held:` the same file, "The runner-up the user is shown is drawn at its best layout" |
| 10 | Accepted: the names stand at the end of the lines | `series-*.png` | `held:` `.ai-docs/topics/design/data.md`, a legend only when a name has no room |
| 11 | Accepted: every guard is named, and the signature is the real gate | "Who may use a step" | — |
| 12 | Accepted: disabled, and focus with pointer and press, are drawn | `delete.png` | — |

## Sources

- The Figma file of the brand, Brand Foundations and Color Specification, read only, on 2026-12-24: the cards agree with the tokens. The heading of the accent card still reads "Resonance Magenta".
- `.ai-docs/reports/briefs/2026-12-19-colour-language.md`; the reports of the colour, data, icon, space, type, motion and composition foundations; ADRs 0005 to 0007, 0014, 0018, 0024, 0036, 0042, 0050, 0080, 0092 and 0105.
- Sea ice: NSIDC Sea Ice Index, version 4, G02135, as kept by `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`.
- The matrices of colour vision of Machado, Oliveira and Fernandes, 2009, at full severity, as the critic wrote them: not read at their origin.
- Tools: the Go of the project, 1.27.5, for the conversion and the contrast; Chromium headless 159.0.8154.112 for every render; ImageMagick to compare pixels.

Not verified: the three routes on a projector, on paper or in another browser; a real person with a colour deficiency; whether the user agrees that nothing is missing.
