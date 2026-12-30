# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  sizes = lib.genAttrs [ "a" "b" ] (_: 6144);
in
{
  name = "disks-halves";

  globalTimeout = 20 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = servers.steps;

  nodes = {
    installer = servers.installer sizes;

    monados = {
      imports = [
        (servers.server sizes {
          disks = map (serial: {
            device = "/dev/disk/by-id/virtio-${serial}";
            type = "nvme";
            set = "fast";
          }) (lib.attrNames sizes);
          systemSize = 1536;
          partner = null;
          partnerSize = null;
          fastStack = "md";
          alone = false;
        })
      ];

      boot.initrd.systemd.settings.Manager.DefaultDeviceTimeoutSec = lib.mkForce 90;
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./halves.py}
    halved(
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
