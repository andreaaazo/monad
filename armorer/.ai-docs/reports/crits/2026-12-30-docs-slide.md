<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of docs/slide.html, 2026-12-30

- Skill: /direzione-critica
- Commit: `09682e7a`, on the default branch. The slide, its page and its picture entered it with `eb1f4b5d`, and have not changed since.
- The work: `docs/slide.html`, the slide to copy, and `docs/slide.png`, its picture, with the rules that tell a reader how to fill it, `docs/slide.md` and `docs/results.md`. They were built by `.ai-docs/reports/reviews/2026-12-30-implementation-usage-rules-results-page.md`.
- Parts: `2026-12-30-docs-slide/`, the renders, and `critique.md` beside them, the brief and the reply of the critic word for word.
- Who judges: the session that built the slide. Its first look is not a naive one; the one of the critic is.

Words used here. *A run*: one measurement, drawn as a short thick line at its value. *The level*: the thin line at the median of a group. *The step*: the thick upright line between the two levels. *The label*: the column of words at the right. *The reader*: the code of `internal/result`, which writes the words of every piece from a result. *Signed*: the slides of `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md`, which the user signed.

## Verdict

- **Ready with fixes.** Nothing blocks: every number and every length is true. Six important findings stand, each with its fix.
- Four of them can be made now (2, 3, 4 and 6). Two change words that the user confirmed (1 and 5), so they wait for the user as proposals; the manager session decided, delegated by the user, that they do not hold the verdict.
- Level: normal, since each door is two-way until 1.0.0. First crit of this work.

## First look

Written before the rationale was opened again, by who made the slide.

1. It says that something is 97% faster. With what, and than what, is only in the small words at the right.
2. It speaks to a room that knows networks a little. From far one gets the claim, the thick upright line and two levels.
3. What makes it different: the claim is tied by a thin line and a violet node to the drawn difference, and a thick line measures it.

What disturbed it: "NixOS default" reads as the label of a third thing, and the group at 151 as nameless. The four paragraphs at the right look alike.

The critic, with an empty context: "Someone who only looks sees six loose dashes, two numbers and a heavy black post, and cannot say what a dash is. 'NixOS default' hangs under a stray dash, far from its 151."

## Against the references

- Above `type-deck-evans` and `type-deck-boe`, the good ones: the limits and the source are at reading size, where theirs are small notes, and the claim is the difference itself, where theirs is a title.
- Behind `type-deck-appleton`, the excellent one for composition: there each part of the shape carries its own word. Here one group has lost its name, and the heaviest line has no word.
- Behind the signed slides in two things they have: a name at its level (finding 2) and an address (finding 6).
- The level today is good, not excellent. Findings 1, 2 and 5 are most of the distance.

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong, from the foot of "97% faster" to the step: the number is joined to the length that proves it |
| Distinctiveness | The line, the node and the step are Monad's own. With the names covered it is no template |
| Specificity | Passes the swap test in the drawing. Fails it in the words: "to upload a file" is not what was measured (finding 1) |
| Fit | Right: sober, exact, the limits as large as the rest |
| Simplicity | Nothing to take out |
| Coherence | The claim, the drawing and the label hold their edges, 84, 1184 and 1220 px. The name at the left leaves its group (finding 2) |
| Craft | Holds in light, in dark, in the PDF and at 1:1. Fails where the page is filled with another result (findings 3 and 4) |

Of the defaults, none was found.

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | Sizes, faces, inks and lengths are those of the tokens, held by `docs/slide_test.go`. The name leaves its level, against the signed rule (finding 2). The source and the name of the owner are in the primary ink, where the signed slides have the secondary: meant, and written in the design (finding 7) |
| Completeness | FAIL | Light, dark and paper: drawn, and right. A result where less is better, and a claim in its unit: not designed in the page to copy (findings 3 and 4) |
| Generativity | FAIL | The same two. A loss, five runs each and a gap of 11% hold (trials of the critic) |
| Accessibility | PASS | APCA, computed with the values of the tokens: words 96.8 in light and −96.0 in dark, runs 82.3 and −49.1, node 45.1 and −48.1, for the 45 asked of a graphic. Text of 36 px, for the 27 asked of a slide. The text alternative lists every run. The PDF is tagged, one page. A screen reader: NOT SEEN |
| Behaviour | NOT APPLICABLE | A still canvas |
| Words | FAIL | Findings 1 and 5 |

## Findings

"Now" and "waits for the user" say who can start each one. The manager session decided it on 2026-12-30, delegated by the user.

1. **The words promise more than was measured.** Important, concept. Waits for the user.
   - Place: label, first and third paragraph, in every render. Found by the critic.
   - Evidence: the slide says "to upload a file" and "To a far server, in a virtual machine". The study sends no file: it runs `iperf3` for 8 seconds, after 2 it leaves out, to another machine of the same test, behind a simulated line of 500 Mbit/s and 100 ms (`../monados/modules/network/benchmark/cable.py`, lines 25, 54 and 68; `../monados/docs/benchmarks/network.md`). The numbers are right.
   - Whose: the user confirmed the table of phrases ("they say the true thing", composition of media 3, "To decide"). What is new is that the study was read beside it. ADR 0115 already asks for the words of the study.
   - Fix, and what a yes covers: "Proposals that wait for the user", A.
   - Cost to the character: none; one more line in the label.
   - How it will be seen: **not tried** with these words. When it is made, look that the first paragraph keeps three lines, or the claim changes size, and that the condition takes two. The words of the critic, near to these, fit: `words-of-the-critic.png`.
2. **The name of NixOS is away from its level.** Important, composition. Now.
   - Place: `docs/slide.png`, x 84 to 301, y 817 to 844; the same in dark, in the PDF and from far. Found by both, and seen first by the manager session.
   - Evidence: its letters start 142 px under the level of 151, 5.4 capitals. The signed rule gives a word 2.9 capitals from its level at most, 76 px, and says that a name obeys the rule of a value ("Where a word may stand", composition of media 3). The signed slide "34% slower" draws this very case, with the name at its level, over the low run (`every-slide.png`, in the folder of composition of media 3). The page followed `docs/results.md`, "under its lowest run", which is the rule of a web page (ADR 0104).
   - Fix, drawn: the name stands under its level, at the start of its group: `name-at-level.png`. Where a run is so near under the level that the name would cover it, the name goes under that run, as "monados" does today. Write it in `docs/slide.md`, and let `docs/results.md` say that its rule is the one of a page. A test holds the 2.9 capitals: the rule was broken once before, on the signed design's second round, so words are not enough.
   - No choice is loosened: it brings a signed one back.
   - Cost to the character: none. The lowest run then stands alone (finding 8).
   - How it will be seen: the picture drawn again, in light and in dark; from far, "151" and "NixOS default" are read together.
3. **Where less is better, the step vanishes and nothing says so.** Important, execution. Now.
   - Place: `less-is-better-today.png`, at x 1184: a real result of the boot, 15.20 s to 7.50, filled in as `docs/slide.md` says. Found by the critic, seen again.
   - Evidence: `.step` takes its height from `--to` less `--value`. With the lower level last the height is negative, and the browser drops it. The proof of the claim is gone. The thin line from the node also has to end at the higher level, and no line of the page says it.
   - Fix: the step starts at the lower of its two levels, whichever is written first, and `docs/slide.md` says that the line from the node ends at the higher. Result, drawn with the two levels put in the right order by hand: `less-is-better-cured.png`, a step of 322 px. The style that no longer depends on the order: **not tried**. When it is made, look at the same result with the two levels in both orders: the two renders are the same.
   - No signed word is touched. Cost to the character: none; a win downwards gets its step back, as the data language asks: "the step is the size of the claim, up or down alike".
4. **A claim in its unit runs over the drawing.** Important, composition. Now.
   - Place: `claim-in-its-unit-today.png`. Found by the critic, seen again.
   - Evidence: "208 Mbit/s faster" is 1398 px wide in a column of 1064. It takes two lines, the node lands on the step and the claim stands beside the runs. It is the example of `docs/results.md`, 90 against 298. Of the 53 recorded results of this measure, 52 are at 100% or more, so their claim takes the unit.
   - The critic asked to change the reader. It is not needed: the reader already gives the second form, "208 Mbit/s", then "faster to upload…" (`internal/result/spoken.go`, `told`), and the signed slides use it ("896 MiB/s", "235 Mbit/s"). The page to copy never says it.
   - Fix: `docs/slide.md` says that the claim is one line, no wider than its column, and that where the word has no room it opens the label. **Not tried** on this page. When it is made, look at "208 Mbit/s" on one line, with the node at its foot, and at the label that opens with "faster". The signed form is in `.ai-docs/reports/systems/2026-12-24-composition-of-media-3/real-slide-read.png`.
   - No signed word is touched. Cost to the character: the word "faster" leaves the large type, as in the signed slides.
5. **The key is not true of the drawing.** Important, execution. Waits for the user.
   - Place: label, second paragraph. Found by both.
   - Evidence: "Each line is a run" stands beside twelve lines, and six of them are runs. The others are zero, two levels, two parts of the thin line, and the step, the heaviest of all. `.ai-docs/craft.md`, "Data": "the key is true at every point of the drawing".
   - Whose: the sentence came with the third round of the composition, which the user signed.
   - Fix, and what a yes covers: "Proposals that wait for the user", B.
   - Its distance from the lines, which the manager session saw: the column at the right is the route the user chose (ADR 0063), and stays. "Lowest first" beside the zero was drawn, `lowest-first-at-zero.png`: after "more is better" it reads as if the lowest were the best. Not advised.
   - How it will be seen: **not tried** with these words; near ones fit in two lines, `words-of-the-critic.png`. When it is made, look that no "3." is left alone on a third line, as "Each short line" did.
6. **The source has no address.** Important, composition. Now.
   - Place: label, fourth paragraph. Found by both.
   - Evidence: "in the network benchmark of monados" says a name and no place. The brief asks a slide for "where to find it", and that a piece which leaves out its method says where it is (criterion 2). The signed slides have an address on that line.
   - Fix: the date and the name of the benchmark, then a real address on its own line, and the same in point 5.4 of `docs/slide.md`. **Not tried.** When it is made, look that the address is on one line of 616 px, and open it.
   - Cost to the character: none. No choice is loosened.
7. **The four paragraphs of the label look alike.** Minor, composition. Now.
   - Place: label, x 1220 to 1833, y 84 to 676. Seen by the manager session and by the author; the critic judged one size for the whole label right, and did not speak of the ink.
   - Evidence: what the result is and where it comes from have one size, one weight, one ink and one space between them. The signed slides set the source and the owner in the secondary ink. The design of the page left it open, because that ink is for weight 500 or heavier (ADR 0018, decided by the user).
   - Drawn in six ways, `right-column-six-ways.png`: at 500 the source is heavier than the result, not lighter; at 400 it asks an exception to a choice of the user.
   - Fix, chosen by the manager session: the source goes to the foot, over "Monad". Same order, same ink: above is the result, below is whose it is. `source-at-foot.png`, `source-at-foot-dark.png`. In the PDF it is one page, with nothing lost and the same order when read as text: `source-at-foot-pdf.png`. On a phone 390 px wide the slide is an image whose label is in type of 7 px, before and after: `phone-now-and-source-at-foot.png`. A slide is not made for that size; the words are in the text of the page and in the text alternative.
   - Cost to the character: none. The space between the groups of a label is still an open point of its own (K21), and this does not settle it.
8. **The lowest run says no value.** Minor, composition. Now, with finding 2.
   - Place: `docs/slide.png`, x 84 to 233, y 797 to 809. Found by both.
   - Evidence: it is 40% under its median, and is what a careful eye asks about. Its 90 is only in the text alternative. The data language asks for the range under the name where the values are not all written (`.ai-docs/topics/design/data.md`, "The route").
   - Fix: "NixOS default, 90 to 154", drawn in `name-and-range.png`, whose source is also at 500, which is not part of this fix. The same for "monados, 297 to 301", **not tried**: a win and a loss are alike, so both or neither. When it is made, look that the second range ends before the tie.
   - Cost to the character: four numbers more to read. If they weigh too much in the picture, leave both out.
9. **The page is cut in a small window.** Minor, execution. Now.
   - Place: `small-window.png`, 1366 × 768: the label is cut after "to upload". Found by the critic.
   - Fix: a sentence in `docs/slide.md`: show the PDF, or the page in a window of 1920 × 1080. Nothing to draw.
10. **One thing has two names,** "NixOS" in the sentence and "NixOS default" in the drawing. Minor, execution. No fix advised.
    - Found by the critic. The short name is a member of the contract (ADR 0116). The long one in the sentence asks to rewrite "No run of NixOS is as fast" too, or the first paragraph grows to four lines and the claim changes size.
11. **In dark the runs are the quietest thing drawn.** Minor, execution. No fix advised here.
    - Place: `dark.png`. Found by the critic: −49.1 for a run, −52.3 for a thin line, −96.0 for the step. At 12 px against 2 the runs still come first, and the 45 asked is met. A lighter run is a change of a colour token, for every figure of Armorer, and starts from the foundations the user signed.

Not defects, decided by the user, so not counted:

- "97% faster" can be heard as 97% less time, when the time falls by 49%. The user chose per cent under a hundred and rejected a ratio (ADRs 0070 and 0111). The two values in the first sentence correct it.
- From more than about five picture heights the label reads slowly: `far-light.png`. One size for all that is read is a choice of the user (ADR 0096), and 36 px is over the 27 of the brief.
- A dark slide prints in light (ADR 0040).

### Proposals that wait for the user

The manager session takes them to the user, with the advice to accept all three. Until then the words of today stand.

**A. The words of the upload** (finding 1). Why: the sentence says "upload a file", and the test pushes traffic for 8 seconds with `iperf3` over a simulated line. The numbers are right; the words promise more than was measured.

| | Today | New |
| --- | --- | --- |
| the sentence | "to upload a file with monados than with NixOS: 298 Mbit/s, not 151." | "to upload with monados than with NixOS: 298 Mbit/s, not 151." |
| the condition | "To a far server, in a virtual machine." | "To a far server on a simulated line, in a virtual machine." |
| the short condition, on a cover and in a title | "far server" | "simulated line" |

One yes changes `results/monados.json`, the phrases of one measure, and with it everything that takes them: the slide, the cover and the title of this measure (`results/testdata/monados/says.json`), two rows of `results/generated/texts.md`, the example of `docs/results.md`, `docs/slide.html` and its title, and `docs/slide.png`. The signed sentence in `internal/result/testdata/signed.jsonl` stays as the proof of what was signed. The pages of monados do not take these words. With the yes, the phrases of the other measures are read again beside the docs of their studies.

**B. The key of the drawing** (finding 5). Why: half of the lines of the drawing are no runs, so a room cannot tell which ones to count.

| | Today | New |
| --- | --- | --- |
| the key | "Each line is a run, from the lowest; each value is the median of the 3." | "Each short bar is a run, from the lowest; each value is the median of the 3." |

One yes changes one line of `internal/result/spoken.go`, and with it every slide and every composed sheet: 23 slides and one sheet of the benchmarks of monados (`says.json`), the cases of `internal/result/testdata/canvases.jsonl`, `signed.differs.jsonl` beside it, which says where the reader leaves the signed words and why, `results/slide_test.go`, `docs/slide.html` and `docs/slide.png`. A cover and a web page do not have this sentence. `docs/results.md` says that a run is "no bar that stands on zero": its words for a run are read again in the same change.

**C. A line for `/implementa`,** "Write and prove" (findings 3 and 4). Why: the page to copy was tried with one result only, its own, and broke with the first two others.

> A file made to be copied is filled, by its own instructions alone, with two more real results before it ships: one that goes the other way, and one with the longest words; each copy is looked at.

## Character

What must survive the fixes:

- the one line from the foot of the claim, through the violet node, to a thick line exactly as long as the claim says;
- every run drawn, plain, on a drawn zero;
- the limits at the same size as the rest;
- one accent, once.

No fix above touches any of them.

## Before and after

The slide is new: there is no commit before to compare. Beside its design, the signed slide of the same form (`.ai-docs/reports/systems/2026-12-24-composition-of-media-3/real-slide-read.png`):

| Change | Better | Worse |
| --- | --- | --- |
| The value stands over the run of its median | the number touches the run it is read from | nothing |
| The name stands under the lowest run | nothing | it leaves its group when the runs are far apart (finding 2) |
| The source and the owner in the primary ink | the ink keeps its rule | the label is flat (finding 7) |
| The date of the runs is a day, not a month | who doubts can find the entry | nothing |
| No address | nothing | who doubts cannot reach it (finding 6) |

Of the fixes, today is `docs/slide.png`, and after are the renders named in each finding. The character holds in all of them.

## Independent critique

- Level: normal, because each door of the slide is two-way until 1.0.0.
- Critic: `.claude/agents/critic-visivo.md`, with an empty context.
- Count: 11 findings: 9 accepted, 2 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 261,332 tokens, 4.3 minutes.
- Author: findings 2, 5, 6, 7 and 8 were written before the reply arrived. The critic alone found 1, 3, 4, 9, 10 and 11.

### Brief

Word for word in `2026-12-30-docs-slide/critique.md`. It did not say which points the manager session had already seen, nor what the author had found.

### Reply

Word for word in the same file.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 1. Its fix waits for the user | the three lines of `cable.py` and the head of `network.md`, read | `held:` `.ai-docs/decisions/0115-a-piece-says-that-its-machine-was-virtual-in-the-words-of-the-study.md`: the disks were read again beside their study, the network was not. The next rung is the reading of proposal A |
| 2 | Accepted: findings 2 and 8. Its fix, the name beside the value, was drawn too; the signed place, under the level, was preferred, since it needs no room over the third run | the boxes read again on the page: 142 px, for 76 | `held:` `.ai-docs/topics/design/composition.md`, "A value, and the name of a group, stands on its level". Held once before: the next rung is the test of finding 2 |
| 3 | Accepted: finding 4, with another fix | the render looked at again; the 53 entries counted again, 97% to 307%, one under 100%; `told` read. That a new entry breaks this slide is not so: the slide holds its own numbers | `bar:` proposal C |
| 4 | Accepted: finding 3 | `less-is-better-today.png` and `less-is-better-cured.png` looked at; the height computed again, 322 px | `bar:` proposal C |
| 5 | Accepted: finding 5. Its fix waits for the user | the lines counted in `docs/slide.html`: six runs, six others | `held:` `.ai-docs/craft.md`, "the key is true at every point of the drawing" |
| 6 | Accepted: finding 6 | the brief, "What stays on each piece" and criterion 2; the signed slide | `held:` `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, criterion 2 |
| 7 | Accepted: finding 10, no fix advised | read in the page and in the contract | |
| 8 | Rejected as a defect | decided by the user: ADR 0111, "Decision", per cent under a hundred. The critic does not ask to change it | |
| 9 | Accepted: finding 11, no fix advised here | its script run again: −49.1, −52.3, −96.0 | |
| 10 | Accepted: finding 9 | `small-window.png`, looked at | |
| 11 | Rejected as a defect | decided by the user: ADR 0096, one size for all that is read | |

### Rebuttal

None: no finding of gravity blocking or important was rejected.

## Sources

- The brand file in Figma, read on 2026-12-30 through its connector: the cards of the foundations, the strategy, the brand alignment, the selected direction and the rules of colour. Read twice, at the start and before the report: the same bytes. "Use alignment, spacing and type to show what matters first and how the details relate."
- In the repository at `09682e7a`: `docs/slide.html`, `docs/slide.md`, `docs/results.md`, `docs/slide_test.go`, `internal/result/spoken.go`, `results/monados.json`, `results/testdata/monados/`; `../monados/docs/benchmarks/network.md`, `../monados/modules/network/benchmark/cable.py` and `../monados/benchmarks/results/network.jsonl`; `.ai-docs/crit.md`, `craft.md`, `critique.md`, `topics/design/composition.md` and `data.md`; the briefs of 2026-12-23 on the composition of media and on the data language; the design of 2026-12-25 on the structure of the rules; ADRs 0018, 0063, 0070, 0096, 0104, 0111, 0114, 0115 and 0116.
- The level references, saved on 2026-12-23 outside the repository: `type-deck-evans`, `type-deck-boe`, `type-deck-figma`, `type-deck-appleton`, `data-weissgerber-1`.
- The renders: Chrome headless shell 159.0.8154.112, the pinned one, at 1920 × 1080 and scale factor 1, driven by `internal/browser` in a scratch copy, or by its command line for the critic. The PDF is of the same browser, drawn at 96 dpi by pdftoppm; `pdf.png` with the grounds left out, as a print dialog does. `far-light.png` is 480 × 270, and the phones 390 px wide, reduced by ImageMagick.
- How each trial differs from `docs/slide.html`, so that it can be drawn again:

| Render | What changed |
| --- | --- |
| `name-at-level.png` | the `--value` of the name of NixOS, from 90.43 to 151 |
| `source-at-foot*.png` | the same, and `margin-top: auto` on the paragraph of the source, and no longer on the last one |
| `name-and-range.png` | the same name with "90 to 154"; the source and the owner in `color.text.secondary` at 500 |
| `lowest-first-at-zero.png` | "lowest first" after "more is better", and out of the key; the source and the owner as above |
| `less-is-better-today.png` | the boot of 14 December 2026, 41.5789 px for a second, `--value` 15.2 and `--to` 7.503 on the step |
| `less-is-better-cured.png` | the same, the two values of the step exchanged, and the line from the node at 15.2 |
| `claim-in-its-unit-today.png` | the words of the claim alone |
| `words-of-the-critic.png` | the words of findings 1, 5 and 10 as the critic writes them, the names beside the values, "90" under its run |

In `less-is-better-*.png` and `claim-in-its-unit-today.png` the label keeps the words of the upload: only the claim and the drawing are judged.

**Not verified.** The fixes marked "not tried" in findings 1, 3, 4, 5, 6 and 8. A command that wrote the pages of the last trials was not allowed, and was not run in another way. A real room, a real projector, a sheet of paper and a screen reader. Another browser: the slide was drawn in one.
