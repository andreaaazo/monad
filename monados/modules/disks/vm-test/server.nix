# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  sizes = lib.genAttrs [ "a" "b" "c" ] (_: 8192);

  nvme = serial: {
    device = "/dev/disk/by-id/virtio-${serial}";
    type = "nvme";
    set = "fast";
  };
in
{
  name = "disks-server";

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  nodes = {
    installer = servers.installer sizes;

    monados = servers.server sizes {
      disks = map nvme [
        "a"
        "b"
      ];
      systemSize = 1536;
      partner = null;
      partnerSize = null;
      fastStack = "btrfs";
      alone = false;
    };

    renewed = servers.server sizes {
      disks = map nvme [
        "a"
        "c"
      ];
      systemSize = 1536;
      partner = null;
      partnerSize = null;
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
