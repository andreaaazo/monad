<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Brief of the data language of Armorer, 2026-12-23

- Skill: /strategia-definisci
- Commit: `99e9130e4cbc10eb3b131e534ed2f55f326fd2ee` (Monad)

## Summary

- Problem: Monad proves its work with measurements and publishes them as pairs of medians. The reader cannot see what stands behind a median, and nothing says how a result becomes a chart, a table or a line of text.
- Proposition: **in Monad's charts and tables, the reader can check the claim with their own eyes.**
- Idea: **Draw every run, mark what holds.**
- Level: normal: every later skill builds on a brief, and no shipped platform changes.
- Signed off by the user on 2026-12-23.

## The request

As the user gave it: `/strategia-definisci armorer/.ai-docs/reports/research/2026-12-23-landscape-data-visualisation.md`.

The problem behind it: a set of rules for axes and grids is not a language of data. The research says how charts are drawn elsewhere; it does not say what a chart of Monad is for. Monad's evidence is benchmarks. They are tables today: the five pages of `../monados/docs/benchmarks/` say how many samples stand behind their values, and none gives the range. The runs exist: `../monados/benchmarks/results/` keeps three for each value of the disks, three boots, ten waits of the sound card, and three to ten for four measures by cable. Only the reader never sees them. The one signed specimen (`data-*.png` of the colour foundations) writes its values and draws a grid, uses a legend, and shows no repeated measurement. If this brief succeeds, whoever publishes a result of Monad knows which form it takes, and a technical reader can judge it without trusting the author.

| Part of the request | Verdict | Evidence |
| --- | --- | --- |
| The research holds what the brief needs | not on repeated runs: its finding 8 says that the landscape has no model for them | Closed in this run: "Positioning", "Audience and insight", and Monad's own runs in "The idea" |
| Charts and tables are one language | yes (the user decided) | The same reader asks both; finding 10 of the research |
| No chart has both a grid and written values | true of the 22 charts of the research, not of the category: uv and esbuild draw both on their home pages | `data-bench-uv`, `data-bench-esbuild`. The user's rule stands: values, or a grid |
| A claim whose proof is a chart is as tall as its lines of text | user's decision of the same day; it joins this brief | The research, "To decide" |

| Question | Answer of the user, 2026-12-23 |
| --- | --- |
| Which questions must the language show from the start? | comparison between systems; repeated runs; change over time or with load. Not the relation between two measures |
| What does the reader see of a result measured many times? | always the spread as well: the single runs, or their interval |
| Charts and tables in one brief? | together |
| Interactive charts? | still and complete: all is read without touching anything; interaction stays out, and may later only add |
| When does a chart have a grid? | only when its values are not written: one direction, few lines, never neither |
| How tall is a claim whose proof is a chart? | as its lines of text; the chart stands below and never sets the size |

## Audience and insight

People, by Strategic Foundations: technical leads, engineering and hiring managers, "looking for evidence of technical depth, ownership, judgment, execution"; founders and deep-tech teams; developers and researchers. And whoever publishes a result of Monad: today the owner.

Tasks, assumed from the touchpoints: judge whether a difference is real; see how large it is; look up one value; take a number away and quote it. In a page, a README, a PDF, a slide, and on a phone.

Insight: **a chart does not protect its reader from its title. When the two disagree, more people carry away the side of the title than the side of the chart, and most find the whole neutral, because it shows data.**

- What people did. Kong and others, 2019 (100 for each condition), gave charts a title that leaned the other way. Asked for the message, about half recalled only the subject (53% and 47%). Of the others, 34% and 32% gave the side of the title, 14% and 21% that of the chart. Between 72 and 87% called the information neutral. In their study of 2018 (104 people), 65% of the main messages people gave, 136 answers, held what the title said.
- What speaks against it. The flatter the contradiction, the more people went by the chart (Kong, 2019). When a caption names something that does not stand out, readers rely on the drawing (Kim and others, 2021).
- **Assumed:** that it holds for technical readers and for benchmarks. Those studies asked the public, on political subjects and simple lines. The study that would tell is the task test of the type brief, with one chart whose title is wrong; the user has put off every study with people.

A second fact, on the form: **one bar can come from very different runs.** Weissgerber and others, 2015, draw four sets of data that give the same bar (`data-weissgerber-1`); of 703 papers they read, 85.6% used a bar chart and 13.4% showed single points. People also judge a value inside a bar likelier than one just as far outside it (Newman and Scholl, 2012).

What follows. A better drawing alone does not save the reader, since the title wins more often. So the claim itself is bound: it says only what a stated rule lets it say. And the runs are in view, so that whoever looks can check it.

## Positioning

- For: technical readers who judge a result by how it was measured.
- Frame of reference: the benchmarks of engineering projects, and the figures of scientific journals.
- Point of difference: the claim, its rule and the runs behind it are in one view, at reading size.
- Reason to believe: on one page Monad already refuses a claim its runs do not carry. In `../monados/docs/benchmarks/disks.md` "a difference is shown only when it is at least 10% and the 3 runs of a layout are all better or all worse than those of the other"; otherwise the cell reads "not clear", as in 26 of its 72 comparisons. The network page does not yet: it is the case this language must fix ("The idea").

Seen on 2026-12-23, each in the view that shows the result:

| Page | Says a claim | Shows the spread | Says how many runs | Image |
| --- | --- | --- | --- | --- |
| uv | "An extremely fast Python package and project manager" | no | no | `data-bench-uv` |
| esbuild | "An extremely fast bundler for the web" | no | no; its FAQ says the best of three | `data-bench-esbuild` |
| Bun, its first card | "Bun is a fast JavaScript runtime" | no | "medians"; the notes of later charts give the number, "medians of 11" or "the largest of 3 to 5 runs" | `data-bench-bun` |
| Polars | the figure 3.9 s, large, over four others | no | no | `data-bench-polars` |
| js-framework-benchmark | no | a 95% interval, in the cells | no | `data-bench-jsfb` |
| hyperfine, exported table | "9.8x faster" in a cell | ± in the cells | no | `data-bench-hyperfine` |
| benchstat | no; "~" where no difference was found | ± in the cells | "n=10" | `data-bench-benchstat` |
| Criterion.rs | no | every sample, drawn | on an axis | `data-bench-criterion` |
| Nature, the AlphaFold paper | "AlphaFold produces highly accurate structures" | 95% interval, drawn | "n = 87 protein domains", in the legend | `type-nature-page` |
| Monad, today | no | no; "not clear" in words, on the page of the disks | in the text | `../monados/docs/benchmarks/` |
| Monad, proposed | yes, with its rule; or "not clear" | yes, drawn or written | yes | |

Reading: who sells says it loud, and at best counts the runs; who measures shows the spread and seldom says what it means. Only the journal does both, in small type and in the words of its field. Nine pages chosen by the author are not the category.

## Platform of the brand

Unchanged (ADR 0005). What each trait asks of data:

- **Ambitious, not status-seeking**: the comparison is with the strongest alternative, never the weakest.
- **Precise, not inflexible**: one precision in a column, a unit that never leaves its number.
- **Curious, not trend-driven**: a form is chosen because it answers the question, never because it is new.
- **Serious, not closed**: no symbol without its word: "not clear", never "~".
- **Confident, not boastful**: a result against Monad is drawn like the others.

Voice: "Evidence over decoration: Use real data, code and measurements to support technical claims. Keep abstract imagery distinct from charts and diagrams" (Strategic Foundations).

## Architecture of the brand

One brand over all (ADR 0005). Every product draws data with the same roles; none has a chart style or a series colour of its own.

| Context | What it asks of data |
| --- | --- |
| Brand | at most one result in a view, with its spread at least in words |
| Evidence | the whole of the language; where contexts disagree, it wins (the user decided) |
| Product | the same forms, smaller and fewer; no dashboard is designed here |

## The idea

**Draw every run, mark what holds.**

- Fact: in the main artwork the field and the initials are the same lines. "Parallel lines shape both the monogram and the open field" (`596:3077`). Nothing is laid on them and none is taken away; the light falls only where they gather.
- Reading: in a measurement the runs are the lines. A bar of a median is something else, laid over them, and it hides them. The result is what the runs do together, and it earns its mark.
- Form, as direction: the runs are drawn alike and plain, all of them. The claim and the violet node come only when the result holds. The space between two groups is left to be seen: it is the size of the difference, never the verdict. The same in words: a table and a sentence give the range and the number of runs beside the value.
- "Run": one execution of the measurement. "Spread": how far the runs of one thing lie from each other. "Holds": passes a rule that is written beside the result, as that of the disks page. "Mark": the node and its leader, on what the claim names.
- The violet: at most one node in a view (ADR 0005), on the result the claim names, when it holds, whether Monad wins or loses. "Not clear" has its words and no node. In a table the other rows say their difference in figures alone.
- With its fellows: "Hold the field, light the crest" (colour) and "Nothing sinks, one thing rises" (type).
- What the routes vary: the shape of a run; how many runs become a drawn distribution; where the claim meets the runs; how a trend shows the runs of each point; how a row of a table holds a range; how all of it turns on a phone.
- The swap test: the line would suit any honest laboratory, and loses there. Its chain is Monad's, from the artwork and from a rule Monad already follows.

Tried on what Monad has published, in `../monados/benchmarks/results/`, the last entry of 2026-12-17 for the disks:

| Case | The runs | The page today | By the idea |
| --- | --- | --- | --- |
| Apart, a win | "CPU without AES", large file, read: 392 to 395 against 1225 to 1364 MiB/s, 3 runs each | the two medians and the difference | two groups far apart; the claim and its node |
| Apart, a loss | "Desktop", programs, written: 484 to 564 against 346 to 358 MiB/s | "−34%" | the same form, the same size, the node too |
| Mixed | "Desktop", large file, written: 550 to 608 against 334 to 644 MiB/s | "not clear" | the runs one over the other; "not clear"; no node |
| The eye and the rule disagree | "SATA SSD", 4 KiB read: 212 to 214 against 198 to 200 µs | "not clear" | the runs apart; "not clear: less than 10%"; no node. The reader sees both, and may judge otherwise |
| Two outcomes | network, silence while moving, `fast`: 26 results from 14 to 23 December, 13 between 139 and 146 ms and 13 between 232 and 264 | its history calls it "better" 7 times and "worse" 7 times | two bands of points; the claim is that there are two outcomes |
| One run | memory: "Each value is of one run" | the value | one mark, and the words "one run" |

The fifth case is the reason for the idea: no median, no bar and no error bar shows it, and Monad's own page reports it fourteen times without seeing it. Each of its results is itself a median of 3 moves, kept as one number, on machines that differ.

| Alternative | True on the six cases | Organizes the form | Why it lost |
| --- | --- | --- | --- |
| "The gap draws the result": the space between the groups is the verdict; the idea of the first draft | no: in 4 of the 26 "not clear" rows the runs stand apart, and more runs close the gap by themselves (two groups 3 standard deviations apart stay separate 89 times in 100 with 3 runs, 5 with 30) | space, axes, tables; it forbids the grid that the user's rule asks | false on Monad's own data. Kept: the space is the size of the difference |
| "The number is where the eye is" | yes | labels only | a rule of labelling: principle 2 |
| "Nothing you cannot read back" | yes | axes and grid | a check, not an idea: criterion 5 |

## Principles of the product

1. **Every run over one clean number.** Settles: a tidy bar of a median against dots that do not line up. A result measured many times shows its spread: drawn in a chart, written as a range in a table or a claim. It costs room, and keeping each run where it is not kept yet. A value that cannot vary, such as a count of bytes, is one mark and says so; so does a result with one run, or whose runs were not kept. (The spread is the user's decision. Hoefler and Belli, 2015, rule 12, allow it to be only stated when it is always small: better for a crowded chart, not taken.)
2. **Words on the data over scaffolding around it.** Settles: a legend, a grid or an axis title added because the tool has them. Names and values are written on their marks. When the values do not fit, a grid in one direction with few lines takes their place (the user decided). A legend comes only when a name has no room.
3. **True distance over a closer look.** Settles: a gain of 3% that nobody sees from zero. A comparison starts at zero. If the difference is then too small to see, it is small, and the number says how much. A closer look, when needed, is a second drawing: each run as its distance, in per cent, from the median of the first group, whose zero is "no difference". A trend may leave zero, and says so in words. (Correll, Bertini and Franconeri, 2020, found that a cut axis enlarges the effect in bars and lines alike, even when the drawing shows the cut; they tested no words, and they ask for a scale that fits the effect, not for zero always. Zero here is a choice, for benchmarks, whose zero has a meaning.)
4. **"Not clear" over a win on every line.** Settles: the row where the runs mix, and the row where Monad loses. The rule is written beside the result. A win, a loss and "not clear" have the same size, weight and place; the violet follows the rule, never the winner.
5. **One form in the text over a chart and its table side by side.** Settles: a page that shows everything twice. A chart when the reader asks "is it so, and by how much?"; a table when they come for one value among many; a sentence for one or two values. The other form is one step away, for whoever needs it.

## Accessibility target

The pins of ADR 0006 and ADR 0031: WCAG 3, Editor's Draft of 9 December 2026, still the current one on 2026-12-23; APCA, `apca-w3` 0.1.9; ARC Gold, Public Beta Draft of 12 March 2023; graphical objects at Lc 45 or more. The licence was settled by the user in ADR 0006.

What the draft asks of a chart and a table, and the value this brief gives:

| Requirement of WCAG 3 | Its state | Value here |
| --- | --- | --- |
| Hue not relied on | core, developing | a series is told by its name on the mark, a result by its words; the chart says the same in grey |
| Graphical object contrast sufficient | core, developing | Lc 45 for each mark, as drawn. So no mark fades: the dark series falls under 45 at 90% opacity (41.9), the light one at 50% (44.1). Runs that overlap are set side by side; where the series of a trend would cover each other, each has its own small chart, on one scale. Forms made of transparency, such as gradient plots, are out |
| Image alternatives available, and equivalent | core, developing | a short text with the claim, the unit and the number of runs; the data as a table on the page, or one step away |
| Relationships detectable | developing | a table is a table in the markup, its headers tied to their cells; tagged in a PDF |
| Layout reflow supported | supplemental, developing | one column at 320 px. The draft lets a table scroll sideways; here it is laid out again, since all is read without touching (the user decided) |
| Data visualizations: help to understand them | exploratory; its editors may remove it | each form that is not a bar, a line or a table says in one line how it is read |

Text in a chart has the sizes of ADR 0031: 18 px, 12 pt in A4.

## Success criteria

Checked at each `/direzione-critica` of data work and at the sign-off of `/sistema-progetta`, on the six cases of "The idea" and on the trend and the table of "Deliverables".

1. **The runs speak**: a critic with an empty context gets the render with its title, claim, verdict, written values and node covered, and is asked "what does this show?". It says which is lower or higher, and whether the runs stand apart, mix, or fall in two groups. Right on the five cases with more than one run.
2. **A wrong title is caught**: another critic gets the whole render, its title changed to say the opposite, and the same question, with no word that a title may be wrong. Its answer follows the runs, or says that the two disagree.
3. **Every run is there**: marks as many as the runs stated, or each mark stands for the same stated number of runs. In a table or a sentence, the range and the number of runs. Results measured more than once with no spread: 0.
4. **The mark follows the rule**: each comparison states its rule. Nodes on a result that fails it: 0; nodes in a view: one at most. Win, loss and "not clear": the same size, weight and place in the source.
5. **Values or a grid**: charts with both, 0; with neither, 0. A grid has one direction and at most five lines, and from it the critic reads three values, each within half a step.
6. **True distance**: in a comparison the lengths from zero have the ratio of the values, within 1 px. Scales that leave zero without saying so: 0. A difference under 3 px at the size of use is given in figures.
7. **Data first**: in grey, the critic names the data before the grid; data lines are at least 1.5 times as thick. Legends where a name had room: 0. Series in one plot: four at most.
8. **A trend keeps its runs**: each point shows them, or the chart says "one run". Marks of one series hidden by another: 0.
9. **A table is read whole**: each column has one unit and one precision, its figures aligned; at 320 px each value, its range and its difference are read without scrolling sideways.
10. **The claim has the size of its lines**: over a chart its height is that of its two, three or four lines, within 1 px, and the chart stands below.
11. **The right form**: a critic given the content alone, with principle 5, names the same form as the page. Results shown twice in the text: 0.
12. **On each medium**: at 390 and 320 px the plot keeps at least two thirds of the column of text; in A4, on screen and printed in grey, on a slide seen at 1280 px and on a cover seen at 390, text has its minimum size. In a README every word of the image is also in the text beside it.
13. **The target holds**: each value of "Accessibility target", in light and in dark.
14. Later, when the user allows studies with people: the task test.

Five lines, 3 px and two thirds are the agency's numbers. One-direction grids of the research have 3 to 9 lines, 6 in the middle; Armorer's is stronger than all of them in light, and than all but one in dark. Today's usual labels would leave the plot 43% of the column.

## Level references

Kept in `~/.local/share/armorer/references/` (the user decided), each with its origin, date and SHA-256; seen on 2026-12-23.

| Medium | Ordinary | Good | Excellent | Where the jump lies |
| --- | --- | --- | --- | --- |
| A comparison | `data-bench-uv`: bars, values and grid; no runs | `data-guardian-g7mmN`: the title states the finding, one bar in colour, values and no grid; its limits are small and pale | missing | from a boast beside bars, to a claim one can see, to a claim one can doubt |
| Repeated runs | `data-bench-jsfb`: an interval in tiny figures | `data-bench-criterion`: every sample drawn; a legend, two scales and no result | `data-weissgerber-1`: the runs alone, and one sees at once that the bar said too much; its finish is plain | from a number, to all the runs, to runs that answer |
| A trend | `data-carbon-line`: a legend, two grids, a turned axis title | `data-owid-life`: names on the lines | `type-deck-boe`: a claim, names on the lines, a base line | from the tool's default to lines that name themselves |
| A table | `data-owid-table` | `data-ons-table`: a strong header, quiet rows | `govuk-table`: at the size of the text, unit in the cell | from rows to a value found at once |
| On a phone | `data-owid-390`: labels of 10.5 px, half the width to names | `data-guardian-nfyo5-390`: values inside the plot, fewer dates | missing | from a chart made small to a chart drawn again |
| A figure in A4 | `type-arxiv-page` | missing | `type-nature-page`: claim, interval and n in the legend; its size is not taken | from a legend that labels to one that proves |
| A slide | `type-deck-evans`: a legend apart, a small note | `type-deck-boe` | missing | |
| A cover | `data-bench-polars`: one figure, alone | `type-cover-vercel-kernel`: a claim and the lines that show it, values on the ends | missing | from a figure to a figure with its proof |

The owner's own reference for evidence, `type-owner-evidence` (`618:1344`), writes values at the end of its bars and has no grid. What is missing is found before the first crit of that medium.

## Mandatories

- Colour (ADR 0018, not reopened): the grid at the full value of `border.structure`, Flux Blue in light and its lighter step in dark, at 1 px; `color.data.series` for one series, `series.1` to `.4` for up to four; one violet node, with its elbow leader. The grid is stronger than the faintest series, so data wins by weight.
- Type (ADRs 0029 to 0032, not reopened): Inter for names and measured values, Barlow for the claim, tabular figures; 18 px; the claim as tall as its two, three or four lines.
- The two rules of 2026-12-23: the claim over a chart takes the height of its lines of text; a grid only without written values.
- Never a made-up number: every render uses real runs, with their origin.
- Desk research only (the user decided).

What is supported is as the colour and type languages have it: Chromium 159; A4 on screen and printed; slides of 1920 × 1080; covers of 1200 × 630; 320, 390 and 1440 px; scale 1 and 2; light and dark, Brand dark; one density; English; sRGB. One addition: in a README on GitHub a result is text or a table. A chart may join it as one image, light and dark, composed for the narrowest column and shown at its own width, never scaled; its words are all in the text too, since words that must be read are never only in an image.

## Deliverables and sign-offs

1. This brief: signed by the user; its ADR.
2. `/direzione-esplora`: three routes, each from its own lever, on one same content, all of it Monad's: the six cases of "The idea"; as a trend, the 26 results of the network for its three settings; as a table, the 15 rows of "Desktop, NVMe" with their runs. On computer and phone, in light and dark; then an A4 page, a slide, a cover and a README image. The user chooses one: ADR. No published measure of Monad has four series over time: a trend of four waits for the foundations, with open data named by its origin.
3. `/sistema-progetta`: the data foundations: forms and when to use each, weights, sizes and spacing of marks, the narrow view, tables, text alternatives, as tokens and rules. After the type foundations, whose sizes and line it uses. The chart specimens of the colour foundations are drawn again. Signed: ADR.
4. `/direzione-critica` on the foundations, before any build.

## Non-goals

- The monados shell and any one application (the user decided). Its benchmark results are read here as real content. Changing those pages, keeping the runs of the Wi-Fi and memory measures, and looking into the two outcomes of `fast`, is work of its own.
- Interaction, dashboards, live data (the user decided).
- Scatter plots, maps, parts of a whole, diagrams of systems: each waits for a result that needs it.
- Which rule decides that a result holds: each page chooses and states its own; the language shows the runs, the rule and the verdict.
- A chart library or a tool.

## To decide

| Question | Recommendation | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| The idea: "Draw every run, mark what holds", or "The gap draws the result", corrected so that the written rule gives the verdict | the first: it holds on the six cases; its line alone would suit any honest laboratory. The second is nearer to the artwork, but meets the grid and says little of trends | the first |
| Principle 3: does a comparison always start at zero, even when the difference can hardly be seen? | always, with a second drawing for the closer look; the other choice lets a comparison leave zero when it says so | always from zero |
| Principle 4: do a loss and "not clear" have the size, weight and place of a win? | yes, and the violet follows the rule; the other choice keeps the violet for what favours Monad | yes, the same |
| Sign-off of the brief | sign | signed |

Proposals of `.ai-docs/skills/learning.md`, both for `.claude/skills/strategia-definisci/SKILL.md`, "Role and bar":

| Proposal | Fault it would have caught | Answer of the user |
| --- | --- | --- |
| "- Tried on the real thing: before the critic, the idea, each principle and each criterion are applied to real content of the project, one case that suits them, one that does not and one that goes against the owner; where a case breaks them, they change." | Findings 1, 2, 3, 4, 6, 10 and 12: the first idea was false on the runs Monad had already published | add it |
| "- An insight at its true size: beside it stand the numbers of its study, its largest group and what speaks against it, and its words claim no more than they do." | Finding 5, and finding 1 of the brief of the type language: an insight stronger than its study, twice. The next rung of the ladder, a seeded brief in `.ai-docs/evals/`, was offered too | add it |

## Independent critique

- Level: normal, because a brief is built on by every later skill and changes no shipped platform.
- Critic: `.claude/agents/critic.md`.
- Count: 17 findings: 17 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 202,888 tokens, 3 minutes.

### Brief

The draft it names was a scratch file, the first version of this report, whose idea was "The gap draws the result".

~~~~markdown
You judge the draft of a creative brief before its owner signs it. The project is Armorer, the design system of Monad, in `/home/andreaaazo/Dev/monad/.claude/worktrees/data-language/armorer` (a git worktree). Paths below that start with `.ai-docs/` or `.claude/` are under that folder.

## The work

The draft: `/home/andreaaazo/.claude/jobs/accb9954/tmp/brief/draft-critic.md`. Read it whole. It is a brief, not a report on the implementation: nothing is built yet. The sections "Independent critique" and "Sources", and the answers in "To decide", are written after you.

## The request, word for word

`/strategia-definisci armorer/.ai-docs/reports/research/2026-12-23-landscape-data-visualisation.md`

The research it names was asked for with these words, and its limits still hold: "landscape visualizzazione dei dati nei design system e nelle testate migliori: assi, griglie, etichette, annotazioni, tabelle, spessori, gerarchia tra affermazione e prova. Solo fondamenta universali di Armorer, a servizio del prossimo brief: la shell di monadOS e ogni singola applicazione restano fuori. Già decisi, non riaprirli: i colori (ADR 0018), le famiglie Barlow, Inter, Literata e JetBrains Mono (ADR 0028 e 0029), il brief e la rotta della tipografia (ADR 0030, 0031 e 0032). Del lavoro passato vale solo quello che sta nel repo: non leggere vecchie sessioni né ~/.cache/armorer-research."

## What the user decided (2026-12-23), not to be judged as defects

- The language shows from the start: comparison between systems, repeated runs, change over time or with load. Not the relation between two measures.
- A result measured many times always shows its spread as well: the single runs or their interval. Whoever measures must keep every run; old results are measured again or declared without spread.
- Charts and tables are in one brief, with a rule for when to use which.
- Charts are still and complete: everything is read without touching; interaction is out of this brief and may only add.
- A grid only when the values are not written; never neither.
- The claim over a chart is as tall as its lines of text; the chart never sets the size.
- Desk research only: no studies with people for now.

## The bar

Read each whole before you judge: `.ai-docs/principles.md`; `.ai-docs/agency.md`; `.ai-docs/crit.md`; the skill `.claude/skills/strategia-definisci/SKILL.md` (its "Role and bar" and the order of its report); the ADRs in force of the area `design`, by the register `.ai-docs/decisions/README.md` (for this brief above all 0005, 0006, 0007, 0018, 0030, 0031, 0032). For context: `.ai-docs/topics/design.md`, the research report named above, and the signed brief of the type language `.ai-docs/reports/briefs/2026-12-23-type-language.md`.

## The evidence

- Texts of the sources, already downloaded: `/home/andreaaazo/.claude/jobs/accb9954/tmp/brief/src/` (weiss, correll, correllzero, newman, hoefler, georges, sigcheck, wcag3, w3cimg, hyperfine, criterion, uvbench). Kong 2018 and 2019 and Kim 2021 are cited in the research report and the type brief.
- Texts of the benchmark pages: `/home/andreaaazo/.claude/jobs/accb9954/tmp/dv/out/data-bench-*.txt` (the forty runs of benchstat are in `data-bench-benchstat.txt`).
- Images: `~/.local/share/armorer/references/`, each PNG with a TXT of its origin. You can open them with Read.
- Monad's published results: `monados/docs/benchmarks/` at the root of the worktree.
- Script for APCA: `/home/andreaaazo/.claude/jobs/accb9954/tmp/dv/apca/al.mjs`, run with `node` from its folder.

## The question

Does the brief hold? Is the insight true and not obvious; is the proposition single; is each principle a real trade-off that settles a dispute; is each success criterion observable, and does each term the idea and the principles define, and each medium in the mandatories, have the criterion that would fail it; do the idea, the principles and the criteria agree with each other, with the accessibility target and with the ADRs in force; is each fact and number in the draft what its source says; does the brief ask what was asked, no less and no more? Steelman the runner-up idea ("Every run is drawn, one result is marked").

## Limits

- Read only: write nothing in the working tree; scratch files only under `/home/andreaaazo/.claude/jobs/accb9954/tmp/critic/`.
- No WebFetch and no long test. Do not open Figma. Do not read `assets/`, old sessions, or `~/.cache/armorer-research`.
- If you must fetch a source, use a generic client name, and never send the name of the user or of the project.

Return the shape your definition asks for, in English, the most serious first.
~~~~

### Reply

- Given: the draft brief, the bar, the ADRs, the research report, the type brief, the downloaded sources, the level references and Monad's benchmark pages. Not given: Figma (not opened) and the draft's empty sections. The draft presses its own case for the idea in "To decide"; I set that aside. No file of the repo was changed. My scratch files are in `/home/andreaaazo/.claude/jobs/accb9954/tmp/critic/`.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

**Answer: not ready to sign.** The proposition is single and the subject is right. The idea as defined is false on Monad's own data, and it conflicts with the user's grid rule. The brief also says the runs must be found elsewhere, while they are already committed in the repo.

"Draft" is `/home/andreaaazo/.claude/jobs/accb9954/tmp/brief/draft-critic.md`. Other paths are relative to `/home/andreaaazo/Dev/monad/.claude/worktrees/data-language/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The gap is not the verdict.** The draft says "If the groups mix, there is no gap, and there is no result", and the violet node "marks a gap that holds". Both directions fail. (a) Gap, but no result: in the current disks benchmark, 4 of the 26 "not clear" cells have runs that stand fully apart; they fail only the 10% threshold. (b) Mix, but a result: ranges widen as runs are added, so measuring more erases the gap. That punishes principle 1. (c) The non-goal "the page states its rule, the language draws the verdict" lets a page use a rule the drawing contradicts. Criterion 1 ("whether it holds") then fails on honest charts. Fix: the space shows the size of a difference; the stated rule decides whether it holds; the brief says what is drawn when the two disagree. | blocking | Draft 110–112, 203. `monados/benchmarks/results/disks.jsonl`, last entry: SATA "Game, written" 182.1–185.2 against 178.9–181.0; SATA "4 KiB read" 212–214 against 197.6–199.7; HDD "Large file, read" 201.8–204 against 196.6–200; no-AES "4 KiB random writes" 3481–3526 against 3858–3917. All four read "not clear" in `disks.md`. Rule: `monados/benchmarks/history.py:100-107`. Simulated normal data, true shift of 3 standard deviations: ranges stay apart in 89% of cases at n=3, 47% at n=10, 4% at n=30. Exact rank test with one run crossing, n=10 each: p = 0.00002. The draft's own "excellent" image, `data-weissgerber-1`, has overlapping groups in every panel, with t-test p from 0.026 | reproduced | A definition of "gap" that gives the published verdict on all 72 disk rows and does not depend on the number of runs |
| 2 | **The idea forbids what the user's rule requires.** The gap must be "empty, with no grid, label or legend in it", and criterion 4 says "In the gap there is nothing but the claim's own mark". The user decided that a chart without written values has a grid. A one-direction grid crosses the value axis, so its lines fall in the gap. A value or name written at the end of a mark also sits there (principle 2). A trend of four series, where values cannot all be written, breaks criterion 4 by construction. | blocking | Draft 110, 125, 154, against 38 and 185 | verified | A render of a four-series trend with a grid that passes criterion 4 as written |
| 3 | **The runs already exist, and the brief does not know it.** `monados/benchmarks/results/*.jsonl` is committed and keeps single runs: 3 per layout for all 72 disk rows, 3 boots, 10 audio waits, 3 to 10 on several cable measures. The draft calls keeping every run a cost and a separate work, and sends the routes to benchstat's documentation because those cases "exist and are public". That is a before/after of another project, not a comparison between systems, which is the first question the user chose. Monad's file holds all three test cases. Apart: no-AES "Large file, read", 392–395 against 1225–1364. Mixed: Desktop "Large file, written", 550–608 against 334–644. A loss: Desktop "Programs, written", 484–564 against 346–358. Some measures are truly not kept: the Wi-Fi medians are stored as one number. | important | Draft 23, 124, 194, 200; the files named, read with a script; `git ls-files benchmarks/results` lists all five | reproduced | Evidence that the user excluded these files |
| 4 | **The loss case has no content.** Criteria 1 and 8 are judged on "a result against us", but deliverable 2 lists only: apart, mixed, a trend, a table. Benchstat has no "us". The mandatory "every render uses real, published runs" also applies to the four-series trend and the ten-row table, and no source with runs is named for either. | important | Draft 149, 151, 158, 186, 194 | verified | A named real source for each of the five contents |
| 5 | **The insight is stated more strongly than its source, and the remedy does not follow from it.** "People carry away what the title says" is not what Kong 2019 found. The largest group recalled only the topic: 53% and 47%. The title was recalled by 34% and 32%, the chart by 14% and 21%. When title and chart flatly contradicted, people relied more on the chart than in the milder condition. The 65% of 2018 is the share of answers on the perceived main message (N=136) that reflected the title's material. The draft then concludes "the drawing should be able to contradict the title". The same study shows that a contradicting drawing still loses to the title, 41 to 64. The evidence supports principle 4, a title that cannot overclaim, more than it supports the idea. | important | Draft 47–55; `/home/andreaaazo/.claude/jobs/accb9954/tmp/dv/papers/misalign.txt:456-487, 531-545`; `kong.txt:905-908` in the same folder | verified | A passage where most participants recalled the title's message |
| 6 | **"Not clear" cannot both have the same form and lack the violet.** Principle 4 and "To decide" ask for the same "form, size and place" as a win. The idea says "'Not clear' has no violet". Criterion 8 drops "form" and checks only size, weight and place, so the contradiction passes unseen. A loss whose gap holds would take the violet; the brief does not say so. A table with several clear rows would want several nodes, against the one node per view of ADR 0005. | important | Draft 112, 127, 158, 211; `armorer/.ai-docs/topics/colour.md`, "One node per view" | verified | One sentence in the draft that settles the node for win, loss, not clear and tables |
| 7 | **Criteria 1 and 2 can pass for the wrong reason.** Only the title and claim are covered. The written values, the words "not clear" and the violet node remain, and the node by definition says "holds". The critic can read the answer instead of seeing it. Criterion 2 asks whether a title is false, which cues the check that the insight says readers do not make. Fix: cover the node, the verdict and the numbers in criterion 1; in criterion 2 ask "what does this show?" and do not say the title may be wrong. | important | Draft 112, 151–152 | verified | A protocol in the draft that covers them |
| 8 | **Terms and media without the criterion that would fail them.** The skill asks for full cover. Missing: the gap of a trend and of a table (all three test cases are comparisons); a claim as tall as its lines; the grid's "one direction, few lines"; one violet node; "data wins by weight", though weights were in the request; tables (alignment, unit, one precision per column); the README image; A4 as printed. "Drawn as a distribution" in criterion 3 is undefined, so any blob passes. | important | Draft 110, 125, 151–161, 183–189; `armorer/.claude/skills/strategia-definisci/SKILL.md`, "Full cover" | verified | The criterion for each |
| 9 | **The README image, as written, conflicts with the bar.** It is one image in light and dark. Scaled to a phone column, its 18 px text falls under the minimum of ADR 0031: a drawing 800 px wide shown at 358 gives 8 px. `craft.md` says "words that must be read are text, never part of an image" and an image is "never only scaled". The draft adds this medium without naming the conflict, a phone answer or a level reference. | important | Draft 189; `armorer/.ai-docs/craft.md`, "Images"; ADR 0031 | verified for the texts; the size is arithmetic | A narrow version shown to work on GitHub, or an exception signed by the user |
| 10 | **Zero, runs and the small difference are not reconciled.** From zero, at the phone width of criterion 10 (about 239 px), the gap of SATA "Game, written" is 1.4 px, under the width of any dot. Runs that stand apart then look mixed, and criterion 1 fails. The escape is to "draw the difference on a scale of its own", but unpaired runs have no difference per run. That chart cannot show "every run", which principle 1 asks. It needs an interval of the difference, and the brief does not say so. | important | Draft 124, 126, 151, 153; values from `disks.jsonl` | reproduced (arithmetic) | A stated form for the difference scale that meets principle 1 |
| 11 | **The spread of a trend has no answer.** The user wants the spread always, and change over time from the start. Transparency is ruled out, so overlapping bands are closed. Up to four series are allowed. The draft never says how a repeated trend shows its spread, nor lists it among what the routes vary. | important | Draft 34–35, 110, 113, 139 | verified | A line that names it as a question for the routes |
| 12 | **The reason to believe holds on one page of five.** `disks.md` refuses unclear claims. `network.md` does the opposite in its history: "Silence while moving…", `fast`, flips between about 143 and 260 ms and is labelled "better" or "worse" 14 times, on medians of 3 moves stored as one value. Say "on the page of the disks", and name the network page as the case this language must fix. It is the strongest argument for the brief. | important | Draft 62; `monados/docs/benchmarks/network.md:83-292`; `network.jsonl` (one sample) | reproduced | Those labels resting on kept, separated runs |
| 13 | **"Still and complete" is weakened by the brief itself.** A table "may scroll on its own axis" at 320 px, so some columns are read only by touching. The WCAG exemption does not cancel the user's "all is read without touching anything". Either the narrow table is laid out again, or the user is asked. | important | Draft 37, 142 | verified | The user's yes to scrolling |
| 14 | **A wrong colour fact in the mandatories.** "The grid in full Flux Blue" is true in light only. In dark, structure takes `chromatic.274.72`, Flux lifted to L 0.72. | important | Draft 183; `armorer/.ai-docs/topics/colour.md`, "A brand colour is aliased only where…" | verified | A later ADR |
| 15 | **Principle 3 cites Correll for more than it tested, and leaves out what goes against it.** The study tested visual cues in bar charts, a broken axis and a gradient, not words; the claim about words is an inference. It also found that truncation inflates lines as much as bars, and it rejects a universal zero rule. So "a trend may leave zero" is the exception its evidence does not support, and "always zero" is not its advice. Keep both choices, but say so to the user, who is asked to approve this principle. | important | Draft 126, 212; `/home/andreaaazo/.claude/jobs/accb9954/tmp/brief/src/correllzero.txt`, abstract, discussion, limitations | verified | A passage that tests a written warning |
| 16 | **Principle 5 is a use rule, not a trade-off, and criterion 9 cannot fail.** "A chart to judge, a table to look up" is not "this over that". In criterion 9 the author writes the reader's question and then matches the form to it. Fix: "One form in the text over a chart and its table side by side", and let the critic name the question from the content alone. | minor | Draft 128, 159 | verified | A case criterion 9 would reject |
| 17 | **The Bun row picks one view.** "'medians', with no number" is right for the first card. The same page says "medians of 3 to 5", "medians of 11" and "the largest of 3 to 5 runs" beside other charts. The reading "who sells… hides the runs" is unfair to it. | minor | Draft 70, 80; `/home/andreaaazo/.claude/jobs/accb9954/tmp/dv/out/data-bench-bun.txt:97,159,192,223` | verified | – |

- **Runner-up: "Every run is drawn, one result is marked".**
  - It is true whatever the data do: runs apart, mixed, many or few, comparison or trend. It makes no statistical promise, so finding 1 does not touch it. It leaves the verdict to the stated rule, where the non-goals already put it.
  - It is what the user decided (the spread always shown), it matches the one violet node of ADR 0005, and a stranger can check it by counting. It conflicts with neither a grid nor a label.
  - The draft rejects it because "a mark can be put on anything". That is equally true of a title, and one clause cures it: the mark appears only when the stated rule holds.
  - Its real weaknesses are that it says little of space, axes and tables, and that it is less Monad's own.
  - The gap can survive as its form: "Every run is drawn; the space between them is the result's size." If the gap stays as the idea, it must stop being the verdict.
- **Right as it is:**
  - The proposition is single and follows from the type brief.
  - The user's answers are reported faithfully, and the scope (no shell, no application, no interaction) is kept.
  - Weissgerber (703 papers, 85.6%, 13.4%), Newman and Scholl, and Hoefler and Belli's rule 12 say what the draft says.
  - Benchstat's ranges are exact: 1.705–1.774 and 1.411–1.447; 3.058–3.207 and 3.059–3.186.
  - The APCA values rerun the same: 41.9 dark at 90%, 44.1 light at 50%.
  - The WCAG 3 statuses match the text, including the editors' note on data visualizations and the table exemption.
  - The five pages do not print a range, and the memory page does say one run.
  - The uv, esbuild, Polars, hyperfine, js-framework-benchmark, Criterion.rs and Nature rows match their images or texts.
  - Principles 1, 2 and 4 are real trade-offs that settle a dispute.
  - The insight's transfer to technical readers is honestly marked assumed.
  - Naming missing level references is better than filling them.

### Verdicts

"One contract", "Full cover" and "Evidence before opinion" are lines of `.claude/skills/strategia-definisci/SKILL.md`.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | `disks.jsonl` counted again with the rule of `history.py`: 72 comparisons, 46 clear, 22 mixed, 4 apart and yet "not clear", the four the critic names. The simulation run again, 20,000 trials: 89%, 49% and 5% at 3, 10 and 30 runs. The idea is changed to the runner-up, and tried on six real cases | bar: "Tried on the real thing", in "To decide" |
| 2 | Accepted | A grid in one direction crosses the axis of the values. The demand for an empty space is gone; criterion 5 checks the grid | held: `.claude/skills/strategia-definisci/SKILL.md`, "One contract" |
| 3 | Accepted | `git ls-files` lists five result files; the runs are as the critic read them. The routes work on them, not on `benchstat` | bar: "Tried on the real thing" |
| 4 | Accepted | Each content of deliverable 2 now has its source, the loss included. No measure of Monad has four series over time, and the brief says so | bar: "Tried on the real thing" |
| 5 | Accepted | The paper of 2019, Table 1: 105, 68 and 27 answers in one condition, 93, 64 and 41 in the other. The insight has these numbers, and what follows from it is now the rule that binds the claim, then the runs in view | bar: "An insight at its true size", in "To decide" |
| 6 | Accepted | `.ai-docs/topics/colour.md`, "One node per view". "The violet", in "The idea", settles win, loss, "not clear" and tables | held: `.claude/skills/strategia-definisci/SKILL.md`, "One contract" |
| 7 | Accepted | Criterion 1 covers the verdict, the values and the node; criterion 2 does not say that a title may be wrong | work: a test that showed its answer |
| 8 | Accepted | Criteria 3 to 12 cover the trend, the table, the claim, the grid, the node, the weights, a distribution whose marks can be counted, the README and the print | held: `.claude/skills/strategia-definisci/SKILL.md`, "Full cover" |
| 9 | Accepted | `.ai-docs/craft.md`, "Images", reads as the critic says. The image is composed for the narrowest column, never scaled, and its words are in the text too | held: `.claude/skills/strategia-definisci/SKILL.md`, "One contract" |
| 10 | Accepted | 1.1 MiB/s on 185, over 239 px, is 1.4 px. The closer look is each run as its distance from the median of the first group, so every run stays | bar: "Tried on the real thing" |
| 11 | Accepted | Criterion 8, a line of "Accessibility target" and a question for the routes answer it | held: `.claude/skills/strategia-definisci/SKILL.md`, "Full cover" |
| 12 | Accepted | `network.md` has 14 rows on that measure, 7 "better" and 7 "worse"; the 26 results fall in two groups of 13. It became the fifth case, the reason for the idea | bar: "Tried on the real thing" |
| 13 | Accepted | The user chose that all is read without touching anything. A narrow table is laid out again: criterion 9 | work: an answer of the user weakened |
| 14 | Accepted | `.ai-docs/topics/colour.md`: "in dark, structure takes `chromatic.274.72`" | held: `.ai-docs/principles.md`, principle 15 |
| 15 | Accepted | The abstract: "consider the scale of the meaningful effect sizes and variation they intend to communicate, regardless of the visual encoding". Principle 3 says what was tested, and that zero is a choice; the user made it | held: `.ai-docs/principles.md`, principle 15 |
| 16 | Accepted | The principle is now a trade-off, and in criterion 11 the critic names the form | |
| 17 | Accepted | The row says that it is the first card, and what the later notes give | |

"One contract" and "Evidence before opinion" already held a lesson in the brief of the type language, so words had failed there. The two lines the user added answer that: one turns the check into a trial on real content, the other names what must stand beside an insight. No evaluation of a brief exists: `.ai-docs/evals/` measures only `/revisiona` and `/direzione-critica`.

No finding was rejected, so nothing was sent back.

## Sources

- `.ai-docs/reports/research/2026-12-23-landscape-data-visualisation.md`; `.ai-docs/reports/briefs/2026-12-23-type-language.md`; ADRs 0003 to 0007, 0018, 0025, 0029 to 0032.
- Personal Brand → Main, read through the Figma MCP on 2026-12-23: Brand Foundations `580:3077`, with Strategic Foundations `596:198` and Visual Alignment `596:3077`; Color Specification `0:1`; Visual Exploration `596:4455`; the owner's reference `618:1344`.
- Monad: `../monados/docs/benchmarks/`, `../monados/benchmarks/results/` and `../monados/benchmarks/history.py`, at the commit above.
- Kong, Liu and Karahalios, "Frames and Slants in Titles of Visualizations on Controversial Topics", CHI 2018; "Trust and Recall of Information across Varying Degrees of Title-Visualization Misalignment", CHI 2019. Kim, Setlur and Agrawala, "Towards Understanding How Readers Integrate Charts and Captions", CHI 2021.
- Weissgerber and others, "Beyond Bar and Line Graphs", PLOS Biology 13(4), e1002128, 2015.
- Newman and Scholl, "Bar graphs depicting averages are perceptually misinterpreted: The within-the-bar bias", Psychonomic Bulletin & Review, 2012.
- Correll and Gleicher, "Error Bars Considered Harmful", IEEE TVCG, 2014: error bars on bars are misread; its gradient plots are left out by the contrast target.
- Correll, Bertini and Franconeri, "Truncating the Y-Axis: Threat or Menace?", CHI 2020, arXiv 1907.02035.
- Hoefler and Belli, "Scientific Benchmarking of Parallel Computing Systems", SC15, 2015. The SIGPLAN Empirical Evaluation Checklist. Georges, Buytaert and Eeckhout, "Statistically Rigorous Java Performance Evaluation", OOPSLA 2007.
- Kay and others, "When (ish) is My Bus?", CHI 2016: dots that each stand for an equal share, the form criterion 3 leaves open.
- WCAG 3, Editor's Draft of 9 December 2026; the W3C tutorial on complex images; APCA, `apca-w3` 0.1.9.
- The pages of "Positioning", opened in Chrome 159 on 2026-12-23; the FAQ of esbuild and `BENCHMARKS.md` of uv, the same day.

Not verified: "Error bars", Nature Methods, 2013, of which only the abstract is open; the benchmarks of Phoronix, whose site refused the browser, and which were not read; how technical readers read a chart, for which no study was found; whether a README image keeps its width on every client of GitHub.
