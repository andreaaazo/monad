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

  sizes = {
    a = 5120;
    b = 5800;
    c = 5120;
    d = 4800;
    e = 5120;
  };

  disk = type: set: serial: {
    device = "/dev/disk/by-id/virtio-${serial}";
    inherit type set;
  };

  disks = [
    (disk "nvme" "fast" "a")
    (disk "hdd" "large" "b")
    (disk "hdd" "large" "c")
    (disk "hdd" "none" "d")
  ];

  shape = {
    systemSize = 512;
    fastStack = "md";
    alone = false;
  };
in
{
  name = "disks-partner";
  passthru.pieces = {
    disks-partner = "partnered(installer, monados, scripts, stick)";
    disks-promoted = "promoted(installer, monados, renewed, scripts, stick)";
  };

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = servers.steps;

  nodes = {
    installer = servers.installer sizes;

    monados = servers.server sizes (
      shape
      // {
        inherit disks;
        partner = "/dev/disk/by-id/virtio-b";
        partnerSize = 446;
      }
    );

    renewed = servers.server sizes (
      shape
      // {
        disks = disks ++ [ (disk "nvme" "fast" "e") ];
        partner = null;
        partnerSize = null;
      }
    );
  };

  testScript = { nodes, ... }: ''
    from steps import partnered, promoted
    scripts = (
        "${nodes.monados.system.build.diskoScript}",
        "${nodes.monados.system.build.formatScript}",
    )
    stick = "${servers.stick}"
    ${choose config}
  '';
}
