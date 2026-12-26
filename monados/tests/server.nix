# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  role = {
    server = {
      disks = {
        alone = false;
        disks = [
          {
            device = "/dev/disk/by-id/nvme-a";
            set = "fast";
            type = "nvme";
          }
          {
            device = "/dev/disk/by-id/nvme-b";
            set = "fast";
            type = "nvme";
          }
        ];
        fastStack = "btrfs";
        partner = null;
        partnerSize = null;
        stick = "5d4b1808-be76-774d-88af-03c4c3a41761";
        systemSize = 1536;
      };
      repository = "rossi/hosts";
      user = "alice";
    };
  };
  stateVersion = "26.11";
  timeZone = "Europe/Zurich";
}
