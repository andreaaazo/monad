<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the start of a server leaves out

What NixOS gives every machine and a server of monadOS has no use for, in `unused.nix`.

## kexec

- It starts a kernel past the menu, its signatures and the guard (`guard.md`). `boot.kexec.enable = false` takes out the
  command, and `prepare-kexec`, which `systemctl start kexec.target` ran: it loaded the system profile (`kexec.nix`),
  maybe a version that no disk took, or one on trial.
- Nothing of ours calls it on an installed server: the installer of the cloud brings its own, static, to the Linux of
  the provider (`claude_docs/code/installer/memory.md`).
- `kexec.target`, started by hand, now ends in a plain restart, through the menu (`shutdown.c`, 262.2; read, not tried).
- `systemctl kexec` refused before too: it looks for a kernel before it starts that target. At home it finds no start
  partition, or asks for EFI; in the cloud, no entry that it reads (`systemctl-start-special.c`, `find-esp.c`).
- It is no lock: systemd names the same program, which stays in the store, and root can load a kernel with it by its path.
- A workstation keeps it: it has no guard to go around.

## Rejected

| Option | Why not |
| --- | --- |
| `kernel.kexec_load_disabled`, the lock of the kernel | it stops root alone, who holds the keys of the start anyway (`claude_docs/code/roles/server.md`) |
