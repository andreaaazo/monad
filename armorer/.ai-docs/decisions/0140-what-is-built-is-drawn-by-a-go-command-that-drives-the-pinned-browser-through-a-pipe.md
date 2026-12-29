<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0140. What is built is drawn by a Go command that drives the pinned browser through a pipe

- Status: Superseded by 0155
- Date: 2026-12-25
- Area: `armorer`
- Decided by: Claude, approved by user (the session `manager-sessioni-claude`, which the user delegated to answer)

## Context

- Whoever builds and whoever judges must see what is built. "The renders" of `CLAUDE.md` read "none", and each session wrote a script of its own: 61 in the reports, 49 of them on the Chromium of the machine.
- ADR 0020 says in its Consequences that the renders will be JavaScript that reads the output of the Go code. This ADR wins on that line; the Figma sync stays as it says.
- ADR 0039 pins Chrome headless shell for the tests, and asks to be read again when the renders need a browser too: they take the same one. Its row of risk "a call to a bare address is not stopped" is not true of the pinned version: the switch stops an address too. It does not stop the UDP of WebRTC, which nobody had named: a second switch does (tried on 159.0.8154.112).
- The analysis: `.ai-docs/reports/designs/2026-12-25-render-command.md`.

## Drivers

1. What is drawn is what a reader sees, and a page that cannot be drawn is said by name (principles 11, 19).
2. The same image on every machine and at each run (principles 5, 6).
3. Nothing new to install or to keep (principles 8, 10, 14).

## Options

| Option | True | The same everywhere | Nothing new |
| --- | --- | --- | --- |
| Status quo: a script for each session | another browser than the pinned one, 49 times of 61 | no | 12,524 lines so far |
| The pinned browser by its switches alone | a tall page is cut, and a broken one gives an image and exit 0 (tried) | yes | yes |
| The pinned browser through a pipe, from Go (chosen) | yes | yes | one package, on the standard library |
| `puppeteer-core` on the pinned browser, through its pipe | yes | yes, though it is "only guaranteed to work with the bundled browser" | a runtime, a lock, a rule of updates; someone else keeps the protocol |

## Decision

- Chosen: `task render -- FOLDER PAGE...`, that is `cmd/render/` on `internal/browser/`. The test of the style sheet uses the same package.
- It draws light, dark, Brand and forced colours, at 320, 390 and 1440 pixels and at the scales 1 and 2, and prints each look on A4: 28 files a page, with no option to choose fewer. The context Product has no look of its own: a page that declares it in its markup keeps it.
- A page is drawn once ten seconds of its timers have passed, by the virtual time of the browser, and its files are there. Then its time stops, so that two runs give the same image.
- The folder is named by who runs it, and refused when it holds anything.
- Refused by name, with no file left: a missing part, an image that is none, a script that fails, an address, a font of the machine on the screen or on paper, an endless motion, a canvas, a frame, and one colour alone.
- `pages/` holds what it draws. The first page is a bench, which nobody designed and which says so.
- Why it wins: it alone is true with nothing new. It loses on lines to the switches and to `puppeteer-core`: a client of the protocol, kept here, in a package of 559 lines. Accepted, since a broken page must not look like a finished one.
- Details: `.ai-docs/code/cmd.md` and `.ai-docs/code/internal/browser.md`, with the increments that build them.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The switches alone | driver 1 | exit 0 with four missing files and a script that throws | the browser failed on a broken page |
| `--remote-debugging-port` | driver 3 | a port that any program of the machine can enter, and a WebSocket to import | never, while the pipe is there |
| `chromedp` | driver 3 | the lint refuses any import but the standard library (ADR 0020) | the package grew past what one reads at once |
| `puppeteer-core` | driver 3 | Node, a lock and a rule of updates in a module that has none (`LaunchOptions.ts`, 25.4.0) | the package needed what a page does over time, as input and frames, or a second engine had to be drawn |
| One fixed folder, emptied each time | driver 1 | before and after cannot stand side by side | nobody compared two states |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A version of the browser changes the protocol | its update has a pull request of its own (ADR 0039) | the tests of `internal/browser/` and `cmd/render/` run on it |
| The machine changes the image | no colour at the edge of a letter, no letter fitted to the pixels, no font of the machine | `TestBrowserSetsTextByItsFontAlone`, `TestRunNamesAPageThatItCannotDrawAndWhy` |
| A page of others reads a file of the user, since pages may read the disk | nothing leaves the machine; only pages of the repo are drawn | `TestBrowserAsksNothingOfTheNetwork`, `TestBrowserSendsNoPacket`; the second half is a rule in words |
| A page takes the memory of the machine | each process has 2 GiB, by `scripts/render` | by hand; no test holds it |
| An image is drawn with a fault that nobody listed | the refusals above, each with a test | none for the text inside an image of SVG, whose font may be one of the machine, nor for what a page does after ten seconds |

## Confirmation

- The tests of the package, with the unit tests; those of the command, in `task test:render`, which CI runs: they take 11 s and more.
- Increment 1 brings the package and its tests. `TestBrowserSetsTextByItsFontAlone`, the tests of the command and the limit of memory of `scripts/render` come with the command, and until then those risks have no mitigation.

## Critique

- `.ai-docs/reports/designs/2026-12-25-render-command/critique.md`. The strongest objection: broken and unfinished pages came out as finished images, which was the reason for this choice. The first draft drew at the load; this one waits for the timers and the files, and refuses what it cannot look into.

## Consequences

- One language in the module, until the Figma sync.
- A component enters `pages/` with its page, and is drawn with no line more.
- The images of reference, compared in CI, wait for the first component.

## Revisit when

- A second engine must be drawn, or the first image of reference is kept.
