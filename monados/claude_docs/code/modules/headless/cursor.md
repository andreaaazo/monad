<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The cursor of a server's console

- The console draws a cursor that blinks each 200 ms, for ever: half of a server's wakeups once `monad-guard` is quiet (CI). On a
  server it is a block that stands still, seen at a passphrase and at a login (trial, with its kernel).
- `vt.cur_default` adds 16, drawn as text, 119 in the second byte, the colours inverted, and 2, the usual shape
  (`vga-softcursor.rst`). Each matters: with no colours it is not seen (`bitblit.c`); with 1, no shape, the kernel blinks again after a
  change of console or a screen that wakes up (trial; `set_cursor` of `vt.c`).
- Rejected: `cursor_blink` in sysfs, which the kernel drops until the first text takes the screen (`fbcon.c`); `consoleblank` and a
  hidden cursor, which hide what the screen is for.
