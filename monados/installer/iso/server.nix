# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  disk = name: {
    device = "/dev/disk/by-id/ata-${name}";
    set = "large";
    type = "hdd";
  };

  partner = disk "partner";
in
{
  monad.host = {
    name = "reference";
    facter = ./reference.json;
    recipient = null;
    role.server = {
      disks = {
        alone = false;
        disks = [
          {
            device = "/dev/disk/by-id/nvme-fast";
            set = "fast";
            type = "nvme";
          }
          partner
          (disk "large")
        ];
        fastStack = "md";
        partner = partner.device;
        partnerSize = 65536;
        stick = "00000000-0000-4000-8000-000000000000";
        systemSize = 65536;
      };
      repository = "reference/monad";
      user = "reference";
    };
    stateVersion = lib.trivial.release;
    timeZone = "UTC";
  };

  monad.people.reference = {
    git = {
      author = "Reference";
      email = "reference@example.org";
    };
    keyboards = { };
    sshKeys.reference = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHBsYWNlaG9sZGVyOiBub2JvZHkgaGFzIHRoaXMga2V5";
  };
}
