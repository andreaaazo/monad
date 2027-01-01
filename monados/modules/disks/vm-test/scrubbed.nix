# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  sizes = {
    a = 5120;
    b = 7336;
    c = 6656;
    d = 6656;
  };

  disk = type: set: serial: {
    device = "/dev/disk/by-id/virtio-${serial}";
    inherit type set;
  };
in
{
  name = "disks-scrubbed";

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = servers.steps;

  nodes = {
    installer = servers.installer sizes;

    monados = {
      imports = [
        (servers.server sizes {
          disks = [
            (disk "nvme" "fast" "a")
            (disk "hdd" "large" "b")
            (disk "hdd" "large" "c")
          ];
          systemSize = 512;
          partner = {
            device = "/dev/disk/by-id/virtio-b";
            size = 600;
          };
          fastStack = "md";
        })
      ];

      services.btrfs.autoScrub.limit = "16M";
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./scrubbed.py}
    scrubbed(
        installer,
        monados,
        (
            "${nodes.monados.system.build.diskoScript}",
            "${nodes.monados.system.build.formatScript}",
        ),
        "${servers.stick}",
    )
  '';
}
