# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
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
      git = {
        author = "Alice Rossi";
        email = "alice@example.org";
      };
      hibernation = false;
      keyboard = {
        byName = { };
        detection = false;
        layout = "us";
      };
      repository = "rossi/hosts";
      user = "alice";
      wifi = "saving";
    };
  };
  stateVersion = "26.11";
  timeZone = "Europe/Zurich";
}
