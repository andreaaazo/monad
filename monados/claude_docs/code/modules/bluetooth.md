<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Bluetooth

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `adapter.nix` | BlueZ, its pairings, and how often the adapter listens |
| `fixes.nix` | the security fixes that the pinned BlueZ lacks |
| `tests.nix` | the unit tests of both modes, the pairings and the fixes |

## How it works

- `modules/bluetooth/`: turned on by the workstation, which passes its setting `bluetooth` as
  `mode`.
- It is needed even for the defaults: facter turns BlueZ on for an adapter
  (`hardware/facter/bluetooth.nix` of nixpkgs), and without the slice the pairings in
  `/var/lib/bluetooth` are lost at every boot: `monad.persistence.directories` keeps them. A
  role with neither this slice nor `headless` would lose them: none today.
- `mode` sets `FastConnectable` alone; the rest keeps the defaults of BlueZ, already strict.
  With `fast` the adapter listens for a paired device every 0.16 seconds, with `saving` every
  1.28, the default of the kernel (`hci_write_fast_connectable_sync`). Bluetooth Classic only:
  for Low Energy the kernel already listens half of the time. The price of `fast` is power and
  radio time.
- A change of `mode`, or of BlueZ, is applied at the next boot: the NixOS module sets
  `restartIfChanged = false` (`bluetooth.nix`), so a rebuild never cuts off the keyboard.
- With no adapter the service neither starts nor fails: no option for it.
- Its defaults (`main.conf` and `input.conf` of 5.87): not discoverable, pairable only while a
  program such as `bluetoothctl` handles the request, `JustWorksRepairing = never`,
  `ClassicBondedOnly = true`, `DebugKeys = false`.
- `fixes.nix` is a workaround (principle 8), noted in the root `README.md`, while nixpkgs has
  5.87. Its eleven commits of 5.88 close CVE-2026-75032, CVE-2026-80185, CVE-2026-80186,
  CVE-2026-85218, CVE-2026-105460, GHSA-4p57-mrcv-r2jc and GHSA-75v6-6q44-57hc: the commit of
  each, and those that mend it or let it apply. Left out: fixes with no advisory, and those of
  LE Audio and the advertisement monitor, experimental and so off.
- No cache has it: the PC compiles it when its inputs change, a minute on 32 threads, with 346
  MiB of tools until the cleanup, 81 to download. PipeWire keeps the BlueZ of nixpkgs, 10 MiB
  more: an overlay would build it again.
- From 5.88 the package is that of nixpkgs, and a unit test is red until the file goes. A patch
  that no longer applies stops `vader` in VM (hosts) of CI, before the merge.
- No test in a VM: a unit test covers the mode and the directory of the pairings, and the
  persistence slice has its own.
- Tried once with the `btvirt` of BlueZ, before the fixes: a pairing survives a reboot.

## When another setting is worth it

| Setting | When |
| --- | --- |
| `SecureConnections = "only"` | every device supports Secure Connections; the others no longer connect |
| `Privacy = "device"` | a laptop in public places, after trying every device: BlueZ warns about old ones. The address of Bluetooth Classic stays visible, and the kernel already searches with a private address |
| `btusb.enable_autosuspend=0` (kernel) | the adapter misbehaves because of the power saving of USB, on by default in the NixOS kernel (ArchWiki, Red Hat bug 1573562) |
| `bluetooth.disable_ertm=1` (kernel) | a game controller that does not connect or drops at once (`TROUBLESHOOTING.md` of xpadneo) |
| `Experimental`, `KernelExperimental` (ISO socket) | LE Audio, not stable yet (`claude_docs/code/modules/audio.md`) |
| `powerOnBoot = false` | no Bluetooth keyboard or mouse: today they must work at the login |

## Rejected

| Option | Why not |
| --- | --- |
| `PairableTimeout` | once it expires the adapter is not bondable, and the kernel then pairs a Low Energy device without saving its keys (`smp.c`): the device is lost when it disconnects |
| `General.Name`, to hide the host name | the `hostname` plugin overwrites it, and the adapter is not discoverable |
| `UserspaceHID = "persist"` | its own commit (`1782bfd791`) says it "appears to create more problems than it solves" |
| `disabledPlugins` | the plugins not used stay idle; each one named is a name to keep in line with BlueZ. `avrcp` takes the buttons and volume of headphones, and closes two of the flaws |
| BlueZ 5.88 in place of its commits | it builds, but some keyboards give no key until `66df3faaa`, merged after it, and one loses the first (bluez#2974) |

## Open points

- Not tested: a real adapter, and how much `fast` gains.
- Still open: CVE-2026-156494, CVE-2026-159594 and CVE-2026-159595, with no fix in BlueZ (its
  `master`, 2027-01-01).
- Any local account can call BlueZ over D-Bus (its `bluetooth.conf`), while iwd wants `wheel`:
  that would not stop a program of the person.
