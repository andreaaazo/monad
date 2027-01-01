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
- Each call names its whole configuration, `core.fsync=all` too.
- A cut leaves locks of Git, and the log of a name that began: the first look after a start takes them away.
- **What nothing names goes once the history holds 1 GiB**: each look keeps the folder as it finds it, so each state of a file that grows is an
  object that no name holds. `Full` calls `git prune` for what is an hour old, when a look finds the folder changed. It spares names, logs and the
  index, and does nothing while a lock is there, as `git commit --all` holds one until its owner wrote the words, or amid a merge.
- **Only who holds the folder clears it** (`held`): Git lists once what nothing names, and a look may name one of those at its end, hours after it was
  made. A visit and a round of the servers ask `Takes`, which clears nothing while another program holds it.
- All that a look needs it names, or makes again: its tests pass with a prune of everything at each look (trial). `remade` trusts what it finds, and a
  prune that is cut leaves half of a change: so it goes first. What a put-out shows has the name `refs/monad/offered` until the yes.
- `git gc`, which a commit by hand starts past some 6,700 objects, packs apart what nothing names, and a prune leaves each pack as it is: `git repack
  -A --unpack-unreachable` takes that one apart.

- **A copy holds all that the folder ever held**, and a server and a new PC take 256 MiB. `past.json` says how much that is: the one pack of a copy as
  it was last made, and what Git keeps of what came since. Past the limit `past.go` makes that pack again, as Git keeps a file that changed a little
  many times larger than a copy holds it. Packed too large once, it stays so.
- A file of 1 MiB or more counts by its object and its size: one that is renamed, or put back, adds nothing. With no room a new one is left out. One that
  the others have is refused, as each version stays, but only once a pack with it was made and is too large: it may have one line more. A smaller
  one never, or the folder would take no edit any more.
- The history gets no object of a file that is only weighed: a private key may be in it, and one that stays here would fill it. That pack is made in a
  folder of its own. `heavy.json` keeps the name of each object, by when its file last changed (`ctime`, which a program cannot put back).

## Open points

- A file that grows for an hour leaves at most sixty states of 256 MiB on the disk until then.
- Two PCs that each give a large file before they meet go past the limit of a copy together: they keep alike, and no server takes the folder until its
  history begins again, on all PCs. No command begins it.
- A stick takes less: `scripts/copy` weighs the history and the files together.
