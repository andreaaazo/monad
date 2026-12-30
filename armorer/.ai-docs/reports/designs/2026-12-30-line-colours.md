<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the colours of a line, 2026-12-30

- Skill: /progetta
- Commit: `1078bc39`, main. The inventory and the trials are from `e1a97dfb`; after it, main got the classes of the text and the titles of the results, and both drafts were tested again on top.
- Designs piece 2 of `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`, "Plan"; ADRs 0143, 0146 and 0148.

## Summary

- **Two commits, each green and reverted alone.** The first gives the lines their words and adds `color.border.layer.front`; it needs no exception and moves no pixel. The second adds `color.border.control.disabled`, dimmer than the Lc 45 that ADR 0006 asks of every shape, with the limits that keep it there.
- **With no exception the second is worth little:** in dark and in Brand the dimmest edge that keeps Lc 45 is 1.6 Lc from a live one, the same grey to the eye. The advice is the exception, from Lc 25 to 40, for that edge alone. **The user decides, since ADR 0006 is theirs: the second commit waits on a branch of its own, and the edge stays as it is today.**
- Where: `tokens/`, `internal/contrast/`, `README.md`, `docs/colour.md`. Both drafts are whole and tried, in `2026-12-30-line-colours/source/`.
- Level: **full**, by "The level of a run" of `.ai-docs/critique.md`: a pair of colours changes.

*Lc* is the contrast that APCA gives two colours: 0 is none, about 106 is ink on white.

## Goals

The problem: today one grey draws both what can be pressed and what only parts two rows, and a disabled control has the edge of a live one.

| Goal | How it is told | Result on the draft |
| --- | --- | --- |
| Each role says which line it draws, the same in both themes | `TestRolesMeanTheSameInBothThemes`, `TestDescriptionsNameRolesThatExist` | green |
| The layer in front is told from what is behind it | `TestPairsHold`, `TestGapsHold` | green: 37.9 Lc apart in light, 46.9 in dark, for 35 |
| What does not answer is quieter than all that does, and is seen | `TestPairsHold`: Lc 25 to 40, where a live edge has 45 or more | green, 30.0 to 38.6 |
| The tokens give the approved drawings | `same.py`: the 46 pictures of the system design drawn again, the two colours taken from the generated sheet | 46 of 46 the same, after each commit |
| What depends on the exception stands alone | the first patch applied and tested with no second | green, with no lint issue |

Asked of the manager session on 2026-12-30, which left it to the user: "To decide", 1.

## Non-goals

- A component. No rule here draws a menu, a dialog, or the line inside a filled button.
- The veil, `alpha`, the grid and the margin: pieces 3 to 6.
- The live edge in dark, at Lc 49.1: it is signed. A stronger one would leave room for a dim one over 45, and belongs to `/sistema-progetta`.
- A least distance between the tick of what is off and the tick of what is on (61.0 for 96.0 in dark). The signed rows hold the values; no number was agreed for the distance.

## Choices

The drivers of all, in order: accessible by default (principle 21); one source, held by a test (4, 12); nothing speculative (10).

### 1. How the piece is cut

| Option | The exception stands alone | No name says what it does not do |
| --- | --- | --- |
| One commit, as in the plan | no: a "no" stops the words too | yes |
| **Words and layer first, then the dim edge with its role (chosen)** | yes | yes |
| The role first at the colour of today, then lowered | yes | no: for a while two names have one colour, and no test could tell them apart |

- Why it wins: it alone meets both. It costs one sentence written twice: `color.text.disabled` first says that a disabled control "keeps its edge, dashed", then names the new role.
- Confirmation: the first patch, alone on main, is green.

### 2. The edge of what does not answer: dim, or at Lc 45

`neutral.69`, `#9C9AA2`, is the dimmest step that keeps 45 on the page and on a raised ground, in every theme.

| Theme, on the page | Live | Off, as approved | Off at 45 or more | From live: approved, then at 45 | Luminance ratio with live |
| --- | --- | --- | --- | --- | --- |
| Light | 58.9 | 32.6 | 45.6 | 26.3, then 13.3 | 1.90:1, then 1.42:1 |
| Dark | 49.1 | 31.3 | 47.6 | 17.8, then **1.6** | 1.60:1, then **1.04:1** |
| Brand | 49.8 | 32.0 | 48.2 | 17.8, then **1.6** | 1.60:1, then **1.04:1** |

On a raised ground the live edge has 64.8 in light and 47.8 in dark and Brand; the approved one 38.6 and 30.0; the one at 45 or more 51.6 and 46.2.

- **What is seen** (`disabled-edge-at-45.png`): in light half of the difference is lost. In dark a disabled edge stands out as a live one does, and only its dashes, its missing fill and its dimmer word tell it.
- **Advised: the approved colours,** `neutral.77` in light and `neutral.58` in dark and Brand, by an exception to ADR 0006. That ADR pins WCAG 3 of 9 December 2026, whose 2.3.5.1 names among its exceptions "The interactive element is inactive"; WCAG 2.2, 1.4.11, says "except for inactive components".
- Runner-up: `neutral.69`. Its best case is real: no rule has an exception, and light still gains. It loses because in two themes of three the name would promise a difference that nobody sees.
- **If the answer is no:** the first commit ships alone, and the edge stays that of a live control, dashed, as `README.md` draws it today. Then an ADR corrects "dim" in ADR 0146. Until the answer the two ADRs contradict each other, and no word of them changes: `.ai-docs/topics/design/space.md`, "Open points".
- Would prove it wrong: people who do not see the edge, or who look for its contrast (test 4 of the system design, not run).

### 3. Where the maximum is written

| Option | Refuses an edge as loud as a live one | Nobody loosens another shape in one line | Read where the 45 is |
| --- | --- | --- | --- |
| **A use of its own, `dim`, with its two limits once in `tokens/contrast.json` (chosen)** | yes, on every ground measured | yes | yes |
| `least` and `most` on any rule | yes | no: any rule could lower the 45 | in each rule |
| `fainter` in `constraints.json` | against the live edge, on one ground | yes | no, and the role has no pair, which `TestEveryRoleHasPair` asks for |
| A constant or a test in Go | yes | yes | no: a number we choose is data (principle 12) |

- **The most is under `nontext`, or the file is refused.** So no shape can be both dim and live, and a rule with the wrong use fails.
- `internal/contrast` has `Pair.Most` already, for text over 36 px: the new code is the use, the type `Limits` and one refusal, `ErrDim`.
- Runner-up: `least` and `most` on a rule, the smallest general form. It would win with a second exception of other limits; there is none.

### 4. The two limits

- **40 is approved:** the crit of the drawings, and the check beside them, refuse an edge over it. The nearest value is 38.6.
- **25 is a judgement, to validate with people.** With no least, an edge equal to the page would pass. No source gives one for a shape that does not answer. 30, the least of disabled text, would refuse the approved edge on a raised ground in dark, by 0.04. 25 leaves 5.
- The grounds are the page and the raised one. The pressed one is out: a disabled control is never held, and `docs/colour.md` lets a reader use a listed ground. It would hold there too, at 26.8 and 31.7.

### 5. The edge of the layer in front

- `color.border.layer.front`: `neutral.20` in light, `neutral.95` in dark and Brand, on the page, the raised and the pressed ground, where it has Lc 91.0 or more. Decided in ADRs 0143 and 0148.
- **A gap of its own, new here:** `constraints.json` asks at least 35 Lc between it and the edge of a control, which a window behind keeps. Without it the front edge could take the grey of what is behind, and every pair would still pass. It has 37.9 in light, 46.9 in dark. **35 is a judgement:** the drawings give the values, no source the least.
- Known limit: where a menu crosses a filled button, ink meets ink on the outer side, Lc 0. The inner side is always the page.

### 6. The words

- **One new section in `docs/colour.md`, "Lines and edges":** a line that parts takes `color.border.structure`; an edge says whether a thing answers; the colour never says alone that a thing can be pressed.
- The descriptions of `color.border.control`, its `hover`, `color.border.structure` and `color.action.primary.pressed` are those of the table "The words" of the system design. Three things around them had no test or were false, and are mended here:
  - the line inside a filled button is in the ink of its words, and was measured there as text alone: two grounds more, 101.1 to 78.3;
  - `README.md` gave a progress bar the edge of a control. Nobody presses one: it takes `color.border.structure`. **A judgement, to confirm in the review**;
  - `README.md` says that on white paper the disabled edge has 40.6, over its own 40, for 66.8 of a live one.

## Conflicts

- **Quiet against contrast.** In choice 2 quiet wins, for one edge, since the standard frees it and three other signs say the same.
- **One rule with no exception against a role that works in every theme.** The role wins; the exception stands once, beside the rule it leaves.

## Pre-mortem

1. **"Somebody made another line dim."** A use anyone can write in a rule. Changed: its most is under every live shape, and its schema says whom it is for. What stays: a rule for a new role with this use would pass, so a review reads it.
2. **"Nobody saw the disabled field on a poor screen."** Changed: a least of 25. What stays: test 4, before the first component ships.
3. **"A product copied the rule of the README before the second commit."** The two look alike, and nothing tells it. Changed: `CHANGELOG.md` names the rule that changed. No product uses Armorer yet (ADR 0011).

## Doors and blast radius

| Choice | Door | Reach |
| --- | --- | --- |
| The names `color.border.layer.front` and `color.border.control.disabled` | two-way until 1.0.0, then one-way (ADR 0011) | whoever takes the sheet or the views; nobody today |
| The use `dim` and its member, required in `contrast.json` | two-way: the file is Armorer's own | its tests |
| The exception to ADR 0006 | two-way: revert the second commit | the edge of disabled controls |

If a value is wrong, `task test:unit` stops and nothing is released. No deployment.

## Surface

None: no process, permission, key or network.

## Data and code

One deployment. The colours, the pairs, the two limits and the gap are data; what a use means, and that the most of `dim` is under `nontext`, is code.

## Tests

All are unit tests, in `task test:unit`.

| Test | What it holds | Commit |
| --- | --- | --- |
| `TestTokensAreTheSignedOnes`, `TestRoleNamesFollowTheGrammar` | the two steps; the states `front` and `disabled`, and no other | 1, 2 |
| `TestPairsAreTheSignedOnes`, `TestPairsHold` | five rows, then two, each in light, dark and Brand | 1, 2 |
| `TestGapsAreTheSignedOnes`, `TestGapsHold` | the 35 | 1 |
| `TestReadPairsRefusesWhatWouldLetPairsPass` | no `dim`, a least of 0, a most equal to the least or to 45, a size or a weight | 2 |
| `TestMeasureKeepsWhatIsDimBetweenItsLimits`, new | both limits, just inside and just outside | 2 |
| `TestSeededFaultsAreRefused` | one fault more, then four, close to the limits | 1, 2 |
| `TestContrastSchemaTakesItsEdges`, `…RefusesEachFault`, `…DescribesEveryMember` | the member in the schema | 2 |
| `TestReadmeRulesDrawTheseLinesAlone`, and the browser in forced colours | the rule of the README | 2 |
| `TestThePageOfColorGivesTheLimitsOfWhatIsNoText`, `TestReadersOfTheStylesAreToldTheirNumbers` | 45, 25 and 40 in `docs/colour.md`; 40.6, 40 and 66.8 in `README.md` | 2 |

**Faults planted,** by `source/faults.py`, one at a time in a copy: 14 for the first commit, 13 caught; 31 for the second, all caught; the copy with none is green. The one that passes: the progress bar given back the edge of a control, since no test reads which role a sentence recommends.

**No test sees** the meaning of the words, nor `hover`, `pressed` and `layer.front` swapped in a sentence: the three are one ink.

**Tried on the whole:**

- on the branch of the second commit, over the first: `task test:unit` is green, `fonts/` included, and golangci-lint 2.16.0 finds nothing. The first alone, in a scratch copy: the tests of `tokens/`, `internal/contrast/`, `docs/` and `cmd/`, and the lint;
- the contrasts of the two new roles were calculated a second time in Python from the published document (`second.py`): the same to 0.01;
- the two patches, applied in order to a clean copy of main, give the trees that were tested;
- wrong colours are seen: 4 of 6 pictures change with a grey layer, 2 of 2 with a live edge on what is off;
- `rules.py` draws the rules of the README before and after, on the page and on a raised ground, in light, dark and Brand: `disabled-before-and-after.png`;
- **beside the one open work that touched the same files,** the classes of the text, at `5c39cc81` and as it entered main at `1843ca04`: both patches apply, and the tests of the same four folders are green.

## Plan

Each patch leaves out `tokens/generated/`: run `task generate` after it.

**1. `feat(armorer): tell a line that parts from an edge that can be pressed`** — `source/1-lines.patch`, 10 files. No ADR.

| File | What it gets |
| --- | --- |
| `tokens/theme/light.tokens.json`, `dark.tokens.json` | `color.border.layer.front`; the words of five roles |
| `tokens/contrast.json`, `constraints.json` | one rule, two grounds more for the inverse ink, six reasons; one gap |
| `tokens/tokens_test.go`, `contrast_test.go`, `constraints_test.go` | the rows, the grammar, one fault |
| `README.md`, `docs/colour.md`, `CHANGELOG.md` | two bullets; "Lines and edges"; the role, and what changed its words |

Docs: `.ai-docs/code/tokens.md:83` (43 rules, now 44; the file has 296 lines of 300); `.ai-docs/code/tokens/tests.md:131-133` (107 rows, now 112; 6300 measures, now 6600; 105 in each view, now 110), `:147` (twelve faults, now thirteen), `:162` (nine gaps, now ten), `:170`, `:196` and `:257` (32 roles, now 33); `.ai-docs/code/tokens/unheld.md`, "The colours" (the three roles of one ink, and the sentence on a progress bar); `.ai-docs/topics/design.md:167` ("decided and not built"); `.ai-docs/topics/design/space.md:20-24`, `:150` and `:227` (what is built).

**2. `feat(armorer): draw what does not answer dimmer than all that answers`** — `source/2-dim.patch`, 17 files, on top of 1 and only after the yes.

**It is ready on the local branch `feat/dim-disabled-edge`,** with its docs and ADR 0154, over a commit of the first draft. When the first enters main, the branch is laid on it again. With the yes, ADR 0154 takes its status and its date.

| File | What it gets |
| --- | --- |
| `internal/contrast/pairs.go`, `least.go`, and their tests | the use `dim`, `Limits`, `ErrDim` |
| `tokens/contrast.json`, `contrast.schema.json` | `"dim": {"least": 25, "most": 40}`, required, and one rule |
| `tokens/theme/light.tokens.json`, `dark.tokens.json` | `color.border.control.disabled`; the words of `color.text.disabled` |
| the five tests of `tokens/`, `docs/docs_test.go` | the rows, the grammar, four faults, the numbers a reader is told |
| `README.md`, `docs/colour.md`, `CHANGELOG.md` | the rule of the disabled button and field, a line in "On paper"; the exception; what changed |

Docs: `.ai-docs/code/internal/contrast.md`, "The contrast a use needs" and "The pairs" (the use, what is refused, why 40 and 25); `tokens.md:83` (45 rules); `tests.md` (114 rows, 6720 measures, 112 in each view, 17 faults, 34 roles); `.ai-docs/code/docs.md:41`; `.ai-docs/topics/design.md:119` (the exception beside the 45); `space.md`, "What does not answer"; the ADR in `.ai-docs/decisions/`, with its row in the register.

## Rollout

- Nothing is released: each commit reaches who reads main. After it, `task check` and `task test:unit` are green, and `same.py` gives 0.
- Between the two commits a disabled control looks as today, and the words say so.
- To go back, revert the commit; the first stands without the second.
- **Left to main,** after the push: the checks of the whole repository.

## To decide

1. **May the edge of what does not answer be under the Lc 45 of ADR 0006, from 25 to 40?** Recommended: yes, for that edge alone, with 25 as a judgement to validate. With no exception the edge would be `neutral.69`, at 45.6 in light, 47.6 in dark and 48.2 in Brand, where a live one has 58.9, 49.1 and 49.8. The name is a one-way door from 1.0.0. The question holds the second commit back, never the first. **Answer: open, for the user.** The manager session answered on 2026-12-30 that its delegation does not reach ADR 0006, and that the first commit goes on alone.

## Independent design

A `Plan` subagent designed the same piece without seeing the draft.

- **It chose the same** cut in two, use with two limits, grounds, limits of 25 and 40, new ADR in the second commit alone, and numbers at Lc 45.
- **Taken from it:** the name `dim`, where the draft had `quiet` (ADR 0146 says "dim"); the two grounds of the line inside a filled button; the words of `color.text.disabled` in the first commit; the progress bar; the line on white paper; "against the surface beside them" in `docs/colour.md`.
- **Mine still wins on two points:**
  - it opens "Lines and edges" with the hue, "A blue line parts". A reader writes the name of a role, and a test holds that name;
  - it leaves the front edge to its pairs alone. Planted, the grey of a control passed them all, so the gap of 35 is here.
- It did not run a test, draw a picture or read WCAG 3. All three were done here.

## Independent critique

- Level: full. PENDING: the two critics of `/revisiona` read this design. The ADR says `PENDING` too.

## Sources

Read or run on 2026-12-30, unless a date is given:

- The system design and its folder; ADRs 0006, 0011, 0143, 0146 and 0148; `tokens/`, `internal/contrast/`, `docs/`, `cmd/generate/`, and their docs.
- WCAG 3, Editor's Draft of 9 December 2026, 2.3.5.1; WCAG 2.2, 1.4.11, both at w3.org.
- The published document of APCA, `APCA-W3-LaTeX.md`, for the second calculation. No code of `apca-w3` was opened.
- The Figma file, read only, on 2026-12-29: Brand Foundations and the five colour cards. Nothing there contradicts this design.
- Go 1.27.5, golangci-lint 2.16.0 and Chrome Headless Shell 159.0.8154.112, which the project pins; Python 3.14 with Pillow; ruff, for the format of the scripts.

Not verified: anything with people; the dim edge on real paper; a second browser; `task check` of the whole repository on the drafts.
