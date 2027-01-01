<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# SSH

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | schema: the switch, the keys of the person, where the key of the machine is |
| `login.nix` | who enters: the person, by key alone |
| `identity.nix` | the key of the machine, and its check before a switch |
| `screen.nix` | what its own screen shows: `claude_docs/code/modules/login.md` |
| `last-login.nix` | `Last login`: `claude_docs/code/modules/login.md` |
| `limits.nix` | how many connections still logging in one source may hold, and what a source is |
| `key.nix`, `key-test.nix` | the check; its test |
| `tests.nix` | unit tests: what the types and the assertions refuse, and every value |
| `vm-test/` | a server and a machine that plays every client, in CI; also what only a whole server shows of `network`, `awake`, `journal` |

## How it works

- `modules/ssh/`: the one way into a machine from another, turned on by the server roles. A
  slice, not `core/`: nobody enters a workstation.
- It asserts `monad.users`, whose person is alone in `AllowUsers` with the account of `claude_docs/code/modules/folder/carry.md`, and
  `monad.persistence`, where the key of the machine is. With no key of the person the
  evaluation stops: nobody could enter.
- No password, no keyboard-interactive, no key from the home: a program of the person could
  add one there, and it would outlive the program.
- `sudo` still asks the password: a stolen key opens the account alone.
- The keys come from `sshKeys` of the person (`claude_docs/code/people.md`): the name of a
  device, then an Ed25519 key with no option and no comment (ADR 0099). Its type refuses a
  private key, which never leaves its device.
- That type has no empty value (`emptyValue = { }`), or a person who leaves `sshKeys` out
  would have none, unsaid.
- systemd opens sockets of its own for SSH, one on vsock in a virtual machine:
  `systemd-ssh-generator` is masked, so one door has one set of rules.
- The port opens in the firewall by the default of `services.openssh`. Who gets an answer there is
  of `monad.network.clients` (`claude_docs/code/modules/network/clients.md`), so it asserts
  `monad.network`.

## The key of the machine

- One, Ed25519, at `monad.ssh.hostKey`, under `/persist`: the owner compares one fingerprint.
- NixOS never makes it (`generateHostKeys = false`): a new one in silence looks like an
  impostor to who enters. Without it sshd does not start (VM test).
- So `system.preSwitchChecks` refuses a switch when `ssh-keygen` cannot read an Ed25519 key
  there, with no passphrase, since sshd cannot type one. It says how to give the file to root, or
  make another and keep the old.
- It looks at the owner itself: OpenSSH refuses a file others can read only when the user who
  runs it owns it (`authfile.c`), so sshd too would take the key of a file of the person.
- Workaround (principle 8): at the first installation, with no user yet, `ssh-keygen` stops
  before any option (`ssh-keygen.c`), so `LD_PRELOAD` of nss_wrapper gives it root's name (a
  test). `sshd -t` wants its own user (trial).

## Floods

- `PerSourceMaxStartups = 4`: a source holds four connections that have not logged in, under
  the ten where sshd starts to drop anyone's (`MaxStartups`, `10:30:100`). IPv4 and IPv6 are
  two sources, so eight.
- With `clients = "anywhere"` a source is a whole `/48` of IPv6, the largest RIPE-690 advises for one
  client. Its cost: who shares the `/48` of the owner shares their four logins and their penalties
  (`srclimit.c`). On a wire it stays one address: a house shares one `/64`.
- Wrong keys are slowed by `PerSourcePenalties`, on by default: who insists is refused, and the
  owner enters from another address (VM test).

## Rejected

| Option | Why not |
| --- | --- |
| Socket activation (`startWhenNeeded`) | one sshd per connection: no limit for each source |
| `ssh.authorizedKeysFiles`, or a key in the home | a second place to look for who enters |
| `systemd.ssh_auto=no` on the kernel line | a credential of the machine still opens a socket |
| A post-quantum key of the machine (`ssh-mldsa44-ed25519`) | clients before OpenSSH 10.6 refuse it |
| `PerSourceMaxStartups = 5` | IPv4 and IPv6 of one machine reach the ten |
| Fail2ban | OpenSSH does it, with no daemon that reads logs as root |

## Open points

- Nothing copies the key of the machine off it.
- Many sources hold every login that waits: a limit at home (`claude_docs/code/roles/server.md`) and
  in the cloud: the console stays.
- `NIXOS_NO_CHECK=1` skips the check, as every one of `system.preSwitchChecks`.
- Not tested: real hardware, the mask on vsock, a client other than OpenSSH.
