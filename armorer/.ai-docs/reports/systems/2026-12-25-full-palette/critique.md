<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the full palette, 2026-12-25

The briefs and the replies, word for word, but for the paths of the computer, written `<worktree>`, `<scratch>` and `<tools>`. Both critics read the first draft; the images beside this file, the diffs and the report are those made after their findings. The verdicts are in `.ai-docs/reports/systems/2026-12-25-full-palette.md`, "Independent critique".

## Brief of the visual critic

You are the independent visual critic of one piece of design work of Armorer, the design system of Monad. Work in `<worktree>/armorer`. Read `CLAUDE.md` first, then look at the renders BEFORE you read any rationale.

The request, as the user gave it (Italian): "serve la palette piu ricca no? piu che come oggi. Non mi pare un design system completo con 8 colori no?" The manager session added, on the user's delegation: the whole palette comes from one rule like the neutrals; signed steps stay identical; products see roles, never steps; hues for data that mean no state; a scale of violet and copper with the rule that the violet stays the only strong signal; what a complete system lacks, now or later and why. What may not change without a question to the user: the signed pages, quiet data in grey as the first choice (ADR 0014), no tint of a ground (ADR 0080), one violet. "A rich palette does not mean more coloured screens."

The renders, in `.ai-docs/reports/systems/2026-12-25-full-palette/`, each with its size of use:
- `options.png`: the palette today, the first and the second answer, light and dark. A plate for a person who signs it, at 100%.
- `series.png`: one chart of four series, in the signed greys (left) and as four equal series (right), light and dark. Each chart is used at 700 CSS px of width, 1:1.
- `vision.png`: the same chart as peers in deuteranopia, protanopia, tritanopia and with no colour, 1:1.
- `forced.png`: with colours forced by the system, 1:1. The third is a dark part where the system forces light colours.
- `guard.png`: what happens to a series that lacks its marker, or its name, 1:1.
- `places.png`: Brand, and on paper (96 dpi of a PDF).
- `signed-page.png`: the signed page of the series (left, stays as it is) and the same page drawn as four equal series (right, only a trial), 1440 px each.
- `later.png`: roles that do not enter now: code, changed lines, a heat map.

Order: first look at every image at its size of use and write what you see, what you notice first, what is hard to read or to tell apart, what looks wrong. Crop and enlarge with Bash (Python with Pillow is there) where a detail decides. Only then read the bar: `.ai-docs/crit.md`, `.ai-docs/craft.md`, principles 19 to 21 of `.ai-docs/principles.md`, the section on what is seen of `.claude/skills/revisiona/checklist.md`, the briefs named in `.ai-docs/topics/design.md`, `.ai-docs/topics/colour.md` and `.ai-docs/topics/design/data.md`, ADRs 0005, 0007, 0014, 0018, 0080. Last, open the rationale: `.ai-docs/reports/systems/2026-12-25-full-palette.md`, and its `source/`.

The question: find what is wrong. Each finding with its gravity (blocking, important, minor), the image and the place, and evidence anyone can rerun (a crop, a measured pixel, a contrast or a distance computed from the pixels, a line of a file). Say too whether the plates let a person who is not a designer sign the choice with open eyes: what they would not understand, or what a plate hides or flatters. Judge whether the report says of each image what the image shows.

Rules: no `WebFetch`; no long test; write nothing in the working tree; if you need a scratch folder use `<scratch>/critic-v` and nothing else. Never open `../assets/`. Do not start other agents. The computer is shared: one thing at a time.

Answer with: "### Reply" and your first look in a few lines, then the findings numbered 1, 2, 3…, each with gravity, what, evidence and what would fix it, ordered by gravity; at the end one line "- Count: N findings: B blocking, I important, M minor".

## Reply of the visual critic

- **Given:** the eight renders, the bar, and the report with its `source/`. I opened the report only after the first look. **Not given:** any render at 390 or 320 px, any at scale 2, any printed sheet. The author's answers recorded in "To decide" did not weigh on this.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.

**First look (written before the rationale)**
- **What it says:** 8 colours become ten even families, or the same rule with 16 steps kept. The only visible use is four muted lines on a chart.
- **To whom:** the owner who signs. The big grid in the middle of `options.png` takes the eye; the charts hardly change.
- **What is different:** the restraint.
- **What looked wrong at once:**
  - The series that lacks its marker becomes the strongest line in the chart.
  - In light, September (rose) weighs much more than December (teal), though they are called equal.
  - The four plates in each row of `vision.png` have the same title.
  - The heat map is four flat bands.
  - A series called "Flux Blue" is drawn in olive.

## Findings

Measures come from the PNG pixels unless a file is named: APCA 0.1.9 formula, OKLab distance, Machado 2009 matrices at full severity in linear sRGB. My figures match the author's `apart.txt` where they overlap.

**1. Important (concept). The fallback makes the faulty series the hero, and the report says the opposite.**
- **Where:** `guard.png`, middle and right, both themes.
- **What:** June without its marker is drawn in ink, the strongest line of the chart. It reads as "June is the subject", the false message the peers exist to avoid. With the heading covered, the middle plate looks like deliberate emphasis. Report line 148 says "seen as wrong at once"; the image does not show that.
- **Evidence:** in the right-hand plates June's ink is Lc 96.8 in light and 96.0 in dark; the middle plates use the same ink. Its neighbours are at 51.6 to 78.6 in light and 49.2 to 74.3 in dark.
- **Fix:** when one series fails, the whole group falls back to the four signed greys, or to one equal ink. Otherwise keep ink, delete "seen as wrong at once", and list "a missing marker looks like the subject" among the costs to sign.
- **Refuted by:** a reader with an empty context who sees the middle plate without its heading and calls it a fault.

**2. Important (concept). The "equal" series are not equal in weight, and the strongest one changes with the theme.**
- **Where:** `series.png`, right column.
- **What:** the report defines peers as "series of equal weight", and gives as the reason for the roles that "grey says that one line matters more". The new set still ranks them, almost as much as the greys. In light, September is the heaviest; in dark, March is. December is the faintest in both, and has less contrast than the grid behind it.
- **Evidence:**

| | March | June | September | December | Spread | Grid |
| --- | --- | --- | --- | --- | --- | --- |
| Peers, light, Lc | 69.3 | 59.7 | 78.6 | 51.6 | 27.0 | 56.5 |
| Greys, light, Lc | 82.3 | 72.1 | 61.7 | 50.2 | 32.1 | 56.5 |
| Peers, dark, Lc | 74.3 | 56.5 | 63.7 | 49.2 | 25.1 | 52.3 |
| Greys, dark, Lc | 77.9 | 68.0 | 59.3 | 49.1 | 28.8 | 52.3 |

- **Fix:** state the trade openly: lightness is spread to help colour-blind readers, so weight is not equal. Add the Lc spread to the Categories table and to the costs to sign. Then either narrow the spread, since marker and name already carry identity, or change the claim to "different by hue, still unequal in weight". At least use the same order of strength in both themes; `joint.txt` already lists such sets, though they come closer to the states in dark (0.048).
- **Refuted by:** a reader who, asked which line matters most, picks no line more often than another in either theme.

**3. Important (execution). "Hues that mean no state" holds for typical sight only, and the report does not say so.**
- **Where:** report line 134, and the goal "Everyone can read peers". No plate shows a series beside a state.
- **What:** line 134 gives 0.076 and 0.065 as the nearest distance to a state without naming the sight. In simulated tritanopia two series nearly become a state colour.
- **Evidence:**
  - Dark, `category.1` `#B6CEE3` against success `#ADD7B5`: 0.014 in tritanopia.
  - Light, `category.3` `#6E4761` against warning `#67522D`: 0.020 in tritanopia.
  - Light, `category.3` against success `#376040`: 0.049 in deuteranopia.
  - The report itself calls 0.02 one just noticeable difference. `source/rule/apart.py` measures the states with `lab(...)` and no kind of sight.
- **Fix:** add the distance to the states in all five kinds of sight to the table and to `vision.png`, with a chart beside a real success and warning message. Say that the state's icon and word carry the difference. If the claim is to stay as written, search again with that limit.
- **Refuted by:** the same distances above 0.04 with the author's own matrices.

**4. Important (composition). `options.png` hides the main cost of the option it recommends.**
- **Where:** the middle block and the key at the foot.
- **What:** 117 of the 133 squares have no role. The key explains outlined, dotted and round marks, and never the plain square, which is most of the plate. The report cites this plate for "117 of the 133 steps have no role yet", but the plate does not say it. A non-designer sees richness, not unused stock. The older `palette()` page in `draw.py` had a key for it ("raw material"); the `options()` page dropped it.
- **Also unexplained:** the numbers 24 to 94 have no title. "Today: 8 steps" shows 11 marks, because three are brand circles.
- **Fix:** add "no role yet: 117" to the key and to the heading ("133 steps, 16 with a role"). Label the axis "darker to lighter". Write "8 steps and 3 brand colours".

**5. Important (composition). `vision.png` cannot be read alone, and does not show the comparison it is cited for.**
- **Where:** all eight plates.
- **What:** each is titled "Categories, new: four peers". Nothing says which is deuteranopia, protanopia, tritanopia or no colour. The report cites the plate for "closer than the greys: 0.055 against 0.080", but no greys are in it. The signer is asked to accept a cost the image does not show.
- **Evidence:** `plates.py` pastes the four pages with no caption. The no-colour column has June and December at 0.057 in light, and June and September at 0.041 in dark.
- **Fix:** title each column in plain words ("cannot tell red from green", "sees no colour"). Add the signed greys in the no-colour column, and mark the closest pair.

**6. Important (execution). No plate shows peers in a real, correct use, or at the supported sizes.**
- **Where:** `signed-page.png`, right, and the whole set.
- **What:** the only full page with peers is one where the report says peers are wrong. It also contradicts its own labels: the "Signal Violet" series is blue, "Flux Blue" olive, "state.error" teal and "Resonance Ember" rose. So the only page in context misleads. The other charts are one 700 px drawing.
- **Evidence:** `final.json`, `places.json` and `other.json` use a 748 px page for every chart, and `draw.py` fixes the SVG at 700. "What is supported" asks for 320, 390 and 1440 px and scale factors 1 and 2.
- **Fix:** one Evidence page whose subject really is four equals, with its text and the violet node or none, at 1440, 390 and 320 px, light and dark, plus one at scale 2. Mark the right half of `signed-page.png` "wrong use, shown only for comparison".

**7. Important (execution). With forced dark colours the grid falls under the project's own target, and the report does not mention it.**
- **Where:** `forced.png`, middle.
- **What:** lines, marks and words take the system's ink, but the grid keeps Flux Blue. A person who forces colours needs that grid to read values, since no values are written.
- **Evidence:** grid `(120,131,178)` on black is Lc 37.2, against the Lc 45 asked for graphical objects. The other two plates pass, at 64.5 and 49.0. ADR 0018 puts rules and bars in `CanvasText`. `colour.md` accepts that SVG charts keep their colours, so the gap is older than this work; but this work ships a forced-colours rule for the same chart. That is why I do not call it blocking.
- **Fix:** set the grid to `CanvasText` under forced colours in the chart pattern, or write it as an open point with the number.

**8. Important (composition). The heat map does not show whether a heat map works.**
- **Where:** `later.png`, bottom.
- **What:** each month is one flat colour for all its years, so the drawing shows four bands and no change over time. The report says "the steps are ready: seven of hue 245"; the image uses four. In both themes September nearly disappears into the page. There is no key of colour to value.
- **Evidence:** each row has exactly one colour across its cells. `draw.py` groups values in bins of 2 million km², wider than any month's change. The September cell has a luminance ratio of 1.06 to the page in light and 1.13 in dark.
- **Fix:** use data that crosses all seven steps, add a key, and give the lowest step an edge or start one step further from the page. Otherwise write "not shown to work yet" instead of "ready".

**9. Minor (execution). In dark, for some readers, the teal series and the grid share almost one colour.**
- **Where:** `vision.png`, dark, first and last columns.
- **Evidence:** December against the grid is 0.038 in deuteranopia and 0.019 with no colour. The new `told` rule asks 0.04 between two series, and compares none with the grid. The grey December has a similar gap with no colour (0.020 in lightness). The 2 px line, the markers and the zigzag still tell them apart.
- **Fix:** report the distance to `border.structure` in every kind of sight, and say that thickness carries the difference.

**10. Minor (composition). The violet and copper scales are shown only as swatches.**
- **Where:** `options.png`, rows Violet and Copper.
- **What:** the owner's condition is that the violet stays the only strong signal. Both rows say "artwork", but no plate shows a scale step in an artwork or beside the node. In the grid, violet 64 and 69 look like close relatives of Signal Violet (0.086 and 0.074 away).
- **Fix:** one small plate with the node beside violet 59 to 74, and the sentence "no page may use this row".

**11. Minor (content). The sea-ice data has no citation.**
- **Where:** `series.png`, `vision.png`, `forced.png`, `guard.png`, `places.png`, `later.png`, and the report's Sources.
- **Evidence:** `topics/design/data.md`, "Real content", says the condition of use is the Fetterer et al. citation. It appears neither on the plates nor in the report.
- **Fix:** add it to Sources and to the foot of each plate.

**12. Minor (finish). The Brand plate shows two grounds.**
- **Where:** `places.png`, left.
- **What:** the Void Black section stops at 700 × 528 px, and a strip of the dark page shows at the right and bottom. It looks like a crop mistake.
- **Fix:** fill the plate, or show a wide page margin so that it reads as a section in a page.

## Can a non-designer sign with open eyes?

Not yet. The direction is clear, but four costs are missing or softened on the plates:
- 117 colours are unused (finding 4).
- "Equal" series still have a strongest one (finding 2).
- A mistake looks like emphasis (finding 1).
- The loss without colour is not shown beside the greys (finding 5).

**Where the report matches its images**
- `series.png`: four colours where there was grey.
- `places.png`: greys on paper, dark values in Brand.
- `forced.png`: marks and names take the system's ink.
- `signed-page.png`: the page stays grey.

**Where it does not**
- `guard.png`: "seen as wrong at once".
- `vision.png`: the comparison with the greys.
- `options.png`: the 117 steps.
- `later.png`: the seven steps "ready".

## Character, runner-up, and what holds

- **Character to keep:** muted hues, words in ink, names at the line ends, one marker for each series, and the violet node still the most vivid point, even on the page of peers.
- **Strongest case for the second answer:** it gives every visible result in these plates. Each chart is identical under both answers, because products never see steps. It meets "nothing speculative", and doubles today's steps from 8 to 16. The first answer wins only on the owner's wish for a whole palette, and on having a step ready for the next role. The plate should say that plainly.
- **Right as it is:**
  - The counts of 8, 133 and 16 match the squares.
  - Every series passes Lc 45 on the page in both themes.
  - The node stays the strongest colour in `signed-page.png`.
  - Paper falls back to the greys with their markers.
  - Without colour, shape and name still identify all four series.
  - "No" to a ground behind a state follows ADR 0080. The trial grounds for changed lines are almost invisible against the page (Lc 0).

- Count: 12 findings: 0 blocking, 8 important, 4 minor

## Brief of the critic of the design

You are the independent critic of one design of Armorer, the design system of Monad. Work in `<worktree>/armorer`. Read `CLAUDE.md` first.

The work: `.ai-docs/reports/systems/2026-12-25-full-palette.md` with its folder `2026-12-25-full-palette/source/` (the four draft increments as diffs, the measuring scripts, the planted faults and what they printed). Its sections "Independent critique" is still empty on purpose. It replaces the plan of `.ai-docs/reports/systems/2026-12-24-chromatic-steps.md`, ADR 0129, and the design `.ai-docs/reports/designs/2026-12-25-chromatic-step-role.md`.

The request, as it was given (Italian, by the user and by the manager session on the user's delegation):
"serve la palette piu ricca no? piu che come oggi. Non mi pare un design system completo con 8 colori no?" (the user). Then: "1. La palette completa come materia prima, generata da una regola come i neutri, con schema e test. I gradini firmati restano identici. I prodotti continuano a vedere solo i ruoli, mai i gradini. 2. … di' che cosa manca ad Armorer per essere completo [beside other systems: another session did the study]. 3. Le tinte: valuta tinte nuove, che non significano uno stato, solo per i dati a categorie. Valuta anche la scala del viola e del rame, con la regola che il viola resta l'unico segnale forte. 4. I ruoli che mancano a un sistema completo: codice colorato, righe aggiunte e tolte, mappe di calore, fondi degli stati, serie a categorie. Per ognuno di' se entra ora o dopo, e perché. Che cosa non cambia senza una domanda all'utente: le pagine firmate, i dati quieti in grigio come scelta di partenza (ADR 0014), nessuna tinta di fondo (ADR 0080), un solo viola. Prove: contrasto in ogni tema, le tre carenze di visione dei colori, senza colore, colori forzati." And the later decisions: ten whole families, 133 steps; four roles for categories, only between equal series, the grey stays the first choice, ADR 0018 stays whole; "Nome e marcatore obbligatori: fallo rispettare dal codice, non solo dal documento"; no ground behind a state, write what would reopen it; code, changed lines and heat map later, each with its condition; the distance between the hues becomes a test in the increment that brings the roles; every increment under 1000 lines written by hand.

The bar, file by file: `.ai-docs/principles.md` (21), `README.md` "Design characteristics", `.claude/skills/revisiona/checklist.md`, `.claude/skills/sistema-progetta/SKILL.md` ("Role and bar"), the ADRs in force on colour, data and the generated files (`.ai-docs/decisions/README.md`; at least 0005, 0014, 0018, 0024, 0050, 0080, 0092, 0117, 0120), `.ai-docs/topics/colour.md`, `.ai-docs/topics/design/data.md`, and the code the drafts change.

A scratch clone with the four increments applied on today's `origin/main` is in `<scratch>/c/repo`, branch `ontoday` (the increments are `ontoday~3`, `~2`, `~1`, and the tip). You may read it and run the unit tests there: `cd <scratch>/c/repo/armorer && CHROME_BIN=$HOME/.local/share/mise/installs/http-chrome-headless-shell/159.0.8154.112 GO_BIN=$HOME/.local/share/mise/installs/go/1.27.5/bin bash ../../env.sh go test ./...`. If you change a file there to try a fault, put it back with `git checkout -- <file>` and leave the tree clean, on the branch `ontoday`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun." Does the design do what was asked, no less and no more? Is every claim and number of the report true (run the scripts of `source/rule/`, the counts, the tests)? Try to break the guard of the categories, the constraint `told`, the tests on the steps with no role and on the violet, with cases the author did not list. Does it contradict an ADR, a doc or a choice of the user? Is a one-way door hidden? Is something speculative, or unsaid? Would the plan hold for whoever implements it?

Rules: no `WebFetch`; no long test; write nothing in the working tree of the project; use `<scratch>/critic-d` for scratch files and nothing else. Never open `../assets/` nor any file of `Myndex/SAPC-APCA` or `apca-w3`. Do not start other agents. The computer is shared: one thing at a time.

Answer with "### Reply A", then the findings numbered A1, A2, …, each with gravity (blocking, important, minor), what, evidence (a command and its output, or a file and line) and what would fix it, ordered by gravity; at the end one line "- Count A: N findings: B blocking, I important, M minor".

## Reply of the critic of the design

- Given: the report and its `source/`, the four increments on `ontoday` (`ba0b55b`), the request, the later decisions and the bar. Not given: the scratch folders `space/` and `signs/`, so I looked at four of the kept renders (`series`, `signed-page`, `forced`, `places`) and could not make them again. The brief states the decisions already taken. I treated them as constraints, not as proof.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- Scratch: `<scratch>/critic-d/`. `a.py` there is run from `w/rule/` and holds the calculations below. `g.html` is the browser trial. My faults were planted only in my own clone, `w/repo`. The branch `ontoday` and the working tree were not changed.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **The "equal" series are not equal in weight, and the heaviest one changes with the theme.** "What waits" justifies the roles with "grey says that one line matters more". The four hues keep almost the same spread of contrast as the greys. In light the rose is strongest; in dark the blue is. The same chart stresses September in light and March in dark, and `series.png` shows it. The report never names this cost, and it is missing from the list the user signs. | important | `a.py`, Lc on the page. Light: categories 69.3, 59.7, 78.6, 51.6 (spread 27.0), greys 82.3, 72.1, 61.7, 50.2 (32.1). Dark: categories 74.3, 56.5, 63.7, 49.2 (25.1), greys 77.9, 68.0, 59.3, 49.1 (28.8). The report's own "Categories" table has the same category values. | reproduced | a render or measure showing that readers give the four the same rank in both themes |
| A2 | **The chosen set is not what the search found, and the search refuses it.** The report says "The hues were found by a search over 360 sets". The chosen hues (110, 195, 245, 340) are in none of the eight rows of `joint.txt`. With the dark steps the report ships (74, 69, 84, 79 in that hue order), `joint.py` scores them **0**: their no-colour distance is 0.0393, under its floor of 0.04. The shipped tokens reach 0.041 only because chroma is rounded to 0.005 afterwards. 75 of the 360 sets reach a score of 1.00, so there was a choice, and its reason is written nowhere. The "same order of lightness in both themes" run scored 0.99 for other hues, and the report does not mention it. | important | `a.py`: `dark [(0, (74, 69, 84, 79), 0.0523, 0.0393, 0.0657, 47.8)]`; `ties at 1.00 75`; rounded least 0.04095. `results/joint.txt` lists only sets with teal 185, 200 or 205. | reproduced | a kept output that shows this set and these steps chosen, with the criterion |
| A3 | **The distance from the states is given for typical sight only, and that is not said.** The request asked for the three deficiencies. The report writes "From a state, the nearest is 0.076 in light … 0.065 in dark". `joint.py` and `apart.py` measure this with typical sight alone. With tritanopia, rose is 0.020 from the warning in light, and blue is 0.014 from the success in dark. With deuteranopia, rose is 0.049 from the success in light, and teal is 0.039 from the structure, the colour of the grid lines, in dark. No test holds any distance from a state: `told` covers only the four among themselves. The hue-family test cannot see this. | important | `a.py`: `cat 3 340.45 tritanopia warning 0.02`, `cat 1 245.84 tritanopia success 0.014`, `cat 4 195.69 deuteranopia structure 0.039`. In `joint.py`, `away` uses `labs[0]`. The signed states are already as close as 0.004 to each other (dark, deuteranopia), so the icon and the word carry them. The fault is the unsaid number, not the colour alone. | reproduced | a sentence or test in the work that gives these values |
| A4 | **The guard gives the hue with no marker drawn and no name shown, in cases CSS could refuse.** An empty `<g data-marker="circle"></g>`, a name with `display="none"`, a name with `hidden`, and a name holding only an empty `<tspan>` all get the blue. The decision was to have the code enforce both. The report lists "a marker that is declared and not drawn" and "a name of spaces" as things the sheet cannot see. That is not true of an empty group or of `[hidden]`. Hidden names are not listed at all. The project's own browser page uses empty marker groups as its "whole" cases, so the test enshrines the hole. | important | `g.html` in the pinned browser: `empty_marker`, `hidden_name`, `hidden_attr` and `empty_tspan` all give `oklch(0.52 0.075 245)`, the same as `good`. `testdata/browser/page.html`: `<g data-marker="circle"></g>` in `.whole`. | reproduced | the same page giving the ink for these cases |
| A5 | **"Four increments, each … reverted alone" is false.** With all four merged, reverting 3 breaks the build. Reverting 2 stops on conflicts. | important | In a clone of `ontoday`: `git revert HEAD~1`, then the tests: `cmd/generate/main.go:153:14: undefined: css.Peers`. `git revert HEAD~2`: git stops and asks to skip or abort. | reproduced | a revert of 2 or 3 alone that passes the tests |
| A6 | **Increment 3 ships code that nothing uses.** The plan says "No token uses them yet": `internal/vision` and `css.Peers` have no caller outside their tests until increment 4. If 4 is delayed or refused, dead code stays on the main branch, against principles 5 and 10. Increment 1 has a milder form of the same fault: a rule file and a generator that generate nothing yet. | minor | The plan's rows 1 and 3. `git show HEAD~1:armorer/cmd/generate/main.go \| grep -c Peers` gives 0. | verified | a production caller at increment 3 |
| A7 | **The claim that nothing signed changes has no kept output.** "8 signed pages in two themes are the same, pixel by pixel" is in the Summary and in what the user signs. `source/README.md` says `results/` is what the last run of each script printed, but no file there holds the output of `real.py compare`. | important | `grep -rl "pixel by pixel"` over the report's folder finds only `real.py`. The claim is plausible: increment 2 leaves the sheet and the views unchanged, and increment 4 only adds rules. | verified that the output is missing; the claim itself not run | the 16 lines of output and the control line |
| A8 | **The reason for putting off coloured code has one false number and others with no source.** "A word of code at weight 400 needs Lc 90, and only one step in each theme gives it" is false in light: steps 24 and 31 both give it, as the report's own table says ("24, 31: words, Lc 90 and more"). The distances 0.055, 0.025 and 0.007 are in no result for code, and no script prints them. I could match them only by guessing the hues 195, 245, 340: at step 45 in light, 0.055 typical and 0.007 deuteranopia; at step 89 in dark, 0.025 typical. There the dark deuteranopia value is 0.003, which is worse than the figure given. | minor | `results/jobs.txt`: `light 24: … 95.2 to 95.6`, `light 31: … 90.9 to 91.9`. `a.py`: `dark 89 (195, 245, 340) … 'deuteranopia': 0.003`. | reproduced | the script and hues behind the three numbers |
| A9 | **One planted fault does not test what its name says.** "Two series a deuteranope cannot tell" moves olive to `110.45`, beside rose `340.45`. A deuteranope tells them apart at 0.077. The test fails because of sight with no colour, at 0.008. So both faults against `told` prove only the no-colour part, and the row "two that a deuteranope cannot tell" is not proven. | minor | `a.py`: `fault 110.45/340.45 {'typical': 0.117, 'deuteranopia': 0.077, …, 'no colour': 0.008}`. | reproduced | a fault where the least is a deficiency and `TestGapsHold` fails |
| A10 | **The violet test compares two exact numbers.** It refuses a role only when its hue equals 58.81 or 298.81. With the violet family at hue 299 and the error role on `299.45`, `TestSignalVioletStaysTheOnlyStrongSignal` passes. Five other tests fail, but they are tables of signed values, which whoever makes such a change updates in the same commit. | minor | In my clone, after generating again: `--- PASS: TestSignalVioletStaysTheOnlyStrongSignal`. | reproduced | the same change refused by this test |
| A11 | **The docs still state the decision this report replaces.** ADR 0129 is "Accepted" and says no family, and `topics/colour.md` says "eight, by hand … no hue has a family". No new ADR is written, and the plan names none: it only says the docs in `.ai-docs/code/` change. Whoever starts increment 1 finds an ADR in force that forbids it. | important | `.ai-docs/decisions/README.md:135`, `.ai-docs/topics/colour.md:78-79`, `.ai-docs/topics/design.md:208`. `git status` shows only the report and its folder. | verified | the ADR and doc changes, or a line of the plan that places them before increment 1 |
| A12 | **`README.md` does not say that the marker and the name must be direct children.** It says "a group that holds the marker of its place and its name". A name inside a wrapper, as chart code often has it, loses the hue with no reason given. | minor | `g.html`: `wrapped` gives `oklch(0.2 0.0121 278.34)`, the ink. | reproduced | the words in the draft of `README.md` |

What would fix each:

- A1: choose steps closer in contrast, or keep one order in both themes. Otherwise write the cost, with the numbers, in the sign-off list.
- A2: keep the output that chose this set, say why it beats the 75 ties, and run the search on rounded chroma. Or take a set the search accepts.
- A3: give the table for all five kinds of sight, and say that the icon and the word carry the state. Add a test if a limit is wanted.
- A4: refuse `[hidden]` on both, and refuse a marker that is an empty `g`. Put drawn markers in the test page. List what still passes.
- A5: say that the increments are reverted from the last back.
- A6: join the unused parts to the increment that uses them, if the 1000-line limit allows. 500 + 639 does not fit whole, so move `internal/vision` or the guard, not both. Otherwise state the cost.
- A7: keep the output of `real.py compare` in `results/`.
- A8: correct the sentence, and keep the script and hues.
- A9: rename the fault, and plant one that only a deficiency catches.
- A10: refuse a range of hues round the two brand hues, or refuse the two families by name.
- A11: write the ADR that supersedes 0129 and the line it changes in 0024, and correct the two docs, before increment 1.
- A12: add "as its direct children".

- Runner-up, the 16 steps that roles take: it serves every role the report ships, today and new, with the same rule, the same four hues and the same guard. It leaves no step without a role, so it needs no list of 117 exceptions, and it keeps the driver that ADR 0129 put first. The whole families win only because the user asked for richness, which settles it. The report says this fairly.

- Right as it is:
  - The 133 steps, 10 families, 117 without a role and 8 signed steps unchanged: `compare.py` prints the same as its kept result.
  - `apart.py`, `jobs.py`, `uses.py` and `joint.py 0.62 0.09` print exactly their kept results.
  - The line counts 783, 688, 500 and 639, and the 1,492 generated lines, are exact. Each increment is under 1000.
  - The style sheet and the views do not change with increments 1 and 2: the diff of `tokens/generated/` holds the new file alone.
  - Every test passes on the tip, the browser ones included.
  - A colour with no role planted in `primitive.brand`, the one group the waiting-steps test skips, is still refused, by `TestBrandColorsServeOnlyTheRolesTheirCardsName`.
  - No contradiction found with ADRs 0005, 0018, 0080 or 0092. Leaving the four out of the JSON by name is the way ADR 0120 allows.
  - The one-way door of the roles and the three attributes is named, with its date.
  - Paper takes the greys, and forced colours take the system ink, in the renders and in the sheet.

- Count A: 12 findings: 0 blocking, 6 important, 6 minor
