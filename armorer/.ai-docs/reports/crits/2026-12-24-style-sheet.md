<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the style sheet, 2026-12-24

- Skill: /direzione-critica
- Commit: `99c55f1` (Monad), in the worktree `.claude/worktrees/token-outputs`.
- The work: `.ai-docs/reports/reviews/2026-12-23-implementation-style-sheet.md`, the fixes of the ten findings of the first crit, `.ai-docs/reports/crits/2026-12-23-style-sheet.md`.
- Parts: `2026-12-24-style-sheet/critique.md`, the briefs, replies and verdicts of the two critics.
- Renders: `2026-12-24-style-sheet/`, made at that commit by `source/render.mjs` with Node 26.15.0, Chrome headless shell 159.0.8154.112, Poppler and ImageMagick; three runs gave the same bytes. The script reads `README.md` and the style sheet, so at a later commit "today" is another one. The eight images of the implementation are named by their name there, and were made again: the same bytes.

## Verdict

- **Ready with fixes.** The blocking finding of the first crit is gone: on paper every word of a chosen dark reads, and Brand keeps its black. No blocking finding stands.
- Eight of the ten findings are fixed and two in part. Six important findings stand, each with a fix that was tried; the user chose to make them all.
- Level: full, as the implementation it judges. Second and last crit of this work.

## First look

Written on the eight images made again from the commit, before the first crit and the report of the fixes were opened again. The reader also made the fixes, in this same session: the look is not fresh, and those of the critics count for more.

- What it says: the choice of the reader holds. A light page stays light where the browser imposes dark, a dark page comes out of the printer as ink on paper, and Brand keeps its black.
- To whom: whoever builds a page on the roles. The rules on the right take the last blue of the browser away: what is left is ink, paper and one violet.
- What makes it different: links, ticks and selected words in the same ink as the text. Quiet, exact; not yet drawn. The grey native button and the grey disabled field, in dark and in Brand, are still of another family, and in dark the disabled field is lighter than the live one above it.

Critic A, the visual one: "the browser's blue is not ours. Every native control now speaks one ink, and a chosen theme holds on paper and under an imposed dark"; "The untouched disabled field and the buttons still look like the browser's."

## Against the references

- **Colour in controls.** Above `bootstrap-buttons-variants`, the ordinary level: no hue stands for a rank. The live field reaches `github-primer`, the good one, whose dark field belongs to its page. The disabled field and the native buttons do not (`controls-scale-1.png`, middle); with the rules of finding 3 they do (same image, right). `atlassian-color-states`, the excellent one, shows the states of one control together, and nothing here does yet.
- **Colour in evidence.** With a theme chosen, the bars are again as quiet as those `datawrapper-colors` marks "better". With none chosen, under an imposed dark, the strongest one is still not seen (finding 2).
- **Colour in a brand composition.** Not judged: the image of the excellent level is still missing, and no cover was made.

Where the browser draws, the work is correct and ordinary. A first field and a first button, drawn with all their states, would raise it.

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Holds, and is clearer: with the blue gone, the node is the one bright colour beside the title, and it now survives on paper (`paper-dark.png`, right). |
| Distinctiveness | Better, not whole: links, ticks and selection are of Monad; the grey buttons and the disabled slab are of any browser (`controls-scale-1.png`, middle). |
| Specificity | The sample page passes the swap test by its node, its blue rule and its violet greys. The page of controls alone does not. |
| Fit | Holds: calm and exact, for people who read measures. |
| Simplicity | Holds in the sheet: three small changes, no new role. `README.md` carries many warnings, each one earned. |
| Coherence | Fails in one place: square and round corners, violet grey and pure grey, one above the other in Filled and Disabled (finding 3). |
| Craft | Holds on the screen at scales 1 and 2. Fails on the second sheet of a Brand print (finding 1). |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL, in one place | The unit tests pass, and the sheet written again from its template is identical. The signed foundations give a disabled control a dashed edge and no fill; the rules of `README.md` leave it to the browser (finding 3). |
| Completeness | FAIL | No image of the work showed a `<select>`, a disabled submit, a bar under forced colours, a print of more than one sheet, or a page with no attribute under an imposed dark. This crit made them. |
| Generativity | FAIL | A product needs rules that `README.md` does not give: findings 1, 3, 4 and 6. |
| Accessibility | FAIL | A bar at Lc 0 (finding 2); a disabled submit at 20 for a floor of 30, a track at 34 for a target of 45 (finding 4); a bar and a node that are not there (finding 6). |
| Behaviour | NOT SEEN | Focus was clear on every control, in light, dark and Brand. Order of focus, 320 px and text at 200% need a component. Motion: NOT APPLICABLE. |
| Words | PASS | Short and clear. What they say wrong or leave out is in the findings. |

## Findings

Who found each: L the lead, A the visual critic, B the critic of the system. L wrote its own before either reply arrived. The gravity is the highest one given. "Tried" is by the lead, with `source/proposed-rules.css`.

| # | Finding | Gravity, kind | Seen in | Evidence | Fix, how it will be seen, and its cost to the character | Who |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | **The rule for a Brand page on paper puts the text at the edge of the second sheet.** `README.md` says `@page { margin: 0 }` and a padding of the page. That padding is there once, at the start and at the end of the document. The image of the fix showed half a sheet, and hid it | important, execution | `paper-brand-two-sheets.png`: the two sheets of each version, no rule, today's, the fix | On sheet 2 the first ink is at 1.6 mm from the edge, where most printers cannot print | `README.md`: in a document that is Brand as a whole, `@page { background-color: var(--color-surface-page); }`, with no `margin: 0`. Seen: same image, right: the margins stay, and margin and page are both `#030306`. No cost | A1, B1; L as minor |
| 2 | **With no theme chosen, on a light system where the browser imposes dark, the strongest bar and the filled button disappear.** The doc called it meant, by ADR 0025, which does not say so | important, execution | `no-attribute-imposed-dark.png`, first page | Bar `#403e42` on `#1e1f26` and button `#29272a` on `#121319`: Lc 0 both | Decided by the user (ADR 0037): `:root` takes `color-scheme: only light dark`; the browser test expects light there. Seen: same image, second page, the bar at Lc 88 and the button at 97. A dark system does not change (third and fourth). Cost: who asked only the browser for dark gets a light page | L, B3; A4 as minor |
| 3 | **In dark and in Brand the disabled field is the loudest one, and the native button is a grey slab.** The live field became quiet and the disabled one did not. It also grows by 2 px when it is disabled, and moves what is under it | important, composition | `controls-scale-1.png`, middle: Filled against Disabled, and the two Compare | `#3b3b3b` against `#1e1f26`; 34 px high against 32. The signed foundations: "a disabled control is dashed with no fill" | Decided by the user: the rules of `README.md` give `.button` and `.field` the edge, the ground and the ink of the roles, and a dashed edge with no fill when disabled, as in `source/proposed-rules.css`, `GrayText` under forced colours. Seen: same image, right: disabled words at Lc 61, equal heights. The dashes answer the worry of the first crit, that a disabled field with an edge looks enabled. It gives the character back a signed form | A2, B6; L as minor |
| 4 | **"These rules give them the roles" is not true of every control.** A disabled `<input type="submit">` is not reached. The empty part of a range and of a progress bar is faint in light too. The progress bar, the `<select>` and the live button are not named, and the introduction no longer names the placeholder | important, execution | `controls-scale-1.png`, middle, the second Send; `controls-light-page-scale-2.png` of the implementation, Range and Progress | Disabled submit: Lc 20. Track in light, `#b2b2b2` on the page: 34; in dark, 36. Live button on the dark page: 24 | With the classes of 3, a submit is a `.button` and a `<select>` a `.field` (seen: right). `README.md` names the placeholder again, and says: "The edge of a native checkbox, radio button, range or progress bar takes no colour from a rule. Draw your own with `--color-border-control`: a range and a progress bar in both themes, a checkbox and a radio button in a dark one." No cost | A3, B4 |
| 5 | **The test "on paper" asks for dark where the browser prints light.** For a page with no attribute on a dark system `onPaper` expects dark. It never prints: it turns `@media print` to `all` | important, execution | no render: computed styles | During a real print of that page the ground is `oklch(0.96 0.0053 313.27)`, the light one, though `prefers-color-scheme` still says dark | `tokens/browser_test.go`: light wherever no theme is chosen, read during a real print, where a listener of `matchMedia("print")` sees the values; or those cases left out, and named in `.ai-docs/code/tokens.md`. Seen: the test fails if the browser stops printing light. No cost | B2 |
| 6 | **Under forced colours a bar and a node drawn as a ground disappear, and `README.md` warns only for paper.** ADR 0018 asks for rules and bars in `CanvasText`, and a node with an edge | important, execution | `forced-colours.png`, first and third page | The node and the bar are not there | `README.md`, a short "In forced colours": under `@media (forced-colors: active)` a bar takes `background-color: CanvasText`, a node a border in `CanvasText`, after the rules that draw them. Seen: same image, second and fourth page. No cost | B5 |
| 7 | **The rule of the field wins over an error class of the product.** `.field:enabled` counts as two classes | minor, execution | no render: computed styles | With `.err { border-color: rgb(255, 0, 0) }` after it, the border stays grey | The `.field` of 3 is one class: the red wins (tried) | B7 |
| 8 | **A printed Brand page is a use the brand file does not give Void Black without a proof.** Its card says not to use it for "large printed colour fields without production testing and proofing". The user was not told when deciding ADR 0040 | minor, composition | `paper-brand-two-sheets.png`, right | The card, read in the file on 2026-12-23 | One sentence in `README.md`: proof a Brand page before a print run. The decision stands, and ADR 0040 now names the risk. No cost | L |
| 9 | **The rules that `README.md` gives can break with every test green** | minor, execution | no render | With a bare `::selection`, the layers in the wrong order and `.field` in place of `.field:enabled`, all three together, the tests pass | The browser test loads the block of `README.md` and reads the computed values. The selection shows only in pixels, and stays with the renders | B9 |
| 10 | **A selection over words already highlighted, or on a filled button, cannot be seen.** They have the same two colours | minor, composition | an image of critic B, not kept | Ground and ink of the selection are those of the highlight | The highlight in reverse is the user's decision (ADR 0018). One sentence in `README.md`, and an open point for the component | B8 |

B10, docs out of line, was mended in this run: `.ai-docs/code/internal/css.md`, `.ai-docs/code/tokens.md`, `.ai-docs/topics/design.md` and ADR 0040.

### To decide

| Question | Answer of the user |
| --- | --- |
| With no theme chosen, on a light system where the browser imposes dark, what does the page do? (2) | It stays light: `only light dark` on `:root`. ADR 0037 |
| Does `README.md` give fields and buttons the signed form now, or say only what its rules do not reach? (3, 4) | The signed form, now |
| Which of the others go into the next `/implementa`? (1, 5, 6, and the minor 7 to 10) | All of them |
| A line for the checklist of `/revisiona`, "Tests": "A test that stands in for a real condition (a print, a setting of the browser, a device) is compared once with the real one, and names what it cannot see." | Add it. Added in this run. It would have caught 5. A case of the evaluations can be seeded only once the fix exists: the fault is then the old expectation |

## Character

What must survive: paper one step under white; ink for every word and every action; the blue rule for structure alone; one violet node; Void Black for Brand, to the edge of the sheet; two attributes and no class in the sheet. The classes of finding 3 are names of the product, in `README.md` alone. No fix touches these, and 3 brings back a form the route already had.

## Before and after

The ten findings of the first crit. Images named here are those of the implementation.

| # | State | What it improved | What it worsened | The character |
| --- | --- | --- | --- | --- |
| 1 | fixed | `paper-dark.png`, `paper-controls.png`: page text from Lc 53 to 105, an empty field from 0 to 103 | no dark PDF of a dark page (the user decided) | held |
| 2 | fixed, for a chosen theme | `imposed-dark.png`: the strongest bar from Lc 0 to 88 in light, to 77 in dark | nothing; the page with no theme chosen is finding 2 here | held |
| 3 | fixed | `controls-*`: a link from Lc 54 to 96 | a visited link looks like any other (the user decided) | held: one violet again |
| 4 | in part | placeholder from 21 to 60 in dark, disabled button from 20 to 55 | the disabled field is now louder than the live one: finding 3. Controls not reached: finding 4 | lost in one place |
| 5 | fixed, in words | rules in layers declared after `armorer` win | nothing | not touched |
| 6 | fixed | ticks, progress and selected words in ink, in every section. `:root ::selection` is better than what the first crit asked | nothing | held |
| 7 | in part | the grey frame is gone from one sheet | the text at the edge of the second: finding 1 | held |
| 8 | fixed, in words | the cases of a variable, an inherited property and `@property` | nothing | not touched |
| 9 | fixed, in words | ground and ink together, or neither | nothing | not touched |
| 10 | fixed, by a rule of the product | `paper-dark.png`, right: node, bars and button are back | nothing | held |

## Independent critique

- Level: full, because the implementation it judges is full: a published interface of the tokens.
- Critic: `.claude/agents/critic-visivo.md` (A), `.claude/agents/critic.md` (B).
- Count A: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 168,940 tokens, 3.4 minutes.
- Count B: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 143,060 tokens, 4.1 minutes.
- Brief, reply, verdicts: `2026-12-24-style-sheet/critique.md`. Nothing was rejected, so there is no rebuttal.
- Only the critics found 4, 5, 6, 7, 9 and 10. Only the lead found 8. The lead had 1 and 3 as minor, and the critics gave them their gravity. The critics disagree on one point: B would leave a disabled field to the browser. The signed form, dashed, settles it for A.

## Sources

- The Figma file Personal Brand → Main, read through its MCP server on 2026-12-23: Brand Foundations, and the cards of Color Specification. No colour differs from the docs.
- Chrome headless shell 159.0.8154.112, the pinned browser: every render, computed style and print. Rerun by the lead on 2026-12-24.
- APCA 0.0.98G-4g constants of `apca-w3` 0.1.9, in a script checked on two known pairs: `#888` on `#fff`, 63.056; `#fff` on `#888`, −68.541.
- `.ai-docs/reports/systems/2026-12-21-colour-foundations.md` and its page `inuse`: the form of a disabled control, and of the forced colours.
- The brief `.ai-docs/reports/briefs/2026-12-19-colour-language.md`; the route in `.ai-docs/topics/design.md`; ADRs 0018, 0025, 0038, 0040 and 0036.
- The level references captured on 2026-12-19: the lead looked again at `github-primer` and `atlassian-color-states`, critic A at these and at `bootstrap-buttons-variants` and `datawrapper-colors`.

Not verified:

- Firefox and Safari: `@page` with a ground, `only` under a dark theme they impose, forced colours.
- Real paper and a real printer: only the PDF the browser makes.
- An imposed dark on a phone: seen through the setting of the browser on a computer.
- The five images of single states that the critics received (focus, selection, forced colours, a print with grounds) were made in a scratch folder and are not kept: what this report says of focus and of selection rests on them.
