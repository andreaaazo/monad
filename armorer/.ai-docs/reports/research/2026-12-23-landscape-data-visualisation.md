<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of data visualisation in design systems and newsrooms, 2026-12-23

- Skill: /ricerca-analizza
- Commit: `bf58af6` in the worktree `.claude/worktrees/data-language`.
- Scope: the universal foundations of Armorer. The shell of monadOS and every single application stay out (the user decided).

## Summary

- **The question:** how do the best design systems and newsrooms draw axes, grids, labels, annotations, tables and line weights, how do they rank a claim and its proof, and what of it can Armorer follow under its signed colour and type? Landscape, normal level.
- **A chart gives its values once.** Of 22 charts by 10 publishers, 12 have a grid for the values and 6 write every value on its mark. None does both. Armorer's signed specimen of bars does.
- **Others keep a grid quiet with a pale colour or a thinner line. Armorer has closed both ways.** Its grid is stronger than its own faintest series, and in dark stronger than the only series of a chart. What is left is whether a grid is there, how many lines, in which direction, and how heavy the data is beside it.
- **At 18 px the labels take the plot.** On five pages the axis labels are 0.60 to 0.83 of the running text. At Armorer's size, with the usual two columns of labels, a phone of 390 px keeps 43% of its width for the drawing.

## Questions

| What must we learn? | What waits on it |
| --- | --- |
| Axes and grids: which are drawn, how many lines, how strong | The rule for grids, under the Lc 45 of ADR 0006 and the full-value grid of ADR 0018 |
| Labels: how they replace legends, and what room they take | Charts whose text is all 18 px (ADR 0031), at 390 and 320 px too |
| Annotations: how text is tied to a mark | The one node per view and its leader (ADR 0018) |
| Tables: rules, alignment, units | The table of route C (ADR 0032) |
| Line weights: what is heavier than what, and across media | Web, A4, slides and covers |
| Claim and proof: who carries the claim, how large | "No claim bigger than its proof" (ADR 0032), which counts lines of text and says nothing of charts |

## Method

- **Terms.** *Value grid*: lines across the plot at round values, the base line left out. *Base line*: the line the values start from, most often zero. *Direct label*: a name or a value written beside its mark, with no legend. *Leader*: a line that ties a text to a point. *Running text*: the size most used in the paragraphs of a page. *Lc*: the contrast of APCA; higher is stronger. *Alpha*: opacity, 0 to 1. *Interval*: the range drawn around a value to show its uncertainty. *Tabular figures*: digits of one width.
- **Guides:** the chart pages of 16 publishers, and the chart code that FT, NPR, the BBC, OWID, Carbon, Reuters, ggplot2, Vega and Observable Plot publish.
- **Charts seen:** 22, by 10 publishers. The newsrooms come from the links of Datawrapper's weekly Data Vis Dispatch of November and December 2026, a choice made by others; to them are added the inflation bulletin of the ONS, Pew's own choice of its 2026 charts, one chart of Our World in Data (OWID), and the demos of Carbon and Cloudscape. One row each in `source/charts.csv`. The images stay outside the repository, in `~/.local/share/armorer/references/<image>-2026-12-23.png`, `image` being that column. A map of Der Spiegel was seen and left out: a map has no axes.
- **Measured** by computed style in Chromium 159 at 1440 px, or at the width of the embed: `source/shot.mjs`, `census.js`, `probe.js`, `sizes.csv`. Contrast by `apca-w3` 0.1.9: `source/contrast.mjs`, `contrast.txt`. Text widths in Inter 18 px on a canvas, with proportional figures, checked on the font file: `source/widths.csv`.
- **Studies:** ten, read at the authors' or publisher's copy in their method, results and guidelines, not whole.
- **Limits.**
  - FT, The Economist, The New York Times, The Washington Post, Bloomberg, Le Monde, El País and ProPublica refuse an automated reader. Their pages were not read, and copies on other sites were not used. FT, NPR and the BBC are here only through code they publish, FT's of 2021 and the BBC's of 2019. So half of "the best newsrooms" is not seen as it ships today.
  - Five charts are by The Guardian and five by Reuters. A count describes this sample, not the trade.
  - Most charts show totals, counts or official series, not repeated measurements like Armorer's.
  - No reader took part. Lc is of the colour: a line of 0.5 px reads paler than its Lc.

## Evidence

### What the guides say

| | Axes and grid | Labels and legend | Title and notes |
| --- | --- | --- | --- |
| ONS | grid on number axes only, in one direction; 6 to 10 lines on a desktop, 3 to 6 on a phone; 1 px `#D9D9D9`, zero 1.5 px `#B3B3B3`; bars start at zero, lines may be cropped; bars keep the grid even with values on them | direct for lines, else a legend above; axes 14 px | the main trend in 15 words or fewer, then measure, place and period; source under the chart, 16 px |
| UK Analysis Function | at most ten lines, light grey | lines named in black or dark grey; legends fail WCAG 1.4.1 | a headline and a formal subtitle |
| NZZ | "do not display axis and exact values directly annotated" | legend above, never below | |
| Urban Institute | bars with values drop the axis and the grid | | source required |
| Helsinki | "should just barely stand out", one direction; may go if the points are labelled | direct | a journalistic title |
| European Commission | axis lines often useless; grid light, thin, dashed or transparent | direct: a legend costs attention | |
| World Bank, draft | about 5 ticks; 1 px dashed, zero solid | a legend only with no direct label | |
| Carbon | bars at zero; an axis break 16 px | longer labels where a new cycle starts | "should reflect the main insight" |
| Primer | "Graph lines do not need to meet graphical color contrast" | a legend from two series up, unless labelled | the data also as a table or CSV |
| Codex, Genesys Spark | sparing; one direction unless one is not enough | | |
| Apple, Material 2 | density by context; axes may go when values are on the marks | short labels | the main message in the title or subtitle (Apple) |
| Cloudscape | a threshold is dashed | legend optional with one metric | axis titles of 1 to 3 words |
| Reuters, for Datawrapper | "Remove to improve" | units on the axes; never rotated | |
| Nature | axis lines, ticks and units required; background gridlines under "We avoid" | keylines to black text, no coloured text | exact n, and error bars defined |

### What the studies found

| Study | Who, and the task | Result used here | What speaks against, or limits it |
| --- | --- | --- | --- |
| Heer and Bostock 2010, experiment 3 | crowd workers, 24 for each trial, 2,880 answers: compare two values in a bar or line chart | "Adding gridlines improved accuracy"; 10 and 20 units apart did not differ, nor 50 and 100; lines at least 8 px apart; little gained above 80 px of height | speaks for a grid. No chart had its values written |
| Bartram and Stone 2011 | three experiments with 13, 15 and 12 students: set a 1 px grid over a scatter plot to too faint, then too strong | usable from alpha 0.1 to 0.45, lower for sparse plots; 0.2 advised; "At 0.4 alpha, most users found the grid too strong" | a preference, not a performance; black or white grids over greys |
| Bartram, Cheung and Stone 2011 | 15 people, the same task with colour | blue 0.15 to 0.39, black 0.09 to 0.30 | that blue is not Flux Blue |
| Ajani and others 2021 | 24 students: redraw and recall charts | a headline, a highlight and a note together: 2.96 times likelier to recall the point than with the cluttered chart | clutter removed alone: no difference in that recall (p = 0.67). The three parts were not tested apart |
| Kong and others 2018 | 104 people: recall the message | 65% of the messages recalled matched the title | few knew the title had led them |
| Kong and others 2019 | 100 for each condition: titles that disagree with the chart | recall followed the title more than the chart; most still judged it neutral | a flat contradiction was noticed more often |
| Kim and others 2021 | 2,168 people: chart with a caption | the message holds when the text names what stands out in the drawing; if not, readers trust the drawing | single-line charts |
| Stokes and others 2022 | 302 people: line charts with more or less text | the most annotated chart was preferred; a trend belongs in the title, a number beside its point | preference; single-line charts |
| Lim and others 2026 | 47 people, 50 news charts seen quickly | the length and the message of a title change the pattern people name | a preprint |
| Rahman and others 2026 | interviews: 10 practitioners, 7 teachers | nine of ten practitioners put the text beside its target and avoid a legend apart | what they say they do |

### What ships

| | Count |
| --- | --- |
| Value grid / none | 12 / 10 |
| Values written on every mark / some / none | with a grid 0 / 0 / 12; without 6 / 3 / 1 |
| The same, for bars and columns alone (S2, S3, S18, S21) | three with a grid and no value, one with values and no grid |
| Direction of the 12 grids | one in 10; both in a scatter plot and in a Carbon demo |
| Lines in a one-direction grid | 3 to 9, median 6, in 8 charts. Cloudscape's two are left out: their lines change with the height |
| Base line stronger than the grid, by colour or by weight, of 12 | 11; not in the bars of the ONS |
| Zero on the scale, of 12 | 11; not in the Carbon demo |
| Line along the vertical axis, of 12 | 3 (S8, S18, S20) |
| Unit on the scale, of 13 with one | written once 8; its word once and "m" on each 2; on each label 2 (ABC, OWID); none 1 (Carbon) |
| Series named by a legend, of 16 with more than one | 7, all from general chart tools: Datawrapper, Highcharts, Carbon, Cloudscape. The 9 labelled directly include OWID, whose own tool does it |
| Title that states a finding / names a subject / asks / absent | 7 / 13 / 1 / 1; two of the 13 state the finding in the subtitle |
| Text tied to a mark by a line | 5 |
| Sample size in view | 1: "439,711 hours of programming" (Pew) |
| Interval drawn | 0 |

- **The ONS bulletin, whole:** the titles of 11 figures of 11 state a finding ("Figure 3: Motor fuel inflation rate eased in November 2026"); those of 3 tables of 3 name a subject ("Table 2: CPIH annual and monthly inflation rates by division").
- **Labels inside the plot:** The Guardian sets the values above their grid line, inside the plot: "100%, 75, 50". Between 620 and 390 px its time axis goes from nine days to five. In S4 the label "7m viewers" touches the data.
- **A large claim beside a chart exists once:** in S11 Reuters sets the headline of the story, 64 px, in the empty part of the chart, whose labels are 16 to 19 px: 3.06 times the running text. It is a headline: the chart has no title.

### Sizes, in px

| Page | Running text | Chart title | Axis or value label | Note or source |
| --- | --- | --- | --- | --- |
| Reuters, S8 to S10 | 20.96 | 20.96 (1.00) | 14 to 16 (0.67 to 0.76) | 14.24 (0.68) |
| ONS bulletin | 18 | 18 (1.00) | 11 to 12 (0.61 to 0.67) | 16 to 18 (0.89 to 1.00) |
| ABC News Australia | 18 to 20 | 20 (1.00 to 1.11) | 12 (0.60 to 0.67) | 18 (0.90 to 1.00) |
| The Guardian | 17 | 20 (1.18) | 13 (0.76) | 12 (0.71) |
| The Pudding | 18 | 32 (1.78) | 12 to 15 (0.67 to 0.83) | 12 (0.67) |

### Line weights, in px

| | Grid | Base line or axis | Data line | Axis text | Data line over axis text |
| --- | --- | --- | --- | --- | --- |
| OWID | 1, dashed | 1, darker | 1.5 | 13.5 | 0.11 |
| Carbon | 1 | 1, darker | 1.5 | 12 | 0.13 |
| NPR, code | 1 | 1, darker at zero | 3 | 11 | 0.27 |
| The Guardian | 0.5 | 1.2, near black | areas | 13 | |
| Reuters, S8, on dark | 0.5 | 1, white | dots | 16 | |
| FT, code: web, social, video, print | 1, 2, 5, 0.3 | 1, 2, 5, 0.6 | 2.5, 5, 8, 2 | 14, 28, 48, 9.6 | 0.18, 0.18, 0.17, 0.21 |

### Tables

| | Size over running text | Rules | Numbers | Unit |
| --- | --- | --- | --- | --- |
| GOV.UK | 19 of 19 | 1 px `#CECECE` under each row and the header | right, tabular | in each cell: "£85" |
| ONS bulletin | 14 of 18 | header between two of 3 px, rows 1 px, all `#D0D2D3` | right, not tabular | in the header |
| OWID | 14 | tinted rows; one pale vertical rule after the names | right, not tabular | in each cell: "86.4 years" |
| Cloudscape dashboard | 14 | rows; short vertical marks between headers | few numbers | |
| Reuters, code | | header 1 px in the text colour, rows 1 px muted | tabular | |
| Urban, guide | | under the header and the last row only | | |
| UK Analysis Function, guide | | groups made with space, never empty rows | right, one precision in a column | |

### Armorer today

- The signed specimen, `.ai-docs/reports/systems/2026-12-21-colour-foundations/data-light.png` and `data-dark.png`: the line chart has 4 horizontal and 3 vertical lines at full Flux Blue, 1 px, under series of 2 px; a legend below; a title that names a subject. The bar chart writes the values of two bars of three and has the grid too. Its axis numbers are in JetBrains Mono: ADR 0030, which came later, sets measured values in Inter.
- Lc on the page. Light: grid 56.5; series 82.3, 72.1, 61.7, 50.2. Dark: grid 52.3; series 77.9, 68.0, 59.3, 49.1, and 49.1 for a chart of one series.
- The leader is an elbow, cased in the page colour, in the colour and weight of the grid.

## Findings

**1. An axis is a base line, not a frame.** *Seen:* of 12 charts with a value grid, 11 make the base line stronger than the grid, 11 have zero on the scale, and 3 draw a line up the vertical axis. The unit is written once in 8 scales of 13. *Reading:* the base line is what bars and areas are measured from; the vertical line repeats what the labels already align. Nature is the exception, and requires both axes with ticks. *So* the design should draw the base line, leave the vertical line out, write the unit once, and say in words when a scale does not start at zero.

**2. A grid or written values, never both, and never neither.** *Seen:* no chart of the 22 has both. NZZ forbids it, Urban drops the grid, Helsinki allows it, the ONS keeps both. *Limits:* six of the ten charts with no grid are forms where one hardly applies, such as bubbles and pictograms; among bars and columns only one of four chose the values. And a grid earns its place: without written values, it improved accuracy (Heer and Bostock). *So* where every value fits, it is written and the grid goes; where it does not, the grid is there to measure with.

**3. Armorer's grid is loud by decision, so it must be scarce.** *Seen:* 11 grid colours on light grounds, six of them shipped and five from code or guides, sit at Lc 7.6 to 37.3; Reuters uses Lc 55.7 on dark, at 0.5 px. Armorer's is 56.5 and 52.3 at 1 px, over its faintest series. *Reading:* put on white, the alpha 0.4 that most people in the lab found too strong is Lc 54.6, so on a sparse plot the signed grid is probably past the limit of most readers. The conversion is mine, for black on white; nothing measures Flux Blue, nor the dark theme. The colour is the user's decision, not a defect. A thinner line is closed too: at scale 1 it is blended with the page, as the lines on half pixels were that rendered at Lc 28.8 (the critique of ADR 0018). *So* a grid has one direction and the fewest lines that let a value be read, 3 to 6 on a phone (ONS), at least 8 px apart, with data clearly heavier.

**4. At 18 px the labels take the plot.** *Seen:* axis labels are 0.60 to 0.83 of the running text on five pages. In Inter 18 px "90 years" is 74 px wide and "United States" 114. With margins of 16 px and gaps of 8, two columns of such labels leave the drawing 154 px of 358 at a width of 390, and 84 of 288 at 320. *Reading:* a chart designed at 12 px does not survive being set at 18. *So* the narrow chart is designed first: values inside the plot above their line, the unit once, three to five labels on a time axis, names on the lines. The cost is a label that can touch the data, as in S4: the brief asks for a rule against it.

**5. The legend is what a tool does when nobody decides.** *Seen:* five guides ask for direct labels first (ONS, UK Analysis Function, Helsinki, European Commission, World Bank); NZZ and Cloudscape only say where the legend goes and when it may go. Yet 7 charts of 16 use a legend, all from general tools, and Armorer's specimen does too. *Reading:* the preference is lost in the default. *So* the direct label is the default of the component, and a legend is what must be asked for. With series in greys and at most four, the name on the line carries more here than in a chart with colours.

**6. The chart's title is text; a chart argues, a table is looked up.** *Seen:* titles are 1.00 to 1.18 of the running text on four pages of five. In one ONS bulletin 11 figure titles of 11 state a finding and no table title does. Only 7 charts of 22 do, though five guides ask for it. *Reading:* readers take the message from the title (Kong 2018), even when the chart disagrees (Kong 2019), and it holds best when it names what stands out in the drawing (Kim). *So* the title of a chart is its claim, and names a feature the reader can see; the title of a table names what it holds. The size of that claim is answered in "To decide".

**7. The leader speaks the language of the grid.** *Seen:* in the three charts that have both a grid or time lines and a tied note (S1, S8, S10), the leader has an arrow, and in all three a curve. In S7 the leaders are straight, solid and pale, beside straight pale rules. *Reading:* Armorer's elbow and its casing, signed in ADR 0018, already set it apart; it keeps the colour and the weight of the grid, and in `data-dark.png` its long horizontal part reads as one more grid line. *So* finding 2 helps first: with fewer grid lines the elbow is alone. If that is not enough, weight is what is left.

**8. Uncertainty is asked for, and not seen here.** *Seen:* Nature wants the exact n and the error bars defined; the UK Analysis Function wants the bounds of the intervals, and a title that says there is uncertainty. Of 22 charts none draws an interval and one gives a sample size. Two rest on a survey of people and give its dates, not its size. *Limits:* most of the others show counts, where an interval is not expected. *Reading:* the landscape gives Armorer no model for repeated measurements. *So* the brief looks for one elsewhere, in scientific figures and benchmarks, before the routes; n and the conditions are lines of the claim already (ADR 0032).

**9. Data is at least one and a half times the weight of its grid.** *Seen:* on the web the grid is 0.5 to 1 px and data lines 1.5 to 3; in FT's code the data line is 1.6 times its grid in video and 6.7 in print. The same code keeps the data line at 0.17 to 0.21 of the axis text in four media; elsewhere the ratio goes from 0.11 to 0.27. *Reading:* a weight tied to the size of the text is FT's idea, not a convention. *So* it is a lead worth a trial, since Armorer ships to a phone, A4 and slides. At 18 px the specimen's 2 px is 0.11, at the low end, beside the strongest grid.

**10. A table's rules are a grid again.** *Seen:* numbers are aligned right in the three live tables that have columns of them. Row rules sit at Lc 24 to 26. The ONS makes the header stronger, 3 px against 1. GOV.UK and OWID write the unit in each cell, as route C does; GOV.UK alone sets the table at the size of the text. *Reading:* a rule at Lc 56 under every row of a long table is finding 3 once more. *So* the rules of the header and of the last row come first, and those between rows only where the eye needs them to cross; tabular figures always.

### Comparison

| | Guides and design systems | As it ships | Armorer follows | Armorer leaves |
| --- | --- | --- | --- | --- |
| Axes | zero stronger; axis lines often optional; both required by Nature | base line 11 of 12, vertical line 3 of 12, unit once 8 of 13 | the base line, the unit once | the frame, a rotated axis title |
| Grids | one direction, up to 10 pale lines | 12 of 22; one direction in 10 of 12 | one direction, only without written values | paleness and thinness |
| Labels | direct first, 10 to 14 px | direct 9 of 16; 11 to 19 px | direct by default | small and grey; the legend by default |
| Annotations | short, near, thin curved line | 5 of 22, from one to seven tied texts | one, tied to its mark | arrows and curves: the elbow is signed |
| Tables | right-aligned, few rules, one precision | the same; unit in the cell 2, in the header 1 | right, tabular, unit in the cell | 14 px, a rule under every row by habit |
| Line weights | grid 1, zero 1.5 px (ONS) | grid 0.5 to 1, base line 1 to 2, data 1.5 to 3 px | data clearly heavier | one number of pixels for every medium |
| Claim and proof | the title states the finding | 7 of 22; titles 1.00 to 1.18 of the text | the title is the claim | conditions small and pale under the chart |

## Opportunities

1. How might we choose between values and grid from the number of marks and the width, with no one deciding each time? (2, 3)
2. How might a chart at 18 px keep its drawing at 320 px? (4)
3. How might a name on its line replace the legend, with four greys? (5)
4. How might every run be drawn, so that the spread is seen before it is read? (8)
5. How might one ratio give the weights on a phone, on A4 and on a slide? (9)

## Open questions

- Does a grid at Lc 56 slow or help the reading of a value, with three lines and with seven? A test of tasks with 8 to 12 technical readers would say; it waits for the user.
- Do readers of a benchmark read an interval, single runs or a range best? The same test, after a landscape of scientific figures and benchmarks.
- How do FT, The Economist and The New York Times draw today? Someone with a subscription can look.

## To decide

| Question | Recommended | The user's answer, 2026-12-23 |
| --- | --- | --- |
| How tall is a claim whose proof is a chart? | as its lines of text: unit, sample, conditions, limits. The chart stands below and never sets the size, so ADR 0032 holds as it is. Against: newsrooms keep the title at the size of the text; Reuters alone goes to 3.06 times | as recommended |
| When does a chart have a grid? | only when its values are not written: one direction, few lines, never neither. The critic's strongest alternative, a grid always and few lines, lets a reader measure any point; it loses because it draws a strong net where the numbers are already written | as recommended |
| Add to "Role and bar" of `/ricerca-analizza`: "Every "none", "no", "all" and "never" of the draft is tested against each row of the evidence before the critic reads it; the row that breaks it is named." It would have caught findings 1, 2, 6 and 10 of the critic | add it | added |
| Add there too: "A study enters the evidence with its sample, its task and its result, and with what in it speaks against the finding." It would have caught findings 4, 5 and 12 | add it | added |

The first two answers go into the next brief, whose ADR will carry them.

## Independent critique

- Level: normal, because a landscape informs the next brief (`.ai-docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 16 findings: 16 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 166,661 tokens, 3 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/research/2026-12-23-landscape-data-visualisation/critique.md`. The critic read a draft of nine findings; its numbers are those before the revision.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the headline of S11 is in the evidence, in finding 6 and in the first question to the user | `sizes.csv`, the row of S11: 64.16 over 20.96 | `bar:` "Every "none"…", with this case |
| 2 | Accepted: the three facts corrected, Cloudscape's table added | rerun on the images: ONS rules at rows 224–226 and 304–306, then one pixel; OWID `#F2F2F2` at x 334 and "86.4 years" in the cells | `bar:` the same line |
| 3 | Accepted: the limit is in finding 2, bars and columns are counted apart, S10 is coded again | `charts.csv` | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Observation apart from reading" |
| 4 | Accepted: the study speaks for the grid in finding 2, and "none by default" is gone | Heer and Bostock 2010, experiment 3 | `bar:` "A study enters the evidence…", with this case |
| 5 | Accepted: "probably past the limit of most readers", with the conversion named as mine | Bartram and Stone 2011, conclusions; `contrast.txt` | `bar:` the same line |
| 6 | Accepted: Reuters on dark is reported, colours shipped and from code are told apart | `contrast.txt` | `bar:` "Every "none"…" |
| 7 | Accepted: a lead, not a convention, with every ratio in the table | "Line weights" | `held:` the same skill, "Observation apart from reading" |
| 8 | Accepted: the elbow and its casing are named, S7 is counted | `.ai-docs/reports/systems/2026-12-21-colour-foundations.md`, row 8 of its answers | `held:` the same skill, "Precedence" |
| 9 | Accepted: the base line is out of every count; Cloudscape is out of the median | `charts.csv` | `work:` |
| 10 | Accepted: axis line, units, leaders and tools counted again on the images | "What ships" | `bar:` "Every "none"…" |
| 11 | Accepted: finding 1 | "Findings" | `held:` the same skill, "Every criterion the request names has its finding" |
| 12 | Accepted: a table of ten studies, each with its limit | "What the studies found" | `bar:` "A study enters the evidence…" |
| 13 | Accepted: the limit is in finding 8, and "open ground" is gone | "Method", limits | `held:` the same skill, "Limits said" |
| 14 | Accepted: named in "Method" | | |
| 15 | Accepted: the cost is in finding 4 | the image of S4 | |
| 16 | Accepted: both corrected | `data-light.png`; `sizes.csv` | |

- Two faults the critic did not name, found while its evidence was rerun. The text widths of the draft came from an error page of the browser, in another font; they are measured again by two methods that agree. The bars of the ONS (S18) have 8 value lines and not 9, since the ninth is zero; the median stays 6.

### Rebuttal

- None: no finding was rejected.

## Sources

Every page was read on 2026-12-23; where a page shows its own date or version, it is named.

- **Guides.**
  - ONS: `https://service-manual.ons.gov.uk/data-visualisation/`, its pages `guidance/axes-and-gridlines`, `guidance/chart-text`, `guidance/annotations`, `build-specifications/chart-elements` and `build-specifications/typography`.
  - UK Government Analysis Function: `https://analysisfunction.civilservice.gov.uk/policy-store/`, its pages `data-visualisation-charts/`, `data-visualisation-tables/` and `communicating-quality-uncertainty-and-change/`.
  - NZZ: `https://nzzdev.github.io/Storytelling-Styleguide/`. Urban Institute: `https://urbaninstitute.github.io/graphics-styleguide/`. Reuters: `https://reuters-graphics.github.io/newsroom-datawrapper-guide/next-steps/dos-and-donts`.
  - Helsinki: `https://hel.fi/en/decision-making/information-on-helsinki/design-and-digitalisation/helsinki-brand-and-visual-identity/visualising-information/basic-chart-elements`. European Commission: `https://data.europa.eu/apps/data-visualisation-guide/axes-grids-and-legends`. World Bank, a draft: `https://worldbank.github.io/data-visualization-style-guide/chartelements`.
  - Carbon: `https://carbondesignsystem.com/data-visualization/`, `axes-and-labels/` and `chart-anatomy/`. Primer: `https://primer.style/product/ui-patterns/data-visualization/`. Codex: `https://doc.wikimedia.org/codex/latest/style-guide/data-visualization.html`. Genesys Spark, 26 August 2026: `https://spark.genesys.com/latest/spark-data/axes-grid-titles-and-labels-eEwJKOmG`. Cloudscape: `https://cloudscape.design/components/line-chart/?tabId=usage`. Material 2: `https://m2.material.io/design/communication/data-visualization.html`. Apple: the Human Interface Guidelines, "Charting data" and "Charts".
  - Nature: `https://www.nature.com/nature/for-authors/initial-submission` and `https://research-figure-guide.nature.com/figures/`.
  - Tables: `https://design-system.service.gov.uk/components/table/` and `https://www.datawrapper.de/blog/guide-what-to-consider-when-creating-tables`.
- **Code**, each repository at its head, or at the last change of the file: `Financial-Times/chart-doctor` `befb9cba2184` and `ft-interactive/visual-vocabulary` `d65c09f1c864` (2021-08-18), whose `universalStyles.js` holds the weights; `nprapps/dailygraphics-templates` `62cc3dcd0839`; `bbc/bbplot` `82af5952230c` (2019-02-07); `owid/owid-grapher` `b12855b18bab`; `carbon-design-system/carbon-charts` `549bdc8316cc`; `reuters-graphics/graphics-components` `b27c2050c5d1`; `tidyverse/ggplot2` `58993d85fff0`; `vega/vega` `2e4001aadc3a`; `observablehq/plot` `fddb8ce10b4a`; `ONSvisual/Charts` `0392340f3d5f`; `UrbanInstitute/urbnthemes` `c7c37dd1ce8d`.
- **Charts.**
  - The Guardian, S1, S4 and S5: `https://www.theguardian.com/games/2026/nov/24/gta-vi-streaming-numbers-charts`; S2 and S3: `https://www.theguardian.com/world/2026/nov/23/russia-war-dead-hidden-toll-ukraine-conflict`. Their embeds are `https://interactive.guim.co.uk/datawrapper/embed/<id>/`, `id` the end of the image's name.
  - ABC, S6: `https://www.abc.net.au/news/2026-12-07/is-australia-heading-for-recession-how-to-know/107424732`.
  - Reuters, S7: `https://www.reuters.com/graphics/USA-ENTERTAINMENT/SUPERHEROES/egpbxqexqpq/`; S8: `https://www.reuters.com/graphics/ANTHROPIC-IPO/CHARTS/jnpwdeanxvw/`; S9 and S10: `https://www.reuters.com/graphics/US-ELECTIONS/GRAPHICS-BLOG/akpelkldzvr/2026-11-06/pac-spending/`; S11: `https://www.reuters.com/graphics/CHINA-ECONOMY/TRADE-OBJECTS/moparrmewva/`.
  - NZZ, S12: `https://www.nzz.ch/visuals/`, "Chinas Exporte brechen Rekorde", `ld.10046983`.
  - Our World in Data, S13: `https://ourworldindata.org/grapher/life-expectancy`, with its table.
  - Pew, S14 to S16: `https://www.pewresearch.org/short-reads/2026/12/17/our-favorite-data-visualizations-of-2026/`.
  - ONS, S17, S18 and the tables: the bulletin "Consumer price inflation, UK: November 2026", `https://www.ons.gov.uk/economy/inflationandpriceindices/bulletins/consumerpriceinflation/latest`.
  - The Pudding, S19: `https://pudding.cool/2026/11/wnba-politics/`.
  - Carbon Charts 1.27.28, S20: `https://charts.carbondesignsystem.com/line`. Cloudscape, S21, S22 and its table: `https://cloudscape.design/examples/react/dashboard.html`.
- **Studies**, each with the first digits of the SHA-256 of the file read.
  - Bartram and Stone, "Whisper, Don't Scream: Grids and Transparency", IEEE TVCG 17 (10), 2011: `1f54b0e96954`.
  - Bartram, Cheung and Stone, "The Effect of Colour and Transparency on the Perception of Overlaid Grids", IEEE TVCG, 2011: `703673974400`.
  - Heer and Bostock, "Crowdsourcing Graphical Perception", CHI 2010: `afb3134793b8`.
  - Stokes and others, "Striking a Balance", IEEE TVCG, 2022, DOI 10.1109/TVCG.2022.3209383: `35fd09576684`.
  - Kim, Setlur and Agrawala, "Towards Understanding How Readers Integrate Charts and Captions", CHI 2021, arXiv 2101.08235: `702adf53f6e8`.
  - Ajani and others, "Declutter and Focus", IEEE TVCG, 2021: `8c06b1387e89`.
  - Kong, Liu and Karahalios, "Frames and Slants in Titles of Visualizations on Controversial Topics", CHI 2018: `4a59ad9f5812`; and "Trust and Recall of Information across Varying Degrees of Title-Visualization Misalignment", CHI 2019: `00f58b19effa`.
  - Lim and others, "How Does Title Framing Influence Pattern Identification in Line Charts?", arXiv 2609.17455v1, 15 September 2026: `736c84a3bd08`.
  - Rahman and others, "Designing Annotations in Visualization", Computer Graphics Forum 45 (3), EuroVis 2026, arXiv 2604.07691: `0d761336db25`.
- **Main**, the Figma file *Personal Brand → Main*, read only, for the brand and not for its type: Brand Foundations `580:3077`, Color Specification `0:1` without the old Brand Book, Visual Exploration `596:4455`, and an image of `618:1344`.
- **The project:** ADRs 0006, 0018 and 0028 to 0032, and the reports they name.
- **Not verified.**
  - Pages behind a wall, not read: those named in the limits; also the style guide of The Economist, the guidelines of Visa, and the site of the BBC.
  - Pages that no longer answer: `brand.design-system.service.gov.uk/data/charts` and `/tables`, and the data visualisation page of Polaris.
  - Borkin and others 2016, on what people remember of a chart: the file was not reachable, so what Kong and others say of it is not repeated here.
  - The published chart code says what a team starts from, not what it ships.
