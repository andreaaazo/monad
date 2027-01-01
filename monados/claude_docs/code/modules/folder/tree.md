<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The tree of a put-out

Who stole a device wrote with its key, and no list of its changes is whole: it may change key, or let in another. So the owner says since when,
and agrees on a folder, not on changes (ADR 0266). `cmd/monad-folder/{agree,tree}.go`, `internal/look/tree.go`; the rest: `put-out.md`.

## How it is made

Before a key or a server the command asks since which day someone else may have had a PC or its SSH key. Then **what is shown, approved and
installed is one tree**, by its name in Git.

| The owner says | The tree | What is shown |
| --- | --- | --- |
| a day | what the folder holds, edits included | each file that is not as it was before that day, by whoever |
| a day before the history | the same | each file |
| never | the last shared change | each file that the device wrote |

- From both sides, the tree and the folder of before, goes what went: the files of the device and its keys, by name and **by value**, the
  names that a key had before the theft too.
- The owner types yes, or **numbers**: those files come back as they were, without what went, and a new one goes. Each answer makes another tree.
- The list is of trees, not of the disk: a name that a look leaves out is in it.
- `flake.lock` is never in the list with a day: changed, or with no lock of before, it is made again on the lock of before, by `nix flake update
  monad`. With no network, or when a machine cannot be made with the newest, it is the one of before; the screen gives commit and day. With
  neither, all stays closed.
- Nix gets a home of its own for that: with no network it gives the newest that it heard before, and exits 0 (trial).
- A yes counts when every machine evaluates, no other device holds a key that went, and no server would let one in: that is asked of the
  evaluated `users.users` of each, whichever file says it.
- Then the tree is signed and every device gets it. When the folder is another one by then, it is shown again.
- The copy in `/var/cache/monad-folder/tree` is what the rest works on.

## The states

`TestEachRoadOutOfAPutOut` and those beside it hold this table.

| Where it ends | The device and its keys | The secrets | The servers |
| --- | --- | --- | --- |
| no, or a stop, at the first yes | in | closed to nobody | as before |
| no, a stop, or a tree that cannot be, later | out of every device | open to its key | as before |
| yes | out, by value too | closed on every device, as far as a key was given | made of what the others hold |
| yes, a day before the history | the same | the same | by hand: no address is known |
| typed again, here or after another PC did it | the same tree | what is left | what is left |

## Open points

- Typed again with no network, the lock goes back to the one of before, also when the first time took the newest: nothing says who wrote it.
- The tree stays in the cache until the next start.
- A key of SSH that had another name also before the day is not known as one of the device: its person is in the list all the same.
