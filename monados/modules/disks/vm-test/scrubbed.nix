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

  unread = "95536";

  nvme =
    disk: fault:
    lib.concatStringsSep " " [
      "-blockdev driver=blkdebug,node-name=${disk}-file,image.driver=file,image.filename=${disk}.raw${fault}"
      "-blockdev driver=raw,node-name=${disk},file=${disk}-file"
      "-device nvme,serial=${disk},drive=${disk}"
    ];
in
{
  name = "disks-scrubbed";

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = servers.steps;

  nodes = {
    installer = servers.installer sizes;

    monados = { pkgs, ... }: {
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

      environment.systemPackages = [ pkgs.cryptsetup ];

      services.btrfs.autoScrub.limit = "16M";

      virtualisation.qemu.options = [
        (nvme "unread-a" "")
        (nvme "unread-b" ",inject-error.0.event=none,inject-error.0.iotype=read,inject-error.0.errno=5,inject-error.0.sector=${unread}")
      ];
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
        ${unread},
    )
  '';
}
