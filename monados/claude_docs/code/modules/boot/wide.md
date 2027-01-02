<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A server on any hardware

`server-wide`, of `vm-test/wide.nix` and `wide.py`: the machine "Wide" of the spec, and the only
slice test with the whole role (`nixosModules.default`), as a host has it.

## The machine

- 4 processors with AES, 2 GiB, no graphics card, two network cards of two makers, each on its network with
  a DHCP of its own.
- Eight disks, in the sets the installer would choose: two NVMe, one of 4096-byte sectors, `fast` on btrfs; two SSD
  on AHCI and four hard disks on a MegaRAID SAS card, `large`, with three copies of the metadata.
- The driver of the SAS card is held back until `monad-arrays` says which disks it waits for, and no start may
  miss one.
- The names of the disks are those udev gives by itself, with no rule of the test.
- Its report is `vm-test/wide.json`, a file as a host's: CI's list reads none that `builtins.toFile` wrote.

## What it proves

- The start: who logs in and types `sudo` over each network; every start partition and both data mounted; the three
  sets `whole`.
- A service of trial (`vm-test/service.nix`), in a second version, with nothing of the base changed: its state on
  `/persist/large`, a secret, a port. All three are there after two restarts, over both networks; back on the first version, the port drops
  who asks, as the firewall does.
- The wait for many disks: at the second of those restarts each LUKS takes 12 s, one at a time, past systemd's 90, and
  the data mount all the same (`claude_docs/code/modules/disks/server.md`).
- One disk alone, and other parts: `boot-server`, `boot-parts` (`server.md`). From 1 to 12 disks: nix-unit
  (`claude_docs/code/roles.md`) and `test-installer-shapes`.

## In the cloud

`update-cloud-faults`, a piece of `vm-test/cloud.nix`: the machine of `update-cloud` (`way-back.md`) installed again, since one test of both
would pass 15 minutes (ADR 0140).

- A version that no key enters, then one whose `sudo` refuses, go back with no restart. They are in `vm-test/faults.nix`, of
  `update-shut-out` too.
- A trial whose start fails before the passphrase panics, restarts, and the version before asks again.
- The service above, on `/persist/fast`, in a version with a service and a mount that fail: who enters finds the three after a
  restart, and after a panic of the server that runs. The first version, by a switch, drops who asks.

## Traps

- The driver adds `panic=1` and `boot.panic_on_fail` to the line of each machine, after ours, so the last one counts: a panic restarts even with
  our words gone. `ownWords` of `faults.nix` takes the driver's off the version that panics, and `restarts_by_panic` counts our 10 seconds
  on the clock of the PC, from the panic to the firmware, and forgives one to a line heard late. A firmware that took 8 would hide the
  driver's 1: that of CI takes 6 at most (log).
- No line of a panic is sure, so the step hears the first of four. Until the other processors stop, what systemd writes mixes with the kernel's,
  letter by letter (trial). After, a processor stopped with the lock of the console keeps it, and only `Rebooting in 10 seconds` is not written
  past it (`kernel/panic.c`, 6.18.71; inferred from a log of CI). `end Kernel panic` is neither mixed nor lost: written last, past the lock.
- QEMU's `megasas` says it takes writes with FUA and refuses them (`DID_BAD_TARGET`; `dd oflag=direct,sync` on the bare
  disk, trial): dm-integrity could not format. `dpofua=off` makes the kernel flush instead. Its `Unit Not Ready` is noise.
- Each start leaves out the six spares of `md_system`, whole, and `monad-disks-return` adds them back (ADR 0124): a
  disk that came too late is the one that `is not here, or gives no answer`.
- A service makes its folder on `/persist/<set>` when it starts, after `RequiresMountsFor`: `systemd.tmpfiles`
  comes before a `nofail` mount, and wrote under it (trial).
- `core/vm.nix` is off, since it gives the same `system.build.vm`, and `core/true-keys.nix`, for the quick keys (ADR 0143).
- The driver sets `DefaultDeviceTimeoutSec` to 300 (`test-instrumentation.nix`), 90 on a real machine: a wait too
  short for a device shows only where a test sets it back.

## Open points

- Not tested: real hardware, `mpt3sas`, a card that hides its disks behind a RAID of its own.
- True argon2id keys, 1 GiB each to open, on a server of 2 GiB with many disks.
