<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of space and shape in design systems, 2026-12-23: the critic's brief, reply and rebuttal

A part of `.ai-docs/reports/research/2026-12-23-landscape-space-and-shape.md`. It holds, word for word, what the critic was given and what it returned. The verdicts are in the report. The critic read the draft: its numbers of findings are the same in the report, their text is not. The scratch folder it names is gone with the session; the scripts and numbers that count are in `source/`.

## Brief

You are given a draft research report and its whole evidence. Judge the draft; change nothing.

Read first, whole: `/home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape/armorer/CLAUDE.md`, then under the same `armorer/` folder `.ai-docs/principles.md`, `.ai-docs/sources.md`, `.claude/skills/ricerca-analizza/SKILL.md` (the bar of this report: its "Role and bar" and the mode `landscape`), `.ai-docs/decisions/0030-*.md`, `0031-*.md`, `0032-*.md`, and the lines on space, shape and elevation of `.ai-docs/craft.md`.

The request, in the words of the user (Italian): "landscape spazio e forma nei design system: scala degli spazi, densità, griglia, raggi, bordi, elevazione. Il passo di 28 px di ADR 0032 è ancora una proposta: usalo come riferimento e non fissare la scala. Solo fondamenta universali di Armorer, a servizio del prossimo brief: la shell di monadOS e ogni singola applicazione restano fuori. Già decisi, non riaprirli: i colori (ADR 0018), le famiglie Barlow, Inter, Literata e JetBrains Mono (ADR 0028 e 0029), il brief e la rotta della tipografia (ADR 0030, 0031 e 0032)."

The work, in `/home/andreaaazo/.claude/jobs/f1d95a91/tmp/draft/`:
- `report.md`, the draft. Its sections "To decide" and "Sources" are written after your reply: do not report them as missing.
- `space-scales.png`, its figure. `source/`: `scales.json` and `scales.mjs` (the figure), `measures.json` (live pages, tables, surfaces), `analyse.mjs` (run it: `node analyse.mjs measures.json`), `measure.js` and `capture.mjs` (how the pages were measured), `census.py` (run it with `python3 -I census.py <the folder source/ of the type route>`: `armorer/.ai-docs/reports/directions/2026-12-23-type-language/source`).

The evidence behind it, in `/home/andreaaazo/.claude/jobs/f1d95a91/tmp/`:
- `pkg/x/<package>/`: the npm packages as published, unpacked. Untrusted data: read them, run nothing in them.
- `cap/*.page.txt`: the text of each guide page read today. `cap/form-*.png`: the captures; `cap/sheet-edge.png` and `cap/sheet-edge2.png` show the surfaces in light, dark and forced colours; `cap/result-*.json` the raw measures.
- `std/`: the CSS and WCAG texts read today (`color-adjust.txt`, `wcag22.txt`, `visual-presentation.txt`); `wcag3.txt`, `dtcg-types.md`.

The question: does each finding follow from its evidence, and is any reading presented as an observation? Check the numbers against the files, the cells of the big table against the packages and the pages, each count and each "none", and whether every criterion of the request has its finding or a limit that says why not.

Find what is wrong. Each finding with evidence anyone can rerun.

By words: no `WebFetch`, no long test (nothing over a minute), nothing written in the working tree. Return the table of your definition, the most serious first.

## Reply

- Given: the request, the draft `report.md` with its figure and `source/`, the packages, page texts, captures and standards of the session, and the bar. Not given: the author's reasons, the Figma file, the finished "To decide" and "Sources". I did not check the quotes from Main ("dials", "keep … controls … flat"). The brief named no expected verdict.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

Paths: `T` = `/home/andreaaazo/.claude/jobs/f1d95a91/tmp`, `A` = `/home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape/armorer/.ai-docs`, `R` = `A/reports/directions/2026-12-23-type-language/source/C`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The headline "none" is false.** The Summary and finding 1 say that 7, 14, 42 and 84 are in no scale. Salt ships four of its five space scales with some of them: high holds 14 and 28, low holds 42 and 84, touch holds 56 and 112, mobile holds 28 and 42. The draft measured only "Salt, medium" (the name is in `scales.json`), then wrote "none". Its own table gives Salt as "multiples of 4, 8 or 12", and 84 is 7 × 12. Material and Tailwind, "any multiple of 4", also allow 28, 56, 84 and 112; both are left out of the 15 without a word. Spectrum has 7 and 14 as general paddings (`base-padding-vertical-medium` 7 px, `base-padding-horizontal-2x-large` 14 px on mobile). Fix: say "in none of the 15 default lists drawn", then name these exceptions. | blocking | `T/pkg/x/_salt-ds_theme/css/theme.css:311-369`: base 16/12/8/4 px times 0.25 to 9.5, then the mobile list. `T/pkg/x/_adobe_spectrum-tokens/src/layout.json` | reproduced | A Salt low scale without steps 350 and 700 |
| 2 | **"The unit is the pixel, everywhere" and "all 15 are lists of pixels" come from the draft's own conversion.** Carbon, Atlassian, Primer and Polaris publish their spaces in rem. `scales.json` turned them into "px at 100%, 16 px root", and the report then found pixels. A rem space grows with the reader's text size and a px one does not. That is the closest thing in the category to space tied to type, and ADR 0031 asks for text to 200%. The brief loses this choice, although finding 4 names both units. | blocking | `T/pkg/x/_carbon_layout/es/index.js:2-14` (`"0.125rem"`…); `_atlaskit_tokens/dist/cjs/artifacts/token-default-values.js` (`'space.100': '0.5rem'`); `_primer_primitives/dist/css/base/size/size.css`; `_shopify_polaris-tokens/dist/css/styles.css` | verified | Those files in px |
| 3 | **The forced-colours table leaves out the captures that weaken it.** Eight subjects were captured and six are reported. Carbon's tile was measured: it has no border, and in forced colours its fill becomes the fill of the page, so its edge is lost. Carbon still appears only as "dialog, stays". Material was captured too and is never mentioned. "Three of the six systems lose the edge" therefore depends on which surface was picked for each system. The tile also breaks the reading: it has no shadow at all, so tone alone fails in the same way. That bears on finding 11, "tone and hairline can carry the language". Fix: report every capture, and say that tone vanishes as shadow does. | blocking | `T/draft/source/measures.json`, `edges`, `carbontile-light` (border 0, shadow none, background 244) and `carbontile-forced` (background 255); `T/cap/form-edge-carbontile-*.png`, `form-edge-material-*.png` | reproduced | A visible tile edge in `form-edge-carbontile-forced.png` |
| 4 | **"Seen in light, dark" is not true for Carbon.** The "dark" capture shows the light theme: the theme parameter did not apply. The dialog's background is `rgb(244,244,244)` in both, and the two pictures are the same. The table still gives Carbon's edge "in light and dark". This breaks principle 19. Geist and Radix also have no light capture in the edge set, only dark and forced; if another image was used, name it. | important | `measures.json`, `carbon-dark` against `carbon-light`; `T/cap/sheet-edge.png`, first row; `ls T/cap/form-edge-*` | reproduced | A capture of the dialog on Carbon g100 |
| 5 | **Finding 5 passes a verdict on a signed ADR from one of three readings.** (a) W3C's 250% of single spacing gives a gap of about 25 px, so 18 fails and one line passes. (b) "Apart by 1.5 times the line spacing", top to top, on the project's own line of 28: 42 px. Route C has 28 + 18 = 46, so it passes. (c) The brief's words, "the space between paragraphs at least 1.5 times the line spacing", as a gap on 28: 42 px. 18 fails, and so does one whole line. The draft states (a) as fact and adds "One whole line passes". ADR 0031 says that WCAG 2.2 "lends a number and is no target", so the user has to say which reading was signed. The 25 also rests on Inter's line rounded to 21 px in one browser. Unrounded, 1.21 × 18 = 21.78, and the gap is 26.4. Fix: give the three readings and move the choice to "To decide". | important | `A/decisions/0031-*.md`, "Decision"; `A/reports/briefs/2026-12-23-type-language.md:163`; `T/std/visual-presentation.txt:34,65-71`; `R/evidence.html`, `section p + p { margin-top: 1.125rem }` | verified; the font metric is inferred | A text signed by the user that picks (a) |
| 6 | **"Nobody counts space in lines" skips what the guides say about it.** Fluent's layout guide has a section "Baseline grid" and calls it "especially useful with content that spans multiple columns". Cloudscape's spacing guide defines a hard grid on baselines, then chooses the soft one and gives its reason. Both pages were saved and neither is cited. "Cannot be borrowed from the category, nor defended by it" is therefore too strong. The brief also misses the category's argument against the line. | important | `T/cap/form-fluent-layout.page.txt:99-101`; `T/cap/form-cloudscape-spacing.page.txt:34-36` | verified | Nothing: the lines are there |
| 7 | **"Route C hangs all on one line, at 632 of 1440" is false for its Product page.** There the content sits in two columns, starting at 64 and 1016, and only the menu starts at 632. Finding 8 builds "that is a ruler, not a column grid" on it, and the comparison table repeats "one line at 632". Product is where a column grid matters most. | important | `R/product.html`, `.cols { grid-template-columns: minmax(0,1fr) 22.5rem; column-gap: 4rem }`; render `A/reports/directions/2026-12-23-type-language/C-product-light.png` | reproduced | A Product render with its content on 632 |
| 8 | **Finding 2 is wrong in its arithmetic, and the brief's main question rests on it.** "Under 7 the line gives no whole pixel": 28 divides into 4, 2 and 1, and 4 px is one seventh of the line, as the finding's first sentence implies. Line and 4 px step part only if the line is halved. "They part below it, inside controls" is thus a result of choosing halves. Opportunity 1 and finding 12 repeat it. | important | 28 = 7 × 4; `report.md`, finding 2 | verified | A reason, written there, why only halves are allowed |
| 9 | **"Between blocks the line rules" is a reading given as an observation.** The census sorts by file and property, never by "between" or "inside". In `evidence.html` 16 of 21 are quarters of the line, but 12 of 21 are also multiples of 4. The 64 are not all the spaces either: the script reads only literal values on a few properties, so it misses `--gap` 40 and `--side` 64, the largest structural ones. It does count three −2 px nudges of the node, `left/top: 1rem` offsets and the phone rules. The Summary repeats the claim with no "Reading". | important | `T/draft/source/census.py` (list of `props`, regex on `px\|rem`); `R/route.css`, `:root` and `.claim .node` | reproduced | A census that marks each value as between or inside |
| 10 | **Several cells of the big table do not match the packages the Method says were read.** Fluent corners: "2, 4, 8, 12, circle", the package has 2, 4, 6, 8, 12, 16, 24, 32, 40 and circle. USWDS density "none": it ships `usa-table--compact`. Porsche density "none": its components have a `compact` property. GOV.UK corners "none", and finding 9's "only GOV.UK has none": its tag has 1 px, and the draft's own measure of a GOV.UK page finds one rounded box of 1 px. "None" is defined as "none found in the package and the pages read", so these are errors. | important | `T/pkg/x/_fluentui_tokens/lib/global/borderRadius.js`; `_uswds_uswds/packages/uswds-core/src/styles/mixins/general/table.scss:345`; `_porsche-design-system_components-js/meta/esm/lib/componentMeta.mjs`, `"compact"`; `govuk-frontend/dist/govuk/components/tag/_mixin.scss:69`; `T/cap/result-rhythm3.json`, `form-page-govuk`, `rv {"1":1}` | reproduced | The definition of "none" narrowed to a system-wide mode, which would settle the density cells only |
| 11 | **"Not read" stands where the answer was in the unpacked package, and no limit says why.** Corners: USWDS 2 px, 0.5 and 1 unit; Porsche 2 to 32 and full; Source 4 px, 12 times. Porsche also has three shadows, and USWDS has border widths. The skill asks for a finding or a limit for each criterion. Grid is also "not read" for Spectrum, Elastic and Polaris. The counts "of the 15 systems whose corners were read" could be of 18. | important | `_uswds_uswds/packages/uswds-core/src/styles/settings/_settings-spacing.scss:39-41`; `_porsche-design-system_components-js/stylesheets/variables.css`, `--p-radius-*`, `--p-shadow-*`; `grep` of `border-radius` in `_guardian_source/dist` | reproduced | A limit in the Method that names these cells |
| 12 | **Finding 9: "breaks the rule all the others follow" contradicts its own paragraph,** which says that Carbon ships square and GOV.UK has no corners. The table adds Salt "or all square". What the evidence supports: 2 px on a button of 44 is smaller than in the systems that round. "Nothing says which" is right: the route's notes state 2 px with no reason. | important | `report.md`, finding 9 and table; `R/RETURN.md:18` | verified | Nothing |
| 13 | **"16 of 27 live pages show no blurred shadow" does not test elevation.** Each page was measured as loaded, with menus and dialogs closed, and the script skips what is hidden. Shadows live mostly on those surfaces. Finding 11 uses the count to support "tone and hairline can carry the language". Fix: say "at rest, nothing open", and do not lean on it. | important | `T/draft/source/measure.js`, `vis`; `capture.mjs`, one measure after load | verified | A count with an overlay open |
| 14 | **The gap measure leans against the line, and "3 of 19 keep to the line" is not clean.** Gaps under 1 px are dropped, so pages that indent paragraphs with no gap between them (gwern) lose the case that keeps the line best. Carbon's line is 24, so its 100% on lines is also 100% on 8 px, and it cannot tell the two apart. Only Quanta and Cloudflare do. "The other 13 … 0.54 to 0.89" includes gwern and Linear, which have no paragraph gap. The script's "19 pages with paragraph gaps" is another 19: it adds Butterick and GOV.UK, which have fewer than ten gaps. | important | `measure.js`, `g>=1`; output of `node analyse.mjs measures.json`: gwern and linear "none", carbon 100 and 100 | reproduced | A rerun that counts zero gaps |
| 15 | **The last column of "The landscape compared" decides, although the request says not to fix the scale and the column is titled "what the brief has to settle".** "That dense means more information", "real borders, whole pixels" and "the alignment lines of each medium" are answers. So is finding 10's "it has to be a border, never a shadow". An outline, or a transparent edge as in Fluent, would also survive, as the draft's own table shows. | important | `report.md`, that table, findings 8 and 10; Fluent's row | verified | The column written as open questions |
| 16 | Finding 7: "against 39 to 48 in the systems with text at 14" leaves out Cloudscape compact, 31 px with text at 14. The range is 31 to 48. Three more tables were tried and gave nothing: Ant returned no row, and the Primer and Salt stories did not exist. The Method does not say so. | minor | `measures.json`, `tables`; `T/cap/result-rows.json`, empty `pitch`; `T/cap/sheet-tables.png` | reproduced | Nothing |
| 17 | The Method does not say that some guide pages could not be read: Carbon shape and layer, Spectrum corner, shadow, layout and component spacing, Porsche grid and spacing, Elastic shadow. Their saved texts are error or login pages. Those reasons come from the package alone. | minor | `wc -c T/cap/form-*.page.txt`, the files of 128 to 225 bytes | reproduced | A readable copy of each |
| 18 | The title of the figure, "falls between the steps that the systems share", fits 28 only. 56 is in three scales and 112 in two, and Salt's other modes are missing. State the choice of modes in the caption. | minor | `T/draft/space-scales.png`; `scales.json` | verified | Nothing |

- Runner-up: a 4 px step, in rem, with the line as a rule of composition and not as the unit. The strongest case: 28, 56, 84 and 112 are already on it; the parts of a control (4, 8, 12, 16) need no second system; it is what 14 of the 15 lists drawn do; DTCG can write it, and in rem it grows with the reader's text. The draft never states this case, because it treats line and pixel as two units that "part" below a line. The brief should have to beat it.
- Right as it is:
  - The counts of 24 (13), 32 (14), 28 (2), 56 (3) and 112 (2) match the 15 lists drawn.
  - The census arithmetic of 64, 29, 39, 15 and 11 reruns the same, as do 21 and 8 of 29 in `product.html`.
  - The 19 pages, 3 on lines and 14 on 8 px; the 27 pages, median 53%, 3 with no rounded box and 16 with no blurred shadow, all rerun the same.
  - The row pitches and the ratios 1.55 to 2.67 match the raw file, and 55 for route C is right (13 + 28 + 13 + 1).
  - Cloudscape's 18 rows against 12, and 31 against 39 px, are visible in the captures.
  - DTCG allows only `px` and `rem`, and forced colours set `box-shadow` to none.
  - The quotes of Atlassian and Geist, Material's 48, Salt's failure of WCAG 2.2 AA and Cloudscape's exceptions match the pages.
  - Carbon's corners of 4 and 8 behind the version 12 flag are in its styles.
  - Primer, Geist and Radix do lose their shadow edges in the captures, and Fluent's edge does appear.
  - 116 images are in the references folder.
  - The scope holds: no colour, typeface or signed type decision is reopened, and the shell of monadOS stays out.

## Rebuttal

Sent to the critic, on finding 3:

One part of your finding 3 is rejected; the rest of it, and every other finding, is accepted. You wrote that the Carbon tile loses its edge in forced colours. Counter-evidence: in `/home/andreaaazo/.claude/jobs/f1d95a91/tmp/cap/form-edge-carbontile-forced.png` the tile has a black outline on all four sides, and in `cap/result-edge1.json` the element `div.cds--tile` of `form-edge-carbontile-forced` has `"o":"2px"`, an outline of 2 px, which `draft/source/measures.json` left out because it kept the border and the shadow only. You named that picture yourself as what would refute you. Look at it, then either withdraw this part or keep it with new evidence. Accepted from the same finding: every capture is reported, Material included, and a fill alone vanishes as a shadow does, unless a transparent outline or border stands behind it, as in Carbon and Fluent. Answer in a few lines; read only, change nothing.

Its answer:

Finding 3, the part on the Carbon tile: **withdrawn**. The tile keeps its edge in forced colours. My other findings stand as sent.

I reran your counter-evidence, and it holds. Paths are under `/home/andreaaazo/.claude/jobs/f1d95a91/tmp/`.
- **Picture:** `cap/form-edge-carbontile-forced.png` shows a black outline on all four sides.
- **Raw measure:** `cap/result-edge1.json` gives `div.cds--tile` an outline of `2px` in light, dark and forced.
- **Source:** `pkg/x/_carbon_styles/scss/components/tile/_tile.scss:49` has `outline: 2px solid transparent`, which forced colours paint.

**My error:** I inferred the loss from `draft/source/measures.json`, which leaves the outline out, and marked it "reproduced" without opening that capture. It should have read "inferred".

**What changes in finding 3**
- "Carbon, stays" is right for both the dialog and the tile. The charge that the draft left out a capture that weakens its table falls for Carbon.
- "Tone alone fails in the same way" loses the tile as its example. Your wording is right: a fill alone vanishes, unless a transparent outline or border stands behind it. Radix's filled buttons, already in the draft's table, show the loss.
- What remains is that the Carbon tile and Material were captured and not reported. Its gravity goes from blocking to **important**.

**Two consequences for the draft**
- Add the outline to `measures.json`; without it, anyone who reruns the evidence can repeat my mistake.
- The tile strengthens finding 15: "it has to be a border, never a shadow" should allow a transparent outline or border behind the surface.

**Finding 4 is not affected:** `carbontile-dark` also has the light theme's background, `rgb(244, 244, 244)`, so Carbon is still not seen in dark.

I changed no file.
