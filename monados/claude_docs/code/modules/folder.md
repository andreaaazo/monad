<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Folder

The history of `monad.nix.repository`, the owner's folder, so that their devices can keep it alike (ADR 0234). The design:
`claude_docs/reports/designs/2026-12-31-the-folder-kept-alike.md`.

Parts, in `claude_docs/code/modules/folder/`: `program.md`, what a look does; `joining.md`, what it takes from another device; `meet.md`,
how two devices meet; `let-in.md`, how a new one comes in; `builds.md`, why none takes the builds of another; `terminal.md`.

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the switch; the read-only places of the key and of the state |
| `key.nix` | the key of the device, and the agent that signs with it |
| `look.nix` | the look: its unit, when it starts, its settings, the assertions |
| `terminal.nix`, `terminal-test.nix` | what each new terminal says |
| `tunnel-key.nix`, `meet.nix`, `wire.nix` | how it meets the other devices |
| `enter.nix`, `guest.nix` | the command of the owner, and how a new device comes in |
| `program/` | the program |
| `tests.nix` | the unit tests: each unit whole |
| `vm-test/` | `test:slice`: `folder`, the key closed to the person, a switch, a terminal, a look killed, a change of another device, a power cut; `folder-meet`, two PCs and a stranger; `folder-let-in`, a new PC that comes in |

## How it works

- `monad.folder.enable`, on for the workstation alone: a server has no whole folder.
- `monad-folder.service` looks as the person, whose the folder is, each minute after the last one ended (`OnUnitInactiveSec`, which reads no
  clock), and when `/nix/var/nix/profiles` changes, so that a change leaves at once after `nh os switch`.
- **It never fails for systemd.** A unit in state `failed` makes the switch exit 4 (`switch-to-configuration-ng`), and nh then does not
  keep the new system (4.5.2, `nixos.rs`). So `ExecStart=-`, no limit of starts on units and sockets (five in ten seconds, by default, hit
  twice in a VM), `OOMPolicy=continue`, and nine minutes in the program inside the ten of the unit.
- A switch stops no look (`restartIfChanged`), and a stop kills Nix but lets Git end (`KillMode=mixed`): its locks would stay.
- It writes in the folder and in `/var/lib/monad-folder`, `0700`, kept through a reboot. It sees no home: what Nix fetches is in
  `/var/cache/monad-folder`, emptied at each start as the home is. The network is open to it, for the sources of a new lock.
- systemd makes `/var/lib/monad-folder`, `/var/cache/monad-folder` and `/run/monad-folder`, whose parents are root's; only the person follows
  a name inside.
- 2 GiB at most, and only when the processor rests: a machine takes 630 MiB and 2.4 s, once the folder changed.
- `RuntimeDirectoryPreserve`, or the mark of the first look after a start would go at each end, and with it the locks of a Git of the owner.
- On a new PC the folder makes another system than the one installed, since `key.pub` joins it after the build: the first state enters the
  history all the same, then a notice asks for `nh os switch`.

## The key

- `monad.folder.key`, `/persist/keys/folder_ed25519`, root's alone, made when it is missing: written beside, synced, then renamed.
- `ssh-agent` of OpenSSH holds it, as the person, since an agent answers only its own user and root (`ssh-agent.c`). Root gives it the key,
  so no program of the person reads it: not the file, nor the memory of the agent, which cannot be traced (VM test).
- **Root gives nothing by a name that the person can change.** systemd makes the socket in `/run/monad-folder-key/`, a folder of root, and the
  agent inherits it. In a folder of the person, a program of theirs put its own agent and got the key (VM test, a thief in
  a loop over thirty starts).
- Socket and agent live as long as a look or a visit (`StopWhenUnneeded`): a program of the person can ask for a signature only then, and one that
  empties the agent spoils one look. The agent ends with 2 at each stop (trial), which `SuccessExitStatus` takes for well.
- The memory of the agent is closed by Yama, on in the kernel of NixOS, until the agent closes it itself; the VM test reads its setting.
- A machine that lost it, or was installed again, makes another: the look writes it in `devices/<host>.json`.

## Rejected

| Option | Why not |
| --- | --- |
| An agent that stays | it signs at any time for any program of the person, and stays empty once emptied (trial) |
| The look fails its unit | the switch then keeps no new system |
| The builds of another PC | faster on a cable alone, slower once that PC is off: `builds.md` |

## Open points

- No test fetches a lock's sources inside the sandbox: the flake of the VM has none. A trial did.
- Not measured: what a minute costs a battery.
