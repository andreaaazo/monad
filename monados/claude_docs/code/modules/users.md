<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Users

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the options |
| `account.nix` | `root` and the person, and the assertion that the persistence slice is on |
| `privileges.nix` | `sudo`, the setuid wrappers, empty passwords refused |

## How it works

- `modules/users/`: one person per machine, named by the workstation
  setting `user` (`monad.users.name`). The name matches
  `[a-z_][a-z0-9_-]{0,30}`, stricter than the check of NixOS
  (`[a-zA-Z0-9_.][a-zA-Z0-9_.-]*`, in `users-groups.nix`). NixOS aborts on
  a name longer than 31 characters without naming our option; the type
  does. It is a setting of the role, not a field of the contract: the
  contract holds only what every host has.
- Accounts are immutable (`users.mutableUsers = false`). `root` is locked
  with `hashedPassword = "!"`: no password at all would also lock it, but
  an explicit value conflicts with any other definition, so a root
  password set elsewhere fails at evaluation. Administration is through
  `sudo` only.
- The person is a normal user with `uid = 1000`, fixed so that the owner
  of the files on the disk does not depend on `/var/lib/nixos`; group
  `users`, `wheel`, home `0700` (the default of NixOS for normal users).
- The hash of the password is read by userborn at every boot from
  `passwords/<name>` under `monad.persistence.root`, a file kept on the
  machine and never in the repo. For now it is written by hand before the
  first boot, from the ISO:
  `hash=$(mkpasswd --method=yescrypt) && install -D -m 0400 /dev/stdin /mnt/persist/passwords/<name> <<<"${hash}"`,
  with the pinned `mkpasswd` (`nixpkgs#mkpasswd^out` through
  `--inputs-from`); sops replaces it later. Never pipe `mkpasswd` into
  `install`: when `mkpasswd` is interrupted, `install` writes an empty
  file and exits 0. The slice asserts that the persistence slice is on,
  because the file lives under its root.
- An empty password file gives an account without a password (`vader::` in
  the shadow file), and nixpkgs lets `login` accept it
  (`allowNullPassword = true` in `shadow.nix`). The slice sets it to
  `false`, with `mkForce` because nixpkgs sets `true` without `mkDefault`.
  Verified in a VM with an empty file: `login` accepts the empty password
  without this line and refuses it with it; `sudo` refuses it either way.
- `sudo` is sudo-rs (0.2.16 in the pinned nixpkgs), memory-safe, with the
  same command and rules. Its NixOS module sets `security.sudo.enable =
  lib.mkDefault false`.
  `execWheelOnly`: the wrapper is `root:wheel` `-r-s--x---`, so an account
  outside `wheel` cannot even run it. `wheel` needs its password (the
  default).
- `su`, `sg` and `newgrp` have no setuid wrapper
  (`security.wrappers.<name>.enable = false`): every account could start
  them as root, and nobody needs them, with `root` locked and one person
  per machine. The programs stay, without privileges.
- No directory of the home is persisted yet: the user lists them, the
  same on every machine, through
  `monad.persistence.users.<name>.directories`, as the need comes (the
  user decided). Until then the whole home is lost at every reboot.
- Verified by booting the VM, with `.ssh`, `Dev`, `Documents` and
  `Downloads` listed for the test: the account and `root:!` in the shadow
  file, the home `vader:users 0700`, the bound directories owned by
  `vader`, `sudo` with the right password and refused with a wrong one,
  and the wrapper refused to `nobody`.

## Open points

- A bad password file locks the machine, because `root` is locked too, and
  only the ISO gets back in. A file missing on the first boot: userborn
  logs "Failed to read hashedPasswordFile" and the account has no line in
  the shadow file (seen in the VM). An empty file, at any boot: no
  password, which `login` refuses. A file that goes missing later does no
  harm: userborn keeps the last hash. The installer writes the file and
  checks it.
- The display managers of nixpkgs have their own PAM service, and some
  accept an empty password (`cosmic-greeter.nix`, `plasma6.nix`): the
  slice that installs one must refuse it too.
- The emergency shell does not open with `root` locked: seen in the initrd, in a
  VM. Not tested after it.
- The media folders (`Pictures`, `Music`, `Videos`) wait for the decision on
  `@data`: until then they are emptied at every boot, as the rest of the home.
