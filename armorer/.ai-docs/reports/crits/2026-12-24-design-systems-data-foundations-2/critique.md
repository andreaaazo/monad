<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Briefs and replies of the second crit of the data foundations, 2026-12-24

Word for word, but for two things: the home folder is written `~`, and any heading goes down. Each critic was started with one line: "Your whole brief is the file …: read it first, whole, and do what it says. Do not open any other file of that folder. Return your full reply as your final message." That file held its own part, then the common one.

## Brief A

You are critic A, the visual one. Your half: the creative rubric of `crit.md`, the craft of `craft.md`, and the level references, medium by medium (page, phone, table, slide, cover, sheet, README). Your scratch folder: ~/snap/chromium/common/armorer-data-crit-2/critic-a.

Order: first every render of the second round, before any other file, at its size of use, and in tiles at 1:1 where you judge pixels; write your first look, three lines; then the 29 findings, and each before beside its after; then the bar; then, only then, the rationale of the author: W/armorer/.ai-docs/reports/systems/2026-12-24-data-foundations-2.md. Read every word on every render as a stranger would. Compare side by side with the references at the same size, and say for each medium whether its level rose, fell or stayed.

## Brief B

You are critic B, the one of the system. Your half: the system rubric of `crit.md`, the checklist of `/revisiona` (both halves, for what a design can break), the tokens, the interface, the tests and the words. Your scratch folder: ~/snap/chromium/common/armorer-data-crit-2/critic-b.

Look at the renders of the second round first and write your first look, three lines; then the 29 findings; then the bar; then the rationale of the author, W/armorer/.ai-docs/reports/systems/2026-12-24-data-foundations-2.md, its `source/` and the ADRs 0038 to 0043. Try to break each fix: feed the contract `src/result.schema.json` and the reading `src/result.mjs` data that the author did not try, and say what each gives on a page, a slide, a cover and a sheet. Seed faults of your own, one for each finding that the first crit called blocking or important, and see whether the checks catch them. Check that each number and each word written on a render is true in its data, that every value comes from a token, that a claim of the report agrees with its render, that the plan ships an increment at a time, and that each test named can catch its failure. Check that the design holds on the works it starts from, read with `git show <branch>:<path>`: `worktree-type-foundations-landscape`, `worktree-space-and-shape`, `worktree-level-references`, and `origin/main`.

## Brief, common part

Work in English. Everything is in the worktree W = ~/Dev/monad/.claude/worktrees/data-language, project folder W/armorer. Today is 2026-12-24, commit 8d613fb.

What is judged: the second round of the data foundations of Armorer, the design system of Monad: the measures, the tokens, three components (the comparison with its shape on a canvas, the trend, the results table), before any code. It is a one-way door: the names of the tokens and the interface of the components are published. This is the SECOND AND LAST crit of the work. It looks only at the 29 findings of the first crit and at their fixes, before and after: is each finding answered, on every medium and every case it named; what did its fix worsen or break; did the character hold? A fault that a fix brought in, or that a fix claims to have closed and has not, is in scope. A new taste about what the first crit passed is not.

The 29 findings: "Findings" of W/armorer/.ai-docs/reports/crits/2026-12-24-design-systems-data-foundations.md (read only that section, and "Character", of that file, and not its critique.md, until you have written your findings).

The renders, every PNG at 1 px for 1 CSS px unless said:
- before: W/armorer/.ai-docs/reports/systems/2026-12-24-data-foundations/ ; the trials of the first crit are beside its report, in the folder of the same name;
- after: R2 = W/armorer/.ai-docs/reports/systems/2026-12-24-data-foundations-2/ :
  - pages, name = page-width-theme: `cases-1440-light`, `cases-1440-dark`, `cases-390-light`, `cases-320-light`, `cases-text-200` (text at 200%); `trend-1440-light`, `trend-1440-dark`, `trend-390-light`; `table-1440-light`, `table-1440-dark`, `table-1024-light`, `table-390-light`; `specimen-1440-light`, `specimen-1440-dark`, `specimen-390-light`; `forced-light`, `forced-dark` (forced colours);
  - states and edge data of the comparison: `states-wide`, `states-phone`, `states-phone-dark`, `states-least`, `edges-phone`, `edges-least`; `places` (the figures inside other layouts);
  - every real result through the same function: `every-wide`, `every-phone`, `every-least`, `every-table`, `every-slide`, `every-cover`, `every-sheet` (canvases reduced);
  - canvases: `slide-holds`, `slide-unclear`, `slide-too-little` (1920x1080), `cover-holds`, `cover-unclear` (1200x630, seen in a feed at 390 wide too), `sheet-two` (A4 at 96 px an inch), `print-1` to `print-3` and `print.pdf` (the web page printed);
  - `readme-light`, `readme-dark` (scale 2, shown at 288 px wide); `guides` (how to write and draw, done and not done);
  - `before-after-*`: the author's pairs.

The bar, each read whole: W/armorer/CLAUDE.md; in W/armorer/.ai-docs/: `crit.md`, `craft.md`, `agency.md`, `principles.md`, `critique.md`, `topics/design.md`, `topics/design/data.md`; the signed brief `reports/briefs/2026-12-23-data-language.md`; the chosen route `reports/directions/2026-12-24-data-language.md`; the review's checklist W/armorer/.claude/skills/revisiona/checklist.md. The level references are the images of ~/.local/share/armorer/references/ named with their level in `topics/design/data.md`.

The choices of the user, which are not defects (name a better practice, mark it "user's decision"): the colours (ADR 0018), the four type families (0028, 0029), the type language (0030 to 0032), the brief and the route of the data language (0033, 0034), no interaction, tokens named by the part of the drawing, a colour role for the step, the short step to 10%, pairs as differences, three components, "Not clear" at 112 px in one row on a cover (0039), one voice for one result (0041), when a trend holds (0042), the violet node only on the first result of an A4 page. The ADRs are in W/armorer/.ai-docs/decisions/; those of this round are 0038 to 0043.

Rules: read only, change nothing in W, start no long test, no `WebFetch`, never open W/assets/, and in Figma or anywhere else no page of its type; do not read session transcripts. Your scratch folder is named below; the source of the renders, with its fonts in place and already built, is ~/snap/chromium/common/armorer-data-crit-2/kit (copy it into your folder before you run or change anything; `./all.sh` takes about 30 s; `./shots.sh jobs/final-0.json shots` up to `final-3` make the renders; Chromium is a snap and opens only files under ~/snap/chromium/common/; at most 4 at once; stop only programs you started, by id). Put no name, address or project of the user in any request to the outside.

Each finding: its gravity by "Gravity and the verdict" of `crit.md`, its kind (concept, composition, execution), the number of the first crit's finding it concerns, the render and the place in it, evidence anyone can run again (a command with its output, a pixel, a count), the concrete fix, what the fix may cost the character, how the fix will be seen, and how sure you are (verified, reproduced, inferred). Number your findings, the gravest first. Then a table of the 29: answered, partly, or not, each with its proof in one line. Say also what is right, one line each, and what you could not check. End with a line "Tools:" naming the tools you used.

The question: find what is wrong. Each finding with evidence anyone can rerun. Does this round do what was asked, no less and no more?

## Reply A

I was given: the renders of round 2 and round 1, the kit that makes them, the brief of this crit, the bar, the ADRs, and the author's rationale (opened after my first look and my draft findings). I was not given: a person to test with, paper, a browser other than Chromium, the branch of the composition of the media, or critic B's work. No verdict of the author was used.

Tools in this run: Read, Bash, WebSearch, SubagentHandback.

### First look (written before the bar and the rationale)

1. It says what monados measurably gains, loses, or leaves undecided, with every run drawn as a short line against zero.
2. It speaks to engineers who distrust benchmarks.
3. It differs by one thin step with a violet node that joins two medians only when a written rule holds, and by a "Not clear" as large as a win.

### Answer to the question

The round does nearly all that was asked and adds little that was not. The drawing is better, and the character held.

- By my count 23 of the 29 are answered, 6 partly (1, 6, 9, 11, 13, 15), and none is untouched.
- No finding is blocking. Six are important, and four of those are faults of words, not of form.
- All six are small fixes. None needs a new direction.

### Paths and commands

- R1 = `~/Dev/monad/.claude/worktrees/data-language/armorer/.ai-docs/reports/systems/2026-12-24-data-foundations/`
- R2 = the same with `-2`
- K = `~/snap/chromium/common/armorer-data-crit-2/kit`

### Findings, the gravest first

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **The guide's model sentence prints "undefined" where the claim belongs** (first crit 11, 6, 21). It is the "Done" example people will copy, and it teaches a broken claim. No check reads this page. | important | execution | R2 `guides.png`, y about 3105, "In a sentence: holds", Done | "undefined in the speed to read a large file: 1,291 MiB/s…". `grep -l undefined K/out/*.html K/canvas/*.html` returns only `out/guides.html`. Cause: `K/src/guides.mjs` reads `R.read(D.up).claim`, but the claim is at `verdicts[lead].claim`. `grep -n guides K/src/checks*.mjs K/src/expect.py` returns nothing. | verified | A render of the page with "+896 MiB/s" there |
| 2 | **The covers lost their subject** (4, 3, 22). Round 1 lacked who; round 2 gained who and lost what. "51% less, in s: monados 7.50, NixOS 15.20" could be a boot, a copy or a passphrase. Different results look the same. The contract never asks for the measure, so nothing refuses these covers. | important | concept | All 71 pieces of R2 `every-cover.png`. `cover-holds.png` is weaker too: "less MiB/s in writing", where the slide and sheet say "to write the programs". R1 `cover.png` said "to read a large file". | `needs()` in `K/src/result.mjs` lists names, conditions, unit, statistic, count, claim and direction, not the measure. In `every()` of `K/canvas/pieces.py` the cover branch never uses `d["measure"]`. "48% less, in MiB: monados 209, disko 400" occurs 3 times word for word. | verified | A reader with only one of these covers who says what was measured |
| 3 | **The ice trend compares months by per cent and never writes the change in km²** (1). The rule this finding put in `craft.md` says that, for series from different levels, "a share in per cent stands beside the change in that unit, never in its place". The first crit's fix asked for −2.5. June and December have only a per cent, with no levels and no drawing. The axis is in million km², so the claim cannot be read off the step. | important | concept | R2 `trend-1440-light.png`, `trend-390-light.png`: sentence and both heads | The text of `K/out/trend.html` holds neither "2.52" nor "1.44" nor "2.5". `git log -S'a share in per cent stands beside the change' -- armorer/.ai-docs/craft.md` gives 6eb6d71, the commit of the first crit. | verified | The change in million km² on the page |
| 4 | **In the table, a step that leaves the first group is drawn from the middle one** (9). The step starts beside `saving`, which is "not clear", and drops to `fast`, so it reads as saving to fast. It measures NixOS default to fast, 64 to 0. The comparison says "Each step is from the NixOS default" at its foot; the table never does. | important | composition | R2 `table-1440-light.png`, Sound, "Wait for the card after a silence", y about 2290; the same row in `table-390-light.png` and `table-1024-light.png` | `grep -c "Each step is from" K/out/table.html` gives 0; `states-phone.html` has it. In the image the thin line begins at the right end of the runs of `saving`. | verified in words and render; the misreading is inferred | A stranger who says "from the NixOS default" from the table alone |
| 5 | **On a canvas, a claim with a long unit has no unit in its sentence** (6, 24). ADR 0041 says that such a unit "leaves the claim and opens its sentence". On 4 slides and 4 sheets the giant "86,776" is followed by "less. VM image after random writes: 2 fragments…". The generated sentence is broken on every piece that holds: "51%" then "less. Passphrase asked after…". | important | execution | R2 `every-slide.png`, `every-sheet.png` | In each of `K/canvas/every-slide.html` and `every-sheet.html`, "86,776" is a claim 4 times and no proof opens with "fragments". `given.mjs` passes `left`; `pieces.py` never reads it. The page is right: `table-1440-light.png` has "−86,776 fragments". | verified | A canvas that opens "fragments less" |
| 6 | **Covers still do not say that the runs are sorted** (15). The first crit named "both covers". Three rising lines still look like growth on the piece most often seen alone. The report lists the finding as answered while writing "a cover does not say it", with no reason. | important | composition | R2 `cover-holds.png`, `cover-unclear.png`, `every-cover.png` | Neither "lowest" nor "order" is on any cover. There is room: `width("0, lowest first", 56)` from `K/canvas/measure.py` is 321 px, in a drawing of 366. | verified | A signed decision that covers may omit it, or a trial where it covers a mark |
| 7 | **A trend comes apart when a product places it** (20, and the claim that eleven places were tried). It returns its drawings and its foot as two loose siblings. In a grid the foot, which holds the unit and the rule, lands under the disk comparison, 1 column away from the ice. In a flexible row it becomes a second column. | minor | execution | R2 `places.png`, "in a grid of two columns" (y about 2060) and "a trend in a flexible row" (y about 3930) | In `K/out/places.html` the wrapper of the test is `display:contents` and holds a `div.d-trend`, then a separate `p.d-note`. `places.txt` reports 0 faults on it. | verified in the render; a real product is inferred | One root element, or a rule that a trend must be wrapped |
| 8 | **The value of a median still changes side on canvases** (13). Every value now touches its own level, which was the main point. The "one place" was not reached: on `slide-unclear` "580" is at the far left above, "560" at the far right below. | minor | composition | R2 `slide-unclear.png`, `cover-unclear.png`, `every-cover.png` | Counted from the SVG of the 71 covers: 93 values over their level, 49 under, and 35 covers have one of each. | measured | A rule that gives one side, or proof that the other side was always taken |
| 9 | **The README image is more than half empty, and a range now breaks** (3, 15). The images are 576 × 1800 px with the last ink at row 827. Embedded as they are, they push the text of the README a screen down. "1,225 to / 1,364" now takes two lines; in round 1 it took one. | minor | execution | R2 `readme-light.png`, `readme-dark.png` | Last inked row: 827 of 1800; R1: 719 of 768. The jobs `readme-light` and `readme-dark` in `K/jobs/final-0.json` and `final-1.json` have no `"full": true`, which other pages have. | verified | Images cut to their content |

#### Fix, cost to the character, and how it will be seen

1. Read `verdicts[lead].claim`. Make the text checks read every published page, `guides` included, and refuse "undefined", "NaN" and "null". Cost: none. Seen by: the page, and a planted fault that is found.
2. Make the measure a required item of `needs()`, with a short form written as data beside the long one, as conditions already have. Its first row then says it: "34% / less, writing the programs:" (622 px in a room of 614, so shorten to "less to write programs:"), or "Not clear / Large file, written, MiB/s:" (593 px). 59 of the 83 measures already fit one row as they are. Refuse the cover when it does not fit. Cost: the unit moves to the zero ("0 MiB/s") or to the values, or one more row is used. Seen by: a stranger naming what was measured, from the cover at 390 px.
3. Keep −35%, by ADR 0041, and write the change beside it: "−35%, 2.52 million km² less in September: 4.77, from 7.29". Heads: "7.29 to 4.77, −2.52 (−35%)" and "15.94 to 14.50, −1.44 (−9%)". Give June and December both forms, or drop them. Cost: a few figures. Seen by: subtracting the two levels on the axis and finding the number on the page.
4. Put "Each step is from the NixOS default" in the sentence above the Sound table, taken from the same words as the comparison. If the row allows it, begin the step at the first group, passing under the second as the trend already does. Cost: one line of words. Seen by: a stranger asked "from what to what?".
5. Read `left`: "86,776 / fragments less in the VM image after random writes: 2 with monados, 86,778 with the disko default." Use the phrase of each result, not its row label after a full stop. Cost: none. Seen by: `every-slide` read aloud.
6. Write "0, lowest first" at the zero of a cover, or sign the exception. Cost: two words. Seen by: a reader who does not say "it rose".
7. Return one `figure` whose `figcaption` is the foot. Cost: none. Seen by: the two places again.
8. Prefer over; go under only when a run or the step takes the place, and keep both values of a piece on the same side when both can be. Cost: some room above. Seen by: the count again.
9. Capture at the height of the content, and let the range keep one line or drop to 4 characters less with "1,225–1,364". Cost: none. Seen by: both images in a README.

### User's decisions, not counted, with the better practice

- **March (ADR 0042).** Its step has the same weight at −9% as one the other two pages would call "not clear" under their 10%. The page says its own rule. Better practice: say why the rule differs, in half a sentence.
- **Only the first result of an A4 page has the node.** `guides.png` states the exception now, in words.
- **Sign on a page, word on a canvas** ("−34%", "34% less"). ADR 0041 writes the signed form for canvases too. The report explains the difference; the ADR should say it.

### Level against the references, by medium

| Medium | First crit | Now | Why |
| --- | --- | --- | --- |
| Page, comparison | above `data-guardian-g7mmN` | rose | Title, claim and sentence read in one line of sight; every even run is kept. It has the intent of `data-weissgerber-1` plus a verdict |
| Phone, comparison | at or above `data-guardian-nfyo5-390` | rose a little | Same form, with order and condition said |
| Trend | ordinary | rose to good | The title says the finding as `type-deck-boe` does, and the step points at it. Still below it: the unit is only at the foot, and the change in it is missing |
| Table | at `data-ons-table`, below `govuk-table` | stayed on a wide page, rose on a phone | One ink instead of two greys, and shorter blocks. The step of three things (finding 4) holds it back |
| Slide | win at `type-deck-boe`, "Not clear" below | rose | "Not clear" now has order, reason and condition. The generated ones are weaker than the four written by hand |
| Cover | between `data-bench-polars` and `type-cover-vercel-kernel` | stayed | It gained names and an honest "Not clear", and lost its subject. `type-cover-vercel-kernel` says its subject first |
| Sheet | below `type-nature-page` | rose, still below | It now has a title, "How it was measured" and "How sure it is"; the plate stays thinner |
| README | not judged by medium | rose | Claim, order and condition are in it; the empty half is finding 9 |

### The 29

| # | State | Proof |
| --- | --- | --- |
| 1 | partly | The false claim is gone and the statistic is named; the change in km² is missing (my 3) |
| 2 | answered | "Ten runs", "Pairs", "Four runs each": the level has its own thin line and each run keeps its value |
| 3 | answered | "without AES" and "simulated disk" on `slide-holds`, `sheet-two`, `readme-light` |
| 4 | answered | `cover-holds`: "monados 357, disko 540"; the subject went (my 2) |
| 5 | answered | Two claimed series with the step; at 390 px both plots take about 700 px, under 844 |
| 6 | partly | One amount on page, slide and cover; the long unit is lost on canvases (my 5) |
| 7 | answered | No large text on the last two cases of `cases-1440-light` |
| 8 | answered | One schema, 32 states; its unit tests pass here, 16 of 16 |
| 9 | partly | Each later thing is judged in words; the table's step reads from the wrong thing (my 4) |
| 10 | answered | `edges-phone`, `edges-least`: drawn or refused, none crosses its zero |
| 11 | partly | The checks read words and find their planted faults (`all.log`), but not on `guides`, which has one (my 1) |
| 12 | answered | "Thirty results" are lines again in `states-least` |
| 13 | partly | Each value touches its own level; the side still changes (my 8) |
| 14 | answered | "needs 10%" beyond the cap, "−7%" and "+9.9%" under the name |
| 15 | partly | Page, slide, sheet and README say it; covers do not (my 6) |
| 16 | answered | "0 ms, no difference" and "0%" on their lines |
| 17 | answered | Decimal comparison; its unit test passes here |
| 18 | answered | A page measure asked on a slide is an error; its unit test passes here |
| 19 | answered | `mark.node` and `mark.ring` exist; the rest is listed as computed; not audited line by line |
| 20 | answered | Claim to sentence is 16 px of ink on `table-1440-light`, was 44; the 1.5 lines have a written reason |
| 21 | answered | Title above, then claim beside a sentence that starts from it, at 1440 and 390 px |
| 22 | answered | 71 covers, 77 sheets and 76 slides whole; `pieces.py` run again here gives the same numbers |
| 23 | answered | `forced-light`, `forced-dark`: system inks, both schemes, the trend too |
| 24 | answered | "−86,776 fragments, better" in the table |
| 25 | answered | Runs at zero stand off the rule in "Written by reading the game again" |
| 26 | answered | Both names over the runs in the head |
| 27 | answered | "Flux Blue" under its line in `specimen-1440-light` |
| 28 | answered | "one mark a result" and "one mark a year" |
| 29 | answered | Names and differences share a line; blocks are clearly shorter in `before-after-table-390`. The exact 2644 px was not measured again |

### Character, runner-up, what is right

- **Character:** it held. Level runs broken by one thin step, the cut that lets them be counted, the zero always drawn, one violet node, no box and no legend, one form from a table row to a slide. The step on the trend makes it stronger, since the idea now works over time too. None of the fixes above touches it.
- **Runner-up:** the strongest case is for the cover in two rows at 158 px, "Not clear" as large as a win. It keeps the most honest promise of the system on the piece that travels furthest, and the extra row could be the subject's. It loses because the composition refused 5 of its 27 real results that way; the user decided for 112 px.

Right as it is:

- "Not clear" keeps the size, weight and place of a win on slide and page.
- On `cover-unclear` the axis line starts under the "r" of "clear" and does not cut it.
- The even-group level is the best new detail: small, exact, and readable without a key.
- The A4 sheet's headings make the method findable; they were not there before.
- The table on a phone loses no row and no range.
- Dark theme and forced colours keep every mark apart.
- Text at 200% loses nothing in `cases-text-200.png`.

### What I could not check

- A stranger's reading: every "misread" above is inferred.
- A real phone, paper, a screen reader, another browser, and the README on GitHub's own clients.
- The composition's branch: if its words for a cover are signed there without a subject, finding 2 is the user's to settle, and the practice of `craft.md` ("names what it compares") is against it.
- Contrast was not recomputed, and the browser checks were read from `all.log`, not run again. I ran again `pieces.py` and the two files of unit tests, in a copy.

Nothing in the worktree was changed; my copies are in `~/snap/chromium/common/armorer-data-crit-2/critic-a/`.

Tools: Read, Bash (Python with Pillow and NumPy, Node, grep, git log), SubagentHandback. WebSearch was not used.

## Reply B

Critic B, the system half. I was given the brief, the renders, the 29 findings, the bar, and then the author's report, its `source/` and ADRs 0038 to 0043. No verdict of the author was in the brief. I did not open `critique.md`.
- One departure from your order: I read the schema and `result.mjs` together with the 29 findings, before the bar.
- R2 = `~/Dev/monad/.claude/worktrees/data-language/armorer/.ai-docs/reports/systems/2026-12-24-data-foundations-2`.
- K = `~/snap/chromium/common/armorer-data-crit-2/critic-b/k`, my copy of the kit. Every probe is there and reruns. Nothing in W was changed.

### First look (renders only)
1. It says: here is every run, and here is whether the difference is real. It speaks to technical readers who distrust benchmark charts.
2. What makes it different: level lines broken by one thin step with a violet node, and "Not clear" as loud as a win.
3. What jarred at once: covers that read "Simulated disk, of 3" (`every-cover`), and slides that read "51% less. Passphrase asked after, median:" (`every-slide`).

**Verdict: revise.** One blocking finding stands. The form and its character held. What fails is the new claim of this round, that every word comes from the data and a false piece is refused.

### Findings

| # | Finding | Gravity, kind, first crit's no. | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A trend that does not hold prints "It holds".** The foot is written whenever `claims` exists and never reads the verdict. | Blocking, concept. Nos. 1, 5, 11 | `src/figure.mjs`, `trend`, `foot`: `r.claims ? "… It holds: no … passes …" : ""`. `node src/zz3.mjs` uses the author's real Wi-Fi data with `claims:{ends:10, series:["NixOS default","saving"]}`. Both verdicts are `mixed`. The render `K/zzshots/zz.png` reads "255 to 250, not clear", and under it "It holds: no result of one passes a result of the other". | reproduced | A trend with a `mixed` verdict whose foot does not say "It holds" |
| 2 | **The guide of how to write prints "undefined".** | Important, execution. New, from the fix of 6 and 8 | `R2/guides.png`, "In a sentence: holds", Done: "undefined in the speed to read a large file: 1,291 MiB/s…". `src/guides.mjs` reads `R.read(D.up).claim`, which does not exist. | verified | The word absent from the image |
| 3 | **The refusal does not guard what a piece says.** It looks for loose substrings, so false slides and covers are accepted. | Important, concept. Nos. 3, 4, 6, 11 | `cd K/canvas && python3 zz.py`, all ACCEPTED: medians swapped ("395 with monados, 1,291 with the disko default" under "896 MiB/s more", `K/zzshots/zz-swap.png`); "The runs of one mix" on a result that holds; "No run of one passes a run of the other: monados wins" on a mixed one; "Not only on a processor without AES, nor only with a simulated disk". | reproduced | The same script refusing them |
| 4 | **Two things that share a first word pass as named.** `needs()` accepts the first word alone. | Important, concept. No. 4 (was blocking) | `node src/zz2.mjs`: things "monados fast" and "monados saving". The words "monados 15, monados 10" pass, and so do words naming "monados" once. The name "one" is met by "one run". | reproduced | `lacks()` throwing on those words |
| 5 | **The value on a level's own line can be false.** With whole-number runs, digits are forced to 0. | Important, concept. No. 2 (was blocking) | `node src/zz.mjs`: runs 1, 2 against 4, 5 have levels 1.5 and 4.5, printed "2" and "5". The mean of 1, 2, 2 prints "2". For 10, 11 against 20, 21 the page writes 11 and 21 beside "+95%", which a reader finds to be 91%. Render: `K/zzshots/zz.png`, lower half. `expect.py`, `digits_of`, has the same rule, so the "independent" check agrees. | reproduced | A level of 1.5 printed 1.5 |
| 6 | **Inputs the contract accepts give nonsense, a crash with no name, or broken markup.** | Important, execution. Nos. 8, 10 | List below the table. | reproduced | Each refused by name, or drawn right |
| 7 | **The README image fails the design's own contract, and nothing notices.** | Important, execution. Nos. 3, 11 | `node src/zz4.mjs`: `readme-light THROWS … leaves out the statistic, "median"`. `lacks()` has no caller outside its tests. The canvases use a second copy, `lacking` in `pieces.py`; pages and README use none. The report says a piece without its words is refused. | verified | A call to `lacks` in `build.mjs` |
| 8 | **The page sentences of trends, two outcomes and tables are typed by hand.** ADR 0040 says every word comes from the one reading. | Important, concept. Nos. 1, 6, 8 | `node src/zz5.mjs`: `proof()` throws a TypeError for the ice and for two outcomes. `build.mjs` types "the last ten years", "1979 to 2026", "median of 3 moves", "Medians of 3 runs each", "with a simulated disk". A title is free text too: `unclear: "two is the winner, twice as fast"` is accepted, though the report says such words "cannot be typed". | verified | A reading that returns those sentences |
| 9 | **The checks miss 11 of my 20 faults**, some on findings called closed. | Important, execution. Nos. 5, 10, 11, 20, 21, 25 | List below the table. `node src/checks.mjs seeds; python3 -I src/report.py checks/seeds`: "20 seeds, 11 missed". No check opens `guides`, and only 6 canvases are checked, not the 224 whole pieces. | reproduced | The same seeds found |
| 10 | **20 of 71 covers say "Simulated disk, of 3"**, which means nothing. 10 say "in per second:". | Important, composition. Nos. 4, 22 | `R2/every-cover.png`, first row, fourth cover. `grep -o "Simulated disk, of 3" canvas/every-cover.html \| wc -l` gives 20. The contract asks for it: `or: "of 3"`. | verified | A reader who says what "of 3" counts |
| 11 | **A miss and its rule are written in two units.** | Important, execution. Nos. 14, 6 | `zz.mjs`: "It does not hold: 3%, and the rule asks 5 ms"; "4 points, and the rule asks 10%". 4.96 against 5 with `digits: 0` gives "5 ms, and the rule asks 5 ms". | reproduced | Both in one unit |
| 12 | **In a table the difference can disagree with its row.** | Minor, execution. No. 6 | `zz.mjs`: a row reads 10.40 and 35.60, "+26 ms"; subtracting gives 25.20. The row takes the most digits of its group, the difference its own. ADR 0041 promises the subtraction works. No real row does it today. | reproduced | A row that subtracts right |
| 13 | **The list of values outside the tokens is not complete.** | Minor, execution. No. 19 | The report calls 3 px "the one number by hand". `figure.mjs` holds `TEXT = 18`, `LINE = 28`, `NARROWEST = 284`; `data.css` has the 2 px floor and the 1.3 ratio; `build.mjs` has claim sizes 58, 98, 138. If the text size moves, the planned places are wrong. | verified | Those read from tokens |
| 14 | **The kept README images are more than half empty.** | Minor, execution | `python3 -I zzimg.py`: 1,800 px tall, last ink at row 827, both themes. As shipped they would leave about 486 px of blank in a README. | verified | A cropped image |

**Cases of finding 6** (`zz.mjs`, `zz2.mjs`):
- A `missing` second thing gives `proof()`: "NaN ms with two, NaN with one. Medians of 0 runs and of 2. **It holds.**"
- Runs of 5e-7 s are written "NaN s".
- `digits: 0` on 0.2 and 0.45 claims "+0 ms", holds.
- `rule: {apart: false}` alone is accepted: any difference that is not zero holds, and the page writes "A difference holds when ."
- A least alone writes "It holds: ."
- A trend with `claims` and no `rule` or `statistic` passes the schema, then dies with "Cannot read properties of undefined".
- `missing` in outcomes or in pairs dies the same way.
- A name `a <4 KiB>` and a measure with quotes enter the HTML unescaped. A condition can add an attribute: `aria-label="m, ms, x" onclick="y"`.
- "querys", "batchs", "processs".

**The 11 missed seeds of finding 9:**
- The trend's step drawn over the values (5).
- Every name made invisible (10).
- The gap from claim to sentence, and the gap between sections (20).
- The title placed after the claim (21).
- The 3 px that keep a run off its rule, removed (25).
- The README claim changed to +986 (3, 6).
- The source of the ice changed.
- For a screen reader: a wrong unit, a dropped condition, and a table hidden outright.

Screenshots show that all six of these that are CSS changes move pixels. The nine found: title, trend node, third verdict, README condition, one-run sentence, dots, displaced value, real miss, moved zero.

#### Fixes

| # | Fix | Cost to the character | How it will be seen |
| --- | --- | --- | --- |
| 1 | Write the reason from each verdict, with the least when the study sets one (ADR 0042 asks it, and today it is never written). Add the state "a trend that is not clear". Write the expected foot in `expect.py` from the verdict: today it holds the same fixed sentence. | none | that state rendered, and the foot swapped as a planted fault |
| 2 | `verdicts[0].claim`; fail the build on "undefined" or "NaN" in any page | none | `guides.png` again |
| 3 | The reading returns the whole sentence, or typed slots for each value with its thing and for the reason; the piece only places them | less freedom in canvas wording | the pieces of `zz.py`, all refused |
| 4 | A short name is its own field, unique in a result; match whole words | none | two things with one first word, on a cover |
| 5 | Print a level with the digits it needs, up to one more than its runs, or refuse | a decimal on some even groups | states with 1, 2 and a mean of 1, 2, 2 |
| 6 | Require `rule` and `statistic` with `claims`, and one of `percent` or `least`; check `missing` before the kind is read; escape every word; a field for the plural | none | each case as a test |
| 7 | One gate, called by every maker of a piece; "median of 3 runs each" in the README image | one word | a README with the word dropped is refused |
| 8 | `proof()` for trend, outcomes and tables; report the title as an open limit, since a title is prose | none | the ice sentence changes when `ends` does |
| 9 | Add the 11 seeds; check distances against the space tokens, the names in the accessibility tree, the ink of names, and `guides` | none | 0 missed |
| 10 | Keep "of 3 runs" whole or drop it whole; give "per second" its own cover form | none | a reader of the cover alone |
| 11, 12 | The miss in the unit of the rule; one number of digits for a row and its difference | none | those two cases as states |
| 13, 14 | Read text and line from the type tokens; crop the image to its content | none | change the text size, and the places still hold |

### The 29 findings

| # | Answer | Proof |
| --- | --- | --- |
| 1 | partly | The ice is true: 7.29 to 4.77, −35%, and all four months hold when computed again. The next trend can lie (finding 1). |
| 2 | partly | Runs keep their values ("Four runs each"). The level's value can be false (5). |
| 3 | partly | Slide, sheet and README say the condition. The gate accepts its denial (3), and does not run on the README (7). |
| 4 | partly | Both names on every cover drawn. Names with one first word pass (4). |
| 5 | yes | The step on both months, which stand close together at 390 px. |
| 6 | yes | One claim on page, slide, sheet and cover for the same result. |
| 7 | yes | No large text on the last two cases. |
| 8 | partly | All 32 states come from the schema; it also accepts results that crash (6). |
| 9 | yes | "Three things" judged both ways; a fourth refused; my wrong verdict was found. |
| 10 | partly | The first crit's cases are closed; new ones open (6). |
| 11 | partly | The first crit's faults are listed as found in the shipped checks; 11 of my 20 are missed (9). |
| 12 | yes | "Thirty results" are lines at 284 px; my dots were found. |
| 13 | partly | Right on pages. On `slide-unclear` 580 stands above at the left and 560 below at the right, so the side still changes when a line is in the way. |
| 14 | yes, for per cent | "needs 10%" and "−7%", "+9.9%". Mixed units remain (11). |
| 15 | partly | Page, slide, sheet and README say it. A cover does not, and the report says so openly. |
| 16 | yes | "0 ms, no difference" and "0%" on their lines. |
| 17 | partly | Exact in this work (test passes). `history.py` is left as a note. |
| 18 | yes | Asking a slide or a cover for a page measure is an error (unit test). |
| 19 | partly | Node and ring are tokens; other numbers are not listed (13). |
| 20 | partly | The claim now stands near its sentence, and the reason for 1.5 lines is written. No check holds the distances (9). |
| 21 | yes | Title, then claim beside its sentence. No check holds the order. |
| 22 | partly | Whole pieces, but with broken words on 20 covers (10), and unchecked against the data (9). |
| 23 | yes | System inks in `forced-light`, the trend too. |
| 24 | yes | "−86,776 fragments". The published page of the disks is left as a note. |
| 25 | yes | The run is off its rule. No check holds it. |
| 26 | yes | Both names over the runs. |
| 27 | yes | "Flux Blue" sits as the others do. |
| 28 | yes | "one mark a result", "one mark a year". |
| 29 | yes | Name and difference on one line, nothing dropped. I did not measure the 2,644 px. |

### The runner-up
The strongest case is for verdict and words written by a person. ADR 0040 says a typed claim loses because it can be false. Today that is still so: titles, canvas sentences, trends and tables are typed, and the gate accepts false ones. The chosen option wins only once finding 3 is fixed; until then it gives the same risk with more confidence.

### Does it do what was asked?
- **Less:** 14 of the 29 are partly answered. Most of these share one cause: the reading is right, but the pieces do not have to use it.
- **More:** nothing I would remove. The contract, the media lists and the eleven places all answer findings.

### Right as it is
- Character held: level runs, cut, zero, one node, no box and no legend.
- No verdict I computed from the real results is wrong. Exactly 10% holds and 9.9% does not.
- The rule of the ice is computed, and "most" is refused when another month changes more.
- A page measure on a slide, a medium spelt wrong and a forgotten list are refused by name.
- The printed table repeats its head on the sheet I looked at.
- Page numbers I compared on cases, trend and table match their data, apart from ordinary rounding.
- The plan ships one part at a time, contract before drawings, and names what it waits for.
- "Not clear" at 112 px agrees with the third round of the composition (`f8c6197`, whose ADR 0048 is superseded by 0050). The report cites the older `22564d2`; bring that source up to date.
- User's decisions, not counted: the node on the first A4 result only, the thin line where nothing holds, the token names.

### Not checked
- A screen reader, paper, another browser, scale factor 2.
- I did not rerun the author's whole suite: I read its shipped results and ran only my own seeds.
- The third-round engine of the composition with this contract; the space and type branches beyond their latest commit; the 60 contrast pairs.
- Renders I did not open: most dark ones, `edges-least`, `states-least`, `states-wide`, `every-phone`, `every-wide`, `every-least`, `every-table`, `cases-320`, `table-1024`, `cover-holds`, `print-1` and `print-3`.

Tools: Read, Bash (Node, Python with Pillow and NumPy, Chromium headless by the kit's scripts, git show), SubagentHandback. I also had WebSearch and did not use it.

## Rebuttal

None: no finding was rejected.
