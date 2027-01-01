# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  sizes = lib.genAttrs [ "a" "b" "c" ] (_: 6144);

  shape = serials: {
    disks = map (serial: {
      device = "/dev/disk/by-id/virtio-${serial}";
      type = "nvme";
      set = "fast";
    }) serials;
    systemSize = 1536;
    partner = null;
    partnerSize = null;
    fastStack = "btrfs";
    alone = false;
  };

  before = servers.server sizes (shape [
    "a"
    "b"
  ]);
in
{
  name = "disks-grown";

  globalTimeout = 20 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = servers.steps;

  nodes = {
    installer = servers.installer sizes;

    inherit before;

    monados = {
      imports = [
        (servers.server sizes (shape [
          "a"
          "b"
          "c"
        ]))
      ];

      systemd.settings.Manager.DefaultDeviceTimeoutSec = lib.mkForce 90;
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./grown.py}
    grown(
        installer,
        before,
        monados,
        (
            "${nodes.before.system.build.diskoScript}",
            "${nodes.before.system.build.formatScript}",
        ),
        "${servers.stick}",
    )
  '';
}
