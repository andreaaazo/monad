<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Keeping one half of the disks

`sudo monad-disks keep <a disk in use>`, `program/internal/sets/keep.go`: the one command that erases a *half*
(`halves.md`; ADR 0108, **which the user confirms before the first server**).

## How it works

- In each array where the disk named works, it erases the legs set aside, nothing else. To keep a
  disk set aside, start from it in the menu, and run it there.
- It takes the turn of `join` and `replace` (`turn.md`): no update runs beside it.
- Before the question it reads each leg again, as the list of `return-disks` is as old as the start. It refuses:
  - a disk set aside, or beside which nothing is;
  - a leg in use that is faulty or still copied, or an array whose last write before this start is not known, the fast
    data too;
  - a copy that `look --write` left waiting, or a `look` that is open;
  - a leg set aside that does not read, has no date, or that the rule of `return.md` lets back;
  - an array that the monthly check reads;
  - a start partition not mounted, when it erases a system: the number on it may be the highest;
  - no terminal: `tty`, as `systemd-ask-password` would ask any other one.
- **Then it reads all that the disks in use hold**, by the rule and the record of `read.md`: a file that no longer reads
  there may read only on the leg it erases. With two whole legs in use it reads nothing; one that md marks
  (`bad_blocks`) is always read.
  - It says first how long, that a stop goes on from there, and that nothing is erased yet.
  - It runs in a mount namespace apart (`unshare`): no service sees the closed data, and a kill closes them.
  - A block lost: it erases nothing, and names `look`, or `look --write` for the fast data. In no file: the menu, or for
    the fast data a new install.
  - Only a read of this start counts (its boot id, in the record): another may have run the other half.
  - It stops `monad-disks-read` meanwhile, and starts it again whatever ends it.
- It shows `status`, then what it erases with both last writes, and any disk missing: with it, the other may
  come back. It wants `erase` typed after the question. Then it judges all again, and stops when anything changed, or
  the read is a week old.
- **When it erases a system, the disks kept take the next starts first.** A disk chosen in the menu runs for one start:
  cut in the copy, the server would start by the ESP of the other half, whose versions are gone.
  - It writes `kept` in `/run/monad-disks-start`, restarts each `monad-boot-align-<n>` by its name, as a pattern skips
    the units that ended (`systemctl-util.c`), and waits 5 minutes at most for one more `kept` in the notes
    (`../boot/turn.md`). Else it puts the old word back, and erases nothing.
- `mdadm --add-spare` erases: it writes a new superblock with no check (`Manage.c:884`), so none is emptied before, and
  a cut leaves what a disk merely old leaves (`return.md`).
- From there it ends without its terminal, Ctrl+C too. A step that fails between two legs keeps the turn and the read of
  that array: run it again.
- Last, it takes the disk out of `/var/lib/monad-disks/apart` (`start.md`), and starts
  `monad-disks-read`, which opens the closed fast data once md gives their place (`opening.md`).

## After it

- The ESP of the disk erased may hold versions of the half that is gone: its unit fails and names them, and it takes no
  turn. `nh os switch --continue-on-activation-failure`, once the copy ends, writes over them.
- `status` names the sets it would erase, and offers it only when none misses a disk and no copy waits.

## Tests

- `keep_test.go`: what it erases, each refusal, the read and what voids it, a cut. `test-seal`: the numbers.
- `disks-halves`: the half in use, cut in its copy. `boot-halves`: the one chosen in the menu, cut, then a switch.

## Open points

- **The read does not see** a block that reads but holds old data, as a file newer on the other half: only `look` shows
  it. A block that breaks after the read is lost.
- The menu does not choose the half of the fast data: mdadm takes the one written most, and the other can be looked at,
  not kept. Two such halves come only from `mdadm --run` by hand (`halves.md`): erased
  only in a trial.
- After the switch the older slot of that ESP may list a version that is gone, until the next one.
