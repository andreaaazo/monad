<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The format of the disks of a server

How disko makes the layout of `claude_docs/code/modules/disks/server.md`.

## How it works

- disko makes a btrfs set on its last disk, all open, and mounts the first.
- disko has no dm-integrity type, so a workaround (principle 8): each member's hook
  formats and opens it, and its `device` names it.
- disko creates an array with every member active, so another: it lists the fast disks,
  and the array's `postCreateHook` joins the others, the partner first:
  - `--add-spare`, then `writemostly` in sysfs: with `--write-mostly`, mdadm 4.3 to 4.6
    writes the new member as faulty (`Manage.c:1004`; trial).
  - `--grow`, then a wait for the partner's slot: the newest spare takes it (trial).
- A second `format` keeps what is there, and stops on what does not read (`disks/unread.md`) or
  was cut halfway: a member with integrity's signature and no md superblock. An array whose
  members hold one is assembled, since disko would create it over them.
- `--assume-clean`: the format wipes each member.
- The journal of a leg is 8 MiB on an NVMe and on a spare (`light`, ADR 0287); else the kernel's own, 64 on a real disk. Programs are written on the system: its leg on a partner counts as much as that of the fast data.
- Each array is 64 MiB smaller than its smallest leg, before LUKS and never after: a leg with a larger journal is smaller,
  and an array with no room refuses it (ADR 0278).
- To give the partner's leg of `md_fast` 64 MiB, with the server on: `mdadm --fail` and `--remove`, `integritysetup close`,
  `format` with `--journal-size 64M`, `open`, then the line that `monad-disks` prints for a leg with no superblock
  (`byHand`, `return.go`); once copied, restart `monad-disks-return`, which writes the roll. `disks-partner` does it.
  - Until the copy ends the data have one disk. A restart before the add leaves them closed, and says so.
  - A disk that replaces this one takes the size of its kind again.
  - Not for `md_system`: a spare takes the place of a leg that leaves.
- With an NVMe in use LUKS over md decrypts a read with no queue of its own (`--perf-no_read_workqueue`); an `ssd` has none already:
  dm-integrity answers from a worker, and a second queue only makes a small read wait (benchmark). With AES alone: nothing
  else was measured. disko writes the flag in the header; `cryptsetup refresh --persistent --allow-discards` takes it away (read, not tried).
  - With one NVMe alone it is a choice of `manager-monados`, small reads over large ones: off over on, a small read waits 0.90
    and a large file is read at 0.93 (53141334433, journal of 8 MiB, twelve runs, on layers built by hand).
- disko's script brings two things that do nothing here, so a workaround, `script.nix`: disko's own `_scripts`, for
  every role, with other packages:
  - the wrapper of nixpkgs' `writers/scripts.nix` brings gcc, 285 MiB on the ISO (measured), for arguments that
    disko never gives: it takes the shell one;
  - ZFS brings Python, 155 MiB in the memory of a cloud server (measured): nothing calls it
    (`claude_docs/code/modules/disks/clear.md`), and `wipefs` erases its labels (trial: a whole disk, in the cloud).
  A unit test is red once disko asks for one of them no more: then take it out.

## Open points

- Back by another name, as `zfs_2_3`: Python is seen by `test-installer-memory`, a compiler by `test:iso`.
- No test formats a disk that was in ZFS, since only its `ztest` writes true labels.
- A `size` of the partner too small stops the format after the wipe (trial). With a system disk
  dead, `mount` from an ISO stops.
- After an ISO restart `format` stops, but `mount` puts wrong keys in
  `/persist/keys`; the passphrase opens them.
- The installer of the ISO formats no server yet (ADR 0117); it will need
  `boot.swraid`, or `mdadm --create` waits for `/dev/md/<name>`. GRUB on every ESP will
  meet the dead one at the deploy before `replace`.
