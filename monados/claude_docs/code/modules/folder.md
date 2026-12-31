<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Folder

The history of the owner's folder (ADR 0234), so that their devices can keep it alike. The design:
`claude_docs/reports/designs/2026-12-31-the-folder-kept-alike.md`. Today the program
alone, that nothing runs yet.

## The program

`modules/folder/program/`, `monad-folder <settings.json> look`.

| Package | What it holds |
| --- | --- |
| `cmd/monad-folder/` | the command; it holds the state for one program at a time, and says a failure as a notice |
| `internal/look/` | one look: `look.go` its order, `judged.go` whether a change leaves, `asks.go` what the owner must mean |
| `internal/history/` | Git: `history.go` reads and copies states, `sign.go` signs |
| `internal/judge/` | which system each machine of a folder gets, by `nix eval`, and which one this machine keeps |
| `internal/device/` | `devices/<name>.json` |
| `internal/notice/` | `notices.json`, what the owner has to know |
| `internal/{command,place}/` | how a program runs, with no variable of the shell; a file put in place whole, and the hold |
| `internal/trial/` | for the tests: a folder, and an agent with a true key |

## A look

1. On another branch than `folder`, on an older state or in the middle of a merge, it does nothing and says so.
2. It gives back a `flake.lock` that a power cut left empty, and writes `devices/<host>.json` with its own key.
3. A private key, a link or a clone inside: nothing leaves. The key comes first, or an object of Git would keep it.
4. The state of the folder is a tree of Git, by an index of its own: that of the owner stays theirs. `copied` is left out, and a half file.
5. The same as the last change given: nothing, but a word when this machine keeps another system.
6. Not the state that the look before saw: it may still be on its way.
7. A private key in a commit by hand stops it, also one that a later commit took away, and before the first change too.
8. A machine, a person or a device that is gone, or a device that comes, waits for a commit by hand, which says yes. After `git reset` only a
   commit on top of the last change given counts.
9. Every machine must evaluate, this one among them. Then it leaves when this machine keeps what the folder makes of it, or when it changes
   nothing for this one.
10. It signs what it judged: `Tips`, read once, is the old value of both names, so a commit typed meanwhile stops it, and the next look judges it.

- A verdict is kept in `looked.json` by the name of the state, so a folder that waits costs no evaluation. Only an exit 1 of Nix is one: a
  fetch with no network, a stop or a Nix out of memory says nothing, and the next look asks again.
- `--read-only`: 2.4 s for a machine, not 3.3, and 630 MiB (measured), so one process for each.

## The history

- `/var/lib/monad-folder/history`, SHA-256. A `.git` file in the folder names it: inside, `path:` copies it whole into the store (trial).
- `refs/heads/folder` is the owner's, `refs/monad/folder` what the others are given: signed changes alone. Both move in one step, and
  neither when the owner committed meanwhile.
- A commit by hand is made again with its words, author, date and parents, and a signature. After `git reset` or `--amend` it comes after the
  last change given: a history is only added to.
- The index moves before the names: when another Git holds it nothing is given, and `git status` never lies.
- `info/attributes` turns off what a `.gitattributes` of the folder would change in a file, or the state judged is not the one it holds.
- Each call names its configuration, and reads none of the machine or of the person; `core.fsync=all`, for a power cut.
- A cut leaves locks of Git, which would stop every later look: the first look after a start takes them away, by a mark in `/run`.

## What others may rely on

- `notices.json`: a list of `kind`, `text`, `files`, written whole at each look. `text` is one line that says what to type.
- `devices/<name>.json`: `version` 1. A new field joins it with no new version; an unknown version is refused by name, and the file stays.

## Open points

- The pattern of a private key is written twice, here and in `scripts/secrets/secrets`.
- No test holds `Sync` in `internal/place/`, nor `--topo-order`: only a power cut, or a clock that went back, shows them.
- A key in a form that the pattern lacks passes.
