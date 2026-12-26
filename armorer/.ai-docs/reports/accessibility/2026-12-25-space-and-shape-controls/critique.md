<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Accessibility of the borders, states, targets and layers of space and shape, 2026-12-25: the brief and the reply of the critic

A part of `.ai-docs/reports/accessibility/2026-12-25-space-and-shape-controls.md`, word for word, with the home
folder written `~`. The critic read a draft: its numbers are those of the draft, not of the report. The findings
of the draft, 1 to 11, are 1, 4, 5, 6, 7, 8, 3, 9, 11, 12 and 10 of the report; its 2 came from the critic.

## Brief

`````text
Your brief is the file ~/.claude/jobs/af24377e/tmp/critic/brief.md: read it whole and do what it says. Your final reply is your numbered findings, the gravest first, each with its gravity, its place and evidence anyone can rerun, then what you checked and found right.

Work in ~/Dev/monad/.claude/worktrees/space-and-shape-controls, read only: change no file there, run no long test (nothing over two minutes), no WebFetch. Write your trials in a new empty folder of your own under ~/.claude/jobs/af24377e/tmp/critic/.

Read first, whole: `armorer/CLAUDE.md`, then the bar: `armorer/.ai-docs/principles.md`, `armorer/.ai-docs/craft.md`, `armorer/.ai-docs/crit.md`, and in `armorer/.ai-docs/topics/design.md` the accessibility target.

The work: `armorer/.ai-docs/reports/accessibility/2026-12-25-space-and-shape-controls.md`, an audit of the borders, states, targets and layers of the space and shape foundations, still a draft (no "To decide", critique or sources section yet), with its folder of the same name: `measures/`, the pictures, `source/` (the tool, with `source/README.md` and `source/proof.txt`).

What it speaks of:
- the rules: `armorer/.ai-docs/topics/design/space.md` and `motion.md`, ADRs 0006, 0055 to 0061, 0079 to 0092 in `armorer/.ai-docs/decisions/`, the tokens in `armorer/tokens/`;
- the pages measured: `git show e03b7f79:<path>` under `armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives/`; a full copy to open is `~/.local/share/armorer/space-and-shape-prototypes-2/`;
- the raw measures: `~/.claude/jobs/af24377e/tmp/lab/n/raw/<solution>/<page>/<theme>-<mode>@<scale>/measures.json`, with the pictures beside it; those of the trial page in `.../lab/s/raw/`;
- the sources as read: `ed.txt` (WCAG 3, Editor's Draft), `wcag22.txt`, `und-1411.txt`, `und-2413.txt`, `und-258.txt` in `~/.claude/jobs/af24377e/tmp/src/`.

The user's request, in short: reopen the approved decisions as hypotheses, defend none because it was approved, please no doubt automatically; tell what is measured from what is taste and from what needs real users; for each decision Keep, Refine, Replace, Remove or Needs validation. The report must keep apart a rule of WCAG, a measure with no official limit, and what must be tried with people.

The question: is each finding true, and its proof at the level claimed? Is each gravity the one of `crit.md`? Does each recommendation follow from its proof? What was missed? Find what is wrong. Number the findings, the gravest first, each with its gravity (blocking, important, minor), its place, and evidence anyone can rerun: a command and its output, or a file and its line. Recount at least five numbers of the report from the raw measures, and check every sentence quoted from a source or an ADR against its text. Look at the pictures the findings name. End with what you checked and found right, in a few lines.
`````

## Reply

`````markdown
- Given: the draft report with its folder, the bar, the rules and ADRs, the prototypes at `e03b7f79`, the raw measures and the sources as text. Not given: "To decide", "Independent critique" and "Sources" (not written yet), any run with people, any built component. The brief stated no verdict of the author.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback. No file of the repo was changed. My scripts are in `~/.claude/jobs/af24377e/tmp/critic/t/`: `f.py` lists flags from the raw `measures.json`, `g.py` lists layers and targets.

Short names used below:
- **R**: `armorer/.ai-docs/reports/accessibility/2026-12-25-space-and-shape-controls.md`
- **raw**: `~/.claude/jobs/af24377e/tmp/lab/n/raw`
- **trial**: `~/.claude/jobs/af24377e/tmp/lab/s/raw/signed`
- **`f.py`**: run as `cd ~/.claude/jobs/af24377e/tmp/critic/t && python3 f.py <flags> <solutions> <modes> y`

## Findings

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The report declares a pass that its own measures refuse.** The Summary says "The edges of today meet it in both themes". The Contrast section then excuses the ring of a choice of one at 42.4 in dark as "a measure and no failure", because APCA is computed on the token. `craft.md`, "Contrast", says "Each pair is measured as it is shown". The tool itself raises `edge-under-45` with basis `adr`. The worst value is left out: at 150% the resting ring of the trial reads **31.7** in dark and 44.6 in light. C reads 44.6 in light at 150%, and was never run in dark at 150%. By `crit.md` a missed floor of principle 21 is blocking. So "1 px at rest: Keep, Lc 47.7 or more on every ground" does not follow for the round edge. | blocking | `f.py edge-under-45 c,signed dark-normal@1,light-normal@1.5,dark-normal@1.5` prints `controls radio opt.ring plain 42.4`, `parts radio opt.ring plain 31.7`, and 44.6 for both in light. In `trial/parts/dark-normal@1.5/measures.json` all four sides are `#7c7a82`, 1 px, −31.7. | verified | A signed line saying the floor holds on the token and not on what is drawn, or a render at 150% in dark that reads 45. |
| 2 | **Finding 1 blames the signed rule and the pointer for more than the proof shows.** (a) The Summary says "the pointer erases a choice, an error". In C, in light and dark, an error keeps its red line under the pointer. Eight of the 10 light cases on the controls page are presses. The only two under the pointer are read-only fields. An error is lost under the pointer only in forced colours. (b) The wrong field that loses its colour when pressed comes from C's drawing, not from the signed work. C's CSS leaves `:active` out of its error rule, ADR 0092 names "a button, an entry, a ring, a box and a row" and no field, and the signed trial keeps the error colour while pressed. (c) "Stops: who rests the pointer on the control while reading it" is therefore proved for a choice and for read-only, not for an error. The gap in the rule is real; the blocking case must rest on the chosen ring and the focus ring of the trial. | important | `f.py state-lost c light-normal@1`: on `controls`, two `hover` rows (both readonly) and eight `pressed`. `states-c-light.png`, rows "Field in error" and "Box in error", column "pointer": red. `git show e03b7f79:./.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives/source/solutions/c/edges.css` (from `armorer/`): `[aria-invalid="true"]:is(:hover…):not(:disabled, :active…)`. `trial/parts/light-normal@1/measures.json`, field error, pressed: `#8a423b`. | verified | A case in light or dark where an error is lost under the pointer alone. |
| 3 | **"Remove" the blank rows hides what the rule buys.** The rule exists so that no word is cut (`space.md`, "The route"). `craft.md`, "Shape and elevation", is part of the bar: what covers "covers a thing whole, or the page under it recedes". The fix "Nothing is blank but what is under the cover" breaks that line for every menu, list and non-modal window, since the fade of finding 6 is for dialogs only. The report never says so. The tool cannot see the cost: it classes a word by its centre, so a half-covered word counts as covered or seen, never as cut. A and B score 0 on the harm of C, and their own harm has no measure. | important | `inpage.js`, `reading()`: `cx = x + width / 2`. `raw/a/dashboard/light-normal@1/layer-menu.png`: "the run before" is sliced and other cells are left as "A", "to", "No". `raw/b/form/light-normal@1/layer-submenu.png`: a disk path is sliced. `layers-light.png`, top row, A and B: "neutral edge of a control…" cut. | verified | A count of words cut in A and B at or near 0, or a signed change of that line of `craft.md`. |
| 4 | **"Up to 35 of the 128 words in sight" is not a valid ratio, and it is not one cover.** The 128 is read before the dialog opens, so it holds page words only. The 35 is read after both the dialog and its menu are open, and it includes words of the dialog. The two answers that `blanked.png` shows blank are dialog words, never in the 128. The same mix affects 28 of 103, and any layer over a layer. The largest figure for a single cover on a page is 32 of 137. | important | `capture.mjs`, `layers()`: `before = reading([])` runs before every `open` step, `after = reading(layer.covers)` after all of them. `raw/c/settings/light-normal@1/measures.json`: before `seen 128`; after `blank 35, covered 73, seen 83`, which is 191 words. | verified | A reading taken between the dialog and the menu that gives 35 blanked out of 128 words for the menu alone. |
| 5 | **"So it holds the three drivers of the ADR" is false for the 3 px line.** Driver 3 of ADR 0092 ends "with the tokens that exist". The edge tokens are 1, 2, a gap of 2, and dashed: none is 3 px. The recommendation needs a new token or a new value, and does not say so. On driver 2, "nothing moves" also fails at 150%, where A and B change size on the press of a quiet button and of a wrong text area, by the report's own finding 9. | important | `tokens/space.tokens.json` lines 5 to 34. ADR 0092, "Drivers". `f.py shift a,b light-normal@1.5`: `button btn.quiet plain pressed {'size': 0.67}`, `field area error pressed {'size': 0.67}`. | verified | A 3 px edge token already in the repo. |
| 6 | **The headline of finding 4, "one drawing", is too strong.** It says "only 4 px of place tell them apart". The ground differs too: `#e9e7eb` when pressed, `#fdfbfe` with focus and pointer. That step is under Lc 15, so it is weak, but it exists. The lines alone are equal in number, size and distance. No person confused them, so the claim is a measure, and the table should add "people". | minor | `raw/c/controls/light-normal@1/measures.json`, button `btn`, `edges.top.inside` for `pressed` and `focus+hover`. `states-c-light.png`, first row. | verified | The two grounds being equal. |
| 7 | **"Pointer: replace with a change of colour, as A and B do" leaves out forced colours.** There A and B do not change colour alone. They add a second line of 1 px beside the first, so the edge becomes 2 px thick. A change of colour alone was not what was tried in that mode, and the report does not say that thickness comes back. The fix and its test must name it. | important | `raw/a/controls/light-forced@1/measures.json`, button `btn`: rest `1@0`, hover `1@-2 + 1@0`. B is the same, and so is dark. | verified | A forced-colours run where the hover of A or B has one line of 1 px. |
| 8 | **Fixes 7 and 8 take the box from two states at once.** Read-only becomes "without a box" and disabled becomes "ink and no edge". In colour the two then differ only by ink, Lc 96.8 against 69.8. A disabled button without an edge also has the form of the quiet button of A and B at rest. Principle 21 says colour never carries a meaning alone. The report asks for a line in forced colours for this very reason, then drops it in colour with no argument but the count of strokes. A and B do not support the pair: A keeps a bottom line on read-only, and B keeps one on disabled fields and ordinary buttons. | important | `measures/tables.md`, "The form of each state": `field in` readonly is A `bottom 1@0`, B `none`; disabled is A `none`, B `bottom 1@0`. R finding 7, "Read-only without a box, as A and B draw it", is thus loose for A. | verified for the forms, inferred for the confusion | A render of both fixes together, with a sign other than ink. |
| 9 | **Gravity is not applied by one rule.** Finding 7 says a silent press on a phone "misses" a requirement of WCAG 3. "Pointer activation indicated (minimum)" is a **core** requirement, and `crit.md` makes a failed requirement of principle 21 blocking. The report calls it important. Either it is blocking like finding 1, or it is not a miss because no phone was tried. It cannot be both. | important | `src/ed.txt`, lines 1456 to 1461, "Core requirement". `crit.md`, "Gravity and the verdict". | verified | A line of `crit.md` that lowers it. |
| 10 | **Core and supplemental are never told apart.** "Disabled controls explained" is **supplemental**, yet finding 8 writes "WCAG 3 asks instead for the reason to be said", and "Target" lists it beside core requirements. The user asked for exactly this separation. The list also leaves out "Focus indicator size sufficient" (Developing, supplemental), which bears on the ring the report keeps. | important | `src/ed.txt`, lines 2363 to 2365 and 1436 to 1438. | verified | The draft marking it core. |
| 11 | **Finding 3's fix was never drawn or measured.** "The lines Motion already signed for a dialog, a heavier edge for the layer that holds the focus" is in no solution measured with the stacks. The heavier edge also gives thickness one more meaning, which finding 5 complains of, and an edge that changes when focus moves is a new state to define. The test named, `cover-twins`, also fires on A and B in light and dark, for two windows and for a menu with its submenu. So it does not test "no two kinds of layer". | important | `f.py cover-twins a,b light-normal@1`: `desktop windows ['#ramp', '#compare']`, `form submenu ['#disk-more', '#disk-set']`. | verified for the test, inferred for the fix | A render of the fix over the four stacks. |
| 12 | **"What is left in C: the inside of a field" is wrong.** The article of C has five targets under 44 px, and only one is a field. Two are links 43 px high. Two are the note links, 7 by 21 and 10 by 21 px, under 24 px. They pass 2.5.8 by spacing, but the "Keep 44 px" row should name them. | minor | `raw/c/article/light-normal@1/measures.json`, `targets.under44`: Search the guides [266, 42], When a disk comes back [244, 43], monad.disks.server.stick [244, 43], Note 1 [7, 21], Note 2 [10, 21]. | verified | Those links being exempt as links in a sentence; the tool marks them `sentence: false`. |
| 13 | **"The row that opened the menu is spared, a detail the drawing added and no rule says" is half wrong.** ADR 0089 says a menu "never blanks that action", and driver 1 of ADR 0091 is "The first action stays in sight". Only sparing the rest of the row is unsaid. | minor | ADR 0089, "Decision". ADR 0091, "Drivers". | verified | None expected. |
| 14 | **The "contradict" on focus compares two different things.** Motion's 4 px separates a passing line from a ring. Space's 2 px separates a ring from its own control. ADR 0059 speaks of "an edge not its own". The fix of the report itself says both hold with clearer words, so this is an ambiguity, not a contradiction. | minor | ADR 0059, line 41, and the "Fix" under the table of R finding 11. | verified | A signed line that applies 4 px to a control's own ring. |
| 15 | **The counts of finding 1 cover one page and do not say so.** "1 / 0 / 10, 0 / 0 / 11, 3 / 3 / 17" is the `controls` page. The form with errors adds 8 cases in C in light, 8 in dark and 6 in forced colours, among them a chosen segment lost under the pointer, which is the strongest evidence for the finding. "54 controls and entries" is also the `controls` page alone; the `items` page holds 3 more. | minor | `f.py state-lost a,b,c`: C light `{'controls': 10, 'form-errors': 8}`, dark 11 and 8, forced 17 and 6. | verified | None expected. |

## Runner-up

The strongest case for keeping C's rules, refined:
- **Blank rows:** they are the only option measured that never leaves a cut word, which is a line of the bar. The harm shown comes from blanking a whole group when only a row is touched, and from blanking inside a layer. A narrower rule was never compared: blank only the lines the cover would cut, and never the content of the layer the menu belongs to. It could keep the three tokens and the two answers in sight. "Refine" is the option missing from the table.
- **The double line:** it uses only tokens that exist and stays in forced colours. Moving the focus ring, or the place of the inner line, was not compared with adding a 3 px weight.

## Right as it is

- **Recounted from raw and equal to the report:**
  - lasting states lost on `controls`: 1 / 0 / 10, 0 / 0 / 11, 3 / 3 / 17;
  - equal lines 3 / 5 / 21 (`controls` and `items`);
  - silent under the pointer 2 / 4 / 14, silent when pressed 0 / 0 / 4;
  - shift at 150%: 9 / 9 / 36, and 0 at 100% and 200%;
  - targets under 44 px: 3 / 70 / 1 of 90, 2 / 56 / 2 of 59, 22 / 26 / 5 of 38;
  - controls in the first window of the desktop: 49 / 54 / 39;
  - the form being sent: 0 / 6 / 12 lines and 672 strokes;
  - words behind a dialog in light: 27.9 / 54.8 / 69.8 to 85.0;
  - the veil of B: 42.8, with 12% of the points under Lc 45;
  - the trial dialog: 18 of 130.
- **One variable at a time:** 10 to 0, 21 to 3 and 14 to 2 with the edges of A; no change with the roles alone. It holds.
- **Four of four stacks alike in C,** counting only layers of different kinds, and all alike in forced colours: holds.
- **Contrast of the tokens:** the six pairs I recomputed match the matrix, and rest to pointer is 35.9 in light.
- **Quotations:** "lose sufficient contrast" and "supplemental" (Understanding 1.4.11), the WCAG 3 sentence on elements and states (cut, not altered), ADR 0092 on what moves, ADR 0084 "Revisit when", and "line and ring looked like one double line" (ADR 0059) match their texts.
- **No target under 24 px is crowded** on the six pages I listed.
- **The trial does lose** the choice of a ring and the focus ring of the first button under the pointer, in light and dark.
- **Dashes in forced colours:** `disabled-forced.png` shows that A and B tell a disabled button by hue alone there.
- **Honesty about people:** the checks for the user are marked not verified, and taste is kept out of the recommendations.

Not checked: the pages in a live browser, the dark pictures by eye, `states-b-*.png`, and the figures of "First numbers to throw away".
`````

## Rebuttal

`````text
One half of your finding 11 is rejected, the rest of your findings are accepted. Withdraw this half, or keep it with new evidence.

Rejected: "'The lines Motion already signed for a dialog' … is in no solution measured with the stacks." The lines round a dialog are drawn in A and in D, and both were measured with a menu over a dialog.
- Drawing: `git show e03b7f79:armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives/source/solutions/a/elevation.css`, line 14 on, and `solutions/d/elevation.css`, line 21 on: lines at 4 and 10 px in the colour of structure, round the edge of 1 px.
- Measure: `~/.claude/jobs/af24377e/tmp/lab/n/raw/a/settings/light-normal@1/measures.json` and the same under `d`, layer `menu-on-dialog`: the `shadow` of `#review` holds those lines, that of `#review-more` does not hold the outer ones, and `twins` is empty, in light and in dark.
- Picture: `layers-light.png` and `layers-dark.png` in the folder of the report, bottom row, Solution A.

Accepted, and not in question: the heavier edge for the layer that holds the focus was never drawn, in forced colours those lines go, and `cover-twins` does not test the kinds of layer.

Reply with "withdrawn" or "kept" and the evidence, in a few lines. Change no file, run no long test.
`````

`````markdown
**Withdrawn**: the half of finding 11 that says the lines round a dialog are "in no solution measured with the stacks". I was wrong; your evidence holds.

What I reran:
- **Drawing:** at `e03b7f79`, `solutions/a/elevation.css` and `solutions/d/elevation.css` both draw lines at 4 and 10 px in `--color-border-structure` round the 1 px edge of `.dialog`. D also takes the colour of structure for the edge itself, as Motion signed; A draws that edge in ink.
- **Measure:** in `raw/a` and `raw/d`, light and dark, `twins` is empty for `settings` `menu-on-dialog`, and also for `form` `list-on-dialog` and `menu-on-dialog`. `#review` holds the lines at 4 and 10 px. `#review-more` holds only the 4 px line in A, and none in D.

So the lines do tell a dialog from a menu or a list over it, in colour.

**One limit to write in the fix, from the same measures.** It is new and does not keep the withdrawn half. The lines "for a dialog" do not cover a window:
- In D, where only the dialog has them, `desktop` `windows` still gives `['#compare', '#compare-more']` as twins in light and in dark. A window and its menu stay one drawing, 2 px each with no lines.
- In A, where `.window` takes the lines too, that pair is not a twin.

That is one of the report's "4 of 4 stacks". Finding 3's fix must therefore give the window a sign as well, or it closes three stacks of four.

The accepted parts of finding 11 stand as you list them: the heavier edge was never drawn, the lines go in forced colours, and `cover-twins` does not test the kinds of layer. Its gravity stays important. No file of the repo was changed.
`````
