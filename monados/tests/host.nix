# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  repository = "rossi/hosts";
  role = {
    workstation = {
      audio = "saving";
      battery = false;
      bluetooth = "saving";
      desktop = "hyprland";
      disks = {
        bulk = null;
        main = {
          device = "/dev/disk/by-id/nvme-example";
          holds = [ ];
          type = "nvme";
        };
      };
      hibernation = false;
      keyboard = {
        layout = "us";
      };
      wifi = "saving";
    };
  };
  stateVersion = "26.11";
  timeZone = "Europe/Zurich";
  user = "alice";
}
