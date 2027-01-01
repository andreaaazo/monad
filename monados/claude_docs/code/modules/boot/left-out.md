<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the start of a server leaves out

What NixOS gives every machine and a server of monadOS has no use for, in `unused.nix`. To have one back, a slice needs
`mkForce`.

## The TPM

- No key is in it: ADR 0037 (the user decided) and ADR 0084 refuse it. A workstation keeps it: no ADR speaks of one there.
- Both switches go together, before the disks open and after. systemd's generator stays in its package, and asks for
  `tpm2.target` when the firmware names a TPM whose device is not there (`tpm2-generator.c`, 262.2): the system that kept
  that unit would wait for the device. Read: no machine with such a TPM was tried.
- Left: the drivers, built in the kernel, that generator, and `systemd-pcrlock.socket`, which systemd itself ships.

## D-Bus before the disks open

- Nobody asks it there: `systemctl`, as root, speaks to systemd itself (`bus-util.c`, 262.2), and so do the change of
  root and `monad-boot-stopped`.
- nixpkgs keeps it to hide "Failed to connect to system scope bus" (`dbus.nix`). In 262.2 that line comes from the
  commands that ask logind first, as `systemctl reboot`, and a server has no shell to type one there.
- nixpkgs asks for it again, by `mkDefault`, where the network starts before the disks open (`networkd.nix`): `unused.nix`
  wins over that without a word. No server has one there (ADR 0084).

## What they weigh

In MiB, both hosts built without and with the four cuts below, 2027-01-01 (`nix path-info --closure-size`, and the file
of the initrd, which the closure holds):

| | `lando` | `r2d2` |
| --- | --- | --- |
| The initrd | 28.2, then 24.6 | 39.8, then 36.2 |
| The closure | 677.5, then 671.1 | 852.3, then 845.9 |

Alone, off the initrd of `lando`: the TPM 2.9, D-Bus 0.4, bcache (`modules/disks/unused.nix`) 0.3. `/etc/fonts`
(`modules/headless/devices.nix`), off its closure alone: 2.7; fontconfig then finds its DejaVu Sans alone. Not measured:
the time of a start.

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
| `systemd-importd`, `portabled` and the factory reset, taken out by `systemd.suppressedSystemUnits` | with no polkit root alone may change anything (`bus-polkit.c`), and at rest they cost two sockets; the list of names is ours to follow |
| `kernel.kexec_load_disabled`, the lock of the kernel | it stops root alone, who holds the keys of the start anyway (`claude_docs/code/roles/server.md`) |

## To watch

- `systemd-mountfsd` and `systemd-nsresourced`: with no polkit they let any account mount an image, or take a range of
  accounts (`POLKIT_DEFAULT_ALLOW`, `mountwork.c`, `nsresourcework.c`). The systemd of nixpkgs is built without them. Their
  sockets name `sockets.target` in `[Install]` alone, which NixOS does not read: they start only when a module says
  `wantedBy`, and then the list of what starts on each role is red (`roles/tests.nix`). If one comes, it goes.
