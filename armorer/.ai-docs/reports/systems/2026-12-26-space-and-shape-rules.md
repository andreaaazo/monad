<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the space and shape rules, 2026-12-26

- Skill: /sistema-progetta
- Commit: `a1d9f806`, in the worktree `.claude/worktrees/space-and-shape-rules`.
- Answers: `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-alternatives.md`, findings 1 to 21; `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-foundations-3.md`, findings 1 to 17; `.ai-docs/reports/accessibility/2026-12-25-space-and-shape-controls.md`, findings 1 to 12. "Goals" says where each is met.
- Open first: `2026-12-26-space-and-shape-rules/index.html`, in the folder beside this file. It opens in a browser with no server, and shows today and the proposal, in light and dark.

## Summary

- **One line of ink, and its thickness says what happens:** 1 px at rest, 2 where one is now, 3 pressed, 4 chosen. Corners are square, there is no shadow, and what covers erases nothing outside its own rectangle.
- **Room follows the task:** three compositions (to prove, to read and set, to work), chosen by the room a part gets; two densities; each table says if it is to compare or to act. 44 px stays for all that is pressed.
- 16 decisions, six ADRs (0142 to 0147), seven new tokens, two removed. No token and no code changed here. **Nobody was asked yet:** what people see and find is a judgement until the tests. Level: full; no critic has read it.

## Goals

| Goal | How it is told | Result |
| --- | --- | --- |
| Each state is told from each other, in every theme | `states.py`: 18 controls in six states, light, dark and forced colours, at 100, 150 and 200% | 0 faults, with the allowances of "Tests" |
| One layer alone says that it answers | `layers.py`, two pages, light, dark and forced colours | 0 faults |
| No word goes blank, no menu cuts a word | `audit.mjs`, 77 views: four pages, 320 to 1920 px, text at 100 and 200%, with and without a layer | 0 faults |
| More rows where one finds and compares | rows whole at 1440 × 900 | 14, for 10 today |
| No jump and no narrower text while a window grows | the same tool, at each pixel from 320 to 1920 | at 1200 px 0.03 px, for 246 today; never narrower, for 64 px today |
| Every target is 44 px | `audit.mjs`, both densities | 0 faults |

Not looked at: a real phone, a second browser, a screen reader, a real contrast theme, paper, a slide, a cover.

**Questions asked:** none to the user in this run. The user gave the open decisions to the manager session on 2026-12-26, those they had signed included, and it took all 16.

### The findings answered

| What the reports found | Alternatives | Foundations 3 | Accessibility | Answer |
| --- | --- | --- | --- | --- |
| A layer erases words it does not cover | 1, 17 | 1 | 4 | It covers its rectangle alone (ADR 0143) |
| States share signs, and one that passes erases one that lasts | 2, 13 | 5, 6 | 1, 3, 6, 7, 11 | One line, four thicknesses, one order (ADR 0142) |
| A round line is under Lc 45 as drawn | | | 2 | 2 px on a mark of 24: the worst is 58.6 in light, 48.1 in dark (ADR 0142) |
| What is disabled is loud, or looks as what is quiet | 12 | 7 | 9 | Dashed and dim (ADR 0146) |
| Layers all look the same; the page behind stays strong; space and motion disagree | 6, 7 | 1, 12 | 5, 8, 10 | 2 px of ink on one, the three outlines, a veil (ADR 0143) |
| A dialog hides what it is about, and breaks at 200% | 5, 20, 21 | 13 | | A pane for a task, the centre for a question, the title on its own line, a menu cut in the middle of an entry (ADR 0143) |
| A table is cut and looks whole, or becomes records too soon | 3, 4, 9, 15, 18 | | | Two tables, by task (ADR 0147) |
| A wrong value in a table with fields cannot be read | 19 | | | Refused in a narrow window (ADR 0147); **not drawn** |
| Space delays the task, or targets shrink | 8, 10, 11 | 4 | 12 | Two densities, 44 px for what is pressed (ADR 0144) |
| One composition for every page; the jump at 1200 px | | 2, 3 | | Three, by the room of the part (ADR 0145) |
| A box on every group; the dot says two things | 14, 16 | | | A line and space (ADR 0145); the node leaves the controls (ADR 0142) |
| Checks prove that pages obey, and nothing fails when a rule is left | | 8, 16 | | Each check has a planted fault; the tests of "Tests" |
| Choices made together, taste written as proof, sources stretched | | 10, 11, 14 | | One sheet for each choice; the table below says measure, custom, judgement |
| `README.md` contradicts the states | | 15 | | Increment 1 rewrites it |
| Three of the seven cases never drawn | | 9 | | **Not answered here:** the cases were out of bounds for this work, and the pages here are four of its own |
| Four small ones | | 17 | | Not taken one by one, since the pages are drawn again. The limit of four lines of alignment is still not counted |

## Non-goals

- **The seven real cases.** They come with the crit or after it; a rule that no real product has used is not proven.
- **A smaller text in compact.** The size of the text is one, by the signature of the type.
- **A sheet, a slide and a cover:** the rules of 2026-12-24 stand there.
- **Colours, faces, icons and motion:** none changes. A new role takes a step that exists.
- **Components.** Buttons, fields and tables here are specimens. None is specified or signed.

## Foundations

The table has one row for each decision. All were chosen by the manager session on the user's explicit delegation, 2026-12-26. **Measure** is a number read on a drawing; **custom** is what other systems do, no proof that it works better; **judgement** is taste or reasoning; **people** is a judgement that a test may overturn.

| # | Choice | Why | Cost | Kind | What would overturn it |
| --- | --- | --- | --- | --- | --- |
| 1 | A new direction: B's dense work view, A's groups by line and space, C's one strong alignment and square corners | C is 23 to 48% longer than B; A draws 44 lines where B draws 81 | none of the three survives whole | measure; that they have one character is judgement | the blind crit sees three styles |
| 2 | Three compositions, by the room of the part | with one seam a pane of 600 px has 0 px of text, and a page jumps 246 px | a tool has no seam | measure | a real case that needs a fourth |
| 3 | The violet node only on the sentence with its proof | it said two things | less violet in an interface | judgement | a choice that nobody finds without it |
| 4 | Chosen: a bar of 4 px, the raised ground, a bolder name, never a bolder number | the bracket touches the ring of the focus | less our own than the bracket | measure; custom, 11 of 11; people | test 5 |
| 5 | In front: 2 px of ink, on one layer alone | a shadow adds 8 to 26 Lc in light, 0 in dark, and goes in forced colours | 14 menus of 15 elsewhere have a shadow | measure against custom; people | test 1: a shadow comes back as a second sign, never alone |
| 6 | A dialog: the three outlines of the motion, the inner one in ink; a veil of the colour of the page; the centre for a question | one rule for every layer | the heaviest drawing of the set | judgement; the veil is a measure | it reads as a ring of focus. Drawn: it does not |
| 7 | A layer covers its rectangle alone | today 27 words go blank at a menu, 47 at a long one | a dialog cuts some words at its edge | measure | none |
| 8 | Square corners; round only a choice of one, a switch and the node | on 7.1 million people the clicks change by less than 1% | people like curves a little more, in 61 studies | judgement | a product for the general public |
| 9 | Disabled: dashed and dim, and dashes say only that | in dark, live and off are 1.79:1 in the text and 1.60:1 in the edge | no system of 14 does it; in 8 dashes are the place to drop a file | measure; people | test 4 |
| 10 | Read only: plain text beside its name, with the reason | a line under it looks like a field | it may be taken for a label | judgement; people | test 4 |
| 11 | The pointer changes the colour; pressed 3 px; what passes never takes from what lasts | today 10 lasting states are lost in light, 11 in dark, 17 in forced colours | five rules of order to learn | measure | none |
| 12 | Two densities, by the task | 14 whole rows for 10, a part of it from the lower head | four more values, twice the views | measure; that one finds sooner is people | test 2 |
| 13 | 44 px for what is pressed; 36 for a row only read | 36 with a mouse gives about three rows more, computed and not measured | those three rows | judgement; people | test 2, with someone who has a tremor |
| 14 | Groups by a line and space; a frame only for an object moved or deleted whole | a box on each group says nothing | groups are quieter | judgement | a group read as part of the next |
| 15 | A table to compare or to act; columns stay | 8 rows take 725 px, for 1224 as records | the end of a wide table is out of sight | measure; people | test 3 |
| 16 | With large text, margins give way first, then words wrap whole | a title broke inside its words | on a phone the margin stays 18 px while the text doubles | measure | none |

**One addition to decision 5,** agreed with the manager session: in forced colours every line has one colour, so a window under its menu was the same as the window behind it. There, and only there, it keeps 2 px under its title.

### Drawn side by side, and chosen on the render

Each sheet changes one thing. The names are those of the files beside this report; the dark and forced ones stand next to them.

| Sheet | Forms | Chosen, and what the runner-up had |
| --- | --- | --- |
| `choice-layers-light.png` | grey as today; two lines; ink; ink and a ground; a shadow | Ink. The shadow is the best known, and is not there in dark |
| `choice-dialog-light.png` | three thin outlines; the same with the inner one in ink | Ink. With a field in focus inside, the ring is not taken for the edge of the dialog: it is thick outside a thin line, and the dialog thick inside two thin ones. The other form is calmer |
| `choice-behind-light.png` | today; a black veil; the colour of the page | The colour of the page. Black takes the edge of the dialog down to Lc 42.1 in light |
| `choice-chosen-light.png` | node; bracket; bar; box | The bar. The bracket has more character |
| `choice-disabled-light.png` | dashed as today; dashed and dim; whole and dim | Dashed and dim. Whole and dim is the quietest, and in dark told by the tone alone |
| `choice-read-only-light.png` | plain; a line below; an edge with no ground | Plain. The other two look like a field to fill |
| `choice-order-light.png` | the state that passes replaces; adds | Adds |
| `choice-round-light-2.png` | 18 px with a line of 1, as today; 24 with a line of 2 | The second. With a line of 2 also 16, 18, 20 and 22 px were measured, and all fall under Lc 45 at some scale in dark |
| `choice-corners-light.png` | square; 2 px; 6 px, wider on each line outside | Square. With a curve, a bar on one side and the outlines of a dialog need a rule of their own |
| `choice-density-light.png` | one; two | Two |
| `choice-compare-light.png`, `choice-act-light.png` | names above; names still, or cut; records | Names above. Still names are 215 px high for 355, and show one column fewer |
| `choice-claim-light.png` | the seam; all at the margin | The seam, for a page that proves alone |

## Colour

No signed value changes. Two roles are added; Lc is computed with `internal/contrast` of the project.

| Pair | Light | Dark | Target |
| --- | --- | --- | --- |
| Edge of a live control on the page | 58.9 | 49.1 | 45 |
| Edge of a disabled one, `color.border.control.disabled`, `neutral.77` and `neutral.58` | 32.6 | 31.3 | **under 45 on purpose**: it does not answer, and dashes tell it. The check asks 40 at the most |
| The line in front, on what is around it | 96.8 | 96.0 | 45 |
| The strongest word behind a dialog, under `color.surface.veil` | 29.5 | 29.3 | **30 at the most, on purpose** |
| The line of a round mark, as drawn, worst of 100, 150 and 200% | 58.6 | 48.1 | 45 |

In forced colours: 107.9 for the line in front, 28.7 behind a dialog. The threshold of 30 is a proposal of the crit and not a standard: how far a page must recede is a question for people.

## Space, layout, shape and elevation

`.ai-docs/topics/design/space.md`, "The rules", holds the rules in short; the ADRs hold the reasons. What only the drawing taught:

- **A menu stands 7 px from the whole row it is about,** and not from its button: from the button it leaned on the line of the row. It opens on the side with more room.
- **A field and its value:** values start on one line, set by the longest name.
- **Heights,** the same content, today and proposed: the files 1837 and 1447 px at 1440, 5312 and 3001 at 390; the settings 1424 and 1184; the measures 1303 and 1185, and 3333 and 1766 at 390.
- **The jump left:** while the window grows a name goes once from above its text to beside it, and the text moves 542 px at 1165 in the measures and 376 at 982 in the settings. Today it is 334 at 896 and then 246 at 1200.
- **Limits.** At 200% of text on 320 and 390 px no row is whole in the window with the head in sight. The ring of a link stands 2 px from its letters. A field in a table row, on a phone, is refused and not drawn.

## Tokens

Same format, grammar and tiers. In `tokens/space.tokens.json` unless said.

| Token | Today | Proposed | Door |
| --- | --- | --- | --- |
| `space.inner` | none | 7 px; 4 in compact | new |
| `edge.pressed`, `edge.chosen` | none | 3 px, 4 px | new |
| `mark.choice` | none | 24 px, in rem | new |
| `page.claims` | none | 33 rem | new |
| `color.border.control.disabled` | none | `neutral.77` light, `neutral.58` dark | new role |
| `color.surface.veil` | none | the colour of the page, alpha 0.75 light, 0.55 dark | new role; the reader refuses an alpha today |
| modifier `density` | none | `space.inner`, `.next`, `.group`, `.part`: 4, 16, 32, 64 px for 7, 28, 56, 112 | new; views go from 30 to 60 |
| `page.names` | 33 rem, 20 in Product | 20 rem everywhere | value and meaning |
| `page.measure`, narrow | 36 rem | 32 rem | value |
| `window.seam`, `window.stack` | 56, 23 rem | **removed** | removal |
| `edge.active`, `edge.gap`, `edge.off`, `space.within`, `mark.ring` | | same values, new words | meaning |
| `color.surface.raised`, `color.mark.node`, `color.text.disabled`, `color.action.primary.pressed`, `color.action.destructive.pressed` | | same values, new words | meaning |

```json
"pressed": { "$type": "dimension", "$value": { "value": 3, "unit": "px" },
  "$description": "What is pressed, all round, for as long as it is pressed." }
```

A margin that grows with the window, in place of a step of 38 px at 1200, needs a form the generator does not have (inferred, not tried).

## Patterns and guidelines

| Rule | Do | Do not |
| --- | --- | --- |
| A dialog is a question that stops the work | "Remove Inter from the drawer?", `files-after-light-1440-dialog.png` | A form that needs its list: it stands beside it, `files-after-light-1440-add.png` |
| Compact is for finding | the table of 24 files, `files-after-light-1440-menu.png` | the settings of a family, however long |
| The node closes a proof | "344 KB", `measures-after-light-1440.png` | the tab in use |
| A cut is seen | a line at the edge, and "N of 10 columns are further right.", `measures-after-light-390.png` | a table that ends between two columns and says nothing |

## Governance and doors

No version is published and no product reads the tokens, so each change ships in 0.x with its line in `CHANGELOG.md` (ADR 0011). **After 1.0.0 each of these would be nearly one-way:** a major version, the old name kept as an alias for one of them.

1. **`window.seam` and `window.stack` go away.** Migration: a query on the part (`@container`) for a query on the window. An alias would keep the jump alive, so there is none; this is why it is done now.
2. **`page.names` changes meaning** in Evidence and Brand: who proves takes `page.claims`.
3. **The words of ten tokens change.** The values stay, and a product that took `edge.active` for "pressed" would be wrong with no error.
4. **The density doubles the views.** Who reads the JSON gives one more choice, or gets the comfortable one.

A need that these rules do not meet comes back through this skill, never as a variant of one product. Two counts say if the system is well: the faults of the audits, and the rules a product had to leave.

## Pre-mortem

A year later the products copy around these rules, because:

1. **"The dashes look like a place to drop files."** It holds as a risk: eight systems teach it. Changed here: the word of the place to drop, and test 4 before the first component ships.
2. **"I asked for compact everywhere."** It holds. Changed here: the density goes on a part and never on `:root`, and the row of a target does not shrink, so compact is no way to a small button.
3. **"Our menu looks flat beside the others."** It holds in light, where people know shadows. Not changed: test 1 decides, and a shadow may come back as a second sign.

## Tests

**The checks of this report** run beside it, in `source/`, on Chrome Headless Shell 159.0.8154.112, which `mise.toml` pins, with Node 22 and Python 3.14. Each was seen to fail on a fault planted in a copy: 10 faults for the states, 5 for the layers, 19 for the pages and 11 for the pages of the tests with people, all caught, by a check of their name. `kept.py` reads the colours of the 57 kept images: each is a token but six, the black veil of a rejected form and the colours that the system gives in forced colours.

- **Allowances:** a field has no pressed form, since the focus comes at once; the first button tells the pointer by its fill alone; in forced colours the destructive button is told by its word; the edge of a disabled tab is not read, since it has none.
- **What fails at 0 is what was looked for.** On today's rules, drawn for this report, the same tool finds 143 faults in 77 views, but 131 of them judge by the new rules (a word blanked, a value far from its name, two layers with one edge). Twelve would be faults under any: six views with a word broken and four wider than the window, all with text at 200% on 320 and 390 px, and two pages whose text gets narrower at 1200.
- **The side called today** is drawn by the rules signed until today, at every width. It was wrong at first: its dialog blanked no row and its tables on a phone did not follow ADR 0098, so it looked worse than it is. It was drawn again before the numbers here.

**In the code,** each where its increment puts it:

| Test | Level | The fault that makes it fail |
| --- | --- | --- |
| `TestTokensAreTheSignedOnes` holds each new value | unit, CI | a value changed |
| `TestRoleNamesFollowTheGrammar`, `TestChangelogNamesTheRoles`, `TestSheetHoldsTheRolesAndTheLengthsAlone` hold each new name | unit, CI | a token added and not written |
| the four edges grow by whole px, in order | unit, CI, new | `edge.pressed` at 4 px |
| `color.border.control.disabled` is told from the page and stays under 40 | unit, CI, new, in `contrast.json` | the step of the live edge |
| compact changes four distances and no other token | unit, CI, new | a type token in the file of the density |
| the pinned browser gives each length in each view | browser, CI, exists | a value written twice |
| reference images of each state, by theme and density | with the first component | the planted faults of `source/faults/` |

No test reads what a description says, by a decision of 2026-12-25: tried, a description changed and nothing failed. A review reads them.

**With people.** The drawings of the six tests are ready and stay outside the repository, with their words in Italian; the source is in `source/people/`. Tests 1, 4 and 5 take an afternoon. Three things differ from the plan: the person clicks and does not point, the page scores the answer, and in test 5 the empty places stay in sight. Test 3 was not opened on a real phone.

## Plan

Each is one pull request, green and reverted alone. Each change was tried alone on a copy of the tokens and of their Go tests; the tests named in brackets are those that failed and have to follow.

1. **The lines.** `space.inner`, `edge.pressed`, `edge.chosen`, `mark.choice`, the words of ten tokens, `README.md` on links and controls, the changelog (5 tests).
2. **The edge of what is disabled,** in both themes, `contrast.json`, the list of roles (7 tests).
3. **The grid.** `page.names`, `page.claims`, `page.measure`, `window.seam` and `window.stack` out, `README.md` on the page (5 tests).
4. **The veil.** The reader takes an alpha (`internal/dtcg/color.go` refuses it today) and the style sheet writes it; then the role.
5. **The density.** A modifier in the resolver document, before `medium`; the writer of the style sheet refuses it today ("uneven views"), and 10 more tests follow.
6. **A margin that grows.** Small, and can be dropped.

The words for who uses it go in the pages of `docs/`, once the work on the rules of colour, in another worktree, has made them. The components come after the crit.

## To decide and sign-offs

| To decide | Recommended | Answer |
| --- | --- | --- |
| The 16 decisions of "Foundations", those the user had signed included: one density, the grid, the node, what covers, a press | as in the table | chosen by the manager session on the user's explicit delegation, 2026-12-26 (ADRs 0142 to 0147) |
| **Sign-off of the foundations,** told its costs: the column "Cost" of the table | sign after the crit | **open:** the manager session starts the crit first |
| The one-way doors 1 to 4 | now, while nothing reads them | they follow from decisions 2, 4 and 12; their names were not asked one by one, and are read again in the crit |
| A line in "Role and bar" of `.claude/skills/sistema-progetta/SKILL.md`: "The side called today is drawn by the rules signed today, at every width shown, and goes through the same checks as the proposal." It would have caught the wrong "today" of "Tests" | yes | **open:** only the user can say yes. The file was not touched |
| A line in `.ai-docs/craft.md` on the smallest window with the largest text and a layer open, already proposed by the crit of the alternatives | yes: here too it would have caught a number and buttons out of the window at 320 px | **open,** as there |

## Independent critique

- Level: full. PENDING: `/direzione-critica` reads the design, and the manager session has asked that it be blind. No critic ran in this run, so its author alone has judged it.

## Sources

- The three reports of "Answers"; `.ai-docs/reports/research/2026-12-25-landscape-space-and-shape.md`, for the corners and the shadows of other systems; `.ai-docs/reports/research/2026-12-25-plan-signs-and-densities.md`. The counts "11 of 11", "14 systems" and "8" of decisions 4 and 9 come from the manager session, and were not counted again here.
- The Figma file, read only, 2026-12-26: Brand Foundations and Color Specification.
- DTCG 2025.10, WCAG 3 (Editor's Draft of 2026-12-09) and APCA as the project pins them; ADRs 0079 to 0092, 0098, 0014, 0032, 0058.
- The samples: the 24 font files of `fonts/`; each size was compared with the file on disk.
- Read for conflicts on 2026-12-26: the decisions of the worktrees `usage-rules-colour`, `type-style-sheet`, `type-resolved-views` and `render-browser`. None found.

**Not verified:** anything with people; a screen reader; a real phone; a second browser; a real contrast theme; the margin that grows; the new Go tests, which are planned and not written.
