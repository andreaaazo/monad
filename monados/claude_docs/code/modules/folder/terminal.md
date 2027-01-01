<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What a new terminal says of the folder

`modules/folder/terminal.nix`. What it says is written by the look: `claude_docs/code/modules/folder/program.md`.

- Each new shell prints `notices.txt`, a line for each notice, whatever its kind. bash alone reads it:
  0.007 ms with nothing to say, 0.015 with three lines; `cat` takes 0.4 and `jq` 1.5 (measured, bash 5.3).
- `ExecStopPost`, `monad-folder <settings.json> stopped`, says a look that was killed, as past its memory, or that a fault of its own
  ended, by `EXIT_CODE`: `SERVICE_RESULT` is `success` for them too. One stopped by somebody leaves the lines of before.
