<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The disk of the cloud that grows

A disk made larger at the provider has its space after one restart (`virtual.nix`; design of 2026-12-30, choice 4). A
grown partition never gets smaller: **one-way**.

## How it works

- `systemd-repart` runs in the initrd, before the unlock, and grows partition 2 alone, the one of the type of LUKS. Opened
  after it, LUKS takes the whole partition; `systemd-growfs` then grows btrfs on `/`, for every subvolume.
- Not after the start: an open LUKS does not grow (`crypt_resize`: `EPERM`), the service is green, and the space comes
  one restart later (trial).
- `--grain-size=1M`: `sgdisk` ends partition 2 on a MiB, and up to 1007 KiB stay free. By its default of 4 KiB repart takes
  them, and so writes the table at the first start of a disk that nobody enlarged. With 1M it writes nothing (trial).
- `discard = false`: freed space is never told to the provider.
- It writes the copy of the table at the end of the disk, then the table, then its header, with an `fsync` after each
  (`strace`).
- `gpt`, a word of the kernel: cut between the last two, the table does not match its sum, and Linux finds no partition
  unless told to read the copy. By BIOS the server then never asks its passphrase (trial). The system in memory has it
  too, or `cloud mend` would find no disk; another Linux, as a rescue system, sees no partition.

## Tests

- nix-unit: the settings, and that the PC and the server at home have none.
- `cloud-bios`: `claude_docs/code/installer/vm-test/cloud-bios.md`. `cloud-uefi`, `update-cloud` and the test of the host
  `lando` start with it too, on a disk that nobody enlarged. No other slice or benchmark has it (evaluated).
- By hand, 2026-12-31: each of the five cuts; a cut at the passphrase, the partition grown and btrfs not; the system in
  memory on the half-written table; the steps of `installer/README.md`, with a second growth.
- By hand too, and not in the slice, since it needs a second system: a definition that repart refuses. The passphrase is
  asked all the same.

## Open points

- `systemd-growfs` 262 logs two red lines at each start, `crypt_resize()`; 263 compares the sizes first (read).
- After that cut, by BIOS, nothing mends the first header: repart reads the copy and says "No changes". Enlarged a
  second time, such a disk shows no table (trial on an image). So `installer/README.md` has both tables written again
  before each growth: `sfdisk --relocate gpt-bak-std` changes no byte of a whole one (trial on an image).
- A copy of the disk attached beside it has the same label: `claude_docs/code/roles/cloud.md`.
- Not tried: a provider.
