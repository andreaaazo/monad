<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How to measure the states, the targets and the layers of a solution

Fictitious examples, made only to compare rules. Not the design of any product or component: every real design starts from its own problem.

One command reads every solution with the same measures. It draws nothing of its own: it opens a page in the pinned browser of Armorer, moves a real pointer and presses real keys, and reads the pixels.

```bash
node measure.mjs <config.json> <folder> [root=<folder>] [solution=a,b] [page=controls] [theme=light] [print=normal@1] [jobs=2]
```

Write the folder outside the working tree. It needs Node 22, Python with Pillow and NumPy, and the tools of `armorer/mise.toml`. A run of one page in one mode takes 10 to 25 seconds; cap the memory of long lists.

| File | What it does |
| --- | --- |
| `measure.mjs` | builds the reader of the contrast, then runs the pages, two at a time |
| `capture.mjs`, `inpage.js` | hold every state, open every layer, and write the pictures and the facts in `raw/` |
| `judge.py` | reads the edges, the changes, the lines of a view, the targets and the borders of what covers, in the pixels |
| `tables.py` | `python3 tables.py <folder…>`: the same measures side by side, by solution |
| `sight.py`, `sight.txt` | how far apart the edges of rest, error and pointer are, by kind of colour vision |
| `gather.py` | writes `measures.json` and `flags.md` of all the runs in the folder |
| `lc/main.go` | the contrast, by `internal/contrast` of Armorer |
| `cases.json` | the cases and the solutions of the review; `root` is the folder of the reports of a copy that holds both |
| `known.html`, `known.json`, `prove.py` | a page of known sizes, twenty-one planted faults, and the check that each one is found |
| `renders.py` | the pictures of the report, cut from the pictures that were measured, which have the icons. `blanked.png`, `layers-light.png`, `layers-dark.png` and `sending.png` were drawn again without them, from the same pages: their licence is not in the repository yet |

## A solution

One line of `solutions` in the config: its name and the query that asks for it, as `"b": "all=b"`. `theme=light` or `theme=dark` is added by the tool. Text at 200% is the default size of the browser, forced colours and less motion are asked of the browser, and the scale of the screen is the real one of the browser: the scale that a debugger pretends rounds an edge in another way.

A page can name the layers to open, by clicks (`open`), by the pointer (`hover`) or by a query (`reopen`), and what covers in the order it is stacked (`covers`).

## What a flag says

`basis` tells what it stands on: `wcag` is a requirement of WCAG, `adr` is a rule that the project signed, `measure` is a number with no official limit, `tool` is a run that did not see what it had to. A page with no flag is not a page that people understand. Lc 45 is the floor the project set for what is not text; Lc 15, under which a difference counts as lost in grey, is a choice of this tool, and no source gives it: read the value beside the flag.

| Flag | It is raised when |
| --- | --- |
| `no-edge` | at rest, one side or more of a control has no line and no step of ground: its words or its mark alone say what it is |
| `edge-under-45` | at rest, neither the edge nor the step of ground of a control reaches Lc 45 on every side |
| `focus-silent`, `hover-silent`, `pressed-silent` | the state changes fewer than five pixels |
| `*-hue-only` | the state changes, and no pixel by Lc 15: in grey it is lost |
| `*-tone-only` | the lines stay the same, and a ground or a colour changes |
| `focus-under-ring` | what the focus changes by Lc 45 is less than a ring of 2 px |
| `pressed-is-hover` | pressed draws the same pixels as hover |
| `same-lines` | two states draw lines of the same number, size and distance |
| `states-alike`, `states-same-form` | a lasting state has the lines of another one, with less than Lc 15 between them, or with more |
| `focus-lost` | the focus shows alone, and no more once the pointer is there or presses |
| `state-lost` | a lasting state looks as a plain control does under the pointer or pressed |
| `shift` | words, size or neighbours move by more than half a pixel |
| `clipped`, `overflows` | words are cut, or the page scrolls sideways |
| `moves` | a state takes time to change |
| `target-under44`, `target-under24`, `target-under24Crowded` | the area that answers is smaller; the last has no 24 px circle free either |
| `cover-under-45`, `cover-on-cover-under-45` | less than 95% of the border of a layer reaches Lc 45 |
| `blanked` | words that nothing covers are no longer drawn once a layer opens; the value is how many |
| `cut` | the edge of a layer leaves between a tenth and nine tenths of a word in sight; the value is how many words |
| `cover-twins` | two open layers have the same ground, edge, shadow and corner |

A form such as `2@-4 + 1@0` is a line of 2 px that begins 4 px outside the box, then one of 1 px on it, in CSS pixels as they are drawn.

## The proof

```bash
node measure.mjs known.json <folder> theme=light print=normal@1
node measure.mjs known.json <folder> solution=sound
node measure.mjs known.json <folder> solution=clip,sound theme=light print=text200@1
node measure.mjs known.json <folder> solution=ground,sound theme=light print=forced@1
node measure.mjs known.json <folder> solution=thin theme=light print=normal@2
python3 prove.py <folder>
```

`proof.txt` is its answer.

## What it does not see

The caret of a field is hidden. In forced colours the lines of a view are not counted, because there the words cannot be hidden. A round mark is never counted as a line of a view. A target is read on the two axes through its middle, to half a pixel. The space between two targets is read on the same two axes, up to 60 px. A native list is not opened. A copy held by `data-force` is left out: only the real state counts.
