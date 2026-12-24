<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of space and shape in design systems, 2026-12-23

- Skill: /ricerca-analizza
- Commit: `bf58af6` in the worktree `.claude/worktrees/space-and-shape`.
- Decision it serves: the next brief, on space and shape. The line of 28 px (ADR 0032) is a reference here, still a proposal; this report fixes no scale.

## Summary

- **The question:** how do the design systems of today set space, density, grid, corners, borders and elevation, and what does each choice ask of a brief whose reference is a line of text? Landscape, normal level.
- **The category counts space on 4 px, and it has considered the line.** 14 of the 15 default scales drawn are built mostly on multiples of 4, and none of the 15 is counted in lines. Cloudscape weighs a grid of baselines and gives its reason to leave it. 28 is a multiple of 4: the line and the 4 px step can live together, so the brief has to say what the line adds.
- **The unit is a second choice, hidden in the first.** Five of the 15 publish `rem`, which grows with the reader's text; nine publish `px`, which does not; one publishes both.
- **Shape is where a default is easiest to catch.** 16 of 18 systems round their corners, by size or by role. A surface told apart by a shadow or a fill alone vanishes in forced colours; one with a border or a transparent edge stays.
- **Two numbers were signed on the way (ADR 0062):** targets of 44 px at least, and the space between paragraphs measured as W3C does. The type route misses both in places.

## Questions

| What must we learn? | What waits on it |
| --- | --- |
| What unit do the systems count space in, and does a line of text do the work? | Whether the brief states the line as the unit, as a rule of composition, or not at all |
| What does "density" mean where it ships? | Whether one density holds in Brand, Evidence and Product |
| What holds a page together: columns, or lines of alignment? | What the brief asks of the grid, in a window, on A4, on a slide |
| How are corners and borders chosen? | Whether the shape of the signed type route is a rule or a sketch |
| What says that one thing is above another, in light, in dark and in forced colours? | Whether shadow enters the language at all |

## Method

- **Terms.** *Scale*: the short list of spaces a system allows. *Density*: how much a view holds for its area. *Gutter*: the space between two columns. *Radius*: the roundness of a corner. *Ring*: an edge drawn as a shadow with no blur. *Elevation*: what tells that one surface lies above another. *Token*: a named value of the system. *Mode*: a second set of values for the same tokens. *Forced colours*: the mode in which the platform replaces the colours of a page with the reader's own. *Target*: the area that answers a click or a touch. *Row pitch*: the distance from the top of one row to the top of the next. *`rem`*: a length counted on the reader's text size, 16 px unless they change it.
- **The systems.** 18, chosen by hand to cover product suites, public services, publishing, finance and developer tools. Values come from the published package (17 on npm, version and date in "Sources"); Geist publishes no package and was read on its pages, and Material's values come from both. The guides were read for the reasons.
- **The scales drawn** are 15: the default mode of each system with a closed list. Material and Tailwind allow any multiple of 4, and Geist publishes no scale. Other modes were searched too, and are named where they differ.
- **Seen.** 116 images taken today in Chromium 159, headless, at scale 1, with their origin beside each, in `~/.local/share/armorer/references/form-*`.
- **Three measures, on live pages.** *Gaps*: on 23 pages that explain or prove, the vertical distance between neighbours in the column of the main text; the 19 pages with ten gaps or more are counted, and neighbours that touch are counted apart. *Boxes*: on 33 pages, each element with a fill of its own, a full border or a shadow, and how many are rounded; the 27 pages with ten or more are counted. *Rows*: the row pitch of nine tables, of eight systems. Scripts and numbers are in `source/`.
- **Forced colours.** Eight surfaces of seven systems, with forced colours emulated.
- **Tools.** npm packages through `curl`, `gh api`, Chromium 159 over its debugging protocol, ImageMagick, `fonttools`, the Figma MCP, all read only.
- **Limits.**
  - No reader took part. Nothing here says which space reads better; it says what ships.
  - The systems and the pages were picked by hand, all in English, mostly large companies.
  - One window, 1440 × 900, one engine. The phone is known from the tokens, not from renders.
  - A package says what a system offers, not what its products use.
  - Pages were measured as loaded, with no menu or dialog open: the count of shadows says nothing of what floats.
  - The box count takes in the furniture of a site, such as menus and tags, and a table weighs as many boxes as it has rows.
  - Nine guide pages could not be read, so those reasons are missing ("Not verified"). The live tables of Ant, Primer and Salt gave no row to measure.

## Evidence

![Space scales of 15 systems, in their default mode, and of the signed type route, against multiples of 28 px](2026-12-23-landscape-space-and-shape/space-scales.png)

### What each system ships

Pixels at 100%. Density is a mode of the whole system; a compact version of one component is named as such. "Not found" means not in the package nor in the pages read.

| System | Space, and its unit | Density | Grid | Corners | Borders | Elevation |
| --- | --- | --- | --- | --- | --- | --- |
| Carbon | 2 to 160, 13 steps, `rem` | padding condensed or normal | 16 columns, gutter 32 | square; 4 and 8 wait behind the flag of version 12 | 1; focus 2 | layers of tone; one shadow for what floats |
| Fluent 2 | 2 to 32, 10 steps, `px` | none | 12 columns advised | 2 to 40, 9 steps, and circle | 1 to 4 | six shadows, 2 to 64 |
| Material 3 | multiples of 4 | 0 to −3, 4 less each, opt in | columns by window, then rulers | ten, 0 to full | 1 | tone first; six levels |
| Atlassian | 2 to 80, 13 steps, `rem`, split in gap and inset | none | 12 columns, gutter 16; 864 wide for reading | by role, 2 to 16 | 1; selected and focus 2 | four surfaces, two with a shadow |
| Primer | 2 to 128, 19 steps, `rem` | stacks at 8, 16, 24 | one to three panes | 3, 6, 12, full | 1, 2, 4 | ring and shadow |
| Cloudscape | 2 to 40, 9 steps, `px` | two modes | gutter 20 | by role, 4 to 20 | 1, 2 | cards with no shadow |
| GOV.UK | 5 to 60, 9 steps, `px`, smaller on a phone | none | two thirds and one third, gutter 30 | none, but 1 on a tag | 2 fields, 3 focus, 5 and 10 at the side | none |
| Radix Themes | 4 to 64, 9 steps, `px` | everything × 0.9 to 1.1 | not found | 3 to 16 × one factor | ring | six shadows |
| Ant Design | 4 to 48, 8 steps, `px` | one compact algorithm | 24 columns | 2, 4, 6, 8 | 1 | three shadows |
| USWDS | 1 to 120, 16 steps, `rem` | none; a compact table | 12 columns | 2, 4, 8 | 1, 2, then the spaces | five shadows |
| Spectrum | 1 to 96, 15 steps, `px` | some components, compact and spacious | not found; its page asks for a login | 0 to 16 by size | 1, 2, 4 | three shadows |
| Elastic UI | 2 to 64, 10 steps, `px` | none | not found | by role, 4, 8, 12, 16 | 1, 2 | shadows; in dark they open with an edge of 1 |
| Salt | multiples of 4, 8, 12 or 16, `px`; a list of its own on a phone | three on a computer, one on a phone | by window | 2 to 8, by density; or all square | 1; focus 2 dotted | five shadows |
| Source | 2 to 96, 15 steps, `px` and `rem` | none | 7 windows | 4, written in place | 1, 2 | rings only |
| Polaris (2025) | 1 to 128, 17 steps, `rem` | none | not found | 2 to 30 | 1, 2, 4 | shadows with a bevel |
| Porsche | fluid by window, and 7 fixed, `px` | none; `compact` on some components | five widths | 2 to 32 and full | not found; its pages refuse the reader | three shadows |
| Geist | none published | none | cells with visible guides | 6, 12, 16 by surface | ring | eight surfaces, four on the page, four above |
| Tailwind | any multiple of 4, `rem` | none | not found | 2 to 32 | not found | seven shadows |

### Live pages: the gaps

In the 19 pages counted, half the gaps or more fall on whole lines in 3, and on multiples of 8 px in 14.

| Page | Text on line | Gaps on whole lines | Gaps on 8 px | Usual gap between paragraphs, in lines |
| --- | --- | --- | --- | --- |
| Quanta | 16 on 30 | 100% | 0% | 1.00 |
| Carbon docs | 16 on 24 | 100% | 100%, since 24 is 3 × 8 | 1.00 |
| Cloudflare blog | 16 on 28 | 70% | 12% | 1.00 |
| Stripe blog | 18 on 28 | 4% | 100% | 0.86 |
| Distill | 20 on 31 | 0% | 78% | 0.77 |
| Nature | 18 on 28.8 | 0% | 100% | 0.56 |
| 11 others | | 0 to 22% | 0 to 100% | 0.54 to 0.89 |
| Gwern | 20 on 32 | 0% | 39% | none: all 117 pairs of paragraphs touch |
| Linear | 17 on 27.2 | 0% | 100% | none measured |

### Live tables: the rows

| Table | Row pitch | Text on line | Rows in lines |
| --- | --- | --- | --- |
| Cloudscape, compact | 31 | 14 on 20 | 1.55 |
| GOV.UK | 46 | 19 on 25 | 1.84 |
| Cloudscape, comfortable | 39 | 14 on 20 | 1.95 |
| Route C of the type, from its CSS | 55 | 18 on 28 | 1.96 |
| Geist | 40 | 14 on 20 | 2.00 |
| Radix Themes | 44 | 14 on 20 | 2.20 |
| Fluent 2 | 45 | 14 on 20 | 2.25 |
| Atlassian | 48 | 14 on 20 | 2.40 |
| USWDS, Carbon | 68, 48 | 17 on 25.4, 14 on 18 | 2.67 |

### Surfaces in forced colours

| Surface | Seen in | Its edge | In forced colours |
| --- | --- | --- | --- |
| Carbon, dialog | light, dark | border of 1 | stays |
| Carbon, tile | light, dark | fill, with a transparent outline of 2 | the outline appears |
| Salt, card | light, dark | border of 1, shadow when raised | stays |
| Fluent 2, card | light, dark | shadow, with an edge kept transparent | the edge appears |
| Material 3, panel and tabs of its page on cards | dark | fill | gone; the picture beside them keeps its border |
| Primer, dialog | light, dark | ring and shadow | gone: the text floats on the page behind |
| Geist, eight surfaces | light, dark | ring and shadow | gone: eight surfaces, none visible |
| Radix Themes, panel and buttons | light, dark | ring and shadow, fill | gone: a button is a word |

## Findings

1. **Space goes by 4 px; the line has been weighed, and left.**
   - Seen: 14 of the 15 scales drawn are built mostly on multiples of 4, GOV.UK's on 5. 24 is in 13 of them, 32 in 14; 28 in 2, 56 in 3, 112 in 2; 7, 14, 42 and 84 in none. Outside those defaults: Salt has 14 and 28 at high density, 42 and 84 at low, 56 and 112 for touch, 28 and 42 on a phone; Radix reaches 42 when scaled to 105%; Spectrum has 7 and 14 as paddings, and Primer 14; Material and Tailwind allow 28, 56, 84 and 112. The packages use `1lh`, the CSS unit for one line, 29 times, never as a step of a scale. Fluent's guide calls a baseline grid "especially useful with content that spans multiple columns"; Cloudscape's defines it, then takes the "soft grid", which measures type by its line height, because it "allows more flexibility and is more closely aligned to how websites are built". On live pages, Quanta and Cloudflare keep to the line and not to 8 px; Carbon's line of 24 keeps to both.
   - Read: the line as the unit goes against the category, and its best argument is flexibility. Armorer's own reason is that a claim is as tall as its lines (ADR 0032). The brief has to beat the plain rival: a step of 4 px with the line as a rule of composition, on which 28, 56, 84 and 112 already stand.
2. **28 is a multiple of 4, and they part only where the line is halved.**
   - Seen: 28, 56, 84 and 112 are 7, 14, 21 and 28 steps of 4. A half and a quarter of the line, 14 and 7, are not; a seventh is 4.
   - Read: whether the inside of a control goes by quarters of the line or by 4 px is a choice, and nothing in the numbers forces it. The brief can leave it to the routes.
3. **The signed type route uses both, and does not say so.**
   - Seen: its three files on a line of 28 write 64 spaces as numbers: 29 are quarters of the line, 39 multiples of 4, 15 of them both, 11 neither (2, 11, 13, 18, 22). Margins and row gaps: 23 of 33 are quarters, 18 multiples of 4. Paddings, column gaps and offsets: 6 of 31 are quarters, 21 multiples of 4. Spaces set through a variable are not in the count, such as its side margin of 64 and its gap of 40.
   - Read: down the page the route leans to the line, across it and inside things to 4 px. That is a habit of one hand, not a rule yet.
4. **A line is a different number in each medium, and `px` or `rem` is a choice about the reader.**
   - Seen: the route sets a window on 28, the CV on 24, the slide on 54. DTCG 2025.10 allows a dimension in `px` or `rem` only. Of the 15 scales, five are published in `rem` (Carbon, Atlassian, Primer, Polaris, USWDS), nine in `px`, Source in both.
   - Read: "one line" can be the name of a space, and each medium resolves it to its number. In `rem` that number grows when the reader enlarges the text; in `px` the text grows and its spaces do not. ADR 0031 asks for text to 200% with nothing lost, so the brief has to say which of the two it wants.
5. **The space between paragraphs was signed in words that three readings fit.**
   - Seen: ADR 0031 says "paragraphs apart by at least 1.5 times the line spacing". For 18 on 28: from top to top, 14 px of gap are enough; by W3C's explanation of WCAG 2.2, 1.4.8, 250% of the font's single line from top to top, Inter needs 26.5 px; as empty space, 42. Route C sets 18. On the 17 live pages with a gap, it runs from 0.54 to 1 line.
   - Read: the user chose W3C's reading (ADR 0062). It depends on the family: one whole line is enough for Inter at 18 on 28, but Literata, whose single line is taller, asks 38.8 px. The brief has to say how a page of prose in Literata parts its paragraphs.
6. **Density is three things.**
   - Seen: an amount of information (Main's dials, "Density refers to the amount of information"; Material's "information density"); a mode that takes space out and leaves the text alone (Cloudscape, Material, Carbon); a scale for everything, text included (Radix, Salt, Ant). Cloudscape's compact mode takes a row from 39 to 31 px and shows 18 rows for 12. Three systems limit theirs: Cloudscape keeps it off help, alerts and errors; Material never applies it by default under a target of 48; Salt says its high density fails WCAG 2.2 AA.
   - Read: ADR 0031 fixes text at 18 and 16 px, which closes the third kind. The first and the second are open, and the 44 px of ADR 0062 put a floor under the second.
7. **A row is about two lines.**
   - Seen: eight systems run from 1.55 to 2.67 lines; route C is at 1.96. In pixels it is 55, against 31 to 48 in the systems with text at 14.
   - Read: our rows are in the norm by proportion. What makes them tall is the text size the user chose, so a tighter table has to come from fewer lines in a row, not from less space.
8. **Grid: columns for products, one split for reading, and rulers.**
   - Seen: Carbon has 16 columns, Atlassian, USWDS and Fluent 12, Ant 24. For reading, GOV.UK takes two thirds, Atlassian narrows to 864. Material adds rulers, lines that content aligns to across windows. Route C hangs its Evidence page on one line, at 632 of 1440; its Product page is in two columns, at 64 and 1016, where only the menu stands on 632.
   - Read: the route has a line of alignment for proof and a column grid for work, and nothing says how the two are one hand. That is a question for the brief.
9. **Corners follow size or role.**
   - Seen: 16 of the 18 systems round their corners. Carbon ships square and prepares 4 and 8 for its next version; GOV.UK rounds one thing found, a tag, by 1 px; Salt can be all square. For a button: Fluent and USWDS take 4, Atlassian and Primer 6. A radius of 2 goes to the smallest things: badges and checkboxes (Atlassian, USWDS), shapes under 32 px (Fluent). Material states the rule for a corner in a corner: "Outer radius - padding = inner radius". On live pages a median of 53% of boxes is rounded; 3 of 27 pages have none.
   - Read: the 2 px of route C on a button of 44 is less than those four systems give a button. Its notes state it with no reason, so it may be a signature or an accident.
10. **Borders: 1 at rest, 2 when it matters.**
    - Seen: so in Atlassian, Primer, Elastic and Carbon; GOV.UK goes to 3 for focus. Primer, Geist and Radix draw an edge as a ring, and lose it in forced colours, where the CSS standard sets shadows to none. Carbon's tile and Fluent's card keep a transparent outline or border, which appears there.
    - Read: Armorer's hairline is structure (ADR 0007), so it has to survive forced colours. A border does, and so does a transparent edge behind a fill; a ring does not.
11. **Elevation: many levels, and advice to spend few.**
    - Seen: six shadows in Fluent and Radix, seven in Tailwind, five in Salt and USWDS. Atlassian: raised surfaces "can create visual noise, so don't use to group content when a border or white space would suffice". Geist: "Favor the lowest elevation that still reads as elevated against its background". Material: difference of tone by default. In dark, a higher surface is lighter (Carbon, Atlassian). At rest, with nothing open, 16 of 27 live pages show no blurred shadow. Main: "Keep the standalone logo, text, icons, controls, status indicators and charts flat".
    - Read: at rest a page can do without shadow. What covers another surface is not settled by this evidence, since no overlay was measured on the live pages: a fill alone vanishes in forced colours as a shadow does, and our colours have a page, a raised and a pressed surface, none for a menu or a dialog.
12. **The newest scales name the job, not only the size.**
    - Seen: Atlassian splits gap from inset, Spectrum layout from component, Cloudscape what follows density from what does not.
    - Read: if Armorer takes two rules, one between things and one inside them, the names can say which is which.
13. **A target has a size in three sources, and it was missing in ours.**
    - Seen: WCAG 2.2 has 24 (AA) and 44 (AAA), the WCAG 3 draft of 9 December has none; Apple 44 as default and 28 as minimum on a phone; Material 48. In route C the buttons are 44 px high: a line of 28, two paddings of 7, two borders. The choices of its filters are 36, the links of its menu 21.
    - Read: the user chose 44 (ADR 0062). It is no multiple of 28 nor of its quarters, so a list of choices cannot sit on the line by itself: 44 breaks the rhythm, 56 keeps it and costs space. The brief has to give both numbers to the routes.

### The landscape compared

| Criterion | What most do | The other way | Route C of the type, today | What the brief has to ask |
| --- | --- | --- | --- | --- |
| Space | a list on 4 px (14 of 15), in `px` (9) or `rem` (5) | the line (2 pages of 19, and Carbon's, where both agree) | both, unsaid | What does the line rule, and what does it add to a step of 4 px? |
| Density | none for the system, or a mode that takes out space | scale everything, text too | one | What does "dense" mean in Product: more information, less space, or both? |
| Grid | 12 or 16 columns | a split, or rulers | a line at 632 for proof, two columns for work | What does each medium align to, and what do they share? |
| Corners | by size or role, 2 to 16 | square | 2 on controls, none elsewhere | What does a corner say of Monad, and by what rule does it change? |
| Borders | 1, then 2 for selected and focus | a ring as a shadow | hairlines of 1, focus 2 | How does each edge survive forced colours and print? |
| Elevation | shadows, 3 to 7, spent with care | tone and border | tone and hairline | What tells that one surface covers another? |

## Opportunities

1. From 1, 2 and 3: how might we make the line do something a step of 4 px cannot, that a reader sees?
2. From 4 and 8: how might we give each medium its line and its alignment, so that a CV, a slide and a page look like one hand?
3. From 6, 7 and 13: how might we show more in Product by choosing and ordering, with text that never shrinks and targets of 44?
4. From 9: how might we make the corner say something of Monad, whose artwork is parallel lines, rather than take the round default or the square one?
5. From 10 and 11: how might we say "this is above that" in light, dark, forced colours and print?

## Open questions

- Does a page built on lines read better, or look calmer, than one on 4 px? Only a trial with readers would say; the user deferred studies with people.
- How do these systems recompose on a phone, and what do their menus and dialogs look like over a page? Captures at 390 and 320, with each overlay open, would answer.
- What covers another surface in Armorer? A need of colour for `/sistema-progetta`, once the brief has asked for it.
- Is the smallest hairline still a hairline on paper? The A4 has to be printed.

## To decide

| Question | Recommendation | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| How is "paragraphs apart by at least 1.5 times the line spacing" (ADR 0031) measured: as W3C explains it (about 25 to 26 px for 18 on 28), from top to top (14), or as empty space (42)? | W3C's explanation: it is the reading of who wrote the rule | W3C's explanation. ADR 0062. The numbers shown were Inter's: Literata's, 38.8 px, was computed after the answer |
| What is the smallest target: 44 px, 24 px, or left to the brief? | 44 px for controls, links in a sentence exempt | 44 px. ADR 0062. That the filters and the menu of route C are under it was measured after the answer |
| Is the shape drawn in the type route (corners of 2, no box, hairlines under rows, the line at 632) fixed, open, or fixed but for the corners? | open: ADR 0032 signs the rule of the text only, and the 2 px has no written reason | open; in `.ai-docs/topics/design.md`, "Direction" |
| Two lines for `.claude/skills/ricerca-analizza/SKILL.md`. In "Role and bar": "An absolute word (none, every, only, nobody) names the set it was counted on, and that set is searched again, in each mode and variant the source ships, before the critique." It would have caught findings 1, 2, 10 and 12. In "Report", item 5: "In a landscape or an evaluation each finding has two parts, `Seen:` with its evidence and its count, then `Read:` with what it means for the work." It would have caught findings 9 and 15 | add both | add both; written in this run, and followed in this report |

Whether shadow enters the language was in the plan of these questions and was left out: after finding 13 of the critique the evidence covers pages at rest only. It goes to the brief, as the last row of "The landscape compared".

## Independent critique

- Level: normal, because a landscape informs the next brief (`.ai-docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 18 findings, one of them split: 18 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 189,008 tokens, 4 minutes.
- The brief, the reply and the rebuttal, word for word: `.ai-docs/reports/research/2026-12-23-landscape-space-and-shape/critique.md`.
- After the critique, and not seen by the critic: the Seen and Read form, the paragraph gap by family, the targets of route C, the radius of buttons, ADR 0062.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, blocking: "none" is said of the 15 default scales, and the modes that hold those steps are named | rerun on `theme.css` of Salt and `layout.json` of Spectrum; the search in every mode also found Radix at 105% | `bar:` the line on absolute words |
| 2 | Accepted, blocking: the unit each system publishes is in the table, and `px` or `rem` is a question of its own | `index.js` of `@carbon/layout`, the tokens of Atlassian, Primer and Polaris in `rem`; USWDS writes 1,765 paddings and margins in `rem` against 200 in `px` | `bar:` the same line |
| 3a | Accepted, important: every capture is reported, Carbon's tile and Material included | `measures.json`, `edges`, now with the outline | `work:` |
| 3b | Rejected: the tile keeps its edge in forced colours | its capture shows an outline on four sides; `_tile.scss:49` in `@carbon/styles`, `outline: 2px solid transparent` | |
| 4 | Accepted: dialog and tile captured again in the theme g100, the two wrong images removed; Geist and Radix were seen in light on `form-geist-materials` and `form-live-radix-playground` | `measures.json`, `carbon-g100`: `rgb(38, 38, 38)` on `rgb(22, 22, 22)` | `held:` `.ai-docs/principles.md`, principle 19 |
| 5 | Accepted: the three readings are given and the user chose | "To decide"; ADR 0062 | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Observation apart from reading" |
| 6 | Accepted: both guides are quoted in finding 1 | the pages of Fluent, "Baseline grid", and of Cloudscape, "Laying content" | `work:` |
| 7 | Accepted: finding 8 gives both pages | `C-product-light.png` of the type route: content at 64 and 1016 | `work:` |
| 8 | Accepted: finding 2 says that the halves are a choice | 28 = 7 × 4 | `work:` |
| 9 | Accepted: `census.py` counts by property, and the limits of the count are said | margins and row gaps 23 of 33, the rest 6 of 31 | `bar:` the line on `Seen:` and `Read:` |
| 10 | Accepted: the four cells corrected, and "Density" defined as a mode of the system | the files the critic names, read again | `bar:` the line on absolute words |
| 11 | Accepted: the cells filled from the packages; what stays "not found" has its reason | `_settings-spacing.scss` of USWDS, `variables.css` of Porsche, `dist` of Source | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Every criterion the request names" |
| 12 | Accepted: finding 9 compares 2 px with the radius four systems give a button | the shape pages of Fluent and Atlassian, the settings of USWDS, `radius.css` of Primer | `bar:` the line on absolute words |
| 13 | Accepted: "at rest, with nothing open", and the question on shadow goes to the brief | `capture.mjs`: one measure after load | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Limits said" |
| 14 | Accepted: neighbours that touch are counted apart, and Carbon's tie is said | `analyse.mjs`: Gwern, 117 pairs of 117 | `work:` |
| 15 | Accepted: the last column holds questions; finding 10 allows a transparent edge | "The landscape compared" | `bar:` the line on `Seen:` and `Read:` |
| 16 | Accepted: 31 to 48, and the three tables with no row are in the limits | `measures.json`, `tables` | |
| 17 | Accepted: in the limits and in "Not verified" | the nine saved pages, of 128 to 225 bytes | |
| 18 | Accepted: new title, and the mode in the caption | `space-scales.png` | |

### Rebuttal

- 3b went back once, with its counter-evidence; the critic withdrew it, and lowered the rest of finding 3 from blocking to important.

## Sources

All read on 2026-12-23. The npm packages were unpacked and read, never run.

- **Packages, with their date of publication**: `@carbon/layout` 11.65.0, `@carbon/grid` 11.68.0, `@carbon/styles` 1.122.0 and `@carbon/themes` 11.88.0 (2026-12-16); `@fluentui/tokens` 1.0.0-alpha.25 (2026-11-24); `@material/web` 2.5.0 (2026-07-15); `@atlaskit/tokens` 20.17.0 (2026-12-17); `@primer/primitives` 11.10.1 (2026-12-07); `@cloudscape-design/design-tokens` 3.0.121 and `@cloudscape-design/components` 3.0.1441 (2026-12-17); `govuk-frontend` 6.6.0 (2026-10-15); `@radix-ui/themes` 3.3.0 (2026-01-31); `antd` 6.7.4 (2026-12-14); `@uswds/uswds` 3.14.0 (2026-08-18); `@adobe/spectrum-tokens` 15.9.1 (2026-11-22); `@elastic/eui-theme-borealis` 8.5.0 (2026-12-15) and `@elastic/eui-theme-common` 10.3.0 (2026-12-01); `@salt-ds/theme` 1.50.0 and `@salt-ds/core` 1.77.0 (2026-12-05); `@guardian/source` 14.0.0 (2026-10-08); `@shopify/polaris-tokens` 9.4.2 (2025-03-17); `@porsche-design-system/components-js` 4.12.0 (2026-12-14); `tailwindcss` 4.3.5 (2026-11-06).
- **Carbon's version 12**: the pull requests #22814 (2026-08-13) to #24054 (2026-11-18) of its repository; in the styles the corners stand behind `'enable-v12-release': false`.
- **Guides, no version unless said**: `carbondesignsystem.com` (spacing, updated on 30 September 2026; 2x grid, on 25 September; colour); `fluent2.microsoft.design` (layout, shapes, elevation); `m3.material.io` (shape, spacing, grids, density, elevation, cards); `atlassian.design` (spacing, grid, radius, border, elevation); `cloudscape.design` (spacing; density, of 1 June 2022); `design-system.service.gov.uk` (spacing, layout); `radix-ui.com/themes` (spacing, radius, shadows, playground); `saltdesignsystem.com` (density, spacing, elevation); `spectrum.adobe.com` (spacing); `designsystem.digital.gov` (spacing units, shadow); `eui.elastic.co` (sizing, borders, high contrast); `primer.style` (layout, size); `vercel.com/geist` (materials, grid, table); `ant.design` (proximity, shadow); `tailwindcss.com` (theme); Linear, "A calmer interface for a product in motion"; Apple's Human Interface Guidelines (layout, materials, accessibility).
- **Live pages and images**: `~/.local/share/armorer/references/form-*-2026-12-23.png`, each with a `.txt` that gives its URL, its title and its SHA-256; the pages measured are also in `source/measures.json`.
- **Standards**: WCAG 2.2, Recommendation of 12 December 2024, 1.4.8, 2.5.5 and 2.5.8; Understanding 1.4.8, updated on 6 September 2026; Technique C21, updated on 12 January 2026; WCAG 3, Editor's Draft of 9 December 2026; CSS Color Adjust 1, Candidate Recommendation Snapshot of 16 December 2025; CSS Values 4, Working Draft of 12 March 2024 (`lh`, and borders thinner than a device pixel); CSS Backgrounds 3, Candidate Recommendation Draft of 11 March 2024; CSS Inline 3, Working Draft of 18 December 2024; DTCG Format 2025.10, at `882ebd6716ab` of its repository.
- **Main**, the Figma file *Personal Brand → Main*, through the Figma MCP: Brand Foundations and Color Specification, but for its old Brand Book frame.
- **In the repository**: ADRs 0006, 0007, 0018 and 0028 to 0032; `.ai-docs/reports/directions/2026-12-23-type-language.md` with its `source/C/`; `.ai-docs/reports/briefs/2026-12-23-type-language.md`; `.ai-docs/craft.md`. The single line of each family was read from the font files of the type route.
- **Not verified**:
  - Pages that did not open: Carbon's shape and layer, Elastic's shadow, Porsche's grid and spacing, Spectrum's rounding, drop shadow, layout and component spacing. For Source, only the package was read: the frame of its storybook stayed empty.
  - What the products of these companies use, against what their systems offer.
  - The claim of Fluent and Cloudscape on how a baseline grid helps or hinders a reader: neither page gives a source.
