<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Routes for the type language of Armorer, 2026-12-23

- Skill: `/direzione-esplora`
- Commit: 7e2bc01e009c1a34c32718f3e0d4635bba720997

## Summary

- A · "Two lines, one size: ours and the other." What rises is a pair of equal lines: monados, and what it is measured against.
- B · "Every claim has its proof on the same line. Where nothing answers, there is no line." A hairline runs from the last word of a claim to its proof.
- C · "No claim is bigger than its proof." A claim is exactly as tall as the lines that prove it, and stands beside them.
- The user chose C on 2026-12-23 (ADR 0032).
- Level: normal: the routes explore and the user chooses; nothing of the type is shipped.

## The brief

- `.ai-docs/reports/briefs/2026-12-23-type-language.md`, signed on 2026-12-23. Proposition: in Monad's work the proof is as easy to read as the claim. Idea: **Nothing sinks, one thing rises.**
- Conventions of the category, from the table of "Positioning" of the brief, measured at 1440 px: the running text is 13 to 20 px; the proof (legends, notes, tables, code) is smaller than the text in 9 of 11 rows, down to 0.65 of it; the largest text is 1.2 to 3.1 times the running text on a page that proves, and 3.5 to 4.6 on the home page of a brand; the title rises, and the result stays in the text or in a figure below it.
- What the routes leave: the small proof, and the title as the only thing that rises. What they keep: one column of text at a calm width, start-aligned; a table at reading size with rules and no boxes.
- Fixed in all three: the four faces in their roles (ADR 0030), the sizes and values of ADR 0031, the colour foundations (ADR 0018), one violet node in a view, the owner's artwork, and the same words.

Two words of the tables: the **jump** is the largest text over the running text; the **riser** is the element that rises in a view.

## Territories

| | A | B | C |
| --- | --- | --- | --- |
| Lever | how the artwork is made | the people who check a claim | the name: a monad is a unit that cannot be divided |
| Relation to what exists | extends it | departs from it | reframes the brief: not "how large is the title" but "how large may a claim be" |
| Evidence | "Narrow gaps bring a ridge forward. Wider gaps let it recede into the dark" (`596:3077`) | the brief measured the proof 10 to 35% smaller than the text, and counts distance as a way to sink | in the artwork each initial is as tall as the lines that bend to make it (`704:10`, `707:37`) |
| First line of its idea | same lines, one comes closer | every claim has its proof on the same line | no claim is bigger than its proof |
| Ground it excludes | no hairline that joins, no size tied to the proof | no text across the page, no large figure | no line that crosses the page, no connector |

## Exploration

Each territory was explored apart: A and B by a subagent each, C by the lead before it read their returns. The wide sheets are sketches at half size, not audited.

**A**, `A-wide-1.png`, `A-wide-2.png`, 16 versions. Version 3 grew: Barlow, two lines from margin to margin. After the critique its gap was closed from 112 to 96 px of line, and the idea was named again: the sheets show the first one.

| Fell | Why |
| --- | --- |
| 1, 2 · 84 px, Barlow and Inter | the first stops at two thirds of the page; the second could be anyone's |
| 5, 14 · thin strokes, second tone | elegant, but they recede, and the comparison sinks in tone |
| 6 · space alone, at 18 px | quiet without size is not found first |
| 7, 13 · on the edge of the text; the result in the title | three lines, and the two values no longer face each other |
| 8 · sizes that grow by steps | an eye chart, where the largest line is the comparison |
| 9 · Barlow 600 | rises by weight, against principle 4 |
| 10, 11, 12 · open gap, shifted line, aligned units | two lines and no pair; the common edge lost; a stutter in a sentence |
| 15, 16 · riser first, riser pushed right | nothing before it to come forward from; the page loses its edge |
| 4 · one row at 56 px | too near the text; kept for the second pair |

**B**, `B-wide-1.png`, `B-wide-2.png`, 18 versions. Version 18, both sides at one size, was chosen first and is still marked so on the sheet; after the critique version 12, where the result rises on its line, took its place. Version 10 gave the proportion of the columns, 9 the line and the node.

| Fell | Why |
| --- | --- |
| 18 · both sides at one size | two texts share the largest size, and neither rises |
| 1, 2 · equal columns, rules over rows | the site of any documentation; a specification sheet |
| 3, 11 · proof first, claim that rises | a figure met before one knows what it measures; a result that sinks |
| 4 · spine | the strongest image of those that fell; its claims are set to the end, against the brief, and are slow to read down |
| 5, 13, 17 · no fixed joint | proofs cannot be read down or compared |
| 6, 7, 8 · terrace, step with no line, line on the baseline | the common baseline lost; a crossing one must guess; a blank to fill in on a form |
| 14, 15, 16 · one face, heavy proof, sides that change | one voice; a page of bold; a story that cannot be read down |

**C**, `C-wide-1.png`, 15 versions of the unit of claim and proof. A second sheet, of titles and covers, holds the owner's artwork and stays outside the repository. Version 6 grew: a figure in Barlow 500, four lines tall; with it version 14, both figures as tall, but each with its own lines, after the critique.

| Fell | Why |
| --- | --- |
| 2, 3, 4 · thin strokes | the figure pales beside its lines, and thin strokes at large sizes are the fashion of the category |
| 5 · Inter for the figure | the claim and the proof become one voice |
| 1 · Barlow 600 | rises by weight as well as size |
| 7 · five lines, and later six (219 px) | larger than the message, and it left the comparison at 18 px |
| 8, 9 · the unit in the first line of proof, or at two thirds | a figure with no unit is not a claim; the shared base is lost |
| 10, 11, 12 · words only | the proof is as tall as the last line alone, so the rule no longer shows |
| 13 · proof before the claim | the lines are met before what they prove |
| 15 · the initial of its sentence | the text runs under the figure, and the unit loses its edge |

## Routes

### Palette, the same in the three

The colours are the signed foundations; no route adds one. Every text pair of the final pages, collected from the pages by `source/compare/pairs.mjs` in Evidence and Product, light and dark, and in Brand, cover, slide and CV; Lc is the APCA value, signed, by `apca-w3` 0.1.9 (`source/compare/lc.txt`, which adds the sizes and faces). `kit/tool.mjs audit` checks each text at its size and weight by the table of ARC Gold.

| Text, OKLCH | On, OKLCH | Lc | Used by |
| --- | --- | --- | --- |
| `#EABFB9` 0.841 0.050 27.4 | dark page `#121319` 0.188 0.012 277.7 | −73.1 | B, C: the run that did not load, 18 px at 500 |
| `#8A423B` 0.470 0.100 27.2 | light page `#F3F1F4` 0.961 0.004 314.8 | 76.6 | B, C: the same |
| `#D2D0D5` 0.861 0.007 304.2 | dark page `#121319` | −77.9 | A, B, C: secondary |
| `#D2D0D5` | Void `#030306` 0.100 0.012 284.1 | −78.5 | A, C: secondary |
| `#41414C` 0.380 0.019 285.5 | light page `#F3F1F4` | 85.4 | A, B, C: secondary, and all above 36 px |
| `#DFDDE1` 0.900 0.006 308.4 | dark page `#121319` | −85.8 | A, B, C: above 36 px |
| `#DFDDE1` | Void `#030306` | −86.5 | A, B, C: above 36 px |
| `#15161C` 0.202 0.012 277.8 | pressed `#E9E7EB` 0.931 0.006 308.4 | 91.0 | C: row under the pointer |
| `#F0EDF1` 0.950 0.006 317.8 | raised `#1E1F26` 0.241 0.013 278.9 | −94.7 | B, C: raised row, controls |
| `#121319` | `#F0EDF1` | 95.0 | A, B, C: primary button, dark |
| `#F0EDF1` | dark page `#121319` | −96.0 | A, B, C: text |
| `#F0EDF1` | pressed `#0C0D12` 0.160 0.011 276.2 | −96.4 | C: row under the pointer |
| `#F0EDF1` | Void `#030306` | −96.7 | A, B, C: text |
| `#15161C` | light page `#F3F1F4` | 96.8 | A, B, C: text |
| `#15161C` | raised `#FDFBFE` 0.990 0.004 314.8 | 102.8 | B, C: raised row, controls |
| `#FDFBFE` | `#15161C` | −104.7 | A, B, C: primary button, light |

Marks, at Lc 45 or more against what they touch: the violet node `#B184FF`, 45.1 on the light page, 51.0 on the raised row, −47.9 on its ink ring in light, −48.1 on the dark page, −46.8 on the dark raised row, −48.8 on Void; hairlines, 56.5 light and −52.3 dark; edges of controls, 58.9 and −49.1. No text above 36 px passes Lc 90.

### Type, the same faces in the three

Barlow, Inter, Literata and JetBrains Mono, all under the SIL Open Font License 1.1 ("Sources"). Nothing beyond them is needed by any route.

### A · Two lines, one size: ours and the other

- **Chain**: the artwork is one field of identical lines, and a ridge is lines run close; no line is drawn differently from the one beside it, so what rises is never one figure or one winner, but two equal lines with less than one line of text between them.
- **Stylescape**: outside the repository, `A/out/stylescape.png`.
- **Applications**: `A-evidence-light.png`, `A-evidence-dark.png`, `A-evidence-full-light.png`, `A-evidence-phone.png`, `A-product-light.png`, `A-product-dark.png`, `A-product-phone.png`, `A-cv.png`, `A-slide-1280.png`; Brand and the cover outside. 19 audits of its explorer, 0 problems; 12 rerun by the lead (`source/A/audit.txt`), 0 problems.
- **Type**: 18 on 28 for all that is read, 16 for controls, 28 for titles; the pair in Barlow 400 on a line of 6/7 of its size: 112 px in Evidence, 140 in Brand, 56 in Product, 96 in the CV, 98 on the slide and 42 on the cover at use. Jumps: 6.2, 7.8, 3.1, 6.0, 5.4, 2.3.
- **Shape, space, icons**: hairlines between rows only; spaces of ½, 1, 2, 3 and 4 lines of 28; one icon, the error; the node in the margin beside the first line.
- **Motion** (described, not seen): type does not move; the chosen run opens in its row in 160 ms, at once with reduced motion.
- **Voice**: "7.34 s with monados, 15 s with the NixOS default." "83 ms with monados, 35 ms with the NixOS default." "Choose the run to compare."
- **Gives**: the comparison at its full weight, and the loss in the same form as the win.
- **Risk**: it lives on comparisons, so in Brand and in the name of the CV the pair is a form only; without the pair, a good Swiss page; the first line may have no descender and at most 28 characters; at 200% on a phone the pair becomes three or four lines, and "Performance" is hyphenated at 320 px, against ADR 0031; the cover shows no conditions.
- **Cost**: one riser component with optical corrections by letter, a row that opens in place, a table of pairs, and an editorial rule.

### B · Every claim has its proof on the same line

- **Chain**: a technical reader believes a claim once its unit, sample and method are in sight; claim and proof are one line that changes voice at one place. A hairline runs from the last word of the claim to a joint at 1.414 to 1, where the proof starts on the same baseline. A sentence with no proof has no line, and the blank says so.
- **Stylescape**: outside the repository, `B/out/stylescape.png`.
- **Applications**: `B-evidence-light.png`, `B-evidence-dark.png`, `B-evidence-full-light.png`, `B-evidence-phone.png`, `B-product-light.png`, `B-product-dark.png`, `B-product-phone.png`, `B-cv.png`, `B-slide-1280.png`; Brand and the cover outside. 19 audits of its explorer, 0 problems; 12 rerun by the lead (`source/B/audit.txt`), 0 problems.
- **Type**: 16, 18, 26, 36, 52, 112. The result rises in Inter 400 at 52 against a claim of 26 in Barlow 600; the name in Brand at 112. Jumps: Evidence and slide 2.9, Brand 6.2, Product 1.4, CV 2.3, cover 2.0. Barlow takes `font-size-adjust` up to 26 px, to meet the x-height of Inter on one baseline.
- **Shape, space, icons**: a hairline only ever joins a claim to its proof; no rules between rows; spaces 7, 14, 28, 56, 84, 112; marks of 14 px.
- **Motion** (described, not seen): the line and its node leave one row and stand in the next in about 120 ms.
- **Voice**: "monados asks for the disk passphrase in half the time: 7.34 s against 15 s." "This is not the time to a usable desktop." "Milliseconds are off: Boot has only seconds."
- **Gives**: the page shows which of its sentences are backed. By the critic, the most recognisable with the name covered.
- **Risk**: more than half of the slide is empty; in Brand the line is about 60 px and reads as a dash; it needs short claims, and long prose with little proof is unsolved; only one run opens in the render; the measure "False clock on the network refused" is said once, by its claim.
- **Cost**: about 120 lines of CSS and no script, one primitive; the largest cost is writing each heading as a claim.

### C · No claim is bigger than its proof (chosen)

- **Chain**: the proof is as easy to read as the claim; in the artwork each initial is as tall as the lines that bend to make it; a monad cannot be divided; so claim and proof are one unit, and the lines of proof decide the height of the claim. Two systems compared are two claims of the same height, each with its own lines.
- **Stylescape**: outside the repository, `C/out/stylescape.png`.
- **Applications**: `C-evidence-light.png`, `C-evidence-dark.png`, `C-evidence-full-light.png`, `C-evidence-phone.png`, `C-product-light.png`, `C-product-dark.png`, `C-product-phone.png`, `C-cv.png`, `C-slide-1280.png`; Brand and the cover outside. 18 audits of the final pages (`source/C/audit.txt`): 12 with 0 problems, 6 of Evidence with 1 to 4. All of those but one are the head of the table, hidden from sight on a phone while each cell repeats its label, which the check reads as cut; the last is the title at 320 px, three lines at a line height of 1.2, which the brief allows in a title while no letters touch.
- **The rule**: size = ((n − 1) × line + cap height of the text) / cap height of Barlow, for n lines of proof, with n = 2, 3 or 4 only. The claim shares its top with the first line and its base with the last. On a narrow view it takes the largest of the three that fits, over its lines.
- **Type**: 18 on 28 for all that is read; 24 for heads, names in lists and Literata; 30 on 36 for the title; claims in Barlow 500 at 59, 99 and 139 px, for 2, 3 and 4 lines. On the lines of each medium: CV 16, 24, 51, 85; slide 18, 24, 30, 179 at use; cover 18, 49 at use. Names and tasks take a fixed step, never the length of a caption. Jumps: Evidence 7.7, Brand 7.7, Product 3.3, CV 5.3, slide 10.0, cover 2.7.
- **A figure and its unit**: one word, one size, one weight, a space narrower by a tenth of an em, never broken. Unit, sample, conditions and limits are the lines of the claim: there are no notes apart.
- **Shape, space, icons**: an axis at 632 of 1440, with only claims on its left; 28 px between two claims compared, 84 between sections; hairlines under rows only, no box; radius 2 px on controls; a ring on each row that can be chosen; the error an octagon in strokes of 1.75 px. The node closes a claim with a measured proof, like a full stop, or marks the chosen run, never after a name. The artwork is cropped under the type, never behind it.
- **Motion** (described, not seen): when another run is chosen, claim and proof change in the same frame; a figure never counts up.
- **Voice**: "7.34 s with monados, from the power on to the passphrase of the disk on the screen." "15 s with the NixOS default, on the same machine." "Read it as a comparison between two systems on one machine, not as the speed of yours."
- **Gives**: a rule in one line that a stranger can repeat and check by eye, the boldest jump on a page that proves, and a reason for every large size.
- **Risk**: a large figure is a known form, and only the lines beside it make it this one; on a phone the claim stands over its lines and the equal height is no longer seen; a writer may add lines to grow a claim; the left half of a long page is empty where nothing is claimed.
- **Cost**: one component, one formula with three steps, one axis per context, a script of about 40 lines for text that wraps, and a check that refuses a claim with no proof.

## Side by side

`side-evidence.png`, `side-evidence-dark.png`, `side-phone.png`, `side-product.png`, `side-cv.png`, `side-slide.png`: A, B and C, left to right, on the same content, reduced. Brand and cover are outside the repository, in `compare/out/`. The `before-*.png` sheets show what the critic judged, before the corrections.

| | A | B | C |
| --- | --- | --- | --- |
| Where the proof stands | under the claim | across, on its baseline | beside, at its height |
| What is met first in Evidence | a sentence of two lines | the result at the end of a line | two figures of the same height |
| Jump: Evidence, Brand, Product, slide | 6.2, 7.8, 3.1, 5.4 | 2.9, 6.2, 1.4, 2.9 | 7.7, 7.7, 3.3, 10.0 |
| On a phone | the pair holds, smaller | the line starts the proof's own row | the figure stands over its lines; the equal height is lost |
| Where it is weakest | pages with nothing to compare | the slide, and long prose | a phone, and long prose |

On a computer the three are different by construction. On a phone A and C come closer: both are large Barlow over a column.

## Recommendation

- Ship C. It is the only one of the three whose rule can be said in one line and seen without its explanation, it makes one thing rise the most, and it turns the proposition into a measure: a claim cannot be made larger than what proves it.
- The lead explored C. This is a reason to weigh the recommendation with care, and it was said to the user before the choice.
- Ranking: the lead C, B, A; the visual critic C, B, A, given on the versions before the corrections.
- Strongest case for B: any brand can set a large figure, and few can show which of their sentences are backed; it is the most recognisable with the name covered, and it carries the hairline and the node of the signed colour route.
- Strongest case for A: it gives the comparison its full weight, and the loss the same form as the win; the easiest to read at 390 px, and no failure in any audit.

## The choice

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| Which route? | C | C · No claim is bigger than its proof |

No "To decide" was open. No proposal of `.ai-docs/skills/learning.md`: every lesson below is `held:` or `work:`.

## Independent critique

- Level: normal: the routes explore and the user chooses.
- Critic: `.claude/agents/critic-visivo.md`, followed by a `general-purpose` subagent, since its own type was not available in the session.
- Count: 23 findings: 23 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 325,919 tokens, 9 minutes.

### Brief

You are the independent visual critic of the project. Read `/home/andreaaazo/Dev/monad/.claude/worktrees/open-source-typefaces/armorer/.claude/agents/critic-visivo.md` first and follow it whole: it sets your role, how you work, and the exact shape of your reply. It is given to you this way because its agent type is not available in this session. Of your tools use only Read and Bash (grep and find through it): no web, no subagent, no edit of any file of the repository.

**The request, as the user gave it**: explore the creative direction of the signed brief and bring three routes for the type language of Armorer, the design system of Monad, to choose from. The deliverable: three typographic routes, each from its own lever, on one same content at the size of use: a page that proves, on computer and phone; an opening in Brand; a list with its settings in Product; a page of the CV in A4; a slide; a cover.

**The renders** are in `/home/andreaaazo/snap/chromium/common/armorer-type-routes/`. Look at them before any other file. The routes are named A, B and C.
- Side by side, neutral labels: `compare/blind/` (`evidence`, `evidence-dark`, `evidence-full`, `phone`, `brand`, `product`, `cv`, `slide`, `cover`, `cover-390`, each `.png`; they are reduced).
- Each route alone, in `A/out/`, `B/out/`, `C/out/`, scale factor 1: `evidence-light.png` and `evidence-dark.png` (1440 × 900, first view), `evidence-full-light.png` (whole page), `evidence-phone.png` (390 wide, seen in views of 844), `brand.png` (1440 × 900, dark), `brand-full.png`, `brand-phone.png`, `product-light.png`, `product-dark.png` (1440 × 900; the render shows at once a row under the pointer, the chosen row, the row with keyboard focus, and a row that did not load), `product-phone.png`, `cv.png` (A4 at 1191 px wide, read at 210 mm) and `cv.pdf`, `slide.png` (1920 × 1080, seen at 1280: `slide-1280.png`), `cover.png` (1200 × 630, seen at 390: `cover-390.png`), `stylescape.png` (1920 × 1080).

**Your first look, by application first, stylescapes last**: write it before you open anything else. Then read the bar, whole:
- in `/home/andreaaazo/Dev/monad/.claude/worktrees/open-source-typefaces/armorer/`: `CLAUDE.md`, `.ai-docs/crit.md`, `.ai-docs/craft.md`, `.ai-docs/agency.md`, principles 19 to 21 of `.ai-docs/principles.md`, the signed brief `.ai-docs/reports/briefs/2026-12-23-type-language.md`, `.ai-docs/topics/design.md`;
- the level references: `/home/andreaaazo/.local/share/armorer/references/type-*` and the images of `kit/refs/` (level and intent, not forms to copy);
- what every route had to keep, and the shared words: `kit/KIT.md`.
Only then the rationale: `compare/rationale.md`, and from it each `RETURN.md`.

**The question**: find what is wrong with each route. Each finding names its route and carries evidence anyone can rerun. Does each do what was asked, no less and no more? Is each a real idea, visible in the renders without its explanation, or a style? Are the three different by construction? Does each one keep the brief: nothing under reading size, one thing that rises in each view, the proof at no distance from its claim, the faces in their roles, the medium's own needs? Which one would still be recognised as Monad with its name covered? Did any route drop, change or bend a fact of the shared content? Then **rank the three**, with the reason, and give the strongest case for each of the two not first.

Tools you may rerun, from the folder of the renders: `node kit/tool.mjs audit <page.html> --w 1440 --h 900 [--theme dark]` and `shot`, as `kit/KIT.md` explains; pages are in `A/`, `B/`, `C/`. Work in a new folder `crit/` there, and change nothing in `A/`, `B/`, `C/`, `kit/` or `compare/`. Remove no file you did not make. No command longer than two minutes.

Return only the reply in the shape that `critic-visivo.md` gives, with the ranking after the table. Every finding in one row of the table, its route in the first words of the finding. Never say who made a route, and never guess it.
### Reply

- Given: the renders of routes A, B and C, the blind side-by-side sheets, the bar, the signed brief, the level references, `kit/KIT.md`, and the rationale, which I opened after my first look. Not given: any verdict, who made a route, or a printed page. `critic-visivo.md` also allows WebSearch; the request forbade the web, so no outside mark was looked up.
- Tools: Read, Bash, Agent, Edit, Write, EnterWorktree, Skill, ToolSearch, SubagentHandback; the MCP tools of claude-artifacts and Claude Docs; more through ToolSearch (web, Figma, Drive and others). Used: only Read and Bash, then SubagentHandback for this reply. My crops, measures and audit logs are in `crit/` of the renders folder. No file of the repository, the routes, `kit/` or `compare/` was changed.
- First look, by application first, stylescapes last:
  - A says one measured sentence, both systems at the same size, in large light type that breaks out of a quiet column. It is for a reader who scans. The sentence is what differs; the letters and the page are not.
  - B says a claim and its proof stand on one line, joined by a wire that ends in a violet point. It is for a reader who checks. No other route looks like it, and it is the quietest.
  - C says a figure stands exactly as tall as the text that proves it, closed by a violet full stop. It is for a reader who scans, then verifies. It is the strongest image, and the nearest to a known form, the big number.

Paths are from the renders folder. "Audit" is `node kit/tool.mjs audit <page>` with the flags of `KIT.md`.

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **C: the comparison sinks.** Only monados' own figure rises; 15 s is a word inside a paragraph. The brief says the result rises "with the comparison that gives it meaning". On a slide the room sees a number and cannot tell if it is good. "83 ms", which is a loss, looks like a win. Fix, inside C's own rule: a claim of two lines, "7.34 s" over "15 s", as tall together as the proof, just as "Controlled / Performance" already is | important | concept | `C/out/evidence-light.png`, `slide-1280.png`, `cv.png` | 7.34 s at 218.7 px, 15 s at 18 px, a ratio of 12. On the slide, 282 against 24 at the size of use (audit) | measured | A line of the brief that lets the comparison stay at text size |
| 2 | **B: two texts share the largest size in the main views.** Title and result are both 36 px in Evidence, 52 in Brand and on the slide, 26 in Product and on the cover. The brief wants the result to rise, unless the title states it, and at most one element at the top size. I saw the title first, the wire second, the result third. The jump in Evidence is 2.0, that of PLOS ONE and Nature web in the brief's own table, not the bold space the brief claims. Fix: B's own version 12, where the result rises on the line and the claim stays at text or title size. The line, baseline and joint survive | important | concept | `B/out/evidence-light.png`, `slide-1280.png`, `product-light.png`; `B/out/wide-2.png`, 12 | Audit jumps: 2.0, 2.9, 1.44. The check passes only because `data-one` wraps both texts, as `B/RETURN.md` admits | measured | The owner ruling that a claim with its result is one element |
| 3 | **A: the stated idea is not in the renders.** "Same lines, one comes closer; the gap closes" cannot be seen. What shows is large light Barlow at line height 1, the usual Swiss setting. In Brand the effect reverses: the space between the two words is the widest in the type. Cover the big sentence and nothing says Monad. Fix: name the idea that does show, "the result is a whole sentence, the other system at the same size", and carry it to the slide, the cover and Brand | important | concept | `A/out/brand.png`, `evidence-light.png` | Ink of "Controlled" ends at y 343 and "Performance" starts at 409: 66 px open, against a whole text line of 28. In C the same gap is 28 px (`crit/m.py`) | measured | A reader who names "closed lines" from the render alone |
| 4 | **B: the line leads nowhere on a phone and on the cover.** It runs to the right edge and stops, while the proof starts below at the left. Claim and result then read as one four-line block. This is the route's only device, and it fails in the feed and on the phone. Fix: on narrow views put the node, or the node and a short line, at the start of the proof's own line, and drop the tails | important | composition | `B/out/evidence-phone.png`, `brand-phone.png`, `cover-390.png` | Tails at 390 px: 11 px at y 1864, 26 at y 940, 45 at y 716 (`crit/m2.py`) | measured | A phone render where the line touches its proof |
| 5 | **C: its rule measures height, not proof.** In Brand, the CV header and Product, what sets the size is a slogan or a status line. Product even gains two sentences that the shared content does not have ("Five runs are kept, and one did not load. Boot is chosen…"), against C's own "the author must not write lines to grow a claim". Size follows caption length, not importance. Fix: only a result takes the rule; names and tasks take a fixed step. In Brand, set the boot result beside the claim | important | concept | `C/out/brand.png`, `cv.png`, `product-light.png` | `python3 -I crit/txt.py product brand`, against `KIT.md`, section 3 | seen | Those two sentences in the shared content |
| 6 | **C: the cover changes the message.** "in half the time", "disk" and "NixOS" are gone. "not the default 15 s" is new wording and does not say whose default. The violet full stop also cuts the sentence in the middle. Fix: "7.34 s, against 15 s with the NixOS default", with the title kept | important | execution | `C/out/cover.png`, `cover-390.png` | `KIT.md`, section 6, against `C/cover.html` | seen | The owner accepting the new words |
| 7 | **C: a fact of the CV is bent.** "Selected work, from November 2026" is dropped, and the date moves to "One public repository since November 2026". monados and Armorer lose their date, and the CV now says how long the repository has been public, which the shared content does not say. Fix: restore the line | important | execution | `C/out/cv.png`, last entry | `C/cv.html` against `KIT.md`, section 4. A and B keep the line | seen | Proof that the repository was public in November |
| 8 | **C: there is no one scale.** The formula, and on a phone the width of the column, make a new size each time. The brief asks that every size be a step of one scale. Fix: keep 2, 3, 4 and 6 lines as named steps, and on a phone take the nearest step that fits | important | concept | All renders of C | Sizes at use, by audit: C has 16 (16, 18, 24, 30, 36, 40, 48.6, 50.9, 58.7, 85.2, 98.7, 111.3, 138.7, 141.7, 218.7, 282.1), A 9, B 5 | measured | A short list of steps that holds them all |
| 9 | **C: the idea disappears on a phone.** The figure sits over a proof about twice its height, so what is left is a big number and a dot. Fix: finding 1's two values on two lines, each with its own proof under it | important | composition | `C/out/evidence-phone.png`, first view | Figure 101 px tall (y 258 to 358), then 8 lines of proof at 28 px | measured | A phone render where the two heights are tied |
| 10 | **C: text at 200% does not fit at 320 px.** In Product the commits run past the edge; in Evidence "passphrase" in the title does. The target asks for both with nothing lost, and A and B pass the same Evidence and Product runs. Fix: let long words and codes break, and drop the 48 px indent of the rows there | important | execution | `crit/C-product-320-200.png`, `crit/C-ev-320-200.png` | Audit of `C/product.html` and `C/evidence.html` at `--w 320 --h 640`: 387 in 320, 336 in 320 | measured | An audit with no overflow at 320 |
| 11 | **B: Brand does not open.** The title is 52 px in a band of 298 px, and the artwork does all the work. The brief gives Brand the largest jump, and the owner's reference is about 7. Fix: let the line rise to about 112 px, on two rows if needed | important | composition | `B/out/brand.png` | Jump 2.9, the same as B's slide; C 7.7, A 12.4 (audit) | measured | The owner preferring a quiet Brand |
| 12 | **A: the cover claims and does not prove.** It is the only cover with no figure, while the brief's point of difference is the proof "on the cover as in the report". The node sits at the end of the small line, not beside "in half the time". Fix: "7.34 s with monados, 15 s with the NixOS default" as the riser | important | composition | `A/out/cover.png`, top right | `A/cover.html`; the kit made the figures optional, the brief's positioning does not | seen | The owner accepting a cover with no proof |
| 13 | **A: the limits fall outside the first view of Evidence.** The result shows with its sample, but the GRUB limit is under the fold. A reader who stops there misses it. Fix: put the conditions under the riser, in the note that already holds the sample | important | composition | `A/out/evidence-light.png`, `evidence-phone.png` | GRUB is near y 1092 of a 900 view, and near 1289 on the phone. In B it is at y 662, in C at 445 to 480 | measured | Reading "its view" as the window after a scroll |
| 14 | **B: the line loses its meaning by overuse.** "Where nothing answers, there is no line", yet it also joins labels to options, a name to its description and "Run it again" to a command. Product shows nine at once. Fix: in Product, only the task and the chosen run | important | concept | `B/out/product-light.png`, `brand-full.png` | Nine lines counted in the 1440 × 900 view | seen | A reader who tells a proof line from a label line |
| 15 | A: Brand shows only the tops of the initials in the first view, under a word at 12.4 times the text. The owner asked that this artwork be respected. Fix: 112 to 140 px, artwork whole | minor | composition | `A/out/brand.png` | The artwork starts at y 631 of 900; admitted in `A/RETURN.md` | measured | none |
| 16 | A: on a phone Brand, Evidence and Product all rise to 56 px, and the node floats alone above the text | minor | composition | `A/out/*-phone.png` | Audit at 390: top size 56 in all three | measured | none |
| 17 | C: the CV raises four figures to one large size beside the name; principle 2 names this very case. It is still the fastest CV to scan. Fix: raise the first result only, or let the owner accept it | minor | composition | `C/out/cv.png` | Four texts at 50.9 px, the name at 85.2 (audit) | measured | none |
| 18 | C: the rows of the list show no control until one is chosen, while the settings beside them do. The chosen result sits far away at the lower right and stands out by bold, against principle 4. Fix: a ring on each row, the result in the chosen row | minor | execution | `C/out/product-light.png` | Row inputs have `opacity: 0`, and `.chosen b` is weight 600 (`C/product.html`) | seen | none |
| 19 | B: the choice is the quietest row. Its ring sits mid-row and "Chosen" stands at the far right, while hover and focus take the full width. Fix: the result opens in the chosen row | minor | composition | `B/out/product-light.png`, row Boot | Ring at x 809, name at x 80, word at x 1183 | seen | none |
| 20 | C: a violet full stop after a name is close to the Deloitte wordmark, most of all in "Andrea Zorzi". From memory, not looked up. Check it before any sign-off | minor | concept | `C/out/cv.png`, `brand.png` | Compare with that mark | inferred | A landscape check that clears it |
| 21 | C: the line of Brand is set across the lines of the field, just above the first crest. It stays readable, but it is the only small text on the artwork in the three Brand openings. Fix: lower the artwork by three lines | minor | execution | `C/out/brand.png`, x 882 to 1163 | About Lc 91 on the brightest line under it, 97 on the dark | measured | none |
| 22 | C: the stylescape marks the chosen run with a check, Product with the node | minor | execution | `C/out/stylescape.png`, row Boot | Seen in both | seen | none |
| 23 | B: the reduced sheet loses its hairline at "Where monados is slower", so B is shown weaker than it is. Show B at 1:1 when the owner chooses | minor | execution | `compare/blind/evidence-full.png` | The line is there in `B/out/evidence-full-light.png`, y 887 | seen | none |

**Ranking: C, B, A.**

1. **C.** It is the only route whose idea is seen without its explanation and that also makes one thing rise. The figure and the six lines of proof share their top and their base (y 326 to 480, and 326 to 478). Its jump in Brand, 7.7, is the nearest to the owner's reference. It has the most defects, but each has a fix inside its own rule. Findings 1, 6, 7 and 10 come before any sign-off.
2. **B.** It has the most specific idea and the most literal answer to "the proof is as easy to read as the claim". It is second because, as shown, it gives up "one thing rises", and its one device breaks on a phone and on the cover.
3. **A.** It is the most correct and the least particular. It passes the audits I ran, but its idea needs its rationale, and by the rubric an interchangeable idea is not made up for by good craft.

This order follows the idea and the image. If the owner wants the letter of the brief with the least repair, A comes first.

- Recognised with the name covered: B. A hairline that ends in a violet node at what matters is the signed colour route itself (ADR 0007). C comes second, by the figure tied to its text. A would not be recognised without the artwork.
- Different by construction: yes on a computer, where the proof sits under (A), across (B) or beside (C). Less so on a phone, where A and C both become large Barlow over a column.
- Asked for, no less and no more: each route delivers all six applications. C adds words in Product. B turns two headings into claims and swaps the table columns, with no fact lost.
- Reading size: no text under its minimum in the audits I ran, in any route.

- Character, to keep through the fixes:
  - A: both systems at the same size in one sentence, and the loss given the same form as the win.
  - B: the step from the claim's last word, along the line, to the proof on the same baseline.
  - C: claim and proof as one block with a shared top and base, and the full stop between them.
- Runner-up, the strongest case for each route not first:
  - **B**: any brand can set a big number; few can show which of their sentences are backed. The line does that, and an empty right side is honest information. It uses five sizes in all and needs no script. It is the only route that puts a result beside "Controlled Performance" in the first view, and it shows the initials whole. With version 12 it would meet both halves of the brief, and could then pass C. Render that version before the choice.
  - **A**: it is the only route that gives the comparison its full weight, which is the most honest thing in the three sets. "83 ms with monados, 35 ms with the NixOS default" at display size is a brand behaviour. It has the best Product screen, because the chosen run opens in place with its result. Its riser is the easiest to read at 390 on the cover, it has the simplest rule to build, and it had no failure in any audit I ran.
- Right as it is:
  - All: colour and faces are in their roles. Literata appears only in the opening and the judgement, JetBrains Mono only in code and identifiers.
  - All: each CV PDF is one A4 page, tagged. Not printed, so not seen on paper.
  - All: the figures in the pages match the shared content; I found no number changed.
  - A: 0 problems at 1440, 390 and 320 in Evidence and Product, and on the CV, slide and cover.
  - B: its one audit failure, the title at line height 1.17 on a phone, is allowed by the brief, since no letters touch.
  - B: the line is the structure colour, not violet (#7883B2 and #9AA3C5, read from the pixels).
  - C: the audit's "clipped" table head is hidden on purpose, and each cell repeats its label. Not a defect.
  - C: "7.34 s" stays visible at 200% at 320 and 390 px. One full-height capture dropped it; separate captures show it.

### Verdicts

Fourteen are important, nine minor. Each route was corrected by the one who explored it; the critic did not see the corrected versions.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important | `C-evidence-light.png`, `C-slide-1280.png`: "7.34 s" and "15 s" at one size, each with its own lines; the loss "83 ms" and "35 ms" the same. | held: `.ai-docs/reports/briefs/2026-12-23-type-language.md`, "one result with the comparison that gives it meaning". |
| 2 | Accepted, important | `B-evidence-light.png`: the result 52 px, its claim 26; `data-one` wraps only the result. | held: `.ai-docs/reports/briefs/2026-12-23-type-language.md`, criterion 4. |
| 3 | Accepted, important | Measured again: 66 px open in Brand. The idea is now the pair, in every application, with 21 px between the inks. | held: `.ai-docs/crit.md`, the creative rubric, "Idea". |
| 4 | Accepted, important | `B-evidence-phone.png`: the line starts the row of the proof and ends at its first figure; no tail is left. | work: a device designed at 1440 px and folded after. |
| 5 | Accepted, important | `C-product-light.png`: the two added sentences are gone; names and tasks take a fixed step; in Brand the boot result stands beside its claim. | held: `.claude/skills/direzione-esplora/SKILL.md`, "on the same content". |
| 6 | Accepted, important | The cover keeps its title and reads "7.34 s against 15 s with the NixOS default". | held: `.claude/skills/direzione-esplora/SKILL.md`, "on the same content". |
| 7 | Accepted, important | `C-cv.png`: "Selected work, from November 2026" is back. | held: `.claude/skills/direzione-esplora/SKILL.md`, "on the same content". |
| 8 | Accepted, important | `source/C/unit.js`: three steps, 4, 3 and 2 lines; at most five sizes on a page (`source/C/audit.txt`). | held: `.ai-docs/reports/briefs/2026-12-23-type-language.md`, criterion 7. |
| 9 | Accepted, important, in part a weakness of the route | `C-evidence-phone.png`: each figure stands over its own lines. The equal height is still not seen there, and is in the risks of C. | work: a rule of two columns has no form in one. |
| 10 | Accepted, important | `source/C/audit.txt`: no overflow at 320 px, nor with the text at 200%. | held: `.ai-docs/reports/briefs/2026-12-23-type-language.md`, criterion 8. |
| 11 | Accepted, important | The name in Brand is 112 px on two rows, a jump of 6.2. | held: `.ai-docs/reports/briefs/2026-12-23-type-language.md`, Brand takes "the largest jump". |
| 12 | Accepted, important | The cover's riser carries both figures, 42 px at 390. | held: `.ai-docs/reports/briefs/2026-12-23-type-language.md`, "on the cover as in the report". |
| 13 | Accepted, important | `A-evidence-light.png`: GRUB is at y 711 of 900, and at 619 of 844 on the phone. | held: `.ai-docs/reports/briefs/2026-12-23-type-language.md`, criterion 3. |
| 14 | Accepted, important | `B-product-light.png`: one line in the view; six in the whole of Evidence. | work: a device used where its meaning does not hold. |
| 15 | Accepted, minor | Brand is 140 px, and both initials are whole in the first view. | — |
| 16 | Accepted, minor | `A-evidence-phone.png`, `A-product-phone.png`: 42 in Evidence, 35 in Product, 56 in Brand; the node beside the first line. | — |
| 17 | Accepted, minor | `C-cv.png`: only the first result is raised; the others are at 24 px. | — |
| 18 | Accepted, minor | `C-product-light.png`: a ring on each row, the result in the chosen one. | — |
| 19 | Accepted, minor | `B-product-light.png`: the result opens in the chosen row. | — |
| 20 | Accepted, minor | Checked at its origin: Deloitte writes that its dot was moved "to the end of word". The node never follows a name now. | — |
| 21 | Accepted, minor | The artwork is cropped under the type; no text sits on it. | — |
| 22 | Accepted, minor | The stylescape marks the chosen run with the node. | — |
| 23 | Accepted, minor | The routes were shown to the user at 1:1; the reduced sheets here still thin the hairline of B. | — |

### Rebuttal

None: every finding was accepted.

## Sources

- Typefaces, all under the SIL Open Font License 1.1, their licence files read at the origin on 2026-12-23: Barlow, `jpt/barlow` at commit `dc2940e2e04ef4ec96c07e23e0f02aefbddd343b`; Literata, `googlefonts/literata` at commit `0c2761b727a1b3a7cffd313c37f0f5163dfc7a63`; Inter 4.1, `rsms/inter`; JetBrains Mono 2.304, `JetBrains/JetBrainsMono`. Their files are not here (ADR 0028); `source/kit/fonts.sha256` holds the SHA-256 of each. To render again, place them in `source/kit/fonts/`.
- Images: the two wallpapers of the monogram and of the open field (`704:10`, `707:37`), the owner's art direction, only in Brand, the covers, the stylescapes and the second wide sheet of C. These renders, their sources and a page that compares the routes stay outside the repository, in `~/.local/share/armorer/routes/2026-12-23-type-language/` (the user decided for the routes of the colour).
- References of level and intent, never placed in a render: seven of the eight images of Controlled Performance and Intelligent Exploration (`729:790`), read through the Figma MCP on 2026-12-23; third-party images of unknown licence. `606:59`, the page Typography and the type specimens of the UI Kit were not opened (ADR 0029).
- Icons: the error octagon, the open circle, the ring and the node, drawn for these pages; no icon set.
- Content: the benchmarks of `../monados`, entry of 14 December 2026, commit `dca72a4411ff`; the 87 pairs of the CV are those of each view in `.ai-docs/reports/systems/2026-12-21-colour-foundations.md`.
- Deloitte, "Becoming the Green Dot", `https://www.deloitte.com/global/en/about/governance/network-brand-alliances/becoming-the-green-dot`, read on 2026-12-23.
- `apca-w3` 0.1.9, with the table of ARC Gold, as ADR 0006 pins them; to run the tool again, its npm package goes in `source/kit/apca/package/`.
- Renders and audits: `source/kit/tool.mjs`, Chromium 159 without a window, scale factor 1; the CVs from their PDF by `pdftoppm`, but B's and C's `cv.png`, which show the page on its screen tint. The sheets by `source/compare/make.mjs`. The final pages of the three routes were rendered again before this report: pixel for pixel the same, but for those two CVs, whose words and lines are the same.
- The state the critic judged is in `before-*.png`. Its pages are kept, outside the repository, for C only: those of A and B were corrected in place.

Not verified: any page on paper; use by keyboard, for which the states are drawn; browsers other than Chromium 159; every motion, described and not built; the renders on the displays of the owner; the corrected versions by the critic; lengths between 390 and 1440 px for B and C. The fonts enter the PDFs as Type 3, so their text was not tried with a screen reader. The insight of the brief, how a technical reader reads, is still assumed.
