<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The program of the folder

`modules/folder/program/`. `monad-folder <settings.json> look`: one look at the owner's folder (ADR 0234). Who starts it:
`claude_docs/code/modules/folder.md`.

| Package | What it holds |
| --- | --- |
| `cmd/monad-folder/` | one program at a time, and a failure said as a notice |
| `internal/look/` | one look: `look.go` its order, `judged.go` whether a change leaves, `asks.go` what the owner must mean; `word.go`: `let-in.md`; `came.go`, `hands.go`: `came.md` |
| `internal/history/` | Git: `history.go` reads and copies states, `sign.go` signs, `visit.go` gives and takes, `sealed.go` packs |
| `internal/{rights,arrival}/` | `claude_docs/code/modules/folder/joining.md` |
| `internal/judge/` | which system each machine of a folder gets, by `nix eval`, and which one this machine keeps |
| `internal/{device,data}/` | `devices/<name>.json`, `*.nix` |
| `internal/{tunnel,meet}/` | `claude_docs/code/modules/folder/meet.md`; `carry.md` |
| `internal/notice/` | `notices.json`, for the owner, and `notices.txt` for a terminal: `?` for a letter that one obeys |
| `internal/{command,place}/` | how a program runs, with no variable of the shell; a file put in place whole, and the hold |
| `{cmd,internal}/restore/` | `claude_docs/code/modules/folder/restore.md` |
| `internal/trial/` | for the tests: a folder, and an agent with a true key. On a disk they take 2.4 times as long |

## A look

1. On another branch than `folder`, an older state or amid a merge, it does nothing and says so.
2. It gives back a `flake.lock` that a power cut left empty, and writes `devices/<host>.json` with its own key.
3. A private key, a link or a clone inside: nothing leaves. The key comes first, or an object of Git would keep it.
   A link into `/nix/store/`, as of a build, is left out and named, by target, as Nix does (`indirect-root-store.cc`); not in the place
   of a file that the others have. So are the largest new files past 256 MiB in all, unread: no copy takes more, and a history keeps what it
   once held. A commit by hand with one is refused, with the line that takes it back. What another device has under its name does not come until
   it is moved.
4. The state of the folder is a tree of Git, by its own index. `copied` is left out, and a half file, `.monad-folder-*`.
5. The same as the last change given: nothing, but a word when this machine keeps another.
6. Not the state that the look before saw: it may still be on its way.
7. A private key in a commit by hand stops it, also one taken away since, and before the first change.
8. A machine, a person or a device that is gone, or a device that comes, waits for a commit by hand, which says yes. After `git reset` only a
   commit on top of the last change given counts.
9. Every machine must evaluate. Then it leaves when this machine keeps what the folder makes of it, when it changes nothing
   for this one, or when it is the first.
10. It signs what it judged: `Tips`, read before the files, is the old value of both names; a commit typed meanwhile waits.
11. It takes what the other devices gave: `claude_docs/code/modules/folder/joining.md`.

- A verdict is kept in `looked.json` by the name of the state, so a folder that waits costs no evaluation. Only an exit 1 of Nix is one.
- `--read-only`: 2.4 s for a machine, not 3.3, and 630 MiB (measured): one process each.

## The history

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

## What others may rely on

- `notices.json`: a list of `kind`, `text`, one line, and `files`, written whole at each look. A name in what to type goes
  through `notice.Typed`: another device chose it.
- `devices/<name>.json`, version 1: `signs`, `meets`, `person`, `opens` of a workstation, `opens` of a stick, `address`, `identity` of a
  server. A new field joins it, flat: `meet.md`. An unknown version is refused by name.

## Open points

- The pattern of a private key is written twice, here and in `scripts/folder.bash`.
- No test holds `--topo-order`, which a clock gone back shows.
