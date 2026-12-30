<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the usage rules of the motion, 2026-12-30

A part of `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-motion.md`: its brief and its
reply, word for word, but for the paths of the machine, which are `<repo>`, `<scratch>` and `<tools>`. The
critic read the change before its fixes.

## Brief

> Work to judge: the diff, not committed yet, of the worktree <repo>, folder `armorer/` (`git -C <that folder> diff HEAD -- .`, plus the new files `docs/motion.md` and `tokens/motion_page_test.go`, already in the index as intent to add). It is increment 5, "Motion", of `.ai-docs/reports/plans/2026-12-25-usage-rules.md`: the rules on motion M1 to M25 (`rules.md` in the folder beside the plan) go out of `.ai-docs/` into a public page of the guide, `docs/motion.md`.
>
> Read first, in this order: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `.ai-docs/code/docs.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/tokens/unheld.md`, `.ai-docs/topics/design/motion.md`. The bar: `.ai-docs/principles.md`, the checklist, the ADRs in force of the area: 0055 to 0061, 0120, 0125, 0141, 0143 in `.ai-docs/decisions/`; and the pages already public, whose form this one follows: `docs/colour.md`, `docs/type.md`, `docs/results.md`, `docs/slide.md`.
>
> What was asked, as the owner's delegate gave it (translated from Italian):
> - "One page, short rules, what a test can hold held by a test, and the why stays inside `.ai-docs`."
> - "M6 (no word fades, or may it fade on an empty ground?) waits for the user, as the veil behind a dialog (ADR 0158, proposed, on another branch): leave it out and write where it will enter."
> - Answer 1: "'what arrives is whole from its first instant, and no word moves' goes out; what may fade stays out, with the veil, for the user."
> - Answer 2: "the three lines as ADR 0143 leaves them, with the first one the edge of the dialog."
> - Answer 3: "the animated signature and its 5 seconds stay inside until there is a calmer picture; the field of lines goes out."
> - Answer 4: "the table with the still and the moving values, held by a test on the token files, and the line that says when it leaves."
> - "Look at every rule against slide, sheet, cover and program: where there is no motion, say it once. Leave in his place who asked the system for less motion: the page must say what that person sees. README: only the lines on motion and the row of the table."
> - No name, value, class or generated file changes.
>
> The question: find what is wrong. Each finding with evidence anyone can rerun: a command and its output, or a source and its line. For a diff, the fidelity of its docs too: read the doc of each path first, write what it says the change does, then find where the code or the page does otherwise. Take each rule M1 to M25 and check that the page says it, no less and no more than its ADR; read the page as a developer who has only the package and must build a list with a row added, a dialog, and the same with less motion, in a web page and in a program that reads no CSS; say what they would build wrong. Try the tests: seed your own faults in a scratch copy and see which ones pass, beside those that `.ai-docs/code/tokens/unheld.md` already names. The report of this work is not written yet: `docs.md` names its path, and that is no finding.
>
> Limits: no WebFetch; no long test (each command under a minute, no more than one test run at a time, started with `nice systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 100`); write nothing in the working tree: copies and trials only in a new folder of your own under <scratch>/critic-motion. Go is in <tools>/go/1.27.5/bin (use GOENV=off GOTOOLCHAIN=local GOWORK=off), the browser of the tests in <tools>/http-chrome-headless-shell/159.0.8154.112. For the page and its tests, `go test ./docs ./tokens` is enough. Never read `../assets/`, nor `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`.
>
> Reply with the numbered findings, the gravest first, each with its gravity (blocking, important, minor), its evidence and what would fix it; then what you checked and found right, in a few lines.

## Reply

> - Given: the uncommitted diff of `armorer/`, the bar you named, and the owner's delegate's answers. Not given: the author's report. A file with its name appeared beside the diff while I worked (`.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-motion.md`). I did not open it, nor the folder beside it.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback.
> - Paths below are relative to `<repo>/armorer/`. Trials ran in `<scratch>/critic-motion`. I wrote nothing in the working tree.
>
> **Verdict:** nothing blocking. There are six important findings, so by the checklist it is "ready with fixes". Findings 1 to 5 are faults a developer would build from the page. Finding 6 is a hole in the tests, with a doc that claims more than they hold.
>
> | # | Finding | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **The first line round a dialog is told in ways that contradict each other.** "How they close" says it is the dialog's own edge. "What moves" says what arrives is whole from its first instant. But the table says "the lines close round it and stay". "Who sees them move" says "the lines that stay fade in where they rest", and that *each* start equals its rest. A developer who follows it fades in the dialog's edge with less motion, or sends it in from 8 px in Product. That edge is the only sign of which layer answers. The colour rule adds to it: "one that stays `color.border.structure`", while this line is `color.border.layer.front`. | important | `docs/motion.md`, the row "a dialog opens", the bullet "At rest, the first line round a dialog", and "The lines that stay fade in where they rest". ADR 0143, "Decision". The author knows the gap: the new open point in `.ai-docs/topics/design/motion.md` says ADR 0143 "gives it no start". The page does not tell its reader. | verified | A sentence on the page that takes the first line out of the travel and out of the fade |
> | 2 | **"As a status message" is narrower than the ADR, and wrong for two of the rows.** ADR 0057 asks that what a motion says be "in the name, the state or a message that assistive technology reads". The page allows only the message. For an answer that opens the right channel is its expanded state, and for a dialog its role and name, with the focus on its title (ADR 0143). A developer adds a live region, and the reader hears the change twice. | important | `docs/motion.md`, first bullet of "What the words say". ADR 0057, "Decision", fourth item. | text verified, the double announcement inferred | An ADR that limits it to status messages |
> | 3 | **With the browser's own backdrop, the outer lines of a dialog fall under Lc 45 in light, and the page is silent.** ADR 0143 says "between the three is the ground of the page, not the veil". That does not depend on the veil question, which waits for the user. A native `showModal()` paints a black backdrop at 10%. The two outer lines then lose the contrast that ADR 0061 asks for. | important | In the pinned browser, `getComputedStyle(d,'::backdrop')` gives `rgba(0, 0, 0, 0.1)`. `Lc` of `internal/contrast` for `#7883B2` gives 56.53 on the page `#F3F1F4`, and 42.62 on that page under 10% black. `.ai-docs/topics/design/motion.md` says the same, 56.5 to 42.6. `grep -i backdrop docs/*.md README.md` finds nothing. | reproduced | A page of the guide that says what ground lies between the lines |
> | 4 | **Who writes a program is told to follow a setting that the page never names, and who writes either is told two things that seem to clash.** "Follow the setting of the system" names only `prefers-reduced-motion`, for a web page. `docs/program.md` does better for the size of the text: it names the GTK, Qt and GNOME sources, and says what to do when a system has none. Then "never which context or setting it is" comes just after "Follow the setting". Today the values are written by hand, so the code must ask the setting and the context once to choose a column. Read literally, the second bullet leaves the moving values on for everybody. | important | `docs/motion.md`, "What you build" and "The values". `docs/program.md`, the item on `gtk-xft-dpi` and `text-scaling-factor`. | text verified, the wrong build inferred | A named setting for a program, or a sentence that says when the column is chosen |
> | 5 | **The page leaves out "the page settles first, focus and scroll, then the lines are measured".** The page itself asks for words with a link that bring a row into the window with the focus, so the layout moves in the same act. A developer who measures first draws the lines across another row. The M list has no such rule, so the gap comes from the plan. It is still a signed rule that who builds needs. | important | `.ai-docs/topics/design/motion.md`, end of "The route". `.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md`, "Patterns and guidelines", fourth row and the text under the table: "the lines closed across the text of another row. The check on the pixels found it." | verified | A line on the page that says when to measure |
> | 6 | **Four tests compare the set of the names, not what each name is for, and `docs.md` claims more.** These four faults passed `./docs` and `./tokens`. (a) The first line of the dialog "as thick as `motion.line.rest.2`", the others "at `edge.attention` and `motion.line.rest.3`". (b) "`motion.line.clearance` and `motion.line.start` say when, and `motion.line.rest.3` what they keep away from". (c) "each `motion.line.rest` is then the same as its `motion.line.start`". (d) "the choice `motion` of `reduced`". `unheld.md` excepts "the names" from what is not held, so a reader takes these as held. The checklist asks that such a test "reads where each name stands". | important | The seeded edits above in a scratch copy, then `go test -count=1 -run 'Motion\|Page\|Readme\|Link\|Name\|Rule\|Subject' ./docs ./tokens`: exit 0 each time. `tokens/motion_page_test.go` sorts both lists in `TestThePageOfMotionBuildsADialogFromTheEdgeInFront`, `…SaysWhatIsLeftWithLessMotion`, `…SendsToTheRoomOfALine` and `…NamesTheChoiceOfLessMotion`. `.ai-docs/code/docs.md`, "The tests". | reproduced | One of the four edits turning red |
> | 7 | **"A field of lines" is never explained, and its reason hits the page's own lines.** Who has only the package can take it for the grid of a chart or the rules of a table, and drop them outside Brand. "Lines so close may seem to move" also describes the three lines that stay at 1, 4 and 10 px in Product. The item says "On a cover" too, while the page opens as being about a window. | minor | `docs/motion.md`, last bullet of "What moves". `README.md:31` uses the phrase for the artwork, but the page does not link there. ADR 0057 means the artwork. | verified | A definition on the page |
> | 8 | **An answer that closes has no row.** "When the lines come" says what happens when an answer opens, and when a dialog closes. The nearest row is "something is removed", so a developer draws three level lines as wide as a list. The author wrote the gap as an open point inside `.ai-docs/` only. | minor | `docs/motion.md`, the table. `.ai-docs/topics/design/motion.md`, "For who designs the answer that closes". | verified | A row for it |
> | 9 | **The words give only the case "between".** For the first and the last row the signed form is "before Disks" and "after Memory", and "between" with one name is the named mistake. | minor | `.ai-docs/reports/systems/2026-12-24-motion-foundations-2.md`, "Patterns and guidelines", third row. | verified | The two forms on the page |
>
> What would fix each:
> 1. Say that the edge of the dialog is there from the first instant and never fades. With less motion only the two outer lines fade in. Say too that its travel in Product is not settled, or have the delegate settle it. Except it from the bullet on colours.
> 2. "They reach a screen reader: by the name or the state of what changed, or else as a status message."
> 3. One line in the bullet on the dialog: between the three lines is the ground of the page, and nothing darkens it. For a web page, say what to do with the native `::backdrop`. Check first with the delegate that this does not answer the veil question by itself.
> 4. Say: choose the column once, by the context and the setting, and less motion wins. From there on, compare only the start with the rest. Name the setting for the systems you can verify at their source. Where a program cannot ask, say which column it takes. I verified no name of a setting for a program.
> 5. One bullet in "How they close": first the page settles, its focus and its scroll, then measure and draw.
> 6. Compare the names in the order of the sentence, or capture each with the words around it, as `TestThePageOfMotionGivesEachLineItsColor` already does. Or name these four in `unheld.md` and correct `docs.md`.
> 7. "The field of lines of the artwork", with a word that a grid and the three lines are not it.
> 8. Ask the delegate for the row. Until then, say on the page that it is not settled.
> 9. Add "before Disks" and "after Memory" to the example.
>
> **More faults that passed.** `unheld.md` covers these with "all its words", so I count none as a finding:
> - the rule of the start turned round;
> - "add a switch of your own";
> - the slide and the sheet taken out of "Nothing moves";
> - the row of the dialog deleted;
> - "In Evidence the lines travel too" added after the true sentence;
> - "A program enlarges a `px`";
> - "Wait 90 ms before each" added after "no wait".
>
> **Faults the tests caught:** the times of arrive and leave swapped, the two columns swapped, the two colours of a line swapped, and a longer time added to the sentence of the 300 ms. "The style sheet and the JSON file hold them" went red too, but only through the test on repeated words.
>
> - **Runner-up:** the values in `docs/motion.md` against leaving them in `tokens/motion/` alone. The strongest case for the second is principle 9: the page copies numbers that the data hold, and the table must be remembered and deleted later, which nothing checks. It loses here because the delegate asked for the table, a test holds each value in every view, and `unheld.md` names the missing check.
>
> **Right as it is:**
> - **M1 to M5, M7 to M17, M19, M20, M22 and M25 are said, on the page or in the description it sends to.** "What leaves is never slower" (M25) is in `motion.leave`. The values of M13 and M14 are in their descriptions. M8 leaves out only the 5 s of the signature, as answer 3 asks.
> - **M6, M18, M21, M23 and M24.** M6 is left out as asked, and `docs.md` says where it enters. M18 is finding 2, M21 is findings 1 and 3, and M24 is finding 7. M23 is left out as answer 3 asks.
> - **The four answers are followed.** The first is on the page, with what may fade left out. The second is there, but see finding 1. The third and the fourth are there, with the line that says when the table leaves.
> - **Slide, sheet and cover** are said once, with the warning that the tokens give them values all the same.
> - **The values** match the tokens in all the views, and so do the curve, the wait, the 300 and the 200 ms.
> - **The outer lines at 4 and 10 px** agree with the signed drawing, "4 and 10 px out".
> - **The px of a program:** the link lands on the section whose `fontSize` row says how a `px` is counted, and that a `px` is not enlarged.
> - **README, CHANGELOG, `docs/web.md` and `docs/program.md`:** only the lines on motion changed. The README row and the links lead to the page. The style sheet has the roles the page names, and it is true that neither generated file holds the motion.
> - **The two README tests that went away** are replaced by stronger ones on the page. No live doc outside the old reports and the plan names them.
> - **No name, value, class or generated file changes.** `AGENTS.md` and `CLAUDE.md` are the same, and `git diff HEAD --check` is clean.
> - **`go test -count=1 ./docs ./tokens` passes** in a scratch copy, in 0.9 and 8.7 s, once `../monados/docs` is copied beside it.
>
> Not checked: the linters, the whole `task check`, a real screen reader, a real program in Qt or GTK, and the claim in `docs.md` that `prefers-reduced-motion` was "tried once in the pinned browser".
