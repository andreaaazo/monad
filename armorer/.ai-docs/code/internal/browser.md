<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/browser

Opens a page in the pinned browser, reads what it holds and prints it (ADR 0140). It names no
theme, look or path of Armorer (principle 12). Today two tests use it, of the style sheet and
of the faces: `.ai-docs/code/tokens/tests.md` and `.ai-docs/code/fonts.md`. The pin of the browser,
its libraries and what it costs are in `.ai-docs/code/scripts.md`.

## How it works

- `Start(ctx, folder, settings)` runs the browser, which lives until `Close` or until the context
  ends. **The caller gives the limit of time**, and joins `ctx.Err()` to what `Close` says: the
  browser knows only that it was killed, by a limit or for its memory. The tests give a minute.
- `Open(address, window)` loads a page in a window of that size and waits for its `load`, then for
  its fonts, one that a script asks for at the `load` included. What a timer brings later is not
  waited for. A side of 0 leaves that side to the browser, whose window is 800 by 600 (tried).
- `Evaluate(script, result)` runs a script in the page, waits for its promise, and decodes what it
  gives. The test of the style sheet reads its report so, after the print: the page can say what it
  saw while it printed.
- **The browser is the first `chrome-headless-shell` of `PATH`,** and `Start` does not ask which:
  the package names no file of the project (principle 12). The tasks put the pinned one first; a
  `go test` by hand may find another. `TestBrowserIsThePinnedOne` asks the browser its version, and
  looks for it among the pins of `mise.toml`: an update moves it by itself.
- `Print()` gives the PDF, on A4 unless the page asks for another sheet by `@page`, without its
  grounds: what a reader gets who changes nothing.
- **It speaks through a pipe** (`--remote-debugging-pipe`): the browser reads JSON on its file 3 and
  answers on its file 4, each message ended by a zero byte. So no port is open, and closing the
  pipe ends the browser. The commands are those that the pinned binary serves at `/json/protocol`
  (`.ai-docs/sources.md`). Closing it does not end a browser that waits inside a call of the
  system, as on a named pipe that nobody writes (seen): the limit of the caller does.
- **What a page asks for and does not get, and what its scripts throw, is an error, and stays:** a
  missing image, script, style sheet or font, and an exception with its file and line. The first
  command after it says it, and so does each later one, also when the browser refuses the command,
  or ends before it is asked or answers: a page with a fault never looks right. That browser opens
  no other page, and what a later script throws is not said beside it (tried): a page after a
  faulty one takes a new `Start`. A warning of the browser, as on a word of the viewport that it
  does not know, is no fault.
- **A page that cannot be opened, or that breaks the browser while it loads, is said with its
  address,** and does not stay: the next page opens.
- **A page may log or throw half of a pair of UTF-16,** as `"\ud83d"` alone, and the browser sends it
  as it is. Each read of what it sends takes it (`AllowInvalidUTF8`), what `Evaluate` gives
  included, with U+FFFD in its place: by its default the reader refused the whole message, and a
  page that throws such a text was printed as if it were right.

## The switches

- `--no-sandbox`, since Ubuntu blocks the browser's own sandbox for a program with no profile:
  without the flag it does not start (tried). So only pages of ours are opened.
- `--blink-settings`, given by the caller: `preferredColorScheme`, 0 for dark and 1 for light,
  `forceDarkModeEnabled` and `inForcedColors`. They are names inside Chromium that may change, and
  one that does nothing gives no error: the page says what it sees, and a test of the style sheet
  fails when one of them does nothing (tried on each; an imposed dark on a dark system changes no
  computed value, so there it is not seen).
- **Nothing of the network is reached** (`--host-resolver-rules`): a page of the network does not
  open, and a name, a bare address, `localhost` and a WebSocket are all stopped, on a server that
  listens on the same machine too (tried on 159.0.8154.112 on 2026-12-25). Each one is a fault of
  the page. WebRTC got out all the same, with packets of UDP, until
  `--force-webrtc-ip-handling-policy=disable_non_proxied_udp`. A test listens for each of the two.
- **It stays out of the desktop session** of a developer. It gets an address of D-Bus where nothing
  listens, and its own folder as `XDG_RUNTIME_DIR`: without them it called the bus of the session,
  and opened the file of `dconf` there to write. One call to the bus of the system is left, and a
  read of the user's `dconf` (traced on 2026-12-24). A new `HOME` would close that too, and double
  the time of the test. The profile is in the same folder, which the caller deletes. A test holds
  the three paths, on a program that stands in for the browser and says what it is given: it does
  not see what the browser does with them.
- `WaitDelay`, a second, ends the wait for the children that a stopped browser leaves behind,
  which would otherwise hold the test after its limit (tried with a program that does it).

## What it does not see

Each was tried on 159.0.8154.112 on 2026-12-25. The test of the style sheet meets none of them; the
first three are refused by name with the command that draws ("Open points").

- **A page that is missing inside a frame** is no fault: the browser logs nothing for it.
- **A font whose file is there but is no font** is only a warning, so the text is drawn in a font of
  the machine.
- **A file that is missing in an `<object>` or an `<embed>`, and an image whose bytes are no image,**
  are no fault either, at `Open`, at `Print` or later.
- **An exception of a worker** may come after `Open`, and after a `Print` made at once. The next
  command says it.
- **A page that breaks the browser once it is open** is said by the next command. When that is
  `Open`, the fault looks like one of the page it was to open; asked again, it opens.
- **A page that asks with `alert()`, that goes to another address while it loads, or the same page
  opened again at a `#fragment`,** never says the `load` that `Open` waits for. It ends at the
  limit of the caller, as an error that names no cause but that limit.

## What no test holds

- `WaitDelay`: it acts only when the browser leaves a child behind.
- The words of an error that nothing here can cause: a pipe that the system refuses, a command
  that is no JSON.
- That each of the first commands of a run stops it: a fault there is said by the next one too.

## Open points

- What only the command that draws needs comes with it: a picture, the time of the page, its fonts,
  a script before those of the page (`.ai-docs/reports/designs/2026-12-25-render-command.md`,
  "Plan", 2).
- **A wrong weight of a font is no fault,** as found while the command was designed: when each file
  of Barlow is declared with the same range of weights, ordinary text comes out in Thin, and the
  page passes. Not tried here. The proof that is missing, due with the command: such a page, drawn
  on the pinned browser, and then the test that refuses it by name, or the decision to leave it.
