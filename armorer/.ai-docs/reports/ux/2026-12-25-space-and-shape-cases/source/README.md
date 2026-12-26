<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Seven cases to judge space and shape

Fictitious examples, made only to compare rules. Not the design of any product or component: every real design starts from its own problem.

Read at the commit `debb0a9b`, on 2026-12-25. Each case is one page of semantic HTML, the same for every solution.

| Path | What it holds |
| --- | --- |
| `pages/`, `fragments.py`, `build.py` | the source of each case; `python3 build.py` writes `cases/`, and `python3 build.py --check` says when they differ |
| `pipeline.py`, `data/pipeline.json`, `read_pipeline.py` | the runs of the public pipeline that the dashboard shows, as the forge gave them on 2026-12-25 at 18:00 UTC, with no name of a person; the script asks again, and a run that had not ended then has an end now |
| `server.py` | the disks of the server of the form; every name of a disk ends in `EXAMPLE` and is of no real one |
| `tokens.py` | the tokens of the desktop application, read from `armorer/tokens/`; the contrast is the Lc of `data/contrast.json` |
| `lc.go`, `data/contrast.json` | the lightness contrast of those colours, by the formula of `armorer/internal/contrast`; from `armorer/`, `python3 <source>/tokens.py \| go run ./<source>/lc.go > <source>/data/contrast.json` |
| `settings.py` | the options of a monadOS workstation, in the words of a person who changes them |
| `reference.py` | the reference of the options in the article, read from `monados/docs/options.md` |
| `landing.py` | the measures of the landing page, read from `monados/docs/benchmarks/`, and the table of the roles |
| `cases/` | the pages to open; `controls.html` is a specimen of every control in every state, and no case |
| `fixed/` | colour, type, icons, the inside of the charts and the behaviour, equal in every solution; `colour.py` writes `colour.css` from the style sheet of the tokens, without its distances, edges and page |
| `check.py` | names that point at nothing, controls with no name, headings that skip a level, and a space, an edge or a corner in the fixed layer |
| `walk.mjs` | opens each layer by the keyboard, looks for the focus, closes it with Escape, and follows Tab through each view; `node walk.mjs <headless Chrome> [case …]` |
| `layers.js` | loads the solutions, which live beside the report of the alternatives |
| `wire.css` | with `?wire`, one gap of 8 px and an outline on each hook, to see the structure; no solution, and never compared with one |
| `make_icons.py` | `signs` writes the four signs of state; `set <folder> <file>` writes the icons of `@atlaskit/icon` 38.5.1 to `fixed/set.js`, which stays out of the repository: `python3 make_icons.py set <folder of its SVG files> fixed/set.js` |

Without `fixed/set.js` a button of an icon alone shows its word, and the first line of the page says that the icons are missing: never compare such a page with one that has them.

## What a solution may change

- It writes grid, space, corners, edges and elevation, on the hooks alone.
- The value of a colour never changes. Which role hover, a quiet button and the ground of a menu, a popover, a tip, a dialog or a window take belongs to the borders and to the elevation: the fixed layer gives those of today, and a solution may give another role of the palette. It declares each one, with the role before and the role after. No other role moves: not of text, errors, data or links.
- The gap between an icon and its word, 0.4444em, is of the icons, so it is fixed.
- `data-window` is where a person left a window and how large, and no layout: the solution keeps it inside the screen.

## The query

- `theme=light` or `theme=dark`.
- `open=<id>,<id>` opens the layers in order, by their own buttons; the one marked `data-example` goes first.
- `at=pointer` opens as a context menu each layer that has a place for it, `data-menu`.
- `force=<state>:<part>,…` holds a part in `hover`, `focus` or `hover+pressed`, after the layers are open; `data-hold` of the body names the parts of each case.
- `view=<name>` shows one of the views that `data-views` of the body lists.

The page sets `data-ready` on `html` once the fonts are there and the layers are open.

## State of the work

| Case | State |
| --- | --- |
| `controls`, `benchmark`, `dashboard`, `form`, `desktop`, `settings`, `article`, `landing` | written |
