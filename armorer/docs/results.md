<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A measured result

How to say and how to draw what was measured, wherever it is read. Where each part stands is in the
page of what you make: [A slide with a result](slide.md). What holds for every colour is in
[Colour](colour.md).

Nothing checks these rules on your work.

## Before you claim

- **Claim only what holds.** A result holds when it passes a rule that its study wrote, such as "10%
  or more, and no run of one reaches a run of the other". With no such rule, or when the result does
  not pass it, there is no claim, no node and no step from one level to the other. When it is the size
  of the difference that does not pass, a web page draws a short step: its description, in
  [`tokens/data.tokens.json`](../tokens/data.tokens.json), says where it stops.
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

## Draw it

![Two groups of three short level lines over a line of zero. The lines of NixOS default stand low, and
those of monados about twice as high. A thick upright line joins the medians of the two, 151 and
298.](slide.png)

- **Start at zero, and draw its line.** Never cut the scale.
- **A run is a level line at the height of its value,** and no bar that stands on zero. The runs of one
  thing go from the lowest to the highest, and those of a trend by date.
- **The step joins the two levels that the claim compares,** the medians or the means, and no other.
- **The value stands over its level, and the name of the thing under it:** on a page under the lowest run,
  on a slide as near to the level as the runs allow, by [its places](slide.md#where-each-part-stands).
  Neither covers a run, and each is nearer to its own level than to any other.
- **The unit and which way is better stand at zero:** "0 Mbit/s, more is better". There, or beside the
  drawing, say in what order the runs are.
- **Use a legend only for a name that has no room** at its runs.
- **Each part has one colour, whoever wins:**

| What you draw | Its colour |
| --- | --- |
| a run | `color.data.series` |
| the step | `color.data.step` |
| zero, and a grid | `color.border.structure` |
| the node, inside its ring | `color.mark.node`, `color.mark.ring` |

## The result of the picture

[A result as data](../README.md#a-result-as-data) says how to write one, for a program to read. This is
the one that the picture draws. On a page its claim is "+97%":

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
    "words": ["slower", "faster"],
    "ways": ["slow", "fast"],
    "verb": "it is",
    "whole": "{word} to upload a file",
    "percent": "{word} to upload",
    "difference": "{word} {unit} to upload",
    "when": { "long": "to a far server", "short": "far server" }
  },
  "things": [
    { "name": "NixOS default", "said": "the NixOS default", "short": "NixOS", "runs": [151, 154.4, 90.43] },
    { "name": "monados", "runs": [298.2, 297.3, 301.1] }
  ]
}
```
