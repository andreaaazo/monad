# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  serials = [
    "a"
    "b"
  ];

  nvme = serial: {
    device = "/dev/disk/by-id/virtio-${serial}";
    type = "nvme";
  };
in
{
  name = "disks-joined";

  globalTimeout = 10 * 60;

  qemu.forceAccel = true;

  nodes = {
    installer = servers.installer serials;

    alone = servers.server serials {
      disks = [ (nvme "a") ];
      systemSize = 1536;
      fastStack = "md";
      alone = true;
    };

    monados = servers.server serials {
      disks = map nvme [
        "a"
        "b"
      ];
      systemSize = 1536;
      fastStack = "md";
      alone = false;
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./server.py}
    joined(
        installer,
        monados,
        (
            "${nodes.alone.system.build.diskoScript}",
            "${nodes.alone.system.build.formatScript}",
        ),
        "${servers.stick}",
    )
  '';
}
