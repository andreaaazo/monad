<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the style sheet, 2026-12-23

- Skill: /direzione-critica
- Commit: `eef0b31` (Monad), in the worktree `.claude/worktrees/token-outputs`.
- The work: `.ai-docs/reports/reviews/2026-12-23-implementation-css-and-json-outputs.md`, increment 1 of `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md`: `tokens/generated/armorer.css`, compared with the signed sheet of `.ai-docs/reports/systems/2026-12-21-colour-foundations.md`.
- Parts: `2026-12-23-style-sheet/critique.md`, the briefs, replies and verdicts of the two critics.
- Renders: `2026-12-23-style-sheet/`, made by `source/render.mjs` with Node 26.15.0, Chrome headless shell 159.0.8154.112, Poppler and ImageMagick; two runs gave the same bytes. The twelve images of the implementation are named by their path there, and were made again: the same bytes.

## Verdict

- **Revise.** On the screen the colours are the signed ones, and the sheet mends both faults of the signed one. On paper it brings a new one: in a page of a chosen dark, or of Brand, the words of a native field cannot be read (finding 1, blocking).
- Four important findings stand beside it. Each fix is small and was tried; the user chose the form of the two that had one.
- Level: full, as the implementation it judges. First crit of this work.

## First look

Written on the twelve images of the implementation, made again from their source, before its rationale was opened again. It is not a fresh look: the reader made this work, in this same session. The first looks of the two critics count for more.

- What it says: a page that reports a measure, calm and exact; the same page wears three dresses, paper, night and black, and stays itself in each.
- To whom: someone who reads numbers for work, by day and by night.
- What makes it different: one violet point beside the title, greys that lean to that violet, a thin blue line; the rest is anonymous: the face of the machine, four bars that measure nothing.
- What the eye trips on: in every dark page the native field, a slab of warm grey with round corners among violet greys with square ones, its "Find a run" almost not there; in `misuse`, a white field on black; in light, a title paler than the label of a field.

Critic A, the visual one: "one set of quiet tinted neutrals with a violet node, which follows the reader's system and now takes the browser's own controls dark with it"; "The browser's grey fields and blue marks beside them belong to someone else."

## Against the references

- **Colour in controls.** `bootstrap-buttons-variants`, the ordinary level, fills eight buttons with a hue each; the page of the roles is above it: one ink for every action. `github-primer`, the good one, shows a dark field that belongs to its page. The native field here does not: pure grey, and sky blue marks (`controls-dark-scale-1.png`, middle). With the lines of findings 3, 4 and 6 it does (same image, right). `atlassian-color-states`, the excellent one, is about states shown together: no component exists, so it is not judged.
- **Colour in evidence.** The bars step from strong to weak in one ink, as the grey bars that `datawrapper-colors` marks "better". Under a dark theme that the browser imposes, the strongest bar becomes the one that is not seen (finding 2): there the figure is below the ordinary level, since it says something false.
- **Colour in a brand composition.** Not judged: the image of the excellent level is still missing, and no cover was made.

## Creative rubric

The sheet draws no form of its own; it is judged on what it carries into a page.

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Holds on the screen: the field is held by neutrals and one point is lit, beside the title in every row of `automatic`, `chosen` and `brand`. On paper the point goes out: an empty ring (`paper-dark.png`, finding 10). |
| Distinctiveness | Holds in the roles: violet greys, blue rule, ink actions. Fails where the browser draws: links, ticks and selection are those of any page (findings 3 and 6). |
| Specificity | The three themes pass the swap test by the node and the rule. The sample page itself is a stand-in, and is not the work. |
| Fit | Holds: calm, exact, for people who read measures. |
| Simplicity | Holds: two attributes and 30 properties. |
| Coherence | Fails in one place: a dark link is a blue-violet beside the violet of the node, which must mean one thing (brief, criterion 2). |
| Craft | Holds on the screen at scales 1 and 2. Fails on paper: slabs in place of fields (finding 1), a grey frame round Void Black (finding 7). |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | The values pass. The browser test compares the 30 roles in each view, and passes. On the signed pages `inuse`, `data`, `node` and `brand`, drawn with either sheet, no channel differs by more than 4 levels of 255; on `roles` only the scrollbars change. The promises fail: "wins over the preference of the system" (finding 2) and "Your own rules win over the file" (finding 5). |
| Completeness | FAIL | Themes, Brand, sections and forced colours are there. Paper, which is supported, and an imposed theme have no decided form (findings 1 and 2). |
| Generativity | FAIL, in one place | A page with a link needs a rule the system does not give (finding 3). |
| Accessibility | FAIL | Lc 0 for the words of a printed field (finding 1); Lc 54 for a link (finding 3); Lc 36 and 20 for the edge of a box and the text of a disabled button (finding 4). The empty field, Lc 21, is the user's decision (ADR 0038). |
| Behaviour | NOT SEEN | Native focus is clear in each view (`controls-*`). Order of focus, text at 200% and the longest content need a component or a real page. Motion: NOT APPLICABLE. |
| Words | PASS | `README.md` is clear; what it says wrong is in findings 4, 5 and 8. Its voice was not judged: NOT SEEN. |

## Findings

Who found each: L the lead, A the visual critic, B the critic of the system. L wrote its own before either reply arrived. The gravity is the highest one given.

| # | Finding | Gravity, kind | Seen in | Evidence | Fix, how it will be seen, and its cost to the character | Who |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | **On paper, the native fields of a chosen dark page and of a Brand page are dark slabs whose words cannot be read.** A browser prints without grounds by default: it drops the ground of the page, darkens the text, and keeps the fill of the field. The signed sheet printed it well. The user knew only that "a chosen dark prints dark", which is false there | blocking, execution | `paper-dark.png`, `paper-dark-controls.png`, `paper-brand.png`: above, signed and new | An empty field: Lc 0, from 103. A filled one: 49, from 106. A disabled one: 8, from 82. The text of the page: 53 to 62 in both sheets | Decided by the user (ADR 0040): in print, `[data-theme="dark"]` takes `color-scheme: only light !important`, before the scheme of a context; `[data-context="brand"]` takes `print-color-adjust: exact`. Seen: same images, below left. Tried: labels at Lc 105, fields at 103. Cost: no dark PDF of a dark page; much ink for Brand. A filled button, which prints black today, then prints its label at Lc 47, as every light page already does: finding 10 | L, A1, B3 |
| 2 | **A reader who chose light gets dark when the browser imposes dark, and the strongest bar of a chart disappears.** The roles turn dark, then the browser darkens the light ones. Only Brand has the keyword that forbids it. A chosen dark on a light system has the same fault | important, execution | `imposed-dark-light-chosen.png`, middle, first bar | The bar at Lc 0 on its panel; signed: 10. Page `#121319` where `#f3f1f4` was chosen. ADR 0025 puts the choice of the reader first | `only light` and `only dark` on the two themes, with a browser test under an imposed dark. Seen: same image, right, the bar at Lc 88. No cost. A page with no attribute stays free, as ADR 0025 asks | B1; L for the bar and for dark |
| 3 | **In dark and in Brand a link has a colour of the browser, under the target, and near the violet of the brand.** No role and no line of `README.md` says what a link looks like | important, composition | `controls-dark-scale-1.png`, `controls-brand-scale-1.png`, first two lines, middle | `#9e9eff`, Lc 54, where text asks 75; visited `#d0adf0`, 65. Signed: 13 and 8, so it improved | Decided by the user (ADR 0036): `README.md` tells a product to give a link `--color-text-primary` and to keep its underline. Seen: same images, right, Lc 96. Cost: a visited link looks like any other | L, A2, B4 |
| 4 | **`README.md` and the open point name the empty field alone; in dark more native parts are too faint.** The edge of an unchecked box, of a radio button and of a track; the text of a disabled button | important, execution | `controls-dark-scale-2.png`, middle: Marks, Range, Progress, second Compare | Edge `#858585`: Lc 36 on the page, 29 on its own fill, for a target of 45. Disabled text: 20, for a floor of 30; signed, 9 | `README.md`: "In a dark theme the browser draws the edge of its controls and the text of a disabled button too faintly", then the three roles for an enabled field, and "draw a checkbox, a radio button, a range and a disabled button from the roles", with `--color-border-control` and `--color-text-disabled`. Not on a disabled field: with the edge of an enabled one it looks enabled, also under forced colours (tried). No cost | L, A3, B4 |
| 5 | **"Your own rules win over the file" is false for a product that uses cascade layers and declares them before the link.** The sheet then wins, on the ground and on a role, and says nothing | important, execution | no render: computed styles | `@layer app { section { background-color: rgb(1,2,3) } }` before the link: the section keeps the dark page of the sheet. After it: `rgb(1, 2, 3)` | `README.md`: your rules win when they stand outside a layer, or in a layer declared after `armorer.theme` and `armorer.context`. The browser test tries both orders. No cost | B2 |
| 6 | **Ticks, progress and selected words are blue, which is no role.** The signed pages select in reverse ink | minor, composition | `controls-dark-scale-1.png` and `controls-light-scale-1.png`, Marks to Selected words | `#99c8ff` and `#0337a3` in dark. Brief, criterion 1: no colour outside the roles | Two lines in `README.md`: `accent-color: var(--color-action-primary)`; `::selection` with `--color-surface-highlight` and `--color-text-inverse`. Seen: same images, right. Not in the sheet, which styles no control | L, A4 |
| 7 | **With grounds, or with the fix of 1, a printed Brand page has a grey frame.** The margins take the dark of the browser, no longer white | minor, execution | `paper-brand.png`, below left | `#121212` round `#030306` | `README.md`: a Brand page that fills the sheet sets `@page { margin: 0 }`. Seen: same image, below right. For a dark page, 1 removes it | L, A6, B5 |
| 8 | **A variable of a product freezes in more cases than `README.md` says**: one of its own registered with `@property`, and an inherited property such as `fill` set on `:root` | minor, execution | no render: computed styles | In a dark section of a light page, a registered `--mine` gives the light page, and `fill` the dark ink | One sentence in `README.md` that covers a role, a variable that reads one, and an inherited property | B6 |
| 9 | **A product that sets only its ground gets light ink on it, on a dark system** | minor, execution | no render: computed styles | `body { background-color: white }`: text `oklch(0.95 …)` on white | `README.md`: set the ground and the ink together, or neither | B7 |
| 10 | **On paper, what a page draws as a ground goes away: the violet of the node, the bars, the fill of a button.** It was so with the signed sheet. It takes away the one mark of the brand, and leaves the label of the button at Lc 47 | minor, composition | `paper-dark.png`, below left and below right | The node is an empty ring; the four bars are not there | `README.md`: a mark, a bar or a filled button keeps its colour on paper with `print-color-adjust: exact`. Seen: same image, below right. Then each component of the system carries it | L |

Rejected: A5, a theme inside a Brand section. Nothing nests there (ADR 0018), `README.md` says so, and a rule that hides the mistake is a silent fallback (principle 11).

### To decide

| Question | Answer of the user |
| --- | --- |
| What does paper show of a dark page and of a Brand page? (1) | A chosen dark prints in the colours of the light theme; Brand keeps its black. ADR 0040 |
| What colour is a link? (3) | Ink, underlined, said by `README.md` and not written in the sheet. ADR 0036 |
| A line for the checklist of `/revisiona`, "What is seen": "A change of a theme or of `color-scheme` is rendered on every link and control the browser draws by itself, on paper without the grounds and with them, and under a dark theme the browser imposes." | Add it. Added in this run. It would have caught 1, 2, 3, 4 and 7. A case of the evaluations can be seeded only once the fix exists: the fault is then the fix taken away |

## Character

What must survive: paper one step under white; ink for every word and every action; the blue rule for structure alone; one violet node; Void Black for Brand; two attributes and no class. No fix touches these on the screen. Finding 10 gives the node back its violet on paper. The fix of 3 gives up the look of a visited link, and the fix of 1 a dark sheet of paper.

## Before and after

Signed sheet first, new sheet second.

| Where | What it improved | What it worsened | The character |
| --- | --- | --- | --- |
| No attribute, dark system (`automatic-scale-1.png` of the implementation) | light words on white become a readable dark page | nothing | held, and now seen at the first visit |
| No attribute, light system (same image) | the ground of paper is there, so the panel separates | nothing | held |
| Native controls in dark and Brand (`controls-dark-scale-1.png`, `controls-brand-scale-1.png`) | links from Lc 13 to 54; no white glare; menus and scrollbars dark | placeholder from 72 to 21 (the user decided); unchecked boxes from white to an edge at 36 | the greys of the browser are not ours: 4 and 6 |
| Forced colours (`forced-colours-dark-chosen.png`) | the calendar of a date field can be seen | nothing; the sample pages are identical to the pixel | held |
| Paper, no attribute, dark system | pale words become ink | nothing | held |
| Paper, chosen dark and Brand (`paper-dark.png`, `paper-brand.png`) | nothing | fields that cannot be read; a grey frame when grounds are printed | lost: 1 and 7 |
| Dark imposed on a chosen light (`imposed-dark-light-chosen.png`) | nothing | the strongest bar from Lc 10 to 0 | lost in both: 2 |
| Widths 320 and 1440 | light is identical; in dark only the native field changes | nothing | held |

## Independent critique

- Level: full, because the implementation it judges is full: a published interface of the tokens.
- Critic: `.claude/agents/critic-visivo.md` (A), `.claude/agents/critic.md` (B).
- Count A: 6 findings: 5 accepted, 1 rejected, 0 to decide; 0 withdrawn. Cost: 183,143 tokens, 3.2 minutes.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 142,625 tokens, 2.6 minutes.
- Brief, reply, verdicts and rebuttal: `2026-12-23-style-sheet/critique.md`.
- Only the critics found 2, 5, 8 and 9. Only the lead found 10. Critic A gave 1 its gravity, blocking; the lead and critic B had it as important. The rule is on A's side: a requirement of principle 21 fails.

## Sources

- CSS Color Adjustment Module Level 1, W3C Candidate Recommendation Snapshot of 16 December 2025, read at `https://www.w3.org/TR/css-color-adjust-1/` on 2026-12-23: 2.1, "only: Forbids the user agent from overriding the color scheme for the element"; 2.3; 4.1, `print-color-adjust`, initial `economy`, inherited: "a user agent might ignore any backgrounds and adjust text color to be sufficiently dark". Its source in `w3c/csswg-drafts` at `0a7722fef29a` says the same.
- Auto Dark Theme, `https://developer.chrome.com/blog/auto-dark-theme`, last updated 2021-10-21, read on 2026-12-23: a page opts out with `color-scheme: only light`. It is old: the pinned browser was tried too.
- Chrome headless shell 159.0.8154.112, the pinned browser: every render and computed style.
- APCA 0.0.98G-4g constants of `apca-w3` 0.1.9, in a script checked on two known pairs: `#888` on `#fff`, 63.056; `#fff` on `#888`, −68.541.
- The brief `.ai-docs/reports/briefs/2026-12-19-colour-language.md`; the route in `.ai-docs/topics/design.md`; ADRs 0006, 0018, 0025, 0038; the last crit of the colours, `.ai-docs/reports/crits/2026-12-21-design-systems-colour-foundations-3.md`.
- The level references: `bootstrap-buttons-variants`, `github-primer`, `atlassian-color-states` and `datawrapper-colors`, captured on 2026-12-19, looked at in this run.

Not verified:

- Firefox and Safari: how they print a native field, and whether they impose a theme.
- Real paper and a real printer: only the PDF the browser makes.
- An imposed dark on a phone: seen through the setting of the browser on a computer.
- The typefaces of the brand, which are not in the repository.
- The first frame, before the sheet loads, on a dark system.
