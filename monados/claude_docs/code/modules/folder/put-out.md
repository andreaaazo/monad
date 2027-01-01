<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a device goes out

`sudo monad-folder put-out <name>`, for a lost PC, a stick or a server (ADRs 0240, 0266). With no name it lists what is there.

| Part | What it does |
| --- | --- |
| `cmd/monad-folder/putout.go` | the command, as root: its order, the secrets, the servers |
| `cmd/monad-folder/agree.go` | what the owner is shown, asked and answers |
| `cmd/monad-folder/parting.go` | the words as the person: `leaves` says what goes, `puts` does it, `readers` which secrets are open |
| `cmd/monad-folder/tree.go` | the same: `offers` makes the tree, `approves` gives it, `reseals` gives the closed secrets |
| `cmd/monad-folder/servers.go` | the update of each server |
| `internal/look/{out,tree}.go` | the change, with a history or none; what the tree stands on, its lock, how the folder becomes it |
| `internal/data/`, `internal/device/kind.go` | the files of data, by Nix; what a device is, also when its file does not read |
| `vm-test/put-out.{nix,py,exp}` | `folder-put-out`: a theft with a day, then a server |

## What goes

1. `devices/<name>.json`, and `hosts/<name>/`: the screen gives the `git restore` that brings that back.
2. Its key in `sshKeys`: the one with its name, else the owner is asked, again after an empty answer.
3. All in one signed change, by `Look.Tells` (`claude_docs/code/modules/folder/let-in.md`), after one yes. A stop after it waits for the change.

- `person.nix` is read by `nix-instantiate`, with `pure-eval`, and written whole by `toPretty` of nixpkgs, whose `lib`, 2.3 MiB, ships: a
  comment is lost, and the question says so.
- It refuses this machine, a person of a server left with no key, what `Look.Tells` refuses.
- Out wins (`claude_docs/code/modules/folder/joining.md`). `Look.Went` names the change that put it out, never a join that carries it.
- Terminals say for a day who went out, by whose word (`came.md`).

## What the rest works on

Then the owner agrees on one tree: `tree.md`. Each device gets it, and the secrets and the servers work on a copy of it. Nothing is opened, and
no server is touched, before.

## A folder with no history yet

- The only PC is lost, and a new one has its folder from the stick: the look waits for a first visit, and names this command. The file of the
  device goes last: after a cut the same word finds it. Then the history begins.

## The secrets

- `path:<tree>#lib.secrets.plan` says which files a key of no reader opens. Their values are to write anew: who went out keeps its copy.
- For each owner it asks where the copy of their key is, then runs `secrets sync` in the tree, as the person, by `systemd-run --pty`: root sees no
  key. What it closed is given to every device, also after a stop. A stop exits 0 (trial), so the plan is asked again.

## The servers

`servers.md`: each is shut, updated and followed until it keeps a version without the key. An unread output: `unread.md`.

## Open points

- `folder-put-out` builds on its server a stand-in around a real activation, and closes no secret.
- The lost device put out a PC, and the owner puts it out on one that had heard that: the PC stays out (trial).
