<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Experience of the seven cases of space and shape, 2026-12-25

**Fictitious examples, made only to compare rules. Not the design of any product or component: every real design starts from its own problem.**

- Skill: `/ux-progetta`
- Commit: `debb0a9b`, read in the worktree `space-and-shape-cases`
- Sources of the pages: `2026-12-25-space-and-shape-cases/source/`; how to build and open them is in its `README.md`

## Summary

Seven pages of real work on which to judge the rules of space and shape: a landing page, a technical article with its reference, a benchmark page, a dashboard, a settings panel, a desktop application and a long form with menus and dialogs. Each is one semantic HTML, the same for every solution: colour, type, icons and behaviour are fixed, and grid, space, density, corners, borders, states and elevation are left open, as named hooks. They were chosen because they are hard, and they decide nothing about any future product.

Level: normal, because nothing here reaches a deployment, a token or a component.

## Goals

The people of each case are assumed: no research with people stands behind them.

| Case | Who uses it, and the task | What they must find and do | Why it is hard | Themes |
| --- | --- | --- | --- | --- |
| Landing page, `landing.html` | A person who runs Linux and has two minutes: decide whether monadOS is worth an evening | Say what it is after the first screen; find three measures and three costs; compare the two roles; get the command | A title of 16 words; one dark screen inside a light page; claims of two sizes side by side; a table of words; a footer of 18 links; questions that open | 1, 4, 2, 5 |
| Article and reference, `article.html` | A person who runs a server at home: understand what happens when a disk dies, then declare the disks | Follow the text; go to one option from the index and come back; copy a block of code | A title of 23 words; an index of 18 entries, 11 of them names such as `monad.disks.server.disks.*.device`; a table of 5 columns of prose; code of 106 characters a line; notes | 1, 4 |
| Benchmark page, `benchmark.html` | An engineer who doubts the numbers: check one difference in the layout they own | Choose one layout of six; read 11 measures with their runs; tell a gain, a loss and what is not clear | A table of 8 columns and 11 rows with a drawing in each; six tabs with long names; three claims; an empty search | 1, 4, 3 |
| Dashboard, `dashboard.html` | Who keeps the pipeline green, ten times a day: find why a run is red and retry it | See whether something is red now; filter; choose rows and act on them; retry one run | Five filters and a button in a row; tiles of three sizes; two charts and two tables; 20 rows, each with a check, a link and one or two actions; four views, from full to error | 4, 3, 1, 5 |
| Settings, `settings.html` | The person of one machine, twice a month: change two things and be sure of what changed | Find a setting among 27; see which cannot change and why; correct the name of a keyboard; review and apply | The most controls in one view; chosen and disabled; read only; a field in error inside a table; a list inside a setting; an action that cannot be undone | 3, 4, 1 |
| Desktop application, `desktop.html` | A designer who keeps the tokens, all day: compare two tokens and change one | Go through a tree and a list of 32 rows by keyboard; read the token; edit it in the inspector; keep two windows open over the work | Six regions in one window, down to 960 × 600; two windows over one another and a menu over both; rows with colours beside text; an empty inspector | 5, 4, 1, 3 |
| Form, `form.html` | Who adds a server, once a year and with care: describe four disks without losing data | Answer 38 fields; choose a disk in a dialog; correct seven answers; know that nothing is erased yet | Four repeated records; errors on a field, on a read-only field and on a choice; a menu inside a dialog; a menu that opens another; everything disabled while it sends | 3, 4, 5, 1 |

The themes: 1 grid and layout, 2 shape and corners, 3 borders and states, 4 spacing and density, 5 elevation and depth. Every case shows theme 2, because every case has buttons and fields; the landing page, the settings and the dialogs show it at the most different sizes, from a tick of 18 px to a screen of 1440.

A task is done when the person has done all of the third column without help. Which solution makes that quicker is not measured here: it needs people.

**Questions asked, and their answers.** One, on the icons, whose licence does not let them enter the repository. Decided by the manager session on the user's delegation: only what the licence allows enters the repository, and a script builds the complete copy outside it. The seven cases and their structure were approved in the same way.

## Non-goals

- No design of monadOS, of its site or of a tool for Armorer: no flow, text or structure here is a proposal.
- No choice among solutions, and no judgement on the rules of today: other sessions build, measure and criticise them.
- No token, style, document of the foundations or decision changes.

## Structure

One page is built in three layers, so that one variable changes at a time:

| Layer | What it holds | Who decides it |
| --- | --- | --- |
| Content | `cases/*.html`: structure, words, names and states, in the markup | fixed, this work |
| Fixed | `fixed/`: the colour roles, type, icons, the inside of the charts and the behaviour of menus, dialogs, windows and views | fixed, from the system of today |
| Solution | grid, space, corners, edges and elevation | open: each solution writes its own sheet on the same hooks |

The hooks, by family:

- Page: `.page`, `.top`, `.opening`, `.part` with `.part-head` and `.part-body`, `.foot`, `.stage` for the dark first screen.
- Content: `.text`, `.wide`, `.aside`, `.units` and `.unit` for the claims, `.tiles` and `.tile` in three sizes, `.beside` for an index next to its panel, `.facts`, `.steps`, `.code`, `.fold`, `.table-wrap`.
- Form: `.group`, `.fields`, `.field` in three widths, `.pair`, `.choice`, `.entries` and `.entry`, `.settings` and `.setting`, `.help`, `.error`.
- Controls: `.btn`, `.in`, `.select`, `.area`, `.search`, `.tick`, `.ring`, `.switch`, `.seg`, `.tabs`, `.row`, `.item`, `.tag`.
- Application: `.app` with its bar, tree, list, main, inspector and status, and `.window`.
- Covers: `.menu`, `.popover`, `.tip`, `.dialog`, `.veil`, each with its level in `data-layer`.

`--edge` and `--mark` carry the colour of an edge and of a mark in its state now: a solution chooses how thick, how many and of what shape. It gives another role of the palette only to hover, quiet buttons and the ground of what covers, as "To decide and sign-off" says.

## Flows

The wireframes give each hook the same outline and the same gap of 8 px. They show the structure and carry no solution.

| Case | The path | The branches, as views of the page | Wireframe |
| --- | --- | --- | --- |
| Landing page | title, start time, measures, folder, roles, costs, install, questions | the dialog that gives the command | `landing.png` |
| Article | lead, index, text, table, code, reference, notes | none: it is read | `article.png` |
| Benchmark | claims, filters, layout, table, chart, losses | a search with no result | `benchmark.png` |
| Dashboard | now, tiles, charts, table, choose, act | loading, empty, the source does not answer | `dashboard.png`, `dashboard-empty-tablet.png` |
| Settings | find, change, correct, review, apply | saved, found, nothing found | `settings.png`, `settings-review-dark.png`, `settings-at-the-pointer.png` |
| Desktop | set, token, value, inspector, save | a wrong value, nothing chosen, no match | `desktop.png`, `desktop-small-window.png` |
| Form | machine, disks, copies, network, confirm | seven errors, empty, sending, done | `form.png`, `form-narrow.png` |

![The desktop application, two windows and a menu](2026-12-25-space-and-shape-cases/desktop.png)

![The form, a list of choices over a dialog](2026-12-25-space-and-shape-cases/form.png)

## Screens

No screen at full fidelity is kept here: a screen needs a solution, and the solutions belong to the comparison. Each page takes `theme`, `view` and `open` in its address, so that any screen can be made again.

Sizes to look at: 320 as the floor, 390 × 844, 768 × 1024, 1024 × 768, 1280 × 800, 1440 × 900, 1920 × 1080, 2560 × 1440, and 960 × 600 for the desktop window.

The content that breaks a layout is there from the start: a commit title of 78 characters, a disk path of 56, an option name of 33 with no space, 32 rows in a list, seven errors at once.

**What bounds the judgement on density.** The text stays at 18 px on a line of 28, as today. A dense solution can only take away the space around the text; it cannot show what a smaller text would give. A dense interface of 13 or 14 px text is outside what these pages can prove.

## Keyboard and focus

`walk.mjs` opens every layer with Return, looks for the focus inside it, moves with an arrow, closes it with Escape, and checks that the focus is back; then it follows Tab through each view, opens each context menu at the pointer and holds each named part. It passes on the eight pages, with no solution on them. The longest path is 92 stops, on the dashboard.

- Menus, lists, tabs and the tree move with the arrows; a list of choices opens on what is chosen.
- A window takes the focus when it opens; Escape closes the one that has it and leaves the menu above it first.
- An action that waits for a correction stays reachable, with its reason in a tip.

## Motion and feedback

None is decided. A menu and a dialog appear at once in every solution, so that the comparison is of depth and not of motion. What an action shows is in the markup: `aria-busy` while it sends, a notice when it ends or fails.

## Prototype

From `source/`: `python3 build.py` writes the pages, then open `cases/<case>.html`.

- `?wire` shows the structure alone.
- `?view=errors&theme=dark` chooses the view and the theme.
- `?open=find-disk,find-kind` opens a dialog, then the list over it; `&at=pointer` opens a menu where the pointer is.
- `?force=hover:row` holds a part in a state, among the others of its page; the names of the parts are in `data-hold` of each page.

`controls.html` is no case: it holds every control in every state, for who measures them. The icons of controls are outside the repository; without them a button of an icon alone shows its word.

## Heuristics and walkthrough

Each page was looked at while it was written, with no solution or under a first draft of one, and walked by the keyboard. What failed, and what changed:

| Seen | Changed |
| --- | --- |
| The menu of a disk opened without the focus: it looked for it in the menu that was still closed inside | A menu looks only among its own items |
| A list opened over a dialog stood where the dialog had not arrived yet | The place is written again once the layer below is drawn |
| A disabled list was fainter than every other disabled control: the browser lowers its opacity | Opacity fixed at 1 |
| A native list had no sign that it opens | The sign of the set is drawn over it |
| A small heading came out larger than a large one: the browser sizes `h2` by itself | Headings take their size from their class alone |
| The contrast in the desktop case was a ratio of WCAG 2, which the system does not use | Lc, from the formula of the system, run once by `source/lc.go` |
| Four sentences of the article said more than the module does | Cut to what the module says |

The ten usability heuristics were not read at their origin, so no judgement here rests on them.

## Requests to the system

None. A need that shows while the solutions are compared goes to the report of the comparison.

## Tests

| What | How | Where it runs |
| --- | --- | --- |
| The pages are those of their sources | `python3 build.py --check` | here |
| Names that point at nothing, controls with no name, headings that skip, a space, edge or corner in the fixed layer | `python3 check.py` | here |
| Each layer by the keyboard, and Tab through each view | `node walk.mjs <headless Chrome>` | here |
| Whether a person ends a task sooner with one solution | a study with people | not done |

## Plan

None, by decision of the manager session on the user's delegation: these pages are not built into anything.

## To decide and sign-off

| Question | Recommendation | Answer |
| --- | --- | --- |
| Do unchanged colours hold the role of each part too, or the values alone? Hover, quiet buttons and the ground of what covers belong to themes 3 and 5 | The values alone: a solution may give those parts another role of the palette | The values alone, with two conditions: each changed role is declared, before and after, and no other role moves, of text, errors, data or links. Decided by the manager session on the user's delegation. It is our reading of the words of the user, “Mantieni invariati colori, tipografia, iconografia e contenuti”, and the user can correct it |
| Do the icons enter the repository? | Only what the licence allows; the complete copy is built outside | Yes. Decided by the manager session on the user's delegation |
| Are the seven cases and their structure right? | Yes | Signed. Decided by the manager session on the user's delegation |
| Is there a plan to build them? | No | No. Decided by the manager session on the user's delegation |

## Independent critique

- Level: normal, because nothing here reaches a deployment, a token or a component.
- Critic: `.claude/agents/critic-visivo.md`, for what is seen.
- Count: 11 findings, the fifth split in two: 10 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 202595 tokens, 3 minutes.
- The renders it judged were made again after the fixes, so what it names in them may have changed. The paths of the machine are cut to the repository, and nothing else in the texts below.

### Brief

> You judge the seven cases that a design team will use to compare rules of space and shape of a design system called Armorer. Find what is wrong. Each finding with evidence anyone can rerun.
>
> The request, as the user gave it (translated from Italian): "I want to see the foundations applied to real cases: product landing page, technical article and documentation, benchmark page, dashboard with tables and charts, settings panel, desktop application, complex forms, context menus and dialogs. Produce comparable visual HTML prototypes, using realistic content, in light and dark mode, at several sizes. Compare the current solution with at least two really different alternatives. Keep colours, type, icons and content unchanged, so that single design variables can be judged." The five themes to judge with them: 1 grid and layout (columns, room for titles, use of the space, responsive jumps); 2 shape and corners; 3 borders and interaction states (hover, focus, pressed, selected, disabled, and the noise of many controls at once); 4 spacing and density (distances under 14 px, dense interfaces, grouping); 5 elevation and depth (menus, popovers, dialogs, windows over one another). The coordinator added: each case is chosen because it causes difficulty; each is one semantic HTML with hooks and with no decision on grid, space, density, corners, borders, states or elevation; they are fictitious examples and must not describe a final design; no invented lorem text, no personal data, no real serial, machine name or address.
>
> What you judge is the cases, not a solution: the wireframes use one gap of 8 px and one outline on each hook only to show the structure, and are never compared with a solution. Do the seven cases do what was asked, no less and no more? Would a rule that is bad for one of the five themes be seen to fail on them? Is anything in them unfair to one kind of solution, unrealistic, wrong, or missing?
>
> Work in this order.
> 1. First look, before any other file: the renders in armorer/.ai-docs/reports/ux/2026-12-25-space-and-shape-cases/ : landing.png, article.png, benchmark.png, settings.png (1440 wide, first 1800 px), dashboard.png (1440 wide, first 2200 px), desktop.png and form.png (1440 x 900, layers open), settings-review-dark.png (1440 x 900), desktop-small-window.png (960 x 600), dashboard-empty-tablet.png (768 x 1024), form-narrow.png (390 x 844). They are at their size of use, 1 image pixel for 1 CSS pixel.
> 2. Then the rationale of the author: rationale.md
> 3. Then armorer/CLAUDE.md and, beside it, .ai-docs/crit.md, .ai-docs/craft.md, and principles 19 to 21 of .ai-docs/principles.md.
> 4. Then the sources in the folder source/ beside the renders: README.md, pages/*.html, cases/*.html, fixed/*.css, fixed/case.js. Check contents against monados/docs/options.md, monados/docs/benchmarks/ and armorer/tokens/ in the same worktree.
>
> You may run python3 check.py and python3 build.py --check in source/. Do not use WebFetch, run no long test, open no browser, write nothing in the working tree, and start no other agent. Do not read ../assets/ nor anything named apca-w3 or SAPC-APCA.
>
> Reply in English with a numbered list of findings, most serious first, at most 12. For each: gravity (blocking, important or minor), what is wrong, the evidence (file and line, or render and place, or a command with its output), and the smallest fix. Then one short paragraph: which of the five themes the seven cases test worst, and why. Say also what you checked and found right, in one line each, at most 6.

### Reply

> **What I was given:** the 11 renders, the author's rationale (opened only after my first look), CLAUDE.md, crit.md, craft.md, principles 19-21, the sources and the monados/armorer data. I was not given a verdict, any solution (`systems/2026-12-25-space-and-shape-alternatives` does not exist yet), a render without `?wire`, or a browser. Behaviour is therefore read from the code, not run.
>
> **Tools in this run:** Read, Bash, WebSearch (unused), SubagentHandback.
>
> **First look, before the rationale**
> 1. It says: boxed wireframes of one operating-system project, from landing page to token editor.
> 2. It speaks to a design team, not to a user of the product.
> 3. What sets it apart is dense, real-looking content (errors, long names, stacked layers). But no icon but the state signs is visible, and nothing shows what is selected.
>
> S = `armorer/.ai-docs/reports/ux/2026-12-25-space-and-shape-cases/source`
>
> ## Findings
> I found nothing blocking. Findings 1 to 5 should be fixed before any solution is drawn, because each one changes what the comparison can show.
>
> **1. Important: the "fixed" paint already decides part of themes 3 and 5, and favours solutions that draw edges.**
> - **Evidence, hover:** `S/fixed/paint.css:83-85`. Hover changes only `--edge`, for buttons, rows, menu items, tabs and segments. A solution with no border on rows or menu items gets no hover at all from the fixed layer.
> - **Evidence, quiet buttons:** the same selector excludes `.quiet`, and lines 42-45 make its edge transparent. So quiet buttons have no hover. `grep -o 'btn quiet' cases/dashboard.html | wc -l` gives 30, the densest set of controls in the whole work.
> - **Evidence, layers:** `paint.css:125-127` puts every menu, popover, tip, dialog and window on `surface.page`. That is the current rule (`topics/design/space.md`, "What covers"). An alternative that shows depth by a raised surface must break the "fixed" colours to exist, although `surface.raised` is in the palette.
> - **Smallest fix:** keep the colour tokens fixed, but move these three role assignments (hover, quiet, ground of what covers) into each solution. If they stay, say in the README that a solution may reassign roles and never values.
>
> **2. Important: the seven cases cannot be held in hover, focus or pressed, so a bad state rule does not fail on them.**
> - **Evidence:** `grep -c data-force cases/*.html` is 0 in all seven cases; only `controls.html` has it. The query of `fixed/case.js` knows only `theme`, `view` and `open`. Still renders will show the noise of many controls at rest, but never a hovered row beside a selected one, or a focus ring clipped by a scrolling table.
> - **`controls.html` has gaps too:** it is titled "Every control in every state". Its menu items have only rest and disabled (`cases/controls.html:220-224`). Segments have no focus or pressed, and tabs no pressed (`fragments.py`, `sets()`).
> - **Smallest fix:** add `force=<state>:<id>` to the query, with one named target in a dense place of each case: a table row next to a chosen one, a tree row, a menu item, a segment, a field in error. Fill the gaps in `sets()`.
>
> **3. Important: `?open=` shows a dialog about one thing while the page is scrolled to another.**
> - **Evidence, find-disk:** the dialog has `data-subject="disk-3-device"` (`pages/form.html:133`). `openById` takes the first visible opener (`fixed/case.js:79-83`), which is "Choose the disk 0", and scrolls that to the centre. `form.png` shows it: the page behind stands at Disk 0 and Disk 1, and disk 3 is off screen.
> - **Evidence, remove-disk:** its subject is `disk-1` and its text says "Remove the disk 1". The path `disk-more,remove-disk` opens it from disk 0's menu.
> - **Who it hurts:** the current rule, "a dialog takes the place of what it is about", would place the dialog off screen. A centred dialog would look fine.
> - **Smallest fix:** let the opener set the subject, or mark the intended opener (`data-example` on disk 3's Choose and disk 1's More) and prefer it in `openById`.
>
> **4. Important: context menus, which the user named, are almost never shown as context menus.**
> - **Evidence, openers win:** `case.js:84-88` opens at the pointer only when no opener is visible. Settings `keyboard-more`, form `disk-more` and `found-more`, and dashboard `run-more` all have visible "More" buttons, so they always hang from a button. The `data-example` marks in settings and form are never used. Only desktop `view=unchosen&open=token-more` gives a menu at the pointer.
> - **Evidence, one is broken:** `kept-more` in settings has no opener and no `data-example`. It falls to `showTip` with no position. It opens only by right click, since its rows cannot take focus. `walk.mjs` checks only that the layer is visible, so it would pass this.
> - **Smallest fix:** add `at=pointer` to the query, preferring `[data-example]`. Mark one `kept-more` row, and give it a "More" button.
>
> **5. Important: the renders do not show the fixed icons, and a fresh checkout will not either.**
> - **Evidence:** in `form.png`, `settings-review-dark.png` and `desktop.png`, Close is a word; no search glass, chevron or copy icon appears anywhere. `fixed/set.js` holds 14 of the 18 drawings and is ignored by git (`git check-ignore -v fixed/set.js`). The page then silently falls back to words.
> - **What it hides:** square icon-only buttons, a chevron at the end of a field, and icon-to-word gaps. These are the hard spots for corners and for distances under 14 px. Two people can also compare different content without knowing it.
> - **Smallest fix:** render again with the set. Make a missing `set.js` visible, for example as an error under `data-ready`, and write in the README the exact command that recreates it.
>
> **6. Important: a distance under 14 px is fixed, and the check hides it.**
> - **Evidence:** `fixed/marks.css:13-20` sets 0.4444em, 8 px, between icon and word; lines 99-101 set a default 0.5em at the end of a field. `check.py:13` exempts `marks.css`, yet prints "the fixed layer draws no space, edge or corner".
> - **Steelman:** 8 px is the signed `icon.gap` of the icon foundation (`topics/icons.md`, "Distance"), and icons are to stay unchanged. That is defensible, but theme 4 asks about exactly these distances.
> - **Smallest fix:** expose it as a variable with 0.4444em as default, or declare it out of scope in the README. In both cases make the check's sentence true.
>
> **7. Important: the size and place of the windows are written in the case.**
> - **Evidence:** `pages/desktop.html:80,86`, `data-window="42% 34% 36rem 20rem"`. At the 960 px width the author chose to show, the second window ends at 0.42 × 960 + 576 = 979 px, past the edge. At 390 px it ends at 740. `desktop-small-window.png` was taken with no window open, so nobody has seen this.
> - **Why it matters:** the request was for no layout decision in the cases, and "windows over one another" at a small size is theme 5.
> - **Smallest fix:** keep only the order and the wanted overlap in the case and let the solution size and clamp. Add a render at 960 × 600 with both windows and the menu open.
>
> **8. Important: the settings panel describes a workstation that monadOS does not offer, and contradicts the landing page.**
> - **Evidence:** the panel's only error is about "Way in from another machine" on a workstation (`pages/settings.html:41`), and it offers a journal that survives a restart, switched on (line 95). The landing table says a workstation has "None" and "Gone at a restart" (`landing.py`, `ROLES`). In the repository only `monados/roles/server.nix` sets `ssh` and `journal`.
> - **The count is also wrong:** network off with SSH on is an invalid pair, so one of the two must be a pending change. Yet the review lists four others (lines 136-143).
> - **Smallest fix:** make atlas a server in this case, or build the error on a real workstation option. Then make the review list the change that causes it.
>
> **9. Minor: facts that do not agree.**
> - "31 jobs" (`pages/dashboard.html:22,118`), but the page shows 12 and offers "the other 18", which makes 30. `data/pipeline.json` also holds 30.
> - The form's error view says "Disk 3 holds partitions of a monadOS" (`form.html:85`). In that view, disk 3's path is that of disk 2, which `server.py` lists as blank.
> - The file is `hosts/atlas/default.nix` in settings and `host.nix` on the landing page. The repository uses `host.nix`.
> - **Smallest fix:** compute the number of jobs from the data, change the sentence about disk 3, and use `host.nix`.
>
> **10. Minor: switches lie once they are used.**
> - **Evidence:** the word "On" or "Off" is static text (`settings.py`, `switch()`), and the change handler in `case.js:198-206` deals only with tables. Turn a switch off and it still says "On". Anyone judging the selected state live will be misled.
> - **Smallest fix:** update the word on `change`, or drop the word.
>
> ## The theme tested worst
> **Theme 3, borders and interaction states.** The cases hold plenty of controls: 30 quiet buttons and 26 checkboxes in the dashboard, 14 switches in settings. But only rest, selected, disabled and error can be seen in them. Hover, focus and pressed live in a separate specimen, away from the density that makes them fail, and the fixed paint has already answered part of the question (findings 1 and 2). Theme 5 comes next: the layers are rich, but wrong subjects, missing pointer menus and unclamped windows (3, 4, 7) mean the hardest stacks are not yet reproducible. Themes 1 and 4 are well served.
>
> ## Character to keep
> Real, uneven content: the 95-character titles, the option names that wrap in the contents list, the 138 px claim beside 58 px ones, seven errors at once. Do not tidy these.
>
> ## Checked and right
> - `python3 check.py` and `python3 build.py --check` both exit 0; the cases match their sources.
> - The benchmark figures I compared match `docs/benchmarks/`: the whole "Two NVMe, the system" table, the three claims, and the landing measures I looked up.
> - The dashboard counts add up: 26 + 3 + 56 + 2 = 87, and 11 + 5 + 4 = 20 the day before.
> - All the subjects asked for are covered; dialogs and menus sit inside real cases, which is better than a page of their own.
> - Disk names end in EXAMPLE and the SSH key is a dummy; I found no person's name, and `atlas` is no host in the repository (its only host is `vader`).
> - Theme 1 is well stressed: long titles, 5- to 9-column tables, long unbroken paths, a side column, and empty and loading views.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | `fixed/paint.css` gives hover to the edge alone and the page to what covers. The README now says that a solution may give those parts another role of the palette, never another value | `work:` the request names borders, states and elevation as open, and colour as fixed |
| 2 | Accepted | `data-force` was in `controls.html` alone. `?force=<state>:<part>` now holds a part of each case, and `walk.mjs` tries each name; the missing states of `controls.html` are there | `work:` the comparison needs states in dense places |
| 3 | Accepted | `form.png` showed the disk 0 behind a dialog about the disk 3. The opener now gives the dialog its subject, and `?open=` starts from the one marked as example; seen again in `form.png` | `work:` one dialog serves four records |
| 4 | Accepted | `?at=pointer` opens a menu where the pointer is; each kept directory has its button; `check.py` refuses a menu that opens by the pointer alone, and `walk.mjs` opens each at the pointer. Seen in `settings-at-the-pointer.png` | `held:` `.ai-docs/principles.md`, 21 |
| 5a | Accepted | A page with no icons says so in its first line, and the README has the command | `held:` `.ai-docs/principles.md`, 11 |
| 5b | Rejected | `.ai-docs/topics/icons.md`, lines 184 to 187: a render that draws an icon of the set stays outside the repository until the text of its licence is in it |  |
| 6 | Accepted | The gap is of the icons, so it stays fixed: the README says it, and `check.py` now reads `marks.css` too and names what it lets through | `work:` a check that left out a file said it had read them all |
| 7 | Accepted | 0.42 × 960 + 576 = 979. The size stays in the case, because a person gives it to a window; the README asks the solution to keep the window inside the screen, and `desktop-small-window.png` shows both windows and the menu at 960 × 600 | `work:` the size of a window is content here, its limit is not |
| 8 | Accepted | Only `monados/roles/server.nix` turns on `ssh` and `journal`. The error is now one a workstation can give, the name of a keyboard, from `monados/modules/home/desktop.nix`; it is the fourth change of the review | `held:` `.ai-docs/principles.md`, 15 |
| 9 | Accepted | The run has 30 jobs, now counted from the data; the sentence on the disks and the name of the file are corrected |  |
| 10 | Accepted | The word follows the switch |  |

### Rebuttal

> One of your findings is rejected in part, with counter-evidence: withdraw that part, or keep it with new evidence. Answer on this alone, in a few lines, and write nothing in the working tree.
>
> Finding 5, "render again with the set". Rejected:
> - `armorer/.ai-docs/topics/icons.md`, lines 184 to 187, in the worktree space-and-shape-cases: "`LICENSES/` holds no text of Apache-2.0: it enters with the first icon. Until then a render that draws an icon of the set stays outside the repository". The renders you judged ship inside the repository, which is public.
> - The question was asked before the work, and the manager session answered it on the user's delegation: only what the licence already allows enters the repository, and a script builds the complete copy, with the icons, outside it. The solutions are looked at in that copy.
>
> The other half of finding 5 is accepted: with no `fixed/set.js` the first line of the page now says that the icons are missing and that the page must not be compared with one that has them, and the README gives the command that writes the file.

The critic answered:

> **Finding 5, "):answer.index("

## Sources

- The repository at `debb0a9b`: `monados/docs/options.md`, `monados/docs/benchmarks/`, `monados/benchmarks/results/disks-server.jsonl`, `monados/installer/README.md`, `monados/modules/boot/`, `monados/modules/disks/`, `monados/roles/`, `armorer/tokens/`.
- The runs of the public pipeline, from 22 to 25 December 2026 at 18:00 UTC, kept in `source/data/pipeline.json` with no name of a person.
- `@atlaskit/icon` 38.5.1, from its package, its SHA-256 equal to the ones the icon foundations kept.
- The Figma file of the brand, read only: the dials of density, depth and geometry of each context.
- Headless Chrome 159.0.8154.112 made every render and every walk.

What could not be verified:

- The tasks and their frequency: assumed, with no person asked.
- The pages with a screen reader, on a touch screen, and in Firefox or Safari.
- The keyboard with a solution applied: the walk ran on the pages alone.
- The invented parts are plausible, not true: the machine `atlas`, its disks, its answers, and the states of error of the dashboard.
