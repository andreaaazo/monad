<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/browser

Opens a page in the pinned browser, reads what it holds, draws it and prints it. It is what the
tests of the style sheet, of the faces and of the three canvases open the browser with, and it holds
what they use and no more: `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/fonts.md`, and `slide.md`
and `cover-and-sheet.md` of `.ai-docs/code/docs/`. It names no theme, look or path of Armorer
(principle 12). The library `chromedp` speaks to the browser (ADR 0155); ours are the switches, the
faults of a page and their words. The pin of the browser, its libraries and what it costs are in
`.ai-docs/code/scripts.md`.

## How it works

- `Start(ctx, folder, switches)` runs the browser, which lives until `Close` or until the context
  ends. **The caller gives the limit of time,** and joins `ctx.Err()` to what `Close` says. The tests
  give a minute.
- `Open(address, width)` loads a page in a tab of its own, closes the one before, and waits for the
  `load`, then for the fonts, one that a script asks for at the `load` included. What a timer brings
  later is not waited for. A width of 0 leaves the window to the browser, 800 by 600.
- **`OpenOnPhone(address, width)` does the same as a phone would,** by the emulation of the browser. A
  narrow window is no phone: there the line of the `viewport` counts for nothing, and a page without it
  passes, while a phone of 390 px lays it out 980 px wide (seen, 2026-12-30).
- `Evaluate(script, result)` runs a script in the page, waits for its promise, and decodes what it
  gives. The test of the style sheet reads its report so, after the print: the page can say what it
  saw while it printed.
- `Print()` prints the page and keeps no sheet: the page says what it saw.
- `Capture()` gives the whole page as a PNG, what stands past the window too, one pixel for each px
  of CSS. The library calls it a full screenshot: a quality of 100 is what makes it a PNG and not a
  JPEG.
- **The browser is the first `chrome-headless-shell` of `PATH`,** and `Start` does not ask which: the
  package names no file of the project (principle 12). The tasks put the pinned one first; a `go test`
  by hand may find another. `TestBrowserIsThePinnedOne` asks that program its version, and looks for it
  among the pins of `mise.toml`: an update moves it by itself.
- **It speaks through a pipe,** the default of the library: no port is open. The browser dies with the
  program that started it, also when that one is killed (seen on Linux).
- **What a page asks for and does not get, and what its scripts throw, is an error, and stays:** a
  missing image, script, style sheet or font, and an exception with its file and line. The library
  only tells the events; the package makes them faults. The command during which it happens says it,
  since events and answers come in one queue, and so does each later one: a page with a fault never
  looks right. The exception of a script in a file of its own comes with no object: only its words,
  its file and its line. The library gives a nil there, which stopped the whole test program until
  we took it. That browser opens no other page: a page after a faulty one takes a new `Start`. A
  warning of the browser, as on a word of the viewport that it does not know, is no fault.
- **A page that goes to another address is a fault too,** by a script, a timer or a `refresh`: the
  library follows it, and the other page would pass for the one asked. The package hears each
  navigation of the tab, so no command reads the other page with no word. Sometimes `Open` says only
  that the page navigated, and the next command says where. A page that goes to a part of itself, by
  a `#`, or that loads itself again, is not refused.
- **A page that breaks the browser is said at once,** and so by each command until the next `Open`,
  which works. Before the first `Open` there is a blank page, and one that breaks it ends the
  browser. By itself the library waits for ever, so the package listens for the crash.
- **A tab lives as long as the first context that runs in it.** A command under a context of its own,
  run first, closed the tab at its end, and the next one waited for ever (seen).
- **Once the context has ended, a command on a page names its end,** by hand or by a limit of time,
  after the faults that the page had, unless the page broke the browser. The package asks the context
  that it was given, since the words of the library may be false. Go ends the context of the browser
  first and the one of its page just after. A command that waits for an answer in between hears from
  the library that the connection to the browser is lost and the context "canceled" (seen once, in CI,
  on 2026-12-30), also when it was a limit of time that passed (tried).
- **A browser that dies by itself is said until the context ends,** as "signal: killed", and no longer
  after. When the system takes more than a second to tell of the death, the library says only that the
  context is "canceled", or that the connection is lost too, while the context of the caller lives.
- **`Close` may say nothing of the end of the context:** when it comes while `Close` waits for the
  browser to go, there is no error (tried on 2026-12-30). So the caller joins the one of its context.
- `Close` is called once: a second one panics, in the library. A start has a limit of the library too,
  30 s.

## The switches

None of the usual ones of the library is taken. The package gives its own, and the caller more, by
name; the ones of the package are written after them, so that a caller cannot open the network or move
the profile. `TestBrowserKeepsItsFilesInItsFolderAndSaysWhyItStops` tries it on the profile.

- `NoSandbox`, since Ubuntu blocks the browser's own sandbox for a program with no profile: without
  it the browser does not start (tried). So only pages of ours are opened.
- `blink-settings`, given by the caller: `preferredColorScheme`, 0 for dark and 1 for light,
  `forceDarkModeEnabled` and `inForcedColors`. They are names inside Chromium that may change, and
  one that does nothing gives no error: the page says what it sees, and a test of the style sheet
  fails when one of them does nothing (tried on each; an imposed dark on a dark system changes no
  computed value, so there it is not seen).
- Two more that callers give, read on the source of Chromium 159.0.8154.112 on 2026-12-30:
  `font-render-hinting`, `none`, `slight`, `medium` or `full`, the default of the headless browser, which
  moves the letters to whole pixels and so changes their widths; and `disable-blink-features`, a list of
  names of `runtime_enabled_features.json5`, as `CssTextFit`. A name that does not exist gives no error.
- **For an image that is the same on each machine, a caller gives two:** `font-render-hinting`,
  `none`, and `disable-lcd-text`. Without them the letters follow the configuration of the fonts of
  the machine (`FONTCONFIG_FILE`, tried on 2026-12-30). An empty configuration is no way: with no
  font on the machine the browser drew no letter of ours, on a page of four faces, and gave no
  error.
- **Nothing of the network is reached** (`host-resolver-rules`): a page of the network does not open,
  and a name, a bare address, `localhost` and a WebSocket are all stopped, on a server that listens
  on the same machine too (tried on 159.0.8154.112 on 2026-12-25). Each one is a fault of the page.
  WebRTC got out all the same, with packets of UDP, until
  `force-webrtc-ip-handling-policy=disable_non_proxied_udp`. A test listens for each of the two.
- **It stays out of the desktop session** of a developer. It gets an address of D-Bus where nothing
  listens, and its own folder as `XDG_RUNTIME_DIR`: without them it called the bus of the session,
  and opened the file of `dconf` there to write. One call to the bus of the system is left, and a
  read of the user's `dconf` (traced on 2026-12-24). The profile is in the same folder, which the
  caller deletes. A test holds the three paths, on a program that stands in for the browser and says
  what it is given: it does not see what the browser does with them.

## What it does not see

Each was tried on 159.0.8154.112. The tests of the style sheet and of the faces meet none of them.

- **An exception of a worker** may come after `Open`, and after a `Print` made at once. A later command
  says it. What comes after the last command on a page is not said: the next `Open` leaves that page.
- **An event that the library cannot decode** is a line of its log, and no fault. The shape of one
  changes only with an update of the browser or of the library, and `TestBrowserNamesWhatFailsInAPage`
  runs on both: it is red when a fault of a page is not heard.
- **A page that is missing inside a frame** is no fault: the browser logs nothing for it.
- **A font whose file is there but is no font** is only a warning, so the text is drawn in a font of
  the machine.
- **A file that is missing in an `<object>` or an `<embed>`, and an image whose bytes are no image,**
  are no fault either.
- **A page that asks with `alert()`** never ends its load. It ends at the limit of the caller, as an
  error that names the page and no cause but that limit.

## What no test holds

- That the end of the context falls by itself between the browser and its page: a test holds that
  moment by hand, and a clock of 100 ms in another meets it by chance.
- That a start that fails, or a `Close`, lets go of all that the library keeps: the browser is gone
  by then, and its context ends with the one of the caller.
- The end of a message, after the words that the tests read.
- Two guards against an order of events that no trial gave: one of the blank page of a new tab that
  comes late, taken for the page asked, and one of the last page that comes as the next opens.
- The height of the window, which is left to the browser: nothing here reads it.

## Updates

- `chromedp` moves in a pull request of Renovate of its own, and `cdproto`, the types of its protocol,
  only with it: Renovate proposes none of them alone (`../monados/claude_docs/topics/ci/renovate.md`).
  The third module, `go-json-experiment/json`, is indirect, and moves with `chromedp` too.
- The types may be of a newer protocol than the browser: 161 against 159 today. With 0.25.0, whose
  types are of 162, the 24 commands that the tests made it send were all in the protocol that the
  pinned browser serves, with their parameters, and none deprecated (compared on 2026-12-29).

## Open points

For the command that would draw pages, which waits for the first component (ADR 0155). Seen while it
was written, on 2026-12-29:

- **A wrong weight of a font is no fault.** With each file of Barlow declared for the weights
  `100 900`, text of weight 400 came out in Barlow Thin, and the page passed. The browser can tell: its
  event `CSS.fontsUpdated` gives the axes of each file that it loads, and one with no `wght` has one
  weight, so that range is false. It does not say which weight. `fonts/fonts.css` alone declares our
  faces, and its test holds each line.
- **Two holes in a check of the fonts that asks for each element of the page:** inside a closed shadow
  root, text in a font of the machine four levels down, and a canvas, both passed with no word. The
  whole tree has them both, by `DOM.getDocument` with `depth` -1 and `pierce`.
