<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# SSH

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | schema: the switch, the keys of the person, where the key of the machine is |
| `login.nix` | who enters: the person of `monad.users`, by key alone |
| `identity.nix` | the key of the machine, and its check before a switch |
| `limits.nix` | how many connections still logging in one source may hold |
| `key.nix`, `key-test.nix` | the check and what it says; its test, with no virtual machine |
| `tests.nix` | unit tests: what the types and the assertions refuse, and every value |
| `vm-test/` | the server and another machine on its wire, in CI (`claude_docs/code/tests.md`) |

## How it works

- `modules/ssh/` is the one way into a machine from another, turned on by the server role. A
  slice, not `core/`: nobody enters a workstation.
- It asserts `monad.users`, whose person is the only one in `AllowUsers`, and
  `monad.persistence`, where the key of the machine is. With no key of the person the
  evaluation stops: nobody could enter.
- No password, no keyboard-interactive, no key from the home: a program of the person could
  add one there, and it would outlive the program.
- `sudo` still asks the password: a stolen key opens the account, not the machine.
- The keys come from `sshKeys` of the person (`claude_docs/code/people.md`): the name of a
  device, then an Ed25519 key with no option and no comment (ADR 0099). Its type refuses a
  private key, which would enter a public repository.
- That type has no empty value (`emptyValue = { }`), or a person who leaves `sshKeys` out
  would have none in silence, where every field of a person is stated.
- systemd opens sockets of its own for SSH, a local one on every machine and one on vsock in a
  virtual one: `systemd-ssh-generator` is masked, so one door has one set of rules.
- The port opens in the firewall by the default of `services.openssh`, on every card.

## The key of the machine

- One, Ed25519, at `monad.ssh.hostKey`: the owner compares one fingerprint. It is under
  `/persist`, or every reboot would change it.
- NixOS never makes it (`generateHostKeys = false`): a new one in silence looks like an
  impostor to who enters. Without it sshd does not start (VM test).
- So `system.preSwitchChecks` refuses a switch when `ssh-keygen` cannot read an Ed25519 key
  there, with no passphrase, since sshd cannot type one. It says how to give the file to root,
  or to make another and keep every old file.
- It looks at the owner itself: OpenSSH refuses a file others can read only when the user who
  runs it owns it (`authfile.c`), so sshd too would take the key of a file of the person.
- The first installation runs the check too: the key must be there before `nixos-install`.

## Floods

- `PerSourceMaxStartups = 4`: a source holds four connections that have not logged in, under
  the ten where sshd starts to drop anyone's (`MaxStartups`, `10:30:100`). A machine with
  IPv4 and IPv6 is two sources, so eight.
- Wrong keys are slowed by `PerSourcePenalties`, on by default in OpenSSH: the VM test sees
  who insists refused, and the owner, from another address, in at each of eight tries.

## Rejected

| Option | Why not |
| --- | --- |
| Socket activation (`startWhenNeeded`) | one sshd per connection: no limit for each source |
| `ssh.authorizedKeysFiles`, or a key in the home | a second place to look for who enters |
| `systemd.ssh_auto=no` on the kernel line | a credential of the machine still opens a socket |
| A post-quantum key of the machine (`ssh-mldsa44-ed25519`) | clients before OpenSSH 10.6 refuse it |
| `PerSourceMaxStartups = 5` | IPv4 and IPv6 of one machine reach the ten |
| Fail2ban | OpenSSH does it, with no daemon that reads logs as root |

## When another setting is worth it

| Setting | When |
| --- | --- |
| `PerSourceNetBlockSize` with `/64` for IPv6 | a server on the internet, where one client holds a whole network |

## Open points

- The port answers whoever reaches it: no server host exists before that is narrowed to the
  wired network.
- A server host and the installer do not make the key of the machine yet, nor copy it off the
  machine.
- Three sources that hold their four connections reach the ten: not tried.
- `NIXOS_NO_CHECK=1` skips the check, as every one of `system.preSwitchChecks`.
- Not tested: real hardware, the mask on vsock, a client other than OpenSSH.
