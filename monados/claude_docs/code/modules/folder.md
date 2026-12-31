<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Folder

The history of `monad.nix.repository`, the owner's folder, so that their devices can keep it alike (ADR 0234). The design:
`claude_docs/reports/designs/2026-12-31-the-folder-kept-alike.md`. Today one workstation keeps its own; no other device takes it yet.

Part: `claude_docs/code/modules/folder/program.md`, what a look does.

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the switch; the read-only places of the key and of the state |
| `key.nix` | the key of the device, and the agent that signs with it |
| `look.nix` | the look: its unit, when it starts, its settings, the assertions |
| `program/` | the program |
| `tests.nix` | the unit tests: each unit whole |
| `vm-test/` | `test:slice`: the key closed to the person, a switch, the timer, a power cut |

## How it works

- `monad.folder.enable`, on for the workstation alone: a server has no whole folder. With one PC it gives the history and the way back, with
  no step more.
- `monad-folder.service` looks as the person, whose the folder is, each minute after the last one ended (`OnUnitInactiveSec`, which reads no
  clock), and when `/nix/var/nix/profiles` changes, so that a change leaves at once after `nh os switch`.
- It writes in the folder and in `/var/lib/monad-folder`, `0700`, kept through a reboot. It sees no home: Nix keeps what it fetches in the
  state. The network is open to it, for the sources of a new lock.
- 2 GiB and ten minutes at most, and only when the processor rests: a machine takes 630 MiB and 2.4 s, only when the folder changed.
- `RuntimeDirectoryPreserve`, or the mark of the first look after a start would go at each end, and with it the locks of a Git of the owner.
- It asserts `monad.nix` with the whole folder, persistence and the users.

## The key

- `monad.folder.key`, `/persist/keys/folder_ed25519`, root's alone, made when it is missing: written beside, synced, then renamed.
- `ssh-agent` of OpenSSH holds it, as the person, since an agent answers only its own user and root (`ssh-agent.c`). Root gives it the key,
  so no program of the person reads it: not the file, nor the memory of the agent, which cannot be traced (VM test). Such a program can still
  ask for a signature while it runs.
- systemd opens the socket, `/run/monad-folder-key/agent`; the look waits for the unit, which has started once it holds the key.
- A reinstalled machine makes another: the look writes it in `devices/<host>.json`.

## Open points

- A look that fails does it each minute, in the journal and in `systemctl --failed`: until increment 7 nothing else tells.
- No benchmark: what a minute costs a battery is not measured.
