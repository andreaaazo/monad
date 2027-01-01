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
| `last-login.nix` | `login/last.md` |
| `tests.nix` | unit tests, each privilege among them |

## How it works

- One person per machine, named by `user` of the host (`monad.users.name`), a folder of
  `people/` (`claude_docs/code/people.md`).
- The name matches `[a-z_][a-z0-9_-]{0,30}`: on a longer one NixOS aborts without naming
  our option.
- Accounts are immutable (`users.mutableUsers = false`); only `sudo` administers.
- `root` is locked with `hashedPassword = "!"`; recovery is through the ISO (the user
  decided). Explicit, it makes one set elsewhere fail at evaluation.
- The person is a normal user with `uid = 1000`, group `users`, `wheel`, home
  `0700`.
- userborn reads the hash of the password at every boot from `passwords/<name>` under
  `monad.persistence.root`, so the slice asserts the persistence slice. A switch reads it
  only when it changes the unit of userborn.
- "Somebody Saw My Password" of `installer/README.md` changes it, typed by the VM test of `ssh`, cut on both
  sides of the rename, on a console. `grep` compares: for `cmp` two empty texts are equal. The command line,
  which every account reads, holds only the salt. A restart of userborn takes along only the
  mounts of `/etc/subuid` and `/etc/subgid` (`userborn.nix`).
- A switch is refused while that file holds no hash, as after a change of name
  (`system.preSwitchChecks`), with the way back.
- `allowNullPassword = false`, with `mkForce` because nixpkgs sets `true` without
  `mkDefault` (`shadow.nix`): `login` then refuses the empty password an
  empty file gives (trial); `sudo` always does.
- `sudo` is sudo-rs, with the same command and rules (the user decided).
  `execWheelOnly`: the wrapper is `root:wheel`, so nobody outside `wheel` runs
  it; `wheel` needs its password.
- One layer lost shows nowhere: `tests.nix` holds each.
- `su`, `sg`, `newgrp`, `mount` and `umount` have no setuid wrapper: every account could start
  them as root, and nobody needs them. FUSE calls util-linux's own (`common.nix`).
- A reboot empties the home, but for what the user lists in `monad.persistence.users.<name>`
  (the user decided): `~/.ssh`, on a workstation alone (ADR 0185).

## Rejected

| Option | Why not |
| --- | --- |
| sudo | sudo-rs is memory-safe (the user decided) |
| run0 with its `sudo` shim | no setuid binary, but the password goes through polkit, with its JavaScript rules (the user decided) |
| doas | not `sudo` (the user decided) |
| A `timestamp_timeout` of `sudo` under 15 minutes | who controls the terminal takes the password at the next prompt |
| `sudo` without `SETENV` | no effect: the manual of sudo-rs says `ALL` implies it |
| `secure_path` for `sudo` | who controls the shell can replace `sudo` itself |
| Locking the account after failed logins | NixOS has no complete option for `pam_faillock`, and with `root` locked it can lock the owner out |
| `security.shadow.enable = false` | experimental in nixpkgs, and it needs greetd |
| No `newuidmap` and `newgidmap` on a workstation | rootless containers need them; on a server `headless` drops them |
| No `unix_chkpwd` | nobody would enter: `pam_unix` runs it at each login, as root too (trial) |
| `hashedPassword` in the repo | a hash in git can be cracked offline |
| A uid chosen by userborn | the owner on disk would depend on `/var/lib/nixos` |
| systemd-homed | user records outside Nix, changed at runtime |
| The whole home kept, or directories the user did not name | the home is lost at reboot (the user decided) |

## Open points

- A wrong hash passes the check: the steps find it while a terminal is `root`; later only the
  ISO opens the machine. So does a file copied by hand to a new name, until an older version
  starts.
- Not tried: a forgotten password written again from the stick.
- `NIXOS_NO_CHECK=1` skips the check. No test sees a real switch refuse.
- Missing at the first boot, the file leaves the account with no shadow line (trial); empty, `login` refuses
  it; missing later, userborn keeps the last hash.
- Some display managers accept an empty password (`cosmic-greeter.nix`,
  `plasma6.nix`): the slice that installs one must refuse it.
- With `root` locked the emergency shell does not open: seen in the initrd, in a VM;
  untested later.
- The media folders (`Pictures`, `Music`, `Videos`) wait for the decision on `@data`,
  emptied at every boot.
