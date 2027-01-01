<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# installer/vm-test

The installer in virtual machines, and its answers. ISO:
`claude_docs/code/installer.md`.

## Files

| File | What it holds |
| --- | --- |
| `folder.nix`, `device.nix` | a folder: template, least lock, given files; its PC |
| `node.nix` | the machine of both slices: the ISO's modules, no image, the code; `machines`, whose closures |
| `workstation.nix`, `workstation.py` | `installer-workstation` |
| `server.nix`, `server.py`, `pair.json` | `installer-server`, its layout; `installer-bios`: `claude_docs/code/installer/vm-test/bios.md` |
| `machines.nix`, `machines.py`, `hosts.nix` | `task test:iso`: the workstation |
| `least.nix`, `least.py` | its server: `claude_docs/code/installer/vm-test/least.md` |
| `emulator.nix` | their QEMU |
| `cloud.nix`, `cloud-host.nix`, `cloud.py` | `cloud-uefi`, `cloud-bios`, `cloud-mended`: `claude_docs/code/installer/vm-test/cloud{,-bios,-mended}.md` |
| `steps.py` | the steps that two share, and the answers |
| `answers.py`, `answers-test.nix` | `test:unit`: the real interview, with and without another machine, and what the steps wait for |

`launch` of `steps.py` waits until the shell prints that a run began. Each answer goes by `reply`, which drops the lines
before it and fails once the installer ended; waits with none between read on. A wait can meet an earlier screen: `answers.py` lets no words of `answer`, `follow` or `hear` stand on two of `server.txt`; the title
`user` goes with its description, as the word is elsewhere. It does not see words another step hands
on, the group asked twice (`N` there), nor the other screens: the repair's Go must hold its words. `expect` stops at
once on another value. `readFile` keeps a store file's references, which `fromJSON` refuses (trial).

## installer-server

- The least server: 2 threads with no AES, 4 GiB, a SATA SSD of 40 GB, a wired card
  with nothing behind it; an NVMe disk; one never chosen.
- `installer prepare` runs twice, for one disk and both, up to a `host.nix` that evaluates,
  equal to `pair.json`; nobody invented offered.
- `installer install` answers every screen, the passphrase read from it. md copies at 20 MB/s at most until the
  system is written, so the second disk has no start yet; then at full speed: both partitions end the same.
  The slower disk is `write_mostly`, the one not chosen keeps its first bytes, the passphrase opens both arrays and is
  in no file kept, and the server holds the folder of its own host alone.
- A second machine starts from those disks and stick, and the owner enters: both arrays whole and the
  fast data open within 15 minutes, then every service runs, or its log shows. Its screen
  shows the given identity and MAC, and a login the state of the disks. The `scp` of the installer runs twice, and
  what it brings holds no MAC, address or serial.
- A disk is a sparse file (`detect-zeroes=unmap`): dm-integrity writes 66 GiB of zeros.

## The pieces

The same machine and steps (`passthru.pieces`, `PIECE`), each a job: `globalTimeout` 40 minutes, under its 60.

- `installer-cut` installs to two equal NVMe disks, the third kept: the power goes with the first one formatted, and the
  same command ends in a server that starts. From those disks in the format, or while the system is copied, nothing
  starts. The seal is too quick: `test-seal` cuts there.
- `installer-cut-start` sees each action stop when its program cannot stay in memory. It runs the installer from a USB
  stick and pulls it, then the stick of the key, each before `erase`: the program is whole in memory, the screen names
  the stick, and for the key no image grew. The disk copied to dies while the system is copied: the installer goes on,
  three power cuts hit the first starts, and the owner enters.
- It runs `installer open` on those disks: a wrong passphrase, a write to each refused, then the commands of the
  screen, which copy a folder to a USB disk. The count of writes and the images stay the same.
- Then `installer enroll` three times, a wrong passphrase first: with both disks, with one gone, and with that one back
  and behind. The server starts again with both, and brings that one in line. The firmware of the test takes no key, so
  nothing is enrolled.
- `machine.crash()`: a power cut, each acknowledged write kept.
- The second machine's card has no ROM (`romfile=`): with one, the firmware first tries the network.
- A stick the test plugs (`plug`) can be pulled; a disk dies by `device/remove` of sysfs.
- On 2026-12-27 an unnamed unit failed after the cuts, once in eight starts.
- `installer-repair` installs by the steps of `installer-server`, starts the ISO again, since the session that installed
  holds the disks open, and pulls one: `claude_docs/code/installer/program/internal/installation/repair.md`. The
  longest: 21 minutes, 27 its job.

## Open points

- `installer-workstation` types blind: `claude_docs/code/tests/vm.md`.
