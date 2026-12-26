# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  placeholder = true;
  role = {
    cloud = {
      disk = "/dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0";
      repository = "example--owner/homelab";
      user = "luke";
    };
  };
  stateVersion = "27.05";
  timeZone = "UTC";
}
