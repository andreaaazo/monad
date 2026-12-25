<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the crit of the full palette, 2026-12-25

The briefs and the replies, word for word, but for the paths of the computer, written `<worktree>`, `<scratch>`, `<tools>` and `<references>`, and for the headings of the replies, one level lower. Both critics read `.ai-docs/reports/systems/2026-12-25-full-palette.md` and its plates as the commit `3b0b2c6a` holds them; the plates and the diffs of `2026-12-25-full-palette-2/` were made after. The verdicts are in `.ai-docs/reports/crits/2026-12-25-design-systems-full-palette.md`, "Independent critique".

## Brief of the visual critic

You read the design of a full colour palette for Armorer, the design system of Monad. The repository is the worktree `<worktree>/armorer` (call it R). Read-only there; anything you compose goes in `<scratch>/crit/v`. No WebFetch, no long test, no network but WebSearch if you must. Never read `../assets/`. The computer is shared: few processes at a time.

**First, look.** Before you open any other file, look at these renders with Read, each at its size of use, and write your first look (three lines: what it says, to whom, what makes it different), then what a reader would believe changes for them. All are in `R/.ai-docs/reports/systems/2026-12-25-full-palette/`; the light theme is above or to the left of the dark one; scale factor 1 unless said. Size in CSS pixels:

- `options.png` 2780 × 1668: the palette, today and two options, each theme 1390 wide
- `series.png` 1496 × 1200: a chart in two ways, each panel 748 wide
- `page.png` 2150 × 2860: a page at windows of 1440, 390 and 320
- `page-2x.png` 1560 × 2564: the page at 390 CSS pixels, scale factor 2
- `signed-page.png` 2880 × 1928: a page signed before, two ways, each 1440 wide
- `vision.png` 3740 × 1200: simulated kinds of sight, each panel 748 wide
- `states.png` 2244 × 1200, `forced.png` 2244 × 600, `guard.png` 2244 × 1200, `places.png` 1497 × 600, `artwork.png` 1496 × 420: panels 748 wide
- `later.png` 1632 × 1353: what waits, each theme 816 wide

**Then the bar**, whole: `R/CLAUDE.md`, `R/.ai-docs/crit.md`, `R/.ai-docs/craft.md`, `R/.ai-docs/agency.md`, principles 19 to 21 of `R/.ai-docs/principles.md`, `R/.ai-docs/topics/design.md`, `R/.ai-docs/topics/colour.md`, the signed brief `R/.ai-docs/reports/briefs/2026-12-19-colour-language.md`, `R/README.md`. The level references are images in `<references>/references/`; "Level references" of `topics/design.md` names which are ordinary, good and excellent for a colour specification and for colour in evidence: look at those.

**Only then the rationale of the author**: `R/.ai-docs/reports/systems/2026-12-25-full-palette.md`. It ends with an earlier critique and its verdicts: judge the work, not that list.

**The request, as given**: «serve la palette piu ricca no? piu che come oggi. Non mi pare un design system completo con 8 colori no?» (the user, of the eight chromatic steps of today). And for this crit: «La critica guarda le tavole come le vede un lettore: la palette è coerente con lo stile del design system, le famiglie si distinguono, i nomi dicono il giusto, e che cosa chi usa Armorer vede davvero cambiare dopo gli incrementi 1-3.»

**Closed, not to be reopened without a new fact** (they were decided): 133 steps in ten families; the roles of the four hues wait for a signed chart of equal series, so increments 1 to 3 ship now and 4 waits; no ground behind a state (ADR 0080, of the user); the signed colours stay as they are.

**The question: find what is wrong.** Judge by the creative rubric of `crit.md` and by the craft, each finding at a render and a place in it, and answer in particular:

1. Does the palette look like it belongs to this design system: its brand colours, its muted colours, its one violet? Which row or step does not, and by what visible thing?
2. Do the ten families read apart, at the same step, in light and in dark, as swatches and at the size of a small mark? Name the pairs that do not, and measure them (OKLab distance; `R/.ai-docs/reports/systems/2026-12-25-full-palette/source/rule/colour.py` has the functions, or your own).
3. Do the names on the plates say the right thing, to someone who knows the brand colours (Signal Violet, Resonance Ember, Flux Blue) and to someone who then opens the tokens? The rule and the tokens the design would ship are in `<scratch>/crit/code/armorer/tokens/` (git tag `base`: today; tag `three`: after the three increments that ship now; branch tip: after the fourth).
4. Do the plates tell a reader truthfully what changes after increments 1 to 3? What would they expect that will not happen?
5. Does each plate say by itself what each part of it is?

Reply in English with: your first look; the answers to the five questions; then the findings, numbered `V1`, `V2`…, the gravest first, each with its gravity (blocking, important, minor, preference, by `crit.md`), its kind, the render and the place, the evidence anyone can rerun, a concrete fix, and what the fix may cost the character of the work. Then what gives the work its character. Then what you could not verify. No verdict on whether it should ship. If nothing is wrong at a place, say so: do not fill a list.

## Reply of the visual critic

- **Given:** the twelve plates, the bar, the level references, the rationale (opened after the first look) and the scratch code at `base`, `three` and the tip. **Not given:** the Figma file, any artwork made with the two artwork rows, or any page of a real product. The brief carried closed decisions, which I respected, but no author verdict on quality. The rationale holds an earlier critique; I did not judge from it.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **How I looked:** the large plates (`options`, `page`, `signed-page`, `vision`) reached me reduced. I judged only the full grid of `options.png` at 1:1, in two crops. My script and images are `m.py`, `a.png`, `b.png` and `marks.png` in `<scratch>/crit/v/`. Below, "`m.py`" means `python3 m.py` run in that folder. Distances are OKLab on the 8-bit colours, at the same step, in typical sight unless said.

### First look (written before any other file)

1. **What it says:** eight scattered steps become a full muted spectrum of ten rows by thirteen, most of it openly marked "no use yet".
2. **To whom:** a maintainer deciding on a palette, more than a designer picking a colour. No step says what it is good for.
3. **What makes it different:** quiet rows around one saturated violet dot that belongs to none of the squares, and the honest count of what has no use.

**What a reader believes will change:** charts get four coloured series, because most plates show exactly that. Blue, teal, olive and rose become available on pages, and violet and copper can be picked up for artwork.

### The five questions

**1. Does it belong to this system? Mostly yes.**
- The rows are muted, and the darks and lights lean to Void and Paper. Signal Violet is visibly the most vivid point: the nearest step is 0.074 away, and the strongest step has 71% of its chroma.
- **The row that fits least is Blue (245).** It sits directly above the brand's own blue and is more vivid: chroma 0.085 at steps 59 and 64, against 0.072 for Flux Blue. It is called "Blue" while the brand's blue is called "Slate", so the invented blue looks like the main one (V1).
- **Violet 59 and 64** are the steps nearest to being a second violet. Keeping them out of every role is the right answer.

**2. Do the ten families read apart? Not all of them.** One just noticeable difference is 0.02. The project's own floor for telling two series apart is 0.04.

| Pair | 24 | 38 | 45 | 52 | 64 | 69 | 74 | 84 | 94 | Steps under 0.04 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Copper / Amber | 0.011 | 0.017 | 0.024 | 0.026 | 0.033 | 0.034 | 0.030 | 0.020 | 0.008 | **13 of 13** |
| Blue / Slate | 0.015 | 0.023 | 0.032 | 0.036 | 0.042 | 0.037 | 0.032 | 0.019 | 0.007 | **11 of 13** |
| Amber / Olive | 0.016 | 0.026 | 0.032 | 0.039 | 0.045 | 0.048 | 0.043 | 0.024 | 0.010 | 9 of 13 |
| Red / Copper | 0.026 | 0.045 | 0.053 | 0.066 | 0.058 | 0.052 | 0.044 | 0.026 | 0.011 | 6 of 13 |

- Over all pairs and steps, 116 of 585 are under 0.04 and 27 are under 0.02.
- As swatches in a sorted grid, steps 38 to 79 read as ten rows, because position helps.
- As a 10 px dot or a 2 px line (`marks.png`), Copper and Amber merge on the light page up to step 52. Blue and Slate are close, and everything at 24 and 31 is nearly black. On the dark page, everything at 89 and 94 is nearly white.
- The distances do not depend on the theme. What changes is which end disappears.
- The four hues chosen for series are not among these failures, at the steps chosen for them.

**3. Do the names say the right thing? Not to someone who knows the brand.**
- Someone looking for Flux Blue goes to "Blue" and finds another hue. Flux Blue sits in "Slate", unnamed (V1).
- The Signal Violet dot is labelled "artwork", but it is the mark of the result on every page (V2).
- Someone who opens the tokens finds `110`, `195`, `274`, `299`. The plates never print these numbers, and the names appear only inside descriptions (V8).

**4. Do the plates say truthfully what changes after increments 1 to 3? In pieces, never in one place.**
- **What really happens for a user of Armorer: nothing visible.** `armorer.css` and `armorer.views.json` have the same SHA-256 at `base` and `three`. `README.md` is identical. The changelog gains one description of Delete and a reworded line on primitives, and never says that ten families exist.
- **What a reader would wrongly expect:** coloured series in charts, a blue to use, artwork colours to pick, coloured code and a heat map (V3).

**5. Does each plate say by itself what each part is?**
- **Yes:** `series.png`, `guard.png`, `forced.png`.
- **In part:** `options.png` (V2, V4, V6, V7, V9), `vision.png` (V11), `signed-page.png` (V12), `artwork.png` (V10).
- **No:** `page.png`, `page-2x.png`, `states.png`, `places.png` and `later.png` do not say that what they show is not shipping (V3).

### Findings

No finding is blocking.

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| V1 | **The brand's blue is called "Slate", and a hue that is not the brand's is called "Blue".** Whoever knows Flux Blue picks the wrong row. The wrong row is also the more vivid of the two, directly above. | important | composition | `options.png`, rows Blue and Slate, both themes | `rules/chromatic.json`: 245 is "Blue", 273.81 is "Slate, the hue of Flux Blue". `m.py`: chroma 0.085 against 0.072. Flux Blue is 0.022 from Slate 64 and 0.047 from Blue 64. | seen, measured | Readers who know the cards finding Flux Blue in "Slate" unaided |
| V2 | **The plate says violet is for artwork, but Signal Violet has a role on every page.** Two different things share the row label: the dot (a mark with a role) and the thirteen steps (forbidden to roles). In "Today" the dot is alone in its row, so the label is simply false. The key also calls the 26 steps of violet and copper "no use yet", as if they waited for a role, while a test refuses them one. | important | execution | `options.png`, "Today", row Violet; "First", rows Violet and Copper; key, "no use yet: 117" | `theme/light.tokens.json:106` and `dark.tokens.json:106`: `color.mark.node` is `{primitive.brand.primary}`. `artwork.png` itself says "The result, Signal Violet". `chromatic_test.go`, `TestSignalVioletStaysTheOnlyStrongSignal`. | seen, verified | None expected |
| V3 | **No plate says "after these three increments, no page changes".** The report says it, but the plates do not. Most of them show coloured charts. `page.png` and `page-2x.png` look like finished Monad pages with no note. `states.png` and `places.png` show the four hues with no "later". `later.png` never says "later" and has no overall title. It draws red and green grounds with no word that they are refused today. On `options.png`, "First" and "Second" read as a sequence in time, and neither is marked as chosen. | important | composition | The places named; `options.png`, the three headings | In `armorer/tokens/generated`: `git show base:…` and `three:…` of the CSS and the JSON, piped to `sha256sum`, are equal. `git diff --stat three HEAD` on that folder gives `armorer.css`, 50 lines. | seen, reproduced | A plate that states it |
| V4 | **The palette plate is a catalogue, not a specification.** It gives a name and a lightness, but not what a step can do. That is the level of `tailwind-colors`, the "ordinary" reference. The jump to `geist-colors` is "every step has a purpose". Without its brand dots the grid would serve any brand, so it fails the swap test. The answer already exists in the report ("What each step can do") and is missing from the plate. | important | concept | `options.png`, "First", under the axis of numbers | Brief, "Level references". Report table: 38 and 45 are words in light, 59 and 64 a line or a mark, 84 and 89 words in dark. | seen | A rendered palette page with that map |
| V5 | **Two pairs of families are hardly two families.** Copper and Amber are under 0.04 at every step; Blue and Slate at 11 of 13. The plate promises ten. Harm today is limited: copper takes no role, and Blue 52 is 0.107 from the Flux lines of the grid. But an artwork copper at 45 beside a warning in amber 45 is 0.024 apart. | important | concept | `options.png`, rows Copper and Amber, Blue and Slate, steps 24 to 52 and 79 to 94; `marks.png` | `m.py`, "neighbour pairs" and "all pairs <.04" | measured | A render at mark size where readers sort them right |
| V6 | **The "Today" count is wrong, and it feeds the very question asked.** The brand has five colours, not three. The 22 neutral steps, already generated by a rule, are absent. The user judged "8 colours" incomplete, and the plate repeats that number instead of showing the whole. | important | execution | `options.png`, heading "Today: 8 steps by hand, and the 3 colours of the brand" | `topics/colour.md`, "Brand colours": five. `git show base:armorer/tokens/generated/neutral.tokens.json`: 22 values. | verified | A heading that limits itself to hues |
| V7 | **The ends of the grid vanish.** Step 94 on the light page and step 24 on the dark one have no edge. The columns that show how far the palette reaches cannot be judged. Both Tailwind and Geist draw a hairline around their swatches. | minor | execution | `options.png`, light, column 94; dark, column 24 | `m.py`: step 94 is 0.023 to 0.035 from the page, step 24 is 0.051 to 0.073; APCA gives Lc 0 for both | measured | none |
| V8 | **The tokens speak of a use that does not exist, and lose the uses that do.** After increment 2, 52 steps say "a series among equals", with no such role. The signed reds lose "Red ink for a light surface" and "deep enough to fill under light text". All 15 red steps now say "Red: an error, and Delete". Families are also stored in text order, 110, 150, 195, 245, 27…, not in the hue order of the plate. | minor | execution | Plate row labels against `generated/chromatic.tokens.json` at `three` | `git show base:armorer/tokens/primitive.tokens.json`, lines 67 to 150, against the generated file. `category` occurs 0 times in `theme/light.tokens.json` at `three`. | verified | none |
| V9 | **Three signed steps have no number, and marks cover other steps.** 42, 47 and 72 are not on the axis. Red 45 is a sliver between two rings. The copper dot hides part of 64, the violet dot part of 69. No dot carries its brand name. | minor | execution | `options.png`, "First", row Red at 42 to 47, row Slate at 72, rows Copper and Violet | `a.png`, `b.png` | seen | none |
| V10 | **`artwork.png` compares nothing and shows no artwork.** Light shows steps 45 to 64 and dark 69 to 84, with no reason given, so it looks as if the theme changes the colour. "This row" stands over two rows. It does not say how an artist gets the values: neither output holds them. | minor | composition | `artwork.png`, both halves and the sentence under the title | No output names a chromatic step: 0 matches for "chromatic" in `armorer.css` at `three`; the JSON is unchanged from `base` | seen, verified | none |
| V11 | **The distances on `vision.png` mean nothing to a reader.** "0.081 apart" has no scale. Nothing says that 0.02 is just visible or that 0.04 is the floor. The typical-sight panel is missing, so there is nothing to compare with. | minor | composition | `vision.png`, second line of every panel | seen reduced | seen | none |
| V12 | **The title of the wrong example contradicts its picture.** It ends "so it stays grey", above coloured lines. The left title says "the new style sheet": that is the sheet of increment 4. After increments 1 to 3 there is no new sheet. | minor | execution | `signed-page.png`, the two titles | `source/README.md`, steps 1 and 3: `after.css` comes from all four diffs | seen, verified | none |

#### Fixes, and what each may cost

| # | Concrete fix | Cost to the character |
| --- | --- | --- |
| V1 | On the plate and in the rule, name 273.81 "Flux Blue's hue" (short label "Flux"). Rename 245 to a word that is not the brand's, such as "Azure". Do the same for "Ember" instead of "Copper". No value and no path changes. | "Flux" and "Ember" say less of what the eye sees than "Slate" and "Copper". Keep the plain word second: "Ember, a copper". |
| V2 | Label the dots by name: "Signal Violet: the one mark of a result", "Flux Blue: structure, in light", "Resonance Ember: artwork". Label the violet steps "artwork alone, no role". Split the key: 91 "no role yet" and 26 "artwork alone, never a role". | A longer key. None to the look. |
| V3 | One line at the top of `options.png`: "Ships now: the steps, in the source. No page, style sheet or chart changes." Headings "Chosen: …" and "Not chosen: …". A line "Not shipping yet: waits for a signed chart" on `page`, `page-2x`, `states`, `vision` and `places`. On `later.png`, the title "Not in this work", with "refused today" on the two grounds. | The pages look less like real pages. Put the line outside the page frame. |
| V4 | Two rows under the axis, "in light" and "in dark", with the jobs of the report's table: words, strong words, line or mark, ground. | More text on a quiet plate. It is also the one change that lifts it from a catalogue to a specification. |
| V5 | Keep the hues: four of the five in these pairs are signed or tied to the brand, and the fifth, blue, is only traded. Moving blue to 235 raises its least distance from Slate over steps 38 to 79 from 0.023 to 0.031, but lowers the one from Teal from 0.042 to 0.033. Write on the plate and in the rule: "Copper and Amber, Blue and Slate: never told apart by colour alone". Add these pairs at mark size to the plate. | None to the palette. The claim "ten" becomes more modest. |
| V6 | Heading: "Today: 8 coloured steps, 22 neutrals, 5 brand colours". Add one neutral row, with Void and Paper at its ends, to "Today" and to the chosen palette. | One more row. It strengthens the idea, since the field of neutrals is what holds the crest. |
| V7 | A 1 px edge in a neutral around each swatch, lighter than the ring of a role. | Slight noise. It must not be confused with the solid ring. |
| V8 | Until increment 4, write "Olive: kept for a series among equals; no role yet". Let the rule carry a sentence for the signed steps. Print the number beside the name on the plate: "Olive 110". | None. |
| V9 | Print 42, 47 and 72 above their swatches. Put the brand dots above or below the row, with a tick at their lightness. | The dots lose the nice effect of sitting inside their own ramp. Keep them touching the row. |
| V10 | Show the same steps on both grounds. Write "these two rows". Say where the values are read. | None. |
| V11 | Add "0.02 is just visible; the floor is 0.04", and a first panel in typical sight. | A wider plate. |
| V12 | "A wrong use, only to compare: one line is the subject, so these should be grey." Left: "The signed page, before and after: the same". | None. |

### Character

These must survive the fixes:
- The muted rows, with the hue constant and the ends leaning to Void and Paper.
- One violet, outside its own ramp, that nothing else reaches.
- Words in ink, names at the ends of the lines, and a marker for each series.
- The plain honesty of "no use yet". Do not hide that number to make the palette look more useful.

### Runner-up

**The case for only the steps that a role takes:** every page in this report looks the same with it. It makes no promise that increments 1 to 3 cannot show, and it avoids Copper beside Amber and Blue beside Slate at steps nobody needs. The choice is closed, and nothing here is a new fact that reopens it.

### Right as it is

- **The signed colours:** the eight steps are all in the grid, and both outputs are byte-identical after increment 3.
- **The counts of the key:** 8 + 8 + 117 = 133, and the rings on the plate match them.
- **The four series hues in typical sight:** they read apart on `series.png` and at 390 and 320 px, in both themes, and stay calmer than the node.
- **`series.png`:** "as signed" beside "chosen for later" is clear and true.
- **`guard.png`:** both faults are named and visible.
- **`forced.png`:** shape and name carry everything.
- **The heat map of `later.png`:** it admits on the plate that it does not work yet.
- **The spacing of the columns:** it follows the real lightness, so the uneven gaps are truthful.

### Not verified

- The Figma cards: I used `topics/colour.md` for the names and the uses.
- What people do: whether readers mistake "Blue" for Flux Blue, or merge Copper and Amber. I infer it from the names and the distances.
- `page.png`, `signed-page.png` and `vision.png` at their pixels: I saw them reduced.
- The figures in the report on contrast, simulated sight and the planted faults: I did not rerun them. My minimum distances by kind of sight are for all ten families, not for the four series.
- Any test suite, and any printed sheet.

## Brief of the system critic

You read the design of a full colour palette for Armorer, the design system of Monad, with its drafted code. The repository is the worktree `<worktree>/armorer` (call it R). Read-only there; anything you write goes in `<scratch>/crit/s`. No WebFetch, no long test. Never read `../assets/`. The computer is shared: few processes at a time.

**The work**: `R/.ai-docs/reports/systems/2026-12-25-full-palette.md` with its renders and `source/` in the folder of the same name; ADRs 0130 and 0131 in `R/.ai-docs/decisions/`; what it changed in `R/.ai-docs/topics/colour.md`, `topics/design.md` and `topics/design/data.md` (`git diff 5b39ab69 -- .ai-docs/topics` in R shows it, with what came from main).
**The drafted code**: a clone in `<scratch>/crit/code` (yours to read and to run fast tests in; copy it into your folder before you change a file). Tag `base` is the default branch before the work, tag `three` the state after increments 1 to 3, the branch tip after 4. To run Go there: `export GO_BIN=<tools>/installs/go/1.27.5/bin CHROME_BIN=<tools>/installs/http-chrome-headless-shell/159.0.8154.112`, then in `code/armorer`, `bash R/.ai-docs/reports/systems/2026-12-25-full-palette/source/env.sh go test ./...` (seconds; write R out in full).

**The bar**, read whole: `R/CLAUDE.md`, `R/.ai-docs/principles.md`, `R/.ai-docs/crit.md` (the system rubric is yours: every row PASS, FAIL, NOT SEEN or NOT APPLICABLE, with its proof), `R/.claude/skills/revisiona/checklist.md`, `R/README.md` ("Design characteristics"), the ADRs in force that the work names (at least 0009, 0013, 0014, 0018, 0024, 0029, 0055 if present, 0080, 0092, 0103, 0108), and the signed brief `R/.ai-docs/reports/briefs/2026-12-19-colour-language.md`.

**The request, as given**: «serve la palette piu ricca no? piu che come oggi. Non mi pare un design system completo con 8 colori no?» (the user, of the eight chromatic steps of today). The details were delegated: ten families from a rule with its schema and tests; the signed steps identical; products see roles alone; hues for data that mean no state; the violet the only strong signal; what waits, each with its condition; increments under 1,000 lines written by hand. For this crit: «la palette è coerente con lo stile del design system, le famiglie si distinguono, i nomi dicono il giusto, e che cosa chi usa Armorer vede davvero cambiare dopo gli incrementi 1-3.»

**Closed, not to be reopened without a new fact** (they were decided): 133 steps in ten families; the roles of the four hues wait for a signed chart of equal series, so increments 1 to 3 ship now and 4 waits; no ground behind a state (ADR 0080, of the user); the signed colours stay as they are.

**The question: find what is wrong.** Each finding with evidence anyone can rerun. In particular:

1. What does someone who uses Armorer (the style sheet, the JSON of the views, `README.md`, `CHANGELOG.md`, the token files) see change between `base` and `three`? List it file by file from the diff, then hold the words of the report, the ADRs, `CHANGELOG.md` and the token descriptions against that list. Where does a sentence promise what will not be there, or miss what will?
2. The names: `primitive.chromatic.<hue>.<step>`, the descriptions each generated step carries, the words for the families in the rule, in the report and in the docs. Do they agree with each other, with the brand (Signal Violet, Resonance Ember, Flux Blue) and with ADRs 0009 and 0013? Can one name be taken for another thing?
3. Is every number and every claim of a test in the report true of the code? Try the ones that carry a decision. Plant faults of your own that the design says are held, in your copy, and report any that nothing catches, for increments 1 to 3 first.
4. Does the design hold without its fourth increment: anything in 1 to 3 that has no use, no reader or no meaning until the fourth ships; anything the docs say in the present tense that only the fourth makes true; anything that must be undone if the fourth never comes?
5. The two ADRs: is each claim supported, is what is delegated told apart from what the user decided, is anything of an earlier ADR broken or silently changed?

Reply in English with: the system rubric, row by row; the answers to the five questions; then the findings, numbered `S1`, `S2`…, the gravest first, each with its gravity (blocking, important, minor, preference, by `crit.md`), its evidence as a command or a file and line, and a concrete fix. Then what you could not verify. The report ends with an earlier critique and its verdicts: judge the work, not that list. No verdict on whether it should ship. If something holds, say so in a line: do not fill a list.

## Reply of the system critic

- **Given:** the report, ADRs 0130 and 0131, the topic changes, the drafted clone and the bar. **Not given:** the Figma file, any reader, any browser but the pinned one. The brief lists closed choices. I kept to them, except where a new fact is named (S6).
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **State of my work:** all trials ran in `<scratch>/crit/s/code`, a copy at tag `three`, where every unit test passes, the browser ones too. My plants are in `<scratch>/crit/s/p.sh`, the distances in `<scratch>/crit/s/d.py`. The worktree is untouched.
- Paths below are relative to `<worktree>/armorer`, or to `armorer/` of the clone at `three`.

### System rubric

| Criterion | Result | Proof |
| --- | --- | --- |
| Fidelity | PASS | `git diff base three --stat -- armorer/tokens/generated` lists only `chromatic.tokens.json`: sheet and views are the same bytes. 133 steps. The eight signed values are identical. |
| Completeness | FAIL, on words | The values are complete. The descriptions no longer say what a step is for (S2), and two families have no permitted user (S3). |
| Generativity | FAIL, in part | A new role finds its step. Artwork, the only stated use of 26 steps, has no route to them (S3). |
| Accessibility | PASS for 1 to 3 | No role value changes, and the signed pairs pass. For the four hues the weak cases are written (0.020 rose and warning, 0.014 blue and success). Forced-colour grid lines rest on `README.md` alone, as the report says. |
| Behaviour | NOT APPLICABLE to 1 to 3 | No component. For increment 4, NOT SEEN: a signed chart with keyboard and long names would show it. |
| Words | FAIL | S1, S2, S7, S9. |

### 1. What a user of Armorer sees change, `base` to `three`

| File | Change |
| --- | --- |
| `tokens/generated/armorer.css`, `armorer.views.json` | none |
| `README.md` | none |
| `CHANGELOG.md` | the bullet on primitives is reworded; one new "Changed" entry on `color.action.destructive.pressed` |
| `tokens/theme/light.tokens.json`, `dark.tokens.json` | the description of that one role; no value |
| `tokens/primitive.tokens.json` | the eight hand-written steps leave, with their descriptions |
| `tokens/generated/chromatic.tokens.json` | new, 1,492 lines, 133 steps |
| `tokens/rules/` | the chromatic rule and schema are new; `round` of the neutral rule changes unit |
| `tokens/constraints.json` and its schema | the group `told`, now required |
| `tokens/armorer.resolver.json` | one source and one description |

- The report is honest that no page changes: "No page shows a new colour yet".
- The changelog misses the one thing the user asked for (S1).
- The generated descriptions promise a use that will not be there (S2).

### 2. Names

- `primitive.chromatic.<hue>.<step>` obeys ADR 0009: rounded hue, integer lightness, no hue word in a path. ADR 0013 is untouched.
- Family words agree between the rule, the report and the plates.
- One word collides with the brand: "Blue" is not Flux Blue (S7).
- "Every family has the same steps" is not literally true (S9).

### 3. Numbers and tests

**True when rerun:**
- 133 steps; 125 with no role.
- The most vivid step has 71% of the violet's chroma.
- The line counts 781, 716, 460 and 697, and the generated 1,492 and 50.
- `results/faults.txt` holds 40 faults and one clean run.

**My plants at `three`:**

| Plant | Caught by |
| --- | --- |
| The nine dark aliases of `neutral.95` take `299.94` or `59.94` | not by the violet guard (S5); only by the signed tables, the list of waiting steps and the generated-file check |
| The same with `299.89` | the violet guard too |
| False uses in the rule (green "an error, and Delete", violet "any page may use it"), regenerated | **nothing** (S2) |
| Families in reverse order, regenerated | **nothing** (S9) |
| The warning takes rose `340.45` | signed tables and list only, no rule on meaning (S10) |
| A role names `80.47`, off the grid | `TestEveryFamilyHasTheSameSteps` and others |

### 4. Without the fourth increment

- **No meaning until the fourth:** the use written on 52 steps of olive, teal, blue and rose (S2).
- **No work of its own until the fourth:** almost all of increment 3 (S6).
- **To undo if the fourth never comes:** four descriptions in the rule and their 52 copies, plus `internal/vision` and `told`.
- `.ai-docs/topics/colour.md` and `topics/design/data.md` hold: they say "not built yet" and "the roles wait".

### 5. The ADRs

- What the user decided and what was delegated is told apart, in both ADRs and in the register.
- ADR 0131 is supported, and does complete ADR 0018 without changing it.
- ADR 0130 changes more of ADR 0024 than it says, and does not answer why ADR 0129 refused two of its families (S4). Its "Revisit when" contradicts its decision (S3).

### Findings

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| S1 | **The changelog hides the change the user asked for.** It never says that eight steps became ten families of 13, 133 in all. It says only that "neutral and chromatic steps" are derived "by a rule each", inside an old bullet. Its header promises "every change to a name, a value or a meaning". 125 new names enter unsaid. | important | `git diff base three -- armorer/CHANGELOG.md`; `grep -niE 'famil\|133\|copper\|olive\|teal\|rose' CHANGELOG.md` finds no palette entry | verified | a line that names the families |
| S2 | **The descriptions state uses that do not exist, and drop those that did.** (a) 52 steps say "a series among equals", which no role offers. (b) `150.24`, a near-black no role takes, says "Green: a success." (c) `27.42` said "deep enough to fill under light text" and `27.47` "Red ink for a light surface"; both now say "Red: an error, and Delete." (d) The file never says that no product reads it; `primitive.tokens.json` does. `README.md` sends readers to `tokens/` for "the rest of what a token can be". So pre-mortem 1 ("in no file that a product reads", "the rule … is in its description") is weak. (e) No test holds the words. | important | `tokens/rules/chromatic.json`; `tokens/generated/chromatic.tokens.json`; `grep -c 'no product'` gives 0 there and 1 in `primitive.tokens.json`; the false-uses plant passes every test | reproduced | a test that fails on the false uses, or a role that takes those hues |
| S3 | **Copper and violet are for artwork, and artwork cannot have them.** ADR 0130 says a product reads roles only and no role takes these two, so 26 steps have no permitted reader. It also says a family that gives no role in a year leaves the rule. These two are forbidden a role, so its own condition always removes them. | important | ADR 0130, "Decision" and "Revisit when"; the report, "The rule" and pre-mortem 3 | verified | a written route by which artwork takes a step |
| S4 | **ADR 0130 reverses earlier reasons in silence.** (a) ADR 0129 refused families for the violet and the ember by meaning, and because the ember "could be taken for" the warning. ADR 0130 gives both a family and never mentions it. Its predecessor's first driver, no colour without a meaning, is gone from the drivers. The measure (0.018 in dark) was also deleted from `topics/colour.md`. It still holds: copper `59.84` is 0.0181 from amber `80.84`, the signed dark warning. (b) It claims to win on "one line" of ADR 0024. That user decision also lists "the chromatic steps" among what is authored by hand, and generates only the steps "the roles reference". `topics/design.md`, "Engine", still says the first. | important | ADR 0129, "Decision"; ADR 0024, "Decision"; `git show 3b0b2c6a -- .ai-docs/topics/colour.md`; `d.py` | verified | a line of ADR 0130 that answers either |
| S5 | **The guard of violet and copper has an unstated hole.** The report says a test refuses a coloured role within 15 degrees, the plate `artwork.png` says "a test refuses a role that does", and the ADR says no role takes them. The test skips any chroma under 0.03. `299.94` and `59.94` (both 0.02) pass it, and "What each step can do" offers step 94 as dark text and light ground. Whoever updates the signed tables and the list ships a violet-family role with this guard green. | important | `tokens/chromatic_test.go`, `tinted = 0.03`; plant in `p.sh`: `TestSignalVioletStaysTheOnlyStrongSignal` is absent from the failures at 94, present at 89 | reproduced | the test failing on `299.94` |
| S6 | **Increment 3 guards the greys against almost nothing new.** New fact: for the signed greys, the distance in every sight equals the plain lightness gap within 0.0019. `fainter` already asks Lc 8 between neighbours. Over greys at Lc 45 or more, that alone keeps them at least 0.0526 apart in light. In dark it can fall under 0.04 only near lightness 0.91 to 0.95 (minimum 0.0385), lighter than any signed series. So 460 lines and a vision model serve the waiting hues. Verdict A6, "nothing in it is unused", is true only in form (principle 10). | important | my probe over all views, and a sweep of grey pairs with `contrast.Lc` and `vision.Least`; the report's own table shows 0.080 in all five sights | reproduced | a plausible change to the greys that `told` refuses and `fainter` lets pass |
| S7 | **"Blue" is not the brand's blue.** Hue 245 is "Blue: a series among equals"; Flux Blue, 273.81, is "Slate". Someone looking for Flux Blue's family lands on the wrong one. The two are 0.0199 apart at step 84 and 0.0075 at 94. | minor | `tokens/rules/chromatic.json`; `d.py` | verified | — |
| S8 | **The families merge at the ends, and the report does not say it.** At step 94, 15 of 45 pairs are under one noticeable difference (0.02); at 89, four; at 84, two; at 24, three. Copper and amber are the nearest at every step, 0.0074 to 0.0345. From 45 to 79 every pair is over 0.02. | minor | `python3 -I d.py …/chromatic.tokens.json`; visible in `options.png`, last column | reproduced | — |
| S9 | **Small words are untrue.** "Every family has the same steps" (schema, `Palette` comment): red has 15 and slate 14. The schema says a role that names another step adds it; the report says a role "takes a step that exists", and a test refuses the rest. The schema says families are "in the order of their hue"; reversed, all tests pass. The changelog says a step is "named by its lightness"; a chromatic one is named by hue and lightness. | minor | `tokens/rules/chromatic.schema.json`; `internal/ramp/rule.go`; plants above | reproduced | — |
| S10 | **Until the fourth increment, only the two artwork hues have a test of who may use them.** The goal "Data has hues that mean no state: a test" and pre-mortem 1, "in two tests", are true only once increment 4 brings `TestSeriesAmongEqualsTakeAHueWithNoMeaning`. | minor | that name is absent from `git show three:armorer/tokens/chromatic_test.go`; rose as warning fails only on signed tables and list | reproduced | — |

#### Fixes

- **S1:** add under "Added": "Ten families of colour under the roles, red, copper, amber, olive, green, teal, blue, slate, violet and rose, each in thirteen steps from dark to light, where there were eight steps in four hues. No role takes the new steps yet, so no page changes."
- **S2:**
  - Let the family description name the hue alone for the four waiting hues ("Olive."), and give them their use in increment 4.
  - Add to `chromaticDescription` "No product reads a step: take a role."
  - Generate the job by lightness, or keep the polarity words for the steps in use.
  - Add a test that compares each family's words with the roles that take it. Rerun the false-uses plant to see it fail.
- **S3:** write how artwork takes a step (for example, a drawing may copy a value and name its step), and exempt the two families from "Revisit when". Otherwise say plainly that they are there for richness only.
- **S4:** in ADR 0130, add the two 0129 reasons to "Rejected" or "Risks", with the 0.018 and why they no longer decide. Name both parts of ADR 0024 it wins on. Correct "Engine" in `topics/design.md` with increment 2.
- **S5:** also refuse, by alias, any role that names `primitive.chromatic.59.*` or `299.*`, whatever its chroma. Keep the hue test for the rest. Plant `299.94` to see it fail.
- **S6:** move increment 3 into the fourth, where it does real work. If it ships now, say in the plan and in A6 that it is preparation, and what `fainter` already holds.
- **S7:** call 245 "Azure" or "Sky", or call 273.81 "Flux".
- **S8:** add one line under "What each step can do": steps 24, 84, 89 and 94 do not tell every family apart, so a ground or a pale mark never identifies by hue.
- **S9:** say "the same thirteen steps, and any other a role names". Sort by hue in the generator or drop the claim. Say "by its hue and its lightness".
- **S10:** mark both sentences "with increment 4".

### Runner-up

The strongest case is the same rule with only the steps a role takes. A user of Armorer sees exactly the same result after increments 1 to 3, with no false descriptions and no orphan families. It loses on the user's own words, and that choice is closed. S1 to S3 are what the chosen option must fix to be worth its difference.

### Right as it is

- The signed steps, the sheet and the views do not move.
- The palette fits the system: muted, one shape of chroma for all, and the violet clearly the strongest on `options.png`.
- Between steps 45 and 79 the ten families can be told apart in typical sight.
- The sizes of the increments are as stated, each under 1,000 lines.
- Off-grid steps, a vivid family and a stale generated file are all caught.
- The new words of Delete match ADR 0092 and are the same in both themes.
- The costs of the four hues are stated plainly, the unequal weight included.

### Not verified

- The Figma cards, and any source outside the repository (CSS Color 4, the Machado matrices, the study of fifteen systems).
- The searches over 2,240 and 5,544 sets, and the pixel comparison of the signed pages: I read their outputs and did not rerun them.
- The order of the reverts, the 58 linter points, and conflicts with other branches.
- The 40 faults of the report: I read the list and ran my own plants. Theirs ran on the draft with increment 4, not at `three`.
- The guard of increment 4 in the browser, a printed sheet, and any person with a colour deficiency.
- Of the plates I looked at `options`, `artwork`, `later`, `series` and `states` only.
