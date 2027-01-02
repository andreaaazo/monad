<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The cursor of a server's console

- The kernel draws the cursor of a graphic console again each 200 ms, for ever: 290 works and about 800 wakeups a minute, of the 3470
  of a server in the cloud (CI, two pairs from a cold start). On a server it is a block that stands still, seen after a question and its stars (trial, its kernel).
- `vt.cur_default` adds 16, drawn as text, 119 in the second byte, the colours inverted, and 2, the usual shape
  (`vga-softcursor.rst`). Each matters: with no colours it is not seen (`bitblit.c`); with 1, no shape, the kernel blinks again after a
  change of console or a screen that wakes up (trial; `set_cursor` of `vt.c`).
- Rejected: `cursor_blink` in sysfs, which the kernel drops until the first text takes the screen (`fbcon.c`); `consoleblank` and a
  hidden cursor, which hide what the screen is for.
- On a text console of VGA, a start by BIOS until the card's driver loads, the card itself still blinks in the block: no work of the
  kernel.
- `test:host` reads `cursor_blink` of `fbcon` after a change of console: 1 is the work back, -1 no graphic console.
