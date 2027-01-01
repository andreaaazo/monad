<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Users

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | schema |
| `account.nix` | `root` and the person, and the assertion that the persistence slice is on |
| `privileges.nix` | `sudo`, the setuid wrappers, empty passwords refused |
| `password.nix`, `password-test.nix` | the check of the password before a switch; its test |
| `tests.nix` | unit tests: the name, the account, what the slice needs and wires, each privilege |

## How it works

- One person per machine, named by `user` of the host (`monad.users.name`), a folder of
  `people/` (`claude_docs/code/people.md`).
- The name matches `[a-z_][a-z0-9_-]{0,30}`, stricter than NixOS, which aborts on a
  longer name without naming our option.
- Accounts are immutable (`users.mutableUsers = false`); administration is through
  `sudo` only.
- `root` is locked with `hashedPassword = "!"`; recovery is through the ISO (the user
  decided). Explicit, it makes a root password set elsewhere fail at evaluation.
- The person is a normal user with a fixed `uid = 1000`, group `users`, `wheel`, home
  `0700`.
- userborn reads the hash of the password at every boot from `passwords/<name>` under
  `monad.persistence.root`, so the slice asserts the persistence slice; sops replaces the
  file later.
- A switch is refused while that file holds no hash, as after a change of name
  (`system.preSwitchChecks`); the message says how to go back.
- The installer writes the file before `nixos-install`, which runs that check (a test).
- `allowNullPassword = false`, with `mkForce` because nixpkgs sets `true` without
  `mkDefault` (pinned source, `shadow.nix`): `login` then refuses the empty password an
  empty file gives (trial); `sudo` refuses it either way.
- `sudo` is sudo-rs, with the same command and rules (the user decided).
  `execWheelOnly`: the wrapper is `root:wheel`, so an account outside `wheel` cannot run
  it; `wheel` needs its password.
- One layer lost shows nowhere: `tests.nix` holds each, whole, on every role.
- `su`, `sg`, `newgrp`, `mount` and `umount` have no setuid wrapper: every account could start
  them as root, and nobody needs them. FUSE calls util-linux's own (pinned source, `common.nix`).
- A reboot empties the home, but for what the user lists in `monad.persistence.users.<name>`
  (the user decided): `~/.ssh`, on a workstation alone (ADR 0185). The audio and home slices
  add their `~/.local/state`.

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
| `security.shadow.enable = false` | nixpkgs calls it experimental, and it needs greetd |
| No `newuidmap` and `newgidmap` on a workstation | rootless containers need them, one capability each, not setuid; no server runs one, so `headless` drops them |
| No `unix_chkpwd` | nobody would enter: `pam_unix` runs it at each login and password, as root too (linux-pam's `meson_options.txt`, `pam_unix-try-getspnam`; trial) |
| `hashedPassword` in the repo | a hash in git can be cracked offline |
| A uid chosen by userborn | the owner on the disk would depend on `/var/lib/nixos` |
| systemd-homed | user records outside Nix, changed at runtime |
| The whole home kept, or directories the user did not name | the home is lost at reboot (the user decided) |

## Open points

- A wrong hash passes the check, and only the ISO opens the machine; so does a file copied
  by hand to a new name, until an older version starts.
- `NIXOS_NO_CHECK=1` skips the check. No test sees a real switch refuse.
- Missing at the first boot, the file leaves the account with no shadow line (trial); missing later, userborn keeps
  the last hash.
- Some display managers accept an empty password (`cosmic-greeter.nix`,
  `plasma6.nix`): the slice that installs one must refuse it.
- With `root` locked the emergency shell does not open (trial, in the initrd).
- The media folders (`Pictures`, `Music`, `Videos`) wait for the decision on `@data`,
  emptied at every boot.
