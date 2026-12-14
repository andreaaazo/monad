# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs, ... }: {
  hardware = {
    enableAllHardware = true;
    enableRedistributableFirmware = lib.mkForce false;
    firmware = [
      (pkgs.runCommandLocal "installer-firmware" { } ''
        mkdir --parents "$out/lib/firmware"
        cd ${pkgs.linux-firmware}/lib/firmware
        cp --recursive --dereference --no-preserve=mode \
          amdgpu i915 rtl_nic xe "$out/lib/firmware"
      '')
    ];
  };
}
