<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the installer opens a server

`opened.go` and `internal/mirror`, for `installer enroll` on a server (ADR 0157). The system of a server
is found by the label of its partition (`System` of `internal/machine`): its host is on the disks.

## The look, which writes nothing

- Each system part is opened over a layer: `dmsetup` makes a snapshot of the partition whose changes go to
  a sparse file on the ISO, in memory. What replays a journal writes there: the disk stays the same, byte
  by byte (trial, `cmp` of whole images). 256 MiB hold the largest journal, of 64.
- `integritysetup open --allow-discards`, as the server opens it. Without it each trimmed block reads as
  damaged, and `mdadm --examine` finds nothing (trial): `dm-integrity.c` gives it a tag of its own.
- No whole copy: no active place, no state of the others, a copy cut halfway, or a disk still listed that
  answers no more. Only a layer that the ISO cannot make stops the look.

## Which disks are used

- `Newest` goes by the events that md counts, never by the clock, which the screen gives as the server's.
- A copy is used with the newest when each counts the other as present and their events differ by one at
  most: a power cut falls between two writes.
- An older copy that never worked alone is left out, and the screen says why.
- A copy that worked to its end with a disk that is not here, or does not read, cannot know whether that
  one went on (`Lacks`): the screen says so and asks, before a disk is opened.
- It stops at two copies that each worked alone, at the disks of two servers, and at a workstation's
  beside a server's: the screen lists each disk with what it knows of it.

## The opening

- The layers are closed first, then the chosen parts are opened for real and `mdadm --assemble --run`
  starts them, one alone too: the server takes the other back at its next start (trial).
- The mounts have `nodiscard`: the server opens a hard disk without discards, and reads no trimmed block.
- Every exit closes what was opened, the last first. An `enroll` that stops writes nothing.
