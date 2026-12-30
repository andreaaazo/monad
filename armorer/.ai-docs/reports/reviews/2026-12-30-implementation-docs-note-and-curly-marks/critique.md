<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the split of the note on docs and of the curly marks, 2026-12-30

A part of `.ai-docs/reports/reviews/2026-12-30-implementation-docs-note-and-curly-marks.md`: its brief and its
reply, word for word, but for the paths of the machine, which are `<repo>` and `<scratch>`. The
critic read the change before its fixes.

## Brief

> Work to judge: the diff, not committed yet, of the worktree <repo>, folder `armorer/` (`git diff HEAD -- .` there, plus the new folder `.ai-docs/code/docs/`, which is untracked). It is small. Two things were asked, as the owner's delegate gave them (translated from Italian):
>
> 1. "`.ai-docs/code/docs.md` has about 400 lines, the limit is 300: split it by page or by subject, as the other notes of `code/` are already split. No fact is lost and none is repeated; update the references to it."
> 2. "`docs/type.md` does not say that prose takes curly quotation marks: it is decision 18 of the user, of 2026-12-24. One sentence, where who writes a text looks for it, and a line in `CHANGELOG.md` only if the rules ask for it. Find the decision written in the repo first."
> And: "Nothing else in this commit."
>
> Read first, in this order: `CLAUDE.md`, `.ai-docs/README.md` ("Limits" and "Writing"), `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, then `.ai-docs/code/docs.md` and each file of `.ai-docs/code/docs/`. The note as it was: `git show HEAD:./.ai-docs/code/docs.md` from `armorer/`. The bar: those files, ADR 0141 in `.ai-docs/decisions/`, and for the sentence the decision itself, `.ai-docs/reports/systems/2026-12-24-type-foundations.md` (row 18, and the Summary for who signed it), `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md` (finding 18), and what already holds the page to copy to it, `tokens/texts_test.go`.
>
> The question: find what is wrong. Each finding with evidence anyone can rerun: a command and its output, or a source and its line. In particular:
> - compare the old note with the new files fact by fact: a fact lost, said twice, changed in meaning by its new place, or left with a "there", "here", "above", "below" or "the design" that no longer points at anything;
> - each reference to the old note anywhere in `armorer/` outside `.ai-docs/reports/`: does it lead to the file that now has the fact, and does each path written in the new files exist;
> - would a session that is about to change `docs/slide.md`, `docs/sheet.html`, `docs/web_test.go` or `tokens/space_page_test.go` find the right note by the rule of `CLAUDE.md`, "Where to look";
> - the sentence of `docs/type.md`: is it what was decided, no less and no more; is it true in every medium of the guide (a window, a slide, a cover, a sheet, a program); is it where a writer looks; does it contradict another public page; is it clear to who has only the package;
> - whether `CHANGELOG.md` should have a line, by its own first paragraph;
> - anything in the diff that was not asked.
>
> Limits: no WebFetch; no long test (each command under a minute, one test run at a time, started with `nice systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 100`; `go test ./docs ./tokens` from `armorer/` is enough); write nothing in the working tree: copies and trials only under <scratch>/critic-split. Never read `../assets/`.
>
> Reply with the numbered findings, the gravest first, in one table (#, finding with its fix, gravity: blocking, important or minor, evidence, how sure), then what you checked and found right, in a few lines. If you find nothing of a kind, say so plainly.

## Reply

> - Given: the uncommitted diff of `armorer/`, the untracked folder `.ai-docs/code/docs/`, the old note at HEAD, and the bar. Not given: any verdict of the author, and nothing that says why the split has these borders.
> - Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback. I wrote one script, `<scratch>/critic-split/c.py`, and nothing in the working tree.
>
> **No blocking finding.** No fact of the old note is lost. The faults are facts filed where their reader does not look, and small points of wording.
>
> | # | Finding, with its fix | Gravity | Evidence | Sure | Refuted by |
> | --- | --- | --- | --- | --- | --- |
> | 1 | **`CLAUDE.md` and `AGENTS.md` still send to the hub for how the pictures are drawn, and the hub no longer says it.** The row "the renders" says that the three pictures "are drawn by their tests (`.ai-docs/code/docs.md`)". The comparison pixel by pixel, "When it is red", the command and `-outputdir` are now only in `slide.md`. `/direzione-critica` finds its renders by this row, and lands on a page with none of it. The task asked to update the references. Fix: point the row at `.ai-docs/code/docs/slide.md` in both files, byte for byte. Or put one line in the hub, "how a picture is drawn again: `slide.md`". | minor (one more step, nothing breaks) | `CLAUDE.md:86`, `AGENTS.md:86`. `grep -n 'png\|drawn\|pictures' .ai-docs/code/docs.md` gives nothing. `.claude/skills/direzione-critica/SKILL.md:84` | verified | a line of the hub that says how a picture is drawn |
> | 2 | **Which rules have their home in the slide, the cover and the sheet is written only in the note on `docs/results.md`.** K1, K3 to K9 and the rest for `docs/slide.md`, K2, K11 and the rest for `docs/cover.md`, and K12 for `docs/sheet.md` are all in `results.md`. The hub promises that each part says "what the page holds and why". `slide.md` and `cover-and-sheet.md` have no "What it holds", and do not link to `results.md` for it. Who changes `docs/slide.md` opens `slide.md` and does not learn that the list exists. Fix: move each list to the part of its page. Or keep the paragraph whole and add to both parts "Which rules have their home here: `.ai-docs/code/docs/results.md`". | minor | `sed -n '/What it holds/,/The tests/p' .ai-docs/code/docs/results.md`. `grep -n 'K1\|code/docs/results' .ai-docs/code/docs/slide.md .ai-docs/code/docs/cover-and-sheet.md` gives nothing. The promise: `.ai-docs/code/docs.md:17-19` | verified | a link in either part |
> | 3 | **`program.md` too has no "What it holds"**, so the promise of the hub is false for three of its nine parts. Fix: have the hub say "what the page holds and why, where there is something to say". Do not invent text to fill the sections. | minor | `grep -L '## What it holds' .ai-docs/code/docs/*.md` | verified | - |
> | 4 | **The veil behind a dialog, which will change `docs/space.md`, is an open point of `motion.md` alone.** The old note had all its open points in one list, so who changed the space saw it. Now `space.md` does not name it, and `web.md` says only that it waits. Fix: one pointer in the "Open points" of `space.md`: "The veil behind a dialog: `.ai-docs/code/docs/motion.md`". | minor | `grep -n veil .ai-docs/code/docs/*.md` gives `motion.md` and `web.md` only. The text says that it goes "in 'What is in front' of `docs/space.md`" | verified | the search by path of "Where to look", step 2: it does find `motion.md`, which is why this is only minor |
> | 5 | **The sentence adds a reason that nobody decided: "where a machine reads them".** Row 18 says "curly marks in prose, straight in code", and nothing on why. The addition is plausible, but nothing in the repo is its source, and code shown on a slide or a cover is read by a person. Fix: end at the decision: "**Quotation marks and apostrophes are curly in prose,** “ ” and ’, and straight in code, as in a command." | minor | `docs/type.md:92-93`; `.ai-docs/reports/systems/2026-12-24-type-foundations.md:44`; finding 18 of the crit, line 148 | verified that it is not in the decision; inferred that it may mislead | a signed text that gives this reason |
> | 6 | **The new bullet of `.ai-docs/topics/design/type.md` says the rule again and does not link to its new home.** By ADR 0141, `.ai-docs/` "keeps the reason, the rejected options and a pointer". The bullet has the rule and the reason, but does not say that `docs/type.md` has it. Its "decision 18 of the report" names no report nearby: the file says "The reports are in the table", in the plural, and names this one only in the next section. Fix: "Curly marks in prose, straight in code (`docs/type.md`, "Set a text"; the user signed on 2026-12-24, row 18 of `.ai-docs/reports/systems/2026-12-24-type-foundations.md`): …". | minor | `.ai-docs/topics/design/type.md:119-121`; ADR 0141, "Decision". The top of the file does say "How to use them is in `docs/type.md`", which softens it | verified | - |
> | 7 | **`browser.md` now names less than what uses it.** The old link led to the note on the slide, the cover and the sheet. The new one leads to `slide.md` alone, while the canvas tests open the same browser. The words "of the slide" were already narrow, and the new link makes them so in fact. Fix: "of the slide, the cover and the sheet", with both parts. | minor | `.ai-docs/code/internal/browser.md:10-12`; `docs/canvas_test.go:543` calls `openPage(...).Capture()`, defined in `docs/slide_test.go:854` | verified | - |
>
> - **Runner-up:** three parts, by who holds them: the subjects, the web page with the program, and the canvases. It would close findings 2 and 4 by itself, since the K lists and the veil would each stand beside the pages they touch, and it would leave no part of 27 to 34 lines. It loses on finding the note: with one part for each page, `docs/<page>.md` leads to `.ai-docs/code/docs/<page>.md` by the rule of `CLAUDE.md` with no list to read. The author's choice is the better one, once the pointers are added.
>
> **Right as it is**
>
> - **Facts lost: none.** The script compares the old note with the ten new files sentence by sentence. Nine pieces differ, and I read each. All are the same fact with "there", "here", "below" or "Of the slide:" made explicit, or C38 with its subject written out.
> - **Facts said twice: none.** No old sentence over 40 characters stands in two files.
> - **Words that point:** I found no broken "there", "here", "above" or "below". "Those above" in `slide.md`, and "The cover was filled too" with its 126, still have what they point at, the second by the first lines of `cover-and-sheet.md`.
> - **Limits:** the longest file has 117 lines. The hub lists its parts near its top, as `.ai-docs/README.md` asks.
> - **Paths:** each path in backticks that starts with a folder of the project exists, but `docs/_artifacts/`, which the text itself says a test creates.
> - **References:** those in `views.md`, `tests.md`, `unheld.md`, `composition.md` and `topics/design/type.md` lead to the file that has the fact. ADR 0141 and `overview.md` rightly keep the hub.
> - **The four paths by the rule of `CLAUDE.md`:**
>   - `docs/slide.md` leads straight to its part.
>   - `docs/sheet.html` leads to the hub, which names `cover-and-sheet.md`.
>   - `docs/web_test.go` leads to the hub, which does not name that test. The search of step 2 then finds `web.md`.
>   - `tokens/space_page_test.go` leads to `tokens.md`, then `tests.md`, which names `space.md`.
> - **The added pointers** to `results/text_test.go` and `tokens/page.md` are true (`.ai-docs/code/results.md:30`, and the head of `page.md`).
> - **The sentence of `docs/type.md`:** the decision is there and signed, by the Summary of the report. "Apostrophes" is no excess: `texts_test.go` refuses both `"` and `'` outside code. "Set a text" is where a writer looks. The rule names no medium and needs no exception for a window, a slide, a cover, a sheet or a program. No other public page speaks of these marks, so none contradicts it, and the copies `docs/*.html` have no straight mark in their text. It is clear with the package alone.
> - **`CHANGELOG.md`: no line is due.** Its first paragraph covers the tokens, the shape of the files, the names of the fonts and the code to copy. A sentence of advice is none of these.
> - **Not asked: nothing out of place.** The lines in `unheld.md` and `topics/design/type.md` follow from the sentence, and the open point that asked for it is rightly gone.
> - **Checks:** `go test ./docs ./tokens` passes (2.2 s and 10.3 s), `cmp AGENTS.md CLAUDE.md` and `git diff --check -- .` are clean. I did not run the whole `task check`.
