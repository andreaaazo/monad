# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  placeholder = true;
  role = {
    server = {
      disks = {
        alone = false;
        disks = [
          {
            device = "/dev/disk/by-id/nvme-r2d2-first";
            set = "fast";
            type = "nvme";
          }
          {
            device = "/dev/disk/by-id/nvme-r2d2-second";
            set = "fast";
            type = "nvme";
          }
        ];
        fastStack = "btrfs";
        partner = null;
        partnerSize = null;
        stick = "00000000-0000-4000-8000-000000000000";
        systemSize = 65536;
      };
      repository = "example--owner/homelab";
      user = "luke";
    };
  };
  stateVersion = "27.05";
  timeZone = "UTC";
}
