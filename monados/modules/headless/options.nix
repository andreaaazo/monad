# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.headless.enable = lib.mkEnableOption "a machine with nobody at its screen: a monitor, a Bluetooth adapter, a fingerprint reader or a webcam that its hardware report lists turns nothing on. Their kernel drivers still load. A program that draws text finds no font. The kernel loads neither KVM nor vhost, for virtual machines, and `newuidmap` and `newgidmap`, for containers without root, have no privilege. Who enters from a workstation of monadOS finds its terminal, kitty, known";
}
