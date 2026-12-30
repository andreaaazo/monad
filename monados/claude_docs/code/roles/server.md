<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The server at home: its parts, its rest, its costs

What the spec asks of the role on every hardware beyond its settings (`claude_docs/code/roles.md`).

## It names no part of a machine

- `roles/parts-test.nix` reads the code of the roles of a server and of each slice they turn on, taken from the
  evaluated configurations, so a new slice is read by itself: Nix, Go, Bash and the menu of GRUB, without tests and
  benchmarks. A switch inside a slice is not looked at: its file, as `modules/power/server.nix`, is added by hand.
- It fails naming the file and the word: a maker, a driver, a model of processor, a PCI number, a network interface,
  a disk by its letter, a setting that holds a count of processors or an amount of memory.
- `modules/disks/cards.nix`, the one list of the drivers of disk cards, is not read: its names are refused elsewhere.
  The words allowed are in the test, each with its file: the two drivers of a USB disk, two examples in descriptions,
  a firmware taken away, a parameter of AMD's driver, the cap of the compressed memory, the same on any machine.
- A maker, a driver or a processor off its lists passes, and so does a PCI number alone (`0x8086`), which reads as any
  constant.

## At rest

- `task bench:server`: `modules/boot/vm-test/wide.nix`, installed and started (`start_whole` of `wide.py`), beside a
  plain NixOS; the only benchmark that runs the whole role.
- A benchmark and not `test:host`, which has no plain NixOS beside it, and measures nothing at rest.
- The plain one has no encryption and no copy, where the spec gives it those of disko: stricter for us, and simple.
- It starts once the server is whole, so both rest from the same moment.
- The processor from `/proc/schedstat`: the time each processor ran a task, in nanoseconds. `/proc/stat` counts by the
  tick, and misses what is shorter.
- The memory in use: `MemTotal` less `MemAvailable`. What the firmware takes is in neither: UEFI leaves the server 86 MiB
  less than the BIOS of the plain one (their kernels' first lines).

## What it costs (S19)

The list is in the description of `monad.host.role.server` (`docs/options.md`), as costs. Who said yes:

| Cost | Yes |
| --- | --- |
| names over TLS, 82 ms after a silence and not 35 | the user (`claude_docs/code/modules/network.md`) |
| slower disks, a small read that waits twice as long among them | waits for the user, before the first server (ADRs 0113, 0119) |
| the clock right after 5.2 s and not 0.3, by NTS | waits for the user |
| about 100 MiB more in use at rest: 95 on three disks (trial, two runs) | waits for the user |

## What it does not stop

- Who takes the machine and its stick together reads the data (ADR 0037): waits for the user's yes.
- Who is already on the house's network can hold every login that waits, and keep the owner out while it lasts: no
  data, no access. OpenSSH works so (`MaxStartups`). Unplug it, or use the server's screen: there `monad-boot
  confirm` refuses, and a version on trial goes back, or stays by `nh os boot --install-bootloader`, unchecked.
- Someone at the keyboard: ADR 0048.

Left out, as it answers no threat:

| What | Why |
| --- | --- |
| kernel lockdown | `root` holds the keys of the start (ADR 0027) |
| TPM2 | with no measured start, it opens a stolen machine |
| a password of the firmware | a thief reads the stick on another PC |
| auditd, AIDE | who becomes `root` erases what they say |
| lists of algorithms | NixOS's put the post-quantum exchange first |

## Open points

- `bench:server` has never run: no number at rest is known, and its limits (1% of one core, plain NixOS's and 10% once
  clear, 136 MiB beyond it here, 256 with the table of zram at its largest) are the spec's, not yet seen to hold.
- In a trial on a busy PC the last window, 80 s after the start, gave 0.60% of a core and 0.45 on plain NixOS, too early
  and too noisy to count: under 1%, but the 10% may turn red. A red first run writes no page and only warns (ADR 0092),
  so someone reads it; a floor for the 10% is the user's.
- Its time in CI is a guess, 15 minutes or a little more: `server-wide` took 16.5, 6 of them to build, with three more
  starts and no rest. The first run says.
