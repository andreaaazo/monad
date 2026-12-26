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
tokens, in [`tokens/`](tokens/). A style sheet of the colours, the distances, the edges and the
measures of a drawn result, and a JSON file of the colours, are generated from them. The shape
of a measured result, which a chart will draw, is in [`results/`](results/). There is no
published package and no component library yet.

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

A *view* is one choice of context, theme and medium. Every colour, size and distance follows it.

| Choice | What to take |
| --- | --- |
| `theme` | Take the choice of the reader, then the preference of the system, then light. On a sheet, always light. For a slide or a cover that a program writes to a file, as a PDF or an image, the choice of who makes it, then light; one shown on a screen has a reader. |
| `context` | Take evidence, unless the work is a product or carries the brand. Brand is dark in both themes. |
| `medium` | A slide takes slide and a cover takes cover, their PDF too, in a window of any width. A page that is printed or a page of A4, its PDF too, takes sheet. For the rest take wide, unless the window is under 75 rem, 75 times the size of the text of the browser or of the system, which is 1200 CSS pixels where that size is 16: then take narrow. |

A slide drawn in a web page is still a slide. The style sheet cannot know it, and gives it the values of a
window: take those of a slide from its page.

### Open the page of what you make

| You make | Read | It leads to |
| --- | --- | --- |
| a slide with a result | [A slide](docs/slide.md) | [A measured result](docs/results.md), [Colour](docs/colour.md) |
| a web page, or an interface | [A web page](docs/web.md) | [Colour](docs/colour.md), [Space and shape](#space-and-shape-in-a-web-page), [A measured result](docs/results.md) when it holds one |
| a program that reads no CSS | [A program](docs/program.md) | [Colour](docs/colour.md) |
| a cover, a sheet of A4, a slide with no result | no page yet | [A measured result](docs/results.md), [Foundations](#foundations) |

What one role of colour is for is in the [list of the roles](tokens/generated/roles.md); what one distance, style or
measure is for, in its `$description`, in [`tokens/`](tokens/). None of these rules is checked on your work,
in a page or in a description, but where it says *Refused* or *(done)*.

## Foundations

- The colours are data in the Design Tokens format, 2025.10, in [`tokens/`](tokens/):
  a role such as `color.text.primary` says what a colour is for, in light, in dark, in Brand
  and, for the four states, on paper (the choice `medium`). Every change to one is in the
  [changelog](CHANGELOG.md).
- The measures of a canvas are data there too, in pixels, for a slide, a cover and a page of A4
  (the choices `slide`, `cover` and `sheet` of `medium`): `layout.*` and `mark.*`. Where each part
  stands, and what is computed from them, is in [A slide](docs/slide.md). In a window there are
  `mark.node` and `mark.ring` alone, and the style sheet holds no other of these. A web page whose
  text flows does not take `layout.margin` when it prints: it is the margin of a page composed
  whole.
- The measures of a drawn result are data there too, in
  [`tokens/data.tokens.json`](tokens/data.tokens.json). `data.step.thickness`, `data.plot.height`,
  `data.row.height` and `data.group.gap` are for `wide`, `narrow` and `sheet` alone: a slide, a cover
  and a page of A4 composed whole take these from their composition.
- The space and the shape are data there too, in
  [`tokens/space.tokens.json`](tokens/space.tokens.json). `space.*` holds the four distances
  between two things, counted in blank lines of the text of each medium; `page.*` where the text
  stands in a page; `edge.*` the lines of what is pressed, typed in or covers; `target.least` the
  least size of what answers a click or a touch; and `window.*` the widths at which a page changes
  its form. `page.*` is for `wide`, `narrow` and `sheet` alone: on a slide or a cover the
  composition places each part. Its tokens say so in `media`, a member of ours that the format does
  not have: [`tokens/extensions.schema.json`](tokens/extensions.schema.json) says what it means.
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
  [`fonts/`](fonts/), each family with its open licence beside it. The files of Inter call it
  Inter Variable. In a page, name it `Inter` in your `@font-face`, as the tokens do; a program
  that finds a font by the name it is installed with needs the name of the files.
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
  [`tokens/extensions.schema.json`](tokens/extensions.schema.json) says what it means. The style
  sheet and the JSON file do not hold the styles yet.

## Space and shape in a web page

The same file gives the distances, the edges and the place of the text. `space.next` is
`--space-next`:

| Properties | What they are for |
| --- | --- |
| `--space-within`, `--space-next`, `--space-group`, `--space-part` | The gap between two things: half a line between the parts of one thing, a line to the next of its kind, two to another group, four to another part of the page. |
| `--page-margin`, `--page-names`, `--page-measure`, `--page-widest` | The least margin of the text, the column of names and claims, the longest line of what is read, and the widest that the page grows with its margins. |
| `--edge-rest`, `--edge-active`, `--edge-gap`, `--edge-off` | The width of an edge at rest, that of one that acts or covers, the ground between two lines, and the style of the edge of what does not answer. |
| `--target-least` | The least height and width of what answers a click or a touch, but for a link in a sentence. |

- A narrow window and paper have values of their own, and the properties take them by themselves. A
  context changes `--page-names` alone, in product.
- What each is for, and what it is not for, is in its description, in
  [`tokens/space.tokens.json`](tokens/space.tokens.json).
- A page changes its form at three widths. A media query reads no custom property, so the file
  holds none for them: write the number, as [A web page](docs/web.md#the-text-size-and-the-queries)
  says. Under 56 rem, `window.seam`, names and claims stand over their text, in one column. Under 23 rem,
  `window.stack`, a value stands over the next one and not beside it. From 75 rem, `window.wide`,
  the window is no longer narrow.
- On paper the margin goes on the sheet, `@page { margin: 48px; }`, and the page has none of its
  own. With `--page-margin` inside the margin of the browser, the text has less room than its
  measure.
- The file does not hold the distances of a slide and of a cover yet: they are in
  [`tokens/medium/`](tokens/medium/).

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
    "14", where an axis shows it. Its `series`, one to four, hold the values in `runs`: one for each
    mark, or null where it is missing. `claims` names the series that change from one end to the
    other, one to three of them, and says in `ends` how many values stand at each end: three at
    least, and at most half of the values of each series named. `most` says that the first one named
    changes most of all, in the unit and in percent, or in the unit alone against one that starts
    from none. Then there are two series at least, each with as many values. Where no series does
    both, leave it out. A trend that claims has a `phrase`, a `statistic` and a `rule` whose `apart`
    is true, since a change holds only where no value of one end passes one of the other. With no
    `claims` these three do nothing. `source` cites where the values come from, when they are not of
    the study.
  - `answers`: a yes or a no for each of one to three things, with no unit and no runs. Where a
    yes is the good answer, `better` is `more`; where a no is, `less`.
- What to write, and what to leave to the runs, is in [A measured result](docs/results.md#write-it-as-data).
  No text takes a word that compares: more, less, fewer, better, worse, faster, fastest, slower, slowest, higher, lower,
  greater, twice, double, triple, win, wins, winner, beat, beats, lose, loses, loser, than. A
  label says "under 10 ms", not "less than 10 ms". Only `source` may, since it is a citation. A
  title has a rule of its own, below.
- A condition, the phrase, the basis and `words` take no word that counts either: half, all,
  every, most. Write "on 8 of 8 cores", not "on all cores".
- A word counts whole: `faster-whisper` is a name.
- The unit says what a higher value is. It is a time when it is one of these signs: ns, us, µs,
  ms, s, min, h, d. Or one of these words, alone or in the plural: nanosecond, microsecond,
  millisecond, second, minute, hour, day, week, month, year. It is a rate when it is over or per
  one of them, as `MiB/s` or `per second`. Any other unit is neither. A time per time, as
  `min per month`, counts as a rate, though a higher one is not faster: write it as a share, in %.
- `phrase`, the three phrases of `words` and the title that holds say these only of a time: time,
  wait, delay, latency, duration, seconds, minutes, hours. And these only of a rate: speed, rate,
  throughput, bandwidth, pace. The place of a value is no way out: of MiB, write "after a day", not
  "after 24 hours" or "over time".
- `title`, where the kind has one, may be left out, and so may each of its two. `unclear` is for a
  difference that does not hold. Three results have it alone, since nothing is compared there:
  `things` with one thing, an outcome, and a trend with no `claims`. `holds` compares once, with two
  words in brackets, as `[faster|slower]`: the one of a higher value stands first, and the data
  chooses. In a trend they say how the last values of the first series claimed stand to its first
  ones: claim first the series that the title names, name no mark between the two ends, and say
  "most" only where `most` is true, not even in a name. `unclear` speaks of that series alone too,
  since another of those claimed may hold. Outside the brackets `holds` takes none of the words that
  compare, but than. Neither title says one of these: best, highest, lowest, worst.
  Where it compares two things, before the two words name only the thing that is compared with the
  first, after them only the first. Read the title with each of the two words: "monados saves
  [more|less] time" says the contrary of the runs. The two words are:

  | The unit | The two words |
  | --- | --- |
  | any | more and less, more and fewer, higher and lower, larger and smaller, grew and shrank |
  | a time | longer and shorter, later and sooner, later and at once, slower and faster |
  | a rate | faster and slower |

  Where `better` is `more`, they may also be better and worse; where it is `less`, worse and
  better.
- `words`, where the kind has it, holds the phrases of a slide, a sheet and a cover. The data puts
  its word in place of `{word}`, once in each, and the unit in place of `{unit}`, which only
  `difference` may have, after its `{word}`. Without it, each of the three phrases says the unit,
  in its own letters; of a unit that starts with per, `whole` alone does. The words that the data
  chooses from are less and more or fewer and more, with low and high or, unless the unit is a
  rate, short and long. Of a rate they may also be slower and faster, with slow and fast. Of a
  share, `difference` has its `{unit}`, and none of the three has a % or one of these: percent,
  per cent, percents, percentage, pct, ％. `when` may be left out, and is written as a condition
  is.
- A bracket or a brace marks what the data fills. `holds` and the three phrases of `words` have
  their own alone; `unclear`, `phrase`, a condition, `when` and the basis have none.
- Type no figure that the result does not hold: in `phrase` and in the three phrases of `words`,
  only one of the measure or of the unit; in a title, also one of a name, of a condition or of a
  mark.
- Give every run, in the order they were measured, and in a trend in the order of its marks. Where the kind is `things`, one that has none
  says why in `missing`. A series has one value at least.
- A share has the unit `%`. What it is a share of stands in `measure`.
- Leave `digits` out: the decimals of the levels are computed, as many as their differences need. It
  sets them, from 0 to 4, and is refused where they hide what was measured: a value written as 0, a
  difference that who subtracts the two levels does not find, one on the other side of what the
  `rule` asks, or two groups of an outcome that touch. A mean that never ends may need it, as of
  three runs. The refusal says how many to write.
- The schema does not see that two things have the same name, that the two of a pair do not have
  as many runs, that a series has more or fewer values than there are marks, that a claim names a
  series that is not there or asks its ends more values than it has, that another series changes
  as much as the one said to change most, that the runs of an outcome do not fall in two groups,
  that `digits` hide what was measured, that a phrase or a title holds a figure that nobody
  measured, that a phrase leaves its unit out, that a number has more than 40 characters, that a
  title names the wrong thing or turns its two words round, nor that a condition is false. Nor does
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
