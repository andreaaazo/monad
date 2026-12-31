# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  repository = "rossi/hosts";
  role = {
    cloud = {
      disk = "/dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0";
    };
  };
  stateVersion = "26.11";
  timeZone = "Europe/Zurich";
  user = "alice";
}
