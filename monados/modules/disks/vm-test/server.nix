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

  server = first: { config, ... }: {
    imports = [
      (servers.server sizes {
        disks = map nvme [
          first
          "b"
        ];
        systemSize = 1536;
        partner = null;
        partnerSize = null;
        fastStack = "btrfs";
        alone = false;
      })
    ];

    virtualisation.fileSystems = lib.mapAttrs' (
      _: disk:
      let
        inherit (disk.content.partitions) esp;
      in
      lib.nameValuePair esp.content.mountpoint {
        inherit (esp) device;
        fsType = "vfat";
        options = esp.content.mountOptions ++ [ "x-systemd.device-timeout=10s" ];
      }
    ) config.disko.devices.disk;
  };
in
{
  name = "disks-server";

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  nodes = {
    installer = servers.installer sizes;

    monados = server "a";
    renewed = server "c";
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./server.py}
    replaced(
        installer,
        monados,
        (renewed, "${nodes.renewed.system.build.toplevel}"),
        (
            "${nodes.monados.system.build.diskoScript}",
            "${nodes.monados.system.build.formatScript}",
        ),
        "${servers.stick}",
    )
  '';
}
