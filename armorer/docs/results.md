<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A measured result

How to say and how to draw what was measured, wherever it is read. Where each part stands is in the page
of what you make: [a slide](slide.md), [a cover](cover.md), [a sheet](sheet.md). What holds for every
colour is in [Colour](colour.md).

Nothing checks these rules on your work.

## Before you claim

- **Claim only what holds.** A result holds when it passes a rule that its study wrote, such as "10%
  or more, and no run of one reaches a run of the other". With no such rule, or when the result does
  not pass it, there is no claim, no node and no step from one level to the other. When it is the size
  of the difference that does not pass, a web page draws a short step: its description, in
  [`tokens/data.tokens.json`](../tokens/data.tokens.json), says where it stops.
- **One run of each thing makes no claim,** and neither do a yes and a no, nor the runs of one thing
  that fall in two groups. Give them a title, a sentence and their drawing or their row.
- **Only two things, each with two runs or more, have a slide, sheet or cover.** What the item above
  names has none, and neither have three things, a result in pairs or a trend: they stay on a page.
- **Two systems are judged by their runs,** apart and by 10% or more, never by a limit that a study set
  between two dates.
- **Stand on data, on code or on a measure.** An abstract picture never takes the place of a chart. Work
  made of invented data says so, "Sample: invented data", and is never published as work.
- **Show the spread.** Draw every run, or write the lowest and the highest. A median alone hides
  whether the runs agree.
- **Say "not clear" as loudly as a win or a loss:** in the same size, weight and place. On a cover
  alone it is smaller.

## Say it

- **The claim is the difference that the drawing measures,** and neither of the two values. A
  page whose text flows, with no drawing, has two claims:
  [A claim and its proof](type.md#a-claim-and-its-proof). A number compared with nothing is no claim.
- **Say it in per cent while it rounds to less than 100, and from there in its unit.** 151 against 298
  Mbit/s is "97%", and 90 against 298 Mbit/s is "208 Mbit/s".
- **The direction is a sign on a page and in a table, and a word on a slide, a cover and a sheet:**
  "+97%", "97% faster".
- **The difference of two shares is in points:** 40% and 52% are 12 points apart.
- **Say a condition in the words of the page that tells how it was measured,** a virtual machine too.
- **The sentence comes from the data,** and a person reads each new one once, before it is shown.

## Choose its form

- **One form for each thing you say:** a chart to judge by eye, a table to find a number in, a sentence
  for one or two values.
- **A chart has its words beside it,** the claim with its unit and how many runs, and its numbers in a
  table, there or one link away.
- **All of it is read without a touch.** What answers a pointer only adds.
- **A row of a table has a step and no node.**
- **In a README a chart is an image,** one for light and one for dark, made for the narrowest column. The
  text says its words too.

## Draw it

![Two groups of three short level lines over a line of zero. The lines of NixOS default stand low, and
those of monados about twice as high. A thick upright line joins the medians of the two, 151 and
298.](slide.png)

- **Start at zero, and draw its line.** Never cut the scale: a difference too small to see gets a second
  drawing of its own.
- **A run is a level line at the height of its value,** and no bar that stands on zero. The runs of one
  thing go from the lowest to the highest, and those of a trend by date.
- **The step joins the two levels that the claim compares,** the medians or the means, and no other.
- **The value stands over its level, and the name of the thing under it:** on a page under the lowest run,
  on a slide as near to the level as the runs allow, by [its places](slide.md#where-each-part-stands).
  Neither covers a run, and each is nearer to its own level than to any other.
- **The unit and which way is better stand at zero:** "0 Mbit/s, more is better". There, or beside the
  drawing, say in what order the runs are.
- **Up to five runs, write the value of each** where it has room. From six on, write the level, the
  lowest and the highest. A cover and a sheet have room for the level alone, and draw every run.
- **A trend steps from the median of its first values to the one of its last.** It holds where no value
  of one end reaches one of the other. The page says so, and how many values stand at each end.
- **Two things measured in pairs are one line for each difference,** over a zero that means "no
  difference". The step starts there.
- **Draw a grid only where the values are not written,** and in one direction.
- **It says the same in grey.** Never fade a part with opacity.
- **A form that is no bar, no line and no table says in one line how it is read.**
- **In a row, an image or a cover a colon parts a name from its value:** "monados: 298".
- **Use a legend only for a name that has no room** at its runs.
- **Each part has one colour, whoever wins:**

| What you draw | Its colour |
| --- | --- |
| a run | `color.data.series` |
| the step | `color.data.step` |
| zero, and a grid | `color.border.structure` |
| the node, inside its ring | `color.mark.node`, `color.mark.ring` |

## The result of the picture

[Write it as data](#write-it-as-data) says how to write one, for a program to read. This is the one that
the picture draws. On a page its claim is "+97%":

```json
{
  "kind": "things",
  "measure": "Upload to a far server, median",
  "unit": "Mbit/s",
  "better": "more",
  "statistic": "median",
  "rule": { "apart": true, "percent": 10 },
  "each": { "one": "run", "many": "runs" },
  "conditions": [{ "long": "in a virtual machine", "short": "VM" }],
  "words": {
    "direction": ["slower", "faster"],
    "ways": ["slow", "fast"],
    "verb": "it is",
    "whole": "{word} to upload",
    "percent": "{word} to upload",
    "difference": "{word} {unit} to upload",
    "when": { "long": "to a far server on a simulated line of 100 ms", "short": "100 ms line" }
  },
  "things": [
    { "name": "NixOS default", "said": "the NixOS default", "short": "NixOS", "runs": [151, 154.4, 90.43] },
    { "name": "monados", "runs": [298.2, 297.3, 301.1] }
  ]
}
```

## Write it as data

[`results/result.schema.json`](../results/result.schema.json) is the shape of a result, for a program. It
is JSON Schema, draft-07: a result has one `kind` of five, `things`, `outcomes`, `pairs`, `trend` or
`answers`: each member says there what to write in it. What joins several is here.

- **Write what was measured, never how it ended:** the runs say it. So a text refuses these words, each
  counted whole, and `faster-whisper` is a name:

| Where | The words |
| --- | --- |
| in every text but `source` | what compares: more, less, fewer, better, worse, faster, fastest, slower, slowest, higher, lower, greater, twice, double, triple, win, wins, winner, beat, beats, lose, loses, loser, than. |
| in a condition, the basis, `phrase` and `words` | what counts: half, all, every, most. |
| in `phrase` and `words` | what denies: no, not, never, nor, none, neither, nobody, nothing, nowhere, cannot, hardly, barely, scarcely, rarely, seldom, almost, nearly, times, thrice, fail to, fails to, failed to, stop being, stops being, stopped being, instead of, half, rather than. And a word ending in n't or in fold |
| there too | an amount, which the runs may deny: a third, one third, a quarter, one quarter, a fifth, one fifth, a tenth, one tenth, thirds, quarters, fifths, tenths, order of magnitude, orders of magnitude. |
| there too and in the unit, but ％ not in `phrase` | a share: percent, per cent, percents, percentage, pct, ％. Nor does `words` of a share take a % |
| there too, but of a time | a word of time: time, wait, delay, latency, duration, seconds, minutes, hours. |
| there too, but of a rate | a word of speed: speed, rate, throughput, bandwidth, pace. |
| in the unit | a number of times: times, x, ×. Write the size in its unit, or as a share |

- **A unit is a time when it is a sign or a word of time.** The signs: ns, us, µs, ms, s, min, h, d. The
  words, in the plural too: nanosecond, microsecond, millisecond, second, minute, hour, day, week, month,
  year. Over or per one of them it is a rate. A time per time, as `min per month`, counts as a rate,
  though a higher one is not faster: write it as a share.
- **For a word that is refused there is another:** "response time" for times, "scaffold" for a word in
  fold, "failed builds" for what fails to build, "in the time to start without a network" for what was not
  there, "after a day" for "after 24 hours".
- **No list sees a meaning.** "Less time saved" says the contrary and passes, as "by a factor of ten"
  does. Read each phrase with both its words, and in `words` with `verb` and `ways` too. Of the results
  of monados, `whole` with both its words, the `short` of each condition and the names stand together in
  [`results/generated/texts.md`](../results/generated/texts.md); read the rest in
  [`results/monados.json`](../results/monados.json).
- **Nobody types a title:** the data puts it together, as a slide says the two things, with the `short`
  of each condition: "Less wait for the passphrase at boot with monados than with NixOS, VM". With no
  difference that holds it starts with "Not clear if". Where no slide can be written it is the measure
  and its conditions, "RAM of the kernel tables, memory free, no swap, VM", and of a yes or a no it is a
  question. A condition and a name stand in it as they are. Words of your own go in the text under it.
- **`phrase` is for the sentence of a page, `words` for the other three.** Without its own, none of them
  says the result: the one above has no `phrase`. In a trend with no `claims` it does nothing, nor do
  its `statistic` and its `rule`.
- **The three phrases of `words` compare two things,** each with two runs at least. Where the two have
  not as many runs, a cover has no room to say it, and asks for a condition or a `when`. With `{unit}`
  in `difference`, leave the unit out of `whole`. A unit that is a common word too, as "in" for inches,
  needs its `{unit}`. The `basis` is said on a page, a slide and a sheet, and a cover leaves it to its
  page.
- **A phrase names no thing.** Where a thing is called by a noun of the phrase, as "read", or by an
  article, as "A", write another word there, or give the thing another name.
- **Leave `digits` out.** You need them for a mean that never ends, as of three runs, and the refusal
  says the fewest that do. Two means can be as far apart as the rule asks and print less, as 66.67 and
  73.33: they are taken, and the sentence says "10% or more before rounding".
- **The schema does not see** that two things have one name; that the two of a pair have not as many
  runs, or a series as many values as there are marks; that a claim names a series that is not there, or
  asks its ends more values than it has; that the runs of an outcome fall in no two groups; that a
  number has more than 40 characters; that `digits` hide what was measured; that a phrase holds a figure
  nobody measured, leaves its unit out, names a thing or turns its word round; that a unit starts with a
  figure of another script, or that a word that compares has the long s of old print, ſ. The reader of
  Armorer refuses these. That marks stand in order and that a condition is true, only you can read.
- **Ajv 6 refuses the schema,** and so does Ajv 8 with `strict: true`. A result takes no `$schema`: say in
  the settings of your editor which files follow it.
- **Nothing here turns this data into a drawing yet.** The [changelog](../CHANGELOG.md) says when the
  shape changes.
