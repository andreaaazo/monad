# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  sizes = lib.genAttrs [ "a" "b" ] (_: 5120);
in
{
  name = "disks-read";

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  nodes = {
    installer = servers.installer sizes;

    monados = servers.server sizes {
      disks = map (serial: {
        device = "/dev/disk/by-id/virtio-${serial}";
        type = "nvme";
        set = "fast";
      }) (lib.attrNames sizes);
      systemSize = 512;
      partner = null;
      partnerSize = null;
      fastStack = "md";
      alone = false;
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./server.py}
    read_first(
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
