<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The folder taken back from its stick

`restore <stick>`, a package of monad (ADR 0242), typed on the day the PC is lost: "Start Again on a New PC" of `installer/README.md`. How a
copy is made: `claude_docs/code/scripts/copy.md`.

| File | What it holds |
| --- | --- |
| `program/cmd/restore/` | the command |
| `program/internal/restore/` | `restore.go`: the key, the choice, the files; `copies.go`: what a copy holds, and who made it |
| `program/restore.nix` | the package, `packages.restore`, with age, Git and OpenSSH; no machine has it |

## The order

1. `age` asks the passphrase, once, and gives the key of the stick with its list, which nobody writes without the passphrase: `# device
   <public key> <name>` for each device that was in then, and `# list <change>`, the change that held them.
2. It opens each `machines-*.age`. The history inside, `.monad-folder-history`, a bundle of Git, goes in one of its own, which goes away.
   All are opened before one is judged, also when the owner named one file: any may hold the change of the list.
3. A copy counts when its last change is signed by a device of the list, or by one that such a device let in since, and that is not out:
   `internal/rights`, as for a change that arrives. `First`, what the owner held at the beginning, is the last change that the copy and the
   list have in common: nobody let in the first PC, so without it nothing counts once that one is sold. Any other copy is named, with why.
4. A device has its name of the list, or the one that it came in by, with who let it in, by whose word: a stolen one writes any name in its
   own change.
5. The newest is the one whose history holds those of all the others, whatever their days say. When none does, it takes nothing and names
   each, with who changed it, when, and which of the others it does not hold in.
6. The files come from the change, not from the archive: what lies beside the history nobody signed. A first copy has no file of its own
   stick, which joins the history after it: the next copy, by hand, asks the passphrase once more.
7. What the folder already holds stays. A link stops it before the first file. Cut halfway, typed again it goes on.

- A stick last copied where there is no history has no list, and is refused with the words that open a copy by `age` and `tar` alone.
- The list is of one history, which the key and `devices/stick-<uuid>.json` (`lists`) name by its first change. In a folder with another, or
  none, as after a restore, `copy` does not know the stick, and by the passphrase writes the list anew, once no edit waits: before, it would
  disown the one whole copy.
- A PC that lost its key makes another, which nobody let in. So `copy` compares the key of each device with the one at the last change of
  `devices/stick-<uuid>.json`: once one is another, it stops, names each and how to take it out, and by hand writes the list anew.
- What nobody signed yet is held short: only the names that `copy` gives, two minutes for each copy, 256 MiB for it and each object inside,
  a bundle of Git alone. `Own` is no key, or an unsigned change would pass for one of who restores. No text of a copy reaches the terminal
  as it is.
- **Not held**: who has the stick can delete copies, or leave an older one of the owner, so the day and the device of the last change are
  said. A device stolen with the stick can leave a change of its own; one put out after the copy still counts in it. The first visit of
  another device, or of a server, settles both.

## Tests

- `restore_test.go`: real age, Git and signatures; a stand-in opens the key with no passphrase. A stranger, a device put out or that takes
  the name of another, files beside the history, two that changed apart.
- `sold_test.go`: the first PC sold before the list and after it; a friend of a thief, also on the list.
- `folder-stick`, in CI: the passphrase typed, beside a copy of a stranger with a later day.

## Open points

- Once the first PC was sold, an older copy is refused if no copy there holds the change of the list, as when somebody deleted it.
  `age` and `tar` open it.
- Of two that changed apart one is taken: what the other changed is written again by hand.
