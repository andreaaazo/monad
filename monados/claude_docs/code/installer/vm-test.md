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
| `server.nix`, `pair.json` | `installer-server`, and what the installer must write for its two disks |
| `with-server.nix` | offers the role `server`, which `notYet` of `schema.nix` still hides |
| `machines.nix`, `hosts.nix` | `task test:iso` |
| `steps.py` | the steps of the three, and the answers to the questions |
| `answers.py`, `answers-test.nix` | gives the same answers to the real interview, in `test:unit` |

## installer-server

- The least machine of a server: 2 threads with no AES, 4 GiB, a SATA SSD of 40 GB, a wired card
  with nothing behind it. Beside it an NVMe disk, and one that is never chosen.
- `installer prepare` runs twice, for the one disk and for both, up to a `host.nix` that evaluates.
  An invented person of the repository is not offered.
- The format of the pair then runs on those disks, from `pair.json`, which the test holds equal to
  what the installer wrote. The copy is on the faster disk: the slower one is `write_mostly` in
  both arrays, read once md has filled the copy. The disk not chosen keeps its first bytes.
- It installs nothing: the copy, the stick and the first start come with the installation of a
  server.
- Without the rules of md in the ISO this format stops at the first array (seen): its node adds
  nothing to the ISO that a server would lack.
- A disk is a sparse file that QEMU keeps so (`detect-zeroes=unmap`): dm-integrity writes 66 GiB,
  nearly all zeros.
