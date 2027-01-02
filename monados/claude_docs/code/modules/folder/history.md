<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The history of the folder

What `internal/history/` of `program.md` keeps, and how no cut of power or of a program breaks it (ADR 0234).

- `/var/lib/monad-folder/history`, SHA-256. A `.git` file in the folder names it: inside, `path:` copies it whole into the store (trial).
- `refs/heads/folder` is the owner's, `refs/monad/folder` what the others are given: signed changes alone. Both move in one step.
- `for-each-ref` leaves out a name that does not read: `show-ref --exists` exits 2 only for a missing one, and
  one that the disk lost keeps its log (trial). Either stops a look; of a device, its visit alone.
- A commit by hand is made again, signed, with its words, author, date and parents, after the last one given.
- The index of the owner follows, held by its lock while the names move: `git status` never lies.
- `syncfs` on the folder comes before the names, or a power cut takes back the files alone, and a look undoes the change.
- `info/attributes` turns off each `.gitattributes` of the folder.
- Each call names its whole configuration, `core.fsync=all` too. None leaves a maintenance behind, which would keep the hold of
  the folder: `maintenance.auto=false`, in `scripts/copy` too.
- A cut leaves locks of Git, and the log of a name that began: the first look after a start takes them away.
- **What nothing names goes once the history holds 1 GiB**: each look keeps the folder as it finds it, so each state of a file that grows is an
  object that no name holds. `Full` calls `git prune` for what is an hour old, when a look finds the folder changed. It spares names, logs and the
  index, and does nothing while a lock is there, as `git commit --all` holds one until its owner wrote the words, or amid a merge.
- **Only who holds the folder clears it** (`held`), and nobody while a device gives something (`taking`): Git lists once what nothing names, and a look
  or a visit may name one of those at its end, hours after it was made. A visit and a round of the servers ask `Takes`, which clears nothing while
  another program holds the folder: a visit asks before it holds `taking`, once it took away the halves of those that were cut.
- All that a look needs it names, or makes again: its tests pass with a prune of everything at each look (trial). `remade` trusts what it finds, and a
  prune that is cut leaves half of a change: so it goes first. What a put-out shows has the name `refs/monad/offered` until the yes.
- A commit, a merge or a fetch by hand leaves a maintenance behind (`run_auto_maintenance`, Git 2.56.1): Git reads on meanwhile, and `weighs` and
  `Unlock` pass over what goes (trial). Past some 6,700 objects it packs apart what nothing names, and a prune leaves each pack as it is: `git repack -A
  --unpack-unreachable` takes that one apart.

## Open points

- A file that grows for an hour leaves at most sixty states of 256 MiB on the disk until then.
- A visit takes the draft of such a maintenance for a half: that one fails, and the next packs (trial).
- **A history that is gone, with no other PC in the folder, begins again, and takes the place of the old one on the server.**
  - Today: with the whole `history` folder gone, a PC beside another waits for it, and one with a stick alone begins anew. Its next sealed
    file, of one change, replaces on each server the one with all before (`carry.md`). The files of the owner stay: each older state is lost.
  - By hand: the stick has the history up to its last copy, which `restore` takes (`restore.md`). Before the next round, in ten minutes, the
    server still has the last one: turn off the network first. The key of the stick opens it with `age`, and Git reads the bundle.
  - Given up: a record of which change each file holds. It goes with the history; it forgets a file that a server which was off never got;
    and with both files on a server, a restore may take the old one in silence.
  - Two ways. (a) The record made strict, for each server, and a restore that asks between two histories. (b), recommended: the PC seals its file
    for itself too, and takes its history back from the server before it begins one: never a second history.
  - To settle for (b): what a thief with that PC could open; how long a look waits for a server that is off; the word by which the owner begins
    anew.
