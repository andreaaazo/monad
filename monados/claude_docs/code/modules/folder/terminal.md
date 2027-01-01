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

## The line before a switch

A switch makes root of what another device wrote, whatever its owner switches for. So each line that ends with `nh os switch` says who changed
what since the last one, and how to read it (`internal/look/news.go`, `internal/history/since.go`).

- `refs/monad/runs` is the state to compare with. **It moves at a switch alone**, to the first state that made what this machine keeps: what
  changes no machine today stays told, as a later change may be what wakes it, and so does what comes while the switch builds.
- A file is of each device that wrote it, not of the last one. Of a join, Git makes it again (`--diff-merges=remerge`), and who made it is told
  for what differs; of a join of more than two it does not, so there for all that differs from one side.
- First `flake.nix`, then its lock, then the files of this machine. Three names for each device, then how many more. A name with more than
  letters is quoted, and ends at 80: a file could be named as the rest of the line.
- `git diff --text … | less -+R -U`: NixOS has `LESS=-R`. Else a color hides a line, a backspace takes letters away, and a `.gitattributes`
  makes a file binary (trials).
- What cannot be told stops no look: the line says so, and asks to read.
- On a new PC there is nothing to compare with until its first switch, and after a way back to the system of before nothing came: the line names
  nobody.

## Open points

- The evaluation sees the folder without its `.git`, and `nh` with it: a `flake.nix` that asks for it makes another machine there. It is told,
  as it changed `flake.nix`, but not that it does so.
- While the owner writes, a look says nothing for a minute, this line neither.
