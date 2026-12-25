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
| `tests.nix` | unit tests: the bounds of the name, what the slice needs and wires |

## How it works

- One person per machine, named by the workstation setting `user` (`monad.users.name`), the
  folder in `people/` (`claude_docs/code/people.md`).
- The name matches `[a-z_][a-z0-9_-]{0,30}`, stricter than NixOS, which aborts on a
  longer name without naming our option; the type names it.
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
- `sudo` is sudo-rs, memory-safe, with the same command and rules (the user decided).
  `execWheelOnly`: the wrapper is `root:wheel`, so an account outside `wheel` cannot run
  it; `wheel` needs its password.
- `su`, `sg` and `newgrp` have no setuid wrapper (`security.wrappers.<name>.enable =
  false`): every account could start them as root, and nobody needs them.
- No directory of the home is kept until the user lists it, the same on every machine,
  through `monad.persistence.users.<name>.directories` (the user decided).
- Until then a reboot empties it, but for the `~/.local/state` of the audio and home slices.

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

- A wrong hash passes the check, and only the ISO opens the machine; so does a file copied
  by hand to a new name, until an older version starts.
- `NIXOS_NO_CHECK=1` skips the check. No test sees a real switch refuse.
- Missing at the first boot, the file leaves the account with no line in the shadow file
  (trial); empty, `login` refuses it; missing later, userborn keeps the last hash.
- The display managers of nixpkgs have their own PAM service, and some accept an empty
  password (`cosmic-greeter.nix`, `plasma6.nix`): the slice that installs one must refuse
  it.
- With `root` locked the emergency shell does not open: seen in the initrd, in a VM; not
  tested later.
- The media folders (`Pictures`, `Music`, `Videos`) wait for the decision on `@data`:
  until then they are emptied at every boot.
