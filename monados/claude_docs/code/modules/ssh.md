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
| `limits.nix` | how many connections still logging in one source may hold, and what a source is |
| `reserve.nix` | the memory nothing takes from who enters |
| `key.nix`, `key-test.nix` | the check and what it says; its test |
| `tests.nix` | unit tests: each refusal, and every value |
| `vm-test/` | a server, and a machine as every client; also what only a whole server shows of `network`, `awake`, `journal`, `users`; `test_steps.py`: each `installer/README.md` command on a seen secret |

## How it works

- `modules/ssh/`: the one way into a machine from another, turned on by the server roles. A
  slice, not `core/`: nobody enters a workstation.
- It asserts `monad.users`, whose person is alone in `AllowUsers` with the account of `claude_docs/code/modules/folder/carry.md`, and
  `monad.persistence`, where the key of the machine is. With no key of the person the evaluation stops.
- No password, no keyboard-interactive, no key from the home: a program of the person could add one that outlives it.
- `sudo` still asks the password: a stolen key opens the account alone.
- The keys come from `sshKeys` of the person (`claude_docs/code/people.md`): the name of a
  device, then an Ed25519 key with no option and no comment (ADR 0099). Its type refuses a
  private key, and has no empty value (`emptyValue = { }`), or who leaves `sshKeys` out would have none, unsaid.
- `systemd-ssh-generator`, which opens sockets of its own, one on vsock, is masked: one door, one set of rules.
- `services.openssh` opens the port; who gets an answer is of `monad.network.clients`
  (`claude_docs/code/modules/network/clients.md`), so it asserts `monad.network`.

## The key of the machine

- One, Ed25519, at `monad.ssh.hostKey`, under `/persist`: the owner compares one fingerprint.
- NixOS never makes it (`generateHostKeys = false`): a new one in silence looks like an
  impostor to who enters. Without it sshd does not start (VM test).
- So `system.preSwitchChecks` refuses a switch when `ssh-keygen` cannot read an Ed25519 key there with no passphrase, and says how to
  give the file to root, or make another and keep the old.
- It looks at the owner itself: OpenSSH refuses a file others can read only to the user who owns it (`authfile.c`), so sshd would
  take one of the person.
- Workaround (principle 8): at the first installation, with no user yet, `ssh-keygen` stops
  before any option (`ssh-keygen.c`), so `LD_PRELOAD` of nss_wrapper gives it root's name (a
  test). `sshd -t` wants its own user (trial).

## Floods

- `PerSourceMaxStartups = 4`: a source holds four connections that have not logged in, under
  the ten where sshd starts to drop anyone's (`MaxStartups`, `10:30:100`). IPv4 and IPv6 are
  two sources, so eight: with five, ten.
- With `clients = "anywhere"` a source is a whole `/48` of IPv6, the largest RIPE-690 advises for one
  client: who shares the `/48` of the owner shares their four logins and penalties (`srclimit.c`). On a wire it stays one address: a
  house shares one `/64`.
- `PerSourcePenalties`, on by default, refuses who insists with wrong keys; the owner enters from another source (VM test).

## Memory

- `memory.min` (ADR 0286): 96 MiB for sshd, logind, D-Bus and the journal in `entry.slice`, 32 for systemd, 96 for the sessions, the
  visits of `monad-folder` among them. Others have what they do not use.
- Ending every session leaves sshd (VM test). A switch moves logind and D-Bus only at the next start.

## Rejected

| Option | Why not |
| --- | --- |
| Socket activation (`startWhenNeeded`) | one sshd per connection: no limit for each source |
| `ssh.authorizedKeysFiles`, or a key in the home | a second place to look for who enters |
| `systemd.ssh_auto=no` on the kernel line | a credential of the machine still opens a socket |
| A post-quantum key of the machine (`ssh-mldsa44-ed25519`) | clients before OpenSSH 10.6 refuse it |
| Fail2ban | OpenSSH does it, with no daemon that reads logs as root |

## Open points

- Nothing copies the key of the machine off it.
- Many sources hold every login that waits: a limit at home (`claude_docs/code/roles/server.md`) and
  in the cloud: the console stays.
- `NIXOS_NO_CHECK=1` skips the check, as every one of `system.preSwitchChecks`.
- Not tested: real hardware, the mask on vsock, another client than OpenSSH.
