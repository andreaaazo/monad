<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the title put together by the data, 2026-12-29

Word for word, but for the paths of the machine.

## Brief

**The work.** The worktree you are in, folder `armorer/`: a design, not yet built, over the commit 2481a2a8 (`git status`, `git diff HEAD -- .`, and each new file): `.ai-docs/reports/designs/2026-12-29-result-title-from-the-data.md` with its folder, `.ai-docs/decisions/0156-the-data-puts-the-title-of-a-result-together-and-nobody-types-one.md`, and the lines changed in `.ai-docs/code/results.md`, `.ai-docs/topics/design/data.md` and `.ai-docs/decisions/README.md`. Its draft is `source/1-title.diff`, over `internal/result/` and `results/result.schema.json`.

**The request, translated from the user's session:** "The title of a result put together by the data, in place of the list of forbidden words. The title is put together from the data of the result, so that a false sentence cannot be written. It comes before 1.0.0. Keep it short: what goes away of the check of today, what a person can still write, what is lost." Then, on the questions of the author: "No free text beats a better sound. Two opposite titles without their conditions are the exact fault this work is for. Check the longest, 130 characters, on a slide and on a cover: if it does not fit, say what gives way, and never the condition. The 13 titles carry the user's signature, so the table keeps the signed text beside the new one, word for word, and the ADR says that they wait for the user's yes before 1.0.0. `whole` stays written by hand: say it plainly, 23 phrases, each read once by a person, the list of forbidden words kept for them alone."

**The bar, file by file.** `.ai-docs/principles.md`, whole; `.claude/skills/revisiona/checklist.md`; the ADRs in force of the area `design`, above all 0100, 0103, 0110, 0114 to 0118, 0152 and 0153; `.ai-docs/README.md` for the form of an ADR and of a report; `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md` with its parts; the section "A result as data" of `README.md`.

**The question.** Does the design do what was asked, no less and no more? Find what is wrong. Each finding with evidence that anyone can rerun. Put the draft on a copy and give it real and strange results: titles that are false, that cannot be read, that say too much; a result that the old form said right and the new one does not; a count, a claim or a line of the plan that is not so.

**What is known already, and is no finding:** the tests of the plan are not written; no program draws a page; the numbers of the table go on from another report.

**Rules of this machine.** Work in a copy of your own, made with `mktemp -d` inside `<scratch>`, and remove it at the end. Go is `mise exec -- which go`, asked from `armorer/`; it needs no network. Every run of tests, or of a program that may not end: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 <command>`, one at a time. No long run: a minute or two each. Never open `../assets/`, nor write anywhere in the worktree, nor touch other worktrees. No WebFetch.

**The reply:** each finding with its gravity by the scale of the checklist, its evidence and how sure it is; then what you tried and found right. At most 900 words.

## Reply

- Given: the brief, the design with its folder, ADR 0156, three edited docs, the draft and the bar. Not given: the scripts behind the widths, the 13 faults or the counts of choice 2. The brief states no verdict.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback. My two scratch copies are removed; the worktree is untouched.

"Draft" is `source/1-title.diff` applied to a copy. Base result for my trials: make 39/39.5/38.5 s, cargo 25/25.5/24.5, `whole` "{word} time to build an image".

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **"One text by hand can still lie, `whole`" is not so.** The conditions, `when` and the `short` names now end in the title, and no list of denials reads them. These same tails after a typed title are refused today, so for them the title gets weaker. The claim stands in the Summary, in choice 1 ("it leaves one door"), and in ADR 0156, "What it does not close". G3's "23 phrases" leaves out what the design's own table lists. The register adds 15 distinct table conditions, 7 distinct `when` and 2 `limits`. The ADR 0152 list cannot simply be extended: it holds "no", and "no AES" and "no swap" are honest. | important | Draft, `conditions[0].short` set to each: "Less time to build an image with cargo than with make, not true"; the same with "never", "hardly", "tenfold", "by a factor of ten", "or the contrary", "without cargo". `when` "never" gives "…, never, VM". Shorts "not make" and "hardly cargo" give "with hardly cargo than with not make". Old reader, typed tails "not", "hardly", "never", "by tenfold": all refused. | reproduced | a check in the plan that refuses these, or the Summary, G3 and the ADR naming the doors and their count |
| 2 | **A two-thing difference that holds, but has no `words`, silently gets a label.** Today a typed title says it. `words` is optional, and `Title()` drops every error of `speak()`. The Summary's list ("of one run, three things, an outcome or a trend") and "What is lost" omit this case; only a test row has it ("a result with no words"). The author of such a result never learns why the page has no result. | important | Same result without `words`. Old: "cargo builds an image faster". Draft: "Build time". `Pieces(Slide)` says "no words for a canvas: /words: add it"; `Title()` says nothing. | reproduced | the case under "What is lost" and in `README.md`, or a way to learn the reason |
| 3 | **The test of the signed titles cannot give the table as planned.** The 13 results of `titles.jsonl` have no `words` and no `short`. With `title` removed, the draft gives the measure for all 13. Rows 78, 80, 82, 83 and 85 come from the register, not from those results. The plan does not say that the fixtures need `words` and shorts, or which source the test reads. | important | Each line of `titles.jsonl` without `title`, through the draft: 78 "Programs, written", 80 "Large file, written", 82 "4 KiB read, median wait", 83 "Name looked up right after another, median", 85 "Large file, read". | reproduced | a plan step that adds them, or that reads `publishedResults()` |
| 4 | **`claims.most` stays with nothing left that says it.** Its description: "Only then does the title that holds say most." The draft removes that title and `checkMost`, but keeps the member, its check and its refusals. The plan only rewords the description. After 1.0.0 removing it is a major version, against driver 2, "the contract gets smaller". | important | Schema, `definitions/claimed/properties/most`. In the draft `Claims.Most` is read only by validation, in `ends.go` and `trend.go`; no text uses it. | verified; the consequence inferred | a named text or drawing that needs it, or its removal in this increment |
| 5 | **The longest title was measured at the smaller size only.** `type.md` gives the role `title` 58/64 in Product and Brand. There it takes 3 lines from margin to margin and 5 in 832 px, not 2 and 3. "Nothing gives way" may still hold, but the user was not shown this. The measuring script is not in `source/`. | important | `type.md`, "The roles". Barlow Medium, Pillow, greedy wrap: 30 px gives 2 lines at 1272 px and 3 at 832; 58 px gives 3 and 5. Slide 2, cover 5 and sheet 3 agree with the design. | reproduced (the 1272 px width is mine) | a rule that a result page always uses 30/36 |
| 6 | **The draft leaves dead rules in the schema.** Two conditionals on `better` have only an empty `else`, one has an empty `then`, and `trend` has one more empty `else`. Copied "as in the draft", they are dead code (principle 5). | minor | Draft schema: empty `properties` at `/allOf/2/else`, `/allOf/3/else`, `/allOf/4/then`, `/definitions/trend/allOf/1/else`. | verified | the plan removing them |
| 7 | **Three different signed titles become one label.** Rows 86, 88 and 90 all become "Silence while moving to another access point", with no condition. G2 promises difference only for composed titles, so it is met, but the user who signs should be told. | minor | The design's own table. Among published results, "RAM of the kernel tables" and "Data that shrinks to a third, the program is not killed" also stand twice, with and without a swap disk. | verified | a line saying so beside the table |
| 8 | **Counts and citations.** "None but `when`" is given as median 78, at most 101; I get 75 and 97. "Neither has it (ADR 0100)" covers a cover only: that ADR says nothing of a slide, and `type.md` gives `title` a slide size. | minor | Recount from `tries.txt` and the register; ADR 0100, "Decision". | reproduced; verified | the author's script; a source for slides |

- Runner-up, the measure alone: finding 1 strengthens it. It takes in no condition, name or phrase, so it closes every door at once, and 28 of 154 published results get it anyway. Against it: 126 pages would open with no result. I would keep the choice, with its doors named correctly.

- Right as it is:
  - The draft applies cleanly; 472 non-blank lines go and 38 come.
  - 154 results: 126 composed, all different, and 28 the measure. Median length about 92, longest 130.
  - Without the table's conditions, 36 titles are said of 91 results, and 7 measures have opposite titles.
  - Of the 11 bad phrases in `tries.txt`, 7 are refused and 4 printed, as stated.
  - The 13 signed texts match `titles.jsonl` word for word.
  - Equal runs, one missing result, three things and no conditions: no false title.
  - No program calls `Title()`; only tests do.
  - `whole`, the retained list and the wait for the user's yes are stated in the design and the ADR, as asked.
  - The seven open points it closes are all in `results.md`.
