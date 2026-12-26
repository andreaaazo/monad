<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A measured result

How to say and draw what was measured, wherever it is read. Where each part stands is in the page of
what you make: [a slide](slide.md). Its colours are in [Colour](colour.md).

A rule with no mark is yours: nothing checks it. *Refused* means that the reader of a result stops
you, and says why.

## Before you claim

- **Claim only what holds.** A result holds when it passes a rule that the study wrote, such as "at
  least 10%, and every run of one past every run of the other". Only then does it take a claim, a
  step and the violet node. With no rule, or with one run for each thing, it takes none of the three.
- **Show the spread.** Draw every run, or write its range. A median alone hides whether the runs agree:
  when the page you read gives only the median, find the runs before you draw.
- **When it does not hold, say so as loudly.** "Not clear" has the size, the weight and the place of a
  win, but on a cover, where it is smaller, and no node and no step.

## Say it

- **The claim is the difference,** never one of the two values: they stand on the drawing.
- **In per cent while it rounds to less than 100, from there in its unit.** 151 against 298 Mbit/s is
  "97%"; 395 against 1,291 MiB/s is "896 MiB/s", not "227%".
- **The direction is a word on a slide, a cover and a sheet, a sign on a page and in a table:** "97%
  faster", "+97%".
- **Then what it is compared with, and both values:** "97% faster to upload to a far server with
  monados than with NixOS: 298 Mbit/s, not 151. No run of NixOS is as fast."

## Draw it

![Two groups of three level lines over a line of zero. The runs of NixOS stand low, those of monados
at twice their height, and a thick step joins the two medians.](slide.png)

- **One zero for all, and it is drawn.** Never cut the scale. Over the line of zero stand the unit and
  which way is better: "0 Mbit/s, more is better".
- **A run is a level line at the height of its value,** and not a bar that stands on zero. The runs of
  one thing stand end to end, from the lowest to the highest, and in a trend by date. Say which.
- **The step joins the two levels that the claim compares,** and no other.
- **The value stands over the run of its median, the name of the thing under its lowest run.** Both are
  nearer to their own line than to any other, and cover no run. A legend is only for a name that has no room.
- **The words of a drawing are at weight 400,** the values at 600. So they are in `color.text.primary`:
  `color.text.secondary` asks for 500.
- **Both things look alike.** Neither is brighter because it won.

| What you draw | Its colour | Its thickness |
| --- | --- | --- |
| a run | `color.data.series` | `data.run.thickness`, and `data.run.gap` to the next |
| the step | `color.data.step` | `data.step.thickness`; on a canvas, that of [the tie](slide.md#where-each-part-stands) |
| zero, a grid | `color.border.structure` | `data.scale.thickness` |
| the node and its ring | `color.mark.node`, `color.mark.ring` | `mark.node`, `mark.ring` |

## Write it as data

[`result.schema.json`](../results/result.schema.json) says what a result holds, member by member.
This one is the result of the picture. Its claim, computed from the runs, is "+97%":

```json
{
  "kind": "things",
  "measure": "Upload to a far server, median",
  "phrase": "in the speed of an upload to a far server",
  "unit": "Mbit/s",
  "better": "more",
  "statistic": "median",
  "rule": { "apart": true, "percent": 10 },
  "each": { "one": "run", "many": "runs" },
  "conditions": [{ "long": "by cable, in a virtual machine", "short": "VM" }],
  "things": [
    { "name": "NixOS default", "said": "the NixOS default", "short": "NixOS", "runs": [151.0, 154.4, 90.43] },
    { "name": "monados", "runs": [298.2, 297.3, 301.1] }
  ]
}
```

- **Write what was measured, never how it ended.** The runs say who is faster. *Refused:*

  ```json refused
  { "measure": "Upload to a far server, faster with monados" }
  ```
