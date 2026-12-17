<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Bluetooth

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the options |
| `adapter.nix` | BlueZ, its pairings, and how often the adapter listens |

## How it works

- `modules/bluetooth/`: a slice of its own and not part of `network/`: it
  serves keyboards, mice and headphones, and a server does not want it.
- It is needed even to leave the defaults alone: facter turns BlueZ on when the
  report lists an adapter, and without the slice the pairings in
  `/var/lib/bluetooth` are lost at every boot.
- `mode`, from the workstation setting `bluetooth`, sets `FastConnectable`:
  with `fast` the adapter listens every 0.16 seconds for a paired device that
  comes back, with `saving` every 1.28, the default of the kernel
  (`hci_write_fast_connectable_sync`). It acts on Bluetooth Classic only: for
  Low Energy the kernel already listens half of the time. The price of `fast`
  is power and radio time.
- A change of `mode` is applied at the next boot: the NixOS module has
  `restartIfChanged = false`, so a rebuild never cuts off the keyboard.
- Without an adapter the service does not start and does not fail, so there is
  no option for it.
- Every other setting keeps its default, read in `main.conf` and `input.conf`
  of BlueZ 5.87. They are already the strict ones: not discoverable, pairable
  only while a program such as `bluetoothctl` handles the request,
  `JustWorksRepairing=never`, `ClassicBondedOnly=true`, `DebugKeys=false`.
- Verified by booting the VM with an emulated adapter (`btvirt` of BlueZ): a
  pairing as `vader` without `sudo` that survives a reboot, both modes read
  back from the adapter, no failed unit.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `SecureConnections = "only"` | every device supports Secure Connections; the others no longer connect |
| `Privacy = "device"` | a laptop in public places, after trying every device: BlueZ warns about old ones. The address of Bluetooth Classic stays visible, and the kernel already searches with a private address |
| `btusb.enable_autosuspend=0` (kernel) | the adapter misbehaves because of the power saving of USB, on by default in the NixOS kernel (ArchWiki, Red Hat bug 1573562) |
| `bluetooth.disable_ertm=1` (kernel) | a game controller that does not connect or drops at once (`TROUBLESHOOTING.md` of xpadneo) |
| `Experimental`, `KernelExperimental` (ISO socket) | LE Audio, not stable yet (see `claude_docs/code/modules/audio.md`) |
| `powerOnBoot = false` | no Bluetooth keyboard or mouse: today they must work at the login |

## Open points

- A real adapter, and how much `fast` gains, are not tested.
- Any local account can control BlueZ over D-Bus, while iwd wants `wheel`. One
  person uses the machine, so its policy is not rewritten.
- A role without this slice, such as a server, still gets BlueZ from facter
  when the report lists an adapter: `core/` must then set
  `hardware.facter.detected.bluetooth.enable = false`.
- BlueZ 5.88 is out and not in nixos-unstable yet (December 2026).
