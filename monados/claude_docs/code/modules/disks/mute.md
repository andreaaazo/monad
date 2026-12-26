<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A disk that gives no answer

A server starts from its good disks when another one opens and then never answers (ADR 0133).
Design: `claude_docs/reports/designs/2026-12-26-a-disk-that-gives-no-answer.md`, its increments 1 and 2.

## How it works

- `monad-disk-answers` (`answers.nix`) asks one leg, past the cache: 8 MiB at each end, 4 KiB at 63 places between,
  its first 4 KiB written back as they are, which md leaves unused, then `mdadm --examine`. The start and
  `monad-disks-return` run it. An error is an answer: md mends a bad sector.
- Silence is a reader killed at the limit, so exit code 137 alone. SIGTERM ends no read, and SIGKILL not always: the
  kernel holds the process until the disk answers.
- **The disk fails, not the leg.** With one open leg silent, all its legs stay out, unless no other disk holds the
  array: the start then uses what answers, and the screen says to leave the disk in. A leg that does not open in 60
  seconds is missing alone.
- The start (`arrays.nix`) asks every leg at once, for 90 seconds from the start of the unit, the 60 to open a leg
  included. After 5 the screen names the disks it waits for; once it has chosen, each silent one, and the step.
- The step, `sudo systemctl restart monad-disks-return.service`, asks every leg of the disk again, 15 seconds each at
  most, and adds it back by the rule of `return.md`, with no name too (`names.md`). A restart of the server does not
  end while the disk is mute.
- `monad-disks status` names each leg of a silent disk out of a running array, with the reason and the step. The unit
  leaves the names in `/run/monad-disks-silent`, until a restart, each `out` or `used`. It says to put a new
  disk in for one left out and still silent, when no other set may need it (`status.md`).
- Once a disk left out is back in the system, the status asks for the restart that starts the fast array; never before.
  For one in use it never asks: without root nothing says whether it answers again.
- With no disk that holds the system, the screen says so, and the server restarts until one answers.

## The limits

| Limit | Why |
| --- | --- |
| 90 s, a leg | a sound disk can answer so late: ADR 0133 |
| 120 s, `monad-arrays` | the choice takes 15 at most (`choice.md`); a disk that goes mute as md starts its array holds `mdadm` |
| 150 s, the LUKS device | 60 more than the question, for slower hardware (ADR 0124) |
| 5 s, the stop of udev in the initrd | its worker is stuck on the disk, and the switch waits for it, twice |
| `KillMode=process`, both units | else systemd tries four signals on the stuck process, 21 s |
| `module.async_probe=1` | a disk mute as the kernel reads its partitions holds each module that loads, so the good disks too |

## Tests

- `module.async_probe=1` leaves the order of disks and cards to chance: a test names a disk by its serial, and a card
  with `virtualisation.interfaces`, by its MAC address (`tests/nodes.nix`).
- `test-disks-arrays`: what is asked, for how long, which disks stay out, each line of the screen, the names for the
  status.
- `return_test.go`: a disk with one silent leg stays out whole. `main_test.go`: what the status says of one. nix-unit:
  the units and the kernel's line.
- `disks-mute`: a disk mute once open, from its first read, to writes alone, nothing written on it; the step brings it
  back; one asleep for 70 seconds stays in. `MUTE` is bytes, before the last question (48 MiB); in the first three
  starts a rule of udev reads the system's leg until then, so it gets no name (`names.md`).
- In the test servers a start partition has 30 seconds to appear (`server-nodes.nix`), 90 on a real one: a
  sound one took 1.5 to over 10 at load 35 (tried), and a deploy to a blank disk waits them all.

## Open points

- A leg mute only between two of the places asked, 1 GiB apart on `r2d2`, or once its array runs, stalls the array:
  minutes on a real disk, until the kernel gives up; for ever on a virtual one.
- Not tried: a real disk that goes mute, a SAS card.
- `update-shut-out`, with its card named `cable`: to show ten green runs in a row on `main`, since the fault came by
  chance. A red opens #435 again by itself (`alert`); the next `/qa-analizza` counts the greens and takes this line away.
