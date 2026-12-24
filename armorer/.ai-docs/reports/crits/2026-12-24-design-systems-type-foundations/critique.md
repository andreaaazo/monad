<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the type foundations, 2026-12-24: the critics' briefs and replies

A part of `.ai-docs/reports/crits/2026-12-24-design-systems-type-foundations.md`. It holds, word for word, what each critic was given and what it returned; the verdicts are in the report. Each launch said only to read its brief and follow it. The folders of the job named here are gone once it ends: what a verdict needs is kept beside this file.

The decisions of this work had the numbers 0033 to 0042 when this was written. They shipped as 0093 to 0102, in the same order.

## Brief A

You judge a piece of design work: the type foundations of Armorer, the design system of Monad. Find what is wrong. Each finding with evidence anyone can rerun: the render, the place in pixels, what is seen there. No defect found where there is none is a good answer too.

The request, as the user gave it: `/sistema-progetta .ai-docs/reports/briefs/2026-12-23-type-foundations.md`, that is: design the foundations of the type from that signed brief. Does the work do what was asked, no less and no more?

Work in this order.

1. Look, before you read any reason. Read each image with `Read`; for a judgment on pixels, cut a tile of at most 1092 x 1092 px at 1:1 with `magick` into /home/andreaaazo/.claude/jobs/7d294e8a/tmp/crit/tiles-a/ (create it). Write your first look, three lines for the whole: what it says, to whom, what makes it different. Then, page by page, say whether each page looks finished, and what, if anything, it lacks.

Renders of the design, in /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/reports/systems/2026-12-23-type-foundations/ , with their size of use:
- network-light.png, network-dark.png, contributing-light.png, product-light.png, product-dark.png, brand.png: a window of 1440 px, at 1:1. The two network pages and contributing are cut at the bottom.
- phone.png: five phones of 390 px side by side, each at 1:1.
- cv.png: a sheet of A4 at 96 dpi. print.png: printed pages of A4 at 96 dpi, side by side.
- slides.png: four slides of 1920 x 1080, each shown at half size; a slide is seen at about 1280 px wide.
- cover.png, cover-claim.png: 1200 x 630, seen in a feed at about 390 px wide: reduce them to look.
- before-after.png, claim-phone.png, enlarged.png (each window at half size), layouts.png (at half size), small.png, tables.png, tables-wide.png, commands.png, weight.png: comparisons between options, each named on the image. In small.png the first is the one chosen; in tables.png the first and the third; in tables-wide.png, commands.png, claim-phone.png, enlarged.png and layouts.png the first (and the third of claim-phone.png).

Other renders of the same source, made for this crit, in /home/andreaaazo/.claude/jobs/7d294e8a/tmp/crit/renders/ : boot-full.png, contributing-dark.png, contributing-rest.png (the page from 1700 px down), contributing-1440-200.png (text at 200%), network-1200.png and network-1199.png (the two sides of a threshold), network-1440-s2.png (scale factor 2), network-320-spacing.png (320 px with the spacing of the reader), network-390-dark.png, contributing-390-dark.png, product-320.png, product-1200.png.

2. Read the bar, whole: /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/CLAUDE.md, /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/crit.md, /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/craft.md, /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/agency.md, principles 19 to 21 of /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/principles.md, the brief /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/reports/briefs/2026-12-23-type-foundations.md, and the chosen route: /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/decisions/0030-*.md to 0035-*.md and the renders of route C in /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/reports/directions/2026-12-23-type-language/ .
The level references of each medium are named in "Level references" of /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/topics/design.md, and kept in ~/.local/share/armorer/references/ (files named type-*, form-page-*, geist-typography*, carbon-type-sets*, atlassian-typography*, govuk-table*, space-live-cloudscape-table*). Look at those of each medium beside the work.

3. Only now open the reasons of the author: /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/reports/systems/2026-12-23-type-foundations.md , and the decisions 0036, 0037 and 0038. Check on the renders each claim they make of what is seen.

Judge by the creative rubric of crit.md, each criterion at a precise place, by the craft, and against the level references: where the work reaches them, where it stays behind, by a visible element. A choice marked "the user decided" is not a defect: name the better practice if there is one, and mark it so.

Never read: /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/../assets/ ; the Figma file; ~/.cache/armorer-research; ~/.local/share/armorer/research, routes and systems; any code or data of apca-w3 or SAPC-APCA on this machine. No WebFetch, no long test, write nothing in the working tree /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.. : only in /home/andreaaazo/.claude/jobs/7d294e8a/tmp/crit/tiles-a/ .

Reply with: the first look; the pages, one by one; the rubric; the references; then the findings, numbered A1, A2 and on, the gravest first, each with its gravity (blocking, important, minor, preference, by "Gravity and the verdict" of crit.md), its kind (concept, composition, execution), the render and place, the evidence, the fix in a concrete form, what the fix may cost the character, and how the fix will be seen. Last, a line "Count A: N findings: x blocking, y important, z minor, w preference".

## Reply A

I was given brief-a.md, the committed renders, the renders made for this crit, the bar, the signed brief, the route, the level references and, last, the author's report with ADRs 0036 to 0038. I was not given a running build, a screen reader or a printed sheet. The folder also holds `draft.md`, `more.json` and `brief-b.md`: I did not open them. I received no verdict of the author. One limit: my context held the text of `CLAUDE.md` before I finished looking, though no reasons of this work.

Tools: Read, Bash, WebSearch (not used), SubagentHandback.

### First look (written before the bar and the reasons)
1. It says: "here is the number, and here, just as tall, is what it rests on". Everything else speaks at one calm size.
2. It speaks to a technical reader who checks things, on pages that are nearly documents.
3. What makes it different is one axis: a huge figure right-aligned against four plain lines, sharing their top and base. Where there is no figure (cover with title, brand page) the difference mostly goes, and good Barlow on black is left.

### The pages, one by one
- **network, light and dark**: finished. The claim is seen first, then its lines. Lacking: air around the violet dot (A2).
- **contributing, light, dark and the rest**: looks finished. The title is seen first, and I miss nothing large. The left side works as an index. Weak: the code inside numbered steps (A5). Mine is not the empty-context test that criterion 3 asks.
- **boot (boot-full)**: the most complete page. The Literata passages give it a voice that the network page lacks.
- **product, light and dark**: finished in dark. In the committed light render the chosen row has no fill (A4). Dates and hashes are as loud as names; the user accepted that. At 390 px the description, date and hash run together on one line pitch.
- **product-320**: usable, nothing lost. The Boot result becomes four equal lines, and its value no longer stands out.
- **brand**: complete, but plain. The words carry it alone.
- **phone, five views**: finished. Claim and proof read as one block, and the first pair fits in 844 px. The table of words is long but clear.
- **cv**: not finished. It opens with a placeholder (A7).
- **print**: finished and clean. It drops the side-by-side form that the CV keeps on the same paper (A10).
- **slides**: 1, 2 and 4 are finished. Slide 3 lacks its conditions and its date (A3).
- **cover**: looks finished, but says a result with no proof (A1). **cover-claim**: says far more. It is tight, and at 390 px the dot nearly touches "of".
- **200%, 320 px with the reader's spacing, scale factor 2**: nothing cut or overlapping in what I saw.
- **1199 and 1200**: the same narrow layout on both sides (A6).

### Creative rubric
| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong. `network-light.png`, x 270–1115, y 234–335: figure and four lines are one block. A stranger could repeat it. |
| Distinctiveness | Strong on Evidence and slides 1–2. Weak on `cover.png`: a white grotesque headline on black. |
| Specificity | `cover-claim.png` passes the swap test. `cover.png` fails it: change the words and the wordmark and it is anyone's. |
| Fit | Right: precise, calm, not boastful. `cover.png` is the exception. |
| Simplicity | Right. Three rule lines and one dot are the only ornaments, and I would remove nothing from the network page. |
| Coherence | Good across media. The dot is the weak joint: it reads as a bullet of the text, not as the close of the claim. |
| Craft | High on size, line and figure alignment. Lower on the dot, on code in lists and on breaks inside code. |

### Level references
- **A page that proves**: clearer than `type-danluu` on what matters first. Against `type-gwern-design` it is calmer and its proof is easier to read. It reaches the level.
- **A page of prose**: above `form-page-rust`, level with `form-page-tuftecss`. Behind `form-page-butterick` by one visible thing: there the side holds the name and its value, here only the name.
- **A phone**: better than `type-phone-webdev`, which has no sample and a title taller than its proof. It recomposes as `type-phone-butterick` does.
- **A figure or result**: goes past `type-atlassian-metric`, because the conditions are readable. Less dramatic than `type-owner-evidence`, but honest.
- **An interface**: more legible than `space-live-cloudscape-table`. `govuk-table` marks its row headers in bold; here the Barlow row names do that job.
- **A4**: `cv.png` is more readable than `type-arxiv-page`. It is far from the information `type-nature-page` holds.
- **A deck**: slides 1–2 stand beside `type-deck-figma` for proof, with more of it readable. They have no picture of the data.
- **A cover**: `cover.png` is behind `type-cover-vercel-kernel`, which shows its before and after beside the title. `cover-claim.png` closes most of that gap.
- **A type specification**: not comparable. No render shows the eleven roles as a specimen; `geist-typography` and `carbon-type-sets` do.

### Does it do what was asked?
Yes, nearly all. The roles, their steps in each medium, prose, phone, enlarged text, the space of text, the colour matrix and both forms of each wide case are there. The placing of a page is marked as a proposal, so it does not overreach. It falls short of the brief on criterion 4 (A3), and `cover.png` goes against its proposition (A1).

### Findings

| # | Finding | Gravity | Kind | Seen in | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A1 | A result is made large by words, with no proof | important | concept | `cover.png`, x 60–1132, y 75–262 | "monados asks for the disk passphrase in half the time" is the largest thing on the cover, 92 px. There is no value, sample or condition. The report's own table lists "'Half the time' as a claim" under "Not done", and ADR 0034 says only proof makes a text larger. In a feed this image travels alone | seen | a signed rule that lets a `title` state a result with no proof in view |
| A2 | The violet dot reads as a bullet of the proof, not as the close of the claim | important | composition | `network-light.png`, x 597–614, y ~325, before "1000 packets"; also `cv.png`, slides 1–2, `cover-claim.png` | Measured in `before-after.png`: the route had 17 px free on the left and 12 on the right, the foundations have 9 and 6. The dot is nearer to the text than to its figure. On the cover 12 px are free, about 4 px at 390 | measured | a reader shown the page who takes the dot as part of "38 ms" |
| A3 | A claim shown without its conditions | important | execution | `slides.png`, slide 3, x 528–825, y 822–965 | The proofs of 74 ms and 31 ms give the measure and the sample only. The source has "by cable" and "a line with 20 ms of delay". The foot has no date, unlike slides 1 and 2. Criterion 4 asks this of each claim in each render; the report says "met on the two pairs of the network" and did not check the others | seen | the conditions in view elsewhere on that slide |
| A4 | The committed light renders lose the fill of the chosen row and of the secondary buttons | important | execution | `product-light.png`, row Boot, y 343–485; `small.png`; `phone.png`, view 4 | `magick identify`: palette files, 254–255 colours. At (600,460) the chosen row is rgb(244,242,245), the same as the page. In the truecolor `product-1200.png` it is (253,251,254) on (243,241,244). `small.png` is the image on which one size of text was chosen. The README names no palette step | measured | a truecolor `product-light.png` at 1440 with the same flat values |
| A5 | In numbered steps the code stands nearer to the next step than to its own | minor | composition | `contributing-light.png`, x 648–1100, y 1067–1204 | 43 px free from "Branch off main:" to its code, 21 px from the code to step 2. `page.css`: 1.75rem inside an item, 0.5rem between items | measured | none likely |
| A6 | At exactly 1200 px the page is narrow, while the report says wide starts there | minor | execution | `network-1200.png` against `network-1199.png` | Over the left 1000 px the two images differ in 0 pixels. `page.css` has `@container page (max-width: 75rem)`, which includes 75rem. The report says "wide from 75 rem … 1200 px". Half the window stays empty, and names in the table wrap in 576 px | measured | a render at 1200 with the claim beside its proof |
| A7 | The CV opens with a placeholder and carries undated older figures | minor | execution | `cv.png`, x 349–724, y 95–136, and y 610–653, 1020–1062 | "Experience, education and contacts are added by the owner." is the first line beside the name. The text already runs to y 1062 of 1123, so that content does not fit. 273 against 119 Mbit/s and 83 against 35 ms have no date, while the network page says 388/123 and 74/31. The report admits the older figures; the CV does not | seen | the owner's word that this sheet is a type trial only |
| A8 | Code breaks inside a word or an option | minor | execution | `commands.png`, first view, y 246–274: "andreaaazo/mona" / "d.git"; `phone.png`, view 3, y 1049–1077, and `tables-wide.png`, y 590–619: "--force-" / "with-lease" | The first cuts the name of the repository. The second looks like a hyphen added by the page, where ADR 0031 allows none. Wrapping is the user's choice; where it breaks is not covered | seen | a stated break rule that gives these results |
| A9 | Straight quotation marks in prose | minor | execution | `phone.png`, view 3, y ~357; `contributing-rest.png`, "Re-run failed jobs" and "Other changes" | `craft.md`, "Finishing", asks for the quotation marks of the language. At 18 px the straight ones look typed, not set | seen | a decision that the copy is fixed down to the glyph |
| A10 | A printed page gives up the claim beside its proof, though the CV keeps it on the same A4 | preference | composition | `print.png`, pages 1–2, against `cv.png`, y 455–580 | Same medium, same 52 px, two arrangements. Print lets the idea go where there is room for it | seen | longer proofs that do not fit 288 pt in two lines |
| A11 | With the reader's own spacing at 320 px, "123 Mbit/s" breaks and passes its proof | preference: the user decided | execution | the report, goal 7: 126 px over 121. My render stops above it, so not seen | Criterion 7 asks "at most as tall". ADR 0036 records the miss as accepted, and the user signed with it told | inferred | not applicable |

### Fixes
- **A1.** When a page has a result, its cover is `cover-claim.png`. Keep the title cover for pages with none, and add a check: a cover whose title states a comparison must carry a claim. *Cost*: a less loud headline; the character gains. *Seen*: both at 390 px, side by side.
- **A2.** Give the dot room: widen the gap between figure and text from 28 to 40 px, as in the route, and set the dot about 8 px from the figure, leaving about 14 to the text. On the cover widen 48 to 64 px. *Cost*: figure and proof part by 12 px; check that they still read as one block. *Seen*: `before-after.png` made again, plus the cover at 390.
- **A3.** First fix the words: "with monados, by cable on a line with 20 ms of delay, to look up a name after 20 s of silence. Median of 5 silences.", and the same for the default. If they take three lines, use `claim.3` and halve the 112 px between the pairs. Foot: "task bench:network, 23 December 2026". Then check criterion 4 on every claim, not on two pairs. *Cost*: a fuller slide. *Seen*: the slide at 1280 px.
- **A4.** Export the final renders in truecolor, or with a palette that keeps every token colour, and check one pixel per surface. Show the user `small.png` again. *Cost*: none to the character. *Seen*: the chosen row lighter than the page in `product-light.png`.
- **A5.** Inside a step, 0.5rem from the sentence to its code; after a step that holds code, 1.75rem. *Cost*: the list grows slightly. *Seen*: the same crop.
- **A6.** Write the query as `(width < 75rem)`, and test 1199 and 1200 in the audit. *Cost*: none. *Seen*: the two renders differ.
- **A7.** Remove the sentence from the sheet and say the gap in the report. Add the date of the measures, or take those of 23 December. Render a second page once the owner gives the content. *Cost*: some emptiness beside the name. *Seen*: `cv.png`.
- **A8.** Allow breaks after "/" and ":" and before an option; keep `--force-with-lease` and `monad.git` whole, and cut inside a word only when nothing else fits. The copied text must stay the same. *Cost*: a more ragged edge. *Seen*: 390 and 320 px.
- **A9.** Curly quotation marks in prose, straight ones in code only; let the copy check treat the two as equal. *Cost*: none. *Seen*: the same lines.
- **A10.** On a sheet, use the two columns of the CV when the proof fits. *Cost*: narrower proofs, perhaps longer pages. *Seen*: page 1 of `print.png`, both ways.
- **A11.** Better practice: in the narrow view lower the 18.5% width limit until "123 Mbit/s" holds on one line with that spacing. *Cost*: a smaller claim at 320 px. *Seen*: that page at 320 px, audited again.

### Character
The figure and its lines, equal in height on one axis; the losing value as tall as the winning one; one size for all that is read; Literata kept rare. These must survive. A2 should not turn the dot into decoration or move it far from its figure.

### Runner-up
- **Smaller controls and dates** (`small.png`, second): in a list the eye finds the names at once and the buttons take less width. The strongest case is a middle form, 16 px at 500 for hashes and dates only, which ADR 0031 allows. The user decided on one size; I do not count it.
- **Heads over the text** (`layouts.png`, third): one reading edge, and nothing right-aligned to search for. The chosen form is still better, because the side has a use.

### Right as it is (tried to break, could not)
- A claim is never taller than its proof side by side: 38 ms spans y 234–332 against 235–335 with descenders; 388 Mbit/s spans 1211–1282 against 1213–1281. The curves of the digits overshoot by 1–2 px, which is normal drawing.
- 58 px on a phone: `claim-phone.png` shows 98 px breaking and overlapping.
- The claim that grows at 200%: kept small, it is no larger than the title.
- Tables all in view on a phone: in the scrolling form nothing says that more columns exist.
- Digits line up in every column I looked at.
- Dark prose and dark phone, which the report says were not looked at: I looked, and found no fault of their own.
- `weight.png`: by eye none of the three text faces is lighter than Barlow 400, at high or at low contrast.
- The two older sets of figures on the boot page are fair: that page carries its date.

I did not measure any contrast again: I read the author's tables only.

Files: /home/andreaaazo/.claude/jobs/7d294e8a/tmp/crit/tiles-a/ holds my tiles, the reference sheets (`ref1.png` to `ref5.png`, `route.png`) and `m.py`, which gives the distances above when run from the folder of the committed renders with `python3 -I`.

Count A: 11 findings: 0 blocking, 4 important, 5 minor, 2 preference

## Brief B

You judge a piece of design work: the type foundations of Armorer, the design system of Monad. It adds published token names. Find what is wrong. Each finding with evidence anyone can rerun: a command and its output, or a file and its line. No defect found where there is none is a good answer too.

The request, as the user gave it: `/sistema-progetta .ai-docs/reports/briefs/2026-12-23-type-foundations.md`, that is: design the foundations of the type from that signed brief. Does the work do what was asked, no less and no more?

Read first, whole: /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/CLAUDE.md, /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/principles.md, /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/crit.md ("The system rubric", "Gravity and the verdict"), /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/craft.md ("Type", "Contrast", "Renders"), /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.claude/skills/revisiona/checklist.md, the brief /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/reports/briefs/2026-12-23-type-foundations.md, and the decisions in force /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/decisions/0009, 0011, 0023, 0024, 0025 and 0030 to 0035.

The work, all of it: the commit e232683 of /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.. (`git show --stat e232683`): the report /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/reports/systems/2026-12-23-type-foundations.md, its renders and its `source/` in the folder of the same name, the decisions 0036, 0037 and 0038, the register decisions/README.md, topics/design.md, and one line of /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.claude/skills/sistema-progetta/SKILL.md.

A scratch copy where you may run and break things: ~/snap/chromium/common/armorer-type-crit-b/ holds the source with the fonts, and its README.md says how to run each step: the pages, the audits, the tokens, the copy check. Use the ports 9395 to 9398, and a seeded fault of your own for each check you trust. The official schemas are in /home/andreaaazo/.claude/jobs/7d294e8a/tmp/sys/schemas/ , a scratch copy of the Go module with the colour tokens and the contrast code in /home/andreaaazo/.claude/jobs/7d294e8a/tmp/sys/lc/armorer/ (its commands run with GOFLAGS=-mod=mod GOWORK=off GOEXPERIMENT=jsonv2), and the text of the DTCG format 2025.10 in /home/andreaaazo/.claude/jobs/7d294e8a/tmp/sys/dtcg/ . The default branch is origin/main in the same repository: `git show origin/main:<path>`.

Judge by the system rubric, each row PASS, FAIL, NOT SEEN with what would show it, or NOT APPLICABLE, with its proof: fidelity (is every size of the pages a role, and do report, decisions, roles.json, tokens and renders say the same values?), completeness (each role in each context, theme and medium that "What is supported" of topics/design.md names), generativity (can a page be made with no new rule? try one: write a small page of your own with the roles), accessibility (each requirement of principle 21 and of ADR 0031 with its proof, at the lowest level), behaviour (320 px, 200%, the spacing of the reader, the longest content), words. Then: the names as a one-way door, the grammar, what the format allows, the plan of increments and its tests, and whether each number and each claim of the report can be made again from what is kept.

A choice marked "the user decided" is not a defect: name the better practice if there is one, and mark it so.

Never read: /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/../assets/ ; the Figma file; ~/.cache/armorer-research; ~/.local/share/armorer/research, routes and systems; the code, the tests or the data of apca-w3 or SAPC-APCA, copies on this machine included. No WebFetch, no long test (nothing over two minutes), and write nothing in the working tree /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.. .

Reply with: the rubric; then the findings, numbered B1, B2 and on, the gravest first, each with its gravity (blocking, important, minor, preference, by "Gravity and the verdict" of crit.md), its kind (concept, composition, execution), the file or render and the place, the evidence, the fix in a concrete form, and how the fix will be seen. Last, a line "Count B: N findings: x blocking, y important, z minor, w preference".

## Reply B

- Given: the brief `brief-b.md`, commit e232683, the bar and the ADRs it names, a scratch copy. The report itself says "signed" and "met"; I ignored both as verdicts. Not given: the route's renders, the Figma file, the drafting history, the author's reasoning.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback. I wrote nothing in the working tree (`git status --short` is empty).

Paths used below:
- `R` = `/home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape/armorer/.ai-docs/reports/systems/2026-12-23-type-foundations.md`
- `S` = `/home/andreaaazo/snap/chromium/common/armorer-type-crit-b`. My trials stay there: `src/pages/gen.html`; `jobs/{gen,fb,fix,fix2,x1,ink}.json`; `trials/{ext.py,w2.py,ink.js,short.js}`.
- To rerun a job list: `cd S; node src/shoot.mjs jobs/<name>.json shots/<name> 9395; python3 src/audit.py shots/<name>`

**Does it do what was asked?** Yes in scope: roles, sizes, tokens, decisions and plan, and nothing outside the brief that is not marked as a proposal. It falls short on brief criteria 4, 6 and 7, which are reported as better met than they are.

### The system rubric

| Criterion | Judgment | Proof |
| --- | --- | --- |
| Fidelity | **FAIL** | Sizes agree: `tokens.py` regenerates the token files with no difference, `check.py` gives 195 values and 0 faults, and the audits give 0 sizes outside a role. The ink on slides and covers is not the one the rule and the matrix use (B5). The resolved tokens lose their extensions (B2). |
| Completeness | **FAIL** | 13 of 13 roles have a value in each medium. Scale factor 2, which is supported, was never rendered and this is not said (B6). More roles are unseen on canvases than the report lists (B9). |
| Generativity | **FAIL** | I wrote a small page (`gen.html`: title, byline, two claims, a part, a voice) and needed no new role. The rule of the route then broke on it at 1440 px with text at 200% (B1). |
| Accessibility | **FAIL** | Contrast is reproduced byte for byte: 210 rows, 11 misses, 63 pairs. Text at 200% breaks the rule on the claim (B1) and splits a value (B3). NOT SEEN: forced colours and a screen reader; the report says so. |
| Behaviour | **FAIL** | 320 px, 200% and the reader's spacing lose no word on the author's pages. B1 and B3 are failures of behaviour. Keyboard and focus order: NOT APPLICABLE, no component is specified. |
| Words | **FAIL** | The page text matches its source, but the check that should prove it cannot fail on an added sentence or a false figure (B4). |

### Findings

**B1. A claim can be three times as tall as its proof, in a supported condition.**
- Gravity and kind: important, concept. Reproduced.
- Place: `R` "Generation" ("the height of its real proof… So a claim stays under its proof"); `S/src/page.css`, `.claim-2/3/4` and the narrow `--measure: 36rem`; ADR 0036.
- Evidence:
  - The CSS uses the number of lines in the class name (`3lh`), or always `1lh` on a narrow view. It never reads the real proof.
  - My proof, "with monados, to look up a name by cable. Median of 5 silences.", has two lines at 1440 px. At 1440 px with text at 200% it takes one line: claim 81.2 px over proof 26.2 px. At 1024 px: 40.6 over 13.1. The audit says "claim taller than its proof". Render: `S/shots/gen/gen-1440x200.png`.
  - The narrow view has a wider measure (36rem) than the wide one (32rem), so a proof can lose a line when the text grows.
  - A substitute font does the same at the default size: with Liberation Sans in `.proof`, "405 ms" is 96.6 over 69.1 (`jobs/fb.json`, `proofonly`).
  - This breaks "never taller, everywhere" (ADR 0034) and criterion 7. The report names only the miss of 5 px at 320 px.
- Fix:
  1. Under 75rem give the proof `max-width: 28rem`. I tried it: 0 faults on my page and on the network page, both at 200% and at 1024 px.
  2. Strike "real proof", and say what the formula assumes: at least n lines.
  3. State the rule for a proof that takes one line.
  4. Test the substitute font.
- Seen by: `gen.html` or an equal short proof added to `audit-200` and to a 1024 px job, plus a font-substitution job, all at 0 faults.

**B2. Four of the five media lose the digits, the trim and the ligature setting.**
- Gravity and kind: important, execution. Verified on the format, reproduced on the files.
- Place: `S/tokens/medium/*.tokens.json`, `S/tokens/context/{product,brand}.tokens.json`; `S/src/tokens.py` `token(..., first=False)`; `S/src/check.py` `merge`.
- Evidence:
  - DTCG Resolver 2025.10: "In case of any conflict, the last occurrence of a design token produces the final value."
  - Armorer's own reader does the same: `git show origin/main:armorer/internal/dtcg/resolve.go`, `merged[path] = mergedToken{…}`.
  - The overrides carry only `$value`. `python3 trials/ext.py`: on a sheet, a slide and a cover 7 of 7 tokens with extensions lose them; on a narrow window 3; `title` also in wide Product and Brand.
  - `check.py` hides it: it merges `{**into[key], **value}`, which is not the rule of the format, and never looks at extensions.
  - Consequence: tables on paper with no tabular figures, and claims with no trim, in silence. This is what driver 3 of ADR 0037 forbids.
- Fix: write `$description` and `$extensions` in every override; make `check.py` replace the whole token; add to increment 2 a test that each role keeps its extensions in all 15 combinations.
- Seen by: `trials/ext.py` printing 0 everywhere, and the test failing when one extension is removed.

**B3. At 320 px with text at 200% a value breaks in two, and the report says it stays whole.**
- Gravity and kind: important, execution. Reproduced.
- Place: `R` section G and goal 7 ("At 200%: 0 faults on 15 renders").
- Evidence:
  - The author's own `network-320-200` job gives "388 Mbit/s" `rows: 2`, 157 px tall. `audit.py` does not report it. Render: `S/shots/x1/n320-200.png`: "388", a wide gap, "Mbit/s", beside "123 Mbit/s" on one line.
  - By `trials/w2.py`, 21 of the 168 values break there, and 8 at 390 px.
  - 18.5% is taken of the whole page and ignores the side margins, which also double.
  - The gap comes from a line height in `rem` (116 px on a 59 px font), while the token has 1. So the render is not what the token would give.
- Fix: size from the inner width: `(100cqi - 2 * var(--side)) / 4.9` in place of `18.5cqi`. I tried it with `nowrap`: all four values on one line, at 50.6 px. Use the token's line height of 1. Correct goal 7 and section G.
- Seen by: `audit.py` failing on `rows > 1`, then 0 faults at 320 px and 200%. The four values longer than 5 em need their own stated rule.

**B4. The check of the words passes an invented sentence and a false result.**
- Gravity and kind: important, execution. Reproduced.
- Place: `S/src/copycheck.py`, `status or int(tag != "insert")`; `R` goals 4 and 6.
- Evidence:
  - I added to a scratch `out/network.html` "And it is far better than every other system we tried.": exit 0.
  - I then changed the claim "38 ms" to "3 ms": still exit 0.
  - The claims come from `network-claim.json` and are never compared with their source. The check covers 2 pages; the boot, Brand, CV, Product, slide and cover pages have none.
  - The one seed reported ("worst" to "best") tests the only case that works. Added words are the very risk the brief and ADR 0034 are written against.
- Fix: fail on every insertion outside a list of allowed ones; compare each value of a claim with the cell at its line of the source; cover all pages.
- Seen by: three seeds, an added sentence, a changed value and a changed sample, each refused.

**B5. The ink of large text on slides and covers differs between rule, matrix and renders.**
- Gravity and kind: important, execution. Reproduced.
- Place: `R` "Colour" ("Up to 36 px `text.primary`; above it `text.display`"); `topics/design.md:250`; `S/contrast/roles.txt`; `S/src/page.css`.
- Evidence:
  - `jobs/ink.json` reads the computed colours. Slide titles (60 px), headings and `voice` (48 px), and the cover's heading and proof (56 px) are all drawn in `text.primary`. The matrix measured all of them in `text.display`.
  - At 200%, the title at 60 px is primary too.
  - On light, primary is Lc 96.8. The report's own limit for large text is 90, so a slide title drawn as it is breaks it, and "0 over 90" was measured on another ink.
  - The rule does not say whether 36 px is the drawn size or the size seen, though tracking does say so. The table gives 48 px as the smallest use of `text.display`, while `roles.txt` has it at 18.2 px, needing 75.
- Fix: write one rule, by the size seen, with a named ink for each role and medium; make the pages and the matrix read it from `roles.json`; state what happens to a title at 200%.
- Seen by: an audit comparing the computed colour with the ink of the role, and a new `roles.txt`.

**B6. Scale factor 2 is supported, never rendered, and not named as missing.**
- Gravity and kind: important, execution. Verified.
- Place: `R` "Limits"; "What is supported" of `topics/design.md` (1 and 2); principle 19.
- Evidence: `grep -h '"s"' jobs/*.json` gives one line, `0.325`. Every other job runs at 1.
- Fix: render the network page, prose, Product and a phone at `"s": 2`, or write it under "Limits".
- Seen by: those renders, cut at 1:1.

**B7. "Each claim has sample, conditions, limits and method" is reported met on 4 claims only.**
- Gravity and kind: important, execution. Verified.
- Place: `R` goal 4; the brief, criterion 4 ("each claim in each render").
- Evidence: in `cover-claim.png`, "15 s" has no sample, neither claim has a limit, and no method is named. In `slide-limits`, "74 ms" and "31 ms" do not say by cable or simulated line. The goal says "met on the two pairs of the network" and is silent on the other claims.
- Fix: complete those proofs from the source, or ask the user for an exception for covers and record it. Report the goal page by page.
- Seen by: a table of every claim in every render with its six parts.

**B8. The version rule contradicts ADR 0011, in force and decided by the user.**
- Gravity and kind: important, concept. Verified.
- Place: `R` "Governance and doors": "A changed size of a role is a minor version too". ADR 0011: "a changed value with the same meaning is a patch".
- Evidence: neither ADR 0037 nor the questions put to the user name the change.
- The report's rule is the better practice, since a size moves lines. But it is the user's decision to change.
- Fix: ask the user, then write in ADR 0037 that it wins on that line of 0011, or go back to a patch.
- Seen by: the line in the ADR and in the register.

**B9. The list of roles unseen on canvases is incomplete, because the audit cannot tell roles apart.**
- Gravity and kind: minor, execution. Verified.
- Place: `R` goal 10; `S/src/audit.js`, `known`.
- Evidence: roles are recognised by their measures, so `body`, `proof` and `data` are one. `brand-1440` lists `data` and `proof`, which that page does not use. By their classes, the covers use only `title`, `heading`, `claim-2` and `proof`: `name`, `body` and `data` are unseen too, and the report names only four others. On slides `data` and `strong` are unseen, and not named.
- Fix: read the role from the class, and correct the list.
- Seen by: the `roles` output of `brand-1440` without `data`.

**B10. Some numbers cannot be made again from what is kept.**
- Gravity and kind: minor, execution. Verified.
- Place: `R` "Font Weight Test" table; "359 px instead of 326"; the seeds "18 values refused" and "worst" to "best".
- Evidence: no script in `src/` or `trials/` measures stem or ink (`trials/weight.html` only draws the faces), and these two seeds are in no file.
- Fix: keep the script and the seeds, with a line each in `source/README.md`.
- Seen by: running them.

**B11. The prototype resolver drops a decision that ADR 0025 asks it to hold.**
- Gravity and kind: minor, execution. Verified.
- Place: `S/tokens/armorer.resolver.json`, modifier `theme`.
- Evidence: `git show origin/main:armorer/tokens/armorer.resolver.json` describes the order "the choice of the reader, then the preference of the system, then light, a technical fallback only". The new file has no description there, and shortens that of `context`. Increment 2 takes the file from here.
- Fix: carry both descriptions over from the default branch.
- Seen by: a diff that only adds.

**B12. At exactly 75rem the window is narrow, while the text says wide.**
- Gravity and kind: minor, execution. Reproduced.
- Place: `R` "A window is wide from 75 rem… 1200 px"; ADR 0036 ("under 75 rem"); `@container page (max-width: 75rem)`.
- Evidence: `jobs/x1.json`: at 1200 px the claim is 58 px, at 1201 px it is 138.
- Fix: `(width < 75rem)`.
- Seen by: the job at 1200 px giving 138.

**B13. The ADR numbers collide with the default branch.**
- Gravity and kind: minor, execution. Verified.
- Evidence: `git show origin/main:armorer/.ai-docs/decisions/README.md | tail -4`: there 0033 is the fonts and 0034 the contrast formula. Here 0033 and 0034 are the styles and the claim, and the new ADRs and the report cite them by number.
- Fix: renumber at delivery, with every citation.
- Seen by: no number used twice after the merge.

**B14. `medium` names two things.**
- Gravity and kind: preference, concept.
- `primitive.weight.medium` and the modifier `medium` share a word. From 1.0.0 both are doors.
- The user decided the modifier. The better practice is one word for one meaning, for example `format`.

### The names, the format and the plan

- **Names as a one-way door:** `type.<role>` and `claim.<lines>` hold with ADR 0009 and 0034, and the alias plan is right for 0.x. On a narrow window, a sheet and a cover, `claim.2`, `.3` and `.4` share one value, so the description "as tall as it" is false there.
- **Format:** the files take the official schemas, and both kept seeds are refused.
- **Plan:** the order is sound and each step can be reverted alone. No listed test would catch B2, B3 or B5. The browser test would catch B1 only if it gains a proof of two short lines.

### Runner-up

The strongest case for the option not chosen is one quieter role for Product at 16 px and weight 500. ADR 0031 already allows it for controls. The report admits that in a list dates and codes are as loud as names, and that buttons grow. The user decided to leave it out; the first real screen will test it.

### Right as it is

- Claim sizes: 58, 98 and 138 are the formula cut down, and 0.1 to 0.5 px under their proof beside it on the author's pages.
- Contrast: `roles.txt` and `pairs.txt` came out identical when I ran them again.
- The counts of 168, 89, 95 and 4 values, and the line lengths 34, 56 and 67 at 1440 px.
- The six kept audit seeds are all refused, and the clean page passes.
- First view on a phone: at 390 × 844 the first pair ends at 658 px; at 320 × 640 the first claim and its proof end at 447.
- No primitive for sizes, and `medium` after `context`: both hold by the resolver's order.

Verdict by the bar: ready with fixes. No blocking finding stands. B7 and B8 need an answer from the user if the fix is not the plain one.

Count B: 14 findings: 0 blocking, 8 important, 5 minor, 1 preference

## Brief C

You are shown one page and nothing else about it. Read no other file, and open nothing outside the folder below; if the text of a CLAUDE.md is in your context, set it aside.

Folder: /home/andreaaazo/.claude/jobs/7d294e8a/tmp/crit/quiet/

1. Open `page.png` first, with Read. It is the top of a web page at 1440 px, seen at its size of use. Before you open anything else, write down, in this order:
   - the first thing you see, the second, the third;
   - what kind of page it is, and for whom;
   - whether it looks finished, or like a page where something is missing, and what.
2. Then open `other-1.png`, `other-2.png` and `other-3.png`: three pages of prose by other people. Put `page.png` beside each. Write, for each, what one has that the other lacks, by a visible element and its place.
3. Then say again whether `page.png` looks finished beside them. If something is missing, name it, say how large it is, and where it would stand.

Do not guess what answer is hoped for: none is. Do not judge the words of the page. Change nothing. End with one line: "First seen: <what>. Large things missing: <none, or which>."

## Reply C

**Given:** `brief-c.md`, `page.png` (1440 x 1900) and three other pages (each 1440 x 900), all in `/home/andreaaazo/.claude/jobs/7d294e8a/tmp/crit/quiet/`. Theme, density and scale factor were not stated.
**Not given:** a rationale, a signed brief or a bar. As told, I read none of the files my role normally requires, so this is a judgement by eye, not against your rubrics.
**What I already knew:** no `CLAUDE.md` text was in my context. The automatic git status was: it shows a branch and commit titles about "type foundations". I set it aside, but I was not fully blind.
**Tools:** Read, Bash, WebSearch (not used), SubagentHandback. The side-by-side composition was made in a scratch folder under `/tmp`; nothing in the repo changed.

### 1. First look, written before opening the other pages

- **First seen:** the title "Contributing", at the top of the text column.
- **Second:** the section names hanging left of the text ("Setup", "Making a Change", "Names") and the straight vertical edge they make.
- **Third:** the blocks of monospaced commands. They are the widest and most textured thing on the page, and run past the prose on the right.
- **Kind and audience:** a contributor guide to a code repository, for developers about to clone it and open a pull request. It sits inside a personal site (Work, Notes, CV).
- **Finished or not:** finished, and deliberately sparse. The alignment is too consistent for a missing stylesheet. Three things gave me pause:
  - The left third is empty, and at first glance could pass for the place of a side navigation.
  - The commands have no surface and no copy control.
  - The title is small for the page.

### 2. Beside each of the others

Sizes are measured in the render, in px. "Ink" is the share of dark or coloured pixels in the first 900 px. It is a rough count, and tinted panels do not register in it.

**`other-1.png` (The Rust Programming Language)**
- It has, and `page.png` lacks:
  - a full chapter list in a 300 px left sidebar, with the current place in blue;
  - a toolbar at the top with menu, theme, search, print and GitHub icons;
  - large previous and next arrows at both sides of the text;
  - a tinted panel behind "The Stack and the Heap";
  - a bold title, and a second colour.
- `page.png` has, and it lacks:
  - section names out in the margin, so the page can be scanned down one edge;
  - a one-line summary under the title;
  - links to the page's sections inside the text column (Rust keeps its own in the sidebar);
  - air: about 2.4% ink against 7.6%.
- **Beside it:** `page.png` reads as a single document, and Rust as one page of a book. The sidebar's absence is a difference of kind, not a hole: the seven section links under the title do that job here.

**`other-2.png` (Tufte CSS)**
- It has, and `page.png` lacks:
  - a title that clearly commands the page: capitals about 33 px against 13 px in the text, or 2.5 times. "Contributing" is about 22 against 13, or 1.7 times;
  - an italic author line under the title, a second voice in the type;
  - an unbroken body of prose with a steady texture from the first paragraph.
- `page.png` has, and it lacks:
  - a site name and navigation at the top;
  - section links;
  - margin headings;
  - commands in their own typeface.
- **Beside it:** this one is even barer (no header, no navigation, and the right 570 px empty), yet looks finished. So emptiness and a lack of colour do not by themselves make `page.png` look unfinished. Its opening is the weaker of the two.

**`other-3.png` (the "line spacing" page)**
- This is the closest relative: a right-aligned heading in the left margin, with text to its right.
- It has, and `page.png` lacks:
  - a 3 px black rule, 180 px wide, above the margin heading;
  - a bold heading, with an italic summary under it;
  - a grey side note further down the same margin, so the margin is used more than once;
  - a second tone of text.
- `page.png` has, and it lacks:
  - a site header;
  - a page title above the sections, and section links;
  - a tighter tie between heading and text: a 28 px gap against about 48.
- **Beside it:** the same construction is quieter in `page.png`. Its margin holds one or two words per section and then nothing for up to about 640 px. The strip from x = 64 to about x = 417 stays empty from under "Monad" to the table rule at y = 1860.

### 3. Does it look finished beside them?

**Yes. No large thing is missing.** I tried to call the empty left strip a missing sidebar, and it does not hold:
- The headings hang against the text on purpose.
- The table's rule starts at the same x = 64 as "Monad", so the full width is visibly in use.
- The navigation starts on the text column at x = 620.

Someone used to documentation sites may still look there for a sidebar for a moment. That is inferred, not tested.

What falls short is small, most serious first:

| # | What | Gravity | Where and how large | Concrete fix | Sure |
| --- | --- | --- | --- | --- | --- |
| 1 | In the numbered list, the commands sit closer to the next step than to their own. The eye can attach `git switch --create ...` to step 2. | important | "Making a Change", y = 1075 to 1195. Baselines are 56 px apart from step 1 to its command, but 36 px from the last command to step 2. | At least 56 px after a command block, or 36 px or less before it. | measured |
| 2 | The long comment after `task verify` wraps to a line that starts almost at the left edge ("and the VMs: it must pass first"), so it looks like another command. | important | "Setup", y = 624, indented about 22 px, while the comments start at x = 815. | Align the second line under the comment with its own `#`, or move the note into the prose below. | seen |
| 3 | Commands are set apart only by typeface and a blank line. Rust's page has a panel to separate a different kind of content; here nothing marks where a command block starts or ends, and no copy control shows. | minor | Four blocks from x = 620, the widest about 745 px and the prose about 510. A mark would stand at the block's left edge, a copy control at its top right. | A thin rule or faint surface on the block, and a visible copy control. | seen; a control on hover cannot be ruled out from a still |
| 4 | The opening is mild. The title's capitals are only about 4 px taller than those of "Setup" and "Monad" (22 against 18), in what looks like the same weight. | minor | x = 620, y = 150 to 172. | Capitals of about 28 to 32 px, everything else unchanged. | measured; the effect is judgement |

- **Must survive any fix:** the hanging section names, and the single edge at x = 620 shared by navigation, title, text and commands. That edge is the page's character.
- **Runner-up (the case for "unfinished"):** no second tone, no surface, an empty strip about 350 px wide, and the lowest ink of the four. Someone could take it for a page before its styling. The strongest answer is `other-2.png`, which has fewer elements and still looks complete.
- **Right as it is:** the underlined links are easy to tell from the text. The text is dark on a very light ground (21,22,28 on 243,241,244) and easy to read. The line length is comfortable.

First seen: the title "Contributing". Large things missing: none.
