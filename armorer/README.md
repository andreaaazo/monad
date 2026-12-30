<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Armorer

Armorer is the design system for Monad. It connects the personal brand, technical
publications and software through shared decisions about colour, type, layout and
interaction.

The first reference is the existing identity in *Personal Brand → Main* in Figma.
The colours of Armorer, the styles of its text, its distances and edges, the measures of its
slides, covers and A4 pages, those of a drawn result, and the motion of a change are design
tokens, in [`tokens/`](tokens/). A style sheet of the colours, the styles of the text, the
distances, the edges and the measures of a drawn result, a JSON file of the colours and of the
styles of the text, and a list of the roles of colour, are generated from them. The shape of a
measured result, which a chart will draw, is in [`results/`](results/). There is no published
package and no component library yet.

## Design characteristics

The direction in Main is **Controlled Performance**. In the artwork, lines gather
to form the monogram. In a technical document, the reader needs to find the result,
its units and the conditions that produced it. Each context gives emphasis a
different job.

| Context | What draws attention | What to check |
| --- | --- | --- |
| Brand | A single signal in a field of lines | The monogram remains legible when motion stops. Light effects stay in the artwork. |
| Evidence | A result and the comparison that gives it meaning | The reader can find the method, sample size and limitations without decoding colour. |
| Product | The current task and the next available action | Keyboard focus, selection and errors remain distinct when shown together. |

These are contexts of use. Light and dark are separate appearance choices. The
default appearance for Product is open.

## Use it

### Choose the view

A view is one choice of theme, context and medium. Every colour, size and distance follows it.

| Choice | What to take |
| --- | --- |
| `theme` | Take the choice of the reader, then the preference of the system, then light. On a sheet, always light. For a slide or a cover that a program writes to a file, as a PDF or an image, the choice of who makes it, then light; one shown on a screen has a reader. |
| `context` | Take evidence, unless the work is a product or carries the brand. |
| `medium` | A slide takes slide and a cover takes cover, their PDF too, in a window of any width. A page that is printed or a page of A4, its PDF too, takes sheet. For the rest take wide, unless the window is under 75 rem, which is 1200 px as CSS counts them, enlarged as the browser or the system of the reader enlarges a text of 16 px: 1800 where it draws that text at 24. Then take narrow. |

Brand is dark in both themes.

A slide or a cover drawn in a web page is still a slide or a cover. The style sheet cannot know it:
it gives the text, the distances and the measures of a window, and to a PDF those of A4. Take their
own from [`tokens/medium/`](tokens/medium/).

### Open the page of what you make

| You make | Read |
| --- | --- |
| a web page, or an interface | [A web page](docs/web.md) |
| a program that reads no CSS | [A program that reads no CSS](docs/program.md) |
| a slide, a cover, a sheet of A4 | no page yet: [Foundations](#foundations). Where a browser draws or prints it, [On paper](docs/web.md#on-paper) and [Fonts](docs/web.md#fonts) too |
| any of them, in colour | [Colour](docs/colour.md), and the [list of the roles](tokens/generated/roles.md) |

What one role is for is in that list. What one distance, style or measure is for is in its
`$description`, in [`tokens/`](tokens/). Nothing checks these rules on your work.

## Foundations

- The colours are data in the Design Tokens format, 2025.10, in [`tokens/`](tokens/):
  a role such as `color.text.primary` says what a colour is for, in light, in dark, in Brand
  and, for the four states, on paper (the choice `medium`). Every change to one is in the
  [changelog](CHANGELOG.md).
- The measures of a canvas are data there too, in pixels, for a slide, a cover and a page of A4
  (the choices `slide`, `cover` and `sheet` of `medium`). `layout.*` gives its size, its margin
  and the column of the claim; `mark.*` the violet node with its ring, the ring alone, and the
  line from the claim to the levels it names. Compute the rest: the proof starts three nodes after
  the column of the claim; the node, and the line down from it, stand in the middle of that
  space; and between the two levels the line is four times as wide. In a window there are
  `mark.node` and `mark.ring` alone, and the style sheet holds no other of these. A web page whose
  text flows does not take `layout.margin` when it prints: it is the margin of a page composed
  whole.
- The measures of a drawn result are data there too, in
  [`tokens/data.tokens.json`](tokens/data.tokens.json). `data.run.*` is the line of one run and the
  space to the next, `data.run-small.*` the same where runs are many, `data.scale.thickness` the
  line of zero and those of a grid. The rest is for `wide`, `narrow` and `sheet` alone:
  `data.step.thickness`, `data.plot.height`, `data.row.height` and `data.group.gap`. A slide, a
  cover and a page of A4 composed whole take these from their composition: there the step is the
  line four times as wide.
- The space and the shape are data there too, in
  [`tokens/space.tokens.json`](tokens/space.tokens.json). `space.*` holds the distances
  between two things, counted in blank lines of the text of each medium, and the space above and
  under a row that is only read; `page.*` where the text stands in a page; `edge.*` the thickness of
  a line, which says what happens; `target.least` the least size of what answers a click or a touch;
  and `window.*` the widths at which a page changes its form. `mark.choice`, in
  [`tokens/mark.tokens.json`](tokens/mark.tokens.json), is the size of the box of a choice, and the
  one `mark.*` that is no measure of a canvas. `page.*` and `mark.choice` are for `wide`, `narrow` and
  `sheet` alone: on a slide or a cover the composition places each part, and nothing is chosen. These
  tokens say so in `media`, a member of ours that the format does not have:
  [`tokens/extensions.schema.json`](tokens/extensions.schema.json) says what it means.
- The motion of a change is data there too. `motion.arrive` says how the three lines that mark
  a change close on something new, `motion.leave` how they close the gap of something gone,
  and `motion.fade` how a veil, an edge, a mark or a fill that holds no words fades: each is a
  time, a wait and a curve. `motion.line.start.*` and `motion.line.rest.*` say where each line
  starts and where it ends, in pixels, from the edge of what changed to the far side of the
  line, the first the nearest; `motion.line.width` how wide it is, and `motion.line.clearance`
  the space it keeps from the nearest letter, icon, focus ring or edge that is not its own.
  Product and Brand move. Evidence is still: a change is a cut, and each line starts where it
  rests. Where a line starts at its rest, one that passes is not drawn, and one that stays
  fades in where it is. When the system of the reader asks for less motion, take the choice
  `reduced` of `motion`: every context then has the values of Evidence. A printed page, a
  slide and a cover never move, in any context, though the data give them these values too.
  The style sheet and the JSON file do not hold them yet.
- Barlow sets titles, Inter text and labels, Literata the passages where a person
  speaks, JetBrains Mono code, commands and identifiers. Their files are in
  [`fonts/`](fonts/), each family with its open licence beside it.
  How a web page takes them is in [Fonts](docs/web.md#fonts).
- A program that finds a font by the name it is installed with leaves out the names that end in
  `fallback`, which [`fonts/fonts.css`](fonts/fonts.css) alone defines, and asks for Inter as
  `Inter Variable`, the name inside its files: the JSON file does both by itself. One that loads a
  font by the name of its file finds them all in [`fonts/fonts.json`](fonts/fonts.json), each by its
  path at its origin, whose last part is its name here; the four that the styles take are in
  `fonts/fonts.css`, written as addresses. The names of the files may change, and each change is a
  line of the [changelog](CHANGELOG.md).
- The styles of the text are data there too.
  [`tokens/type.tokens.json`](tokens/type.tokens.json) holds each for a wide window. What
  `context` and `medium` change, its size above all, is in
  [`tokens/context/`](tokens/context/) and [`tokens/medium/`](tokens/medium/), and
  [`tokens/armorer.resolver.json`](tokens/armorer.resolver.json) says which files make a view: the
  last that holds a style gives the whole of it. A style says what a text is, never how large:
  `type.body`, `type.title`, or `type.claim.3`, a measured result whose proof has three lines.
  Choose the claim by the lines of its proof, and none for a proof of one line. A slide is seen at
  two thirds of its size, on a window of 1280 px, and a cover at a third, on a phone of 390 px:
  the 36 px in the words of two inks are of that size. What the format has no member for, as the
  ink, stands beside each style, and
  [`tokens/extensions.schema.json`](tokens/extensions.schema.json) says what it means. The JSON
  file holds the styles, each whole:
  [A program that reads no CSS](docs/program.md#the-styles-of-the-text). The style sheet gives each
  a class: [Text](docs/web.md#text).

## A result as data

[`results/result.schema.json`](results/result.schema.json) is the shape of a measured result: what
was measured, under which conditions and, by its kind, the unit, every run of each thing and the
rule that says when a difference holds. A chart, a table, a slide and a cover will take it. It is
JSON Schema, draft-07, and the description of each member says what to write there.

- A result has one `kind` of five, `things`, `outcomes`, `pairs`, `trend` or `answers`:
  - `things`: one to three things measured in the same way. The first is the one that the others
    are compared with.
  - `outcomes`: one thing, in `thing`, whose runs fall in two groups with nothing between them.
  - `pairs`: two things measured together, one run of each at a time. Each pair of runs is one
    difference, the second thing less the first, so both have as many runs, in the same order.
  - `trend`: values in the order of time or of load, on one scale from zero. Its `marks`, two at
    least, say the place of each value: whole in `full`, as "14 December", and short in `mark`, as
    "14", where an axis shows it. Its `series`, one to four, hold the values in `runs`: one for
    each mark, or null where it is missing. `claims` names the series that change from one end to
    the other, one to three of them, and says in `ends` how many values stand at each end: three at
    least, and at most half of the values of each series named. A trend that claims has a `phrase`,
    a `statistic` and a `rule` whose `apart` is true, since a change holds only where no value of
    one end reaches one of the other. With no `claims` these three do nothing. `source` cites where
    the values come from, when they are not of the study.
  - `answers`: a yes or a no for each of one to three things, with no unit and no runs. Where a
    yes is the good answer, `better` is `more`; where a no is, `less`.
- Write what was measured, never how it ended: the runs say it. No text takes a word that compares:
  more, less, fewer, better, worse, faster, fastest, slower, slowest, higher, lower, greater,
  twice, double, triple, win, wins, winner, beat, beats, lose, loses, loser, than. A label says
  "under 10 ms", not "less than 10 ms". Only `source` may, since it is a citation.
- A condition, the phrase, the basis and `words` take no word that counts either: half, all,
  every, most. Write "on 8 of 8 cores", not "on all cores".
- `phrase` and the three phrases of `words` take no word that denies or multiplies what the data
  says: no, not, never, nor, none, neither, nobody, nothing, nowhere, cannot, hardly, barely,
  scarcely, rarely, seldom, almost, nearly, times, thrice, fail to, fails to, failed to, stop
  being, stops being, stopped being, instead of, half, rather than. Nor a word that ends in n't, in
  fold, or in -times or a part past a hyphen, as "tenfold", "ten-times" and "two-thirds": "less
  time is not needed" says nothing of the runs. Nor an amount in words, which the runs may deny:
  the words of a share, below, and these: a third, one third, a quarter, one quarter, a fifth, one
  fifth, a tenth, one tenth, thirds, quarters, fifths, tenths, order of magnitude, orders of
  magnitude. What was not there is said with "without": "in the time to start without a network".
  Write a time in the singular, as "response time", since "times" multiplies, and another word for
  one that only ends in fold, as "scaffold".
- None of the four names a thing, by its name, its `short` or its `said`: the reading says the
  names, and "less time with make" would be printed where make took more. Where a thing is called by
  a common noun of the phrase, as "read", or by an article, as "A", write another word there, or
  give the thing another name. What failed stands before its noun, as in "failed builds", since
  "fails to" denies. One space stands between two words, and no full stop at the end, since the
  sentence goes on.
- The lists are English, and closed, and a word counts whole. No list sees "less time saved", which
  says the contrary, nor "by a factor of ten", nor "no-longer", as "no-cache" passes: read each
  phrase with both its words. In `words` read `verb` and `ways` with them too, and with the unit:
  "there are faster to copy a disk" passes, and so does "No run is as short" of MiB. No list reads
  a condition or a name, and both stand in a title: "Less time to build an image with cargo than
  with make, not true" is printed of a condition that says so.
- A word counts whole: `faster-whisper` is a name.
- The unit says what a higher value is. It is a time when it is one of these signs: ns, us, µs,
  ms, s, min, h, d. Or one of these words, alone or in the plural: nanosecond, microsecond,
  millisecond, second, minute, hour, day, week, month, year. It is a rate when it is over or per
  one of them, as `MiB/s` or `per second`. Any other unit is neither. A time per time, as
  `min per month`, counts as a rate, though a higher one is not faster: write it as a share, in %.
- `phrase` and the three phrases of `words` say these only of a time: time, wait, delay, latency,
  duration, seconds, minutes, hours. And these only of a rate: speed, rate, throughput, bandwidth,
  pace. The place of a value is no way out: of MiB, write "after a day", not "after 24 hours" or
  "over time".
- Nobody types a title: the data puts it together. Of two things with their `words` it is what a
  slide says of them, and then the `short` of each condition: "Less wait for the passphrase at boot
  with monados than with NixOS, VM". Where no difference holds it starts with "Not clear if". Where
  no slide can be written, as of a result with no `words`, with three things, with one run each or
  one that is missing, of pairs, of an outcome or of a trend, it is the measure with the same
  conditions: "RAM of the kernel tables, memory free, no swap, VM". Of a yes or a no that is a
  question, since the answer may be no: "False clock on the network refused, VM?". Words of your own
  go in the text under it.
- `words`, where the kind has it, holds the phrases of a slide, a sheet and a cover. Each starts
  with `{word}` and a space, since what stands before it could turn it round: the data puts its
  word there. It puts the unit in place of `{unit}`, which only `difference` may have, once, with a
  space on each side or at the end. Without it, each of the three phrases says the unit, in its own
  letters; of a unit that starts with per, `whole` alone does. A unit that is also a common word,
  as "in" for inches, needs its `{unit}`, since the word is taken for it. With `{unit}`, leave the
  unit out of `whole`: a slide would say it twice. The three compare two things, each with two runs
  at least. A cover has no room for two numbers of runs: where they differ, the result needs a
  condition, or a `when`. The words that the data chooses from are less and more or fewer and more,
  with low and high or, unless the unit is a rate, short and long. Of a rate they may also be
  slower and faster, with slow and fast. Of a share, `difference` has its `{unit}`, and none of the
  three has a % or one of these: percent, per cent, percents, percentage, pct, ％. `when` may be
  left out, and is written as a condition is.
- A brace marks what the data fills. The three phrases of `words` have their own alone; `phrase`,
  a condition, `when` and the basis have none. No text has a bracket.
- `phrase` says what was measured, as it follows the claim: "in the load" after "−25%". No sentence
  is written without it.
- No check knows whether `words`, a condition or a name says the truth. Of the results of monados,
  `whole` with both its words, the `short` of each condition and the names stand together to be
  read, in the [words of the results](results/generated/texts.md); the rest is read in
  [`results/monados.json`](results/monados.json).
- `basis` says what a run is made of, where it is not one alone: "the median of 5 builds in a row".
  A page, a slide and a sheet say it, "Each build is the median of 5 builds in a row."; a cover
  leaves it to the page that it leads to.
- End the basis, a reason in `missing` and the `long` of a condition or of `when` with no full
  stop: the sentence that they end has its own.
- Type no figure that the result does not hold: in `phrase` and in the three phrases of `words`,
  only one of the measure or of the unit.
- Give every run, in the order they were measured, and in a trend in the order of its marks. Where the kind is `things`, one that has none
  says why in `missing`. A series has one value at least.
- A share has the unit `%`. What it is a share of stands in `measure`.
- A number of times is no unit: times, x, ×. Nor is a word that ends in fold, or past a hyphen in
  times: of what grew from 3 times to 6 a slide would say "3 times more", and it doubled. Write the
  size in its unit, as MiB, or as a share, in %. A product takes a hyphen, as GB-seconds.
- Leave `digits` out: the decimals of the levels are computed, as many as their differences need.
  It sets them, from 0 to 4, and is refused where they hide what was measured: a value written as
  0, a difference that who subtracts the two levels does not find or finds a tenth or more away,
  one on the other side of what the `rule` asks, or two groups of an outcome that touch. A mean
  that never ends may need it, as of three runs: by themselves the levels take one decimal more
  than the runs at most, and two means that differ by less, as 10.33 and 10.30 of whole runs, are
  both 10.3. Four is the most that you can write: of runs with five decimals or more it is taken,
  even where it writes two values alike and leaving it out would not. The refusal says the fewest
  that do, first of those that give the difference that was measured: 1.45% and 1.60% are not 1%
  and 2%. Two such means can be as far apart as the rule asks in no decimals: 66.67 and 73.33 are a
  tenth apart, and give 9.99% as they are written. They are taken, and the sentence says "10% or
  more before rounding".
- The schema does not see that two things have the same name, that the two of a pair do not have as
  many runs, that a series has more or fewer values than there are marks, that a claim names a
  series that is not there or asks its ends more values than it has, that the runs of an outcome do
  not fall in two groups, that `digits` hide what was measured, that a phrase holds a figure that
  nobody measured, that a phrase leaves its unit out or names a thing, that a number has more than
  40 characters, that a phrase turns its word round, nor that a condition is false. Nor does
  it see two rare spellings: a unit that starts with a figure of another script, and a word that
  compares written with the long s of old print, ſ.
- That the marks of a trend stand in order is checked by nobody: read them.
- Its patterns are read by whole characters of Unicode. In JavaScript that is the flag `u`, which
  the JSON service of VS Code and Ajv 8 set by themselves. Ajv 6 does not, and refuses the schema.
  So does Ajv 8 with `strict: true`, which asks for a type beside each rule.
- It takes no member that it does not name for that kind, not even `$schema`: say in the settings
  of your editor which files follow it.
- Nothing in Armorer draws a result yet. The shape may still change, with its line in the
  [changelog](CHANGELOG.md).

## Proposed first trial

Use the [monados boot benchmark](../monados/docs/benchmarks/boot.md) for all three
examples. Keep the result tied to its source. The measurement ends when the disk
passphrase prompt appears in a virtual machine. Calling it the time to a usable
desktop would change the claim.

1. **Brand** — Make a cover for the benchmark. Give the artwork one focal point.
2. **Evidence** — Set the two medians side by side with units, the sample count,
   the virtual machine setup and the excluded boot menu delay.
3. **Product** — Add a control for choosing a run. Show keyboard focus on one
   option while another is selected. Show what happens when a run cannot load.

Compare the same content in light and dark working windows before choosing a
default. Ask a reader to identify the faster run, say what was measured and
select another run with the keyboard. Record where they hesitate or misread the
result.

## What comes next

1. Confirm the first audience, platform, use case and accessibility criteria.
2. Compare the examples at their intended sizes. Agree on the spacing, neutral
   surfaces, interaction states and allowed colour pairs together.
3. Check the state coverage of the colour tokens in a test.
4. Build the first control from the approved roles. Test keyboard interaction,
   accessible names and states, then compare the renders with the examples.
5. Before sharing a library, document who reviews changes, how consumers update
   and how a renamed or retired token is replaced.
