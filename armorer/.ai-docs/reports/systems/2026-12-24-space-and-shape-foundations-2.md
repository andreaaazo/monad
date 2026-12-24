<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the space and shape foundations, second round, 2026-12-24

- Skill: /sistema-progetta
- Commit: `4a3ec07b1661210468fccc29e84312f0af9f1645`, in the worktree `.claude/worktrees/space-and-shape`.
- Answers: `.ai-docs/reports/crits/2026-12-24-design-systems-space-and-shape-foundations.md`, findings 1 to 25. The first round is `.ai-docs/reports/systems/2026-12-24-space-and-shape-foundations.md`; what is not said again here stands as written there.

## Summary

- The four distances, the seam and the square edges stand. What changes: one line is now one distance everywhere, blanked groups no longer answer, a menu never hides the first action of the page, and a dialog opens in the place of the list.
- Three widths of the window become tokens, 16 in all, and `page.*` says in which media it holds. The groups of each page were written as lists before the drawing, and the audit reads those lists.
- Signed by the user on 2026-12-24, with its costs. All 25 findings are answered. One page of ten fails the audit, the cover, as in the first round: it is left to the composition. Level: full, since it adds published tokens; no critic ran in this run.

## Goals

Each finding, its answer, and how it is seen. In the pairs of images the first round is on the left.

| Finding | Answer | Seen |
| --- | --- | --- |
| 1. Focus and clicks reach blanked controls | a blanked group takes no pointer and no focus, and the menu closes when the focus leaves it | 12 walks with real keys and clicks, 0 failed (`results/keyboard.txt`) |
| 2. Two pages miss ADR 0064 | two results in Product are 28 px apart with 14 inside; on the CV two projects are `space.group` apart | both groups are on the lists, "ok"; `product.png`, `cv.png`, `bars-cv.png` |
| 3. At 200% the dialog cuts its words | columns that shrink, half a line inside the edge on a narrow window, the mark of an error in line with its text | `dialog-text-200.png`; 32 views at 200% and 32 with the reader's spacing, menu and dialog included, 0 failed |
| 4. "One line" is two distances | no text that is read is trimmed any more: 56 px from the top of the last line of a text to the top of the first of the next, for paragraphs, items and proofs | the check "apart"; `evidence.png`, `list-items.png` |
| 5. The audit confirms less than it says | the groups come from lists written before the drawing; the allowance of 2.25 px is gone; every field recorded is judged | 29 planted faults of 29 caught, those of the crit included |
| 6. The dialog erases the page | it opens at the top of the list it replaces, on the seam; the title and the settings stay | `dialog.png` |
| 7. The menu wipes out the first action | its button stands in the row of the first action, and the menu opens under that row or over it | 18 placements, the action in sight in all; `menu.png`, `menu-places.png`, `phone.png` |
| 8. The top bar moves between pages | at the margin of every page (ADR 0069) | `evidence.png`, `product.png` |
| 9. Hover is a ground alone | the ring takes 2 px under the pointer, an entry of a menu takes a 2 px bar at its start, the chosen row is read from its input | real pointer and keys: `states-light.png`, `states-dark.png`, `states-forced.png` |
| 10. In forced colours the buttons behind a dialog look live | they take the grey of the system, and nothing moves | `dialog-forced.png` |
| 11. In forced colours the first button equals an ordinary one hovered | at rest it is filled with the text colour of the system | `states-forced.png` |
| 12. Values outside the tokens | `window.stack`, `.seam` and `.wide`; the rule of the seam asks the 512 px of the wide window, which fit at 896 with no exception, and the description no longer asks 946; the gap of an icon and its word stays `icon.gap`, a token of the icon foundations | `results/tokens.txt`; every allowance is in "Tests" |
| 13. The CV splits the name | the name is one block beside one text, with no placeholder | `cv.png` |
| 14. On paper a heading leaves its table | over a table of full width the heading starts at the margin; two rows at least travel together | `print.png` |
| 15. A claim hangs on the last lines of its proof | from 896 to 1199 px and on A4 their tops align | `evidence-1024.png` |
| 16. The first action is under the fold | the title takes one line; the action stands from 823 to 867 px in a window of 900 | `product.png` |
| 17. A group of choices that opens a part | it takes the heading of the part as its name | `settings.png`, "ok" |
| 18. Literata asks more than a line | two of its paragraphs are `space.group` apart, and the descriptions say so | `voice.png`, "apart" |
| 19. No image specifies the space | a page made with the system shows each distance between real things, beside a wrong case | `distances.png`, `distances-390.png` |
| 20. The second increment cannot be green | the plan names the ten tests and the two theme files | the token files tried in a copy of `a2e3e0d`: `results/go-tests.txt` |
| 21. `page.*` on a slide gives the values of a window | each value names its media; on a canvas the property has no value | "The media of a token", below |
| 22. Arrows in the menu, tables as stops | arrows, Home and End move; a table is a stop only when it scrolls | the same walks |
| 23. The title at the margin | in Brand it starts under the bar, which is at the margin too | `brand.png` |
| 24. A row is not centred | 14 px over the line of its name and 14 under its last line | `product.png`, `product-dark.png` |
| 25. The render at scale factor 2 | kept | `parts-2x.png` |

Two goals of the brief, counted again: one density, since every declared distance is one of the set; no shadow and no frame around a group, in 153 views.

Asked in this run: the three widths, the media, where covers open, and the sign-off. The answers are in "To decide and sign-offs". Figma was not connected and the user had already chosen the reading of 2026-12-23: **the file was not read again**.

## Non-goals

- **The composition of slides and covers.** `worktree-level-references` places them; from here they take the distances.
- **Components.** The fields, the buttons, the menu and the dialog are specimens. None is specified or signed.
- **Type, colours, icons, motion, charts.** Each has its own work.
- **A second density, a high-contrast mode, the monados shell.** Decided or outside the brief.

## Foundations

Terms, as in the first round: a *line* is the line height of the text read in a medium; the *seam* is the gap of half a line on which names and claims end and texts start; a *claim* is a large figure and its *proof* the text that explains it; a *cover* is a menu or a dialog over the page. A *canvas* is a slide or a cover image.

### One line, one distance

A distance runs from the line of one text to the line of the next. The first round trimmed proofs to their letters and left paragraphs whole, so one token gave 41, 42 and 56 px.

| Option | One token, one gap | ADR 0062 on every text (ADR 0068) | Length of the network page at 1440 |
| --- | --- | --- | --- |
| Proofs trimmed, the first round | no | no: 41 where 54.5 are asked | 3944 px |
| Proofs trimmed, `space.part` under the title, the fix the crit tried | yes | yes | 71 px more, by the crit |
| **No text that is read trimmed** (chosen) | yes | yes | 3998 px |

Claims, and names beside a text, are still trimmed, since they are set against it by their letters. With whole proofs, two results stand 28 px apart, so `space.group` over them is twice their gap and the title stays at 56 px. **This corrects a consequence of ADR 0068**, which said that the title needs `space.part`. The results start at the same height as before, y 207; the first text after them moves from 541 to 571 px. The strongest case for the runner-up: a wider gap under the title marks the opening more. It would win if the title had to stand apart from its results, where here it names them.

### The four distances

Values and names do not change: ½, 1, 2 and 4 lines, 14, 28, 56 and 112 px in a window. What each one says is now sharper:

| Token | Also says |
| --- | --- |
| `space.within` | an item of a list and the command it holds; a value and its name when they stack |
| `space.next` | two items of a list, short or long; two results compared, in every view |
| `space.group` | two paragraphs in Literata; two projects of a CV; a heading inside a part |
| `space.part` | a part with a heading of its own; never the space under a title |

One line serves Inter in a window, on paper and on a slide. **It does not serve it on a cover**: two texts of more than one line ask 99.4 px there and a line is 70. The cover of this round gives them 140 from line to line where 169.5 are asked. The work of the composition corrects it, or keeps one proof to one line.

### The seam

- It stands from `window.seam`. The room beside the names is then 32.9 rem, and the rule asks 32, the measure of the wide window: the test has no exception. The narrow measure, 36 rem, is only a limit there: the room reaches it from 946 px.
- The top bar starts at the margin on every page.
- Tables of figures fold under `window.seam`, 896 px, where the first round folded them under 640. Between the two widths each measure takes more height.

### What covers

| Option | What disappears at 1440 × 900 | Text on the seam |
| --- | --- | --- |
| Centred in the window, the first round | the title, the five runs, "Add a run" | yes |
| **In the place of the list** (the user decided) | the five runs, "Add a run" | yes |
| At the side of the page | nothing | no: a second place where reading starts |

- The dialog is 568 px wide, the measure and one line at each side, and starts at the top of the list, y 236. In a window too short for that it goes to the middle. The strongest case for the centre: it is where people expect a dialog. It would win for a question that has no place in the page.
- The menu opens under its row of actions, or over it when there is no room. Under, nothing disappears; over, "Unit of time" goes blank. "Compare the run" stays in sight at 390 and 1440 px, in all 18 placements.
- "Copy the result" is now an entry of the menu and no longer a button.
- A menu that opens over a page with no script keeps its edge and its ground, as before.

### Shape

As in the first round, with two changes: the ring of a choice takes 2 px under the pointer, and an entry of a menu takes a bar of 2 px at its start. Both use `edge.active`, so a state is never told by a ground alone.

## Colour

No role and no value changes. The 45 pairs of the first round were measured again with Armorer's own Go (`internal/contrast`): 0 failed (`results/contrast.txt`). The nearest to the limit:

| Pair | Light | Dark | Brand | Needs |
| --- | --- | --- | --- | --- |
| `border.control` on `surface.raised` | 64.8 | −47.8 | −47.8 | 45 |
| `border.control` on `surface.page` | 58.9 | −49.1 | −49.8 | 45 |
| `state.error` on `surface.page`, message at 500 | 76.6 | −73.1 | −73.8 | 70 |
| `text.disabled` on `surface.page`, behind a dialog | 69.8 | −61.0 | −61.7 | 55 |

The last one serves what does not answer now. As text to be read it would miss the 75 it needs, in every theme, as the first round said.

## Space, layout, shape and elevation

| What | Window from 75 rem | Narrower | A4 | Slide and cover |
| --- | --- | --- | --- | --- |
| `page.margin` | 56 px | 18 px | 48 px | none |
| `page.names` | 528 px; 320 in Product | 320 px from 56 rem | 290 px | none |
| `page.measure` | 512 px | 576 px at most | 395 px | none |
| `page.widest` | 1440 px | never reached | never reached | none |

| Width | Token | What changes there |
| --- | --- | --- |
| 23 rem, 368 px | `window.stack` | under it a value stands over the next one, and a dialog keeps half a line inside its edge |
| 56 rem, 896 px | `window.seam` | from it there is a seam; under it one column, and tables fold |
| 75 rem, 1200 px | `window.wide` | from it the wide margins and the claims at full size |

They count the text size of the reader: at 200% a window is half as wide.

What the changes cost, measured on the pages before and now:

| Page | Before | Now |
| --- | --- | --- |
| Evidence at 1440, height | 3944 px | 3998 px |
| Product at 1440, height | 1101 px | 1071 px |
| Product at 1024, height | 1652 px | 1731 px |
| Product at 390, height | 2193 px | 2333 px |
| Product at 390, first action (`product-390.png`) | y 1979 | y 2177 |
| Contributing at 1440, height | 9262 px | 9314 px |

Known and left as they are:

- At 1440 px the title of Product passes the right edge of its list.
- On paper the first sheet of a table can leave white under it (`print.png`, second sheet), the first sheet of the contributing guide is half empty, and a table of words does not repeat its heading on the next sheet.
- The CV loses three things: the placeholder, the line "audio, boot, disks, memory, network", and the heading "Where monados is slower". Its loss stays, as the entry "Slower".

## Tokens

- **16 tokens**: the 13 of the first round and `window.stack`, `window.seam`, `window.wide`. One tier; the grammar `<group>.<role>` stands.
- **Format.** DTCG 2025.10, `dimension` and `strokeStyle`. Every file passes the official schemas (`TestOfficialSchemasTakeEachFile`, in the trial).
- **Modes.** The modifier `medium`, as before.

### The media of a token

Four tokens of `page` place text in a window or on a sheet. On a canvas nothing should answer.

| Option | A wrong use on a slide is seen | One place | The reader takes it |
| --- | --- | --- | --- |
| Words in the description | no: 56 px of margin, in silence | yes | yes |
| `page.*` only in the files of its media | yes | no | no: `medium` resolves last, so Product would lose its own `page.names` |
| One list on the modifier, in the resolver document | yes | yes | no: refused today, and more work than the third |
| **`$extensions` on each token** (the user decided) | yes: the property has no value there | no: eleven places | yes, with the reader the type has designed |

```json
"names": {
  "$description": "The column of names and claims, which end on the seam.",
  "$extensions": {
    "io.github.andreaaazo.armorer": { "media": ["wide", "narrow", "sheet"] }
  },
  "$value": { "value": 33, "unit": "rem" }
}
```

The key is the one the type foundations signed for what the format cannot hold. Its cost is the list written eleven times (the question to the user said ten: counted again after the answer); a check fails when one is missing. The strongest case for the third option is its one place: it would win once the reader reads extensions of a modifier.

## Patterns and guidelines

`distances.png` is the specification people see: each distance between real things, beside a wrong case. Beside its reference, `form-antd-spacing`, which draws three bars on one schematic of a page, it adds the value, real content and the case that fails. It asks more scrolling: the reference is one figure.

| Rule | Do | Not |
| --- | --- | --- |
| A distance runs from line to line | proofs at 28 px as paragraphs are | a box trimmed to its letters |
| A menu hangs from the row of the first action | "More" beside "Compare the run" | a menu over the action it belongs to |
| A dialog takes the place of what it is about | "Add a run" over the list of runs | a dialog in the middle, over the title |
| A group that opens a part takes its heading | "What is kept" is the name of the choices | a heading, then a second name 14 px under it |
| What is blank does not answer | no focus and no pointer on a blanked group | opacity alone |
| A state is told by a form | a ring or a bar of 2 px | a ground alone |

## Governance and doors

The version, the contribution and the doors of the first round stand. New one-way doors, from 1.0.0:

| Door | Plan |
| --- | --- |
| The names `window.stack`, `window.seam`, `window.wide` (the user decided) | an alias marked `$deprecated` for one major version, and a test that both resolve to the same value |
| `media` under `io.github.andreaaazo.armorer` (the user decided) | a new meaning is a new key; the old one is read for one major version |
| The sharper meanings of the four distances | written in the descriptions before any product reads them: nothing to migrate |

There is no consumer yet.

## Pre-mortem

A year later the products copy around this part. Why:

1. **"The list of groups is one more file, and nobody keeps it."** A page with no list fails the audit, and what is on the page and not on the list is told by name. The lists are short: the ten pages here hold them all.
2. **"My dialog has no place in the page."** The rule needs something the dialog is about. For the rest there is the middle, as in a short window. A product with many of those is a reason to look at the rule again.
3. **"The menu blanks my settings."** It happens only when the menu opens over. A page whose first action stands high never sees it.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| The distances are ½, 1, 2 and 4 lines; the seam fits; `page.*` names its media; each token is described | unit, Go | CI and local | the scale, the widths, the media. Tried in Python: 12 planted faults of 12 caught |
| The files pass the official schemas | unit, Go | CI and local | the format |
| Contrast of each pair | unit, Go | CI and local | the edges |
| Groups, texts of more than one line, declared values, targets, edges, inks, overflow | browser | CI | ADRs 0062, 0064, 0068 |
| Keys, clicks and focus with a cover open | browser | CI | ADR 0067 |
| The menu stays in the window and leaves the first action | browser | CI | the place of covers |
| The bar stands at one x on every page | browser | CI | ADR 0069 |
| The CV on one sheet, the headings of tables | browser, print | CI | paper |

### What the audit found

| List | Views | Failed |
| --- | --- | --- |
| `wide`: ten pages, 320 to 1920 px, A4 and canvases | 64 | 1: `cover` |
| `covers`: menu and dialog open | 14 | 0 |
| `text200`: text at 200% | 32 | 0 |
| `spacing`: the reader's own spacing | 32 | 0 |
| `distances` | 11 | 1: `seed-cases`, which keeps the wrong cases in and has to fail |
| `natural`: words at the natural space, which the type is taking | 64 | 1: `cover` |
| Planted faults | 29 | 29 caught |
| Walks with keys and clicks | 12 | 0 |
| Walks on planted faults | 4 | 4 caught |

`cover` fails twice in each list: the title is 70 px from the results, which are 70 from each other, and two proofs are 140 px from line to line where 169.5 are asked. It is the failure of the first round, and stays with the composition.

The lists of groups were written before the drawing, and `source/groups-before/` keeps them. Two changed after it:

- `network`: "Samples by cable…" left the group "Privacy", since it speaks of the whole part.
- `distances`: three groups keep only their name and text, since their cases are pictures; one text on slides and covers came in; the cases of the edges hold their captions.

### How it reads a page

- A distance is the larger of the horizontal and the vertical gap between two things.
- Names and claims are measured on the seam by their letters. The ring of a choice is part of its words. An icon and the node are not counted.
- A group is not measured against the name of the group that holds it.
- "Apart" judges two texts when one has two rows or more. Names, code and cells of one row are exempt.
- A blanked group must be blank whole. A gap across a blanked group or a picture is not judged.
- It rounds to 0.5 px.

### What it lets pass, with its reason

The list is data, `source/src/allowed.json`, each entry with its reason:

| Allowed | Reason |
| --- | --- |
| a line between two rows, of a table or of a list | the lines of the first round's "Shape" |
| half a line, or a line, less the width of an edge | the edge takes its room from the distance, so the text does not move |
| in a menu entry, what is left of 44 px around a line | the target |
| `names + within` before a text | the text starts on the seam |
| minus half a line around a group of choices | gives back what a choice keeps for its target |
| two lines less half a line over the links of a page | the row already leaves half a line |
| `within − next` in a table of words | the seam inside a table whose columns are a line apart |
| the place of a ring, of a claim beside capitals, of a text after its icon or its ring, two characters before a command that wraps | they follow the size of the letters, not the scale |
| the margins `auto` of a wide page, and the space at the left of the list in Product | it is what is empty |
| an input as large as its row, with no drawing | the whole row answers |
| words narrower than their target, code past the measure, a field that scrolls its value, a table that scrolls | nothing drawn is lost |
| slides and covers, for declared values and places | their composition places them |
| in `distances`: bands, small pages and edges drawn with no control; a claim over its proof in half a column | they are pictures of a page |

### The tokens in Armorer's own tests

The token files were put in a copy of the default branch at `a2e3e0d`, with the reader the type has designed (`8640ecf`). The reader refuses `strokeStyle` by name. With `edge.off` out, ten tests of `tokens/` fail, all named in increment 2. Two tests of `fonts/` fail too, `TestEachFamilyHasItsLicense` and `TestTheRepositoryHoldsNoOtherFont`: the copy is not a git checkout.

For the owner: print the CV and an Evidence page; open the menu and the dialog with a screen reader.

## Plan

Each increment is a pull request, green and reverted alone.

1. **The reader.** `internal/dtcg` reads `strokeStyle`. The type's increment brings `dimension` and keeps `$extensions`; if it has not shipped, those two go first. Tests: the suite of the reader and the official schemas.
2. **The tokens.** `tokens/space.tokens.json`, `tokens/medium/{narrow,sheet,slide,cover}.tokens.json`, `tokens/context/product.tokens.json`, the resolver document, the description of `color.text.disabled` in `tokens/theme/light.tokens.json` and `dark.tokens.json`, and a line of `CHANGELOG.md` for each token. These tests accept only colours today, and change here: `TestEachFileHoldsItsOwnKind`, `TestEachFileTypesItsColors`, `TestTokensAreDescribedAndInsideSRGB`, `TestChangelogNamesTheRoles`, `TestRoleNamesFollowTheGrammar`, `TestContrastSchemaNamesTheChoicesOfTheDocument`, `TestTokensAreTheSignedOnes`, `TestModifiersAreTheSignedOnes`, `TestEveryRoleHasPair`, `TestOfficialSchemasTakeAnUnknownFlagOnlyBesideAReference`. New: the relations of the first row of "Tests". If the type ships first, some are already changed.
3. **The style sheet.** The properties of space in the generated CSS, the three widths written in its rules, and no value of `page.*` on a canvas.
4. **The audit in CI**, with its lists, its allowances, its planted faults, the keys and the print. It fails when it has nothing to judge.

What other work must take from here:

- The composition of slides and covers: on a cover a line is too little between two texts of more than one line, and between a title and its results.
- The type: 14 px between a claim and its proof, the node at the end; on A4 a heading on the line of 25 px.

## To decide and sign-offs

| To decide | Recommended | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| Three widths as public tokens; a one-way door | `window.stack`, `.seam`, `.wide` | that |
| How `page.*` says that it does not hold on a canvas; a one-way door | `media` in `$extensions` | that |
| Where a menu and a dialog open, with what disappears | the dialog in the place of the list, the menu at the row of actions | that |
| **Sign-off of the foundations, second round**, with the costs above and the cover left out | sign | signed |

## Independent critique

- Level: full. No critic ran in this run: the critics of `/direzione-critica` read this design, in the second crit of this work. PENDING.

## Sources

- The crit and the first round, by the paths above; the signed brief and the route; ADRs 0031 and 0062 to 0069.
- The type foundations on `worktree-type-foundations-landscape` at `8640ecf`; the icons at `fb370e1`; `worktree-level-references` at `90e3d7d`; the default branch at `a2e3e0d`.
- The Design Tokens modules 2025.10, by the official schemas stored on the default branch.
- The reference `form-antd-spacing`, seen again on 2026-12-24; its image stays outside the repo, in the folder that `.ai-docs/topics/design.md` names.
- Figma, Main: the reading of 2026-12-23.
- Content: the benchmarks of `../monados` and `../CONTRIBUTING.md`; no result is invented. The figures of the network are those of `09bae16`, 2026-12-23, on both pages that show them: in the first round the CV took them from another version. The default branch has newer ones.
- Renders: Chromium 159.0.8154.58 without a window, by `source/src/shoot.mjs`; ImageMagick for the pairs. `source/README.md` says how to run them again.

Not verified: a sheet of paper; a screen reader; a real theme of forced colours, emulated here; a second browser; a device that is touched; the displays of the owner; Figma in this run.
