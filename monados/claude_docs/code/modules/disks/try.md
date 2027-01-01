<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the status says of the key stick

`readStick` and `TryStick`, `program/internal/sets/stick.go`: whether the stick of a server is there, and still opens the
system, before a restart needs it. Design: `claude_docs/reports/designs/2026-12-30-a-new-key-stick-for-a-server.md`, 5.

## How it works

- `monad-disks status` ends with the set `stick`, so the greeting names it when it is not whole. The status at the end of
  a `replace` leaves it out: it would call a good copy bad.
- **The look**: no partition has its PARTUUID. Nothing of it is kept: put back, the stick counts as before.
- **The try**, `monad-disks try-stick`, by `monad-disks-try-stick.service` each month, as only root reads the stick:
  - the words of a start, 4096 bytes, and `--disable-locks`, as the unit writes nothing but its result;
  - it writes nothing on the stick, so it does not wear it (inferred), and nothing on the disks;
  - it reads the stick itself: the last close of a partition drops its cache (`block/bdev.c`, 6.18.68).
- `/var/lib/monad-disks/stick.json` holds, as for a scrub, `full`, when the stick last opened the system, and `cut`, when it
  did not, until it opens it again: no date is compared, as a clock may be wrong.
- `monad-disks stick` keeps both too: it writes `cut` before it erases, so a power cut leaves no dead stick said whole. It
  tries again a stick that is said dead, before it erases it.
- While `stick` writes, a try of those seconds may end after it, and call the new stick dead. Run again, `stick` says that
  it opens, and keeps it.
- A try that was stopped, or that found no stick, keeps nothing: it says nothing of the key.
- `keys` counts what opens the system: past the two of the stick and the recovery passphrase, the status says how many,
  also when it is whole, as the owner may have kept the others, and names `stick`, which closes the older ones
  (`close.md`). A cut between the new key and that question shows so; a second slot of either of the two does too.
- With no try yet, or none in 35 days, the status ends 3, as for a late scrub, and names the unit to start. So does a
  server right after the update that brings this, until the first of the month.
- The unit has no capability and no network, and opens two devices, to read: the stick, and the array of the system. With
  no stick it starts, and fails.
- It may open sockets of `AF_ALG` alone, always: OpenSSL has no Adiantum, the cipher of a PC with no AES, so cryptsetup asks
  the kernel for it (`crypto_openssl.c:779`, 2.8.8). Without it each try calls a good stick dead (trial). The report of the
  PC does not decide it: disks formatted on one with no AES may move to another.

## Tests

- `try_test.go`: each line of the status, what each try keeps, how many keys; a `replace` says nothing of the stick.
  `greeting-test.nix`: a stick that is gone. nix-unit: the unit, its timer, `layout.json`.
- `disks-stick`, on Adiantum: the status with no stick, with the new one, and with one whose key changed; the unit in each.
  `disks-scrubbed`, on AES: the unit, and the timer, 40 days later. `disks-server`: a server with its passphrase typed and no stick.

## Open points

- The running system reads the stick with every driver it has, a start with `usb_storage` and `uas` alone: the restart that
  ends `stick` is the proof of the port.
- A half started from the menu shows its own results.
- A try takes the memory of an opening, up to 1 GiB. One that fails for want of it counts as a stick that does not open:
  its journal says so, and `stick` tries again.
- The kernel means to drop `AF_ALG` (`v2.8.7-ReleaseNotes` of cryptsetup): on Adiantum the try then needs a mapping of its
  own, and more rights. `disks-stick` turns red first.
- A try that fails while a version is on trial has it refused (`boot/confirm.md`), as each unit that fails then.
