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

- With a day it starts from the folder as it is, or what the owner mends by hand would not be in it until `nh os switch`, which builds as root
  what nobody approved yet.
- The list comes from Git: what decides most first, `flake.nix` at its top, twenty of each kind, then how many.
- The owner types yes, or **numbers**, `1 3-500`: those files come back as they were, and a new one goes. Each answer makes another tree. What only
  this machine had of them goes in `refs/monad/aside`.
- `flake.lock` is never in the list with a day: changed, or with none of before, it is made again on the one of before, by `nix flake update
  monad`. With no network, or when no machine can be made with the newest, it is the one of before; the screen gives commit and day. With
  neither, all stays closed.
- Nix gets its own home for that, or with no network it gives the newest heard before, and exits 0 (trial).
- Nix has three minutes for each answer: what never ends is a reason that the owner reads, as what does not evaluate.
- A yes counts when every machine evaluates, and no server lets in a key that went, or nobody of its own person: that is asked of its evaluated
  `users.users`, whichever file says it.
- Then the tree is signed and every device gets it. When the folder is another one by then, it is shown again, with whose change came.
- The copy in `/var/cache/monad-folder/tree` is what the rest works on. One put-out or let-in at a time.

## Whose a key is

A thief may give a key of the device another name, and its name to a key of somebody else. An SSH key is its second word alone.

| The device had it | Another name has it | Then |
| --- | --- | --- |
| before the day | now, or before too | it goes by each name, from what comes back too; the screen names them |
| since the day | before it | it is of the other: only the name of the device goes |
| since the day, or nobody knows since when | now | it stays, and the screen says so |

- A file by which another device has one of the first row is refused: its number takes it back or away. With "never" it is named.
- A key of somebody else that no name has any more is named.

## The states

`TestEachRoadOutOfAPutOut` and those beside it hold this table.

| Where it ends | The device and its keys | The secrets | The servers |
| --- | --- | --- | --- |
| no, or a stop, at the first yes | in | closed to nobody | as before |
| no, a stop, or a tree that cannot be, later | out of every device, by name; of this one alone when nothing can be made without it | open to its key | as before |
| yes | out, by value too | closed on every device, as far as a key was given | made of what the others hold |
| yes, a day before the history | the same | the same | by hand: no address is known |
| typed again, here or after another PC did it | the same tree | what is left | what is left |

## Open points

- Typed again with no network, the lock goes back to the one of before, also when the first time took the newest: nothing says who wrote it.
- The tree stays in the cache until the next start.
- A secret that comes meanwhile waits for the next put-out.
