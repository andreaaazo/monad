<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Firmware

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the two switches |
| `unused.nix` | the firmware no PC uses, left out |
| `camera.nix` | what NixOS adds for a laptop's camera, off |
| `server.nix` | the firmware a server does not use, left out |
| `tests.nix` | the unit tests |
| `drivers-test.nix` | the check that no other driver asks for what goes: `claude_docs/code/modules/firmware/drivers.md` |

## How it works

- `monad.firmware.enable`, on for the workstation and the server at home, drops what no PC reads: the folders of ARM chips, of
  drivers that this kernel does not have (`morsemicro`, `vxge`), of Qualcomm with its AI and 5G cards, and of network
  switches (`mellanox`, `mrvl/prestera`), on every machine and in the ISO: 1761 MiB before compression, 950 after the cut (linux-firmware 20261224).
- It drops NVIDIA's GSP 535.113.01 too, 37.6 MiB: nouveau asks for 570.144 first, for each chip (`gsp/{tu102,tu116,ga100,ga102,ad102}.c`,
  Linux 6.18.71). Its `bootloader-535.113.01.bin` stays: that of 570.144 is a link to it on `tu102` and `ga100`.
- **A change of what it leaves out makes each machine that has it download the whole `linux-firmware` again, 609 MiB**, once the cleanup took it; one
  of the server's own list, each server at home. Wait for one worth it, for a new version or a new `stdenv`.
- It is an overlay: facter and NixOS name `pkgs.linux-firmware` in their lists, so
  without it both the whole package and ours would be on the machine. nixpkgs has no
  option to choose a part.
- `microcode-amd`, the one package of nixpkgs built from it, takes the untouched one, which the cache has built. Else each AMD machine builds
  it: 0.3 MiB, for a C compiler and the whole `linux-firmware`, 609 to download, at each update after a cleanup that brings no new firmware
  (810 before, 201 after, plan of `r2d2`). One that brings it, as each new `stdenv`, downloads it all the same, for our cut.
- The links that pointed into those folders go too, or the build of the system would
  find them broken.
- `camera.nix` turns off what NixOS adds for the one webcam on Intel's IPU6 that it knows, `8086:9A19:17AA:508B`: a driver outside Linux,
  Intel's image libraries, a relay and rules. `ipu6-camera-bins` and `ivsc-firmware` are unfree, and with them the system did not
  evaluate. Its firmware in `linux-firmware` stays. `headless` turns it off too: its test runs without this slice.
- Rejected: allowing it, as nixpkgs warns, perhaps stale, that with the driver outside Linux a kernel from 6.16 on may not suspend;
  keeping its two free rules, which hide its raw nodes: no real laptop showed a need; a warning, which each switch would repeat.

## On a server

- `monad.firmware.server.enable`, set by the role `server`, leaves out what Wi-Fi, Bluetooth, sound
  and TV ask for (ADR 0172): `linux-firmware` weighs 156 MiB, and the nine other packages of
  NixOS, 27 MiB, are for those cards alone. `r2d2`: 1207 MiB before, 981 after
  (`nix path-info`, 2026-12-31), and 48.6 less with the cut for every PC of 2027-01-01. The ISO holds both packages, whose equal files count once: 2564 MB,
  not 2574 (built, one nixpkgs before).
- It turns off NixOS's switch, `enableRedistributableFirmware`, and lists our package: the firmware
  that a service adds, as NVIDIA's, stays. That switch gives the microcode too, so `server.nix` asks
  for it, by the function with which NixOS reads the processor (`facter/lib.nix`).
- A unit test holds NixOS's list as it is today: when nixpkgs changes it, someone decides for the
  servers.
- On a virtual machine NixOS brings no firmware, and this adds none.
- The way out of a server with no card for a cable is a USB adapter: those of Realtek (`rtl8153`,
  `rtl8156`) and `kaweth` keep their firmware; ASIX, SMSC and CDC need none.

## When another setting is worth it

| Setting | When |
| --- | --- |
| keeping `qcom` | a PC with a chip of Qualcomm, such as a Snapdragon laptop: monados is for `x86_64` only |

## Rejected

| Option | Why not |
| --- | --- |
| Both cuts from the package that the cache has compressed (`compressFirmwareZstd`) | the same files, 100 to 150 s of a core less for each; but 127 MiB more to download, up to thirty times a year, for 0.4 to 0.6 GiB less written: on btrfs the cuts share the blocks of what they copy (trial) |

## Open points

- That webcam may work through PipeWire without it (pinned outputs): no real one was tried.
- No server with a real card of each kind was tried.
