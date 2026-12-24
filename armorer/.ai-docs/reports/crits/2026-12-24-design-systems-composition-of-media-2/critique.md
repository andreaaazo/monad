<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Briefs and replies of the second crit of the composition, 2026-12-24

Word for word, but for two things: the home folder is written `~`, and the headings of the replies go down one level. Each critic was started with one line that sent it to its brief and named what it could not open: the first look of the lead, the brief and the folder of the other critic, the working copy of the lead and the first round's source.

## Brief A

You judge the second round of the design of a composition system: covers, slides, A4 pages and brand works of Monad. A first crit said "revise", with 25 findings; the design answered. This is the second and last crit. It looks only at those findings and at their fixes, before and after: has each fault gone, and what did its fix make worse? A new fault counts only when a fix made it, or when it is a finding of the first crit that still stands.

The request, as the client gave it: `/sistema-progetta armorer/.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md 1-25`, which means: answer the findings 1 to 25. Colours, typefaces, type sizes and the owner's artwork are fixed. The garden is invented, chosen by the client, and marked so.

All renders are in `~/snap/chromium/common/armorer-composition-crit-2/renders/`. `before-*` is the first round, `after-*` the second. Sizes of use: `*-cover-*-390.png`, 390 px wide, in a feed; `*-cover-*.png`, the canvas of 1200 x 630, always on black; `*-slide-*.png`, 1280 x 720, and `-dark`; `*-sheet-*.png`, A4 at 100%, 794 x 1123, and `after-sheet-garden-2.png` at scale 2. `after-real-*` hold real results, the others the garden.

Work in this order. Do not skip ahead, and write each step down before the next.

1. Look at `blind-grey.png`, then `blind.png`, before any other file: nine pieces by several makers, their words under boxes. Write which come from one hand, by row and column, and why; first from the grey one, then from the colour one. Never change it after.
2. Look at each `after-*` render, one at a time, and at none of the `before-*` yet. For each that proves something write at once, from that image alone: what was found, against what, in what unit, on how many, with what limit, whose it is; the first thing you saw; and, for each number inside the drawing, which line it belongs to. Start from the covers at 390.
3. Write your first look.
4. Read, whole: `~/Dev/monad/.claude/worktrees/level-references/armorer/CLAUDE.md`, and in its `.ai-docs/`: `crit.md`, `craft.md`, `agency.md`, principles 19 to 21 of `principles.md`, the brief `reports/briefs/2026-12-23-composition-of-media.md`, the route `reports/directions/2026-12-23-composition-of-media.md` ("Routes", B, and "The choice"), "Direction" of `topics/design.md`, the ADRs 0062, 0063 and 0064 to 0072. "Decided by: user" is a constraint: name the better practice, and do not count it as a defect.
5. Read "Findings" of the first crit, `reports/crits/2026-12-24-design-systems-composition-of-media.md`. Judge 1, 3, 4, 5, 6, 7, 8, 9, 10, 14, 16, 17, 18, 19, 20 and 21, each beside its `before-*`: closed, closed in part, or open, by a visible place.
6. Only now open the design, `reports/systems/2026-12-24-composition-of-media-2.md`, with its renders beside it: `every-cover.png`, `every-slide.png` and `every-sheet.png` draw every real result that fits; look at them in tiles of at most 1,092 px. Its claims are to be checked, not believed.
7. The level references, in `~/.local/share/armorer/references/`, each ending in `-2026-12-23.png`: covers `type-cover-cloudflare`, `type-cover-github`, `type-cover-vercel-kernel`; decks `type-deck-ordinary`, `type-deck-evans`, `type-deck-figma`, `type-deck-appleton`; A4 pages `type-arxiv-page`, `type-resolution-page`, `type-nature-page`; a brand composition `oxide-home`.

Return: the blind sheet; the cold readings; your first look; a table of the findings you judged, each closed, in part or open, with its place; the seven rows of the creative rubric in one line each; then what is wrong now, each with gravity, kind, render and place, evidence anyone can rerun, the fix in its concrete form, and what it may cost; the level of each kind of piece against the references; and, for each fix, what it made worse and whether the character held. At most 12 findings, the gravest first. End with your verdict by "Gravity and the verdict" of `crit.md`.

Rules, by words: no `WebFetch` and no web at all; no long test; nothing written in the working tree of any repository or worktree. A crop or a sheet of yours goes in `~/snap/chromium/common/armorer-composition-crit-2/critic-a/`. Never open `first-look.md`, `brief-b.md` or `critic-b/` of that folder.

## Brief B

You judge the second round of a design system before it is built: its rules, its data, its checks, its words, its decisions and its plan. A first crit said "revise", with 25 findings; the design answered. This is the second and last crit. It looks only at those findings and at what answers them: is each answer true, and did it break something? A new fault counts only when a fix made it, or when it is a finding of the first crit that still stands.

The request, as the client gave it: `/sistema-progetta armorer/.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md 1-25`, which means: answer the findings 1 to 25.

The work, in `~/Dev/monad/.claude/worktrees/level-references/armorer/`:
- the findings: "Findings" and "Verdicts" of `.ai-docs/reports/crits/2026-12-24-design-systems-composition-of-media.md`, and the faults its critic seeded, `source/faults.txt` in the folder of the same name;
- the answer: the diff, `git -C ~/Dev/monad/.claude/worktrees/level-references show 90e3d7d`, which holds the report `.ai-docs/reports/systems/2026-12-24-composition-of-media-2.md` with its renders and `source/`, the ADRs 0064 to 0072, `topics/design.md` and one line of `.claude/skills/sistema-progetta/SKILL.md`.

Read first: `CLAUDE.md` there. The bar, whole: in `.ai-docs/`, `principles.md`, `crit.md` ("The system rubric", "Gravity and the verdict"), `craft.md`, `topics/design.md`; `.claude/skills/revisiona/checklist.md`; the brief `.ai-docs/reports/briefs/2026-12-23-composition-of-media.md`, above all its 14 success criteria; the ADRs 0006, 0011, 0030 to 0032, 0062, 0063. "Decided by: user" is a constraint: name the better practice, and do not count it as a defect.

It says it follows works not merged yet. Read them where they are:
- `~/Dev/monad/.claude/worktrees/data-language/armorer/.ai-docs/reports/systems/2026-12-24-data-foundations.md`, with `source/tokens/`, and `decisions/0034-*.md` to `0037-*.md`;
- `~/Dev/monad/.claude/worktrees/space-and-shape/armorer/.ai-docs/decisions/0036-*.md` and `0037-*.md`, and `reports/systems/2026-12-24-space-and-shape-foundations.md`;
- `~/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/reports/systems/2026-12-24-type-foundations.md`, with `source/tokens/`.

You may rerun its checks: `~/snap/chromium/common/armorer-composition-crit-2/critic-b/work/` is your own copy, whole and built. From inside it: `python3 build.py [piece]`, `python3 refuse.py`, `python3 figures.py`, `node check.mjs` (about a minute), `node pairs.mjs`, `node shoot.mjs piece[:dark][@scale]`, `node pdf.mjs piece`, `python3 trials/every.py ~/Dev/monad/monados/benchmarks/results`. Change that copy as you like, to seed faults of your own or to try new content; nothing else. At most two Chromium processes at once, and close each one you start: a page tool that crashes leaves its browser running. Renders to look at are in `~/snap/chromium/common/armorer-composition-crit-2/renders/`, `before-*` and `after-*`.

The question: find what is wrong. Each finding with evidence anyone can rerun. In particular: for each of the findings 1, 2, 3, 5, 7, 10 to 16, 19, 20, 22 to 25, is it closed, closed in part or open, by its proof; is the new cause of the decision true in `source/lib/data.json`, and is every sentence of every piece; do the checks catch faults of your own, other than those they already seed (try eight or more, in the pages, in the words and in the data); does a new piece from another real result build with no new rule (try three, one of them not clear, one cover); do the counts of the report hold; do the ADRs 0064 to 0072 agree with one another, with `design.md` and with the report; are the gaps and the runs what the space and the data foundations say; is the plan buildable in its order.

Judge the six rows of the system rubric, each PASS, FAIL, NOT SEEN or NOT APPLICABLE with its proof.

Rules, by words: no `WebFetch` and no web at all; no long test; nothing written in the working tree of any repository or worktree. Never open `first-look.md`, `brief-a.md` or `critic-a/` of `~/snap/chromium/common/armorer-composition-crit-2/`. Return your whole reply in the shape your instructions give: the table of the findings closed, in part or open; the table of the six rows; then what is wrong now, at most 14 findings, the gravest first, each with its gravity; and your verdict by "Gravity and the verdict" of `crit.md`.

## Reply A

- **Given:** the brief, the 54 renders of `renders/`, the first crit's "Findings", and the design (opened after step 5). I also read the bar, the ADRs, the references, and the design's `source/` for reruns. I did not open `first-look.md`, `brief-b.md`, `critic-b/`, `work/` or `before/`. The brief states no verdict of the author. It does say that a first crit said "revise" and that "the design answered"; I took neither as proof. A one-screen listing of the design's folder reached me together with the before/after sheets. It showed file names only.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **My sheets:** `~/snap/chromium/common/armorer-composition-crit-2/critic-a/`.

### 1. The blind sheet (written first, not changed)

- **Grey:** one hand is r1c2, r2c1, r2c3, r3c1 and r3c3.
  - What ties them is a narrow right column of one text at one size, groups split by a blank line, and a two-line foot at one height.
  - r1c2 and r3c3 also share the ring, the hairline from the claim, the heavy vertical measure and the short marks.
  - r3c1 has the marks and the measure, with other column shares.
  - r2c1 (the decision) and r2c3 (the opening) hold by the column and the foot alone.
  - Others: r1c1, r1c3, r2c2 and r3c2.
- **Colour:** the same five. The lilac paper, the violet ring and the blue-grey line add certainty but no new member.
- **Meaning:** I never confused a member with another brand. The decision is the weakest: I placed it only because its siblings were on the sheet.

### 2. Cold readings

The maker was read as Monad on every piece; slides and pages also name Andrea Zorzi.

| Piece | What I read from it alone | First seen | Numbers in the drawing | Missing or doubtful |
| --- | --- | --- | --- | --- |
| cover-result 390 | 36% less water; controller 304, timer 478 litres a bed; mean, 12 beds, 60 days; invented | 36% | 478 upper line, 304 lower, 0 base | **no limit**; is 12 for each side or in all? |
| cover-unclear 390 | not clear if fewer weeds; 2.1 against 2.2 kg a bed | "Not clear" | the two levels touch; 2.2 over, 2.1 under, so side alone tells whose; 0 floats between the groups | **no limit** |
| cover-worse 390 | 4.3 more days too dry of 60; controller 9.6, timer 5.3 | 4.3 | all right | **no limit** |
| cover-open 390 | a garden watered by its soil; claims nothing | title and bright knot | none | does not say the garden is invented |
| real-cover-name 390 | 47 more ms to find a name; monados 80, default 33; median of 5, by cable | 47 | all right | default of what? 5 what? |
| real-cover-read 390 | 0.9 more GiB/s; 1.3 against 0.4; median of 3, no AES | 0.9 | all right | default of what? 3 what? |
| slide-water | 36% less, 304 against 478; all 12 pairs; 33 to 40%; one garden, one summer, sandy soil | claim | all right | why do the marks climb? |
| slide-dry | 4.3 more days; 10 of 12 pairs; 0.8 to 7.4 | claim | values right; **the controller's name hangs under the timer's line** | why do the marks climb? |
| slide-unclear | no answer; 7 of 12; −10% to +1% | claim | right | the line ends in air (signed) |
| slide-trend | 30% to 13% in eight days, timer beds only | claim | right; "14 July 13%" stands 84 px from its mark | none |
| slide-share | 16% against 9% of the days | claim | right; the 9% is not drawn | the sentence breaks |
| slide-long | 2,092 litres less, 3,644 against 5,736 | claim | right | 8 × 60 × 12 is not 5,736 |
| slide-method | 24 beds, 12 pairs, a coin | title and "Where", equal | none | left column empty |
| slide-decision | the timer stays in sandy soil | claim | none | "17%, not 30%": whose 30%? |
| slide-open | title only | the knot of light | none | does not say invented |
| real-slide-disk | not clear, 23.7 against 23.9 MiB/s, median of 3 | claim, then one broken thick bar | right | none |
| real-slide-pieces | 2 against 86,778 pieces | claim | right | none |
| real-slide-read | 896 MiB/s more, 1,291 against 395, no AES | claim | right | the runs seem to speed up |
| sheet-garden, scales 1 and 2 | both findings whole, with limits and method | 36% less, by its ring | right; the same misplaced name | "from draws of the 12 pairs" says nothing |
| sheet-unclear-first, -last | whole | "Not clear"; "36% less" | right | none |

Dark says exactly what light says.

### 3. First look

1. It says one measured difference, very large, and ties the number to a length you can see.
2. It speaks to people who must decide whether to believe a result: in a feed, in a room, on one page.
3. Every single measurement is drawn beside its mean, and a loss gets the page of a win. The slides without data are bare.

### 5. The findings of the first crit

| # | State | The place that shows it |
| --- | --- | --- |
| 1 | **in part** | `after-cover-worse-390`: "controller 9.6, timer 5.3" is there. But the limit has left all three garden covers, and the real covers say "default" of nothing |
| 3 | **in part** | `after-slide-dry`: 9.6 and 5.3 stand on their lines. "Controller that reads the soil" still hangs 17 px under the 5.3 line and about 106 px under its own |
| 4 | closed | every piece that holds: the line leaves the claim. On `slide-trend`, its longest, I did not read it as a level, since the ring ends it |
| 5 | **in part** | `after-slide-share`: 9% is named. The new sentence does not read |
| 6 | closed | `after-slide-decision`: the decision is now seen first |
| 7 | **in part** | method and decision say "Sample: invented data"; `cover-open` and `slide-open` do not |
| 8 | closed | `after-slide-open`: no edge, crest lit |
| 9 | closed | `after-sheet-garden`, top line |
| 10 | closed | `after-sheet-unclear-first` and `-last`: the ring is on the finding that holds |
| 14 | **in part** | 219 of 231 are drawn, but the two real covers that prove it lose their opponent, and one its condition |
| 16 | **in part** | `after-slide-long`: "8 litres a bed each day" beside 5,736 |
| 17 | closed | "2,092 litres", "17 points" |
| 18 | closed as composition | the gap to the sentence is gone; the grammar is under 5 |
| 19 | closed | slides and page carry the two-line name |
| 20 | closed | "One garden, one summer, sandy soil" is one wording on slides and page; on covers it is absent, which is under 1 |
| 21 | closed | `after-real-cover-read-390`: four lines, with a quieter address |

### 6. Creative rubric

- **Idea:** strong. The line from "36%" to the thick measure can be named and repeated (`cover-result`).
- **Distinctiveness:** high on pieces with data; low on `slide-method` and `slide-decision`.
- **Specificity:** the data pieces pass the swap test. The decision fails it, and that cost was signed.
- **Fit:** a loss at full size is the brand's character. A claim without its condition (`real-cover-name`) breaks it.
- **Simplicity:** good. The grey runs now let the black step lead; the claim line is one more mark, and it earns its place.
- **Coherence:** good. The violet of the ring is the violet of the crest.
- **Craft:** strong at the size of use. The words are now weaker than the drawing.

### 7. What is wrong now

| # | Finding | Gravity | Kind | Render and place | Evidence | Fix, and its cost | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **A real cover claims more than was measured.** "47 more ms to find a name" is true only after 20 s of silence. The project also measured a name looked up right after another, and that is "Not clear". Alone in a feed, the cover is wrong. The fix of 14 made this piece. | blocking (essential content wrong) | composition | `after-real-cover-name`, proof and second group | `source/lib/monados.json`, `dns.name`: "Name looked up after 20 s of silence, median". `monados/benchmarks/results/network.jsonl`, last record: "Name looked up right after another". `every-slide.png`: 22 against 23, NixOS default, "Not clear" | Second group: "5 runs, after 20 s idle" (about 507 of 614 px). The build refuses a piece that drops the condition in its result's name. Cost: "median" or "by cable" leaves the cover. The page of the cover carries it | verified; widths computed | a rule that a cover may drop the condition, or the second result holding too |
| 2 | **Covers name no opponent: "default" is two different things.** On one cover it is the NixOS default, on the other the disko default. The slides say "disko default"; the covers do not. | important (finding 1 still stands) | composition | `after-real-cover-name`, `-read`, second line | `monados.json`, `groups[0].name` of `dns` and `read` | "monados 80, NixOS 33" (about 553 px); "monados 1.3, disko 0.4" (about 548). Both are shorter than today. The build takes the name from the data. Cost: two proper names to know | verified | a reader who says which default |
| 3 | **The limit has gone from the garden covers.** Round one said "1 plot" and "one garden"; now "Mean, 12 beds, 60 days". The statistic pushed the limit out, so the whole claim is no longer on its smallest piece. | important (made by the fixes of 11 and 20) | composition | `after-cover-result`, `-worse`, `-unclear`, second group | `critic-a/c390.png`, before beside after; brief, criterion 1 and the table "What stays on each piece" | "Mean, 12 beds, 1 garden" (about 579 px). On `cover-worse` nothing is lost, since "of 60" is one line above. On `cover-result` the first line becomes "less water, l in 60 days:" (about 559). Cost: on `cover-unclear` the 60 days leave, or that one refuses | seen; widths computed | a limit found on those covers |
| 4 | **The runs are sorted and no piece says so any more.** "From the lowest" was cut from the slides and the page. The marks now read as time: water rising bed by bed, a program getting faster. On `slide-trend`, left to right is time. | important (made by the fix of 11) | composition | `after-slide-water`, `-dry`, `-unclear`, `after-real-slide-read`, `after-sheet-garden` | `shape.py:265`, `sorted(group["runs"])`. monados read runs are 1225, 1364, 1291 in the data and are drawn climbing to the last | "Each line is a bed, from the lowest; / each value the mean of the 12." (395 and 347 px; the column takes 410). The same with "run". Same line count, so no cost. On the page, "from the lowest" returns. Covers stay without it | verified | a cold reader who does not take the climb for time |
| 5 | **The controller's name stands at the timer's level.** The value moved to its line and the name stayed. The first crit's reader took the controller for 5.3, and the name still invites it. The same on a real result: "monados" of 784 stands on the line of 363. | important (finding 3 still stands) | composition | `after-slide-dry` (425, 580); `after-sheet-garden` (204, 1004); `every-slide.png`, "422 more" | name top about 572, own line 466, other line 555. The rule "nearer to its own level" covers values, not names | The rule covers names too. Where it fails, the name goes over the value, as "Timer / 5.3" already does. On the slide the place is empty (x 420 to 590, y 380 to 436, all ground). On A4 it is tight: one run at x 299. Cost: names on two sides of their lines | measured | the author's levels and names nearer than I measured |
| 6 | **"16% too dry / of the days with the controller"** is not a sentence. It says something is 16% too dry. | important (made by the fix of 5 and 18) | composition | `after-slide-share`, claim and first line | read the claim into its proof, as every other piece allows | Claim "16% of days", proof "too dry with the controller, and 9% / with the timer: 9.6 and 5.3 days / of 60. Worse in 10 of the 12 pairs." The claim keeps its unit. Cost: the claim no longer says bad; "less is better" and "too dry" do | seen; the new claim's width not rendered | a render where the first words read whole |
| 7 | **The sum on the slide does not add up.** 8 litres a bed each day, 12 beds, 60 days is 5,760. The slide says 5,736. | minor (finding 16 still stands) | execution | `after-slide-long`, second group; the page has 8 a morning and 478 | `data.json`: the pours sum to 457 to 502 a bed; 8 is the plan | "The timer is set to 8 litres a bed each day" (check that it wraps in three lines). Cost: none | verified | a figure that gives 5,736 |
| 8 | **"From draws of the 12 pairs" means nothing** since its number was cut, and it leaves "12 pairs." alone on a line. | minor (made by the fix of 13) | execution | `after-sheet-garden`, "How sure it is" | before: "from 10,000 draws of the 12 pairs". `data.mjs:98` has 10000 | Give the number back from the data. Cost: none | verified | none likely |
| 9 | **The cause on the decision is a riddle.** "Met it at 17% of water, not 30%" does not say that 30% is the timer's beds. "A soil that is filled before the heat" does not say what to do. | minor (made by the fix of 2) | composition | `after-slide-decision`, "Why" and the last group | `facts.py`: `eve.soil`, `eve.timer`; the slide names neither | "…and the controller's beds met it / at 17% of water, the timer's at 30%." Then "A controller that fills the soil before the heat." Cost: perhaps one line; there is room above the name | seen | a cold reader who explains the 30% |
| 10 | **The opening shows the invented garden as a work of Monad.** Alone in a feed, `cover-open` is a real project. The brief asks for the words on every piece that shows the garden. | minor (finding 7, the rest) | composition | `after-cover-open`, `after-slide-open` | brief, "Mandatories"; the `cover-open` entry in `pieces.json` has no source group | "Sample: invented data" over "Monad", in the secondary ink, only where the work is invented. Cost: one line on the quietest piece; a real opening never has it | seen | a rule that an opening does not show the work |
| 11 | **On crowded real covers two numbers read as one.** "9,964 10,330" stand about 16 px apart, 5 px at 390. "0.0 0" sets a value beside the zero. | minor (made by the rule of 3) | execution | `every-cover.png`, "Not clear" rows and "6.8" to "7.1" | gap measured 8 px on a drawing at half scale | Ask at least one digit of air between two values on one row, or the second goes under its level; drop the "0" where a value is zero. Cost: a few more refusals | measured | the same pair read apart at 390 |

**Named and not counted (decided by the user):**
- The second finding of the page has no ring, though it holds (ADR 0066). Now that the first has a line from its claim, the loss looks less tied than the win, and its loose line is the gesture of "Not clear". Better practice: line and node on both.
- The empty left column of the decision (ADR 0069).

### Against the references

- **Cover:** excellent in form. It stands beside `type-cover-vercel-kernel`, and its two levels are named at 18 px where the kernel's labels are about 6. In content it is held at good by findings 1 to 3. The opening is above `type-cover-github` in presence.
- **Deck, slides with data:** excellent. They join the readable proof of `type-deck-figma` to one claim that rises, which neither it nor `type-deck-evans` does. `slide-share` is good.
- **Deck, slides of words:** ordinary to good. Beside `type-deck-appleton`, the decision has the claim and no composition. A picture of its reason, such as the two results side by side, would raise it; that reopens a signed choice.
- **A4 page:** good, near excellent. It is clearer than `type-resolution-page`, and the interval is at 12 pt. It stays behind `type-nature-page` in how much it proves on one page. Not seen on paper.
- **Brand composition:** not judged; no brand work was given. Beside `oxide-home`, the opening has one subject and dark around it, with less presence.

### What each fix made worse, and the character

| Fix | Made worse | Character |
| --- | --- | --- |
| 1, both names | the limit left; "default" is vague | held |
| 3, values on levels | names left behind; crowding on real covers | held, stronger |
| 4, line from the claim | one more horizontal; the page's two findings are now less equal | **stronger**: the idea is now visible |
| 5 and 18, "16% too dry" | the grammar | held |
| 6, decision raised | nothing | held; still bare |
| 7, the source line | nothing | held |
| 8, new fields | fewer crests, a calmer and more familiar mesh than the owner's work | held, a little softer |
| 9, title | the claim starts 119 px lower | held |
| 10, the ring rule | nothing | held |
| 11, statistic named | "from the lowest" and the limit went | held in form, weaker in evidence |
| 14, real results | conditions and opponents lost on covers | held |
| 16, "8 litres a bed" | nothing; the sum still fails | held |
| 17, word space | nothing visible | held |
| 19 and 20, one name each | a two-line name in a tight place on `slide-dry` | held |
| 21, four lines | nothing | held |

- **Character to keep:** the line from the number to its thick measure, every run drawn, the loss at the size of the win, "Not clear" as large as a result, one violet point.
- **Runner-up:** the step inside the drawing, with the limits at its right. It shows the difference where the two groups meet, in a wider drawing with fewer marks. The joined line now answers its best argument.

**Right as it is** (tried, not broken):
- The claim line does not read as data.
- "Not clear" on two rows is honest and strong at 390.
- Light and dark say the same.
- The step is as long as the number on all eight pieces with a step I checked by eye against its values.
- The title of the page does not compete with the claim.
- The ring lands on the finding that holds.
- The fade of the field is drawn, not a veil.

### Verdict

**Revise**, by the letter of "Gravity and the verdict": finding 1 is blocking and stands. It is one line of text and one refusal in the build. Findings 2 to 6 are important, and each has its fix. The composition itself is sound, and nothing here asks to reopen a signed choice. Once finding 1 is fixed, or shown wrong, this is "ready with fixes".

## Reply B

- Given: brief B, the first crit with its seeded faults, commit `90e3d7d`, the bar, the three unmerged foundations, the renders, and a built copy of the source. Not given, and not opened: `first-look.md`, `brief-a.md`, `critic-a/`, `work/` and `before/` of the parent folder. The report's own "met" and "0 missed" were ignored and rerun. The openings, the brand works and the tag order of the two "not clear" A4 pages were not judged.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- Trials ran in `~/snap/chromium/common/armorer-composition-crit-2/critic-b/w2/`, a second copy. `work/` was left as given, apart from Python caches. My scripts there are `words.py`, `mine.mjs` with `check2.mjs`, `data.py`, `real.py` and `new.py`.

### 1. The findings of the first crit

| # | State | Proof |
| --- | --- | --- |
| 1 | Closed on the garden, in part on real results | The three garden covers name both things, and the build refuses one that does not. The same line is too wide for most real results (finding 2 below) |
| 2 | **Closed** as a sentence, open as a check | Recounted on `lib/data.json`. In the 8 hot days each bed's loss beat its actual pour in 96 of 96 cases on each side. It beat the nominal pour too: least loss 11.47 L against 11, and 13.61 against 8. On the eve the soil was at 16.9% and 29.9%. The old false cause, put back word for word, passes every check (finding 3) |
| 3 | In part | True on the two-group drawings. On `slide-trend`, "13%" is not on its level (finding 7) |
| 5 | Closed | `slide-share`: "9% with the timer", and a meaning for "holds" |
| 7 | Closed | "Sample: invented data" is on every garden piece with content, and the check asks for it |
| 10 | Closed for the node | Both pages build with the node on the first finding that holds. Each lost something else (findings 4 and 5) |
| 11 | In part | The statistic is in the data. One A4 page never says it, and no check reads it (finding 5) |
| 12 | In part | Real results: computed from the runs. Garden: computed from an interval that sits in `results.json`, and is not recomputed from the runs (finding 3) |
| 13 | In part | All 12 listed faults are caught. Most new ones are not (finding 3) |
| 14 | In part | 77 results tried as drawings, not as pieces (finding 2) |
| 15 | Closed | `tokens.py`, `between`: 56, 35 and 25 px, with no name of a medium. Its meaning is contested (finding 9) |
| 16 | Closed | "8 litres a bed each day" |
| 19 | Closed on slides and A4 | "Controller that reads the soil" on each drawing with two named groups |
| 20 | In part | One wording, but not "everywhere": the limit is gone from the covers (finding 4) |
| 22 | Closed | `pdfinfo -struct-text`: H1, then H2 H3 H3, H2 H3 |
| 23 | Closed | ADR 0067 wins on that line and says so |
| 24 | **Open** | The generator moved, but the decision still needs increment 3 (finding 6) |
| 25 | Closed | `shoot.mjs`, `canvas()`, reads the content of the piece |

### 2. The system rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | PASS on values, FAIL on data | Seven tokens, with space and run values equal to those of the foundations. The garden's 12 pairs are not drawn as the data language draws pairs (finding 8) |
| Completeness | FAIL | `sheet-unclear-first` has no statistic, `sheet-unclear-last` no limit. The trend is drawn for one pair of dates only |
| Generativity | FAIL | Of 67 covers counted as drawn, 24 can hold the line with both names. Three other pairs of dates for the trend are refused |
| Accessibility | PASS on contrast and headings. NOT SEEN: a screen reader, print | `pairs.mjs` gives the same as `pairs.txt`, 0 under Lc 45. A false text alternative passes every check |
| Behaviour | FAIL on the longest content; the rest NOT APPLICABLE | "monados 209, default 400" is 648 px in 614 |
| Words | FAIL | Findings 1, 4 and 5 |

### 3. What is wrong now

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **A cover of a real result drops the condition that makes it true.** `real-cover-name` says "47 more ms to find a name: monados 80, default 33. Median of 5, by cable". The measure is "Name looked up **after 20 s of silence**". The same file measures the ordinary case, "right after another": 23 against 22 ms, not clear. Met alone, the cover says that every lookup is 47 ms slower. This is false for the other case Monad measured, and it is the first real result the system shows. Fix: "5 runs, 20 s of silence" is 530 px, and fits. | **blocking** (essential content wrong) | `lib/monados.json`, `dns.name`; `pieces.json`, `real-cover-name`; the two "Name looked up" rows of `python3 real.py`; `after-real-cover-name.png` | reproduced | The words "after silence" on the piece, or a measure showing the ordinary lookup is also 47 ms slower |
| 2 | **"219 of 231 fit" counts drawings, not pieces.** `trials/every.py` calls `two()` and measures the claim. It never builds the proof, the label or the names. The rule that answers finding 1, both names on the second line, is therefore untested. As the design writes it, "monados X, default Y" passes the 614 px of the label in **51 of 77** results. Of the 67 covers called drawn, **24** hold it. Two three-digit values already fail. My first four covers were all refused by the build: programs' space 633 px, upload 652, SATA read 639, CPU 615. The two real covers shown are among those that fit, one after a change to GiB/s that the report never explains. Goal 6, ADR 0070's table and the user's sign-off ("12 in truth") rest on this number. Fix: build whole pieces in the trial, and write the rule for when the line does not fit. | important | `python3 real.py`; `python3 new.py`; `trials/every.py`, the loop over `PROOF` | reproduced | `every.py` calling `build.page` with both names, still at 67 covers |
| 3 | **The checks still miss the faults that matter, and the report says they do not.** *Words:* 14 of 16 of my changes to the content passed the build, `figures.py` and `check.mjs`. They include the first crit's blocking sentence word for word ("sandy beds dry in a day"), "The controller stays", 30% and 17% swapped, "mean" for "median", "too dry: **over** 14%", and the 4.3 days given the interval of the litres. Cause: `figures.py` compares a page with `pieces.json`, so a sentence with no figure is compared with itself. *Pages:* 13 of 19 were silent in both checks. They include the names of the two groups swapped, two runs swapped between groups, node and step invisible, a thick tie on "Not clear", and false text alternatives. *Data:* 4 of 4 passed. Finding 12 returns one level down: end the weeds' interval at -0.009 by hand, and "5% fewer" is built with its node. Goals 4, 5 and 7 are not met as written. | important | `python3 words.py`; `node check2.mjs faults`, where "it said:" is empty; `python3 data.py`; `figures.py`, `judge` and `sentences`; `build.py`, `holds` | reproduced | The same scripts printing CAUGHT |
| 4 | **The fix removed the limit from the covers.** Before: "24 beds, 60 days, **1 plot**". Now: "Mean, 12 beds, 60 days". The report says the limit is "everywhere … every piece of the garden". It is on none of the 3 covers, nor on `sheet-unclear-last`, `slide-decision` or `slide-method`. The covers and that page prove something. They now fail criterion 1 of the brief ("with what limit") and the signed line "the sample and the limits stand together". The sample is also blurred, 24 beds become 12. | important (a requirement of the brief) | `before-cover-result.png` beside `after-cover-result.png`; `grep -L "One garden" *.html`; `design.md`, the design principles | reproduced | A limit on each of the four |
| 5 | **"Each piece names its statistic" is false, and so is its proof.** `sheet-unclear-first` draws four levels, 2.2, 2.1, 5.3 and 9.6. It never says mean, nor that a line is a bed. ADR 0070 gives as proof "the check reads the name from the data", and the pre-mortem repeats it. No check does: "mean" changed to "median", or removed from a cover, passes. | important | `after-sheet-unclear-first.png`; `words.py`, cases 2 to 4; `check.mjs`, where `statistic` only computes | reproduced | The line of code that reads the word |
| 6 | **Increment 2 cannot be built before increment 3.** It ships the decision as a piece "with no data". The slide says "4.3 days", "36% less", "17%, not 30%" and "lost more", all from `facts.py` and `results.json`, and no figure may be typed. It also needs the claim component, listed in increment 3. The slide of a method needs its counts too. Fix: move the decision to 3, or move the words from the data and the claim to 2. | important | "Plan", 2 and 3; `pieces.json`, `slide-decision`; `build.py`, `decision` calls `claim` and `fill` | verified | An increment 2 that builds `slide-decision` with no result |
| 7 | **The trend is placed by hand for one dataset, and its value is not on its level.** The code puts the second value at `(last - 7) * pitch` and `y + 2 * slot.text`. "13%" stands about 32 px under its line and ends about 128 px before the line starts, beside no level. `check.mjs` hides it: 2.4 capitals allowed for a trend against 1.4, and "nearer to another level" is skipped. "13%" moved to x 120 passes. Three other pairs of dates, 11 to 21 June, 21 June to 6 July and 6 to 30 July, are all refused. Neither the exception nor the limit is in the report. | important | `shape.py`, `trend`; `check.mjs`, `away` and `kind !== "trend"`; `after-slide-trend.png`; `data.py` | reproduced | A second trend built with no change to the code |
| 8 | **The garden's pairs are not drawn as the data foundations say, and nothing says so.** Their ADR 0037 draws pairs as one line for each difference, because "sorted groups lose the pairs". The garden is 12 pairs, and the pieces claim "Worse in 10 of the 12 pairs" over two sorted groups, where that cannot be seen. `design.md` says that form has been "taken". The report says the runs "are now those of the data foundations", and never names the difference. | important | `data-language` ADR 0037; `after-slide-dry.png`; the word "pair" is not in the prose of the report | verified | A line that states and justifies the exception |
| 9 | **The gap rule picks a space token by size, against its meaning.** On a cover it lands on `space.within`, "the parts of one thing"; on a slide and A4 on `space.next`. The same separation has two roles. It is also near a flip: on a slide, half a line is 28 px against a white of 29.8, so a small change of line height halves the gap. | minor | `tokens/space/cover.tokens.json`, `$description`; `tokens.py`, `between` | verified | The space foundations accepting `within` between groups |
| 10 | **A reason of ADR 0072 is false.** It says of the crit of the space that "none of its findings is on slides or covers". Its finding 21 is "On a slide and a cover `page.*` resolves to the values of a window", and it leaves a cover's title "too near its results" to this work. | minor | `space-and-shape`, the crit of 2026-12-24, lines 188 and 206 | verified | — |
| 11 | **The report cites a count that does not exist.** "96 of 96", "73 fell in the heat and 30 after it": "`figures.py` counts them". It counts none of these; it only asks that the least loss is above zero. The numbers are true. But 113 is recounted from rounded water, while the pieces show 9.6 a bed, which is 115. | minor | `figures.py`, `kept` and `recounted`; my recount gives 73, 30 and 10 before the heat, and 115 `dryDays` | reproduced | The line that counts them |
| 12 | **ADR 0066 still decides the old rule.** Its "Chosen" says the node is "on the first finding only". The new rule, the first that holds, stands only under "Critique" and in `design.md`. No later ADR says it wins, as 0070 and 0072 do for 0064 and 0065. | minor | ADR 0066, "Decision" and "Critique" | verified | — |

**Counts of the report that hold on a rerun:**
- 34 views, 0 problems; 73, 15 and 15 seeded faults, 0 missed.
- 188 figures in 23 pieces, 0 wrong.
- 50 results hold and 27 are not clear; 219 drawn and 12 refused, and `every.txt` is the same line for line.
- 105 = 77 + 11 + 11 + 6 adds up; its parts were not recounted.
- `audit.txt` lists 5 failures; the audit was not rerun.

**New pieces from other real results:**

| Piece | Result |
| --- | --- |
| Slide, programs read from a SATA disk, "63% more" | Built with no new rule |
| Slide, large file from a SATA disk, "Not clear" | Built after one rewording |
| Cover, hard disk random writes, "Not clear" | Built at the first try |
| Covers of space, upload, SATA read and CPU | Refused as first written; the CPU cover reworded was still 3 px too wide |

### Verdict

**Revise**: one blocking finding stands (1). Its fix is one line of one cover. With it done, the verdict would be "ready with fixes". Of the important ones, settle 2 before the cover is built, since it needs a rule and the sign-off rested on the number, and 6 before the plan is used. The composition, the tokens and the drawing of two groups hold.

- Runner-up: the strongest case is for the option set aside in A, the ratio or the percentage at any size. On a cover "3.3 times", or "227%", needs no unit in the proof. That frees the width the two names lack in 51 of 77 results, and avoids "0.9 more GiB/s in a read", which nobody says. The design rejects it because the step is not 3.3 of anything. That is right for the step, but the comparison never counted the width of the proof, where the chosen option fails most often.
- Right as it is:
  - The new cause is true, and "a soil that is filled before the heat" holds too. Simulated with `data.mjs` at 30% on the eve, the difference falls from 4.3 days to 2.0 and its interval reaches zero.
  - Every figure on every piece agrees with the data.
  - `results.json` is what `results.py` computes.
  - No value covers a run on the two-group renders I read.
  - The line from the claim holds on slide, cover and A4, and stops before a letter that hangs.
  - "Not clear" on two rows keeps its size and its data.
  - The values of the gaps and of the runs are those of the space and data tokens, medium by medium.
  - The verdict of a real result follows the data foundations' rule, 10% apart with no run mixed.
  - Two claims of one size, the bare lower half of the decision and the single node on A4 are the user's decisions, and are not counted.
