<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Folder

The history of the owner's folder (ADR 0234), so that their devices can keep it alike. The design:
`claude_docs/reports/designs/2026-12-31-the-folder-kept-alike.md`. Today the program alone, that nothing runs yet; the slice, the joining
of another device and the way between two PCs follow.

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

1. On another branch than `folder`, or an older state, it does nothing and says so: a draft of the owner.
2. It gives back a `flake.lock` that a power cut left empty, and writes `devices/<host>.json` with its own key.
3. A private key, a link or a clone inside: nothing leaves. The key is looked for before Git reads the files, or an object would keep it.
4. The state of the folder is a tree of Git, by an index of its own: that of the owner stays theirs. `copied` is left out, and a half file.
5. The same as the last change given: nothing, but a word when this machine keeps another system.
6. Not the state that the look before saw: it may still be on its way.
7. A machine, a person or a device that is gone, or a device that comes, waits for a commit by hand, which says yes.
8. Every machine must evaluate. Then it leaves when this machine keeps what the folder makes of it, or when it changes nothing for this one.
9. It signs.

- A verdict is kept in `looked.json` by the name of the state, so a folder that waits costs no evaluation. One that lacks the network is not
  kept.
- `--read-only`, or each evaluation would write recipes in the store: 2.4 s for a machine, 630 MiB, not 3.3 (measured). One process for
  each, since memory adds up.

## The history

- `/var/lib/monad-folder/history`, SHA-256. A `.git` file in the folder names it: inside, `path:` copies it whole into the store (trial).
- `refs/heads/folder` is the owner's, `refs/monad/folder` what the others are given: signed changes alone. Both move in one step, and
  neither when the owner committed meanwhile.
- A commit by hand is made again with its words, author and parents, and a signature. After `git reset` the last change given stays a
  parent: a history is only added to.
- Each call names its configuration, and none of the machine or of the person is read. `core.fsync=all`, since a change given must not
  come back from a power cut.
- A cut leaves locks of Git, which would stop every later look: the first look after a start takes them away, by a mark in `/run`.
- The key is in an agent, `key::` in `user.signingKey`: Git gives `ssh-keygen` its public half.

## What others may rely on

- `notices.json`: a list of `kind`, `text`, `files`, written whole at each look. `text` is one line that says what to type.
- `devices/<name>.json`: `version` 1. A new field joins it with no new version; an unknown version is refused by name, and the file stays.

## Open points

- The pattern of a private key is written twice, here and in `scripts/secrets/secrets`.
- A key that is in the folder for less than a look, or in a form that the pattern lacks, passes.
- A fifo or a socket in the folder stops it as a link does.
