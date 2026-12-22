# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  serials = [
    "a"
    "b"
    "c"
  ];

  nvme = serial: {
    device = "/dev/disk/by-id/virtio-${serial}";
    type = "nvme";
  };
in
{
  name = "disks-server";

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  nodes = {
    installer = servers.installer serials;

    monados = servers.server serials {
      disks = map nvme [
        "a"
        "b"
      ];
      systemSize = 1536;
      fastStack = "btrfs";
      alone = false;
    };

    renewed = servers.server serials {
      disks = map nvme [
        "a"
        "c"
      ];
      systemSize = 1536;
      fastStack = "btrfs";
      alone = false;
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./server.py}
    replaced(
        installer,
        monados,
        renewed,
        (
            "${nodes.monados.system.build.diskoScript}",
            "${nodes.monados.system.build.formatScript}",
        ),
        "${servers.stick}",
    )
  '';
}
