<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Critique of the routes of the icons, 2026-12-23

The brief and the reply, word for word. The verdicts are in `.ai-docs/reports/directions/2026-12-23-icons.md`. The critic saw the routes before their corrections, numbered 1, 2 and 3: they are C, A and B. No finding of gravity blocking or important was rejected, so there was no rebuttal.

## Brief

Judge three creative routes for the icons of Armorer, the design system of Monad, before the client chooses one: how the four signs of state are drawn, and how an icon stands beside its word. The three are numbered 1, 2 and 3, on the same pages with the same words.

The request, as the user gave it: explore the creative direction of the signed brief, `/home/andreaaazo/Dev/monad/.claude/worktrees/icon-landscape/armorer/.ai-docs/reports/briefs/2026-12-23-icons.md`, and bring three routes to choose from. The deliverable the brief asks for: "three routes, on the two pages of the type route, computer and phone, one page of A4 and one slide, with a list where states and actions repeat."

All renders are in `/home/andreaaazo/snap/chromium/common/armorer-icon-routes/crit/`.

**First, before any other file**: open `blind.png`, three rows of four signs in grey at 18 px, scale 1, with no words. Write, for each row, what each of the four says to you, left to right, how sure you are of each, and what else it could be. Do not go back to change these answers.

Then the renders, each at its size of use, light unless named dark, scale 1:
- Side by side, routes 1, 2 and 3 from the left: `side-list-light.png`, `side-list-dark.png`, `side-note.png`, `side-paper-grey.png` (part of a page of A4 at 96 px to the inch, in greys), `side-phone.png` (390 px wide), `side-squint.png` (the list blurred by 4 px).
- For each route, in `1/`, `2/` and `3/`: `product-light.png`, `product-dark.png` (1440 px wide), `product-phone.png` (390); `evidence-light.png`, `evidence-dark.png` (1440), `evidence-phone.png` (390); `a4.png`, `a4-grey.png` and `a4.pdf` (A4); `slide-1280.png` (a slide as seen at 1280 px); `signs.png` (the four signs enlarged, in use, beside the 14 common icons, at 16, 18 and 20 px, softened, in grey); `stylescape.png` (a board, 1920 × 1080, with the line of the idea). Route 3 has `a4-ink.png` too, the page of A4 in one ink.

Write your first look of each route. Only then open `rationale.md`, in the same folder.

The bar, each read whole, in `/home/andreaaazo/Dev/monad/.claude/worktrees/icon-landscape/armorer/`: `CLAUDE.md`; `.ai-docs/crit.md`; `.ai-docs/craft.md`; `.ai-docs/agency.md`; principles 19 to 21 of `.ai-docs/principles.md`; the signed brief above, with its ten criteria and its level references; `.ai-docs/topics/icons.md` and `.ai-docs/topics/design.md`. The level references, as images: `/home/andreaaazo/snap/chromium/common/armorer-icon-routes/kit/refs/` and the folders the brief names.

The questions. Find what is wrong in each route, each finding with evidence anyone can rerun, and name the route it belongs to. Does each do what the brief asks, no less and no more? Does each pass the swap test? Judge criteria 1, 3, 5, 6 and 8 of the brief by your eyes, route by route. Are the three different by construction, or is one a variant of another? Then rank the three, first to last, with the reason of each place, and give the strongest case for each one you did not put first.

The rules: read only; no `WebFetch`, no long test; nothing written in the working tree, and anything you compose goes in a new folder under `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/critic/`. To measure how alike two signs are: `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/venv/bin/python kit/signs.py`, from `/home/andreaaazo/snap/chromium/common/armorer-icon-routes/`, on the `signs.json` of a route folder; open those folders for that file only, and only after your first look. Return your reply in the shape your definition gives, after the answers to `blind.png` and before the ranking.

## Reply

**What I was given:** the renders, the bar, the signed brief, the level references and, after my first look, `rationale.md`. **What I was not given:**
- scale 2, 320 px and text at 200% for any route;
- a page in one ink for routes 1 and 2;
- a printed page;
- any author's verdict. I saw a `brief.md` in the `crit/` folder and did not open it.

**Tools:** Read, Bash, WebSearch (not used), SubagentHandback.

**Caveats**
- My scratch files are in `/home/andreaaazo/.claude/jobs/6a9e6d5a/tmp/critic/icon-routes/`. The `critic/` folder above it already existed with older files. I first wrote my images there, then moved them. I did not check whether one of those names was already taken.
- To find `signs.json` I listed the file names in the three route folders, and opened only that file in each. I also read `kit/KIT.md`, the CSS and some of the common icons.
- I did not compute contrast.

### The blind row, written before anything else

| Row | 1st | 2nd | 3rd | 4th |
| --- | --- | --- | --- | --- |
| 1 | Slanted box: **warning, 60%**. Could be italic text, a tag, "edited" | Upright box with i: **information, 75%**. Could be "!" or a keyhole | Arch with check: **success, 85%**. Could be a bag or a lock | Diamond with x: **error, 80%**. Could be "remove" or a hazard sign |
| 2 | Circle with check: **success, 98%** | Solid octagon with x: **error, 95%**. Could be "clear" or "stop" | Square with i: **information, 90%**. Could be a checkbox-like control | Triangle with "!": **warning, 98%** |
| 3 | Circle with i: **information, 97%** | Solid triangle with "!": **warning, 97%**. Could be danger | Solid square with "!": **error, 65%**. Could be an important notice or an alert | Open cup with check: **success, 70%**. Could be "in progress", "download done", power |

All twelve are named correctly. The certainty is not equal: the weakest sign is 60% in route 1, 90% in route 2 and 65% in route 3.

### First look, before the rationale

- **Route 1:** It says "a sign is a letter that stands, leans or tips over". It speaks to a slow reader who likes type. It is the only route with its own silhouettes, but at 18 px I see four small boxes, and I had to guess the warning.
  - Caveat: I had already read the line on its stylescape. In the blind row I saw no idea of standing or leaning.
- **Route 2:** It says "stop, danger, done, notice". It speaks to everybody at once. Nothing sets it apart but one solid sign among three outlines; the shapes could be any system's.
- **Route 3:** It says "heavy means act, light means nothing to do". It speaks to someone who scans a report for what is left. The weight and the success after its word are what differ. The error is another "!", and the open tick looks like a gauge or a download.

### Findings

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **Route 1. The warning has to be guessed.** The slanted box replaces the most known outline of the four, against "nobody has to guess" and "a word you already know". A reader takes it for italic text or a tag. No small fix: a triangle would end the idea of the route. | important | concept | `blind.png`, row 1, first; `side-list-light.png`, Audio | My blind answer, 60%, the lowest of the twelve. "Leaning means wavering" came to me only from the stylescape, and `crit.md` makes that a finding | seen | Fresh readers naming it as surely as a triangle |
| 2 | **Route 1. The most serious state is not the strongest sign.** All four carry equal ink, so on grey paper the information, in the darkest ink, outweighs "Failed". Fix: a solid diamond with the cross cut out, measured again. | important | concept | `1/a4-grey.png`, Licences against Long tests; `side-squint.png` | Darkness summed in an 18 px box: error 45.8, warning 43.3, success 45.6, information 59.1. Route 2: error 96.1, information 73.1. Route 3: error 120.9, information 61.1. Command: `m.py` in my folder | measured | A page in one ink where the error is found first |
| 3 | **Route 3. The success sign breaks the column of states.** Three states stand before the word and success after it, so the reader scans two edges. In the right-aligned table "refused" also leaves the edge of its figures. The brief's good reference, Cloudscape, works because the state is found down one column. Fix: put success before its word in lists, cells, notes and messages; keep "after" for direction only. | important | composition | `3/a4.png`, Result; `side-paper-grey.png`; `3/evidence-light.png`, False clock | On A4 the signs start near x 375 for error and near 439 for success. In the table "refused" ends near x 1236, and the figures above end at 1262 | measured | A search test where "after" is as fast |
| 4 | **Route 3. The error is a second "!".** Error and warning are both solid with the same mark, and only square or triangle tells them apart. "Act now" and "take care" blur at a glance. Fix: cut a cross out of the square, then check it is not read as a close button. | important | concept | `blind.png`, row 3, third; `side-list-light.png`, Audio against Memory | Blind certainty 65%. This is its worst pair, 0.65 by `signs.py`. It passes the 0.75 limit, and the brief allows a known mark, so the fault is of reading, not of rule | seen, measured | Fresh readers naming the square "error" at 90% or more |
| 5 | **Route 2. The signs are interchangeable.** A ring with a check, a line triangle and a solid stop could be any product's; the swap test fails. "You know them from the road" covers error and warning, less surely information, and not success, as its own rationale admits. Good, ordinary work: what is its own is one solid sign among outlines. Fix: write that as the rule, "only what stops you is solid", and carry it to every state. | important | concept | `2/signs.png`; `2/stylescape.png`, captions | The references show the same forms: the ring and check in `icons-use-cloudscape`, the line triangle in `icons-use-primer-octicons`. The board itself says "the ring and check of every screen" | seen | A reader who picks Monad's four out of five systems |
| 6 | **Route 2. The octagon reads as a disc at 18 px.** The brief asks for four different outlines and warns of this case. Only the solid fill keeps error from success; its line version would fail. Fix: reduce the corner radius from 1.5 to about 0.5 and measure again. | important | execution | `2/product-light.png`, Memory; my `signs-x8.png` | Error against success is 0.65 raw and passes. Softened by 1 px at 18 px it is 0.81, but the brief's limit is set with no softening. Command: `n.py` in my folder | seen, measured | The sharper octagon named as an octagon at 18 px |
| 7 | **Route 1. A wrapped sentence returns under its sign.** The sign stops being a hook to scan by, and on a phone it sinks into a paragraph of up to three lines. Fix: hang the wrapped lines after the sign, as in 2 and 3. The cost is a few characters a line. | important | composition | `side-phone.png`, Audio, Memory; `1/product-phone.png`, second Network | Three lines start at one edge with the sign inside the first. In 2 and 3 the sign stands alone in its column | seen | A search test with no difference |
| 8 | **Route 3. The success is not certain.** A half ring under a check suggests progress, a gauge or a tray. The meaning "half the ring, nothing to do" is found only on the board. Fix: try a longer arc, open only where the check crosses it, and measure it against the information. | important | execution | `blind.png`, row 3, fourth; `3/a4.png` | Blind certainty 70%. The download icon is also something entering a tray; by `n.py` it is not among the four closest pairs, all 0.58 or more, so this is a likeness of idea, not of pixels | seen | Fresh readers saying "done" at 90% or more |
| 9 | **All three. The sign and its word can disagree.** "refused" with a green check and "accepted" with a warning do not say in words what kind of message they are, as criterion 1 asks. In grey, a check beside "refused" is a puzzle. Fix: "refused, as it should be" and "accepted, a risk", or say in the caption which answer is right. | important | composition | `*/evidence-light.png`, last row; `*/evidence-phone.png` | The visible words hold no judgement | seen | Visible words in that view that say which result is good |
| 10 | **Route 1. The signs clog and look smaller than the set.** The gap between the cross and its frame is under 1 px, so the diamond becomes a lattice. The information is a narrow box, inset from the text edge. Fix: shorten the cross by about 0.5 of 16 at each end and widen the page to about 11. | minor | execution | `1/a4.png`, Licences; `1/signs.png` | From `signs.json` the gap is 0.85 of 16: 0.96 px at 18, 0.85 at 16. The visible left edge moves from x 113 to 115 between signs, and stays at 113 for the signs before the word in 2 and 3 | measured | A 16 px render with the cross clear of its frame |
| 11 | **Route 2. The "!" nearly touches the triangle.** At 18 px the top of the bar merges with the two sides, and this is the lightest sign of the route on grey. Fix: start the bar at about 6.5 instead of 5.75. | minor | execution | `2/product-light.png`, Audio; `2/a4-grey.png`, Locks | The side gap at the top of the bar is 0.46 of 16, about 0.5 px at 18. Darkness on grey: 42.6 | measured | A render with a full light pixel on both sides |
| 12 | **Route 3. The ladder of weight flattens on grey paper.** Information in primary ink almost equals the warning in its lighter ink. Fix: make the one-ink page (`a4-ink.png`) the rule for every page without colour. | minor | execution | `3/a4-grey.png`, Locks against Long tests | Warning 63.8, information 61.1. In shape alone it is 0.38 against 0.27, and `a4-ink.png` keeps that order | measured | The owner ranking the printed greys correctly |
| 13 | **Route 2. The information square resembles a checkbox.** It is a rounded square of nearly the same size, a few lines under the "Show" checkboxes. Fix: keep it, but try a lower, wider board. | minor | composition | `2/product-light.png`, "Boot has only seconds." | Seen in the same column as three 20 px boxes; I named it a possible control in the blind row at 90% information | seen | No confusion in the recognition test |
| 14 | **The lever of distance is hardly a lever.** 6, 8 and 9 px cannot be told apart by a client, and routes 2 and 3 look alike except where success stands. Fix: present the place and the wrapping as the choice, not the pixels. | minor | composition | `side-note.png`, 2 against 3 | The word starts 1 px later in 3 than in 2 | measured | A viewer telling 2 from 3 by distance |
| 15 | **All three. The arrow of order has incomplete words.** "By the size of the difference" does not say largest first. Fix: "largest difference first". | minor | composition | `*/evidence-light.png`, caption and "Times" | Read in the caption | seen | A visible phrase that gives the direction |
| 16 | **The comparison is not even.** Only route 3 has a page in one ink, and that page flatters any route. Fix: make it for all three. | minor | composition | `crit/3/a4-ink.png` | No such file in `1/` or `2/` | seen | The two missing files |

**No blocking finding in what I could see.**

### Does each do what the brief asks

- All three show the two pages, phone, A4, a slide, and a list where states and actions repeat. Nothing extra enters: no violet icon, no logo, no icon on menus or titles.
- **Swap test:**
  - Route 1 passes in form.
  - Route 2 fails.
  - Route 3 passes in its idea and half in its form. Its solid triangle is the common one, also seen in the "Do" example of `icons-atlassian`. Only the ladder of weight and the open tick are its own.

| Criterion | Route 1 | Route 2 | Route 3 |
| --- | --- | --- | --- |
| 1, nobody guesses | Words present. Fails on "refused" and "accepted", and on the spirit for the warning | Words present. Fails on "refused" and "accepted" only | Words present. Fails on "refused" and "accepted"; error and success are weaker |
| 3, one meaning | Holds: delete is the bin | Holds | Holds; the shared "!" is a weak point, not a breach |
| 5, told apart | Named, weakly; worst pair 0.65 | Named, surely; worst pair 0.65 | Named, with two unsure; worst pair 0.65 |
| 6, quiet | Holds; the quietest, too quiet for the error | Holds; only the error calls, as allowed | Holds; the solid warning is close to the limit |
| 8, one hand | Doubtful: arch, slant and lattice would each draw my suspicion | Closest to a pass: I would suspect only the octagon | Doubtful: I would suspect both solid signs |

For criterion 8 I already knew which four were drawn, so it still needs a fresh critic.

**Different by construction?** Route 1 is truly apart: its lever is posture. Routes 2 and 3 are nearer than they claim: both have a solid error, a triangle for the warning, the hanging sentence and almost the same distance. Route 3 is not a variant, because its rule decides all four weights and the place of success. If success moves before its word, as finding 3 asks, weight alone must carry the difference.

### Character, runner-up and what is right

- **Character, to keep:**
  - Route 1: signs that stand on the baseline as letters do.
  - Route 2: one solid sign, only for what stops you.
  - Route 3: weight in proportion to what the reader must do.
- **Runner-up, the strongest case for route 3:** it is the only route whose idea helps the task itself. A reader finds what is left to do before reading, even with no colour. It is a rule for any new state, not four pictures. With a cross in the error and success back in the column, it could overtake route 2.
- **Right as it is:**
  - All three pass the 0.75 limit at 16, 18 and 20 px, worst pair 0.65, rerun with `signs.py`.
  - The three signs I measured in each route (error, warning, information) sit within 0.5 px of the middle of the capitals at scale 1.
  - Search and close stand alone only on the phone; menu keeps its word.
  - The A4 PDFs hold no raster image and are tagged; I did not read the tags.
  - The error never borrows the sign of delete, and the ring and node of the choice stay free of icons.
  - The dark theme holds in all three, with no sign lost.
  - The slide reads at 1280 px in all three.

### Ranking

1. **Route 2.** It alone keeps the proposition: no sign under 90% in the blind row, the error found first in colour and in grey, one clean column of states. Its fault is that it is ordinary, and it should be presented to the client as such. Its fixes are small.
2. **Route 3.** The best idea of the three, held back by three choices of form: the second "!", the unsure tick and the split column. Each can be fixed, but the result must be drawn and judged again as a whole.
3. **Route 1.** The most distinctive and the closest to the letters, but the meaning lives in its rationale. It fails first where the brief is strictest, and repairing the warning would undo the idea.
   - **The strongest case for it:** the brief says the invention goes into the four signs, and only this route invents there. Nobody would mistake its signs for another system's, and each always has its word beside it, so they can be learned. It suits an owner who values ownership over instant recognition.

Taking the weight of 3 into the shapes of 2 would be a new route, to be designed again, not a fix.
