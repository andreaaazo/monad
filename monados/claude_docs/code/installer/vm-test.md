<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# installer/vm-test

The tests of the installer in virtual machines, and the fast one of its answers. That of the
whole ISO: `claude_docs/code/installer.md`.

## Files

| File | What it holds |
| --- | --- |
| `node.nix` | the machine of the two slices: the modules of the ISO, with no image, and a repository with the hosts and the people of the test |
| `workstation.nix` | `installer-workstation` |
| `server.nix`, `pair.json` | `installer-server`, and the layout the installer must write for its two disks |
| `with-server.nix` | offers the role `server`, which `notYet` of `schema.nix` still hides |
| `machines.nix`, `hosts.nix` | `task test:iso` |
| `steps.py` | the steps of the three, and the answers to the questions |
| `answers.py`, `answers-test.nix` | gives the same answers to the real interview, in `test:unit` |

## installer-server

- The least machine of a server: 2 threads with no AES, 4 GiB, a SATA SSD of 40 GB, a wired card
  with nothing behind it. Beside it an NVMe disk, and one that is never chosen.
- `installer prepare` runs twice, for the one disk and for both, up to a `host.nix` that evaluates,
  equal to `pair.json`. An invented person is not offered.
- `installer install` then answers every screen as an owner does, the passphrase read from the
  screen. md copies at 20 MB/s at most until the system is written, so that the second disk surely has
  no start yet; then at its own speed, and both partitions end with the same files. The slower disk is
  `write_mostly` in both arrays, the disk not chosen keeps its
  first bytes, the passphrase opens both arrays and is in no file kept, and the server holds the
  folder of its own host alone.
- A second machine then starts from those disks and that stick, and the owner
  enters by SSH: both arrays are whole and the fast data open within 15 minutes, then every service
  runs, or the test prints the log of each failed one. Its screen shows the identity and the MAC that
  the installer gave, and a login the state of the disks, at times past the echo of what was typed. The
  `scp` of the installer then runs twice, and what it brings holds no MAC, address or serial.
- Its steps end with the installer (`follow`).
- Without the rules of md in the ISO this format stops at the first array: its node adds nothing
  that a server would lack.
- A disk is a sparse file, kept so by `detect-zeroes=unmap`: dm-integrity writes 66 GiB,
  nearly all zeros.

## installer-cut, installer-cut-start

The same machine and steps, as pieces of `installer-server` (`passthru.pieces`, `PIECE`): each its own
job of CI.

- `installer-cut` installs to two equal NVMe disks, the third kept: the power goes with the first one
  formatted, and the same command then ends in a server that starts. A second machine starts from those
  disks as they are in the format, and while the system is copied: nothing starts. The driver reads the
  console once a second, too late to stop inside the seal: `test-seal` cuts there.
- `installer-cut-start` runs the installer from a USB stick and pulls it, then the stick of the key,
  each just before `erase` is typed: the screen names it, and for the key no image grew. The disk copied
  to then dies while the system is copied: the installer goes on and says what to do, three
  power cuts hit the first starts, and the owner enters all the same.
- It then runs `installer open` on the disks of that server, whose power went while it ran: a wrong
  passphrase, a write to each disk refused, then the commands of the screen as it prints them, which copy a
  folder to a USB disk. The count of writes and the images are the same before and
  after.
- Then `installer enroll` three times, a wrong passphrase first: with both disks, with one gone, and with
  that one back and left behind by a write to the other. The server starts again with both, and brings
  that one in line. The firmware of the test takes no key, so nothing is enrolled.
- `machine.crash()` is a power cut with a disk that kept each write it had acknowledged.
- The second machine's card has no ROM (`romfile=`): with one, the firmware looks for the network, a
  minute at a time, before it says that nothing starts.
- A stick that the test plugged in (`plug`) can be pulled; a disk dies by `device/remove` of sysfs.
- Once, on 2026-12-27, a unit failed after the cuts, unnamed: not seen again in seven starts by hand.
