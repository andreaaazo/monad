<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of docs/cover.html and docs/sheet.html, 2026-12-30

- Skill: /direzione-critica
- Commit: `a3b9d51a`, which reached the default branch as `2e0d7738` with the same files.
- The work: `docs/cover.html`, the cover to copy, and `docs/sheet.html`, the sheet of A4 to copy, with their pictures and the rules that tell a reader how to fill them, `docs/cover.md` and `docs/sheet.md`. Designed by `.ai-docs/reports/designs/2026-12-30-cover-and-sheet-to-copy.md`, built by `.ai-docs/reports/reviews/2026-12-30-implementation-cover-and-sheet-to-copy.md`.
- Parts: `2026-12-30-docs-cover-and-sheet/`, the renders, and `critique.md` beside them, the brief and the reply of the critic word for word.
- Who judges: a session that did not make the work.

Words used here. *A run*: one measurement, drawn as a short thick line at its value. *The level*: the thin line at the median of a group. *The step*: the thick upright line between the two levels. *The label*: the column of words at the right. *The words at zero*: those over the lowest line of a drawing, "0, lowest first". *The reader*: the code of `internal/result`, which writes the words of every piece from a result. *The 126*: every comparison of two things in `results/testdata/monados/`; 91 of them have a cover.

## Verdict

- **Ready with fixes.** Nothing blocks: on both pages every number, run and length is true. Five important findings stand. Four have a fix to make now (1 to 4). The fifth changes words that the user confirmed, and waits for the user as part of a proposal that was already open; the manager session decided, on the user's delegation, that it does not hold the verdict.
- Level: normal, since each door is two-way until 1.0.0 and no token or contract changed. First crit of this work.

## First look

Written from the pictures, from the cover at 600 and 320 px and from the sheet in one ink, before the design, its implementation report or the guides were opened.

The cover:

1. It says that something called monados uploads almost twice as fast as NixOS, and that the drawing at the left is the proof. "97%" and the violet node are read first; what is 97% is read second, across the gap.
2. It speaks to a developer who follows a link on a social network and is used to a claim with no number behind it.
3. What makes it different: the number hangs on a line that ends on the measured difference, a white bar between two levels of real runs.

What was not understood: "0, lowest first" (first what?), and which of the two levels is monados. At the right, five lines of one size, one weight and one ink.

The sheet:

1. It says two things on the network of monados, one clear and one not, each with its runs, its method and its conditions.
2. It speaks to a technical reader who wants to check, with the paper on a desk.
3. What makes it different: a finding that is "Not clear" has the same size and the same place as the one that is won.

What was not understood: in the second finding, a line that starts from nothing beside "Not clear" and goes down to two lines so near that they read as one drawn twice; and two short dashes in the air, the slowest run of each group, which nothing names.

The critic, with an empty context: "a doubt given the same rank as a win, with every run drawn."

## Against the references

- **The cover** is above `type-cover-cloudflare`, the ordinary one, and `type-cover-github`, the good one: neither shows a result with its proof. Beside `type-cover-vercel-kernel`, the excellent one, it says more, since both things are named and the conditions are there. It stays behind on the headline: there the large words say the whole finding, and here "97%" needs the second column (a choice of the user).
- **The sheet** is above `type-arxiv-page` and `type-resolution-page`, with every run drawn and the limits at reading size. It stays behind `type-nature-page` in one thing: how a figure leads to its method and to its date (findings 1 and 4).
- Beside the signed pieces (`.ai-docs/reports/systems/2026-12-24-composition-of-media-3/`, `real-cover-read.png` and `real-sheet.png`) both are faithful. Two things of the signed ones are gone: the last line of a paragraph with more than one word (finding 6), and the quieter ink of the address, which is meant, as on the slide.
- The level today is good. Findings 1 to 4 are most of the distance.

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong, from the foot of "97%" to the step: the number is tied to the length that proves it. It holds on a cover of 320 px |
| Distinctiveness | The line, the node and the step are Monad's own, and no reference has them |
| Specificity | Passes the swap test in the drawing. "Not clear" as large as a win, on the sheet, is what no other brand would print |
| Fit | Right: sober, exact, the limits as large as the rest |
| Simplicity | Nothing to take out. The cover lacks one word: what its marks are (finding 2) |
| Coherence | The claim, the drawing and the label hold their edges on both pages; the first letters stand on the margin to 1 px |
| Craft | Holds at 1200, 600 and 320 px, on a screen and in grey (`sheet-one-ink-150dpi.png`). Fails on a printed ground (3) and in the last lines of the sheet (6) |

Of the defaults, none was found.

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | PASS | Sizes, faces, inks and lengths are those of the tokens, held by `docs/canvas_test.go`. `docs/cover.png` and a new render of its page: 0 px different |
| Completeness | FAIL | A win, a loss, less is better and "Not clear": drawn, and right. Two results of two studies on one sheet, and a cover with no room for its number of runs: not designed (findings 1 and 2) |
| Generativity | FAIL | The same two. The 126 were filled in again: 91 covers and 124 sheets are whole, as the design says |
| Accessibility | PASS | APCA, computed by `internal/contrast` with the values of the tokens. Cover: words −96.7, claim −86.5, runs −49.8, thin lines −53.0, node −48.8. Sheet: words 96.8, claim 85.4, runs 82.3, thin lines 56.5, node 45.1. A graphic asks 45. The text alternative lists every run. The PDF is tagged, one page of A4. A screen reader: NOT SEEN |
| Behaviour | NOT APPLICABLE | Two still canvases |
| Words | FAIL | Findings 2, 5 and 9 |

## Findings

"Now" and "waits for the user" say who can start each one. The answers are of the manager session, on the user's delegation, 2026-12-30.

1. **Two results of two studies share one source, and one of them is false.** Important, concept. Now.
   - Place: `sheet-one-date-for-two-studies.png`, last paragraph of the label. Found by the critic.
   - Evidence: `docs/sheet.md`, point 5, says the source once, under the last result, and the page asks for one subject, not for one study. Filled so, the boot of 14 December and the search of a name of 25 December both stand over "Runs of 25 December 2026" (the dates: the first line of `boot.jsonl` and of `network.jsonl`, in `results/testdata/monados/`). The trial of the design made 7 such sheets of 126, and nobody saw it. The sheet that ships is right: both its results are of one study and one day.
   - Fix, drawn: `sheet-each-its-own-date.png`. Each result ends its own label with its study and its day, "Boot benchmark, 14 December 2026"; the address is said once, under the last. Where the two have one study and one day, it is said once, as today. This short form also keeps the name of the study on paper, where nobody can open a link: today it is the first word to leave.
   - It fits: the longest first label of the 126 ends at 294 px of its 402, and the row takes 50 more. No choice of the user is loosened. `docs/sheet_test.go` holds "said once", and changes with it.
   - Cost to the character: none; a part of the white at the right of the first drawing gets a use.
   - How it will be seen: the boot and a search of a name on one sheet show two dates; the picture drawn again.
2. **On 23 covers of 91 nothing says what the marks are.** Important, composition. Now.
   - Place: `covers-600.png` and `covers-320.png`, "Not clear": the word "run" is nowhere, and "0, lowest first" has no subject. Found by both.
   - Evidence: the number of runs may give way (ADR 0110), and the words at zero say the order alone (ADR 0114). The design counted the 23, and did not look at what is left when both happen. Criterion 1 of the brief, "on how many", fails there.
   - Fix, drawn: `covers-value-and-runs-before-after.png`, below. Where the number has left the label, "10 runs" stands on the row over "0, lowest first", at the same edge, in the words of the reader. 21 of the 23 have a free row.
   - The other two, "17%" and "31% slower to read apps", have a value on that row. They keep "0, lowest first" as today, and do not say that their marks are runs until the user answers proposal D below.
   - To decide: "10 runs" over the words of today, or "0, sorted runs" in their place, or nothing. **Answer: the first, on the 21.** It only adds to the words of ADR 0114, which the user decided. To take them away on the other two is a question for the user.
   - Cost to the character: a fuller cover, so only where the number has left.
   - How it will be seen: the 21 covers drawn again, at 600 and at 320 px, and the two unchanged.
3. **The sheet prints its grey ground even when the printer is told not to.** Important, execution. Now.
   - Place: `sheet-paper-one-ink-now-and-node-alone-simulated.png`, left half. Found by the author of this crit.
   - Evidence: `docs/sheet.html:32` has `print-color-adjust: exact` on the whole page. Printed with backgrounds off, the ground is still `#F3F1F4`. In one ink that is a screen of dots behind every word, and twice the ink, 6.0% of the page for 3.0. ADR 0040 asks to keep the grounds of Brand alone, and that each part drawn as a ground says whether paper keeps it; the sheet is Evidence. Only its node is a ground: runs, levels, step and zero are borders.
   - Fix, tried: the line goes on `.node` alone. With backgrounds off the paper stays white and the drawing is whole, node too (right half); with them on, nothing changes. `docs/sheet.md`, "Copy it", says both in one sentence.
   - To decide: now, or after a real print. **Answer: now.** What stays open: on white the claim has Lc 93.4, over the most of 90 for text over 36 px (`.ai-docs/topics/design/type.md`, "Open points", with what closes it).
   - Cost to the character: none on a screen; on paper the tint is a choice of who prints.
   - How it will be seen: the PDF with backgrounds off and on, and the colour of its corner read in each.
4. **The address of the source opens a page whose numbers change.** Important, execution. Now, on the slide too.
   - Place: the link of `docs/sheet.html:235` and of `docs/slide.html:198`, both to `blob/main/`. Found by the critic.
   - Evidence: each study is written again at every run. It has happened: the programs written on a laptop are 435 against 706 MiB/s in `results/testdata/monados/disks.jsonl`, and 364 against 556 in `../monados/docs/benchmarks/disks.md` today; the boot is 7.50 s here and 7.34 there. The network still agrees. Who checks an old sheet finds other numbers, and doubts a true claim.
   - Fix, **not tried**: the link names a commit where the page has these numbers, `blob/<commit>/`. `0603ee21` is the last that wrote the page of the network, with 151 and 298. The words on the page do not change. `docs/slide.md`, `docs/sheet.md` and `docs/cover.md` say it where they speak of the address; `docs/slide_test.go:222` expects `blob/main/`, and changes.
   - Cost to the character: none; no picture changes. How it will be seen: open the link and find 151 and 298.
5. **The conditions do not say that the line is simulated.** Important, concept. Waits for the user, inside proposal A below.
   - Place: "far server" on the cover, "To a far server" and "Right after another name" on the sheet. Found by the critic. Already finding 1 of the crit of the slide.
   - What is new: the short form proposed there, "simulated line", makes a row of 623 px on a cover that has 614, so "3 runs" would leave. "100 ms line" makes one of 565. And the search of a name crosses a simulated line too, of 20 ms (`../monados/modules/network/benchmark/cable.py:130`), most of the 22 ms compared; no word says it.
   - **Answer: both go into proposal A.** How it will be seen: the cover and the sheet drawn again with the new words.
6. **On the sheet a paragraph often ends with one word alone.** Minor, execution. Now.
   - Place: "long." in `sheet-one-date-for-two-studies.png`, second result. Found by the author of this crit.
   - Evidence: 46 of the paragraphs of the 126 results end so: "machine." 31 times, "fast." 5, "low." 4, "slow." 4, "long." and "short." once each. The signed sheet has none.
   - Fix, tried: `text-wrap-style: pretty` on the paragraphs of the label. None ends so, no paragraph gets a line more, and `docs/sheet.png` does not change by a pixel.
7. **A value can stand right over the words at zero, and the two read as one caption.** Minor, composition. Now.
   - Place: "7.50" over "0, lowest first", `covers-600.png` and `covers-320.png`. Found by the critic.
   - Evidence: 30 px between the two inks, less than a capital of 41. It happens on 6 covers of 91, and 5 of them have another allowed place.
   - Fix, drawn: `covers-value-and-runs-before-after.png`, above. A line in point 3 of `docs/cover.md`: with less than a capital to the words at zero, take the other side, if it is allowed. It loosens the rule of the nearer side, a choice of the design, in five cases.
8. **Two drawings in three are a quarter smaller than they could be.** Minor, composition. An open point.
   - Place: `covers-larger-before-after.png`, left. Found by the author of this crit.
   - Evidence, new since the design chose the side of a value: 62 covers of 91 are drawn at 75 to 78% of the largest scale, for a value that comes a few pixels nearer to its level. If the larger drawing came first, 69 of 91 would be at 97 or 98%, 40 would change and none would be lost; the step of "53%" grows by 28%. The cost: a value up to 80 px from its level ("24%", right, where 623.7 looks like the lowest run), and four pairs of places to try by hand.
   - To decide: keep the rule, or change it. **Answer: keep it,** and leave the numbers to the program that will draw a cover: `.ai-docs/topics/design/composition.md`, "Open points".
9. **"22.55 ms, not 22.27" sounds like a correction, under a claim that says nothing is sure.** Minor, execution. For `/copy-scrive`.
   - Place: `docs/sheet.png`, second label. Found by the critic. The cover says it better, "monados: 22.55 ms, NixOS: 22.27 ms". The sentences of the reader wait for the confirmation of the user already (`.ai-docs/topics/design/data.md`, "Open points"). **Not tried**: it may take a row more.
10. **Two levels very near become one thicker line.** Minor, execution. No fix advised.
    - Place: `docs/cover.html` with the search of a name, `covers-600.png`, below: five rows of one colour where a line is three. Found by both. It is true, and "Not clear" beside it says why. The fix of the critic, one line for the two, asks an exception to the rule that ties each level.
11. **The address on the sheet has no underline,** as on the slide. Minor, execution. No fix advised.
    - Found by the author of this crit. `docs/web.md` keeps the underline of a link, since nothing else says that it is one. Here the words are an address, and on paper nobody presses it.

Not defects, so not counted:

- At 320 px the words of the label are 14.9 px, under the 18 of the brief. They are still read, and the brief starts from a phone of 390 px.
- Decided by the user: the claim of a cover is a number alone, "47" too; its two values have no names in the drawing; the node is on a loss as on a win; the line of "Not clear" starts from nothing; one size and one ink for the whole label.

### Proposals that wait for the user

**A. The words of the network.** Proposal A of `.ai-docs/reports/crits/2026-12-30-docs-slide.md`, with two rows changed by finding 5. The first row of that table, on "a file", stands as it is.

| | Today | New |
| --- | --- | --- |
| the condition of the upload | "To a far server, in a virtual machine." | "To a far server on a simulated line of 100 ms, in a virtual machine." |
| its short form, on a cover and in a title | "far server" | "100 ms line" |
| the two conditions of the search of a name | "Right after another name, in a virtual machine.", "After 20 s idle, in a virtual machine." | "Right after another name, on a simulated line of 20 ms, in a virtual machine.", "After 20 s idle, on a simulated line of 20 ms, in a virtual machine." |

The short forms of the names stay: a row of a cover has no room for the line. Measured: the short form of the upload on a cover, 565 px of 614. The two long ones are **not tried** in these words; near ones of the critic fit on the sheet.

**C. A line for `/implementa`,** "Write and prove". Proposal C of the same crit, with its last words new. The fault came back: the sheets of the design were filled with every result, looked at for what did not fit, and seven said a false date (finding 1). The manager session finds it right, tail included; a change of a skill is the user's.

> A file made to be copied is filled, by its own instructions alone, with two more real results before it ships: one that goes the other way, and one with the longest words; each copy is looked at, and read for what is false of its result: its date, its source, its conditions.

**D. The words at zero of two covers** (finding 2). ADR 0114, decided by the user, says "0, lowest first" at the zero of a cover. On two covers of 91 there is no room for "3 runs" beside it, and nothing says what the marks are.

| | Today | New |
| --- | --- | --- |
| "17%" and "31% slower to read apps" | "0, lowest first" | "0, 3 runs" |

Drawn: `covers-two-with-no-row-before-after.png`. Advised: yes. The eye sees the marks rise from left to right, so the order is seen without its words; that they are runs, and how many, is said nowhere else. With a no, the two stay as they are.

## Character

What must survive the fixes:

- the one line from the claim, through the violet node, to a thick line exactly as long as the claim says;
- every run drawn, the worst too, on a drawn zero;
- the limits at the same size as the rest;
- "Not clear" as large and as calm as a win;
- one accent, once.

No fix above touches any of them. The one to watch is 2, which adds a row to a cover.

## Before and after

The two pages are new: there is no commit before to compare. Beside the signed pieces:

| Change | Better | Worse |
| --- | --- | --- |
| The words at zero of a cover say the order | the marks are not a trend in time | with no number of runs, "first" has no subject (finding 2) |
| A value stands where it comes nearer to its level | one line says the place | smaller drawings (8), and one value on the words at zero (7) |
| Each result of the sheet has "The conditions" in place of "Where it holds" | the plainer words | nothing |
| The source is said once | the foot has room | false with two studies (1) |

Of the fixes, each pair of renders is named in its finding. The character holds in all of them.

## Independent critique

- Level: normal, because each door of the two pages is two-way until 1.0.0.
- Critic: `.claude/agents/critic-visivo.md`, with an empty context.
- Count: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 220,693 tokens, 5.2 minutes.
- Findings 2, 3, 6, 8, 10 and 11 were written before the reply arrived. The critic alone found 1, 4, 5, 7 and 9, and its fix of 2 was better than the one written here, "0, sorted runs".

### Brief

Word for word in `2026-12-30-docs-cover-and-sheet/critique.md`. It did not say what had been found already.

### Reply

Word for word in the same file.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 1 | the dates read again in the two files; the boot and a name filled in by the script of the design, which writes the false date by itself; the 126 pairs of that trial counted, 7 of two studies | `bar:` proposal C, with its new tail |
| 2 | Accepted: finding 5. Its words wait for the user | `cable.py`, lines 130 and 136, read; the widths measured again in the pinned browser, 623 and 565 px | `held:` `.ai-docs/decisions/0115-a-piece-says-that-its-machine-was-virtual-in-the-words-of-the-study.md`, as in the crit of the slide. The next rung is the reading that proposal A asks |
| 3 | Accepted: finding 4 | the two numbers of the disks and of the boot read again in the pages of the studies | `work:` the pages of the studies are written again at each run |
| 4 | Accepted: finding 2, and its fix | `covers-value-and-runs-before-after.png`, looked at; the free row counted on the 23, 21 have it | `held:` `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criterion 1 |
| 5 | Accepted: finding 7 | the gap measured on the 91 covers: 6 under a capital, 5 with another place | |
| 6 | Accepted, inside finding 1: the short form keeps the name of the study with no height moved | `sheet-each-its-own-date.png` | |
| 7 | Accepted: finding 9, for `/copy-scrive` | read in the two pieces | |
| 8 | Accepted: finding 10, no fix advised | the rows of colour read again on the render | |

### Rebuttal

None: no finding was rejected.

## Sources

- The brand file in Figma, read only, through its connector on 2026-12-30: the strategic foundations, the visual alignment, the art direction and its application rules, the colour specification. "Reserve the strongest accent for the detail that deserves the most attention". It also says not to take the white of the brand for the white of a paper, and not to print large dark fields without a proof.
- In the repository at `a3b9d51a`: the two pages, their guides and tests; `docs/slide.md`, `docs/results.md`; `internal/result/`; `results/testdata/monados/`; `../monados/docs/benchmarks/` and `cable.py`; `.ai-docs/crit.md`, `craft.md`, `critique.md`, `topics/design/composition.md` and `type.md`; the brief of 2026-12-23 on the composition of media; the design and the implementation report of the work; the crit of the slide; ADRs 0036, 0040, 0066, 0067, 0073, 0075 to 0077, 0110, 0114.
- The level references, saved on 2026-12-23 outside the repository: the three `type-cover-*` and the three `type-*-page` named above.
- The renders: Chrome headless shell 159.0.8154.112, the pinned one, driven by `internal/browser` in a scratch copy of the commit. The 126 were filled in by the scripts of the design (`source/`), changed there: `cover.js.txt` with each side of a value forced in turn (finding 8), with a second row over the zero tried for a free place (2), with "0, 3 runs" (2); `sheet.js.txt` with the source under the first label (1). The PDF is of the same browser, drawn by pdftoppm at 150 and 600 dpi; ImageMagick reduced the covers and made the screen of dots, `-ordered-dither h8x8a`.

**Not verified.** A real print, in colour or in one ink: the screen of dots is a simulation, and whether the ground leaves a white border at the edge of the paper is still unseen. A cover in the preview of a real service, which may cut it. A screen reader. Firefox and Safari. The fixes marked "not tried" in 4, 5 and 9.
