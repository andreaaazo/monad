<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Folder

The history of `monad.nix.repository`, the owner's folder, so that their devices can keep it alike (ADR 0234). The design:
`claude_docs/reports/designs/2026-12-31-the-folder-kept-alike.md`.

Parts, in `claude_docs/code/modules/folder/`: `program.md`, what a look does; `history.md`, what it keeps; `copy.md`, what a copy of that may hold;
`joining.md`, what it takes from another device; `arriving.md`, how that gets in; `choosing.md`, what it asks; `meet.md`, how two meet;
`carry.md`, `carry-when.md`, `carry-told.md`, `visit.md`, a server that carries it; `came.md`, what a terminal says of each device; `let-in.md`, how one comes in; `put-out.md`, `goes.md`,
`tree.md`, `servers.md`, `unread.md`, how one leaves; `builds.md`, why none takes the builds of another; `terminal.md`; `stick.md`; `restore.md`.

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the switch; the read-only places of key and state |
| `key.nix` | the device's key, the agent that signs |
| `look.nix` | the look: unit, start, settings, assertions |
| `terminal.nix`, `terminal-test.nix` | what each new terminal says |
| `tunnel-key.nix`, `meet.nix`, `wire.nix`, `devices.nix` | how it meets the other devices |
| `enter.nix`, `guest.nix` | the owner's command, and how a new device comes in |
| `confined.nix` | what no unit may do |
| `age.nix` | `age` and `age-keygen` alone, copied: nixpkgs has no smaller output |
| `program/` | `program.md` |
| `tests.nix`, `scripts-test.nix` | the unit tests |
| `vm-test/` | `test:slice`: `folder`, the key closed to the person, a switch, a terminal, a kill, a power cut; `folder-meet`, a stranger, a choice; `folder-let-in`, a new PC; `folder-put-out`, a theft; `folder-carry`, a server; `folder-stories{,-more}`, eighty random stories, half of a thief |

## How it works

- `monad.folder.enable`, on for the workstation alone: a server carries it sealed (`carry.md`).
- `monad-folder.service` looks as the person, whose the folder is, each minute after the last one ended (`OnUnitInactiveSec`, which reads no
  clock), and at once after `nh os switch` or an answer of the owner.
- **It never fails for systemd.** A unit in state `failed` makes the switch exit 4 (`switch-to-configuration-ng`), and nh then does not
  keep the new system (4.5.2, `nixos.rs`). So `ExecStart=-`, no limit of starts on units and sockets, `OOMPolicy=continue`, and nine minutes
  in the program inside the ten of the unit.
- A switch stops no look (`restartIfChanged`), and a stop kills Nix but lets Git end (`KillMode=mixed`): its locks would stay.
- It writes in the folder and in `/var/lib/monad-folder`, `0700`, kept through a reboot. What Nix fetches is in
  `/var/cache/monad-folder`, emptied at each start as the home is. The network is open, for the sources of a new lock.
- **It sees only its folder, and changes no lock**: `sight.md`.
- systemd makes its three folders, whose parents are root's; only the person follows a name inside.
- 2 GiB at most, and only when the processor rests: a machine takes 630 MiB and 2.4 s, once the folder changed.
- `RuntimeDirectoryPreserve`, or the mark of the first look after a start would go at each end, and with it the locks of a Git of the owner.
- On a new PC the folder makes another system than the one installed, since `key.pub` joins it after the build: the first state enters the
  history all the same, then a notice asks for `nh os switch`.

## The key

- `monad.folder.key`, `/persist/keys/folder_ed25519`, root's alone, made when it is missing: written beside, synced, then renamed.
- `ssh-agent` of OpenSSH holds it, as the person, since an agent answers only its own user and root (`ssh-agent.c`). Root gives it the key,
  so no program of the person reads it: not the file, nor the memory of the agent, which cannot be traced (VM test).
- **Root gives nothing by a name that the person can change.** systemd makes the socket in `/run/monad-folder-key/`, a folder of root, and the
  agent inherits it. In a folder of the person, a program of theirs put its own agent and got the key (VM test).
- Socket and agent live as long as a look or a visit (`StopWhenUnneeded`): a program of the person can ask for a signature only then, and one that
  empties the agent spoils one look. The agent ends with 2 at each stop, hence `SuccessExitStatus`.
- The memory of the agent is closed by Yama, on in NixOS, until the agent closes it itself (VM test).
- A machine that lost it, or was installed again, makes another: the look writes it in `devices/<host>.json`.

## Rejected

| Option | Why not |
| --- | --- |
| An agent that stays | it signs at any time for any program of the person, and stays empty once emptied (trial) |
| The look fails its unit | the switch then keeps no new system |
| The builds of another PC | slower once that PC is off: `builds.md` |

## Open points

- No test fetches a lock's sources inside the sandbox: the flake of the VM has none. A trial did.
- Not measured: the cost for a battery.
