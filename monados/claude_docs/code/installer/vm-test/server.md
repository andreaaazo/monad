<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# installer-server

A server at home from the ISO to the first entry of its owner. Files and pieces: `claude_docs/code/installer/vm-test.md`.

## The machine and the steps

- The least server: 2 threads with no AES, 4 GiB, a SATA SSD of 40 GB, a wired card
  with nothing behind it; an NVMe disk; one never chosen.
- `installer prepare` runs twice, for one disk and both, up to a `host.nix` that evaluates,
  equal to `pair.json`; nobody invented offered.
- `installer install` answers every screen, the passphrase read from it. md copies at 20 MB/s at most until the
  system is written, so the second disk has no start yet; then at full speed: both partitions end the same.
  The slower disk is `write_mostly`, the one not chosen keeps its first bytes, the passphrase opens both arrays and is
  in no file kept, and the server holds the folder of its own host alone.
- A second machine starts from those disks and stick, and the owner enters, by a port the kernel picks, so two
  runs fit a PC: both arrays whole and the fast data open within 15 minutes, then every service runs. Its screen
  shows the identity and MAC, and a login the state of the disks. `monad-files`, then `tar`, run twice, and
  bring no MAC, address or serial.
- A disk is a sparse file (`detect-zeroes=unmap`): dm-integrity writes 66 GiB of zeros.

## A disk taken out reads as noise

- The server that runs leaves a file on the system and on the fast data. Once it is off, `search` of `steps.py` reads the image of each disk, the one
  never chosen too: none holds that file, the recovery passphrase or a private key of `/persist/keys`.
- The stick is left out, as it holds in clear the 4096 bytes that open the system, and is meant to: who takes the stick with the disks has the server.
- Not searched: `fast.key`, 64 bytes of no text, and the password, a word that the system holds elsewhere.
- `grep --null-data`: an image is mostly holes, which are one line of many GB without it, and `grep` ends out of memory (trial).
- `cloud-uefi` searches its two disks by the same function.
