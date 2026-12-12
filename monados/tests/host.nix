# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  role = {
    workstation = {
      battery = false;
      disks = {
        bulk = null;
        main = {
          device = "/dev/disk/by-id/nvme-example";
          holds = [ ];
          type = "nvme";
        };
      };
      hibernation = false;
      user = "alice";
    };
  };
  stateVersion = "26.11";
  timeZone = "Europe/Zurich";
}
