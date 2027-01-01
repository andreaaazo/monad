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
  The words allowed are in the test, by file: the two drivers of a USB disk, two examples in descriptions,
  the firmware taken away, the microcode, a parameter of AMD's driver, the cap of the compressed memory, the same on any machine.
- A maker, a driver or a processor off its lists passes, and so does a PCI number alone (`0x8086`), which reads as any
  constant.

## At rest

- `task bench:server`: `modules/boot/vm-test/wide.nix`, installed and started (`start_whole` of `wide.py`), beside a
  plain NixOS; the only benchmark of the whole role.
- The plain one has no encryption and no copy, where the spec gives it those of disko: stricter for us, and simple.
- Limits: 1% of one core; plain NixOS's and 10%, once the two are apart and by 0.2% of a core at least; 256 MiB beyond
  it on any machine, so 136 here: the table of zram takes 8 MiB at 2 GiB, and 128 from 32 GiB up.
- Why 0.2, beside the spec (the manager, by delegation): plain NixOS rests at 0.22%, so 10% is 0.02, and the windows of
  one machine alone differ by 0.07. It still sees 0.2% more, almost what plain NixOS takes whole.
- Both read the time from the processor (`tsc`), as a real machine: nixpkgs gives its tests `acpi_pm`, slow to read, and
  the gap was over twice as wide with it (trial). The five processors seen in CI have `tsc`; without it the run stops.
- It starts once the server is whole, so both rest from the same moment.
- **It does not see** what a program holds once a name resolves, as 31 MiB of chronyd until #538, nor `nix-leftovers`, off where
  the store is the PC's (`tests/nodes.nix`).
- The processor from `/proc/schedstat`: the time each processor ran a task, in nanoseconds. `/proc/stat` counts by the
  tick, and misses what is shorter.
- The memory in use: `MemTotal` less `MemAvailable` and less the free pages each processor keeps (`count:` of
  `/proc/zoneinfo`), which neither counts: they moved the plain one by 14 MiB from a start to the next, 0.3 without
  them (trial, four starts). What the firmware takes is in neither: UEFI leaves the server 86 MiB less than the BIOS
  of the plain one (their kernels' first lines).

## What it costs (S19)

The description of `monad.host.role.server` names each with what it pays for, and no number: those are in
`docs/benchmarks/` (a test), one run a page. Who said yes:

| Cost | Yes |
| --- | --- |
| names over TLS, 82 ms after a silence and not 35 | the user (`claude_docs/code/modules/network.md`) |
| slower disks, a small read that waits twice as long among them | the user (ADR 0231), not each number |
| the clock right after 5.2 s and not 0.3, by NTS | waits for the user |
| about 120 MiB more in use at rest | waits for the user |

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
- `monad-guard` looks each second at what runs, most of the gap of the processor in the trial; alone on a real machine,
  under 0.03% of a core (trial): not worth a change.
