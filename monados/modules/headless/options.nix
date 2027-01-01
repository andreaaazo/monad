# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.headless.enable = lib.mkEnableOption "a machine with nobody at its screen: a monitor, a Bluetooth adapter, a fingerprint reader or a webcam that its hardware report lists turns nothing on, nor do the tools of Hyper-V, VirtualBox or Parallels. The drivers of Wi-Fi, TV cards and the sound chips of laptops are not there, the others still load, and `networkctl` and `udevadm` no longer say the maker and the model of a part. The kernel loads neither KVM nor vhost, for virtual machines, and `newuidmap` and `newgidmap`, for containers without root, have no privilege. The commands `host`, `nc`, `cpio` and `patch` are not there, and `su` hands on no cookie of X11. A program that draws text finds DejaVu Sans alone. The cursor of the console is a block that does not blink. Who enters from a workstation of monadOS finds its terminal, kitty, known";
}
