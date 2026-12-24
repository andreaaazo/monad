# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  monad.host = {
    name = "reference";
    facter = ./reference.json;
    recipient = null;
    role.workstation = {
      audio = "fast";
      battery = true;
      bluetooth = "fast";
      desktop = "hyprland";
      disks = {
        bulk = {
          device = "/dev/disk/by-id/ata-reference";
          holds = [ "data" ];
          type = "hdd";
        };
        main = {
          device = "/dev/disk/by-id/nvme-reference";
          holds = [ "vms" ];
          type = "nvme";
        };
      };
      git = {
        author = "Reference";
        email = "reference@example.org";
      };
      hibernation = true;
      keyboard = {
        byName = { };
        detection = true;
        layout = "us";
      };
      repository = "reference/monad";
      user = "reference";
      wifi = "fast";
    };
    stateVersion = lib.trivial.release;
    timeZone = "UTC";
  };
}
