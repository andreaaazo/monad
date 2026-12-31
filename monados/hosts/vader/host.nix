# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  placeholder = true;
  role = {
    workstation = {
      audio = "fast";
      battery = false;
      bluetooth = "fast";
      desktop = "hyprland";
      disks = {
        bulk = {
          device = "/dev/disk/by-id/ata-vader-bulk";
          holds = [
            "data"
            "gaming"
          ];
          type = "hdd";
        };
        main = {
          device = "/dev/disk/by-id/nvme-vader-main";
          holds = [
            "ai"
            "vms"
          ];
          type = "nvme";
        };
      };
      hibernation = true;
      keyboard = {
        layout = "us";
      };
      repository = "andreaaazo/monad";
      user = "vader";
      wifi = "fast";
    };
  };
  stateVersion = "27.05";
  timeZone = "Europe/Zurich";
}
