<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of data visualisation in design systems and newsrooms, 2026-12-23: the critic's brief and reply

A part of `.ai-docs/reports/research/2026-12-23-landscape-data-visualisation.md`. It holds, word for word, what the critic was given and what it returned. The verdicts are in the report; no finding was rejected, so there is no rebuttal. The critic read a draft in a scratch folder, `rep/draft.md`: the numbers of its findings, and its counts, are those before the revision.

## Brief

You are an independent critic. Your context is empty: read what this brief names, and nothing of the author's reasons beyond it.

Working directory: /home/andreaaazo/Dev/monad/.claude/worktrees/data-language/armorer

Read first, in this order:
1. CLAUDE.md
2. .claude/agents/critic.md
3. .ai-docs/critique.md
4. .ai-docs/principles.md and .ai-docs/sources.md
5. .claude/skills/ricerca-analizza/SKILL.md, the bar of this work: "Role and bar", "Precedence", "Phase 3" for `landscape`, and "Report"

The work: a landscape research, in draft. It is not in the repository yet.
- The draft: /home/andreaaazo/.claude/jobs/accb9954/tmp/dv/rep/draft.md
- Its data: /home/andreaaazo/.claude/jobs/accb9954/tmp/dv/rep/source/ (charts.csv, sizes.csv, contrast.mjs, contrast.txt, census.js, probe.js, shot.mjs)
- The text of the guides it read: /home/andreaaazo/.claude/jobs/accb9954/tmp/dv/rep/guides/
- The text of the studies it read: /home/andreaaazo/.claude/jobs/accb9954/tmp/dv/rep/papers/ (w2 Bartram and Stone 2011; o2 Bartram, Cheung and Stone 2011; h2 Heer and Bostock 2010; s2 Stokes and others 2022; k2 Kim and others 2021; ajani 2021; kong 2018; misalign 2019; title26 and annot26, 2026)
- The logs of the measures: /home/andreaaazo/.claude/jobs/accb9954/tmp/dv/rep/r*.log
- The charts as captured: ~/.local/share/armorer/references/data-*-2026-12-23.png, each with a .txt of its origin. The column `image` of charts.csv names the file. Open them.
- What it says of Armorer rests on: .ai-docs/decisions/0006, 0018, 0030, 0031 and 0032, .ai-docs/topics/colour.md, and the renders data-light.png and data-dark.png in .ai-docs/reports/systems/2026-12-21-colour-foundations/

The request, as the user gave it, in Italian:
"landscape visualizzazione dei dati nei design system e nelle testate migliori: assi, griglie, etichette, annotazioni, tabelle, spessori, gerarchia tra affermazione e prova. Solo fondamenta universali di Armorer, a servizio del prossimo brief: la shell di monadOS e ogni singola applicazione restano fuori. Già decisi, non riaprirli: i colori (ADR 0018), le famiglie Barlow, Inter, Literata e JetBrains Mono (ADR 0028 e 0029), il brief e la rotta della tipografia (ADR 0030, 0031 e 0032). Del lavoro passato vale solo quello che sta nel repo: non leggere vecchie sessioni né ~/.cache/armorer-research."

The question: does each insight follow from its evidence, and is any reading presented as an observation? Does the work do what was asked, no less and no more?

Find what is wrong. Each finding with evidence anyone can rerun: a command and its output, a file and its line, an image and the place in it.

Rules:
- No WebFetch. No long test. Nothing written in the working tree, nor in the folder of the draft; if you need a scratch file, use a new folder under /home/andreaaazo/.claude/jobs/accb9954/tmp/.
- Do not read old sessions, nor ~/.cache/armorer-research. Do not open Figma.
- "Independent critique" and "Sources" are missing from the draft on purpose: they are written after you.
- Reply in the shape that .claude/agents/critic.md gives.

## Reply

- Given: the draft, its data, guides, papers, logs and captured charts, the bar files, ADRs 0006, 0018, 0030, 0031 and 0032, `colour.md`, the two renders, and the request in Italian. I also read parts of `2026-12-21-colour-foundations.md`, `design.md` and the type-direction report. Not given: the author's reasons, the live pages, "Sources". The brief names no verdict of the author. I did not check every row of the guides table, nor the Inter text widths.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

Paths: `REP` = `/home/andreaaazo/.claude/jobs/accb9954/tmp/dv/rep`, `IMG` = `/home/andreaaazo/.local/share/armorer/references`, `DOC` = `/home/andreaaazo/Dev/monad/.claude/worktrees/data-language/armorer/.ai-docs`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Finding 4 rests on a false negative.** It says "nothing in the landscape shows a claim of that size beside" a chart. S11, in the sample, sets its headline at 64.16 px inside the chart's own area, next to arrows labelled at 16 to 19 px. That is larger than route C's first step (59). The draft logs S11 as "no title of its own", and `sizes.csv` lists only S8, S9 and S10 for Reuters. The one precedent for the open question is hidden, and "To decide" 1 is asked without it. | blocking | `REP/rA2.log` line 1: `64.16/700 … "Welcome to the new 'Made in China'"`; `IMG/data-reuters-trade-2026-12-23.png`, top centre; `charts.csv` row S11; `sizes.csv` row 1; draft line 131 | verified | An argued reason, in the draft, why a headline set inside the chart is not a claim beside it |
| 2 | **The table evidence is wrong in three places, and finding 9 uses it.** (a) OWID is given "none in the cells" for the unit, but every filled cell of 2023 reads "86.4 years", "85.7 years". (b) "No table of these has a vertical rule": OWID has one after the first column, and one on its left edge. The Cloudscape tables, captured but not listed, have vertical dividers in the header. (c) The ONS has "1 px under every row", but its header sits between two rules of 3 px. This is the header-first ladder that finding 9 recommends, and it goes unseen. | blocking | `IMG/data-owid-table-2026-12-23.png`: column 2023; pixel x=334 is `#f2f2f2` at y=300 and y=345, and x=97 at y=345. `IMG/data-ons-table-2026-12-23.png`, x=300: `#d0d2d3` at y=224–226 and 304–306, but one pixel at 348 and 389. `IMG/data-cloudscape-dash-2026-12-23.png`, "Events" header, x=184: `#8c8c94`. Draft lines 109–116, 141, 151 | reproduced | The same pixels reading otherwise |
| 3 | **"Values or grid, never both" is a link between chart forms, read as a rule.** Most of the 10 charts without a grid are forms where a value grid hardly applies: matrix, proportional areas, bubbles, pictogram, slope, arrows. On comparable forms the sample contradicts the "So": S2 (10 columns) and S18 (10 visible bars) have few marks, a grid and no values. S10 and S19 have no value grid but keep a value scale (S10 has ticks from 0 to $70 mln). S10's "some values" are differences ("$207mln more spent"), not the height of any mark. So "all of them write all or some" is partly an artefact of coding. | important | `IMG/data-guardian-32JlZ-…png`, `data-ons-bars-…png`, `data-reuters-big-…png` (right axis and left texts), `data-pudding-line-…png` (bottom axis); `charts.csv`, columns `form`, `value_grid_lines`, `values_on_marks`; draft lines 16, 125 | verified | The split shown within one form, bars and columns alone, with more than three charts |
| 4 | **Evidence against "no grid by default" was read and left out.** Heer and Bostock, one of the studies read, found that "Adding gridlines improved accuracy", with a minimum spacing of 8 px. The draft recommends "none by default" and never reports it. "Three or four lines" has no source either: the draft's own median is 6, and the ONS asks for 6 to 10 on desktop. | important | `REP/papers/h2.txt:713-717`; `REP/guides/ons-axes.txt:134`; draft lines 50, 72, 127 | verified | A line of the draft that reports the result and says why it does not apply |
| 5 | **Finding 2 picks the lenient end of the lab result and calls it "Seen".** Alpha 0.45 is the outer limit the authors give, "higher for dense plots". The same paper says "At 0.4 alpha, most users found the grid too strong". By the draft's own table 0.4 is Lc 54.6, so the signed 56.5 is already past it. In the second study the mean for black is 0.30. So "at the top of the usable range" should read "beyond it for most readers". The Lc values are the author's conversion to white; the second paper says its backgrounds were grey. The blue result cannot be converted to Flux Blue. No evidence is given for the dark theme, where the line is light. | important | `REP/papers/w2.txt:101-106, 1371-1372`; `o2.txt:24-26, 340-341`; `source/contrast.txt` lines 3–4; draft line 127 | verified | A passage of either paper that puts 0.4 inside the usable range for sparse plots |
| 6 | **The strongest grid measured was dropped in silence.** `contrast.txt` has Reuters on dark at Lc −55.7, stronger than Armorer's dark grid (−52.3). The draft reports only "11 grids on white" and concludes "The others keep a grid quiet by making it pale". Reuters keeps a strong colour quiet by drawing it at 0.5 px. Among the 11 "on white" is the FT, on `#fff1e5`, and some are code or guide values (Vega, bbplot, ONS guide), not shipped charts. | important | `source/contrast.txt`, lines "Reuters grid on dark" and "FT web grid"; `REP/rA2.log`, c-ipo: `5x 0.5px rgb(170, 170, 170)`; draft lines 17, 127 | verified | The Reuters value reported in the draft with its reason |
| 7 | **Finding 8 makes a rule from one file of 2021.** Data line over axis text elsewhere in the draft's own table: OWID 0.11, Carbon 0.125, NPR 0.27. The FT's print value is 0.21. The FT's grid does not follow the text either: 0.07, 0.07, 0.10 and 0.03. The heading "Weights follow the size of the text" is a reading of one publisher, and "3.2 px" is derived from it. | important | Draft lines 94–101, by division; `REP/guides/ft-universalStyles.js`, classes `lines`, `xAxis line`, `xAxis text` | reproduced | A second publisher with a constant ratio across media |
| 8 | **Finding 6 misdescribes Armorer's leader.** The draft calls it "a straight 1 px line". The signed one is an elbow, cased in the page colour, changed on purpose after a crit found the leader beside the grid. The brief would reopen a settled point without knowing it. The draft also omits S7, whose leaders are straight, solid, pale lines on a chart with straight pale phase rules. | important | `DOC/reports/systems/2026-12-21-colour-foundations.md:30, 86`; `data-dark.png`, from (1086, 345) up to y=220, then right; `IMG/data-reuters-superheroes-…png`, "Nick Fury" and "Gamora"; draft line 135 | verified | A signed document that describes a plain straight leader |
| 9 | **The counts of grid lines mix two conventions, and one image does not show its count.** Zero is excluded for S1, S2, S4, S5, S6 and S13, but included for S8, S17 and S18. S21 and S22 are given 6, but the named image shows one line plus the base in each; the 6 comes from another capture. "3 to 10, median 6" is not reproducible from the cited images. | important | `IMG/data-cloudscape-dash-…png`, x=76: `#dedee3` only at y=92 and y=182–183; `REP/rB3.log` line 1 (`503x404`, `6x 1px`); `data-ons-line-…png`: five lines above zero; `charts.csv` | reproduced | One stated convention, and an image showing six lines |
| 10 | **The comparison table states conventions its images deny.** "Baseline only, no vertical axis line": S8 and S18 draw one. "Unit once": OWID writes "years" on every label, ABC "%" on every label, and the Guardian "m" on every label but zero in S4 and S5. "One to three each" for annotations: S7 has at least seven leaders. "Direct when drawn by hand, a legend from tools": OWID's chart comes from its Grapher tool and is labelled directly. | important | `IMG/data-reuters-ipo-…png` x=479–480; `data-ons-bars-…png` x=468; `data-owid-life-…png`; `data-abc-recession-…png`; `data-guardian-GzHYd-…png`; `data-reuters-superheroes-…png`; draft lines 73, 147–150 | verified | The images |
| 11 | **Axes, the first criterion of the request, have no finding.** They appear only in a row of the comparison, which finding 10 disputes. The bar asks a finding, or a stated limit, for each criterion named. Baseline, axis line, ticks, axis title and an axis that does not start at zero are left open for the brief. | important | `DOC/../.claude/skills/ricerca-analizza/SKILL.md`, "Every criterion the request names has its finding"; draft lines 123–141 | verified | A numbered finding on axes |
| 12 | **The studies cannot be traced.** Method says eight were read, while the folder holds ten texts. No study has a row in Evidence, and findings 2 and 5 cite them without a name under "Seen" ("In the lab", "a study of 24 students", "Others found"). The gridline-spacing and caption studies are used nowhere. | important | `ls REP/papers` (10 files); draft lines 37, 127, 133 | verified | An Evidence table of studies with sample, task and result |
| 13 | **Finding 7 reads an absence that the sample could not show.** Most of the 22 charts plot totals, counts, official series or demo data, where an interval is rarely expected. "0 of 22" says little about how the trade treats uncertainty, and nothing about benchmarks, which Armorer needs. "Open ground" is a reading. | important | `charts.csv`, titles and forms; draft lines 77, 137 | inferred | A sample of charts of measured or estimated values with the same result |
| 14 | A captured chart was left out with no word. Der Spiegel's map was saved the same day, is absent from `charts.csv`, and is not in Limits. | minor | `IMG/data-spiegel-XLlOG-2026-12-23.png` and its `.txt` | verified | A line that gives the rule of exclusion |
| 15 | Labels inside the plot are recommended with no cost named. In S4 "7m viewers" runs into the data, at 13 px; at 18 px the clash grows. It also strains the draft's own "never crossing a label". | minor | `IMG/data-guardian-ealvs-…png`, top left; draft lines 127, 129 | verified | A render at 18 px and 390 px without collision |
| 16 | Small facts. In the specimen the values stand beside the bars, on two of three (100% is not written). On ABC the text beside the chart is 20 px, so the title is 1.00 of it, not 1.11. | minor | `data-light.png`, left chart; `REP/rP.log` line 1 | verified | The render and the log |

- Runner-up: keep a light default grid, instead of "none by default". The only performance study in the folder found that gridlines improve accuracy. The ONS keeps them even with values on bars, and the comparable bar and column charts in the sample use a grid without values. A brand that promises proof that can be checked has more reason than a newsroom to let a reader measure any point. The draft should state this case and say on which criterion it loses.
- Right as it is:
  - The contrast of the signed grid holds: the lines in both renders are full `#7883B2` and `#9AA3C5` on one pixel, so the half-pixel fault noted in ADR 0018 is gone.
  - The totals of titles (7, 13, 1, 1), legends (7 of 16) and tied notes (5) match `charts.csv`.
  - The FT weights and text sizes match its code for web, social, video and print.
  - NZZ's "never both" and Urban's omission of axis and gridlines with data labels are in their guides.
  - The Guardian's time axis does go from nine days to five at 390 px.
  - The study of 24 students is reported with its joint treatment (headline, highlight and note), not as an effect of the title alone.
  - The newspapers that could not be read, and the weight of the Guardian and Reuters, are declared.
  - Scope holds: nothing on the shell of monadOS or on an application, and no colour or typeface is reopened.
