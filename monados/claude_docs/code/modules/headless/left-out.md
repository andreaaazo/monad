<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What a server leaves out

By `modules/headless/`, on both servers. What each weighs is measured on the built systems, `nix path-info`, 2027-01-01.

## The names of makers

- udev's database goes from 13.2 MiB to 0.4: each file that holds only names of makers and models goes, as `20-pci-vendor-model` and
  `20-OUI`. `names.nix` finds them by what they hold, in the packages and the order of `hwdbBin` (`udev.nix` of NixOS).
- Lost: the maker and the model of a card in `networkctl status` and `udevadm info`, so two cards are told apart by their name and
  address. The other readers, `hostnamed`, `systemd-cryptsetup`, `90-iocost.rules` and the icon of a speaker, change nothing on a server
  (search of `r2d2`, and the source). What puts a part to sleep, the keys of a keyboard and the names `enp1s0` of cards stay.
- `test-headless-names` asks the whole and the cut database the first question of each file of systemd. It caught a first cut, which
  lost each large file: `grep --quiet` ended a pipe under `pipefail`.

## Four commands

- `host` with the library of bind, LibreSSL's `nc`, `cpio` and `patch`, 10.5 MiB (computed): no step, unit or program of ours calls them (search).
  The start of each server is still packed with `cpio`, which the ISO carries with all that packs it (`installer/iso/closure.nix`).
  A name is asked with `resolvectl query` or `getent`; a port with `curl telnet://<address>:<port>`.
- `commands.nix` declares `environment.corePackages` again, with an `apply` alone that filters by name, as `core/true-keys.nix` does for
  disko. Rejected: `mkForce` with a list, which drops in silence what three modules of NixOS put there, OpenSSH among them.
- `coreutils-full` gives its place to the `coreutils` that every program there has, with the same commands: 12.6 MiB, 10.7 of them
  translations. Lost: a `sha256sum` typed by hand reads 0.3 GB a second, not 2.2 (measured); the one step that types it wants
  the load alone. A workstation keeps it: who checks a download waits 0.5 seconds a GiB, not 2.8 (measured); without
  translations it saves 4 MiB of disk.

## X11 in `su`

- NixOS lets `su` hand the cookie of a screen to the next user, by `xauth` and five libraries, 1.0 MiB, on a machine with no X11.
  `forwardXAuth` is off for `su` and `su-l`, by `mkForce`, since NixOS sets both.

## Virtual machines and containers

- No server runs a virtual machine, and udev opens `/dev/kvm`, `/dev/vhost-net` and `/dev/vhost-vsock` to every account
  (`50-udev-default.rules` of systemd). facter asks for KVM with no switch (`virtualisation.nix`), udev loads it, and who
  opens the other two loads them: `boot.blacklistedKernelModules` stops all three (trial), not root by hand. A running
  server keeps them until its next start. In the cloud KVM loads where the provider nests.
- On Intel go `kvm`, `kvm_intel` and `irqbypass`, 1.8 MiB (`lsmod`, VM); on AMD, as `r2d2`, `kvm_amd` (not tried).
- `newuidmap` and `newgidmap` have no capability: only containers without root use it, and a Nix daemon that is
  not root, where ours is (`nix-daemon.nix`). Who keeps one: `modules/users/tests.nix`, by role; the VM test
  of `ssh`.
- A slice that runs either on a server takes its line out of `virtualisation.nix`.

## Drivers

- Those of Wi-Fi, which is off (ADR 0100), of TV and radio cards, and `sound/soc`, the sound chips of laptops, whose firmware went
  before them (ADR 0172): 32.7 MiB for each version kept. What a driver that stays needs, as `cec` for a screen, stays.
- Those of sound cards (`sound/hda`), Bluetooth and UVC webcams stay, for the power: a part with no driver is never put to sleep
  (`pci-driver.c`; `power-management.rst` of USB; Linux 6.18.71), and these put theirs (not measured). A Wi-Fi or TV card stays awake, as
  most did, having lost their firmware; an old one that needs none, as `ath9k`, no longer works.
- **A change of the list of `drivers.nix` makes every server download the whole package again, 128 MiB**, once the cleanup took it: wait for one
  worth it, for a new kernel or a new `stdenv`. KVM's drivers, 0.7 MiB, go then.
- The gain is at rest alone: at a new kernel the server downloads the whole package too, and the cut copy shares its blocks on
  btrfs, so it takes no room beside it until the cleanup (measured).
- `system.modulesTree` is an internal option of NixOS: nothing else leaves out a driver without building the kernel. By `mkForce`, it
  lists `boot.extraModulePackages` again. Its `modules.order` holds what stays, or NixOS would skip the certificates of a driver built
  apart (`kmod/aggregator.nix`).
- `test-headless-drivers`: what goes is in its six folders and in no other; no symbol is missing (`depmod --errsyms`); the USB network cards,
  a webcam, Bluetooth and the sound cards load with all they need.
