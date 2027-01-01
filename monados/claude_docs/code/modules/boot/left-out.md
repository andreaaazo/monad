<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the start of a server leaves out

What NixOS puts in every start, and no server of monadOS uses. A workstation keeps both: no ADR speaks of a TPM there.

## Files

| File | What it turns off |
| --- | --- |
| `tpm.nix` | the TPM, before the disks open and after |
| `bus.nix` | D-Bus before the disks open |

## The TPM

- No key is in it: ADR 0037 (the user decided) and ADR 0084 refuse it.
- Both switches go together. systemd's generator stays in its package, and asks for `tpm2.target` when the
  firmware names a TPM whose device is not there (`tpm2-generator.c`, 262.2): with that unit left in one of the
  two systems, `sysinit.target` would wait there for the device. Inferred: no machine with such a TPM was tried.
- The kernel keeps its drivers, built in (`CONFIG_TCG_TIS=y`, `CONFIG_TCG_CRB=y`).

## D-Bus

- Nobody asks it before the disks open: `systemctl`, as root, speaks to systemd itself (`bus-util.c`,
  `bus_connect_transport_systemd`), as do `initrd-cleanup.service`, the change of root and `monad-boot-stopped`.
- nixpkgs keeps it to hide "Failed to connect to system scope bus" (`dbus.nix`). In systemd 262.2 that line comes
  from the commands that ask logind first, as `systemctl reboot`, and a server has no shell to type one there.
- A server whose start needs `networkctl` turns it on again: nixpkgs asks for it there by `mkDefault`, which
  `bus.nix` wins over.
