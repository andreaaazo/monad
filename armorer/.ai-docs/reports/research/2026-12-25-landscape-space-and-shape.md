<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of space and shape in dense and varied interfaces, 2026-12-25

- Skill: /ricerca-analizza
- Commit read: `debb0a9b`.
- Every system named here is evidence of what a rule does and where. None is a model, and an example is an example.

## Summary

- **The question:** what evidence from outside speaks for and against today's rules of space and shape, in interfaces that are dense and varied? Landscape, normal level.
- **Corners:** in three live tests on 7.1 million people, round buttons changed clicks by 0.16% to 0.73% against square ones. No difference was significant, and all of them lean to round. Across 61 studies people like curved shapes a little more.
- **States:** of 12 systems measured, none dashes a disabled button or field, and none answers a press of its standard button with a double line. Of the ten whose button has a line at rest, eight keep it as it is on hover, one thickens it and one drops it.
- **Density:** all 16 spacing scales read have steps under 14 px, from two to six of them. In 15 views of 12 products, 70% to 98% of the paddings, margins and gaps are under 14 px.
- **Elevation:** of the 15 systems whose menu was read, 14 give it a shadow, and all 15 put a veil behind a dialog. No controlled study was found that compares a shadow with an edge.
- **Grid:** in ten of the 15 views the main content runs to the edge of its pane at 1920 px, and in five it is capped, at 1200 to 1620 px. Six systems publish named layouts or panels: five have more than one, and Vanilla has one with optional parts.

## Questions

| What must we learn? | What waits on it |
| --- | --- |
| Do square corners cost use, and what do those who left or chose them say? | Keep, refine or replace the rule of square corners |
| How do dense systems tell hover, focus, pressed, selected and disabled apart? | The edges of 1 and 2 px, the double line, the dashes |
| What distances under 14 px do controls use, and how does density vary? | The scale 14, 28, 56, 112 |
| What tells one surface above another, in light and in dark? | The rule of no shadow |
| What layouts do systems publish, and how do they change with the window? | The seam as the one composition |

## Method

- **Terms.** *Radius*: the roundness of a corner. *Resting, hover, focus, pressed, selected, disabled*: a control untouched, under the pointer, holding the keyboard, held down, chosen, and off. *Ring*: a line drawn round a part, for focus or for depth. *Fill*: the colour of the ground of a control. *Veil*: a half-transparent sheet between a dialog and the page. *Density*: how much a view shows in a given room. *Media query, container query*: a rule that answers to the width of the window, or of the part that holds the content. *Lift*: the relative change of a count between two versions. *g*: a difference in units of standard deviation; 0.2 is small, 0.5 medium.
- **Read at the origin.** Published packages, with version and date; source and issues in public repositories; the guides in a browser; studies as full text, unless a row says otherwise.
- **Measured in Chromium 159**, from the published style sheets, with the scripts of `source/`:
  - `states.mjs`: a secondary button and a text field in each state, 12 systems in light and eight in dark;
  - `inside.mjs`: the distances inside menus, tables, fields and check boxes, 10 systems;
  - `overlays.mjs`: menu, dialog and veil, nine systems in light and seven in dark. Primer, Atlassian, Cloudscape, Fluent, Material and libadwaita were read in their tokens and styles.
- **Applications.** 15 views of 12 products, opened without an account; four are demos of a vendor (three of Cloudscape, one of UI5). At 1440 × 900, `app-spaces.js` reads every padding, margin and gap above 0 of the visible parts, and `app-controls.js` the box of every control. At 1920 × 1080, `app-content.js` reads the box of the main content. A value repeated in 50 rows counts 50 times, links inside a text are left out, and gaps and margins are not split between the inside of a control and the room around a group.
- **Searched in the style sheets.** `edges.py`: a dashed edge on a disabled control, and more than one line on a pressed one. The selected state and the container queries were read in the same sheets.
- **Not looked at by a script:** the ratio between groups, the number of lines of alignment and the ground of a page in Salt and Blueprint.
- **Two copies.** The scripts read Vanilla from `_x/vanilla.css`, compiled from its package with Sass 1.79.4, and Salesforce from `_x/slds.css`, a copy of the sheet in its package.
- **Limits.**
  - The systems and the applications were picked by hand: large, mostly in English, and the applications are those that open without an account.
  - One button and one field each. Fluent, Material, Ant and UI5 draw with a script, so their states were read, not measured.
  - A package says what a system offers, not what its products use.
  - A habit of many systems is a convention. It is no proof that it works better.
  - One browser, no touch screen and no real theme of forced colours.
  - How space and shape agree with motion was not researched: it is a matter of two signed decisions of Armorer, for the review of their origins.
  - No one took part for us: each study was made by others, for other questions.

## Evidence

### Corners: what decides the radius

Pixels at 100%.

| System | Button | Field | Card or group | Menu | Dialog | What it depends on |
| --- | --- | --- | --- | --- | --- | --- |
| Carbon 11 | 0 | 0 | 0 | 0 | 0 | nothing; 12 rounds behind a flag |
| GOV.UK | 0 | 0 | 0 | not found | not found | nothing; a tag has 1 |
| Vanilla | 0 | 0 | 0 | 0 | 0 | nothing; chips and radios stay round |
| Salt | 0 or by density | same | same | same | same | a switch, `sharp` or `rounded`, and the density |
| Blueprint | 4 | 4 | 4 | 4 | 4 | one value |
| Windows 11 | 4 | 4 | not found | 8 | 8 | role: 4 in the page, 8 above it, 0 where edges meet or a window is snapped |
| Atlassian | 6 | 6 | 8 | 8 | 12 | role |
| GitLab | 8 | 8 | 12 | 8 | 16 | role |
| Primer | 6 | 6 | not read | 6 | not read | role, three steps |
| Cloudscape | 20 | 8 | 16 | 8 | not read | role |
| libadwaita | 9 | not read | 12 | 9 in 15 | 15 | role, and nesting: an outer corner is the inner one plus its padding |
| Material 3 | 12 or full, 8 pressed | 4 | 12 | 4 or 16 | 28 | size, and state: a button changes corner when pressed or selected |
| SAP Horizon | 8 | 4 | 12 | not read | not read | role |

### Corners: who changed, and the reason given

| System | Change | Reason given, at its place |
| --- | --- | --- |
| SAP | button 3, 4, 8; field 0, 2, 4; group 0, 0, 12, over three themes | "to create a friendly, approachable and modern look that invites people to get started with their work" (SAP blog, 2021-11-17) |
| Windows 11 | square to 4 and 8 | "a soft, calm, and approachable effect that emphasizes unity of purpose and ease of use" (Geometry in Windows 11) |
| Carbon | 0 to round, version 12, not released | "Carbon's current look is dated next to what customers expect"; "Nothing measures whether teams stop restyling components, or whether the products look more current to customers" (issue 23940, 2026-11-03) |
| Grafana | 2 to 6, 2025-09-25; wider in 2026-06 | "make grafana pretty" (PR 126409); "they should all have the same shape", of themes (PR 111478) |
| Vanilla | round to 0, version 4.0, 2023-07-06 | none for use; part of a new brand (PR 4810) |
| Digdir | larger, then back on table, alert and error summary, 2026-09-28 | "did not work well with how they used components in their system, where radius became too big" (issue 5437) |
| VS Code | rounder and roomier, 2026 | the complaint is of space: "uses too much screen space, particularly on smaller displays and information-dense layouts" (issue 334285) |

### Corners: studies with people

| Study | Sample and task | Result | What it does not say |
| --- | --- | --- | --- |
| Kohavi and others, Econ Journal Watch 23(1), 2026-03 | three live tests, 7.1 million visitors, square or round: every button of a park's site, 2.9 million, and the buy button of two shops | lift 0.16% (p 0.20), 0.29% (p 0.60), 0.73% (p 0.09); together 0.21% (p 0.08). Slightly rounded, in the two shops: 0.54% (p 0.33) and 0.72% (p 0.09). Two more tests by an agency: 0.68% (p 0.60) and 0.07% (p 0.96) | clicks only: nothing on search, reading, dense tools or how a brand is seen |
| Biswas and others, J Consumer Research 51(3), 2024 | 919 visits, the same change | clicks 7.19% to 11.18%, p 0.037 | the three tests above, each on over two thousand times the people, do not find it |
| Chuquichambi and others, 2022 | 61 studies, 11,023 people, curved against angular | curved preferred, g 0.39; for spaces −0.04 and for symbols 0.30, neither significant; experts 0.13, not significant | liking, not use; no class for interfaces |
| Bertamini and others, 2016 | five experiments, 14 to 40 people each by their statistics | curved preferred; no sign that angles are avoided | abstract shapes, not controls |
| Maezawa and others, Hokkaido, 2020 | four experiments, about 30 each by their statistics | curved preferred only for objects seen for 90 ms; angles preferred with a scale of 100 and no time limit | the effect depends on how one asks |
| Google, text fields, 2016 to 2017 | 158 and 400 people, 140 variants | a box beats a line under the text; "Text fields should have rounded corners" | the page gives no number for the corner |
| Google, M3 Expressive, 2025 | 46 studies, over 18,000 people | key parts found "up to four times faster" | size, colour, place and shape changed together |

No controlled study was found of the radius against the time to find a control. The search was by words, in English.

### States: measured

A secondary button, light. "Same" is the same as at rest.

| System | Line at rest | Hover | Focus | Pressed | Disabled |
| --- | --- | --- | --- | --- | --- |
| Carbon | 1 | fill | line of 2 and an inner white line of 1 | darker fill | grey line and text |
| GOV.UK | none, a base of 2 | fill | yellow fill, black base | the fill of hover, moves 2 px down | opacity 0.5 |
| NHS | none, a base of 4 | fill | yellow fill, black base | darker fill, line of 2, base gone | opacity 0.5 |
| USWDS | 2 | darker line | ring of 4, 4 apart | darker line again | grey line and text |
| PatternFly | 1 | line of 2, darker | ring of the browser | as hover | grey fill, no line |
| Primer | 1 | fill | ring of 2, inside | darker fill | pale fill and line |
| Vanilla | 1 | fill | ring of 3, inside | darker fill | opacity 0.33 |
| Blueprint | 1 | fill | ring of 2, 2 apart | darker fill | paler line and text |
| Radix | 1 | faint fill | ring of 2 | fill | paler line and text |
| Salt, sharp | 1 | fill, line gone | dotted ring of 2 | dark fill | opacity 0.4 |
| GitLab | 1 | fill, darker line | a gap of 1, then a ring of 2 | darker fill and line | pale fill and line |
| Salesforce | 1 | fill | ring of 2 | as hover | grey line and text |

- In dark, the eight measured keep the same scheme. GitLab's button has no visible line there: a fill alone.
- The field: on hover its line changes colour in three of 12 (PatternFly, Salt, GitLab), its fill in Vanilla, and nothing in eight. No field changes thickness on hover.

### States: searched in every rule

- **Dashed and disabled.** In 14 style sheets, a disabled part has a dashed edge in two, Carbon and Salt, and it is the drop zone for files, dashed when enabled too. SAP's high-contrast parameters dash the edge of an invalid field and of a read-only selector: a value, not a disabled control.
- **Dashes elsewhere.** The drop zone of eight systems (Carbon, USWDS, PatternFly, GOV.UK, NHS, Salesforce, Salt, Ant); a kind of button in Ant and GitLab.
- **More than one line when pressed.** Found on parts other than the standard button, and it is the focus ring: Carbon's AI label, GitLab's items of a menu. Carbon's button and GitLab's draw focus as two lines with a gap.

### States: selected, read in the style sheets

Not measured in a page.

- **The current tab or place** is marked by a line in 11 of the 11 systems where it was found: 2 px in Carbon, 3 in Blueprint and Salesforce, 5 in GOV.UK's navigation; also USWDS, PatternFly, Vanilla, Radix, Salt, GitLab and Primer. Five add weight to the text (USWDS, Radix, GitLab, Salesforce, Primer). Blueprint's vertical tab has a ground and no line.
- **The chosen row or option** is marked by a ground in Carbon, PatternFly, Salt, GitLab and Primer. Salt and Primer add a line.

### Weak signs of a control

Nielsen Norman Group, 2017: 71 people, nine pairs of pages, eye tracking, one task of finding each. Weak signs took 22% more time and 25% more fixations. In three pairs of nine there was no difference: pages with little on them, a usual layout and targets of strong contrast. Fill, line, shadow and colour changed together, so no single one is proved, and errors were not counted.

### Density: the steps under 14 px

Steps above 0 and under 14 px, in the scale each system publishes.

| Steps | Systems |
| --- | --- |
| 5, 10 | GOV.UK |
| 4, 8 | PatternFly |
| 4, 8, 12 | Radix |
| 2, 4, 8, 12 | Carbon, GitLab, Vanilla, Cloudscape (comfortable), Grafana |
| 2, 4, 6, 8, 12 | Primer, Atlassian, Salt (medium) |
| 1, 2, 4, 8, 12 | USWDS |
| 2, 4, 6, 8, 10, 12 | Fluent, VS Code |
| 1, 2, 4, 6, 8, 12 | Polaris, Spectrum |

What they are for, where a guide says it: "2px or 4px is used for spacing within a component" (GitLab); 0 to 8 are for "small and compact pieces of UI" (Atlassian); PatternFly puts 4 between controls, 8 between a text and its part, 16 between actions, 24 between groups.

### Density: inside the controls, measured

Pixels, default size.

| Distance | Values |
| --- | --- |
| Label to its field | Salesforce 2, Blueprint 4, GOV.UK 5, Salt 6, Carbon 8, USWDS 8, Vanilla 9, PatternFly 10 |
| Check box to its words | PatternFly 8, Blueprint 8, Salt 8, USWDS 12, GOV.UK 15, Vanilla 16 |
| Side padding of a menu row | Blueprint 8, Salt 8, Radix 12, Salesforce 12, Carbon 16, PatternFly 16, Vanilla 16 |
| Height of a menu row | Blueprint 30, Carbon 32, Radix 32, Vanilla 32, Salesforce 34, Salt 36, PatternFly 37 |
| Table row, usual to dense | Carbon 48 to 24, PatternFly 53 to 37, GitLab 49 to 33, Radix 44 to 36, USWDS 42 to 34, Blueprint 40 to 30, Salt 37 to 25; one height in GOV.UK, 45 |

### Density and width: 15 views of 12 products

At 1440 × 900, but for the last column. *Bare*: a control with no edge, no fill and no shadow at rest. "Under 44" and "under 24" count a control when either side of its box is shorter; a target larger than its box would not show. "-": none on the page.

| View | Under 14 px: all | gaps | margins | padding in controls | other padding | Median height of a control | Under 44 | Under 24 | Bare | Main content at 1920 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| GitHub, issues | 91% | 98% | 91% | 100% | 70% | 32 | 98% | 24% | 94% | capped at 1280 |
| GitHub, pull requests | 90% | 98% | 91% | 100% | 72% | 30 | 98% | 30% | 90% | capped at 1280 |
| GitLab, issues | 97% | 99% | 100% | 100% | 83% | 20 | 94% | 68% | 92% | to the edge, 1631 |
| VS Code for the web, welcome | 97% | 100% | 96% | 98% | 96% | 26 | 94% | 30% | 72% | capped at 1200 |
| Grafana, dashboards list | 93% | 92% | 83% | 98% | 94% | 22 | 98% | 57% | 86% | to the edge, 1600 |
| Cloudscape demo, table | 84% | 90% | 95% | 94% | 80% | 24 | 99% | 54% | 94% | to the edge, 1591 |
| Cloudscape demo, dashboard | 82% | 79% | 92% | 97% | 70% | 28 | 97% | 38% | 91% | to the edge, 1611 |
| Cloudscape demo, form | 83% | 50% | 91% | 91% | 79% | 30 | 86% | 48% | 76% | capped at 1620 |
| UI5 demo, worklist | 85% | - | 96% | 72% | 87% | 32 | 85% | 0% | 97% | capped at 1280 |
| Compiler Explorer | 94% | - | 78% | 98% | 93% | 38 | 92% | 3% | 28% | to the edge, 1920 |
| OpenStreetMap | 94% | 100% | 80% | 100% | 85% | 35 | 97% | 3% | 39% | to the edge, 1920 |
| Excalidraw | 91% | 67% | 91% | 98% | 100% | 36 | 93% | 4% | 86% | to the edge, 1920 |
| draw.io | 98% | 100% | 100% | 92% | 100% | 36 | 96% | 11% | 93% | to the edge, 1920 |
| Desmos | 77% | 60% | 85% | 67% | 86% | 40 | 96% | 0% | 79% | to the edge, 1420 |
| DevDocs | 70% | - | 77% | 75% | 45% | 30 | 100% | 0% | 6% | to the edge, 1587 |
| **Median** | 91% | 95% | 91% | 98% | 85% | 30 | 96% | 24% | 86% | |

### Density as a mode

- **SAP**: cozy, 44 px, and compact, 32 px. "In compact mode, the font size stays the same, but both the components and the spaces between them are smaller". Phones and tablets are always cozy.
- **Salt**: four, with controls of 20, 28, 36 and 44 px. "High density doesn't meet WCAG 2.2 level AA requirements, including target size", and it "is not recommended as the default density".
- **Cloudscape**: comfortable and compact, "for data intensive views"; the person chooses. Compact does not reach everything: help panel, alerts and the messages of a form keep part of their room.
- **Material**: steps of 4 dp, chosen by the product, not for menus and dialogs.
- **VS Code**: after a roomier design in 2026, issue 334285 asked for the space back, and a compact mode followed.

### Elevation, density and layout, source by criterion

"Not shipped": the package has no such part. "Not found": searched in every page read. "Not read": not searched. Veils in light, then in dark where it differs.

| Source | Density | What parts a menu from the page | What parts a dialog | Layout | Container queries |
| --- | --- | --- | --- | --- | --- |
| Carbon | sizes from 24 to 80 px | other ground, shadow | 1 px line, other ground, veil 60% | 4, 8 or 16 columns; 320, 672, 1056, 1312, 1584 px | 15 |
| GOV.UK | not found | not shipped | not shipped | two thirds, or two thirds and one third; page 1020 px, text up to 75 characters | 0 |
| USWDS | a compact table | dark ground, or a 1 px line; no shadow | veil 70%, nothing else | 480, 640, 1024 px | 0 |
| PatternFly | compact, default, spacious | shadow | shadow, veil 40%, 80% | 576, 768, 992, 1200, 1450 px | 30 |
| Primer | controls from 24 to 48 px | 1 px ring, shadow | the same, veil 40% | 1 column, up to 2 from 768 px, up to 3 from 1400 | 12 |
| Vanilla | a dense variant | shadow | shadow, veil 85% | navigation, main, aside, status; 620 and 1036 px | 11 |
| Blueprint | not read | 1 px ring, shadow | 1 px ring, shadow, veil 70% | not found | 0 |
| Radix | not read | 1 px ring, shadow | 1 px ring, shadow, veil 40%, 60% | 520, 768, 1024, 1280, 1640 px | 0 |
| Salt | four | 1 px line, shadow | 1 px line, shadow, white veil 65%, black in dark | not found in its sheet | 0 |
| GitLab | two table rows | shadow | shadow, veil 64% | one to three panels | 79 |
| Salesforce | not read | 1 px line, shadow | shadow, veil 50% | 480, 768, 1024 px | 0 |
| Atlassian | not found | shadow; in dark a ring and a lighter ground | the same, veil 46%, 60% | 12 columns | not read |
| Cloudscape | two | 2 px line, shadow | shadow, veil 70% | two app layouts, 12 columns | 2, and 30 scripts that measure the container |
| Fluent, Windows | not found | shadow, and a transparent 1 px line | the same, veil 40%, 50% | 640 and 1008 px; list and details | 0 |
| Material 3 | steps of 4 dp | tone, shadow | tone, scrim 32% | 600, 840, 1200, 1600 dp; feed, list-detail, supporting pane | not read |
| libadwaita | not found | faint 1 px ring, shadow | the same, veil 14%, 50% | two split views; the app sets the width | not read |
| SAP | two | not read | not read | labels over the field in S, 2:10 of 12 columns in M, 4:8 in L and XL | 16 |
| Apple | targets of 44 pt, at least 28, on a phone | "materials" | not read | size classes | not read |

- **In dark**, against the page ground of its own tokens, the ground of a menu or dialog is lighter in PatternFly (1.56:1), libadwaita (1.32), Carbon (1.20), GitLab (1.20), Atlassian (1.18), Radix (1.07) and Cloudscape (1.07); the same in Vanilla; darker in Primer (1.09). Salt and Blueprint set no page ground in their sheets, so they have no number.
- **In dark, shadow and no line** part a menu in Carbon, PatternFly, GitLab and Vanilla.
- **Warnings against shadows, from systems that use them.** "Raised elevations can create visual noise, so don't use to group content when a border or white space would suffice" and "Shadows can be harder to see in dark mode" (Atlassian). "Overusing shadows, however, can diminish their impact and create visual noise" (Windows). "In forced-colors modes shadows are dropped, so an element whose only boundary is a shadow loses its shape entirely" (GitLab).
- **Media and container.** GitLab uses media queries for the frame of the application, and "container queries to support major layout changes to panel content based on panel width". NHS has 4 container queries and Ant 3, so nine of the 15 sheets counted use them. They work for 96% of the use that Can I use counts.

### WCAG, read at the origin

WCAG 2.2, Recommendation of 12 December 2024, and its Understanding pages.

| Rule | Level | What it asks | What it leaves free |
| --- | --- | --- | --- |
| 2.5.8 Target size (minimum) | AA | 24 by 24 px, or enough room round a smaller one | the drawn size |
| 2.5.5 Target size (enhanced) | AAA | 44 by 44 px | |
| 1.4.11 Non-text contrast | AA | 3:1 for what is needed to know a control and its state | "does not require that controls have a visual boundary"; disabled controls are exempt; hover needs no 3:1 |
| 1.4.1 Use of colour | A | colour is not the only sign | |
| 2.4.7, 2.4.11 Focus | AA | focus is seen, and not wholly hidden | its form |
| 2.4.13 Focus appearance | AAA | an area as large as a line of 2 px round the part, and a change of 3:1 | |
| 1.4.10 Reflow | AA | content works at 320 px wide | |

- Technique C40 of W3C is a focus indicator of two colours, two lines side by side.
- USWDS, after a review of the literature in 2023: "We recommend against using disabled states."
- In forced colours `box-shadow` computes to `none` (CSS Color Adjustment, 16 December 2025).
- WCAG 3.0 is a Working Draft, 10 September 2026: "Disabled controls explained" is there as a supplement, and no number for a target was found.

### Studies with people: density, groups, forms, depth

| Study | Sample and task | Result | What it does not say |
| --- | --- | --- | --- |
| Adobe, ACM Web Conference 2023, abstract | 590 people, over 14,000 trials, tables on a phone | "smaller cell padding and frozen headers lead to faster task completion"; row lines and stripes do not speed, and are preferred | phones only; the paper was not read whole |
| Halverson and Hornof, 2004, poster | 24 people, find a word in groups of five words at 18 pt or of ten at 9 pt, equally tall | words in sparse groups found faster and searched first | size and number of the words changed with the density, so density alone is not proved; the room was inside the groups, not between them |
| Bae and Watson, 2014, first study | 125 people describe the groups they see, one sign for each of two levels | error 5.2 with boxes at both levels; 16.4 with distance, 17.2 with colour and 17.3 with links: boxes are the exception. Alignment is "a weak structural communicator" | labels and pictures, not applications; what was understood, not a task |
| Bae and Watson, 2014, second study | 372 people, 2,232 trials, signs combined | with distance the error is 6.15, without it 9.63, and the time 206 s against 240; with alignment 8.76, without it 6.84; low density 6.95, high 8.72 | the same |
| Brumby and Zhuang, 2015 | 36 people, find an item in a menu, with boxes round the groups or without | in a random menu boxes slowed people, 4.51 s against 3.95. In a menu in order, among those with boxes, groups of six were found faster than groups of three, 3.04 s against 3.62; without boxes the size made no difference | no test of boxes against none in the ordered menu; boxes only, not distance |
| Penzo, 2006 | eye tracking, sample not stated, a form of four fields, all required | labels over the field are fastest; to the left, right-aligned ones nearly halve the time of left-aligned | the test "didn't resemble real-world conditions". Under the article, Wroblewski, whose guidelines it tested, says that in long or optional forms "right-aligned input labels can reduce the effectiveness of scanning", as when one edits a field or two |
| Dyson, 2004, review | studies of reading on a screen | longer lines, about 100 characters, are often read faster; comprehension was better at 55, and people prefer a moderate length | reading, not interfaces |
| Burmistrov and others, 2015 | 20 students, 19 of them women; traditional against flat pages | what can be clicked was missed more, 35.8% against 26.0%, with more false alarms, 28.0% against 16.6% | different real sites, so density and layout changed too |
| Swearngin and Li, 2019 | 20,174 elements of about 3,500 phone applications, judged by a crowd | 39% of the parts that do nothing were taken for ones that do | judged on pictures, not in use |
| Loop, 1995, thesis | 2, then 8, then 2 trained people, of one laboratory | shading makes the active window quick to find | the bevels of 1995; people already expert |
| Paine, a page on her site about a paper of 2013 | the page gives no sample; people classify shapes while a new one slides over the old | overlap alone gives no sense of a break in time, and a shadow gives a clear one | grouping over time, not two still surfaces; the paper was not read: a lead |

No controlled study was found of dashes or opacity for "disabled", of a shadow against an edge on menus or dialogs, nor of a veil against none. The search was by words, in English.

## Findings

1. **Round corners do not change clicks by a measurable amount.**
   - Observed: three tests, 7.1 million people, 0.16% to 0.73%, none significant; two more, and two with slight rounding, the same. All seven lean to round, by under 1%. The study that found 55% had 919 visits.
   - Read: "round converts" is no reason to leave square corners. The tests say nothing of dense tools.
2. **People like curves more, in general and by a little.**
   - Observed: 61 studies, g 0.39; not significant for spaces, for symbols, nor among experts. One replication turns with the question asked.
   - Read: square corners may cost some liking with a wide public. No study here measured it on an interface.
3. **Nobody read here gives a measured reason for the change, in either direction.**
   - Observed: of seven that changed, SAP, Windows, Carbon and Grafana speak of look, Digdir of fit between parts, Vanilla gives none, and VS Code's complaint is of space.
   - Read: the corner is a choice of identity in both camps. Calling square corners a need of function has no support here, and neither has calling them a fault.
4. **A radius most often follows the role of the part.**
   - Observed: role decides in seven of the 13 systems of the table; one value or none in four; density in Salt; size and state in Material.
   - Read: "one corner for all" is a minority rule. It ships in systems made for dense products, Carbon and Vanilla.
5. **Hover is a fill, and seldom a thicker line.**
   - Observed: 10 of 12 change the fill. Of the ten with a line at rest, eight keep it, PatternFly goes from 1 to 2 px, and Salt drops it. NHS draws a line of 2 px only when pressed.
   - Read: a thicker line on hover is rare, and one large system ships it. What it costs a page of many controls was not measured by anyone here.
6. **A line of two strokes with a gap says focus elsewhere.**
   - Observed: Carbon and GitLab draw focus so, and W3C's technique C40 is made of two lines; on the standard button, 0 of 12 do it for pressed.
   - Read: today's pressed state may be taken for focus by who comes from those tools. It is a risk by likeness, to try with people.
7. **Dashes do not say "off" anywhere we looked.**
   - Observed: 0 of 12 measured, and in 14 sheets only a drop zone that is dashed anyway. Eight systems use dashes for "drop a file here", and Ant and GitLab for a kind of button too.
   - Read: dashes have several meanings elsewhere, and "disabled" is not one of them. Whether people misread them is not known.
8. **Pressed is often weak.**
   - Observed: in PatternFly and Salesforce it equals hover, and GOV.UK adds only a shift of 2 px.
   - Read: a clear pressed state, as today's rule wants, goes further than a quarter of the systems. The aim holds; the sign is what is in doubt.
9. **Every scale read has steps under 14 px.**
   - Observed: 16 of 16, from two to six steps; 15 of 16 have both 4 and 8. The label stands 2 to 10 px from its field in eight systems.
   - Read: today's smallest step, 14 px, cannot draw most of the distances inside a control, though 15 and 16 px appear too, by a check box or at the side of a menu row. A step that is missing is written by hand.
10. **In applications most spaces are small, and most controls are bare.**
    - Observed: 70% to 98% of the paddings, margins and gaps are under 14 px, median 91%; by kind the medians go from 85% to 98%. The median share of bare controls is 86%; three views are far below, DevDocs 6%, Compiler Explorer 28%, OpenStreetMap 39%.
    - Read: small steps are needed between things too, not only inside controls. How much of the room between groups is small was not measured. And what is usual is not proved to work better: weak signs of a control cost time and errors in the studies of Nielsen Norman Group and of Burmistrov.
11. **Tight helped in one study, and two others lean the other way.**
    - Observed: less padding made tables on a phone faster, 590 people. Structure was understood better at low density, 372 people. Words in sparse groups were found first, 24 people, with larger letters and fewer words.
    - Read: density is not settled by these studies. The last one had its room inside the groups: if it says anything, it is against "near over airy".
12. **More than one density is common in tools for data.**
    - Observed: SAP, Salt, Cloudscape, PatternFly and Material publish modes; seven of the ten tables measured have a dense row. Salt says its densest mode misses WCAG AA.
    - Read: the wish for a second density is real, and it has a floor: 24 px or enough room, by WCAG.
13. **44 px is a touch size.**
    - Observed: SAP and Salt give 44 to touch, Apple has it as default on a phone, and WCAG asks it at AAA; AA asks 24, or enough room. Rows of a menu are 30 to 37 px high in seven systems.
    - Read: today's rule asks for a target of 44, drawn or not, so small drawings do not break it. Its cost is the room between neighbours: rows of 30 px cannot each hold a target of 44.
14. **Distance and boxes both show structure, and alignment does not.**
    - Observed: with distance the error falls from 9.63 to 6.15, with alignment it rises from 6.84 to 8.76, 372 people. For two levels with one sign each, boxes give 5.2 and distance 16.4, 125 people. Several signs together do best.
    - Read: "the gap first" has a proof. "The frame last" does not, where a structure has two levels. A line of alignment cannot carry a structure alone.
15. **Menus have a shadow, and dialogs have a veil.**
    - Observed: 14 of 15 menus read and 15 of 15 dialogs. USWDS has no shadow on either, and Carbon none on the dialog. Eight of the 15 draw a line round the menu, Cloudscape at 2 px as today's rule does. No page read describes rows that go blank under a menu.
    - Read: to do without a shadow is possible and shipped. To do without a veil has no example here. Both are conventions, with no controlled study behind them.
16. **In dark the ground alone says little.**
    - Observed: 1.56:1 is the strongest contrast of ground against page, in nine systems. Atlassian adds a ring in dark only, and says shadows are harder to see there. Four systems still use a shadow and no line.
    - Read: a drawn edge may do in dark what a shadow does badly. It is a hypothesis: nobody here measured either.
17. **Layouts are several, on shared parts.**
    - Observed: Material names three, GitLab has one to three panels, Primer one to three columns, libadwaita two split views, Cloudscape two app layouts, and Vanilla one layout with optional side parts. The main content is capped in five views of 15: GitHub's two lists and the UI5 table at 1280 px, the Cloudscape form at 1620, the welcome page of VS Code at 1200.
    - Read: a centred, capped page serves lists and forms in dense tools too, not only reading. Tables, maps, canvases and editors take the whole pane.
18. **Labels to the left and right-aligned have one weak proof, in a short form.**
    - Observed: one eye-tracking study, sample not stated, four required fields: over the field is fastest, and right-aligned beats left-aligned. The author of the guidelines it tested says left-aligned ones are better to scan. SAP puts labels over the field in small sizes and asks each app to change the proportions.
    - Read: settings, where people look for one name among many, are the case the study does not cover. A fixed width for names has no proof at all.
19. **Selected is a line on a tab and a ground on a row.**
    - Observed: a line marks the current tab or place in 11 systems of 11. A ground marks the chosen row or option in the five where it was found, and two of them add a line.
    - Read: hover and selected are kept apart by a second sign on tabs, and often by the ground alone on rows. It was read in the sheets, not measured.

## For and against each rule of today

The last column says what this evidence alone allows, in the words of the request. One test holds for every row: a habit of other systems never settles a rule; a study, or a rule of WCAG, can. Where habit is all there is, the row says "Needs validation", and an opinion of ours is called a judgment. It is not the recommendation of the review, which also needs the origins of each rule and the prototypes.

| Rule of today | For | Against | On this evidence alone |
| --- | --- | --- | --- |
| Corners are square; round is only the ring of a choice of one and the node | no significant cost in clicks; Carbon, Vanilla and GOV.UK ship it | every test leans to round, by under 1%; curves are liked a little more; nine of 13 systems round | Keep or Refine: identity decides, not use |
| No token for a radius | one value needs none | seven of 13 vary by role | follows the rule above |
| 1 px at rest, 2 px under the pointer | it does not lean on colour; PatternFly ships it | eight of ten keep the line, one drops it; 10 of 12 change the fill | Needs validation |
| Pressed: two lines with a gap | pressed is clear, and in many systems it is not | the same drawing says focus in Carbon, GitLab and W3C's technique C40 | Needs validation, among the first: two meanings for one sign |
| Disabled: dashed edge | it does not lean on colour | dashes mean other things elsewhere; WCAG asks nothing of it | Needs validation |
| A state is never told by a ground alone | WCAG 1.4.1; forced colours replace grounds | 10 of 12 tell hover by the fill, and WCAG asks no contrast for it | Keep for focus and selected; Refine for hover is allowed |
| A frame is for what can be pressed or typed in | weak signs took 22% more time (71 people); missed 35.8% against 26.0% (20 people); 39% of dead parts taken for live ones | a median of 86% of controls is bare; the studies changed several things at once | Keep for a button or a field alone; Needs validation for rows, menus and tool bars |
| Steps 14, 28, 56, 112 | few steps are easy to tell apart (our reading, no study) | 16 of 16 scales go lower; so do most gaps, margins and paddings in 15 views | Needs validation. Our judgment: Refine, by adding steps for the inside of controls |
| One density until a product asks | structure is understood better at low density; Salt's densest misses AA | tighter tables were faster on a phone; five systems publish modes | Needs validation |
| Targets of 44 by 44, drawn or not | WCAG AAA; Apple and SAP for touch | AA asks 24; menu rows of 30 to 37 px cannot hold it | Refine by the kind of input is allowed by AA |
| The gap over the line, the line over the frame | distance makes structure clearer and faster to read, 372 people | for two levels boxes do better, and several signs best | Refine: a second sign where there are two levels |
| Near over airy: no room inside what is tied | tighter tables were faster on a phone | words in roomier groups were found first, with larger letters | Needs validation |
| A group at least twice its widest inner gap from the next | GitLab: 8 for related parts, 16 for unrelated | PatternFly goes from 16 to 24, 1.5 times; no study of the ratio was found | Needs validation |
| The seam, names right-aligned on it | right-aligned beats left-aligned in a form of four fields | labels over the field are fastest; right-aligned ones are harder to scan; alignment made structure less clear | Needs validation, in settings and long forms |
| At most four lines of alignment, in Brand and Evidence | alignment carries little structure, so few are lost | nothing found on the number | Needs validation |
| Changes at 23, 56 and 75 rem of the window (368, 896, 1200 px) | 1200 px is a step of Material, PatternFly and GitLab | 368 and 896 are steps of none read; nine of 15 sheets also use container queries | Needs validation. Our judgment: Refine, so that a panel answers to its own width |
| The page is centred over 90 rem | lines of a moderate length are preferred; five of 15 views cap their content | ten of 15 run to the edge of the pane | Needs validation. Our judgment: Keep for reading, lists and forms, not for tables and canvases |
| No shadow | forced colours drop it; Atlassian says it is harder to see in dark; USWDS ships without | 14 of 15 menus have one; a lead from Paine on overlap alone | Needs validation |
| What covers has an edge of 2 px | it stays in forced colours; eight of 15 menus have a line, Cloudscape of 2 px | the other seven lines are of 1 px, and all but USWDS add a shadow | Needs validation |
| No veil, the page in the ink of disabled | none found | 15 of 15 dialogs have a veil | Needs validation |
| Rows under a menu go blank | none found | no example found | Needs validation |

## What is known, by theme

| Theme | Proven, within its study | Convention | Taste | Nobody knows |
| --- | --- | --- | --- | --- |
| Grid | distance and boxes make a structure clear, alignment alone does not; a very long line of text is less liked | two or three panes; layouts that answer to the panel | the seam as a signature; the proportions | whether a seam helps to find a name in a form or in settings |
| Corners | no measurable change in clicks | a radius that follows the role | square or round | whether corners change the time to find a control, or how Armorer is seen |
| Borders and states | weak signs cost time, several signs changed together | a fill on hover; paler or half-transparent when off; a line on the current tab | the thickness of the edge | whether two lines read as pressed or as focus, and dashes as off |
| Density | less padding was faster in tables on a phone; structure is clearer at low density | steps of 4 and 8; a dense mode for data | how airy a page feels | the best density for Armorer's own tasks |
| Elevation | shading helps trained people find the active window | a shadow on menus, a veil under dialogs | how strong either is | whether an edge alone parts a menu as well as a shadow |

## What the research of 2026-12-23 had not looked for

- States beyond the thickness of an edge: no pressed, disabled or selected, and no meaning of dashes elsewhere.
- Studies with people on corners, edges, density, weak signs or depth.
- Dense applications: most of the pages it opened explain a product.
- The distances inside controls, and density as a mode.
- Breakpoints, panes and container queries.
- Systems with square corners and their reasons, and those that left them.
- A menu or a dialog opened and measured, in dark too.
- These sources: SAP, GNOME, PatternFly, GitLab, Blueprint, Salesforce, Vanilla, Salt, VS Code, Grafana.

## Opportunities

- How might we give the inside of a control its own small steps, and leave the four large ones to the rhythm of the page? (9, 10)
- How might we make pressed and disabled clear with signs that mean nothing else? (6, 7, 8)
- How might we keep the seam where things are read, and offer other layouts on the same foundations to tools? (14, 17, 18)
- How might we tell what covers from what is covered without a shadow, in light and in dark? (15, 16)
- How might we let corners be a choice of identity, said as such? (1, 2, 3)

## Open questions

Each needs people, and the user runs the sessions.

| Question | Study that would answer |
| --- | --- |
| Are two lines read as pressed or as focus, and dashes as disabled? | show each state alone and ask what it means; about 20 people who use dense tools (our number) |
| Does an edge alone part a menu as well as an edge with a shadow? | time and errors to tell which rows belong to the menu, in light and dark, over a table |
| Does a dialog without a veil make people try the page behind? | a task that opens a dialog; count clicks outside it |
| What density suits Armorer's tables and settings? | the same task at two densities, with a mouse and by touch; time, errors and preference |
| Does the seam help to find a name? | the same settings with names on the seam and over the value; time to find |
| Do square corners change how Armorer is seen? | the same screen in two shapes, each person sees one; words chosen to describe it |

## To decide

None is asked here. The user wants to see the research, the alternatives, the prototypes and the conclusions before any foundation changes, so each choice waits for the synthesis of the three works. One point is already open in `.ai-docs/topics/design/space.md`, "Open points": which of two signed drawings the edge of a dialog follows. The evidence on it is in findings 15 and 16.

The delegation of the manager session does not cover the lines of a skill, so the two below wait for the user, and no skill is changed.

Two lines are proposed for the bar of `/ricerca-analizza`, in "Role and bar" of `.claude/skills/ricerca-analizza/SKILL.md`:

| Line | Fault it would have caught | Recommendation | Answer |
| --- | --- | --- | --- |
| "The rule under test is quoted from its doc before evidence is set for or against it, and each rule of that doc that the evidence touches has its row." | findings 5 and 7 of the critique | add it, in a work of its own | waits for the user's yes |
| "A verdict follows one stated test, the same for every row: one kind of evidence never settles a rule and leaves another open." | finding 4 of the critique | add it, in a work of its own | waits for the user's yes; its method is already followed here |

## Independent critique

- Level: normal, because a landscape informs the review of the foundations (`.ai-docs/critique.md`).
- Critic: `.claude/agents/critic.md`
- Count: 19 findings: 18 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 226,344 tokens, 4 minutes.
- Its reply numbers 18: number 6 is split in two.
- The brief, the reply and the rebuttal, word for word: `.ai-docs/reports/research/2026-12-25-landscape-space-and-shape/critique.md`.
- Written after the critique and not seen by the critic: the new application measures, finding 19, the rows added to "For and against", and the ground of PatternFly in dark.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | accepted: the main content is measured, and the three places are rewritten | `source/app-content.js`: five of 15 views capped, GitHub's two at 1280 px | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "checked on each option, seen" |
| 2 | accepted | poster, "Experiment": five words of 18 pt, ten of 9 pt | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, a study enters with what speaks against the finding |
| 3 | accepted: the second study is in, and finding 14 is rewritten | paper, tables 1, 3 and 5: 6.15 and 9.63, 8.76 and 6.84, 6.95 and 8.72 | `held:` the same line |
| 4 | accepted: one test for every row, written over the table | Method, "It is no proof that it works better" | `bar:` the second line of To decide; the case is this row |
| 5 | accepted: six rows and finding 19 added | `.ai-docs/topics/design/space.md`, "Principles", "The tokens" | `bar:` the first line of To decide; the case is this row |
| 6a | accepted: the words, the 12 products, the demos, the kinds apart | `source/app-spaces.js`, `source/apps.json` | `work:` how this script counts |
| 6b | rejected: leaving out margins did not push the share to small values | rerun with margins: 70%, 91%, 98%; margins alone, median 91% | |
| 7 | accepted: the rule is quoted, and the drawn heights leave its row | `.ai-docs/topics/design/space.md`, "Targets": "drawn or not" | `bar:` the first line of To decide |
| 8 | accepted | the page of Penzo, comment of 15 July 2006 | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, a study enters with what speaks against the finding |
| 9 | accepted | paper, Results: 3.04 and 3.62 are both with boxes | `held:` the same line |
| 10 | accepted | `source/states-light.json`: GOV.UK and NHS have no visible line at rest, Salt none on hover | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, each count checked on each option |
| 11 | accepted | paper, table 1, table 3 and Appendix B | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, a study enters with its sample and its task |
| 12 | accepted: four speak of look | the text of PR 126409: "make grafana pretty" | `work:` one quote read in the wrong pull request |
| 13 | accepted: PatternFly added, the reading is now a hypothesis | its tokens: `#383838` on `#151515`, 1.56:1 | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Observation apart from reading" |
| 14 | accepted | SAP and Apple were not read for menus | |
| 15 | accepted | 15 and 16 px in the table of the insides | |
| 16 | accepted | the page of Paine, its opening note | |
| 17 | accepted | "Dashes elsewhere" | |
| 18 | accepted: captured again with its data | `source/apps.json`, 1280 px | |

## Sources

Read on 2026-12-25.

- **Packages on npm**: @carbon/styles 1.122.0, govuk-frontend 6.6.0, nhsuk-frontend 10.7.2, @uswds/uswds 3.14.0, @patternfly/patternfly 6.7.0, @primer/react 38.50.0, @primer/css 22.3.5, @primer/primitives 11.10.1, vanilla-framework 4.63.0, @blueprintjs/core 6.25.1, @radix-ui/themes 3.3.0, @salt-ds/core 1.77.0, @salt-ds/theme 1.50.0, @gitlab/ui 147.1.1, @salesforce-ux/design-system 2.264.3, antd 6.7.5, @ui5/webcomponents 2.29.0, @atlaskit/tokens 20.17.0, @cloudscape-design/components 3.0.1442, @sap-theming/theming-base-content 11.36.5, @grafana/data 13.4.1, @fluentui/tokens 1.0.0-alpha.25, @fluentui/react-menu 9.25.10, @fluentui/react-dialog 9.18.7, @shopify/polaris-tokens 9.4.2, @adobe/spectrum-tokens 15.9.1, @cloudscape-design/design-tokens 3.0.121, @carbon/layout 11.65.0.
- **Source**: libadwaita 1.10.0; the Material 3 tokens of `androidx` at `3dba9d2e`; VS Code 1.151.1.
- **Issues and pull requests on GitHub**: carbon-design-system/carbon 23940; grafana/grafana 64502, 111478, 126409; canonical/vanilla-framework 4810; digdir/designsystemet 5437; microsoft/vscode 334285.
- **Pages on corners**: `https://learn.microsoft.com/en-us/windows/apps/design/style/rounded-corner`, `https://atlassian.design/foundations/radius`, `https://m3.material.io/styles/shape/corner-radius-scale`, `https://blogs.sap.com/2021/11/17/sap-fiori-new-horizon-visual-theme-available-as-preview-we-want-your-feedback/`, `https://www.nngroup.com/articles/flat-ui-less-attention-cause-uncertainty/`, `https://medium.com/google-design/the-evolution-of-material-designs-text-fields-603688b3fe03`, `https://design.google/library/expressive-material-design-google-research`.
- **Pages on space, layout and elevation**: `https://carbondesignsystem.com/elements/2x-grid/overview/`, `https://carbondesignsystem.com/elements/spacing/overview/`, `https://www.patternfly.org/foundations-and-styles/spacers/`, `https://atlassian.design/foundations/spacing`, `https://atlassian.design/foundations/elevation`, `https://atlassian.design/foundations/grid-beta`, `https://design.gitlab.com/product-foundations/spacing/`, `https://design.gitlab.com/product-foundations/elevation/`, `https://design.gitlab.com/product-foundations/layout/`, `https://primer.style/foundations/layout`, `https://design-system.service.gov.uk/styles/layout/`, `https://vanillaframework.io/docs/layouts/application`, `https://cloudscape.design/foundation/visual-foundation/content-density/`, `https://cloudscape.design/foundation/visual-foundation/layout/`, `https://www.saltdesignsystem.com/salt/foundations/density`, `https://www.sap.com/design-system/fiori-design-web/foundations/visual/cozy-and-compact/`, `https://www.sap.com/design-system/fiori-design-web/v1-148/ui-elements/form/`, `https://m3.material.io/foundations/layout/understanding-layout/density`, `https://m3.material.io/foundations/layout/canonical-layouts/overview`, `https://m3.material.io/styles/elevation/applying-elevation`, `https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/layering`, `https://learn.microsoft.com/en-us/windows/apps/design/layout/screen-sizes-and-breakpoints-for-responsive-design`, `https://developer.gnome.org/hig/guidelines/adaptive.html`, `https://gnome.pages.gitlab.gnome.org/libadwaita/doc/1.10/adaptive-layouts.html`, `https://developer.apple.com/design/human-interface-guidelines/accessibility`, `https://developer.apple.com/design/human-interface-guidelines/materials`, `https://github.com/uswds/uswds/wiki/Disabled-States-Research-Findings-2023`, `https://caniuse.com/css-container-queries`.
- **Rules**: WCAG 2.2 and its Understanding pages; WCAG 3.0, Working Draft of 10 September 2026; CSS Color Adjustment Module Level 1, 16 December 2025.
- **Applications**: the address of each is in `source/apps.json`; the captures are outside the repo, as `form-app-*`.
- **Studies on corners**: Kohavi and others, arXiv 2512.24521; Chuquichambi and others, PMC10091794; Bertamini and others, PMC4975689; Maezawa and others, i-Perception 2020, PMC7137123. Biswas and others is read through Kohavi's account of it.
- **Other studies**: Bae and Watson, IEEE TVCG 20(12), 2014; Brumby and Zhuang, CHI 2015, UCL Discovery 1499240; Halverson and Hornof, 2004; Burmistrov and others, INTERACT 2015; Swearngin and Li, CHI 2019; Dyson, 2004; Loop, University of Waterloo, 1995; Penzo, UXmatters, 2006; Paine, `https://llewyn.com/grouping-perceptual-information-over-time/`. Adobe, "Web Table Formatting Affects Readability on Mobile Devices", is read in its abstract.

**Not verified.** Known only from a search result, since the origin did not open to us, and so left out of every finding: Staggers on dense screens for nurses, 1991 and 1993; Enders on striped tables; Tullis on dense screens, 1983; Das, McEwan and Douglas on labels, 2008. SAP's page of layouts answered 404.
