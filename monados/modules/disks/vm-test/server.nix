# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  choose,
  config,
  lib,
  slices,
  ...
}:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  sizes = lib.genAttrs [ "a" "b" "c" ] (_: 8192);

  nvme = serial: {
    device = "/dev/disk/by-id/virtio-${serial}";
    type = "nvme";
    set = "fast";
  };

  server =
    first:
    servers.server sizes {
      disks = map nvme [
        first
        "b"
      ];
      systemSize = 1536;
      partner = null;
      partnerSize = null;
      fastStack = "btrfs";
      alone = false;
    };
in
{
  name = "disks-server";
  passthru.pieces = {
    disks-corrupted = "corrupted(installer, monados, scripts, stick)";
    disks-server = "replaced(installer, monados, (renewed, deployed), scripts, stick)";
  };

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = servers.steps;

  nodes = {
    installer = servers.installer sizes;

    monados = server "a";
    renewed = server "c";
  };

  testScript = { nodes, ... }: ''
    from steps import corrupted, replaced
    scripts = (
        "${nodes.monados.system.build.diskoScript}",
        "${nodes.monados.system.build.formatScript}",
    )
    deployed = "${nodes.renewed.system.build.toplevel}"
    stick = "${servers.stick}"
    ${choose config}
  '';
}
