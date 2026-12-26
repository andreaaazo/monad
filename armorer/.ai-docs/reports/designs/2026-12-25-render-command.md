<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the command that renders what is built, 2026-12-25

- Skill: /progetta
- Commit: `bc0afe2f` on the default branch, and `68d898e4` for the last trials. The draft is three diffs, in `source/` of the folder beside this report; each applies on the one before, and the first on the second commit.
- Designs: opportunity 1 of `.ai-docs/reports/research/2026-12-25-landscape-design-systems-completeness.md`.

## Summary

- `task render -- FOLDER PAGE...` draws each page of HTML as its readers see it, 28 files a page: light, dark, Brand and forced colours, at 320, 390 and 1440 pixels, at the scales 1 and 2, as PNG, and on A4 as PDF. A page that cannot be drawn is named with the reason and leaves no file; the others are drawn, and the command fails.
- It is a program of Go, `cmd/render/`, on a new package, `internal/browser/`, which drives the browser that the repo already pins. No new tool, no new dependency, no open port, nothing from the network. The browser test of the style sheet moves onto the same package.
- A first page, `pages/roles.html`, is a bench of the colour roles and of the rules of `README.md`. Three pull requests, of 616, 963 and 303 lines added. Level: normal, since every door is two-way and the change reaches only the pipeline.

## Goals

The problem, in the words of the request: "chi costruisce e chi critica deve poter vedere a schermo ciò che c'è, in chiaro, scuro e Brand, alla larghezza stretta e larga, e su carta"; the command "prende il posto di quegli script, non ne aggiunge un altro".

"The renders" of `CLAUDE.md` reads "none", so each session wrote its own script. The reports hold 61 that name a browser, 12,524 lines: 49 name the Chromium of the machine, 3 the pinned one (from `armorer/`, `python3 -I .ai-docs/reports/designs/2026-12-25-render-command/source/count.py .ai-docs/reports`, on `68d898e4`). It counts words, so it is a floor: a script that takes the path of the browser from its caller is not in it.

| Goal | Met when | Seen in the draft |
| --- | --- | --- |
| G1. Every look, width and scale that `.ai-docs/topics/design.md` supports, and paper | `TestRunDrawsEachLookAtEachWidthAndScaleAndOnPaper` | 28 files a page |
| G2. A page that cannot be drawn is said, never drawn wrong or half done | `TestRunNamesAPageThatItCannotDrawAndWhy`, `TestRunDrawsWhatComesAfterThePage`, `TestRunDrawsThePagesBesideThoseThatItCannotDraw` | the cases of Choice 4 |
| G3. Nothing from the network, nor to it | `TestBrowserAsksNothingOfTheNetwork`, `TestBrowserSendsNoPacket` | a server on this machine is asked 0 times, and hears 0 packets; without the two switches, once and 4 |
| G4. The same image each time, on each machine | `TestRunDrawsAPageTheSameWhenItsFontComesLate`, `TestBrowserSetsTextByItsFontAlone` | equal bytes in every PNG of two runs; a PDF differs in its two dates |
| G5. It replaces the scripts | the table below | |
| G6. No new tool | `mise.toml` does not change, and `go.mod` requires nothing more | one line `tool`, that names our own command |
| G7. Under 1000 lines with the tests, for each pull request | `git diff --shortstat`, without the docs | 616, 963 and 303 |

| What the 61 scripts do, by their words | How many | Now |
| --- | --- | --- |
| Draw a page | 41 | the command, in every look, width and scale |
| Print it | 18 | the command |
| Read or measure the page | 31 | **still a script,** or a test on `internal/browser` |

So it replaces what draws, and more than half of the scripts also measure. For these it takes away the part that starts and drives the browser, once they are tests of Go on the package.

The request as a hypothesis:

| Part | Holds | What the design does |
| --- | --- | --- |
| A tool already pinned is enough | yes: Chrome headless shell of `mise.toml` | drives it |
| It takes the place of the scripts | for what draws, yes; not for what measures, 31 of 61 | the last row above |
| It does not depend on the network | the switch of the test already does more than its doc says: a bare address, `localhost`, a WebSocket and WebTransport are stopped too. **WebRTC was not:** 4 packets of UDP left (tried on 159.0.8154.112) | one switch more, a test, and the doc corrected in this change |
| There is something to draw | **no component and no page exists** | asked: a bench, question 1 |
| Under 1000 lines with the tests | **not in one pull request** | asked, question 4 |

The questions, asked to the session `manager-sessioni-claude`, which answers by delegation of the user, on 2026-12-25, are in "To decide".

## Non-goals

- **Reference images, compared in CI:** they come with the first component, which has a form to hold.
- **The form of a showcase:** `/ux-progetta`. The bench says on itself that nobody designed it.
- **Slides of 1920 × 1080 and covers of 1200 × 630:** nothing draws them yet (ADR 0121). A page that asks for a sheet of its own gets it, by `@page`.
- **Motion frame by frame, a pressed or hovered control:** a motion is drawn at its end. The bench shows the states as classes, as the test of the rules does.
- **The clock and chance:** a page that prints the hour, or a number by chance, gives another image each time, and nothing says so. Ours print none. A page that counts its own seconds is drawn the same: its time stops.
- **The viewport of a phone:** the width is that of a window. A page without `<meta name="viewport">` looks right here and wide on a phone.
- **A PDF with its grounds, or in grey:** the reader who changes nothing.
- **An index or a mosaic of the images:** `magick` makes one when it is needed.
- **A look for the context Product:** a page says its context in its markup, by `data-context`, and light, dark and forced colours keep it. So a page of a product is drawn as one: tried, its column of names is 320 px at 1440, where Brand gives 528. Whoever wants one page in both contexts draws two pages.
- **What a page holds shut:** a frame, a canvas and an embedded object are refused by name, since nobody can tell their fonts, nor that a frame is whole. **The text inside an image of SVG is not seen:** its font may be one of the machine. A chart written in the page is seen whole.

## Choices

The drivers, in order of weight: true to what the reader sees (principles 11, 19); the same everywhere (principles 5, 6); essential, with nothing new to keep (principles 8, 10, 14); caught at the lowest level (principle 4). An option that fails the first is out, whatever it wins elsewhere. Each cell was tried on the pinned browser, or names its source; "inferred" marks the others.

### 1. What draws

| Option | True | Same everywhere | Essential | Tests |
| --- | --- | --- | --- | --- |
| Status quo: a script for each session | 49 of 61 name another browser than the pinned one | no | 12,524 lines so far | none |
| The pinned browser by its switches, `--screenshot` and `--print-to-pdf`, one start for each file | **no:** a page taller than the window is cut at its height, and a page with a script that throws and four missing files gives an image and exit 0 | yes | the least code | the exit status says nothing |
| The pinned browser, through a pipe, from Go (chosen) | yes: whole page, each fault by name, each font known | yes: a pin and its switches | a package of 559 lines, no dependency | in Go, with the others |
| The same through a port, `--remote-debugging-port` | yes | yes | a WebSocket to write or to import, and a door that any program of the machine can enter | as above |
| `chromedp` 0.24.9 | yes | yes | three modules, and the lint refuses any import but the standard library outside a test (ADR 0020) | as above |
| `puppeteer-core` 25.4.0 on the pinned browser, through its own pipe (`executablePath`, `pipe`) | yes: it has waits and a script before the page ready made | yes, but "only guaranteed to work with the bundled browser" (`LaunchOptions.ts` at that tag) | Node, a lock and an update rule in `armorer/`; no protocol to keep | in a second language |

- **Why it wins:** it is true, and adds nothing to install. It loses on lines to the switches and to `puppeteer-core`.
- **The strongest case against it, `puppeteer-core`:** someone else keeps the client of the protocol, about 250 lines of ours, and ADR 0020 expected JavaScript here. It is as true. It loses on the third driver: a runtime, a lock and an update rule for a module that has none, with a second language in its tests, against 21 commands of a protocol that the pin holds still. **It would win** when the package needs what a page does over time: input, frames, several tabs.
- **The strongest case for the switches:** 60 lines of shell and no protocol. It fails on G2: a broken page looks like a finished one. The best form tried, `--enable-logging=stderr`, prints an exception of the page but none of its four missing files.
- **What proves it wrong:** a new version of the browser that changes the protocol. The tests of the package run on each update of the pin.
- **Risk:** it uses 21 commands, five of them an `enable`, and 5 events of the protocol, read in the text that the pinned binary itself serves at `/json/protocol`. Virtual time (`Emulation.setVirtualTimePolicy`) is marked experimental there; the browser's own `--screenshot` uses it, in the same order (`headless_command.js`).
- **It wins on a line of ADR 0020,** "The renders … later, are JavaScript": the ADR 0140 says so.

### 2. Where it lives

| Option | Essential | Same rule once |
| --- | --- | --- |
| All in `cmd/render/` | one folder | the switches of the browser twice, there and in `tokens/browser_test.go` |
| `internal/browser/` and `cmd/render/`, and the test of the style sheet on the package (chosen) | the way in is written once; that test and its page lose 10 lines | once |
| A module in `../tools/` | a module, its lock, its tasks | once, but nothing outside Armorer draws a page |

- **`internal/browser/`** names no theme, look or path of Armorer (principle 12). **`cmd/render/`** knows the looks, the widths and the names of the files.
- The test of the style sheet keeps each of its assertions; only the way in changes. It gains one: a page that throws now fails it. It passed 60 starts out of 60 under a load of 39, where ADR 0039's form had once waited in vain for the focus.

### 3. How a look is chosen

| Option | True | Evidence |
| --- | --- | --- |
| The attributes `data-theme` | no: a page may set its own, and a reader chooses by the system | ADR 0025 |
| `Emulation.setEmulatedMedia` | **not in forced colours:** the page keeps its own colours on every element that a part of ours paints | drawn side by side with the setting; the images were not kept |
| The settings of the browser, `preferredColorScheme` and `inForcedColors`, one start for each look (chosen) | yes, as the test of the style sheet already does | the same images |

- **Brand** is no setting of a reader: the command sets `data-context="brand"` on `<html>`, as `README.md` says, before any script of the page runs. Set after the load, as the first draft did, a chart that reads its colours by script came out light under the name of Brand.
- **Cost:** four starts for a page. As many run at once as Go has processors: with four, 1.4 to 1.8 s a page, against 4.1 to 5.4 one after the other (the first draft, on a loaded machine).
- **On paper** dark prints in the colours of light: the command prints it all the same, since it is what a reader in dark gets (ADR 0040).

### 4. What makes the image whole, and the same

**A page is drawn when it has nothing left to wait for.** After the load, ten seconds of its timers pass at once, by the virtual time of the browser, which waits while a file loads. Then the time of the page stops. While a font is still on its way it moves on by a millisecond, and the page is laid out again. Paper is another medium, so ten seconds more pass there: a font may be asked for by the print alone.

| Option for "it is finished" | True | Essential |
| --- | --- | --- |
| At the load and the fonts, as the first draft did | **no:** what a timer or a request brings later is missing, and nothing says so | the least |
| A promise that each page exposes | only for the pages that remember it | a rule for whoever writes a page |
| Wait a second or two of the clock | mostly | every page slower, and a slow machine draws another image |
| The virtual time of the browser (chosen) | up to ten seconds of timers, tried with 9 | one command, and 0 to 20 ms each time |

What it refuses by name, each a case of the test: a page or a part that is missing; an image that is none; a script that throws, at once or 9 seconds later; a font of the machine, on the screen or on paper alone; an endless motion; a frame, a canvas; a page that shows one colour alone; and a page that breaks the browser. An image marked `loading="lazy"` is loaded.

**Past ten seconds nothing says that a page had more to do:** a limit, in words.

| What changed the image | Seen | What holds it |
| --- | --- | --- |
| The edges of the letters follow the parts of a pixel, by the settings of the machine | another image with another fontconfig | `--disable-lcd-text` |
| The letters are fitted to the pixels, so a line of 683 px is 674 wide and breaks elsewhere than in a browser with a window | measured beside a Chromium with a window | `--font-render-hinting=none` |
| A scroll bar takes 15 px | the image is 1425 wide | `--hide-scrollbars` |
| The words of a `<select>` stay one pixel off when their font comes after the first layout, about one time in five | six runs of the bench, two images | the page is laid out again once its fonts are there |
| The time of the page ran on after the ten seconds, as fast as the machine could | a page that counts seconds said 44,195 in one look and 73,523 in another; now 10 in each, and 24 equal images in two runs | the time stays stopped, and a timer of 25 seconds in a test must never fire |
| A font that a timer, or the print alone, asks for came after the last layout, so a right page was refused as set in a font of the machine | 7 times of 20 on paper, 6 of 6 on the screen; after, none of 13 runs of each | the time moves until no font is on its way |
| A font of the machine | another image on another machine | the page is refused, with the name of the font |

- **Rejected:** a tolerance on the pixels. It would hide a real fault of one pixel, and the causes are known.

### 5. What it writes, and where

Answered: "To decide", 2 and 3. A name says page, look, width and scale: `roles-dark-390@2x.png`, `roles-dark-paper.pdf`.

| Option for the folder | Essential | A stale image |
| --- | --- | --- |
| Named by who runs it, and refused when it holds anything (chosen) | nothing to ignore in git | cannot stay |
| One fixed folder, ignored by git, emptied each time | shorter to type | none, but it deletes what the user kept there, and before and after cannot stand side by side |

- An image is as wide as the content: a page of 400 px in a window of 320 gives 400, so what sticks out is seen.
- Two pages of one name: the second is refused, and the first stays.

### 6. What it draws today

| Option | True | Essential |
| --- | --- | --- |
| The command alone | nothing to look at until the comparison is built | the least |
| A bench, `pages/roles.html` (chosen, answered) | the 32 roles, the marks and the native controls, by the rules read from `README.md` itself | 99 lines, no rule copied |
| A showcase designed first | its form is signed | `/ux-progetta` first; the charts wait |

- **It already paid:** it showed that highlighted words vanish in forced colours when they are an item of a row, a fault of a rule of `README.md`. A review had met its cure, `forced-color-adjust: none`, among its seeded faults, and judged that it changed nothing (`.ai-docs/reports/reviews/2026-12-24-implementation-readme-rules.md`, trial T). "Found on the way".
- **It opens in this command alone:** without the switch that lets a page read the disk, its script stops and it shows no role (tried here; a browser with a window has no such switch by default, inferred).

## Conflicts

- **Speed against truth:** truth. Two scales and three widths cost 24 images where a crit may want four.
- **Few lines against a fault said by name:** the name (Choice 1).
- **One browser for each look against one start:** four starts, since a setting belongs to the start.

## Pre-mortem

1. **An update of the browser changed a pixel, and a comparison of images stopped every pull request.** There is none in this design. Whoever adds it decides who makes the reference images again.
2. **The images were kept in the repo, 5.9 MB a page.** The folder is outside by default: the command names none, and a report keeps the few that it cites.
3. **The unit tests became slow, and nobody ran them.** It held: the tests that draw pages take 11 s and more. They have a command of their own, `task test:render`, which CI runs ("Tests").

## Doors and blast radius

| Choice | Door | If it is wrong |
| --- | --- | --- |
| 1, 3, 4 | two-way: an internal package | the tests stop, before a merge |
| 2, 5, 6 | two-way: a task, a page, names of files that nothing reads | the row of `CLAUDE.md` changes again |

**No one-way door:** no token, no published name, no data kept. No deployment is reached.

## Surface

| What | Need | Threat | What holds it |
| --- | --- | --- | --- |
| The pinned browser opens a page that the user names, with no sandbox of its own and with leave to read files of the disk (`--allow-file-access-from-files`) | the bench reads `README.md` | a page of others reads a file of the user, and sends it out | no name and no address opens, and no packet of WebRTC leaves: `TestBrowserAsksNothingOfTheNetwork`, `TestBrowserSendsNoPacket`. Draw only pages of the repo, as the doc will say |
| A pipe to the browser | to drive it | none from outside: the two ends belong to the two programs | no port is open |
| Four folders in the temporary folder of the machine, while it draws | the profile of each start | they stay after a stop | `TestRunLeavesNothingWhenItIsStopped`; without its fix a stop left four, 4.7 MB |
| The memory of the machine | a page may take all of it: an endless page took 53 GB in a trial of another design | the machine stops | `scripts/render` gives each process 2 GiB (`ulimit -d`). By hand: under half of that limit a page that grows broke its browser at 0.92 GB, and the bench is drawn whole. No test holds it |

## Data and code

One deployment, none today. The looks, the widths and the scales are code: they are what Armorer supports, not a choice of who runs it. The pages are data.

## Tests

| Test | Where | Confirms |
| --- | --- | --- |
| `internal/browser`: ends with its context; asks nothing of the network; sends no packet; sets text by its font alone; says that a page breaks it | `task test:unit` | Choices 1, 4; G2, G3, G4 |
| `tokens`: the style sheet, as today, on the package; the bench shows the colour of every role, and a button by the rules of `README.md` | `task test:unit` | Choices 2, 6 |
| `cmd/render`, its arguments | `task test:unit` | Choice 5 |
| `cmd/render`: each look, width and scale; the sheet and the colours it prints in each look; each reason of a refusal; the pages beside a refused one; what comes after the load, up to 9 seconds later; Brand, read by a script at the load; a motion at its end; a font that comes late; nothing left after a stop; every page of `pages/` | `task test:render`, in the job Test of CI | Choices 3, 4, 5; G1, G2 |

**How long they take.** Measured with two processors and two browsers at most, at a load of 8 to 10, two rounds each on `68d898e4`:

| | main | with the design |
| --- | --- | --- |
| `task test:unit` | 13.8 and 13.9 s | 11.6 and 13.1 s |
| of these, the style sheet in the browser, side by side at a load of 25 | 2.3 to 3.9 s | 3.6 to 3.8 s |
| of these, what is new: the package, and the bench | | 0.4 to 1.0 s, and 0.2 s |
| `task test:render` | | 11 to 22 s, at any load |

- **The tests that draw pages leave the unit tests,** by answer 5. `testing.Short()` tells the two apart: a drawing test says that it is skipped, and `scripts/test --render` runs the package whole.
- **The unit tests pass 5 s without us, and without a browser:** the package `tokens` takes 10.3 s with its browser tests left out, since #314 and #319. Taking the style sheet out of them would save 1.4 s at that load, and the user decided that it stays there (ADR 0039). So it stays, and answer 5 is kept for what draws alone.
- The row "the unit tests" of `CLAUDE.md` says "about a second". It is false on main already: the first increment writes the true time.

**The faults.** `source/faults.py` seeds 73, one at a time, in a scratch copy that has the three diffs: each value and each condition of the design, changed or taken away. A test sees 62, three of them by its limit of time. It ran on `1d91c030`; on `68d898e4` the seeded files are the same, byte for byte.

An earlier run found two faults of the draft itself, both mended, each with its case: the time of the page did not stop, and a font asked for late was not waited for (Choice 4).

| What no test sees, 11 of 73 | Why it stays |
| --- | --- |
| The profile, the bus and the runtime folder of the browser are in its temporary folder (`--user-data-dir`, `DBUS_SESSION_BUS_ADDRESS`, `XDG_RUNTIME_DIR`) | already so in the test of today, and its doc says it: they keep the browser away from the desktop of who runs it |
| The second that a stopped browser is waited for (`WaitDelay`) | it acts only when the browser does not die |
| In `Open`, the wait for the fonts, and for `load` rather than `init` | what draws calls `Settle` next, which waits for both again. The test of the style sheet does not, and nothing in its page comes late (inferred) |
| How many tasks run before the time moves (9,999) | the number of the browser's own command. It is for a page that posts tasks for ever with no delay (the protocol says so; not tried): without it, such a page meets the limit below |
| The limit of a minute for each look | a test of it would last a minute |
| SIGTERM beside the interrupt | the test stops the command by its context, which the signal ends. Through the script it was reread, not redone |
| The permissions of the folder and of the images | wider ones for an image are refused by the lint (tried). For the folder nothing sees them |

## Plan

Three pull requests. Each is green on main by itself with those before it (lint and tests, run here), and is reverted alone, from the last to the first.

1. **The package, and the test of the style sheet on it.** `source/1-browser.diff`: `internal/browser/browser.go` and its two tests, `tokens/browser_test.go`, `tokens/testdata/browser/page.js`. Title: `refactor(armorer): open the pinned browser from one package`.
   - ADR 0140 and this design, written in this run, merge with it.
   - Docs: new `.ai-docs/code/internal/browser.md`, from "How the test runs it" to "It has a minute" of `.ai-docs/code/scripts.md`, which keeps the pin, the libraries and the cost; `.ai-docs/code/tokens/tests.md`, "sends the whole report through the console"; `.ai-docs/overview.md`, the table and "The layers"; `CLAUDE.md` and `AGENTS.md`, the map, and the true time of the unit tests; `.ai-docs/sources.md`, the protocol, at `/json/protocol` of the pinned binary.
2. **The command.** `source/2-command.diff`: `cmd/render/`; in the package `Before`, `Settle`, `MachineFonts`, `Picture`, `Print`, a tab for each page and four switches; `task test:render`, with its step in the job Test of `../.github/workflows/ci.yml` and the two lines of `../CONTRIBUTING.md` that say it, one of them drawn by `task --dir .. docs`. Title: `feat(armorer): draw a page in every look, on screen and on paper`.
   - 963 lines leave little room. What the review adds past 1000 goes to the third, with its test.
   - Docs: `.ai-docs/code/cmd.md`, "Today one"; `.ai-docs/code/scripts.md`, the row of `test`; `.ai-docs/overview.md`, "Its one program"; `CLAUDE.md` and `AGENTS.md`, the map, and the row "the unit tests", which names `task test:render` as what CI runs beside them.
3. **The bench, and the task.** `source/3-bench.diff`: `scripts/render`, the task `render`, the line `tool` of `go.mod`, `pages/`, its two tests, one switch. Title: `feat(armorer): draw the colour roles on a bench page with one task`.
   - Docs: new `.ai-docs/code/pages.md`; `.ai-docs/code/scripts.md`, the table, "`generate` is the one name of its own" and "There is no `build`: the one program"; `.ai-docs/topics/design.md`, "the renders and the Figma sync, later"; the row "the renders" of `CLAUDE.md` and `AGENTS.md` becomes `task render -- <new folder> pages/*.html`; the map.

**For who works beside:** a new page goes in `pages/`, links `../tokens/generated/armorer.css` and the fonts of `../fonts/`, and is drawn with no other line. A page of another checkout is drawn by its whole path, so before and after need one command and two folders.

## Rollout

Nothing is published. After each merge: `task test:unit`, from the second `task test:render`, and from the third `task render -- /tmp/look pages/*.html` and a look at the images. The signal to go back: the job Test red on `main`, or slower than the job beside it. A revert undoes each, the last first.

## To decide

Answered by the session `manager-sessioni-claude`, delegated by the user, on 2026-12-25. No one-way door.

| Asked | Recommended | Answer |
| --- | --- | --- |
| **1. What it draws today**: a bench, the command alone, or a designed showcase first | the bench | **the bench.** It reads its rules from `README.md`, and says clearly that it is no designed showcase |
| **2. Which views**: the 28, or 390 and 1440 at scale 2 and paper, 12 | the 28 | **the 28** |
| **3. The folder**: named and refused when not empty, or fixed and emptied | named | **named** |
| **4. The lines**: two pull requests under 1000, or one with fewer tests | two | **two;** then, asked again with the lines of the final tests, **three:** "tre pull request nell'ordine che proponi. Nella prima il pacchetto del browser ha già un lettore vero, il test del foglio di stile, quindi non porta codice che nessuno usa: ciò che serve solo al comando entra con la seconda. Il progetto con le ADR entra insieme alla prima" |
| **5. The row "the renders"** of `CLAUDE.md` and `AGENTS.md` | change it | **yes, with the true time of the unit tests,** measured on an idle machine; past 5 s the tests that open the browser go in a command of their own that CI runs. They pass it; the quick ones stay, by ADR 0039 |

## Found on the way

- **Highlighted words vanish in forced colours,** when `.highlight` is not inline: an item of a row, an `inline-block`, a block. Chromium paints a plate of the ground of the system behind the text of each block (`BoxFragmentPainter::PaintBackplate`, `third_party/blink/renderer/core/paint/box_fragment_painter.cc`), over the ground that the rule of `README.md` gives, and the words are white on white. `forced-color-adjust: none` on `.highlight`, in that rule, brings back the four cases: `highlight.png` beside this report, drawn from `source/highlight.html`. It is a work of its own.
- **A doc was wrong,** and is corrected here: `.ai-docs/code/scripts.md` said that a call to a bare address is not stopped; it is. WebRTC was not, and nothing said so.

## Independent critique

- Level: normal, because every door is two-way and the change reaches only the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 12 findings: 12 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 173,746 tokens, 28.7 minutes, one interruption included.
- Its brief and its reply, word for word: `.ai-docs/reports/designs/2026-12-25-render-command/critique.md`. It read the first draft; each case was run again on it, and then on this one.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, blocking. The page is drawn when its timers and files are done; a lazy image is loaded; an image that is none, a frame and one colour alone are refused | its five pages again: two drawn whole, three refused by name. `TestRunDrawsWhatComesAfterThePage`, and a case for each refusal | `bar:` a refusal is proved by what a page can do, listed first, and not by the faults one thought of: proposed below |
| 2 | Accepted, important. The fonts are read again under the medium of print; a canvas and a frame are refused; the text inside an image of SVG is a limit, in "Non-goals" | `canvasfont`, `framefont`, `printfont`: refused. `svgfont`: still drawn in Tinos | `held:` `.claude/skills/progetta/SKILL.md`, "each claim … that something is the only one, was tried with one case outside it" |
| 3 | Accepted, important. One switch, one test on UDP, and the texts corrected | 4 packets without it, 0 with it, 0 by WebTransport in both | `held:` the same line |
| 4 | Accepted, important. The test reads what each sheet is filled with | the two faults of the critic are now 2 of the 73, and both are seen | `held:` the same file, "For each value and condition the design writes, name the test that fails" |
| 5 | Accepted, important. The script gives its own process to the built command (`go tool -n render`), so a signal arrives | seen: one process from the shell to `render`, with its limit. **Reread, not redone:** the stop by SIGTERM through the script | `work:` what `go run` does with a signal |
| 6 | Accepted, important. Brand is set before the scripts of the page | `brandscript`: the attribute is there at the load. Fault seeded | `held:` `README.md`, which has the attribute in the markup |
| 7 | Accepted, important. The option is weighed in its best form, on the pinned browser | `LaunchOptions.ts` read at the tag of 25.4.0 | `held:` the same file, "Each reason that rejects an option is proved, on the best form of that option" |
| 8 | Accepted, minor. A script counts, and the row of the measures has its number | `source/count.py`: 61 scripts, 31 measure | |
| 9 | Accepted, minor. Product has no look of its own, since a page that declares it keeps it; the title of the ADR is narrower. The first rule for it came to main during this run (#314), and is drawn | "Non-goals" | |
| 10 | Accepted, minor. The value thrown, the file and the line are said | `throwstring`, `syntax`: named | |
| 11 | Accepted, minor. Asked again | "To decide", 4 | |
| 12 | Accepted, minor. The weights are an order of drivers, the claim with no image says so, and the image of the defect is named | Choices; "Found on the way" | |

### Rebuttal

None: nothing blocking or important was rejected.

**Proposal, for the user alone** (a line of a skill is not in the delegation). In "Phase 4" of `.claude/skills/progetta/SKILL.md`, after "each is refused by name, or the design says why not.": "What the design says it refuses or never lets out is tried on a list of the ways it can happen, made from the sources before the first test; a way left out is a limit the report names." It would have caught findings 1, 2 and 3.

## Sources

- The protocol of the pinned Chrome headless shell 159.0.8154.112, served by the binary at `/json/protocol`; its own `--screenshot`, `components/headless/command_handler/headless_command.js` and `headless/app/headless_shell.cc`, at that tag. 2026-12-25.
- `puppeteer-core` 25.4.0, `packages/puppeteer-core/src/node/LaunchOptions.ts` at its tag; `chromedp` 0.24.9, its `go.mod`. 2026-12-25.
- Go 1.27.5: `go help tool`, `go help testflag`, the package `testing`. The machine's, 2026-12-25.
- ADRs 0020, 0025, 0039, 0040, 0121; `.ai-docs/topics/design.md`, "What is supported"; the reports that `source/count.py` counts.
- The Figma file, read only: its list of pages, and the structure of Brand Foundations `580:3077` and Color Specification `0:1`, by their metadata. The looks, the contexts and the widths come from `.ai-docs/topics/design.md`: this design draws what is built, and gives no form.

**Not verified:** the content of those two pages of Figma, which was not read here; the same bytes on another machine, since only fontconfig was changed here; the job of CI, which has not run; a stop, and a page that takes all the memory, through `scripts/render`; Playwright, not read.
