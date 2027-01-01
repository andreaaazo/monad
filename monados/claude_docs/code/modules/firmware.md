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
| `drivers-test.nix` | the check that no other driver asks for what a server leaves out |

## How it works

- `monad.firmware.enable`, on for the workstation and the server at home, drops three folders of
  `linux-firmware` that no PC uses: `qcom` (ARM chips and AI cards of Qualcomm), `mellanox` and
  `mrvl/prestera` (network switches); 380 MiB of 850, compressed as NixOS
  installs them (`du`), everywhere and in the ISO.
- It is an overlay: facter and NixOS name `pkgs.linux-firmware` in their lists, so
  without it the machine would hold both packages. nixpkgs has no option to choose a part.
- `microcode-amd`, the one package of nixpkgs built from it, takes the untouched one, which the cache has built. Else each AMD machine builds
  it: 0.3 MiB, for a C compiler and the whole `linux-firmware`, 609 to download, at each update after a cleanup that brings no new firmware
  (810 before, 201 after, plan of `r2d2`). One that brings it, as each new `stdenv`, downloads it all the same, for our cut.
- The links that pointed into those folders go too, or the build finds them broken.
- `camera.nix` turns off the webcam of `headless.md`; its firmware in `linux-firmware` stays. Rejected:
  allowing it, as nixpkgs warns, perhaps stale, that with the driver outside Linux a kernel from 6.16
  on may not suspend; keeping its two free rules, which hide its raw nodes: no real laptop showed a
  need. No warning: each switch would repeat it.

## On a server

- `monad.firmware.server.enable`, set by the role `server`, leaves out what Wi-Fi, Bluetooth, sound
  and TV ask for (ADR 0172): `linux-firmware` goes from 403 to 204 MiB, and the nine other packages of
  NixOS, 27 MiB, are for those cards alone. `r2d2`: 1207 MiB before, 981 after
  (`nix path-info`, 2026-12-31). The ISO holds both packages, whose equal files count once: 2564 MB,
  not 2574 (built, one nixpkgs before).
- It turns off NixOS's switch, `enableRedistributableFirmware`, and lists our package: the firmware
  that a service adds, as NVIDIA's, stays. That switch gives the microcode too, so `server.nix` asks
  for it, by the function with which NixOS reads the processor (`facter/lib.nix`).
- A unit test holds NixOS's list as it is today: when nixpkgs changes it, someone decides for the
  servers.
- On a virtual machine NixOS brings no firmware, and this adds none.
- `test-firmware-drivers`, in `test:unit`, reads every driver of the server's kernel, for each folder,
  file or link that goes: the names a driver declares and those in its code, each a string up to its
  NUL, whose start may be stuck to bytes of the section before (`forcedeth`, `mana`). Red
  when one outside its list of folders of radios, TV and sound has it, and when a folder of the list
  has none. Five fake drivers in it, one for each way to ask, must be found, or the search is broken.
  A name changes with the kernel or with `linux-firmware`: each update runs it.
- In CI it downloads `linux-firmware`, 640 MB, time not measured; on a PC that has it, 11 s.
- On Linux 6.18.71, of the drivers that declare a firmware: Wi-Fi and Bluetooth, 61 of 93 lose all of it
  and 7 a part; TV, 19 and 7 of 38; sound, 24 and 2 of 31; the 93 others, nothing (trial).
- The way out of a server with no card for a cable is a USB adapter: those of Realtek (`rtl8153`,
  `rtl8156`) and `kaweth` keep their firmware; ASIX, SMSC and CDC need none.

## When another setting is worth it

| Setting | When |
| --- | --- |
| keeping `qcom` | a laptop with a chip of Qualcomm: monados is for `x86_64` only |

## Open points

- That webcam may work through PipeWire without it (pinned outputs): no real one was tried.
- The check does not see a name that a driver completes at run time in a folder that stays, or with
  none. Today two could fit a file that goes, and neither asks for one: `intel/%s`, the sensors of a
  laptop, and `%s.bin`, a small screen (trial). Nor does it see what a driver built into the kernel
  asks for and does not declare; none declares a firmware today.
- No server with a real card of each kind was tried.
