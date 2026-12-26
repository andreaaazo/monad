<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A disk that gives no answer

A server starts from its good disks when another one opens and then never answers (ADR 0133).
Design: `claude_docs/reports/designs/2026-12-26-a-disk-that-gives-no-answer.md`, its increment 1.

## How it works

- `monad-disk-answers` (`answers.nix`) asks one leg, past the cache: 8 MiB at each end, 4 KiB at 63 places between,
  its first 4 KiB written back as they are, which md leaves unused, then `mdadm --examine`. The start and
  `monad-disks-return` run it. An error is an answer: md mends a bad sector.
- Silence is a reader killed at the limit, so exit code 137 alone. SIGTERM ends no read, and SIGKILL not always: the
  kernel holds the process until the disk answers.
- **The disk fails, not the leg.** With one open leg silent, all its legs stay out, unless no other disk holds the
  array: the start then uses what answers, and the screen says to leave the disk in. A leg that does not open in 60
  seconds is missing alone.
- The start (`arrays.nix`) asks every leg at once, for 90 seconds from the start of the unit, the 60 for a leg to open
  included. After 5 the screen names the disks it waits for; once it has chosen, each silent one, and the step.
- The step, `sudo systemctl restart monad-disks-return.service`, asks every leg of the disk again, 15 seconds each,
  after which the question ends, and adds it back by the rule of `return.md`. A restart of the server does not end
  while the disk is mute.
- With no disk that holds the system, the screen says so, and the server restarts by itself until one answers.

## The limits

| Limit | Why |
| --- | --- |
| 90 s, a leg | a sound disk can answer so late: ADR 0133 |
| 120 s, `monad-arrays` | a disk that goes mute as md starts its array holds `mdadm` |
| 150 s, the LUKS device | 60 more than the question, for slower hardware (ADR 0124) |
| 5 s, the stop of udev in the initrd | its worker is stuck on the disk, and the switch waits for it, twice |
| `KillMode=process`, both units | else systemd tries four signals on the stuck process, 21 s |
| `module.async_probe=1` | a disk mute as the kernel reads its partitions holds each module that loads, so the good disks too |

## Tests

- `module.async_probe=1` leaves the order of disks and cards to chance: a test names a disk by its serial, and a card
  with `virtualisation.interfaces`, by its MAC address (`tests/nodes.nix`).
- `test-disks-arrays`: what is asked, for how long, which disks stay out, each line of the screen.
- `return_test.go`: a disk with one silent leg stays out whole. nix-unit: the units and the kernel's line.
- `disks-mute`: a disk mute once open, from its first read, to writes alone, nothing written on it; the step brings it
  back; one asleep for 70 seconds stays in. `MUTE` is a count of bytes, past what the opening reads (14 MiB, both
  legs) and before the last question (48): so the speed of the machine does not move the silence. One more question,
  or another layout, moves it: read `query-blockstats` again.

## Open points

- A leg mute only between two of the places asked, 1 GiB apart on `r2d2`, or once its array runs, stalls the array:
  minutes on a real disk, until the kernel gives up; for ever on a virtual one.
- Not tried: a real disk that goes mute, a SAS card.
- `update-shut-out`, with its card named `cable`: to show ten green runs in a row on `main`, since the fault came by
  chance. A red opens #435 again by itself (`alert`); the next `/qa-analizza` counts the greens and takes this line away.
