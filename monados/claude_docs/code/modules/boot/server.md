<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The start of a server

What `monad.boot.server` changes in `claude_docs/code/modules/boot.md` (ADR 0095). Its way back:
`guard.md`; who writes: `confirm.md`; the first restart of a version: `trial.md`; from
another machine: `remote.md`; by BIOS too: `bios.md`; versions that must not start again: `retire.md`; on any hardware: `wide.md`.

## Files

| File | What it holds |
| --- | --- |
| `server.nix` | the assertions; what a failed start does |
| `restarts.nix` | `monad-boot-restarts` |
| `menu.nix` | no menu of NixOS, `monad-boot-align-<n>` for each disk |
| `mirror.nix`, `mirror.sh` | what the hook runs; with `--align`, the unit |
| `grub/server.cfg` | the menu |
| `unused.nix` | `left-out.md` |
| `vm-test/{server,parts}.nix` | `test:slice`: `boot-each-disk`, `boot-halves`, `boot-server`, `boot-parts` |

## How it works

- `server.partitions`, set, turns NixOS's menu and Plymouth off.
- `monad.boot.versions` is 2, the slots of a disk, read by the Nix slice.
- The hook, at the installation and each switch, gives every disk one serial: the highest
  found, plus one, or the same when every newest slot holds this version.
- Then it seals each partition: `clear`, `image`, `bios`, `entry`, then `slot`, which makes the version start.
- A disk not mounted, whose seal fails, or whose md member is neither `in_sync` nor a free
  spare of a whole array, is named, left out, and loses its firmware entry, or an old GRUB
  could start first; at an install a partner still copied waits for the copy or the first start. The switch fails (70) when no disk took it, or a root or an old entry cannot change.
- `/nix/var/nix/gcroots/monad-boot` holds a store root for each slot, a dead disk's too, and
  `newest-<serial>`: the last version written, synced before any slot.
- One run at a time, by `/run/monad-boot-start/lock`, which root alone opens.

## A disk that returns

- `monad-boot-align-<n>` starts with the mount of its partition: at each boot, at the
  end of `monad-disks join` or `replace`; a disk plugged in by hand waits for the next.
- On a version this store did not write, or a partition that does not read, it fails and touches
  nothing. A switch writes over both.
- With fewer than two signed slots it reads the partition whole, past the cache, before and
  after its wait: on FAT an unread slot looks missing until `ls -l` asks each name (trial).
- It waits for the md member as a switch wants it, unless the disk is alone.
- Then it gives the disk its firmware entry and, for what is older, damaged or missing, the
  files of a disk whose newest slot is the record; with none whole it fails. It never signs.

## A start that fails

- Before the disks open it restarts the server, with no limit, but for a wrong passphrase.
- Then both stop (ADR 0112), but on trial: a udev rule sets `kernel.panic` to 0, and
  `monad-boot-stopped` says what is missing, and to choose another number, as the next
  entry may be the same version.
- After the initrd what fails is left out, and `monad-boot-restarts` sets `kernel.panic` to 10
  again, three times in a row at most (ADR 0137): `/var/lib/monad-boot/ended` counts the starts
  ended with no shutdown, by a power cut too, until an hour of work or a shutdown.

## The menu

- `server.cfg` reads the signed `(*,gpt1)/monados/?/parameters`: the first partition alone.
  What it lists: `turn.md`.
- Damaged parameters are not listed; damaged, a kernel or initrd does not load (trial).

## Tests

- `test-seal`, on folders: each state above, a wrong byte, full firmware, cuts.
- `boot-each-disk`: each disk alone, one of 4096-byte sectors; an update while md lacks one; then by BIOS.
  `boot-halves`: `turn.md`. `boot-server`: an update with one pulled; it back, alone; a blank one, by
  `monad-disks replace`, alone with no restart between; damaged copies.
- `boot-parts`: four wrong passphrases; a disk and a service that fail; the person logs in
  on another board, no screen; a start that fails before the unlock, and after, the
  version or `/nix` missing; a panic at each start, the first once counted: three restarts, then none.
- nix-unit: what it turns off, the assertions, unit and kernel's line.

## Open points

- `monad-disks status` does not say which version a disk starts.
- Units and a guard from before this lock look at the folder of the roots: they see no write of this version.
- Each panic writes up to 10 KiB in the firmware, until 5 are left (`efi-pstore.c`).
- A damaged `boot.cfg` falls to its slot `a`, maybe the older (accepted, ADR 0048).
- A `boot.json` lacking a field leaves every disk out. After some errors GRUB waits 10 s (trial).
- Not tested: hardware.
