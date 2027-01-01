<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The program of the folder

`modules/folder/program/`. `monad-folder <settings.json> look`: one look at the owner's folder (ADR 0234). Who starts it:
`claude_docs/code/modules/folder.md`.

| Package | What it holds |
| --- | --- |
| `cmd/monad-folder/` | the command; it holds the state for one program at a time, and says a failure as a notice |
| `internal/look/` | one look: `look.go` its order, `judged.go` whether a change leaves, `asks.go` what the owner must mean |
| `internal/history/` | Git: `history.go` reads and copies states, `sign.go` signs, `visit.go` gives and takes |
| `internal/{rights,arrival}/` | `claude_docs/code/modules/folder/joining.md` |
| `internal/judge/` | which system each machine of a folder gets, by `nix eval`, and which one this machine keeps |
| `internal/device/` | `devices/<name>.json` |
| `internal/{tunnel,meet}/` | `claude_docs/code/modules/folder/meet.md` |
| `internal/notice/` | `notices.json`, for the owner, and `notices.txt` for a terminal: `?` for a letter that one obeys |
| `internal/{command,place}/` | how a program runs, with no variable of the shell; a file put in place whole, and the hold |
| `{cmd,internal}/restore/` | `claude_docs/code/modules/folder/restore.md` |
| `internal/trial/` | for the tests: a folder, and an agent with a true key |

## A look

1. On another branch than `folder`, on an older state or in the middle of a merge, it does nothing and says so.
2. It gives back a `flake.lock` that a power cut left empty, and writes `devices/<host>.json` with its own key.
3. A private key, a link or a clone inside: nothing leaves. The key comes first, or an object of Git would keep it.
   A link into `/nix/store/` alone is left out and named: a build leaves it where it is typed, and it holds nothing of the owner. By where
   it leads, as Nix knows its own (2.35.6, `indirect-root-store.cc`), not by its name: `result-man`, or one that leads nowhere any more.
4. The state of the folder is a tree of Git, by an index of its own: that of the owner stays theirs. `copied` is left out, and a half file.
5. The same as the last change given: nothing, but a word when this machine keeps another system.
6. Not the state that the look before saw: it may still be on its way.
7. A private key in a commit by hand stops it, also one that a later commit took away, and before the first change too.
8. A machine, a person or a device that is gone, or a device that comes, waits for a commit by hand, which says yes. After `git reset` only a
   commit on top of the last change given counts.
9. Every machine must evaluate, this one among them. Then it leaves when this machine keeps what the folder makes of it, when it changes
   nothing for this one, or when it is the first.
10. It signs what it judged: `Tips`, read before the files, is the old value of both names; a commit typed meanwhile waits.
11. It takes what the other devices gave: `claude_docs/code/modules/folder/joining.md`.

- A verdict is kept in `looked.json` by the name of the state, so a folder that waits costs no evaluation. Only an exit 1 of Nix is one: else
  the next look asks again.
- `--read-only`: 2.4 s for a machine, not 3.3, and 630 MiB (measured), so one process for each.

## The history

- `/var/lib/monad-folder/history`, SHA-256. A `.git` file in the folder names it: inside, `path:` copies it whole into the store (trial).
- `refs/heads/folder` is the owner's, `refs/monad/folder` what the others are given: signed changes alone. Both move in one step, or neither.
- A commit by hand is made again with its words, author, date and parents, and a signature. After `git reset` or `--amend` it comes after the
  last change given: a history is only added to.
- The index of the owner follows, held by its lock while the names move, or nothing moves: `git status` never lies.
- `syncfs` on the folder comes before the names: else a power cut takes back the files, not the history, and a look then undoes the change
  (VM test).
- `info/attributes` turns off what a `.gitattributes` of the folder would change in a file, or the state judged is not the one it holds.
- Each call names its configuration, and reads no other; `core.fsync=all`, for a power cut.
- A cut leaves locks of Git, which would stop every later look: the first look after a start takes them away, by a mark in `/run`. A stop waits
  for Git to end instead.

## What others may rely on

- `notices.json`: a list of `kind`, `text`, `files`, written whole at each look. `text` is one line, that each new terminal
  prints.
- `devices/<name>.json`: `version` 1. A new field joins it with no new version; an unknown version is refused by name, and the file stays.

## Open points

- The pattern of a private key is written twice, here and in `scripts/secrets/secrets`.
- No test holds `--topo-order`: only a clock that went back shows it. `test:slice` cuts right after a sync.
