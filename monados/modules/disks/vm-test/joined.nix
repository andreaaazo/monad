# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  sizes = lib.genAttrs [ "a" "b" "c" ] (_: 6144);

  nvme = serial: {
    device = "/dev/disk/by-id/virtio-${serial}";
    type = "nvme";
    set = "fast";
  };
in
{
  name = "disks-joined";

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = servers.steps;

  nodes = {
    installer = servers.installer sizes;

    alone = servers.server sizes {
      disks = [ (nvme "a") ];
      systemSize = 1536;
      partner = null;
      partnerSize = null;
      fastStack = "md";
      alone = true;
    };

    monados = { pkgs, ... }: {
      imports = [
        (servers.server sizes {
          disks = [
            (nvme "a")
            (nvme "b")
            (
              nvme "c"
              // {
                type = "hdd";
                set = "none";
              }
            )
          ];
          systemSize = 1536;
          partner = null;
          partnerSize = null;
          fastStack = "md";
          alone = false;
        })
      ];

      environment.systemPackages = [
        (pkgs.callPackage ../readable.nix { seconds = 5; })
      ];
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./joined.py}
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
