<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Users

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `account.nix` | `root` and the person, and the assertion that the persistence slice is on |
| `privileges.nix` | `sudo`, the setuid wrappers, empty passwords refused |
| `tests.nix` | the unit tests: the bounds of the name, the persistence slice needed |

## How it works

- One person per machine, named by the workstation setting `user` (`monad.users.name`): a
  setting of the role, since the contract holds only what every host has.
- The name matches `[a-z_][a-z0-9_-]{0,30}`, stricter than NixOS, which aborts on a name
  longer than 31 characters without naming our option; the type names it.
- Accounts are immutable (`users.mutableUsers = false`), and administration is through
  `sudo` only.
- `root` is locked with `hashedPassword = "!"`, and recovery is through the ISO (the user
  decided). The value is explicit, so a root password set elsewhere fails at evaluation.
- The person is a normal user with a fixed `uid = 1000`, group `users`, `wheel`, home
  `0700`.
- userborn reads the hash of the password at every boot from `passwords/<name>` under
  `monad.persistence.root`, so the slice asserts the persistence slice; sops replaces the
  file later.
- The installer hashes the password with `mkpasswd --method=yescrypt` and writes that
  file, mode `0400` (`claude_docs/code/installer.md`).
- `allowNullPassword = false`, with `mkForce` because nixpkgs sets `true` without
  `mkDefault` (pinned source, `shadow.nix`): `login` then refuses the empty password an
  empty file gives (trial); `sudo` refuses it either way.
- `sudo` is sudo-rs, memory-safe, with the same command and rules (the user decided).
  `execWheelOnly`: the wrapper is `root:wheel`, so an account outside `wheel` cannot run
  it; `wheel` needs its password.
- `su`, `sg` and `newgrp` have no setuid wrapper (`security.wrappers.<name>.enable =
  false`): every account could start them as root, and nobody needs them. The programs
  stay, without privileges.
- No directory of the home is kept until the user lists it, the same on every machine,
  through `monad.persistence.users.<name>.directories` (the user decided).
- Until then the home is lost at every reboot, but for the state the audio and home
  slices keep in `~/.local/state`.
- The account, the locked `root`, the owners, `sudo` and its wrapper were seen in a VM
  (trial); the VM test of a host checks that `sudo` asks for the password
  (`claude_docs/code/tests.md`).

## Rejected

| Option | Why not |
| --- | --- |
| sudo | sudo-rs is memory-safe (the user decided) |
| run0 with its `sudo` shim | no setuid binary, but the password goes through polkit, a daemon with a JavaScript rules engine (the user decided) |
| doas | not `sudo` (the user decided) |
| A password for `root` | recovery is through the ISO (the user decided) |
| A shorter `timestamp_timeout` for `sudo` (15 minutes by default) | who controls the terminal takes the password at the next prompt anyway |
| `sudo` without `SETENV` | no effect: the manual of sudo-rs says `ALL` implies it |
| `secure_path` for `sudo` | it can hide the programs installed for the user only, and who controls the shell can replace `sudo` itself |
| Locking the account after failed logins | NixOS has no complete option for `pam_faillock`, and with `root` locked it can lock the owner out |
| `security.shadow.enable = false` | nixpkgs calls it experimental, and it needs greetd; to look at again with the desktop |
| No `newuidmap` and `newgidmap` wrappers | rootless containers need them, and they carry one capability each, not setuid |
| `hashedPassword` in the repo | a hash in git can be cracked offline |
| A uid chosen by userborn | the owner on the disk would depend on `/var/lib/nixos` |
| systemd-homed | user records outside Nix, changed at runtime |
| The whole home kept, or a starting list of its directories | the home is lost at reboot, and the list starts empty (the user decided) |

## Open points

- A bad password file locks the machine, since `root` is locked too: only the ISO gets
  back in.
- Missing at the first boot, the file leaves the account with no line in the shadow file
  (trial); empty, `login` refuses it; missing later, userborn keeps the last hash.
- The display managers of nixpkgs have their own PAM service, and some accept an empty
  password (`cosmic-greeter.nix`, `plasma6.nix`): the slice that installs one must refuse
  it too.
- The emergency shell does not open with `root` locked: seen in the initrd, in a VM. Not
  tested after it.
- The media folders (`Pictures`, `Music`, `Videos`) wait for the decision on `@data`:
  until then they are emptied at every boot.
