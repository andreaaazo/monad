<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What an update still asks

The next command to type after a switch or a restart of a server, for a person and for a program (ADRs 0147, 0275).

## Files

| File | What it holds |
| --- | --- |
| `program/cmd/monad-boot/next.go` | `next`: of each state, its word and its text |
| `program/internal/running/` | what the guard and the mirror wrote of this start |
| `login.nix`, `confirm.nix` | who enters reads it; who tests a version, and `monad.boot.program` |
| `greeting.nix` | `stays`, for who enters: `claude_docs/code/modules/login.md` |

## For a person

- `monad-boot stays` prints it: `nh os switch` for a version only tested, the restart for one in `waits`, when it or one that stays runs, or
  once the guard died, `confirm` for one in its trial or of a write that did not end. When an older one runs it names both ways on: what
  undoes the newer one never follows `type:`.
- It exits 65, and no disk enters, while a restart may start another version: one tested or on trial, one that waits, and one written as the
  last that is in a slot of a disk that is here.
- Else 0, with its text all the same: one that did not stay, by its root; and the version that runs on no disk that is here, before one that
  no disk here holds, or after a `confirm` that none took. When the disks left take no write, only a new one helps.
- `status` says the same, and exits 0.
- By 65 `join`, `replace` and `keep` refuse, a cut `replace` waits, and `monad-folder` asks again; the greeting takes both.
- The activation of a test runs `status`, and `mirror.sh` ends so.
- Not the guard: a disk that hangs would stop it.

## For a program

- `monad-boot left-to-type` says one word, and exits 0: `nothing`, `restart` or `command`; 70 when a fact does not read. One function gives
  it to root with the text, so the two cannot part there.
- **The rule**: no update is open when no version was ever recorded and the one that started runs, or when every `newest-<serial>` names the
  one that runs, and a slot, `-a` or `-b`, of a disk that is here holds it. Any other state is open, an older entry of the
  menu too.
- A disk is here when the device of its start partition is, by `boot.json` of the version that runs. One that is there but dead counts: md
  may show it, `faulty`, but it must also be the only one written, and `monad-disks status` names it.
- `/run/monad-boot` is root's: any other account gets the rule from the roots alone.

| State | Root | Others |
| --- | --- | --- |
| tested; on trial; an older entry; a write cut halfway; on no disk that is here | `command` | `command` |
| it waits for its restart; its guard died | `restart` | `command` |
| it stays, and another one waits | `restart` | `nothing` |
| the last one written, tested over an older one | `command` | `nothing` |
| gone back with no restart, and never a record | `nothing` | `command` |
| confirmed; gone back | `nothing` | `nothing` |

- In the third and the fourth, others read `nothing` where an update is open: harmless, as a restart keeps the version that runs.
- Who asks takes the program of its own version, by `monad.boot.program`, so the word is no published interface: the one that started may be
  older, and answer 64. `stays` is one, with its exits.

## A write that was cut

- It leaves two records: an open update, until the next start, or `confirm`, ends it (`cut.md`). From the start until then, seconds, or 90
  with a disk missing, the word is `command`. No login waits for it, as a dead disk would hold each one.

## What another version wrote

- The guard and the mirror are those of the version that started, and who reads them may be another one. So the files of `/run/monad-boot`,
  `/var/lib/monad-boot/failed` and the lock of the writes keep their names and form: a new form is a new file, beside the old one.
- `tests.nix` holds the names, in Go and in Bash; `running_test.go` holds the form of each, as recorded today: a change of both sides is red.

## Tests

- `next_test.go`: each state, as root and not, and each fact that does not read.
- nix-unit: the names above; the program that `monad-boot` asks for the disks in use.
- `update-restarted`: the command, each time, and none after a power cut right after the confirmation.

## Open points

- While a confirmation writes, who enters reads that it did not end.
