<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A passphrase that somebody saw

"Somebody Saw the Passphrase of the Disks" of `installer/README.md`: the steps, with no program of ours.

## How it works

- Each LUKS holds the passphrase by itself: changed on `system` alone, the old paper still opens each data disk (a test).
  `blkid` finds them by type: a workstation has `system` and `bulk`; a server `system`, and `fast` on md, or one for each
  disk of a btrfs set.
- `luksChangeKey` puts one word in the place of another, so no slip leaves a disk with fewer ways in (a test types each): an
  old one mistyped, or a second time on a disk already done, is refused; the new one twice, or nothing changes.
- Three slips pass as well done, so the steps try both words after it, and another way in before it: a new one misread
  from the paper, which is the old one of the next try; one that nobody knows; the recovery key typed as the old one, which
  goes while the old passphrase stays, as after a cut between two writes.
- With a word that nobody knows, `luksAddKey` lets the new one in by the recovery key. Never `luksChangeKey` with that key
  as the old one, then a new recovery key: the new passphrase has its slot, and `--wipe-slot=recovery` takes it away
  (trial). On a server it is pasted from the screen, so it is known.
- It takes the slot that the typed passphrase opens, and no other: the stick, the files under `/persist/keys` and the
  recovery key of a workstation stay. The keys are as many as before, so `monad-disks status` and `stick` say what is true
  (`close.md`).
- A cut at any write, or in the middle of one, left a passphrase that opens (trial, on images with two and three keys): the
  new slot is written and synced, then the old one is wiped. With no slot free it writes over the old one, and a cut left
  a disk that nothing opens (trial; `crypt_keyslot_change_by_passphrase`, cryptsetup 2.8.9): that takes 32 keys, and a disk
  of ours starts with three at most.
- The recovery key of a workstation is a slot of its own, with a token, another for each disk: disko runs
  `systemd-cryptenroll --recovery-key`. `--wipe-slot=recovery` writes the new one before it wipes the old (systemd 262.2;
  trial), and leaves the passphrase, the way in while the new paper is not tried. It remembers the passphrase for two and a
  half minutes, and then does not ask it for the next disk (`ask-password-api.c`).
- A server takes only 8 groups of 8 letters: `installer open` and `installer repair` refuse another form
  (`errUnlike`, `open.go`), so the steps make one as `server.nix` does.
- On a workstation the words are made where they are typed at a start, on a text console
  (`claude_docs/code/modules/keyboard.md`). It pastes nothing, so each command is short.

## What it does not do

- The key of the disk stays: a copy made before, or its header alone, opens with the old passphrase, later data too. In the
  cloud it is another server (ADR 0084).
- An SSD may keep the blocks of the old slot in its flash (`FAQ.md` 5.19, 2.8.9).
- A disk that was out keeps the old one. On md its header comes back with the copy; on btrfs the steps are done again.

## Rejected

| Option | Why not |
| --- | --- |
| `luksAddKey`, a try, then `luksRemoveKey` | typed again on a disk already done, the new one is taken away, and no passphrase is left (trial) |
| A command of ours | it would do what `luksChangeKey` does (principle 19), and a workstation has no `monad-disks` |
| A loop over the disks | it cannot be typed by hand on a text console |
| The names of the disks in the steps | one more for each layout, and the one left out still opens |

## Tests

- `test-disks-passphrase`, in `test:unit`: on images of each LUKS that `vader` and `r2d2` declare, the steps and each slip,
  typed in a terminal, two on a copy. Stand-ins: `blkid` looks at the images, `sudo` is nothing, a new slot is
  pbkdf2, and `/run/systemd`, without which `systemd-cryptenroll` ends before it asks, is a folder of the build
  (`libredirect`). `cryptsetup` drops what comes before its echo is off: the script waits.
- `disks-stick`: on md, with the real ones but no terminal; then `status` counts the same keys, and the server starts by the
  new passphrase.

## Open points

- Not tried: a real disk; the real `sudo` and `cryptsetup` on a terminal; a start with the new passphrase on a
  workstation.
