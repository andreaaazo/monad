<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The two blind critics: briefs and replies, 2026-12-25

Word for word, but for one thing: `<blind>` stands for the scratch folder that held the
renders of each critic, which is not kept. No critic was told of the other.

- E, the first critic, saw the first copy of the pages, then three points of the second.
  It knew the solutions as P, Q and R: P is B, Q is C and R is A.
- F, the second critic, saw the final page alone, from an empty context. It knew them as
  K, M and T: K is A, M is C and T is B.

## E, brief of the first look

````text
You are asked for a blind verdict. Three sets of rules for space and shape, P, Q and R, drive the same example pages. Colours, typefaces, icons and content are the same in all three and are not judged. The pages are fictitious examples made only to compare rules: judge the rules they show, not the components. One of the three may be a solution somebody already uses. You are not told, do not look for it and do not guess.

The owner is not convinced of the rules of space and shape of their design system, and wants an independent verdict before changing them. The measure is the tasks, not any rule in force.

What you may open, and nothing else:
- `<blind>/img/`: the renders. Each image holds P, Q and R side by side, always in that order. `<case>-1440.png` and `<case>-390.png` show each case as it opens, at a window of 1440 or 390 px in the light theme (1440 is shown at 58%, 390 at 100%); `*-2560.png` a very wide window at 33%; `layer-<case>-<state>-<theme>.png` a state with menus, dialogs or held controls, 1440 × 900 at 58%; `text200-*.png` the text at 200%.
- `<blind>/states.txt`: the number and the name of each state of each case.
- `<blind>/look <case> <state> <P|Q|R> <width> <light|dark> <zoom> <out.png> [full]`: opens any page in a browser and writes the image. Widths: 320, 390, 768, 960, 1024, 1280, 1440, 1920, 2560. Zoom is 1, or 2 for the text at 200%. With `full` it takes the whole page, without it the window. Write your images in `<blind>/yours/`. It is quick, runs one at a time, and has its own limits of time and memory: use it freely, and cut tiles at 1:1 where a line or a corner matters.
- `<blind>/bar/`: the bar. `crit.md`, `craft.md` and `principles-19-21.md`, read whole after your first look. They are copies with two sections of the craft left out, those on space and on shape, so that no rule in force reaches you.

Do not open the repository, its `.ai-docs/`, its tokens, its ADRs, its reports, its git history, the source of the pages, the text of the script `look`, or any other folder of the machine. This wins over what your own definition says to read: there is no `topics/design.md`, no brief and no rationale in this run, on purpose. If you open one by mistake, say so. Launch nothing that may not end; no long test.

The seven cases: landing; article and documentation (`article`); benchmark; dashboard; settings; desktop application (`desktop`); form with errors (`form`). Menus and dialogs are in the layers, and `controls` holds every state of every control.
The five themes: grid and layout; shapes and corners; edges and states; spacing and density; elevation and depth.

The question: find what is wrong with each, with evidence anyone can rerun, and then judge.
- For each case and for each theme: which solution makes a person find and do first what they need, and why. Keep the fact that is seen or measured apart from taste.
- Where each one breaks: narrow and very wide windows, large text, states, several layers open at once.
- What each has that one would recognise, and whether that character helps or hinders.
- A different solution may win each theme, or a mixture: say which, and whether it holds together as one system. If none is enough, say so.

Return, in English: first what your definition asks (first line, tools, first look, the table of findings, character, runner-up, right as it is), then these three:
1. `Verdict by theme`: a table of the five themes, with the winner, the fact that decides, how sure you are, and what of the winner must still change.
2. `Verdict by case`: a table of the seven cases, plus menus and dialogs, with the winner and the fact that decides.
3. `Mixture`: the one you would sign, if any, and where its parts collide.
Name every solution P, Q or R. In the table of findings say which solution each finding is about.
````

## E, reply to the first look

````text
I was given the renders, `states.txt`, `look`, and the three bar files. I was not given a brief, a rationale, level references, tokens or `topics/design.md`, so I judge craft without a reference level. I opened nothing outside the allowed folder.

**Tools:** Read, Bash, WebSearch (not used), SubagentHandback.

**First look** (formed before I read the bar):
- P: a compact, competent web tool, for someone who works in it all day. Boxes, soft shadows and small radii make it quick to use and easy to mistake for others.
- Q: a square Swiss ledger, hung on one central axis, for a reader. It is the most distinct on paper. It spends the first screen on air, and its layers erase the page.
- R: P's skeleton with rules instead of boxes, a bracket for what is chosen, and rings round what floats. It has a nameable detail, but not yet a wholly different system.

**How to rerun**
- My images are in `<blind>/yours/`, named `case-state-solution-width-theme-zoom[-full].png`. Comparisons are in its `m/` folder.
- `look` needs an absolute output path; with a relative one it fails.
- Heights come from `identify` on full-page renders.
- Contrast is APCA 0.0.98G-4g, computed from rendered pixels with `m/a.py`. It is my own reimplementation, for comparison only, not a compliance claim.
- "Seen" means read by eye from a render. Positions marked "about" are scaled from the 58% sheets.

## Findings

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **Q: opening a layer erases page content around it.** A menu removes whole table rows. In a dialog, a small menu removes the two choices it sits near. On the landing the menu removes the headline. People lose the row they act on and the choice they are making. Fix: a layer covers only its own rectangle. | blocking | concept | `layer-dashboard-3-light`, `layer-settings-2-light`, `layer-form-1-light`, landing 2 | Three run rows are blank with their rules left. "When they start" has no radios under it, while P and R show both. | seen | A render where the text beside the open layer stays |
| 2 | **Q: the main comparison table is cut on wide screens.** "Against Plain NixOS" is sliced and "Share of one disk" is absent at 1440 and also at 1920, with empty page on both sides. Fix: data tables leave the axis and take the full width. | blocking | composition | `benchmark-1440`, `m/bw.png` | P and R show all 8 columns at both widths. | seen | A visible scroll cue, or all columns shown at 1920 |
| 3 | **P: on a phone, wide tables are cut with no sign of more.** The benchmark cut falls exactly after "One NVMe", so the table looks complete, without monadOS or the difference. In the runs table, the commit, time and verdict are off screen. Fix: below about 600 px use R's labelled records, or a visible edge cue plus the key columns first. | blocking | composition | benchmark and dashboard at 390, `m/n.png` | 3 of 8 benchmark columns are visible. R shows all 8 values per measure. | seen; that a person misses it is inferred | A visible scroll affordance in the live page |
| 4 | **All three: dialogs fail with large text on a phone.** The title and the close button share a row, so words break inside themselves. The "Kind" list runs out of the dialog. At 320 px the title is about one letter per line in Q and R, two in P. Fix: the title takes its own full row, padding shrinks, fields get a maximum of 100%. | blocking | execution | form 3 at 390 zoom 2, dashboard 1 at 390 and 320 zoom 2: `m/x.png`, `m/h34.png` | "Choo/se a/disk" (P), "Ch/oos/e a/dis/k" (Q), "Cho/ose/a/dis/k" (R). P is the least bad. | seen | A 200% render with whole words and no clipped field |
| 5 | **Q: the hovered choice looks more chosen than the chosen one.** Chosen is only a darker thin edge; hover is a thicker dark edge. The active period can be misread. Fix: a chosen mark no other state uses, such as P's bar. | important | execution | dashboard 9, `m/st.png` | "3 days" (hover) outweighs "24 hours" (chosen). P and R keep a thick lower mark on the chosen one. | seen | A test where people name the active period |
| 6 | **Q: space delays the task.** Pages are much longer, and the article opens its first section a screen later. Fix: halve the space inside groups, keep it between groups. | important | composition | full renders at 1440 | Heights P / Q / R: dashboard 4134 / 6111 / 4185; settings 4601 / 6743 / 4566; benchmark 4306 / 6269 / 4332; form 4357 / 5517 / 4214. The first article section starts at about 610 / 1280 / 610 px. | measured; article positions about | Equal task times in a test |
| 7 | **Q: the accent dot means two things.** It marks the current place and also the key result, so it stops pointing at one thing. Quiet buttons are boxed too, so secondary actions compete: "More" repeats as a box on every row. Fix: keep the dot for the result, and unbox row actions. | important | concept | benchmark, dashboard, desktop | The same dot stands at "Benchmarks", "Two NVMe, the system" and "209 MiB". | seen | A written rule under which both are one meaning, understood by users |
| 8 | **R: the desktop application loses its working lists.** At 1440 the groups and the tokens are stacked in one column, and the inspector's Save falls below the fold. Fix: a compact density for applications, with 36 px rows and four panes from 1280 px. | important | composition | `desktop-1440`, `m/d1.png` | Groups visible at 1440 × 900: P 15 of 15, R 5 and a cut sixth. Save is visible only in P. Q also hides it. | seen | R at 1440 × 900 with both lists and Save visible |
| 9 | **R: tables turn into records too early.** At 960 the benchmark becomes stacked records though five or more columns fit, so values can no longer be compared down a column. On a phone the pages grow long. Fix: switch by the table's own needs, about 600 px, and drop repeated labels where two values suffice. | important | composition | `m/b9.png`, `m/n.png` | At 390: benchmark P 7853, R 10476 px; dashboard P 8401, R 11995 px. | measured | A comparison task as fast in records as in columns |
| 10 | **P: controls are small for a finger on a phone** in the dashboard and the desktop application. Its other pages use 44. Fix: 44 px below 600 px or with a coarse pointer, 36 px only with a mouse. | important | execution | `dashboard-390`, `desktop-390` | "Start a run" is 36 px high in P, 44 in Q and R. | measured on the 1:1 render | A coarse-pointer mode that `look` does not show |
| 11 | **P: a floating window in the dark has the fill of the page.** Its shadow almost vanishes, so only a thin line separates stacked windows. Its menus do rise. Fix: give windows the raised fill its menus already have. | important | execution | desktop 1 dark, `m/k.png` | Window and page are both `#121319`; the shadow only reaches about `#0D0E12`. Menu fill is `#1E1F26`. | measured | A dark render with distinct fills |
| 12 | **P: the page behind a dialog stays readable and competes.** Fix: a stronger scrim. | minor | execution | form 5, `layer-settings-2-light` | Text behind the dialog is about Lc 55 in P; in R it falls to about 28 and 14. | measured | People ignoring the background in use |
| 13 | **R: the rings are too many when layers stack.** Dialogs and windows carry three lines, menus two, in the colour of ordinary rules. The menu has the page's own fill. On a phone the windows' rings reach the edge and are cut. Fix: one ring, plus P's raised fill for menus. | important | concept | desktop 1 at 1440 and 390, `m/h12.png`, `m/k.png` | Ring and table rules are both `#7883B2` (light) or `#9AA3C5` (dark). | seen and measured | A stack where people name the top layer as fast as in P |
| 14 | **R: the veil turns the black hero grey.** White text sits on light grey, and one half of the page changes far more than the other. Fix: a scrim that darkens in both themes. | minor | execution | `layer-landing-1-light` | The black hero becomes mid grey; the light part barely changes. | seen | A veil that keeps the hero dark |
| 15 | **R: the bracket is fragile.** When the choices wrap, it sits in the middle of the box and reads as a divider. In lists it is a small "(" in the margin. It overlaps the focus ring in menus. Fix: choices never wrap (they become a list), and the bracket spans the full row. | minor | execution | `dashboard-390`, `article-390`, `m/k.png` | "24 hours" bracket above "A year"; "( What stands on each disk". | seen | A 320 px render with the mark on the outer edge |
| 16 | **R: narrow columns break names.** Identifiers split in the article, and a keyboard's name is cut in settings. Fix: identifier columns take the width of their longest name. | minor | composition | `article-1440`, `settings-1440` | "partner / -n", "system- / n", "keychron-k3-pro-keybc". P shows all three whole. | seen | Whole names at 1440 |
| 17 | **P and R: disabled and read-only are confusable.** P marks disabled with a lower line and gives read-only no edge, so "27.05" looks like indented text. R does the reverse: its disabled buttons have the form of quiet buttons, only greyer. Fix: read-only takes R's lower line, disabled takes Q's dashed edge. | important | execution | `controls-1440`, form | "Apply" beside "Discard" in R settings; "First release" in P. | seen | People telling the three apart without trying them |
| 18 | **P: its look is interchangeable.** Rounded boxes with a soft shadow pass for any admin tool. The boxes in the dashboard add edges R shows are not needed. Fix: replace static boxes by R's rules, keep fill and shadow for what floats. | important | concept | `dashboard-1440` | R carries the same groups with rules in almost the same height (4185 against 4134 px). | seen; swap test is a judgment | People recognising P without its name |

## Character
- **P:** density, and a plain thick bar for "chosen". This helps the task but is not memorable. Keep the density.
- **Q:** the axis, with labels to its left and matter to its right, square corners, and the dashed edge for "not available". The axis helps in short runs of numbers and hinders in tables, tools and forms.
- **R:** the bracket and the ruled groups. They help while the bracket has room. The rings are recognisable but turn into noise when stacked.

## Runner-up
- **The case for R over P:** it is as compact on long pages, reaches every table value on a phone, and keeps 44 px controls. It groups without boxes, quiets the page behind a dialog better, and has a mark of its own. If phones matter more than the desktop application, R is the better base.
- **The case for Q:** it is the only one with a real compositional idea. On a landing that is only read, its axis is the most memorable.

## Right as it is
- P: groups, tokens, values, inspector and Save all fit at 1440 × 900.
- P: chosen, hovered and focused stay distinct side by side.
- P: menus separate from the page in both themes, by fill and shadow.
- R: every table value is reachable at 390 px.
- R: rules alone hold the dashboard's groups together.
- R: an error outlines the whole set of choices, not only the chosen one.
- Q: the dashed edge is the clearest "not available" of the three.
- All three: focus is a strong dark or light ring outside the control, visible in both themes.
- All three: at 2560 px the page stops growing and text keeps a readable measure.

## Verdict by theme

| Theme | Winner | The fact that decides | How sure | What must still change |
| --- | --- | --- | --- | --- |
| Grid and layout | P, with R's tables on phones | P shows every benchmark column at 1440 and 1920 and four panes in the application. Q cuts the table; R folds the panes. | High for wide, high that P fails on narrow | Finding 3 |
| Shapes and corners | R, narrowly | The bracket is the only shape that both carries a state and is recognisable. P's bar is sturdier but anonymous. | Low: partly taste | Findings 15 and 16; rounded dialogs hold square code blocks, so choose one rule |
| Edges and states | P, narrowly | Chosen, hovered and focused do not compete. In Q hover beats chosen. | Medium | Finding 17; fewer static boxes |
| Spacing and density | P | Job rows are about 45 px in P, 53 in R, 65 in Q. Only P shows Save. | High with a mouse | 44 px for touch (finding 10) |
| Elevation and depth | P for menus and windows, R for how far the page recedes | P's menu has its own fill in both themes; R's has the page's fill. R's veil quiets the background better. | Medium | Findings 11, 12 and 14 |

## Verdict by case

| Case | Winner | The fact that decides |
| --- | --- | --- |
| Landing | P | The promise, "Get monadOS" and the proof chart share one short hero. The black area ends at about 680 px in P, 870 in R, 1110 in Q. Q has more character. |
| Article | P | The contents stay beside the text with their levels, and identifiers stay whole. Q moves the contents above the text and flattens the levels. |
| Benchmark | P wide, R on a phone | P has all columns and tabs over the full width. At 390 only R shows monadOS and the difference without a sideways scroll. |
| Dashboard | P on a desktop, narrowly; R on a phone | Shorter rows and the same content. On a phone P cuts the runs table and has 36 px controls. R's ruled groups are the better form. |
| Settings | P, narrowly | Controls share one left edge, nearer their labels (about 530 px from label start, against 720 in R), and the keyboard name is whole. |
| Desktop application | P, clearly | All 15 groups, a long token list and Save are visible at 1440 × 900. |
| Form with errors | R, very narrowly | The error surrounds the whole set of choices, read-only has an edge, and the page is the shortest (4214 px). P's boxes tie an error to its disk slightly better. |
| Menus | P | Raised fill and shadow; one glance finds the top layer. Q erases what is around. |
| Dialogs | R, narrowly | The page behind recedes most while its place stays visible. All three fail at 200% text on a phone. |

## Mixture
None is enough alone: each has at least one blocking finding. I would sign **P as the base, corrected with parts of R and one of Q**, and only after it is rendered:
1. From P: the wide grid, the density, the four panes, and raised fill with shadow for what floats. Windows get that fill in the dark too.
2. From R: rules instead of boxes for static groups, labelled records for tables below about 600 px, and the bracket as the one mark of "chosen". Read-only takes its lower line, and an error outlines the whole set.
3. From Q: only the dashed edge for "not available".
4. New: 44 px controls for touch, a dialog title on its own row, and one scrim that darkens in both themes and quiets the page more than P's.

It can hold as one system under one sentence: **rules divide what lies on the page, fill and shadow lift what floats, and a bracket marks what is chosen.** That is my inference; no render shows it yet.

Where the parts collide:
- **Bracket and density:** at 36 px it comes close to the text and to the focus ring. If it fails there, keep P's bar everywhere; do not use both.
- **Lower lines:** the bracket, the read-only line and P's disabled line are all lower edges. The dashed edge must replace P's disabled line, or three meanings share one place.
- **Dashed edge in number:** many disabled controls together become noise, as in Q's page behind a dialog. A page under a scrim must not also turn dashed.
- **Rules and tables:** without boxes, a group rule and a row rule look alike. Group rules need more space above them, or another weight.
- **Two densities:** 36 and 44 px must follow the pointer and the width, never the page.
- **Corners:** the bracket needs a rounded corner, so Q's square shapes cannot come in with the dashed edge.

If only one can be adopted unchanged, choose P for tools used with a mouse. Choose R if the phone is a first-class place of work. I would not adopt Q as a general system.
````

## E, brief of the second look

````text
A second look, on three points only. The pages you judged had three faults of their own, not of the rules. They are corrected in a new copy, in P, Q and R alike. You are not told what was wrong. P, Q and R are the same three solutions as before; everything else is unchanged.

Judge again, on the new copy only, in all three solutions:
1. the chosen rows: lists, the tree, settings, the desktop application, in the light and in the dark theme;
2. the tables when the page is narrower than 896 px: dashboard and benchmark, for example at 390 and at 768 px;
3. the group of joined choices in a row, beside the other fields: the period, in the dashboard.

What you may open: `<blind>/img2/` (P, Q, R side by side: `table-<case>-<width>.png` starts at the table; the others are windows of 1440 × 900 at 58%), and `<blind>/look`, which now opens the new copy with the same arguments and still needs an absolute output path. Write your images in `<blind>/yours2/`. The same limits as before hold: not the repository, not its history, not the source of the pages, not the script. Your earlier images in `yours/` show the old copy: use them only to compare.

Return, in English and short:
- for each of the three points, what P, Q and R now do, with evidence anyone can rerun, and which one is best;
- for each of your findings 3, 5, 8, 9, 15 and 17: stands as written, changes (with the new words and gravity), or withdrawn;
- any new finding on these three points, numbered from 19, in the same columns as your table;
- `Verdict by theme`, `Verdict by case` and `Mixture`: only the rows that change, each with before, after and the fact that changed it. If nothing changes, say so.
````

## E, reply to the second look

````text
**Second look, on the new copy only.** No verdict changes its winner. Tools: Read, Bash, SubagentHandback; nothing outside the allowed folders was opened.

**How to rerun**
- My images are in `<blind>/yours2/`, comparisons in its `m/` folder.
- I compared old and new pages of the same size with `magick compare -metric AE`. Every P pair I compared is pixel-identical: dashboard, benchmark, desktop, settings, form, article and controls, at the widths I had in both copies. What I saw change is in Q and R.

## The three points

**1. Chosen rows** (`desktop-1440-*`, `settings-1440-*`, `m/desk.png`, `m/set.png`)

| | What it does now |
| --- | --- |
| P | Unchanged. A thick bar runs the full height of the row, in both themes, in the tree, the token list, settings and the article. In the application a darker lower line is added. |
| Q | Changed. In the tree and the token list the chosen row now has the dot and a raised fill: `#FDFBFE` on `#F3F1F4` in the light, `#1E1F26` on `#121319` in the dark. In settings it still has only the dot. |
| R | The bracket stays in the margin, with no fill, in both themes. It is the smallest mark of the three. |

- **Best: P, narrowly.** Its mark is the same in every list and theme, and hover does not use it.
- Q is now the quickest to spot in the application at rest, because it has the only colour in the list. The fill itself is faint: APCA gives 0 between fill and page in both themes, so the dot does the work.

**2. Tables in a narrow page** (`table-*`, `m/t390.png`, `m/t768.png`)

| | 390 px | 768 px |
| --- | --- | --- |
| P | Benchmark shows 3 of 8 columns and ends cleanly after "One NVMe". In the runs, titles take five or six short lines and the commit is cut. | Benchmark shows 5 of 8 and ends cleanly after "monadOS". The runs end after the time bar, without "What it says" and "More". |
| Q | Long run titles now wrap and read whole, on their own line (dashboard height 8612, now 7961 px). The other columns are still cut. In the runs the headings do not match the values (finding 19). | Benchmark shows 6 of 8, with a sliver of the next column as a cue. The runs have the same heading fault. |
| R | Every value is there, each with its label. Very long: dashboard 11991 px. | Every value is there, but as records, so a column cannot be scanned. Dashboard 8073 px, against P 6497 and Q 5871. |

- **Best: R at 390 and at 768.** It is the only one that shows monadOS, the difference and the row's actions without a sideways scroll.
- Q's title on its own line is a good idea, spoiled by the headings.

**3. The period, beside the other fields** (`dashboard-held-1440-*`, `m/seg.png`)

| | What it does now |
| --- | --- |
| P | Unchanged. Same height and same line as its neighbours, 36 px. The thick bar marks the chosen one. |
| Q | Unchanged. Aligned, 44 px. The hovered choice still has the stronger edge. |
| R | Corrected. The group now runs from y 441 to 484, exactly like the fields beside it. Before, it ran from 441 to 486 beside fields at 443 to 486, and its label sat higher. |

- **Best: P by a little, R close behind.** Both keep chosen and hovered apart in both themes. P stays on one line at 390 px; R wraps "A year" under the bracket.

## My earlier findings

| # | Now | Words and gravity |
| --- | --- | --- |
| 3 | Changes: wider | **P: below 896 px, wide tables are cut with no sign of more.** At 390 the benchmark ends after "One NVMe"; at 768 it ends after "monadOS", so the difference is missing from a table that looks complete. The runs lose their verdict and their actions at 768 too. Fix: records on a phone; between 600 and 896 px, a visible edge cue and the difference placed before the secondary columns. Still **blocking**. Q has the same clean cut at 960. |
| 5 | Stands as written | "3 days" under the pointer still outweighs "24 hours" chosen, in both themes. Important. |
| 8 | Stands as written | At 1440 × 900, R still shows 5 groups and a cut sixth, and Save is below the fold. Important. |
| 9 | Stands as written | At 768 and 960 R still shows records where P fits five or more columns. Important. |
| 15 | Stands as written | At 390 "24 hours" still wears the bracket above "A year"; in the article the mark is still a small "(" in the margin. The alignment of the group is corrected, but I had not listed that fault. Minor. |
| 17 | Stands as written | The disabled and read-only forms are the same as before. Important. |

## New findings

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 19 | **Q: in the narrow runs table the headings name the wrong values.** The title moved to its own line, but its heading kept its column, so every later heading is one place off. A person reads a commit as a merge and a duration as a start time. Fix: take "Merge" out of the heading row and give it its own line, as the benchmark does with "Measure". | blocking | composition | `table-dashboard-390`, `table-dashboard-768` | At 768: `0aa66843` stands under "Merge", 17:51 under "Commit", 8 min under "Started", the bar under "Time". The old copy had it too at 390, and I missed it. | seen | A narrow render where each heading stands over its own values |
| 20 | **Q: chosen and hovered rows share one fill, and the chosen row differs by page.** Two neighbouring rows look alike but for a dot or a thin line. The application fills the chosen row; settings does not. Fix: the fill for one of the two states only, and the same rule in every list. | minor | execution | `m/desk.png`, `m/qq.png`, `m/set.png` | `border.control` (chosen) and `border.control.hover` (hovered) have the same fill in both themes. "Keyboards" in settings has a dot and no fill. | seen and measured | A written reason for two rules, and people telling the rows apart |
| 21 | **P: between phone and desktop, the most important column gets the least room.** Run titles are squeezed to about 110 px and take up to six lines, while commit, start and time keep their full width. Fix: give the title its own line, as Q does, with correct headings. | important | composition | `table-dashboard-768` | About 5 runs fit in the 819 px shown; Q shows 8 and part of a ninth. | seen | A 768 px render with titles in two lines |

## Verdict by theme
No winner changes. One row changes its words:

| Theme | Before | After | The fact that changed it |
| --- | --- | --- | --- |
| Grid and layout | P, with R's tables on phones | P, with R's tables **below 896 px, until P has a cue and a better order of columns** | At 768 P's benchmark ends after "monadOS" and its runs end before the verdict. I had not looked at the tables at that width. |

"Edges and states" stays with P. Q's new fill makes its rows easier to find, but hover uses the same fill.

## Verdict by case
No winner changes. Two rows widen:

| Case | Before | After | The fact that changed it |
| --- | --- | --- | --- |
| Benchmark | P wide, R on a phone | P wide, R **below 896 px** | At 768 only R shows the difference and the share of one disk whole. |
| Dashboard | P on a desktop, narrowly; R on a phone | P on a desktop, narrowly; R **below 896 px** | At 768 P loses "What it says" and "More". |

I did not look at widths between 768 and 896 px, so the exact point of change is inferred.

## Mixture
The parts stay the same. One changes its limit:

| Part | Before | After | The fact that changed it |
| --- | --- | --- | --- |
| Tables in narrow pages | R's labelled records below about 600 px | R's records below about 600 px. **From 600 to 896 px, a true table with the title on its own line, as in Q, headings that match, the difference before the secondary columns, and a visible cue at the cut.** | At 768 P hides the result, R loses the comparison, and Q's title line is the best use of the width once its headings are right. |

No render shows that middle form yet, so it must be made and seen before it is signed. It collides with one thing: a title on its own line and R's record look alike, so the change at 600 px must not alter the order of the values.
````

## F, brief, the second critic

````text
You are asked for a blind verdict. Three sets of rules for space and shape, K, M and T, drive the same example pages. Colours, typefaces, icons and content are the same in all three and are not judged. The pages are fictitious examples made only to compare rules: judge the rules they show, not the components. One of the three may be a solution somebody already uses. You are not told, do not look for it and do not guess.

The owner is not convinced of the rules of space and shape of their design system, and wants an independent verdict before changing them. The measure is the tasks, not any rule in force.

What you may open, and nothing else:
- `<blind>/img/`: the renders. Each image holds K, M and T side by side, always in that order. `<case>-1440.png` and `<case>-390.png` show each case as it opens, at a window of 1440 or 390 px in the light theme (1440 is shown at 58%, 390 at 100%); `*-2560.png` a very wide window at 33%; `layer-<case>-<state>-<theme>.png` a state with menus, dialogs or held controls, 1440 × 900 at 58%; `layer-<case>-<state>-390.png` the same on a phone at 100%; `table-<case>-<width>.png` a narrow window that starts at the main table.
- `<blind>/states.txt`: the number and the name of each state of each case.
- `<blind>/look <case> <state> <K|M|T> <width> <light|dark> <size> <out.png> [full]`: opens any page in a browser and writes the image. Widths: 320, 390, 768, 960, 1024, 1280, 1440, 1920, 2560. Size is `1`, or `text` for the text alone at 200%, or `2` for the zoom of the whole page at 200%, which halves the room of the layout. With `full` it takes the whole page, without it the window. The path of the image must be absolute: write your images in `<blind>/yours/`. It is quick, runs one at a time, and has its own limits of time and memory: use it freely, and cut tiles at 1:1 where a line or a corner matters.
- `<blind>/bar/`: the bar. `crit.md`, `craft.md` and `principles-19-21.md`, read whole after your first look. They are copies with two sections of the craft left out, those on space and on shape, so that no rule in force reaches you.

Do not open the repository, its `.ai-docs/`, its tokens, its ADRs, its reports, its git history, the source of the pages, the text of the script `look`, or any other folder of the machine. This wins over what your own definition says to read: there is no `topics/design.md`, no brief and no rationale in this run, on purpose. If you open one by mistake, say so. Launch nothing that may not end; no long test.

The seven cases: landing; article and documentation (`article`); benchmark; dashboard; settings; desktop application (`desktop`); form with errors (`form`). Menus and dialogs are in the layers, and `controls` holds every state of every control.
The five themes: grid and layout; shapes and corners; edges and states; spacing and density; elevation and depth.

The question: find what is wrong with each, with evidence anyone can rerun, and then judge.
- For each case and for each theme: which solution makes a person find and do first what they need, and why. Keep the fact that is seen or measured apart from taste.
- Where each one breaks: narrow and very wide windows, large text, states, several layers open at once.
- What each has that one would recognise, and whether that character helps or hinders.
- A different solution may win each theme, or a mixture: say which, and whether it holds together as one system. If none is enough, say so.

Return, in English: first what your definition asks (first line, tools, first look, the table of findings, character, runner-up, right as it is), then these three:
1. `Verdict by theme`: a table of the five themes, with the winner, the fact that decides, how sure you are, and what of the winner must still change.
2. `Verdict by case`: a table of the seven cases, plus menus and dialogs, with the winner and the fact that decides.
3. `Mixture`: the one you would sign, if any, and where its parts collide.
Name every solution K, M or T. In the table of findings say which solution each finding is about, and for a blocking one the page, the state, the theme and the window where it is seen.
````

## F, reply

````text
**First line.** I was given the renders of K, M and T, the list of states, the tool `look`, and three bar files (`crit.md`, `craft.md`, `principles-19-21.md`), which I read after my first look. I was not given a brief, a rationale, level references, `agency.md`, `CLAUDE.md`, `topics/design.md`, the `/revisiona` checklist, or the two craft sections that were left out. Nothing told me what to conclude. The git status in my session showed the file names of an earlier report on this subject. I opened none of them, nor anything else outside the allowed list.

**Tools.** Read, Bash, WebSearch (not used), SubagentHandback.

**How far the evidence goes.**
- Everything is a still image: no keyboard, real scrolling, touch, forced colours or screen reader was tried.
- `dark` was seen on menus, dialogs, held controls and the controls page, not on every whole page.
- Contrast values are APCA Lc, computed from the pixels with constants I wrote from memory. Use them to compare the solutions, not as proof of compliance.
- My renders are in `<blind>/yours/`. "Rerun" below means `look <case> <state> <solution> <width> <theme> <size> <out> [full]`.

## First look

- **K** says "a precise instrument, drawn with lines", to a technical operator. What sets it apart is a small bracket that marks what is chosen, and a multiple contour around whatever floats.
- **M** says "a typeset sheet hung on an axis", to a reader. What sets it apart is right-aligned names against left-aligned content, square corners, a violet dot, and a page that disappears around an open layer.
- **T** says "a compact, familiar product tool", to someone who works in it all day. Outlined cards, underlines and soft shadows: the quickest to use, and the least its own.

## Findings

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **M**: an open layer removes the page content it touches, not only what it covers. People lose what they are acting on. A row's menu removes "Delete the logs", "Choose none" and the table header. The "Kind" filter removes the first disks it filters. The menu of the comparison window empties that window. **Fix:** paint the layer over intact content; never hide what it does not cover. | blocking | concept | `dashboard` 3, `form` 1, `desktop` 1, `dashboard` 1; light and dark; 1440 and 390 | `layer-dashboard-3-light.png`, `layer-form-1-light.png`, `layer-desktop-1-light.png`. In `layer-dashboard-1-dark.png` the rows beside the dialog are blank between their rules. | seen | a real build where the content stays visible |
| 2 | **M**: the chosen segment is almost unmarked, and the mark is lost when disabled. At rest it is one slightly darker 1 px edge. In error it is a 1 px red edge. Disabled, "Its cable" and "Anywhere" look identical, so the value in force cannot be read. **Fix:** a thick mark that stays in every state, as K and T have. | blocking | execution | `settings` 0, "Who gets an answer", light, 1440; also `dashboard` 0 and `form` 0 | my 1:1 cuts `c1.png`, `c2.png`, `a3.png` | seen | a visible difference between the two disabled segments |
| 3 | **T**: wide tables are cut exactly between two columns, so nothing says more follows. At 768 the table seems to end at "monadOS": "Every run", "Against Plain NixOS" and "Share of one disk" are missing. That hides the page's answer. At 390 it seems to end at "One NVMe". **Fix:** always cut through a column, add an edge mark, and move "Against Plain NixOS" next to the name. | important | composition | `benchmark` 0, light, 768 and 390 | `table-benchmark-768.png`, `table-benchmark-390.png` | seen; how many people would miss it is inferred | a scroll bar or edge mark always visible on real devices |
| 4 | **K**: when a table becomes records, its header goes, and with it sorting and "select all". Comparing down a column is lost too. **Fix:** a bar above the records with "select all" and "Sort by". Keep columns for tables made to compare. | important | composition | `dashboard` 0 at 390 and 768; `benchmark` 0 at 768, 390 and at 1440 with `text` | `table-dashboard-390.png`, `table-dashboard-768.png`, `s2.png`. The first record follows the bulk actions directly. Dashboard height at 390: K 11,980 px, T 8,393 px, M 8,283 px. | seen, measured | a sort control elsewhere on the page |
| 5 | **M**: the axis spends width the content needs. At 1440 the benchmark table cuts "Against Plain NixOS" and hides "Share of one disk", while about 300 px stand empty left of the row names. **Fix:** tables leave the axis and use the full width. | important | concept | `benchmark` 0, light, 1440 | `benchmark-1440.png`. K and T show all eight columns at the same width. | seen, measured | a render at 1440 with all eight columns |
| 6 | **M**: pages are 23 to 48% longer than T's at 1440, so the same task takes more scrolling. **Fix:** return to the K or T row rhythm, and put short fields side by side. | important | composition | all six scrolling cases, light, 1440, `full` | Heights in px, M / T: landing 5324/4250, article 9392/7611, benchmark 6228/4306, dashboard 6111/4126, settings 6743/4601, form 5511/4357. K stays within about 5% of T. | measured | a rerun with other heights |
| 7 | **T**: the dark veil is too weak, and the shadow cannot be seen on black. The page behind a dialog still competes with it. Overlapping windows share the page colour and are held apart by one thin line. **Fix:** K's stronger veil, plus a contour that needs no shadow. | important | execution | `dashboard` 1, `settings` 2, `desktop` 1, dark, 1440 | Strongest text behind the veil: T about Lc −52, K about Lc −10. `a1.png`, `layer-dashboard-1-dark.png` | measured, seen | a dark render where the shadow shows |
| 8 | **T**: at 200% zoom the pinned first column runs into the next headers. "Merge" prints over the arrow and "Started", and the times are clipped. **Fix:** an opaque pinned column with its own edge, unpinned when it takes more than a third of the width. | important | execution | `dashboard` 3, light, 1280, size 2 | `b6.png` | seen | a rerun without the overlap |
| 9 | **T**: controls on the phone dashboard and in the desktop application are 36 px high, against 44 px in K and M. T itself uses 44 px on its other phone pages, so targets shrink where actions are densest. **Fix:** compact height only for a fine pointer; 44 px on touch. | important | execution | `dashboard` 0, `dashboard` 2 and `desktop` 0, light, 390 | `dashboard-390.png`: "Start a run" is about 36 px in T, 44 px in K | measured on the image | a touch rule that raises the height |
| 10 | **K, M, T**: at 200% zoom long menus are cut on a clean edge. In K and M the cut falls on the separator, so the menu seems complete. "Delete the logs" is hidden in all three. **Fix:** cut through half an entry, or add a "more" edge. | important | execution | `dashboard` 3, light, 1280, size 2 | `b6.png` | seen | a visible scroll cue in the running page |
| 11 | **K, M, T**: in the keyboards table at 390 the field is about 110 px wide. It shows "Logitech E", and its error runs over eight or nine short lines. The person cannot see the value to correct. **Fix:** a table with fields becomes full-width stacked fields on a phone, with the error across the row. | important | composition | `settings` 0, light, 390, `full` | `d4.png` | seen | a rerun with a full-width field |
| 12 | **T**: narrow run tables crush the title, which is what people look for, into five to seven lines of about 110 px. **Fix:** the title on its own line above the row, as M does, or K's records. | important | composition | `dashboard` 0, light, 390 and 768 | `table-dashboard-390.png`, `table-dashboard-768.png` | seen | a wider title column |
| 13 | **M**: at 320 the "Choose a disk" dialog clips its close button and focus ring on the right. **Fix:** keep the button inside the padding. | important | execution | `form` 3, light, 320 | `a7.png` | seen | a rerun with the button whole |
| 14 | **K**: the desktop application stacks its two lists in one column at 1440, so only five categories show whole, and four at 1024. "Save" is below the edge. **Fix:** lists side by side from 1024, as in T. | important | composition | `desktop` 0, light, 1440 and 1024 | `desktop-1440.png`, `s7.png`. Whole token rows at 1440: T 16, K 6, M 6. Only T shows "Save". | measured | another count |
| 15 | **K**: a disabled button loses its whole edge and looks like a paler quiet button: "Apply" beside "Discard". **Fix:** M's dashed edge. | important | execution | `settings` 0, light, 1440 and 390; `controls` 0 | `settings-390.png`, `controls-1440.png` | seen | a test where people tell the two apart |
| 16 | **T**: the bottom line means two things. Thin is "disabled", thick is "chosen", and both sit side by side on "Its cable / Anywhere". **Fix:** dashed edge for disabled; keep the bottom line for chosen. | minor | concept | `settings` 0, `controls` 0, light, 1440 | `c1.png` | seen | – |
| 17 | **T**: the form is the familiar one. Every group is an outlined rounded card, with shadows and underlines. With another name it would hold the same. Inside a card, frames and table rules add up. **Fix:** cards only for objects that repeat or act alone; rules for the rest. | important | concept | `dashboard` 0, `form` 0, light | `dashboard-1440.png`; "Default design" in `crit.md` | a judgment, not a measure | a brief that asks for the familiar form |
| 18 | **K**: the multiple contour is heavy when layers pile up. Three nested contours sit beside table rules and the focus ring, and take about 10 px on each side of a phone dialog. **Fix:** full contour on the top layer only, one line on those below. | minor | execution | `desktop` 1, light and dark, 1440 and 390 | `a1.png`, `a2.png`, `layer-desktop-1-390.png` | seen | – |
| 19 | **K**: the light veil turns the black opening screen grey, with white text still floating in it. **Fix:** a veil that darkens a dark area. | minor | execution | `landing` 1, light, 1440 | `layer-landing-1-light.png` | seen | – |
| 20 | **K**: the narrow name column at 1024 breaks names into up to four lines, such as "4 KiB / writes, / each / synced". **Fix:** a minimum width for the name column. | minor | composition | `benchmark` 0, light, 1024 | `s5.png` | seen | – |
| 21 | **T and K**: small breaks in the family of corners. In T the focus ring inside menus is square while the menu and buttons are round. In K code boxes are square while the rest is round. **Fix:** one rule for inner corners. | minor | execution | `dashboard` 3; `landing` 0; `settings` 2 | `layer-dashboard-3-light.png`, `landing-1440.png` | seen | a stated reason |
| 22 | **M**: the page index loses its hierarchy. Options and chapters stand at the same level, and at 1440 it sits above the text instead of beside it. **Fix:** indent, and keep it at the side. | minor | composition | `article` 0, light, 390 and 1440 | `article-390.png`, `article-1440.png` | seen | – |

## Character

- **K:** the bracket. It is one form for "you are here" in navigation, tabs, segments and lists, and it still reads in error, disabled and dark. It helps the task and must survive. The contour around layers is the second sign: it helps in dark and is noisy when stacked.
- **M:** the axis. It gives the strongest page image and reads well on short facts (name, number, sentence). It hinders in tables, forms and tools. The violet dot is easy to see, but it is also the mark beside the benchmark figures, so it means two things.
- **T:** compactness. It is a working quality more than a sign. Its look would not be recognised.

## Runner-up

- **For K as the whole system, the strongest case against my mixture:**
  - It is the only one with both a sign of its own and layers that hold in both themes.
  - It keeps every value of a table visible at 390.
  - At 1440 its pages are about as long as T's.
  - Its main faults (14, 4, 15) are local and repairable. T's lack of identity is not repaired by moving a value.
  - If the owner wants one hand and few exceptions, K repaired is a sound choice.
- **For M:** at 768 its name-above-the-row table is the best of the three for comparing. The name stays whole, the numbers stay in columns, and the cut column shows that more follows.

## Right as it is

- **K, M, T:** focus on buttons, fields and choices is a clear second contour in light and dark.
- **K, M, T:** at 320, and with text at 200%, the parts I looked at reflow with no text over text. The exception is finding 8, at 200% zoom.
- **K, T:** at 2560 the content stays bounded and lines do not stretch.
- **M:** the dashed disabled edge is the clearest "not now" of the three.
- **M:** every button has an edge, so "Discard" and "Clear the filters" are plainly buttons.
- **K, M, T:** each error has an icon and words, never colour alone.
- **K:** in error, the red edge holds the whole group and the bracket still shows the answer given.

## Verdict by theme

| Theme | Winner | The fact that decides | How sure | What must still change |
| --- | --- | --- | --- | --- |
| Grid and layout | **T** | At 1440 it shows all eight benchmark columns, and three desktop panels plus the inspector with "Save". M cuts the table beside 300 px of blank; K stacks its lists. | high from 1024 up; low below | Narrow tables (3, 8, 12): T loses there to K and M |
| Shapes and corners | **K**, narrowly over T | The bracket is the only form that is both its own and useful. The corners of K and T are nearly the same. | medium; partly taste | Square code boxes (21) |
| Edges and states | **K**, narrowly over T | "Chosen" survives rest, error and disabled, and nothing else uses its form. T gives the bottom line two meanings; M loses the state. | medium | Disabled takes M's dashed edge (15) |
| Spacing and density | **T** | 16 whole token rows against 6 and 6 at 1440 × 900; shortest or nearly shortest page in every case | high | 44 px on touch (9) |
| Elevation and depth | **K** | In dark, text behind the dialog falls to about Lc −10, against −52 in T. The contour needs no shadow. M removes the page. | high against M and in dark; medium in light, where T's shadow separates stacked windows more calmly | One contour per stack (18); the veil on dark areas (19) |

## Verdict by case

| Case | Winner | The fact that decides |
| --- | --- | --- |
| Landing | **T** | At 1440 × 900 the promise, both actions and the measured proof stand side by side, and the next section already shows. K shows them stacked, and M needs five title lines. At 390 the three are nearly equal. |
| Article | **T**, just over K | The side index keeps long option names on one line, where K breaks four of them. M pushes the first paragraph below the index. |
| Benchmark | **T** from 1024 up; none below | All columns on one line at 1440. Narrower, T hides the answer without a sign, K shows everything but breaks comparison, and M compares best but cuts columns. |
| Dashboard | **T** on wide windows; **K** on the phone | T has the shortest page (4,126 px) and keeps the four figures in one row at 1024. On the phone K gives whole titles and every action without sideways scrolling, but lacks sorting. |
| Settings | **K** | The control stays beside its name with text at 200%, where T drops it below: 10,288 px against 12,253. M loses the disabled choice. |
| Desktop application | **T**, clearly | 16 rows against 6, both lists whole, and "Save" in view |
| Form with errors | **T**, narrowly over K | Four disks repeat the same field names, and the card ties each error to its disk. K does it with a rule and is slightly shorter. My least sure verdict. |
| Menus and dialogs | **K** | The layer is clear in both themes and the context stays. T is equal or calmer in light and weak in dark. M fails (1). |

## Mixture

None of the three is enough alone. I would sign this one: **T for grid and density, K for marks, states and layers, and two pieces of M.**

1. **From T:** the page grid, panels side by side, the row rhythm, and the compact height for a fine pointer only. Cards only where an object repeats or acts alone, such as the disks; rules elsewhere, as K does on the dashboard.
2. **From K:** the bracket as the only mark of "chosen", the error edge around the whole group, the strong veil, and the contour on layers. The control stays beside its setting.
3. **From M:** the dashed edge for disabled, and the name above the row in narrow tables made to compare.
4. **Narrow tables, two kinds:** to compare, M's form with a visibly cut column and the difference placed first. To act on, K's records with "select all" and "Sort by" above.

It holds as one system if a single idea governs it: **lines carry structure and state, and surface and shadow never carry meaning alone.** M's axis does not enter, because it competes with T's grid for the same width.

**Where the parts collide**
- **Bracket and dense rows.** T separates rows of about 37 px with a rule on each, and the bracket's hooks would touch it. Drop the rules in navigation lists, as K does, or shorten the hooks.
- **Contour and tight gaps.** K's contour takes about 10 px a side, T's gaps between buttons are about 8 px, and card outlines run close by. Use the full contour on the top layer only, and one line below.
- **Card, table and contour.** A table in a card in a dialog makes three frames. Allow one frame per level.
- **Dashed edge and records.** Where many rows are disabled, dashes become noise. Use them on buttons and fields, not on whole rows.
- **Two heights.** 36 px and 44 px need one rule based on the pointer. T today changes by page.

This mixture has not been rendered, so it is a reasoned proposal, not a seen result. Before changing any rule, render it on five pages:
- `desktop` 1 in dark
- `dashboard` at 390
- `benchmark` at 768
- `settings` with text at 200%
- `form` 3 at 320

Compare each one beside K and T. If the bracket or the contour does not survive T's density there, the fallback I would sign is K repaired on findings 4, 14 and 15.
````
