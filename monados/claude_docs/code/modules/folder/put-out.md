<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a device goes out

`sudo monad-folder put-out <name>`, for a lost PC, a stick or a server (ADR 0240). With no name it lists what is there.

| Part | What it does |
| --- | --- |
| `cmd/monad-folder/putout.go` | the command, as root: its order and its questions |
| `cmd/monad-folder/parting.go` | the words as the person: `leaves` says what goes, `puts` does it, `readers` which secrets are open |
| `cmd/monad-folder/servers.go` | the update of each server |
| `internal/look/out.go` | the change, with a history or none; by which one a device went; what changed since a day |
| `internal/data/` | the files of data, read and written by Nix, and the plan of the secrets |
| `internal/device/kind.go` | what a device is, also when its file does not read |
| `vm-test/put-out.{nix,py,exp}` | `folder-put-out`: a PC, one that is lost, a server |

## What goes

1. `devices/<name>.json`, and `hosts/<name>/`: the screen gives the `git restore` that brings that back.
2. Its key in `sshKeys`: the one with its name, else the owner is asked, again after an empty answer.
3. All in one signed change, by `Look.Tells` (`claude_docs/code/modules/folder/let-in.md`), after one yes. A stop after it waits for the change.

- A thief may have written a `key.pub`, which says who reads the secrets. So before a key or a server it asks since which day someone else may
  have had the device, and wants a yes on each file that changed since, by the log of `refs/monad/folder` on this PC. Never by who wrote it: a
  thief changes key, or lets in another.
- `person.nix` is read by `nix-instantiate`, with `pure-eval`, and written whole by `toPretty` of nixpkgs, whose `lib`, 2.3 MiB, ships: a
  comment is lost, and the question says so.
- It refuses this very machine, a person of a server left with no key, and what `Look.Tells` refuses.

## What keeps it out

- Out wins (`claude_docs/code/modules/folder/joining.md`): it comes back by no visit.
- `Look.Went` names the change that put it out, never a join that carries it: before a join stands what the lost device itself wrote.
- Terminals say for a day who went out, by whose word (`internal/look/came.go`): a thief may put an honest one out first. Its
  line restores that one from the state before: the change may hold more, or be a join.

## A folder with no history yet

- The only PC is lost, and a new one has its folder from the stick: the look waits for a first visit, and names this command, which takes the
  files out, the one of the device last: after a cut the same word finds it. Then the history begins.

## The secrets

- `path:<folder>#lib.secrets.plan` says which files a key of no reader opens. Their values are to write anew: who went out keeps its copy.
- For each owner it asks where the copy of their key is, then runs `secrets sync` as the person, by `systemd-run --pty`: root sees no key. A stop
  of it exits 0 (trial), so the plan is asked again.

## The servers

- Each one that a key which went enters and, for a device that wrote, every one, by the door of its `signs`.
- Root gives them to `updates` as one word of JSON: that unit has the terminal of the person and a PATH, and no agent, history or git.
- `nh os test`, then `nh os switch`, by the `address` and `identity` of `devices/<server>.json`. nh gives `NH_SSHOPTS` to Nix as it is, so no
  option holds a space, and wants an IPv6 address in brackets, which ssh does not (`remote.rs`).
- Left alone is one that both runs and keeps what the folder makes. The links do not say that it stays, only its greeting does: the words send
  there. One that fails, or that a Ctrl-C leaves, is named at the end.
- The owner then restarts it, confirms, and deletes the older versions, which let the lost key in.
- With no history yet nothing is updated: a new PC may have no key that enters (`installer/README.md`).

## Open points

- `folder-put-out` builds on its server a stand-in around a real activation; `update-remote` builds a real one.
- A key that only the agent of the owner holds does not enter from the unit: ssh reads `~/.ssh` alone there.
- The lost device put out a PC, and the owner puts it out on one that had heard that: the PC stays out, and what it wrote since leaves its own
  folder (trial).
- Another machine that changed the same `person.nix` apart has a question on its lines, since the file is written whole.
