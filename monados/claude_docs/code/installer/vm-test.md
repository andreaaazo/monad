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
| `server.nix`, `server.py`, `pair.json` | `installer-server`, its layout; `installer-bios`: `claude_docs/code/installer/vm-test/{server,bios}.md` |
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

## The pieces

The machine and steps of `installer-server` (`passthru.pieces`, `PIECE`), each a job: `globalTimeout` 40 minutes, under its 60.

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
- A stick of `plug` can be pulled; a disk dies by `device/remove` of sysfs.
- A server whose fast data stay closed shows the journal of their units.
- `installer-repair` installs by the steps of `installer-server`, starts the ISO again, since the session that installed
  holds the disks open, and pulls one: `claude_docs/code/installer/program/internal/installation/repair.md`. The
  longest: 21 minutes, 27 its job.

## Open points

