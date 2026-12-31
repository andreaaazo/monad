<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the veil behind a dialog, 2026-12-30

- Skill: `/implementa`
- Commit: over `a69ae0f9`, on the local branch `feat/veil-behind-a-dialog`; the change is the one commit that brings this report. **It waits for the yes of the user** (ADR 0158) and is not in main.
- Answers: piece 5 of the "Plan" of `.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3.md`.

Words used here. The *veil*: the translucent colour over the page behind a dialog. *Alpha*: how much of what is behind it a colour covers; 1 is all. *Lc*: the contrast of a word on its ground, by APCA; 0 is none, and about 106 is ink on white. A *section*: a part of a page with a theme or a context of its own. A *fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Agreed

- Piece 5: the role `color.surface.veil`, the colour of the page with an alpha, which keeps the words behind a dialog at Lc 30 or less (ADR 0143), in the three outputs that ADR 0151 gave an alpha.
- **Straight to code, with no design report**, since each choice of form was signed already. Both critics were told that nobody had read a design, so the shape was theirs to attack.
- Level: full, by `.ai-docs/critique.md`: a published token is added.
- Started by the session `manager-sessioni-claude`, on the user's delegation. It decided these things on 2026-12-30:

| Question | Recommended | Answer |
| --- | --- | --- |
| Does a page get a rule for the veil? | yes, in `docs/web.md`, with a sentence on the theme of the page | the same |
| Does a test hold the 30? | yes | the same |
| How does the veil follow the page, since an alias carries no alpha? | the three numbers by hand, held to the page by the signed table | the same |
| The label of a filled button and highlighted words pass 30 at the signed values. What gives? | a stronger veil, and a test for the strongest word of a page | the same |
| In forced colours too? | nothing in the code | the same: "the colours are the reader's, and the limit is not ours" |
| After the critics. A field in a light section of a dark page has 32.1. What gives? | dark at 0.6, and a test that tries each veil on each section a page may hold | the same |
| The rule veils a popover, and a page printed under a dialog is blank. What gives? | two narrower rules, with the first version of each browser that has `:modal` | the same |
| ADR 0006, of the user, asks Lc 30 at the least of every text, with no exception. What gives? | – | **the veil waits for the user, as the edge of a disabled control does:** whole and finished on a local branch, with only the question in main, `0c897e5e` |

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. The role, at 0.79 in light, 0.6 in dark and 0.55 in Brand, in the style sheet, the views and the list of the roles | `tokens/theme/`, `tokens/context/brand.tokens.json`, `tokens/generated/` | two-way until 1.0.0, then one-way (ADR 0011) | `TestTokensAreTheSignedOnes`, `TestViewsHoldTheSignedColorsAndStylesAlone`, `TestRolesMeanTheSameInBothThemes` |
| 2 | Done. The limit of 30 for the strongest word, in the page and in each section it may hold | `tokens/contrast_test.go` | two-way | `TestEveryWordBehindADialogRecedes`, new; `TestAWeakerVeilIsRefused`, new, which shows that the measure sees |
| 3 | Done. The rule of a page, `dialog:modal::backdrop`, and the one that takes the veil away on paper | `docs/web.md` | two-way | the two browser tests, `TestTheRulesOfTheWebPageHoldUnderTheseConditionsAlone` |
| 4 | Done. What a reader needs: what the veil is for, which browsers have `:modal`, where a dialog goes, what to do before a print | `docs/web.md`, `docs/colour.md`, `CHANGELOG.md` | two-way | the names and the number, by the tests of the pages; the words, in `.ai-docs/code/tokens/unheld.md` |
| 5 | Done. The list of the roles says what an alpha is and gives it | `cmd/generate/`, `docs/docs_test.go` | two-way | `TestRunListsTheRolesInTheirThreeLooks`, `TestTheListOfTheRolesHoldsEachLookOfAScreen` |
| 6 | Done. The decision, the question to the user and the docs of each path | `.ai-docs/` | none | read |

**What differs from the plan of piece 5:**

- **The two values.** The design signed 0.75 and 0.55, and had measured the words on the ground of the page alone. The strongest words of a page are the label of a filled button and highlighted words, 34.5 in light and 31.5 in dark at those values.
- **`README.md` is not touched:** the rules of a page moved to `docs/web.md` since the plan.
- **Where the 30 lives.** ADRs 0143 and 0158 say it. It is in no file of data: it is the one contrast that a word may not pass, of one colour. The test writes it as a literal, and holds the sentence of `docs/colour.md` to it.

**A number told wrong.** During the work this author gave the manager session 31.7 for forced colours. It was wrong: with the first values it was 34.5 in light and 28.7 in dark, and now it is 29.0 and 23.0.

## Mutation trial

By a subagent, letter M, on six faults of its own choice. **Five of six survived, and each is closed here.**

| # | Fault | Result |
| --- | --- | --- |
| M1 | `docs/colour.md` names `color.surface.highlight` for the veil | survived; closed: `TestEveryWordBehindADialogRecedes` holds the name too |
| M2 | `docs/web.md` says `show()` for `showModal()`: a reader would get no veil, and a page that still answers | survived; closed: `TestTheRulesOfTheWebPageHoldUnderTheseConditionsAlone` holds the words that say which dialog |
| M3 | the rule of paper before the one of the screen | the two browser tests |
| M4 | the popover beside the dialog never opened | survived; closed by taking it away: the trial showed that a closed dialog sees the same, and one now stands in its place |
| M5 | `min` for `max` in the measure, which then gives 0 for any veil | survived; closed: `TestAWeakerVeilIsRefused`, new, wants a veil a hundredth weaker refused, over six sections in light and over two in dark |
| M6 | other words for the veil in Brand | survived; closed: `TestRolesMeanTheSameInBothThemes` asks the words of light in Brand too |

M1, M2, M3, M5 and M6 were planted again on the final code: "The faults" has each.

## The faults

`source/faults.py`, in the folder beside this report, makes each fault alone in a copy and runs the tests of `cmd/generate`, `docs` and `tokens`, never from the cache.

| What | Faults | Caught by |
| --- | --- | --- |
| The three values: the alpha a hundredth weaker and stronger, none, no veil, each component by its last digit | 21 | `TestTokensAreTheSignedOnes` and `TestViewsHoldTheSignedColorsAndStylesAlone`; with no veil in a theme the generator stops |
| A value changed with its signed row: 0.78 in light, 0.59 in dark, 0.52 in Brand; the page changed, alone and with its row | 5 | `TestEveryWordBehindADialogRecedes`; the page, by the signed table, since the veil no longer has its colour |
| Another role by hand or with an alpha, a pair on the veil, a pair of the veil | 4 | `TestOnlyTheColorsOfTheBrandAreWrittenByHand`, the generator, `TestEveryRoleHasPair` |
| The rule of the screen, 12 near forms, and the one of paper, 6; the two in the other order | 19 | the two browser tests, `TestTheRulesOfTheWebPageHoldUnderTheseConditionsAlone` |
| The words that take something from the data: the pages, the changelog, the list, the descriptions | 9 | the test of each file |
| The tests: each exception by name, the rounding, the sections, the limit, the page the browser opens | 25 | 24 by the test itself |

**83 faults, 82 caught;** a copy with none is green. The one that survives takes the line of the veil out of the list of a test, and no test looks at that.

**What the faults found, mended here:**

- An `opacity` of 0.5 in the rule halves the veil, and passed. The browser test reads it now.
- The sentence on Lc 30 in `docs/colour.md` turned another test red, `TestThePageOfColorGivesTheLeastContrast`, which this author had not run after writing it. That test now holds both numbers of the page.
- The first form of `TestAWeakerVeilIsRefused` asked only that something was over 30, and stayed green with half of the rounding gone. It counts the sections now, six in light and two in dark.
- **Go does not see a file that only the browser opens.** After a change to `testdata/browser/` alone, `go test` by hand answers from its cache. `task test:unit` never uses it. It is in `.ai-docs/code/tokens/tests.md`.

## What is seen

Drawn by `source/dialog.mjs` with the rules of `docs/web.md` as they stand, in the pinned browser, at scale 1; the numbers are read from the pixels by `source/words.go`. Each picture was looked at. The table with the least and the most of each look is in "The veil" of `.ai-docs/topics/design/space.md`.

| Words, Lc | Light | Dark | Brand |
| --- | --- | --- | --- |
| before the dialog: on the page, in a field, on a filled button | 96.8, 102.8, 104.7 | 96.0, 94.7, 95.0 | 96.7, 94.7, 95.0 |
| behind it, with the veil of the browser alone | 82.7, 87.9, 88.2 | 80.5, 79.6, 80.8 | 81.1, 79.6, 80.8 |
| **behind it, with the veil** | **24.6, 25.8, 29.1** | **24.4, 23.9, 26.5** | **26.3, 25.8, 28.4** |

- `in-light-and-in-dark.png`: before, with the veil of the browser, with ours. With the one of the browser the question and the page are as strong as each other; with ours the question stands alone, and one still sees which page it is about.
- `in-brand-and-from-a-section-of-another-theme.png`. **A dialog inside a section of another theme takes the veil of that section, and turns the page grey:** from a dark section over a light page 26.9, 28.7 and 26.5; from a light one over a dark page 27.3, 26.0 and 24.2; from one of Brand over a light page 29.2, **31.1** and 28.7, over the limit in a field. `docs/web.md` tells a product to keep the dialog in the theme of the page and out of a Brand section, and no test can hold where a product puts it.
- `over-a-section-in-forced-colours-and-a-popover.png`. A dialog of the page over a section of another theme: 26.9 and 28.7 in a light one, 27.3 and 26.0 in a dark one, 29.6 and 26.0 in one of Brand. In forced colours the browser gives the veil the ground of the system: 29.0 in light, 23.0 in dark. A popover has no veil, and the page under it keeps its 96.8.
- `on-paper.png`: with no rule the page comes out blank behind the dialog; with ours it is whole, but for what the dialog covers, and Brand keeps its ground.
- Under a dark theme that the browser imposes, the numbers are those of light.

## Surface

None: data, words, tests and two rules of CSS that a page copies.

## Rollout

- It reaches nobody until the user says yes to ADR 0158. Then: the branch over main, `task generate`, the checks, and the status of ADR 0158 to "Accepted". The commit already takes the question out of "Open points" of `.ai-docs/topics/design/space.md`, and puts the answer in the dated line of ADR 0143.
- After it, from `armorer/`: `task generate:check` shows no difference, and `task test:unit` is green.
- The signal to go back: CI red on the default branch, or a reader who cannot tell which page a question is about.
- **On a no**, the branch is deleted, and `docs/web.md` needs one line of its own: the browser puts a veil of its own, black at 0.1, and under it 7 of the 42 pairs of a text miss Gold in light, and 16 in dark and in Brand.

## Checks

- **The unit tests of Armorer, on the last tree, never from the cache and in a random order:** green, its fifteen packages, those that open the browser among them.
- **The faults and the pictures were made over `5fb6f037`.** The branch then moved over a change of the claims in main, which touches other rules of `docs/web.md`: the checks and the tests above ran again after it, the faults and the pictures did not.
- **Of the fast checks, the parts that this change can turn red, each alone:** green. `task check` of `armorer/`, with 0 issues of Go and the generated files in line; the formats and the lint of JSON, JavaScript, Python, TOML and Bash; the licences; the parity of `CLAUDE.md` and `AGENTS.md`; the title; `lint:commits` on the whole history; the numbers of the ADRs, each once.
- **Not run here:** `task check` and `task test:unit` of the whole repository. The manager session runs them before the push, after the yes of the user, and CI after it.
- Nothing of this change waits for a long test.

## Verified

- The first version of each browser with `:modal` (Chrome 105, Firefox 103, Safari 15.6) and with a backdrop that takes the properties of its dialog (122, 120, 17.4), in the data of MDN. A browser with no `:modal` keeps the faint veil of its own.
- What the drafts say of the words behind a dialog: ADR 0158 quotes them.
- The Figma file, read only, on the same day: nothing there speaks of a dialog, of an overlay or of a transparency.

Not verified: anything with people, and so whether the strength is right; Firefox and Safari; a dialog over a dialog, whose two veils add up; a scale other than 1; a real contrast theme of a system, since the forced colours are those the pinned browser imitates.

## Way back

`git revert` of the commit, alone; before the yes, the branch is deleted. No component of Armorer reads the role.

## Independent critique

- Level: full, because a published token is added.
- Critic: `.claude/agents/critic.md`, twice, with an empty context: A with the first half of the checklist, B with the second. Then the mutation trial, above.
- Count A: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 146,970 tokens, 4.7 minutes.
- Count B: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 178,460 tokens, 4.9 minutes.
- Trial M: 139,172 tokens, 12.0 minutes.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-30-implementation-veil-behind-a-dialog/critique.md`. **No critic read the fixes, nor ADR 0158.**

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1, B3 | Accepted, important: a page printed with a dialog open was blank, and the page only said so. The rule of paper brings it back | drawn: `on-paper.png`; without the rule, the two browser tests are red | `work:` it had been drawn and seen, and told to the reader instead of mended |
| A2, B1 | Accepted, important: a field in a light section of a dark page had 32.1. Dark is 0.6, and the test tries each veil on each section | drawn: 28.7; at 0.59 it is 30.2, and `TestAWeakerVeilIsRefused` counts it | `held:` `.claude/skills/revisiona/checklist.md`, "Design system": "on the page and in a section of the other theme". This author had drawn the dialog in the section, and not the section behind it |
| A3 | Accepted, important, answered by the manager session: ADR 0158, "Proposed", and the branch waits | ADR 0006: "all text", with no exception | `bar:` the proposal below |
| A4 | Accepted, important: the sentence on sections was false for two of its cases. It now names the theme of the page and Brand alone | `docs/web.md`, read against the pictures of the critic | `work:` written from three pictures, for five cases |
| A5, B5 | Accepted: the three lines on what a theme and Brand hold | the files, read | |
| A6 | Accepted: the outer lines of a dialog have 30.2, 27.2 and 26.2 on a veiled filled button. The numbers are in `motion.md`, and the question to the user on lines names them | computed again at the new values | |
| A7 | Accepted: the options not taken, and why, are in `.ai-docs/code/tokens/rules.md` | read | |
| A8 | Accepted: why the 30 is a literal is in `.ai-docs/code/tokens/tests.md` | read | |
| B2 | Accepted, important: a popover had the veil while the page under it still answered. The rule takes `:modal` | drawn: 96.8 under a popover; with `dialog::backdrop` three tests are red | `work:` the rule did more than its own sentence, which said `showModal()` |
| B4 | Accepted: the cost of the stronger veil is in `space.md`, with the weakest word, 13.2 in light, and "No least is held" | computed; no measure with people exists | |
| B6 | Accepted: the "Details" of ADR 0143 give the new numbers, and ADR 0158 names the test. Its other lines stay, since a decision in main is not rewritten | `.ai-docs/README.md` | |
| B7 | Accepted: `docs/colour.md` says that behind a dialog the words have Lc 30 at the most, and why | the sentence is held by the test | |
| B8 | Accepted: the sentence on the alpha comes last in the list of the roles | `tokens/generated/roles.md`, read | |

### Rebuttal

None: no finding was rejected.

## Proposal

One line waits for the yes of the user in person: the delegation of the manager session does not reach the skills.

For `.claude/skills/implementa/SKILL.md`, "Before writing", after "Verify each agreed option again":

> Compare what was agreed with each ADR "Decided by: user" of its area and of the areas above it: stop on a point that leaves what one asks, even when another ADR chose it.

- The fault it would have caught: A3, at the start and not after the two critics.
- The class came back: ADR 0154 left ADR 0006 for the edge of a disabled control, and findings A1 and B1 of `.ai-docs/reports/reviews/2026-12-30-implementation-line-colours.md` are the same rule loosened again.
- No case is due: `.ai-docs/evals/` is for `/revisiona` and `/direzione-critica`.
- Recommended: yes.

## Sources

Read or run on 2026-12-30:

- The analysis and its plan; ADRs 0006, 0011, 0018, 0143, 0146, 0151 and 0154; the principles and the checklist; the docs of each path.
- WCAG 3, Editor's Draft of 9 December 2026, `https://w3c.github.io/wcag3/guidelines/`: "view", "actively available", "Text contrast sufficient (minimum)". WCAG 2.2, 1.4.3.
- ARC, `https://readtech.org/ARC/tests/visual-readability-contrast/`: Gold, and "Non-Fluent & Incidental".
- `mdn/browser-compat-data`, `css/selectors/modal.json`, `css/selectors/backdrop.json`, `css/types/color.json`.
- Tools, as pinned: Go 1.27.5, golangci-lint through `tools/checks/scripts/check`, Chrome Headless Shell 159.0.8154.112. Node, Python 3 with Pillow and `pdftoppm`, from the machine.
