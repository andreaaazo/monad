<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The folder taken back from its stick

`restore <stick>`, a package of monad (ADR 0242): "Start Again on a New PC" of `installer/README.md`. How a copy is made:
`claude_docs/code/scripts/copy.md`.

| File | What it holds |
| --- | --- |
| `program/cmd/restore/` | the command, and the question on the terminal |
| `program/internal/restore/` | `restore.go`: the key, the files; `copies.go`: the choice, what a copy holds, who made it; `servers.go` |
| `program/restore.nix` | the package, `packages.restore`, with age, Git and OpenSSH; no machine has it |

## The order

1. `age` asks the passphrase, once, and gives the key of the stick with its list, which nobody writes without the passphrase: `# device
   <public key> <name>` for each device that was in then, and `# list <change>`, the change that held them.
2. It opens each `machines-*.age`, whose history, `.monad-folder-history`, a bundle of Git, goes in one that goes away. All are opened before
   one is judged, also when one file is named: any may hold the change of the list.
3. A copy counts when its last change is signed by a device of the list, or by one that such a device let in since, and not out:
   `internal/rights`, as for a change that arrives. `First`, what the owner held at the beginning, is the last change that the copy and the
   list have in common: nobody let in the first PC, so without it nothing counts once that one is sold. Any other is named, with why.
4. A device has its name of the list, or the one that it came in by, with who let it in, by whose word: a stolen one writes any name in its
   own change.
5. The servers that the newest of these names are asked for what each device left (`claude_docs/code/modules/folder/carry.md`), by the SSH
   keys of the agent, and again while a newer copy names other devices: the same rule. One that gives nothing adds a line. For a copy named
   by its file none is asked.
6. The newest is the one whose history holds those of all the others, whatever their days say. When none does, it takes nothing and names
   each, with who changed it, when, and which of the others it does not hold in. The owner says which: `restore STICK DEVICE`.
7. One of a server is taken only on the word of the person. Who had a PC since the stick was last in may have signed a change by it, let in a
   device of their own, or given it to an honest PC that signed the last one: no program can tell. So it names each device that signed or
   came in since, and each file that changed, `flake.nix` first, and asks whether someone else may have had one. Only "no" takes it. Any
   other answer, or no terminal, takes the stick's, and says what stays on the servers. `restore STICK DEVICE` asks too.
   Another `flake.lock` proves nothing, as GitHub serves the commit of an open pull request under our name (trial): then the next step is
   `nix flake update monad`.
8. The files come from the change, not from the archive, where nobody signed them. A first copy has no file of its own stick, which joins the
   history after it: the next copy, by hand, asks the passphrase once more.
9. What the folder already holds stays. A link stops it before the first file. Cut halfway, typed again it goes on.

- A stick last copied with no history has no list, and is refused with the words that open a copy by `age` and `tar` alone.
- The list is of one history, which the key and `devices/stick-<uuid>.json` (`lists`) name by its first change. In a folder with another, as
  after a restore, `copy` by the passphrase writes the list anew, once no edit waits: before, it would disown the one whole copy.
- A PC that lost its key makes another, which nobody let in: `copy` stops once the key of a device changed since the last change of
  `devices/stick-<uuid>.json`, names it, and by hand writes the list anew.
- What nobody signed yet is held short: only the names that `copy` gives, two minutes for each copy, 256 MiB for it and each object inside,
  a bundle of Git alone. `Own` is no key, or an unsigned change would pass. No text of a copy reaches the terminal as it is.
- **Not held**: who has the stick can delete copies, or leave an older one, so the day and the device of the last change are said. A device
  stolen with it can leave a change of its own; one put out later still counts in it. The first visit of another device, or of a
  server, settles both.

## Tests

- `restore_test.go`: real age, Git and signatures; a stand-in opens the key. A stranger, a device put out or that takes the name of another,
  two that changed apart. `servers_test.go`: a server off, slow, spoiled, or that names one more.
- `sold_test.go`: the first PC sold before the list and after it; a friend of a thief, also on the list.
- `folder-stick`, in CI: the passphrase typed, beside a copy of a stranger with a later day.

## Open points

- Once the first PC was sold, an older copy is refused if none there holds the change of the list, and no server is asked.
- Of two that changed apart one is written again by hand.
