<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The two critics of the second design: briefs, replies and verdicts, 2026-12-26

Word for word, but for four paths: `<worktree>` and `<repo>`, its folder `armorer/`; `<job>` and `<scratch>`,
folders that are not kept. Neither critic was told of the other. They read what changed since the
crit, as the manager session asked, and not the whole design: the second crit does that.

- A: `critic-visivo`, the renders. 9 findings, 208,116 tokens, 3 minutes.
- B: `critic`, the tokens, their words, the ADRs and the plan. 12 findings, 164,827 tokens, 4 minutes.

Each picture named in the replies was drawn again after them.

## Verdicts

Each piece of evidence was run again before its verdict. The names in `code` that end in `.css` or `.js`
are faults of `source/faults/`: planted back, each makes its check fail.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted | `p-hollow.css` sees both nodes hollow, on Files and Measures at 1440 in forced colours. The node is filled with `Highlight`, as `topics/colour.md` already asked | `held:` `.ai-docs/topics/colour.md` |
| A2 | Accepted, with the remedy of A5 | The line and the ground were one ink. The button that opened a form is plain with 2 px round it, says `aria-expanded`, and has its row in the three sheets; `p-open-unseen.css`, `p-open-unsaid.js`, `open-silent.css` | `held:` `.ai-docs/crit.md` |
| A3 | Accepted | `r-open.js`: 12 of 12 windows showed no pane. "Open" now opens it | `work:` a branch of `screen.js` that knew one entry of five |
| A4 | Accepted | With the letters measured down to their feet and the 2 px of the outline counted, `audit.mjs` found two more menus that cut a word. The menu now looks for a height, and, when it fills a window, for a place, that cut none; `p-foot.css` |  |
| A5 | Accepted | One first button for each task (ADR 0142) |  |
| A6 | Accepted | The box stands 4 px wider on each side; seen in `states-after-forced.png` |  |
| A7 | Accepted | `p-off-line.css` gives -4.0 px for "Origin" and -8.0 for "Keep these settings"; both are 0 now |  |
| A8 | Accepted | `p-hangs.css`; the menu is placed by its outer edge |  |
| A9 | Accepted | The sheet now cuts its table with the script of the page, `fit.js` |  |
| B1 | Accepted | The sweep again: 542.0 px at 1165, 334.0 at 938. The goal and ADR 0145 say it, and `audit.mjs` fails on a second jump; `p-jumps.css` gives two | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "Each check it ran is reported whole" |
| B2 | Accepted | `p-jumps.css` plants the margin of today: 38 px at 1200, 8 px out of the column at 320 with text at 200%, and three words cut by menus. Piece 5 can no longer be dropped | `work:` a value drawn and not listed |
| B3 | Accepted | `color.border.layer`, a role of its own; ADR 0148 names the exception. Tried on a copy: 6 tests follow, those that follow any new role. `p-title-grey.css` | `work:` the rule was written for controls and rows, and tried on them alone |
| B4 | Accepted | `r-forgets.js`: the text was gone in 12 of 12 windows. The form stays until "Cancel" | `work:` a sentence of the ADR that no check read |
| B5 | Accepted | Tried again on copies: `unknown object member name "most"`, 16 tests fail with that rule in; with the two `window` tokens out, `TestChangelogNamesTheRoles` and three more. The files are in the plan | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "Phase 7" |
| B6 | Accepted | Doors 3 and 4 name each | `work:` the table of words grew after the doors were written |
| B7 | Accepted | Three rows more in "The words" |  |
| B8 | Accepted, the sentence | A menu that closes with Tab lets the focus go on, as a page does; `r-tab-menu.js` holds it |  |
| B9 | Accepted, the drawing | Filled in the inks of the destructive button; its row is in the three sheets, and `removal-pale.css` fails |  |
| B10 | Accepted | The tokens say 1, 2 and 3 px for a grid, and 4, 8 and 8 for the thinnest run: ADR 0148 now gives those |  |
| B11 | Accepted | "Confirmation" of ADR 0148 names the two checks |  |
| B12 | Accepted | 3.571 px, in the report and in ADR 0144 |  |

Nothing was rejected, so there is no rebuttal. No lesson asks for a new line of a bar.

On the runners-up that the two argue for, three dots before "More" and a lighter grey between rows: both
stay runners-up, drawn beside the choice, for the test with people.

## Brief A

````text
You are critic A, the visual critic. Work in the worktree <worktree>, folder armorer/. Read armorer/CLAUDE.md first. Never read assets/, never use WebFetch, write nothing in the working tree, start no long test. Your scratch folder is <scratch>/crit2/a.

The request, as given: make the fixes of the 30 findings of armorer/.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md, blocking ones first, on the rules of space and shape of a design system. It is a second reading: judge only those findings and what was drawn to answer them, not the whole system again.

LOOK FIRST, before you read any text of the author. Folder R = armorer/.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2/. Size of use in brackets; images at 100% unless said:
- files-after-light-1440.png, files-after-light-1440-menu.png, files-after-light-1440-dialog.png, files-after-light-1440-add.png, files-after-dark-1440-menu.png, files-after-dark-1440-dialog.png, files-after-forced-1440-menu.png, files-after-forced-1440-dialog.png (window of 1440 x 900)
- files-after-light-1920.png, files-after-light-768.png
- files-after-light-390x844-menu.png, files-after-light-390x844-pane.png, files-after-light-390.png (phone; the last is the whole page)
- files-after-light-844x390-dialog.png (low window), files-after-light-320x844-dialog-t32.png and files-after-light-320x256-menu-t32.png (text at 200%)
- measures-after-light-1440.png, measures-after-dark-1440.png, measures-after-light-390.png, settings-after-light-1440.png, windows-after-dark-1440-menu.png, windows-after-forced-1440-menu.png
- states-after-light.png, states-after-dark.png, states-after-forced.png
- the sheets of one choice each: choice-parting-light.png, choice-signs-light.png, choice-rows-light.png, choice-layers-light.png, choice-dialog-light.png, choice-compare-light.png
Write what you see first, then open the bar: armorer/.ai-docs/crit.md, armorer/.ai-docs/craft.md, principles 19 to 21 of armorer/.ai-docs/principles.md, armorer/.claude/skills/revisiona/checklist.md ("What is seen"), the signed brief armorer/.ai-docs/reports/briefs/2026-12-23-space-and-shape.md, and the route in armorer/.ai-docs/topics/design/space.md. Only then the rationale of the author: armorer/.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2.md, and ADRs 0142 to 0148 in armorer/.ai-docs/decisions/.

The pages also open live: R/index.html, and R/source/screen.html?page=files&rules=after&open=menu|add|pane|dialog&theme=light|dark. R/source/pages.mjs and sheets.mjs show how to render another width; run them from a copy in your scratch folder with ARMORER=<worktree>/armorer in the environment, and with a timeout of 100 s.

Not to raise as faults: the arrows, crosses and the way back are stand-ins, since the real set may not be copied; decisions already taken by the manager session on the user's delegation (blue lines that part, one density, title of 58 px, names on the line of values, bar on the current row, three names) may be shown to fail, but not re-argued by taste.

Find what is wrong. Each finding with evidence anyone can rerun: the image and the place in px, or a command and its output. For each: a number A1, A2..., its gravity (blocking, important, minor), what you see, why it is wrong by which line of the bar, and a fix. Say for each of the crit's findings 1 to 30 that can be seen whether it is answered, in one table. Then say what is well made and must stay. Be brief: at most 900 words besides the table.
````

## Reply A

````text
I was given the renders in R, the bar, the crit, the author's report and ADRs 0142 to 0148. I was not given the level-reference images, so I did not compare against them. I ignored the author's "0 faults" as a verdict. I did not rerun `reach.mjs`, `audit.mjs`, `states.py` or `layers.py`.

Tools: Read, Bash, WebSearch (not used), SubagentHandback.

Scratch folder: `<scratch>/crit2/a`. My probes are `files/source/probe.mjs` and `probe2.mjs`. My extra renders are in `out/`.

**First look** (written before the report; `CLAUDE.md` was read first, as the brief asked)
1. A careful, legible tool. The eye now lands on the large title, then the black button, then the one row with a bar.
2. It speaks to a technician who checks figures. Measures persuades, the tools serve.
3. What sets it apart is the claim ending against its proof, the violet node, and the three outlines of a dialog. The blue of the lines is seen only when looked for.

**Result: no blocking finding. Three important, six minor.**

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A1 | **In forced colours the node is an empty ring, the drawing of an unticked choice of one.** It was put back for crit finding 4. ADR 0142 says it "marks no choice", but here it looks like a radio nobody ticked, beside a proof. | important | execution | `files-after-forced-1440-menu.png`, x 1332–1350, y 400–418. Compare `states-after-forced.png`, "Choice of one, Rest". | `probe.mjs`: ground `rgb(0, 0, 0)`, border 2 px white. `.ai-docs/topics/colour.md` ("Under forced colours the node is filled with `Highlight`") and `README.md` ("In forced colours", `.node`) already hold the rule. The pages do not apply it. Rubric: Fidelity; principle 21. **Fix:** `background-color: Highlight` on `.node` in the forced block of `after.css`, then render Files and Measures again. | measured | a forced render with the node filled |
| A2 | **A first button that opens something has no open form.** With the form open, "Add a face" is unchanged. ADR 0142 gives "open" 2 px of ink, but on this button that is ink on ink. The states sheet draws "open" for the quiet button alone. | important | composition | `files-after-light-1440-add.png`, x 808–930, y 90–134 | `probe2.mjs`: "opener open = rest: true, with aria-expanded = rest: true" (identical PNG bytes). The `::before` border and the ground are both `oklch(0.2 0.0121 278.34)`. `crit.md`: a state not designed. **Fix:** draw the 2 px inside, in the inverse ink, 2 px from the edge, as pressed does with 3 px. Set `aria-expanded` while the form is open, and add the row "First button, open" to the three states sheets. | measured | a render where the two differ |
| A3 | **On a phone, "Open" in the menu does nothing.** It is the first entry and has the focus. It closes the menu and shows no pane, which is the complaint of crit finding 3 again, one door along. The only way to the pane is the name of the face, which has no sign that it opens. | important | execution | `files-after-light-390x844-menu.png`, y 363–395 | `probe2.mjs`, click on "Open" at 390 × 844: menu hidden, "no pane", focus on "More". In `source/screen.js` the `.entry` branch handles only "Remove". The report says the pages "can be tried". **Fix:** "Open" calls `openPane("detail", …)` for its row, and `reach.mjs` checks that entry's result. | measured | a click that shows the pane |
| A4 | **The phone menu cuts the head of the table.** The feet of "Glyphs" and the comma of "Size, KB" go under its top edge. ADR 0143 says "in the design no menu cuts a word". | minor | execution | same image, x 170–326, y 316–321 | `probe.mjs`: head text ends at y 321; the menu's outline is seen from y 318. `cuts()` in `source/screen.js` ignores 3 px at the top and bottom of each text, so it cannot see this. **Fix:** shrink that tolerance to the real descender, or let the menu end under the line of the head. Otherwise correct the ADR. | measured | a tile at 1:1 with the letters whole |
| A5 | **Two filled buttons compete in one view, with almost the same words.** "Add a face" and "Add the face" are both solid ink. At rest it is "Add a face" and "Use for titles". "First" then says nothing. | minor | composition | `files-after-light-1440-add.png`, y 90–134 and 535–579 | ADR 0142 says the first button is "always filled", but no rule says how many a view may hold. **Fix:** one filled button for each task in progress: while the form is open the page's button takes the plain form with its open line. That also settles A2 on this page. | seen; the harm is inferred | people choosing the right one at once |
| A6 | **In forced colours the pointer's box runs through the label of a choice.** It cuts the last "m" of "Medium" and covers the left side of the square mark. | minor | execution | `states-after-forced.png`, x 440–538, y 1192–1500 | `after.css`: `.mark:hover::after { inset: 0 }` on a label with no side padding. **Fix:** `inset: 0 -4px`, or the box round the mark alone. | seen | a tile with air on both sides |
| A7 | **Two names in Settings miss the line of what they name.** "Origin" stands 4 px above "Version"; "Keep these settings" stands 8 px above "Save". The other three sections match exactly. | minor | execution | `settings-after-light-1440.png`, y 878/882 and 1043/1051 | `probe2.mjs`, centres of the lines: 877.5/881.5 and 1042.5/1050.5. `craft.md`: "an element almost aligned is aligned". **Fix:** push the name down by `space.read-row` before a list of values, and by half of (44 − 28) before a button. | measured | equal centres |
| A8 | **A menu overhangs what it hangs from by 2 px.** Its outer edge ends at x 932, the row and its button at 930. Over a window it covers the window's own edge by 1 px. | minor | execution | `files-after-light-1440-menu.png`, x 930–932, y 448–710; `windows-after-dark-1440-menu.png`, x 720–722 | `probe.mjs`: the box ends at 930 and the 2 px line is drawn outside it. Same line of `craft.md`. **Fix:** place the menu by its outer edge. | measured | equal right edges |
| A9 | **The sheet that argues for the chosen table shows the fault it forbids.** The head "Files" is cut to "Fi". The page itself is right. | minor | execution | `choice-compare-light.png`, x 390–404, y 202 | ADR 0147: "the cut falls between two columns". **Fix:** draw the "Chosen" specimen with the page's own snap (`data-fit`). | seen | a new sheet |

**The crit's findings**

| # | Answered? | What I saw |
| --- | --- | --- |
| 1 | yes | both answers in sight at 844 × 390 and at 320 × 844 with text at 200% |
| 2 | yes | menu inside 320 × 256 at 200%; at 390 at 200% the page is 390 px wide |
| 3 | in part | the form and the pane take the list's place; "Open" does not (A3) |
| 4 | in part | title, node and names on their line work; the node fails in forced colours (A1) |
| 5 | yes, faintly | blue and grey differ in chroma (0.072 against 0.014), hardly in lightness (0.619 against 0.601). At 1 px it is the form that tells them apart, as ADR 0148 admits |
| 6 | yes | 58 px at 1440 |
| 7 | yes | title and text start at x 598 |
| 8 | yes | 14 px; see A7 |
| 9 | yes | 14 whole rows, one density |
| 10, 11 | written | tables in the report; not a visual matter |
| 12 | yes | pressed keeps its ground, in both themes |
| 13 | yes | three ticks, one bar |
| 14 | yes | filled in light, dark and forced colours |
| 15 | yes | filled, plain and double line are told apart |
| 16 | yes | error 3 px, pointer a thin inner line |
| 17 | yes | head, open button, line before "Remove"; see A4 |
| 18 | yes | a part for each |
| 19, 20, 28 | not judged | checks not rerun; the menu's focus is seen on its first entry |
| 21 | yes | 3 px when pressed |
| 22 | yes | centred at 1920 |
| 23 | yes on the page | the sheet contradicts it (A9) |
| 24 | yes | arrows and crosses |
| 25 | open, declared | not drawn |
| 26 | yes | options stack at 390 |
| 27 | yes | the ground of the page stands between the outlines |
| 29 | not judged | a matter of token words |
| 30 | open, declared | the lines stay thin at 200% |

**Character that must survive:** the claim ending on its proof in Measures, one node in a view, the three outlines, one line of ink with square corners, and the quiet table.

**Runner-up, three dots before "More":** the chosen arrow is the same sign as the field "Size" on the same page, and 14 of them stand in a column at 1440. Beside a row, an arrow can also promise that the row will unfold. Dots would say "actions on this" and leave the arrow to fields. One sign fewer is still a fair reason for the choice; people should settle it.

**Right as it is**
- **Dialog:** a filled "Remove", the safe answer beside it, the cost in words. It reads at once in all three themes.
- **Text at 200% in the dialog:** the text is cut through a line and ruled off, so it is plain that more follows.
- **Phone pane:** "Back to the 24 files" says where it goes; values stay tied to their names.
- **Disabled:** quieter than what is live, its tick still readable.
- **Windows:** the front one is told at once in the dark, with no shadow.
- **Phone table:** whole columns, a closing line, and "7 of 10 columns are further right."
- **Settings:** "Remove Barlow" stands last and alone, with its consequence.
````

## Brief B

````text
You are critic B, the critic of the system and of the words. Work in the worktree <worktree>, folder armorer/. Read armorer/CLAUDE.md first. Never read assets/, never use WebFetch, write nothing in the working tree, start no long test. Your scratch folder is <scratch>/crit2/b.

The request, as given: make the fixes of the 30 findings of armorer/.ai-docs/reports/crits/2026-12-26-design-systems-space-and-shape-rules.md, blocking ones first, on the rules of space and shape of a design system; a token for the 36 px of a row that is only read, named by its role; a rule for a pane that does not stand beside its list; a dialog whose text scrolls and whose answers stay in sight; new checks that open every layer at every size of text in the narrowest and in the lowest window; no sentence left that the crit proved false. It is a second reading: judge only those findings and what changed to answer them.

What changed:
- git diff 8fa15899 -- armorer/.ai-docs/decisions armorer/.ai-docs/topics (ADRs 0142 to 0148, the register, space.md, design.md, colour.md, motion.md). ADR 0148 was never read by a critic: read it whole.
- the new report armorer/.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2.md, with its sources in the folder of the same name, source/: proposed.css, layout.css, after.css, screen.js, the checks reach.mjs, audit.mjs, states.py, layers.py, kept.py and the planted faults in faults/.
The bar: armorer/.ai-docs/principles.md, armorer/.ai-docs/crit.md, armorer/.ai-docs/README.md ("Reports", "ADR", "An argued choice"), armorer/.claude/skills/revisiona/checklist.md, armorer/.ai-docs/code/tokens.md for how the tokens are held today, armorer/tokens/ for their values and words, armorer/.ai-docs/topics/icons.md, and the ADRs the changed text cites.

Judge above all:
- does each ADR, space.md, the report and the CSS say the same thing, number by number and word by word? Write what a doc says, then find where the drawing does otherwise.
- the tables "The values in each medium", "The words" and "The widths": is each value right by its own rule, each "today" copied right from armorer/tokens/, each new word clear and true, and does anything still use the old meaning?
- the doors: is every rename, removal and change of meaning named?
- the plan: can each piece ship alone and green, in that order, with the files it names?
- the checks: does each claim of the report follow from what a check reads? Plant a fault of your own in a copy if you doubt one.
To run a check, copy source/ and its neighbours into your scratch folder keeping the relative paths to armorer/tokens and armorer/fonts, set ARMORER=<worktree>/armorer and CLAUDE_JOB_DIR=<job>, and use: nice timeout 100 node reach.mjs . "<layer|layer>" [fault file], nice timeout 100 node audit.mjs after "<fault file>" "<view|view>". One at a time.

Not to re-argue by taste: what the manager session decided on the user's delegation (blue lines that part, one density, title of 58 px, names on the line of values, bar on the current row, three names). You may show that a decision contradicts a signed ADR or a measure.

Find what is wrong. Each finding with evidence anyone can rerun: a file and line, or a command and its output. For each: a number B1, B2..., its gravity (blocking, important, minor), what is wrong, the evidence, a fix. Then, in a few lines, what you checked and found right. Be brief: at most 1100 words.
````

## Reply B

````text
Critic B. I was given the brief, the diff from `8fa15899`, the second report with its `source/`, the crit, ADRs 0142 to 0148 and the tokens. I was not given the work of critic A or any verdict of the author.

Tools: Read, Bash, WebSearch (not used), SubagentHandback.

In the paths below:
- `R` = `<repo>/.ai-docs/reports/systems/2026-12-26-space-and-shape-rules-2`
- `A` = `<repo>`
- `S` = `<scratch>/crit2/b`

I found nothing blocking.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **"No jump" is false.** ADR 0145 marks its option "No jump: yes, 0.03 px at 1200" against "246 px" today, and the report's goal repeats it. The jump has moved to another width and is larger: 542 px on Measures at 1165, 334 px on Settings at 938. The ADR's risk row names the two widths but gives no size. The report gives neither. | important | `node audit.mjs after "" sweep` prints "most the text moves 542.0 px at 1165" and "334.0 px at 938". It counts no fault, because the sweep fails only on shrinking text. | reproduced | a sweep whose largest move is near 0 |
| B2 | **The 0.03 px needs piece 5, which the plan says "can be dropped".** `proposed.css:18` draws every page with a `clamp()` for `page.margin`. The table "The values in each medium" does not list that change, and the plan calls it "inferred, not tried". | important | With today's margin (18 px, then 56 from 75 rem), planted by `S/step-margin.css`, the same sweep gives 38.00 px at 1200 on both pages. `settings-320-text200` also gets one fault, `out-of-column`, 8 px. | reproduced | the sweep at 0.03 px with today's margin |
| B3 | **ADR 0148 contradicts ADR 0143 and the drawing.** It says `color.border.control` draws "what can be pressed or typed in, and nothing else", and that an edge closed on four sides is what can be pressed. ADR 0143 keeps "the grey of any edge" on what is behind. Windows, menus and dialogs are closed in grey or ink and cannot be pressed. The front window's title line also parts in ink, not in blue. No word in "The words" names the ink of a layer: the CSS borrows `color.border.control.hover`, "the edge of a control while it is hovered". | important | `layout.css`, `.window`, `.window.front > header`, `.menu`, `.sheet`. Computed colours (`S/look.mjs`): `.window.behind` is control; the front window, its header, `.menu` and `.sheet` are control.hover. The audit's `parting` list reads only `.window.behind > header`. | reproduced | a sentence in 0148 that excepts layers, and a role whose words cover them |
| B4 | **Escape throws away what was typed.** ADR 0143 says it "never throws away what was typed without asking"; the report says so of the pane. In the drawing, type in "Add a face", press Escape, then Enter on the same button: the text is gone and nothing asked. No check reads this. | important | `S/typed.mjs`, at 390 and 1440 px: "typed: TYPED", then "opened again: https://example.org/fonts/Barlow-Medium.woff". Cause: `openPane` in `screen.js` rewrites `.detail` each time. | reproduced | the typed value still there on reopening |
| B5 | **Pieces 2, 3 and 4 cannot be green with the files they name.** (a) Piece 2 wants a maximum of 40 "in `contrast.json`", but neither the schema nor the reader has a maximum for an edge. It needs `tokens/contrast.schema.json` and `internal/contrast/` too. (b) Piece 3 removes two tokens without `CHANGELOG.md`. It also leaves dead names in `cmd/generate/main.go:204` and `main_test.go:465-468`. (c) Piece 4 adds a role without `CHANGELOG.md`. | important | Scratch copy. A rule with `"most": 40`: "unknown object member name \"most\"", and `TestContrastSchemaTakesItsEdges` fails. The two `window` tokens removed: `TestChangelogNamesTheRoles` fails, "window.seam is in the changelog, neither a role nor removed"; it passes on the clean copy. (c) follows from the same test. | (a) and (b) reproduced, (c) inferred | the pieces green with only those files |
| B6 | **The doors are incomplete.** Door 4 names two colours that change meaning. The table changes more: `color.mark.node` loses "the selection or the origin", `color.surface.raised` loses hovered rows, and `edge.gap` loses the lines of what is pressed. `page.measure` goes from 36 to 32 rem in a narrow window, and `page.margin` changes under piece 5. None is a door. | important | Report, "The words" and "The values in each medium", against "Governance and doors", 1 to 4 | verified | a door that names each |
| B7 | **Old meanings stay with no new word.** `page.measure` still says its line "starts on the seam", but on a page to read or to set the title starts at the margin. The `edge` group still says "The edge of what is pressed, typed in or covers". In `contrast.json`, the "why" of the three control edges still says "a control or a row", the meaning 0148 removes. | minor | `A/tokens/space.tokens.json`, `A/tokens/contrast.json`; none is in "The words" | verified | a row for each |
| B8 | **Tab in a menu does not do what the report says.** The table says "Escape or Tab: closed, the focus on its button". Tab lands on the next control, the box "Choose JetBrains Mono Italic". | minor | `S/typed.mjs`: "menu+Tab focus on its button: false", at both widths. `reach.mjs` tries only Escape. | reproduced | focus on the button after Tab |
| B9 | **"Remove" in a menu is not filled while pressed.** ADR 0142 and `space.md` say that what removes something is filled while pressed, and the report's answer to 14 says "any removal". The entry has no class of its own and takes `color.surface.pressed`. | minor | `screens.js:236`; `after.css`, `.entry:active` | verified | an exception for a menu, or the fill drawn |
| B10 | **ADR 0148 cites ADR 0131 for a number it does not hold.** "A series is 3 px or more … always (ADR 0131)": 0131 asks for a marker and a name, never a thickness. "A line of structure is 1 px" is also false off a window: the grid is 2 px on a slide and 3 on a cover, the very floor given to a series. | minor | ADR 0131, "Decision"; `data.scale.thickness` in `A/tokens/medium/slide.tokens.json` and `cover.tokens.json` | verified | the line of 0131 that says 3 px |
| B11 | **ADR 0148 disagrees with itself.** "Confirmation: None yet", while its "Risks" name two checks that hold the rule. | minor | ADR 0148 | verified | none |
| B12 | **3.5 px on A4 is not a seventh of the line.** 25 / 7 is 3.571, and this file keeps such values to three decimals (5.333, 3.556). | minor | Report, "The values in each medium"; ADR 0144; `sheet.tokens.json` | verified | a stated rounding |

**Fixes**
- **B1:** write 542 and 334 px in the option table and in the goal, and reword driver 2 as "no text gets narrower, and a name changes place once". Make the sweep print and limit the largest move.
- **B2:** make piece 5 part of piece 3 and list `page.margin` in the values, or give the 38 px as the result.
- **B3:** say in 0148 "or the edge of a layer", and tell a layer by its place in front. Give the ink of a layer a role, or widen the words of `control.hover`. State the title line as an exception, and add it to the audit.
- **B4:** keep the form when the pane closes, ask before dropping it, and add a check that types.
- **B5:** add the files, and say that the maximum is new code.
- **B6, B7:** add the missing doors and rows.
- **B8 to B12:** correct the sentence, or the drawing for B9.

**Runner-up: a lighter grey between rows, blue on the bar, the head and the sections (ADR 0148).** The ADR itself calls it the calmer. It keeps blue rare, so blue still means structure in a table of 24 rows. It loses on Lc 32.6 against a target of 45. The report already accepts an edge under 45 "on purpose" for what is disabled, so that number alone does not settle it. The long-table test with people should come before 1.0.0.

**Right as it is**
- The sums of 66, 63.5 and 53 rem hold.
- The quarter-line values, and `space.read-row` on a slide and a cover, are right.
- Each "today" value and word I compared with `A/tokens/` is copied right, but for the parts the report shortens with "(…)".
- Eight tokens added, two renamed and two removed: the count holds, and `space.md` agrees.
- The fault files count 30 `p-`, 10 `r-`, 5 `l-` and 17 for `states.py`, as the report says.
- `reach.mjs` on "dialog" and "add-390": 14 of 14 views opened, 0 faults. The answers stay in sight, but for the one allowance it names.
- Text never gets narrower from 320 to 1920 px, with either margin.
- `expand` is in the closed list of `icons.md`.
- ADRs 0142 to 0148 are not on `main`, so rewriting them is allowed.

**Not checked:** `states.py`, `layers.py` and `kept.py` were not run; the whole `audit.mjs` and `reach.mjs` were not run, only the views named here. I judged no render by eye.

I changed nothing in the working tree. My trials are in `S`.
````
