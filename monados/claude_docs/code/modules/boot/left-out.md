<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the start of a server leaves out

What NixOS gives every machine and a server of monadOS has no use for, in `unused.nix`.

## kexec

- It starts a kernel past the menu, its signatures and the guard (`guard.md`). `boot.kexec.enable = false` takes out
  the command, and `prepare-kexec`, which loads the newest version on the disks when `kexec.target` starts (`kexec.nix`).
- Nothing of ours calls it on an installed server: the installer of the cloud brings its own, static, to the Linux of
  the provider (`claude_docs/code/installer/memory.md`).
- `systemctl kexec` then finds no kernel loaded, looks for one among entries that GRUB does not write, and refuses
  (`systemctl-start-special.c`, 262.2). `kexec.target`, started by hand, ends in a plain restart (`shutdown.c`), so
  through the menu. Read, not tried.
- It is no lock: systemd names the same program, which stays in the store, and root can load a kernel with it by its path.
- A workstation keeps it: it has no guard to go around.
