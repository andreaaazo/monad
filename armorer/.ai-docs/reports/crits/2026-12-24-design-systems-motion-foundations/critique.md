<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Critique of the motion foundations, 2026-12-24

The briefs and the replies of the two critics of `../2026-12-24-design-systems-motion-foundations.md`, word for word. Only the paths of the owner's machine are shortened: `<work>` is this worktree, `<crit>` the scratch copy of the crit, `<refs>` the folder of the level references, `<tmp>` the folder that held the scratch copies.

### Brief A

You are the visual critic of this crit. Find what is wrong. Each finding with evidence anyone can rerun.

The work: the foundations of motion of a design system, Armorer: how a change is shown in pages and interfaces, as tokens. The request, as the user gave it: "/sistema-progetta .ai-docs/reports/directions/2026-12-23-motion-language.md", that is: from the route the user chose, design the durations, the curves, the distances, their roles, the dose for each context and the variant for less motion. Question for a design: does it do what was asked, no less and no more?

Look first, before you open any other file.

Renders of the report, in <work>/armorer/.ai-docs/reports/systems/2026-12-24-motion-foundations/ :
- at-rest.png: 4 tiles of 960 x 600 CSS px, cut from a window of 1440 x 900, scale 1. Light and dark.
- at-rest-narrow.png: windows 320 x 700, 320 x 640, and 390 x 844 with the text at 200%; scale 2, so its size of use is half.
- forced-colours.png: 4 tiles of 960 x 600, scale 1, forced colours light and dark.
- new-screen.png: a new page in four acts, each stopped at 33 ms, 1440 x 640 each, scale 1. new-screen-phone.png: the same at 390 px, scale 2.
- phone.png: two ways for the lines to come at 390 px, scale 2, cut at 130 CSS px of width.
- reach.png, fade-evidence.png: comparisons, scale 1. durations-and-curves.png: a comparison enlarged three times.
Renders made for this crit, in <crit>/ , scale 1, each a cut of a 1440 x 900 window at six moments of the act (0, 7, 14, 28, 50, 100% of its time), in light, in dark and with less motion:
- act-choose.png, act-fail.png, act-remove.png, act-restore.png, act-dialog.png (contexts Product); act-note-evidence.png (Evidence); act-note-brand.png, act-note-brand-close.png (Brand, always dark).
- whole windows of each moment: folders light/, dark/, reduced/.
- signature/signature-000.png to -100.png: the opening page of Brand, 1440 x 900, at 0, 10, 25, 50, 75 and 100% of 2600 ms. It shows the owner's artwork: never copy it into the repository.

Then read the bar, each whole: in <work>/armorer/ : CLAUDE.md, .ai-docs/crit.md, .ai-docs/craft.md, .ai-docs/agency.md, principles 19 to 21 of .ai-docs/principles.md, the signed brief .ai-docs/reports/briefs/2026-12-23-motion-language.md, the chosen route by .ai-docs/decisions/0039-the-motion-language-closes-its-lines-on-what-changed.md, .ai-docs/topics/design.md, the checklist .claude/skills/revisiona/checklist.md. The level references are images named in "Level references" of .ai-docs/topics/design/motion.md, in <refs>/ ; look at those of "A change in an interface" and "A moment of the brand".

Only after your first look is written, you may open the rationale of the author: .ai-docs/reports/systems/2026-12-24-motion-foundations.md, and .ai-docs/topics/design/motion.md.

Judge by the creative rubric and the craft of crit.md, against the level references, and by the ten criteria of the brief that a still render can show. Pay the same attention to light, dark, less motion, phone, and text at 200%.

Limits: no WebFetch; no long test; write nothing in the working tree, only in <crit>/critic-v/ ; never read ../assets/ ; never open the libraries apca-w3 or SAPC-APCA, copies on this machine included: a contrast is computed with the Go package internal/contrast in a scratch copy. The Figma file is not reachable. Return what your own instructions ask, in English.

### Brief B

You are the system critic of this crit. Find what is wrong. Each finding with evidence anyone can rerun.

The work: the foundations of motion of a design system, Armorer, as tokens. The request, as the user gave it: "/sistema-progetta .ai-docs/reports/directions/2026-12-23-motion-language.md", that is: from the route the user chose, design the durations, the curves, the distances, their roles, the dose for each context and the variant for less motion, as tokens. Question for a design: does it do what was asked, no less and no more?

All paths are in <work>/armorer/ .

- The work, whole: the commit 79d6502 (git show --stat 79d6502): the report .ai-docs/reports/systems/2026-12-24-motion-foundations.md with its folder beside it (renders, and source/: the trial tokens in source/tokens/, the trial generator in source/proto/, the pages, the checks and their results in source/out/); ADRs 0040, 0041 and 0042; .ai-docs/topics/design/motion.md; .ai-docs/topics/design.md; the register .ai-docs/decisions/README.md.
- The bar, each whole: CLAUDE.md, the system rubric and "Gravity and the verdict" of .ai-docs/crit.md, .ai-docs/principles.md, .claude/skills/revisiona/checklist.md, the signed brief .ai-docs/reports/briefs/2026-12-23-motion-language.md (its mandatories, accessibility target and success criteria), ADRs 0011, 0018, 0023, 0025 and 0036 to 0039, and .ai-docs/code/tokens.md with .ai-docs/code/internal/dtcg.md for what exists today in tokens/ and internal/dtcg/.

Judge by the system rubric: fidelity, completeness, generativity, accessibility, behaviour, words; the tokens (tiers, names, format, modes, descriptions, what each combination resolves to); the plan (is each increment green and reverted alone, and does it name what it touches); the tests (would each fail when the design is broken, and does each check already run prove what the report says it proves); the doors; whether report, ADRs and docs say the same thing. Attack the evidence as much as the design.

You can run the trial again in a folder of your own: bash .ai-docs/reports/systems/2026-12-24-motion-foundations/source/make.sh build <crit>/critic-a/lab, then check or contrast with the same folder, with
FONTS=<tmp>/system/lab/kit/fonts
ARTWORK=<tmp>/system/lab/kit/artwork
PLAYWRIGHT=<tmp>/motion/pkg/playwright-core
The Go of the project runs in a scratch copy: task test:unit takes under a second.

Limits: no WebFetch; no long test; write nothing in the working tree, only in <crit>/critic-a/ ; never read ../assets/ ; never open the libraries apca-w3 or SAPC-APCA, copies on this machine included: a contrast is computed with internal/contrast. The Figma file is not reachable. Return what your own instructions ask, in English.

### Reply A

I was given every render you listed and the bar. I was not given the Figma file, any motion at real speed, or a real phone. The brief to me contained no verdict to ignore. I opened the author's rationale only after writing my first look. I read `.ai-docs/principles.md` only at 19 to 21. I saw the level references only as reduced sheets.

I made six extra kinds of render, because the removal, the failure and the text at 200% had no phone render. They came from a copy of the author's trial in `<crit>/critic-v/`. Nothing was written in the working tree.

- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **First look,** written before the bar and the rationale:
  1. It says "this is the thing that changed". Three hairlines run in and close on the edge of a row, message or dialog, while its words are already there.
  2. It speaks to people who work in a dense list and read benchmark evidence; on the brand page, to a visitor who watches the relief rise in the artwork.
  3. What makes it different is that the content never moves, only a contour of three lines. In the removal, though, those lines look like a menu icon.

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **On a phone the removal closes its lines outside the window.** The button sits below the list, and focus goes to "Put it back". The person sees the words and never the seam, so a motion runs for nobody. The report's own rule for this case ("words where the reader is, with a way to go there") is not applied, and no sheet shows a removal on a phone. **Fix:** if the seam is out of the window, draw no lines. Have the words name the place, for example "Boot, between Audio and Disks, is no longer in this list." Add the removal to `phone.png`, at 390 px and with text at 200%. | important | composition | `critic-v/shots/remove-390-0.png` (390 x 844, scale 2, light); first panel of `critic-v/mine.png` | From `critic-v/lab`, run `PLAYWRIGHT=<tmp>/motion/pkg/playwright-core node mine2.mjs`. The line tops are at -501 to -533 px at 390 px, and at -761 to -793 px at 320 px, wherever the button was scrolled to. With text at 200% they are at -1872 px (`mine.mjs`). | measured | A phone flow, such as remove by a control in the row, where the seam is in view at the first frame |
| 2 | **The removal mark does not say "something left here".** At 0 to 14% it is three short, stacked, level bars beside "Disks": the common sign for a menu or a drag handle. It sits next to the row that stayed, and comes from below the seam only, so it points at Disks. It is also the weakest mark of the set, for a destructive act. The same sign appears under the "+" when a Brand note closes. **Fix:** let the level lines run the whole width of the list, 888 px, starting 4, 9 and 14 px under the seam. Those are the phone's own values, and they stay in the empty band above the words of the next row. They then read as a gap that shuts, not as an icon. Show both versions side by side at 0, 14 and 28%. | important | concept | `act-remove.png`, rows 0 to 14%, light and dark; `light/remove-014.png` at (50, 330); `act-note-brand-close.png`, 0 to 14%; `critic-v/shots/remove-1440-forced-17.png` | Pixels that differ by more than 8 levels between the first and last frame: 84, or 0.0065% of the window. A choice gives 345 (0.027%) and a restore 447 (0.035%). ADR 0039 calls route C "quiet" at 0.018%, about three times this. The bars are 28 px wide at y 329, 338 and 349; the seam is at y 321. | form seen; size measured; how people read it inferred | People with no context, shown the 14% frame, say "a row was removed here" and not "menu" or "drag" |
| 3 | **With less motion, four of the five Product acts have no variant at all.** Choose, fail, remove and restore are already at their final picture in the first frame. The brief and ADR 0036 keep a short fade for what may fade, and a mark may. The still value of `motion.arrive` promises "100 ms, a fade", but a line that passes is never drawn. A chosen row still has its ground and node. A removal keeps only words at the foot of the list, so the person who asked for less movement also loses where it happened. **Fix, to be decided by the user since ADR 0041 is signed:** either draw the passing lines still, at 1, 5 and 10 px, and let them fade out once within 200 ms; or keep the cut, make the words carry the place, and correct the description of `arrive`. The fade costs one brief appearance in the margin, to be checked against "nothing flashes". | important | concept | reduced columns of `act-choose.png`, `act-fail.png`, `act-remove.png`, `act-restore.png` ("0 ms in all"); `reduced/remove-100.png` | The reduced frame at 0% is identical to the light frame at 100% in all four acts: 0 pixels differ. `source/out/check-reduced.txt` gives `"animations":0` for each. | absence measured; effect inferred | The owner, with the setting on, says after a removal which place in the list closed; or the user confirms the cut was chosen knowing this |
| 4 | **At rest the three lines lose the idea of the route.** The gaps between them are 4 and 5 px, so they read as an even triple frame, or as a 1 px slip, not as gaps that narrow. The dialog's rest state is where the idea stays on screen longest. **Fix:** rest at 1, 4 and 10 px, so gaps of 3 and 6 with the same outer edge and tokens. Compare side by side at scale 1 and 2. The rest values are the user's, so the change needs their yes. | minor | composition | `at-rest.png`, left edge of the dialog and lines beside the answers; `act-dialog.png`, 100% | Row y = 200 of `at-rest.png`: blue pixels at x = 207, 212 and 216, so gaps of 5 and 4. | measured | Viewers of the still dialog say unprompted that the lines close toward it |
| 5 | **The passing lines land on what they mark.** On a failure they become a dark bar against the warning octagon, with about 1 px of air. On a restored row they merge with the focus ring, which is the same ink, so the left side of the ring looks twice as thick. On a phone with text at 200% they land against the first letters of the row. **Fix:** give the marked box a clear band of at least 4 px between its edge and its first glyph or icon. On a row that takes focus, end the lines outside the ring with a 2 px gap. | minor | execution | `act-fail.png`, 50%, light and dark; `act-restore.png`, 50%; `critic-v/zoom.png` (6x); `critic-v/shots/choose-390-double-33.png` | 6x enlargement: bar at x 199 to 201, octagon from x 202. In the restore, the bar touches the 2 px ring. | seen | At real speed, no thickening of the ring or contact with the icon is noticed |
| 6 | **The end of the signature is a swap, not the lines arriving.** At 75% the right ends of the second letter are thin, single steps. At 100% they are thick, jagged and glowing. The last quarter changes the picture almost as much as the third did, though the lines have stopped gathering. The first frame also shows a vertical seam and a loose violet smudge where the monogram was removed. The signature is blocked until a calmer picture exists, so this holds nothing today. **Fix, with that picture:** take the line data from the final artwork, ends and light included, so the last fade changes only grain; draw the first field clean. | minor | execution | `signature/signature-075.png` against `-100.png`, right half; `light/note-brand-014.png` near (668, 130) and (985, 30); `critic-v/sigz.png`, `critic-v/field.png` | `compare -metric MAE`: 0.0072 from 25 to 50%, 0.0036 from 50 to 75%, 0.0068 from 75 to 100%. | seen and measured | Frames at 80, 85, 90 and 95% where the ends grow with no double image |
| 7 | **With text at 200% on a phone, the dialog opens with its question out of sight.** The person meets "Remove the run" and "Keep it" without reading what is removed. The author found this and wrote it as an open point, so by `crit.md` it does not hold the work. **Fix, for the dialog:** put the first focus on the title, or start the scroll at the top. | minor (known open point) | composition | `at-rest-narrow.png`, third panel | `source/out/double.txt`: 764 px visible of 1212, with focus on "Keep it". | measured | A dialog render at 200% that opens on its title |

**Does it do what was asked?** Durations, curves, distances, roles and the dose are all there, and I found nothing extra beyond the request. The variant for less motion is the thin part (finding 3).

**By the creative rubric**
- **Idea:** strong and repeatable on arrival; weak on leaving (finding 2) and at rest (finding 4).
- **Distinctiveness and specificity:** good for the dialog and the arriving lines, which come from the artwork. The removal fails, because its sign belongs to everyone.
- **Fit and simplicity:** good.
- **Craft:** above the "good" reference for an interface change. Radix lets the page show through its opening dialog; this one reads in every frame. The brand moment has its words from the first frame, which GitHub and Linear do not, but its ending is not finished.

**Brief criteria a still can show**
- Pass: 1, 3 and 4, on the frames I saw.
- Criterion 7: passes on its numbers, and is thin in what it leaves to see.
- Criterion 8: Evidence and Product can be told apart, a fade in place against a travel, and they look like one hand.
- Criterion 9: its last frame looks like the finished artwork, but I could not compare it with Main.
- Criterion 10: already answered "it seems to move" by the owner.
- Not judged from these renders: 2, 5, 6 and 11.

**Character, which must survive the fixes:** words whole and still from the first frame, with only thin lines moving beside them; gaps that narrow toward the thing that changed; the dialog raised by its contour with no shadow; ink for what passes and blue for what stays.

**Runner-up**
- Route C, a line that stays to show where, is the strongest case against this work. A mark that remains needs no 240 ms of luck. It would still be there for the removal the phone never shows, and it gives the reduced-motion reader the same information as everyone else. Findings 1 and 3 are the two places where C would win.
- For the time, 200 ms against 240: it shows as many steps of 1 px or more, and ends sooner in a list used all day.

**Right as it is** (each point I tried to break and could not)
- Dialog, light, dark and reduced: at all six moments its words are whole, and no page word shows through.
- Focus ring against the lines at rest: different weight and colour in light and dark, and still distinct in both forced-colour modes.
- Three answers open at once: quiet and readable at 1440 and 320 px.
- Phone starts of 4, 9 and 14 px: all three lines show from the first frame. The rival, `whole`, shows one.
- Choose and fail with text at 200% on a phone: the lines stay inside the window and cross no word.
- Forced colours: the lines survive as borders, and the removal is drawn too, in my own render.
- 28 px of reach: at 14 px the lines merge almost at once, and at 42 px they belong to the margin.
- New page, four acts: no new kind of mark was needed, and the menu rightly gets none.
- The Brand note renders show the field without its monogram. I suspected a signature that ignores an act, but the harness holds it with `held=1`, and `opening.js` ends it on any act. Not a finding.

### Reply B

- Given: commit 79d6502 (report, `source/`, ADRs 0040-0042, `motion.md`, `design.md`, register) and the bar you listed. I did not get, or could not reach, the Figma file, a real phone or a screen above 60 Hz. The brief stated no verdict of the author. The work says it is signed; I ignored that when judging.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- Reruns: `make.sh build`, `check` and `contrast` in my own folder. `check.txt`, `check-reduced.txt`, `combinations.txt`, `contrast.txt` and `double.txt` came out byte for byte the same. I did not rerun `signature`, `shots` or `sheets`: `signature.txt` was only copied by `build`, so its match proves nothing. The working tree is unchanged.

Paths: `S` = `<work>/armorer/.ai-docs/reports/systems/2026-12-24-motion-foundations/source`, `R` = the report beside it, `KIT` = `.ai-docs/reports/directions/2026-12-23-motion-language/source/kit`, `C` = `<crit>/critic-a`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The check behind "no travel with less motion" cannot see a line move.** `tool.mjs check` measures the position of text nodes only, and in this route no word ever moves. So "12 acts with less motion, 0 faults" proves words, duration and counts, never "no travel". `R` (Goals, row 2) and `motion.md` ("fails ... any travel in Evidence or with reduced motion") both claim more. The accessibility requirement (ADR 0038, criterion 7) has no working proof. The real output does show 0 animations on most acts, so the design itself looks right; its proof is not. Fix: compare the boxes and keyframes of `.line`, `.stay b` and `.round`, and seed one fault that must fail. | important | `KIT/tool.mjs`, `check`: `createTreeWalker(document.body, NodeFilter.SHOW_TEXT)`. Mutant `C/m1`: `still` starts at 8/17/28 px, 200 ms. `node kit/tool.mjs check --route F choose dialog note-evidence note-brand restore --reduced` gives `"faults":0`, while `C/m1/p.mjs` shows the lines at x = 55/46/35 at 0 ms and 63 at the end. | reproduced | the same command reporting a fault on `C/m1` |
| 2 | **The 156 combinations compare the resolver with itself.** `combos.mjs` takes its expected values from `proto/resolve.mjs`, which also makes the CSS. It proves the cascade, and never that a value is the signed one or that `reduced` is still. It also omits a theme section inside a page, which ADR 0018 supports, although `R` says "every combination of system, theme, context, preference and nested section". I tried two such nestings by hand and both resolved correctly. Fix: a literal table for the 12 views, the relation "reduced start = rest", and nested `[data-theme]` cases. | important | `S/combos.mjs` imports `load` from `./proto/resolve.mjs`, as `S/proto/css.mjs` does. On `C/m1`: `{"cases":156,"faults":0,"values":9672}`. `inside` takes contexts only. | reproduced | a wrong signed value in `S/tokens/` making `combos.mjs` fail |
| 3 | **"The data alone carries the dose" is not true.** The dose depends on a branch in the code, `travels()`, that compares start with rest. Without it, the still dose makes a passing line travel: it starts at 1/5/10 px and goes on to the edge, not to its rest. So a second platform must rewrite the rule, which is the fault ADR 0041 uses to reject "CSS alone" ("No platform forgets it: yes, it is in the data each one reads"). The planned test "each start is its rest" would stay green. Fix: say plainly that data plus one rule carry the dose, correct the ADR's table and give each platform a test of the rule; or make the data enough, for example with a separate still distance of 0 for lines that pass. | important | `S/F/motion.js`, `travels`, `came`, `went`. Mutant `C/m2` removes only `if (!travels(element)) return;`. With less motion the lines go from x = 62/58/53 to 62.9/62.6/62.3 at 50 ms, and the check still says 0 faults. | reproduced | a naive consumer of the tokens that draws no travel under `reduced` |
| 4 | **The signature breaks on its own still tokens, and is saved by code that asks the preference.** With `reduced` its three durations are 0, so `signature.at()` divides 0 by 0 and throws. The page works only because the kit calls `sign(art, motion.signature, reduced())`. That contradicts "No code asks ... whether the reader wants less motion" (`R`) and "The code asks neither the context nor the setting" (ADR 0041). `signature.txt` covers full motion only. Fix: state the rule for a total of 0 (show the last frame), and test it in increment 5. | important | `node probe.mjs` in `C/lab`: `duration: 0`, then at 0, 0.5 and 1 `TypeError: Failed to set the 'currentTime' property on 'Animation': The provided double value is non-finite.` `KIT/app.js:247`; `KIT/motion.js:7`. | reproduced | `motion.signature.at(0)` returning the last frame under `reduced` |
| 5 | **A changed setting is not followed, and no test asks for it.** The brief and ADR 0038 require the setting to be "followed as soon as it changes". When it changes during the signature, the token becomes 0 ms but the lines keep playing, because times are read once at load. The code is a trial, but neither the Tests table nor increments 3 to 5 name this case. Fix: add a browser test that turns the setting on during an act and during the signature. | important | `C/lab/live.mjs`: 150 ms after `emulateMedia({reducedMotion:"reduce"})`, `tok: '0ms'`, `canvasHidden: false`, `lastHidden: true`. `R`, "Tests": no row. | reproduced | a row in the plan that toggles the setting mid-motion |
| 6 | **`motion.arrive` means two things, and its still value has no reader.** In Moving it is a movement; in Still it is "100 ms, a fade". ADR 0036 asked the foundations to keep tokens of movement and of fade apart, and the report never answers that. In the trial every still branch runs `motion.fade`, never `motion.arrive`. ADR 0041 says that under `reduced` "what arrives fades in 100 ms", but a new row, a result or a failure has no fade: 9 of 12 acts start no animation. A builder who trusts the token could fade a row, which the report forbids. Descriptions also change with the dose, while the repository holds colour roles to one meaning in both themes. Fix: `arrive` 0 ms in Still with `fade` for the lines that stay, or one description true in both doses; correct ADR 0041. | important | `S/tokens/motion/still.tokens.json` and `moving.tokens.json`, `arrive`; `S/F/motion.js`, the `!travels` branches of `stays` and `round`; `S/out/check-reduced.txt`; ADR 0036, "Consequences"; `tokens/tokens_test.go`, `TestRolesMeanTheSameInBothThemes`. | verified | a use of `--motion-arrive-*` in a still branch, or a passage of the report answering ADR 0036 |
| 7 | **Start and rest are measured from different points, so a published description is false.** `rest.1` says "beside the edge, with one pixel of the page between". Beside an answer the line fills 641 to 642 and the edge is at 642: 0 px between. For a line that passes, `start.1` = 8 does leave 8 px clear. Round a dialog the first line lies exactly on the dialog's own border, and the others stand 4 and 9 px outside it, not 5 and 10. Whoever builds from the descriptions will not get the drawing the owner signed. Fix: define one measure (which side of the line, from which edge), correct the words, and test it on boxes. | important | `node probe.mjs`: `stay [["stay",642,642],["",641,642],["",637,638],["",632,633]]`; dialog left 456, `r1` 456, `r2` 452, `r3` 447; start `[[55,56],...]` with the row at 64. `S/tokens/motion/constant.tokens.json`, `rest.1`. | reproduced | a render with one clear pixel between the first line and the edge |
| 8 | **Increment 5 does not name what it touches.** It lists `signature.tokens.json` and the opening page. It must also change `still.tokens.json` (the 0 ms signature), `primitive.tokens.json` (`curve.gather`), `armorer.resolver.json` (Brand's list), the signed table, `CHANGELOG.md` and `tokens.md`. Without the still part, `reduced` leaves Brand's 2600 ms signature in force. Fix: list them, and add that case to its tests. | important | `R`, "Plan", row 5, against its own line "until increment 5, `still` holds no signature"; `S/tokens/armorer.resolver.json`, `reduced` = `still` alone. | verified for the files, inferred for the leak | a file list in the plan that holds them |
| 9 | **Increment 2 holds two steps.** The motion tokens with the new choice, and the colour role with a wider meaning, can ship and be reverted apart. A revert of one takes back the other. Fix: split them; the colour part needs no new reader and can go first. | minor | `R`, "Plan", row 2; checklist, "One change, one increment". | verified | a dependency between the two |
| 10 | **The narrow-view values are wrong.** `R` and `motion.md` say 4, 9 and 14 px at 390 px. The trial gives 4.5, 9 and 15 at scale 2. | minor | `node probe.mjs`: `start 390 2 [[10.5,11.5],[6,7],[0,1]] row 16`. | reproduced | the same probe giving 4, 9, 14 |
| 11 | **"Every time, curve and distance of the route is a token" is too wide.** The trial still holds distances by hand: `EDGE = 1`, `left + 10` (also copied in `add.js`) and `left: .625rem`. The 11 px threshold is a rule in words with no derivation in the data, and the code does not apply it: with 4 or 8 px of room it still draws three lines. The report admits that case was not drawn. A script that stops on a missing token cannot find a literal. Fix: derive them from `rest.3` and `width`, and narrow the claim. | minor | `S/F/motion.js`, `EDGE`, `note.after`; `S/F/route.css`, `.stay`; `S/kit/pages/add.js`; `node probe.mjs`: `room 4 lines drawn 3`, `room 8 lines drawn 3`. | reproduced | no such literal in `S/F/` |
| 12 | **Docs and tests left behind.** `design.md` still says Flux Blue "draws only structure (section rules, chart grids and axes, the cover's frame)", which ADR 0042 widens. The list of tests to widen omits `TestChangelogNamesTheRoles`: its pattern reads only `color.` names, so it fails on the first `motion.*` role. It also omits `TestDescriptionsNameRolesThatExist`, which would pass over a wrong `motion.*` name in silence. The trial's resolver still calls itself "Armorer colour" and "The colour tokens". | minor | `.ai-docs/topics/design.md:159`; `tokens/tokens_test.go:499` and `TestDescriptionsNameRolesThatExist`; `S/tokens/armorer.resolver.json`, `name`, `description`. | verified | those lines updated |

System rubric:

| Criterion | Verdict | Why |
| --- | --- | --- |
| Fidelity | FAIL | 7, 11 |
| Completeness | FAIL | the still signature (4) and nested themes (2) |
| Generativity | PASS, on one new screen | the form page used the same values and helpers |
| Accessibility | FAIL on proof, not on a value seen to be wrong | 1, 5 |
| Behaviour | NOT SEEN on a phone, above 60 Hz, or with a margin under 11 px | a trial page on each would show it |
| Words | FAIL | 6, 7 |

By "Gravity and the verdict": no blocking finding, eight important, each with a fix. That reads "ready with fixes".

- Runner-up: the strongest case is for less motion as a rule in the CSS, with one plain test in the browser. The chosen option wins because "no platform forgets it" and "a test holds it". But each platform must still write the start-equals-rest rule (3), the signature still asks the preference (4), and the token test planned would pass while lines travel. Today the only platform is the browser. The CSS rule would publish no third choice, no still signature and no `arrive` that is a fade in one dose and a movement in the other. The chosen option still gives other platforms the right values, and it is the user's decision; the ADR should claim that and no more.

- Right as it is:
  - The figures for time, distance and fade: recomputed from the curves, all within 1 ms or 1 point of the report (`C/num.py`).
  - Contrast: 36 pairs rerun with `internal/contrast`, lowest 50.71.
  - The ceilings: 240, 160 and 100 ms, 28 px and 2600 ms are inside the brief; three durations and two curves are inside criterion 8.
  - The real still tokens, with the guard in place: no passing line is drawn on a choice with less motion.
  - Theme sections inside a page: the two nestings I tried resolve to the right colour and time.
  - Lines as borders: they stay in sight in `forced-colours.png`.
  - Names as whole transitions: they hold no time, distance, context or product, and ADR 0040 scores its rival fairly.
  - The signature is openly held back until a calmer picture exists, as ADR 0038 asks.
  - The limits (phone, 120 Hz, other browsers, screen reader, margin to a neighbour) are declared, not hidden.
