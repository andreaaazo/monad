<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The server at home: its parts, its rest, its costs

What the spec asks of the role on every hardware beyond its settings (`claude_docs/code/roles.md`).

## It names no part of a machine

- `roles/parts-test.nix` reads the roles of a server and each slice they turn on, even in part, as by `folder.carry`:
  Nix, Go, Bash and GRUB's menu, without tests and benchmarks.
- Of the slices on in part it leaves out, by name, the files of a workstation that name a part. So a new file is read.
- It fails naming the file and the word: a maker, a driver, a model of processor, a PCI number, a network interface,
  a disk by its letter, a setting that holds a count of processors or an amount of memory.
- `modules/disks/cards.nix`, the one list of the drivers of disk cards, is not read: its names are refused elsewhere.
  The words allowed are in the test, by file: the two drivers of a USB disk, two examples in descriptions,
  the firmware taken away, the microcode, a parameter of AMD's driver, the cap of the compressed memory, the same on any machine.
- A maker, a driver or a processor off its lists passes, and so does a PCI number alone (`0x8086`).

## At rest

- `task bench:server`: `modules/boot/vm-test/wide.nix`, installed and started (`start_whole` of `wide.py`), beside a
  plain NixOS ("Open points").
- Then a third machine enters both by SSH: an empty command, and the first after a restart, from the kernel on, with no
  firmware and no menu; ours alone opens disks and asks for an address.
- These, and how often a task ran, have no limit yet: twice the worst, after thirty runs.
- Limits: 1% of one core; plain NixOS's and 10%, once 0.2% of a core apart; 256 MiB beyond
  it on any machine, with what zram takes from 16 GiB up (`memory.md`), and 136 here, near the 120 of today, or a fault of 31
  passes. Both miss the journals ("Open points"). From 4 GiB up `MemAvailable` takes 28 more from whoever holds more cache (`show_mem.c`; CI): not in use.
- Why 0.2: 10% of plain NixOS is 0.02, and the windows of one machine differ by 0.07 (the manager).
- Both read the time from the processor (`tsc`): with the `acpi_pm` of nixpkgs' tests the gap was over
  twice as wide (trial). Without `tsc` the run stops.
- **It does not see** what a program holds once a name resolves, nor `nix-leftovers`, off where
  the store is the PC's (`tests/nodes.nix`).
- The processor from `/proc/schedstat`, in nanoseconds: `/proc/stat` misses what is shorter than a tick.
- The memory in use: `MemTotal` less `MemAvailable` and less the free pages each processor keeps (`count:` of
  `/proc/zoneinfo`), which neither counts: they moved the plain one by 14 MiB from a start to the next (trial). What UEFI
  takes, 86 MiB more than BIOS, is in neither.

## What it costs (S19)

The description of `monad.host.role.server` names each with what it pays for, and no number: those are in
`docs/benchmarks/` (a test), one run a page. Who said yes:

| Cost | Yes |
| --- | --- |
| names over TLS, 82 ms after a silence and not 35 | the user (`claude_docs/code/modules/network.md`) |
| slower disks, a small read that waits twice as long among them | the user (ADR 0231), not each number |
| the clock right 5.2 s after a start, not 0.3; an hour lost while it runs, in half a day (ADR 0269) | waits for the user |
| about 120 MiB more in use, 190 with 32 GiB (computed) | waits for the user |

## What it does not stop

- Who takes the machine and its stick together reads the data: the user accepts it (ADR 0231).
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

- The spec gives the plain NixOS the encryption and the copies of disko: the gap would then be that of the slices alone,
  not also of LUKS, md and seven more disks, and both limits would say more.
- The journals of dm-integrity stay in RAM: 4 MiB a disk in the test, 64 on a real one (its source). The format fixes
  their size: chosen before the first server.
- `monad-guard` still looks each second: to wait by inotify costs 85 lines in what brings a server back.
