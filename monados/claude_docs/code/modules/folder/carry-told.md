<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the owner is told of a server

A PC that leaves its folder on a server (`carry.md`) says what that server fails at, with the step, until it does it again. `carry.go` holds
the words, `server.go` what it saw.

## Who is to blame

- **By facts, never by the words of a program**: who leaves a file may choose those.
- **This PC**: a key, room in its history, 1 GiB on its disk. It is asked only when this PC could not write, or a file did not open. Then each
  file has its tries again once that is mended.
- **The server**: all the rest. `sftp` ends with 1 when it cannot write, here or there, and with 255 when the server is off, refuses or goes
  (trial). To list and to leave files asks for no room here.
- **The name of a file is the hash of what it holds.** Another content is the fault of the server, or of who is in. The same content that does not
  open may be right: each new PC finds files sealed before it was in. So nothing is said of the server, and after a week `meet.md` says that the
  device is not heard.

## What is said, and when

| Said | Once |
| --- | --- |
| it does not let this PC in | the first time |
| it does not write its file (`refused`) | the first time; what the others left is taken all the same |
| it takes the file and has it no more (`losses`) | twice in a row: once is a server installed again |
| the file of a device is not whole there (`spoiled`) | its three tries of a day ended; one line for each device |
| it was never reached, or not for a week | the first time, or after the week |

- `losses` counts only rounds in a row: a PC that does not know this one yet takes its file away too, but once a day, and the next round
  puts it back.
- A file past 256 MiB is given up as the others, and is not `spoiled`: this PC cut it.
- The steps for a file that is lost or spoiled name the disk of the server, then a stolen PC: both look the same from here.

## What goes from a server

- The own file, only when a newer one takes its place, or when the history says that nobody else can open it. With the history lost, it stays: it
  may be the last copy.
- One of a device not in the folder, after a day. A day that begins later than now is of a clock that was ahead, and begins again.

## Open points

- A PC used once a day, beside one that does not know it for days, would read `losses` with no fault of the server. Not seen.
- A program killed for memory uses a try: a day at most.
