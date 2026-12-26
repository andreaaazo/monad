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
  equal to `pair.json`. An invented person of the repository is not offered.
- `installer install` then answers every screen as an owner does, the passphrase read from the
  screen, and stops the wait for the copy with Ctrl+C. md copies at 20 MB/s at most, so that the copy
  surely still runs. The slower disk is `write_mostly` in both arrays, the disk not chosen keeps its
  first bytes, the passphrase opens both arrays and is in no file kept, and the server holds the
  folder of its own host alone.
- A second machine then starts from those disks and that stick, with the ISO gone, and the owner
  enters by SSH: every service runs, and both arrays become whole by themselves.
- Its steps end as soon as the installer does (`follow`).
- Without the rules of md in the ISO this format stops at the first array (seen): its node adds
  nothing to the ISO that a server would lack.
- A disk is a sparse file that QEMU keeps so (`detect-zeroes=unmap`): dm-integrity writes 66 GiB,
  nearly all zeros.
