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
- **A copy holds all that the folder ever held**, and a server, a stick and a new PC take 256 MiB. `past` is how much that is, as Git keeps it: each
  change adds what it brought. A file of 1 MiB or more with which it would be more is left out, or refused once the others have it; a
  smaller one never, or a folder would take no edit any more. Once it is more all goes on: nothing makes a history smaller.

## Open points

- Two PCs that each give a large file before they meet go past it together: they keep alike, and no server takes the folder until its history begins
  again. No command begins it.
