<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the owner is told of a server

A PC that leaves its folder on a server (`carry.md`) says what that server fails at, and the step. `carry.go` holds the words, `server.go`
what it saw.

## Who is to blame

- **By facts, never by the words of a program**, which who leaves a file may choose.
- **This PC**: a key, room in its history, 1 GiB on its disk. It is asked only when this PC could not write, or a file did not open. Then each
  file has its tries again once that is mended.
- **The server**: all the rest. `sftp` ends with 1 when it cannot write, here or there, and with 255 when the server is off, refuses or goes
  (trial). To list and to leave files asks for no room here.
- **A file that does not come whole** is the fault of the server, or of who is in: its disk does not read it, as btrfs answers for a rotten
  block, or its content is not the hash in its name. One that comes whole and does not open may be right: each new PC finds files sealed before
  it was in. Of that one nothing is said, and after a week `meet.md` says that its device is not heard.
- **So this PC checks the hash of its own file before it leaves it**, and seals again one that its own disk spoiled or lost.

## What is said, and when

| Said | When |
| --- | --- |
| it does not let this PC in | the first time |
| it does not write its file (`refused`) | the first time; what the others left is taken all the same |
| it takes the file and has it no more (`losses`) | twice within a day, while it answers, until it kept one for a day: once is a server installed again |
| the file of a device does not come whole (`spoiled`) | the third time, whatever the days between; one line for each device |
| it was never reached, or not for a week | the first time, or after the week |

- **Each is of what the last visit saw**: a server that is off is told as off, whatever it did before.
- A loss is of a file that the server took: while it refuses, it loses nothing. A PC that does not know this one yet takes its file away too, but
  a day after it saw it, so never twice within one.
- A file that came from another server is asked for again where it was not whole, three times a day, until it is: the disk of that server
  matters before the day of a restore.
- Once this PC has left its file, a server that goes before it gives the others is not missed.
- A file past 256 MiB is given up as the others, and is not `spoiled`: this PC cut it.
- The steps for a file that is lost or spoiled name the disk of the server, then a stolen PC: both look the same from here.

## What goes from a server

- The own file, only when a newer one takes its place, or when the history says that nobody else can open it. It stays with the history lost, or
  with a device that this PC does not read, as of a newer version: it may be the last copy.
- One of a device not in the folder, after a day. A day that begins later than now is of a clock that was ahead, and begins again.

## Open points

- A file that lost its content on the server, with its name there, is seen by who takes it alone: with one PC and a stick, at the restore.
- Who is in may put garbage there by its own hash: nothing is said of it but, after a week, that the device is not heard.
- A server with a full disk keeps the files of who is out too: they go in the same batch, after the one that it refuses.
- A clock that was behind, then right, ends the day of a strange file at once.
- A program killed for memory uses a try, for a day at most.
