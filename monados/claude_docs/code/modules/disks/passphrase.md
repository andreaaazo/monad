<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A passphrase that somebody saw

"Somebody Saw the Passphrase of the Disks" of `README.md`: the steps, with no program of ours.

## How it works

- Each LUKS holds the passphrase by itself: changed on `system` alone, the old paper still opens each data disk (a test).
  `blkid` finds them by type, so the steps name no disk: a workstation has `system` and `bulk`; a server `system`, and
  `fast` on md, or one for each disk of a btrfs set.
- The new one is added, then the old one is taken from each disk that the new one, typed from the paper, opened. So one
  misread from the paper costs nothing. `luksChangeKey` takes the old one away before that, and with no slot free it writes
  over it: a cut then left a disk that nothing opens (`crypt_keyslot_change_by_passphrase`, cryptsetup 2.8.9; trial).
- A cut at any write of `luksAddKey` or `luksRemoveKey`, or in the middle of one, left a passphrase that opens (trial, on
  an image). With its 32 slots full, `luksAddKey` refuses.
- `luksRemoveKey` takes the slot that the typed passphrase opens, and no other: the stick, the files under
  `/persist/keys` and the recovery key of a workstation stay. At the end the keys are as many as before, so
  `monad-disks status` and `stick` say what is true; halfway, `stick` counts one more, and offers to close it
  (`close.md`).
- The recovery key of a workstation is a slot of its own, with a token, another for each disk: disko runs
  `systemd-cryptenroll --recovery-key`. `--wipe-slot=recovery` writes the new one before it wipes the old (systemd 262.2;
  trial), and leaves the passphrase, the way in if the new paper is lost.
- A server takes only 8 groups of 8 letters: `installer open` and `installer repair` refuse another form
  (`errUnlike`, `open.go`), so the steps make one as `server.nix` does.

## What it does not do

- The key of the disk stays: a copy made before, or its header alone, opens with the old passphrase, later data too. In the
  cloud it is another server (ADR 0084).
- A disk that was out keeps the old one. On md its header comes back with the copy; on btrfs the steps are done again.

## Rejected

| Option | Why not |
| --- | --- |
| A command of ours | the steps are programs that each machine has (principle 19) |
| The names of the disks in the steps | one more for each layout, and the one left out still opens |

## Tests

- `test-disks-passphrase`, in `test:unit`: on images of each LUKS that `vader` and `r2d2` declare, the steps typed in a
  terminal, a misread paper first. Stand-ins: `blkid` looks at the images, `sudo` is nothing, the new slot is pbkdf2.
  `cryptsetup` drops what comes before it turns the echo off: the script waits for that.
- `disks-stick`: on md, with the real ones but no terminal; then `status` counts the same keys, and the server starts by the
  new passphrase.

## Open points

- Not tried: a real disk, the letters of a new passphrase on the keyboard of a workstation's start.
