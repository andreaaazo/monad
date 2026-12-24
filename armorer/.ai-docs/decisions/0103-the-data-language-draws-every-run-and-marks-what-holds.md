<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0103. The data language draws every run and marks what holds

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- Its number was 0033 until 2026-12-24, when it met the default branch.
- Colour and type had a language; charts and tables had none. Nothing said when a result is a chart, when it has a grid, or how a reader sees what stands behind a median. The brief of the data language, `.ai-docs/reports/briefs/2026-12-23-data-language.md`, from the research `.ai-docs/reports/research/2026-12-23-landscape-data-visualisation.md`, was signed by the user on 2026-12-23. This ADR records its choices among real alternatives.

## Drivers

1. Evidence over decoration, from the principles of the brand (Figma, Strategic Foundations): the reader can check a claim, and is not asked to believe it.
2. True on the results Monad has published: a claim appears only where a stated rule lets it.
3. Accessible by default (principle 21): it holds at Lc 45 and in grey, and nothing waits for a touch.
4. It organizes the form: marks, axes, tables, space.
5. Specific, never default (principle 20): the swap test.

Constraints of the user: the spread of a repeated result is always shown; charts and tables are one language; everything is read without touching, and interaction may only add; a grid only when the values are not written, in one direction and with few lines, and never neither; a claim whose proof is a chart is as tall as its lines of text, and the chart below it never sets the size; the colours of ADR 0018 and the type of ADRs 0029 to 0032.

## Options

| Option | Checked by eye | True on Monad's results | At the target | Organizes the form | Specific |
| --- | --- | --- | --- | --- | --- |
| Status quo: medians in tables, a chart as its tool draws it | no | yes, but blind to two outcomes | unchecked | no | no |
| Draw every run, mark what holds (chosen) | yes | yes, on six real cases | yes | marks, tables, the node; less of space and axes | its chain, not its line |
| The gap draws the result, with the written rule as the verdict | yes | yes; as a verdict of its own, no | meets the grid the user asks for | space and axes; little of trends | the nearest to the artwork |
| The number is where the eye is | no | yes | yes | labels only | no |
| Nothing you cannot read back | in part | yes | yes | axes and grid only | no |

## Decision

- Chosen: **Draw every run, mark what holds.** Proposition: in Monad's charts and tables, the reader can check the claim with their own eyes. Principles:
  - every run over one clean number;
  - words on the data over scaffolding around it;
  - true distance over a closer look: a comparison always starts at zero, and a small difference gets a second drawing;
  - "not clear" over a win on every line: a win, a loss and "not clear" have the same size, weight and place, and the violet follows the rule, never the winner;
  - one form in the text over a chart and its table side by side.
- Why it wins: it stays true whatever the runs do, and it alone shows a result that has two outcomes. It loses on specificity: its line would suit any honest laboratory; the user chose it knowing that.
- Details: `.ai-docs/topics/design/data.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | one measure of the network benchmark, in two groups of 13 results, is called "better" 7 times and "worse" 7 times by its page | never |
| The gap draws the result | drivers 2 and 3 | in 4 of the 26 "not clear" comparisons of the disks the runs stand apart; more runs close the gap by themselves | every result compared two groups, with few runs |
| The number is where the eye is | drivers 1 and 4 | it says nothing of a run; kept as the second principle | labels were the whole question |
| Nothing you cannot read back | driver 4 | a check; kept as criterion 5 of the brief | the same |
| A comparison may leave zero when it says so | driver 1 | Correll, Bertini and Franconeri, 2020: the effect looks larger even when the drawing shows the cut | the scale had no meaningful zero |
| The violet only for what favours Monad | driver 1 | the violet would stop meaning "the result" (ADR 0005) | never |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The insight is assumed for technical readers: its studies asked the public | marked so in the brief; the user deferred the study | the task test of the brief, when the user allows it |
| Many runs become a stain | a mark may stand for a stated, equal number of runs, which can be counted | criterion 3 of the brief |
| The runs of a trend hide each other | each series has its own small chart, on one scale | criterion 8 of the brief |
| Runs that nobody kept | the result says "one run", or that its runs were not kept | criterion 3 of the brief |

## Confirmation

- The success criteria of the brief, at each `/direzione-critica` of data work, on the six real cases, one trend and one table. No check in the code: no chart is built yet.

## Critique

- `.ai-docs/reports/briefs/2026-12-23-data-language.md`, "Independent critique". The strongest objection, finding 1, accepted: the first idea made the space between the groups the verdict, and Monad's own results prove it false; the idea was changed.

## Consequences

- Whoever measures keeps every run. The Wi-Fi and memory results do not, and are shown as one run.
- The chart specimens of the colour foundations, `data-*.png`, have written values and a grid: they are drawn again with the data foundations.
- Each route shows the same real results on every medium.

## Revisit when

- A study with people shows that technical readers read a claim worse with every run in view.
