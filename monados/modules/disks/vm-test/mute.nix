# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  sizes = lib.genAttrs [ "a" "b" ] (_: 3072);
in
{
  name = "disks-mute";

  globalTimeout = 25 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = servers.steps;

  nodes = {
    installer = servers.installer sizes;

    monados.imports = [
      {
        boot.initrd.services.udev.rules = ''
          ACTION=="change", ENV{DM_NAME}=="integrity-system-1", IMPORT{program}="/bin/sh -c '[ x$$(head --bytes=5 $devnode) = xquick ] || { until [ -e /dev/mapper/integrity-fast-1 ]; do sleep 0.1; done; dd if=$devnode of=/dev/null bs=1M iflag=direct; }'"
        '';
      }
      (servers.server sizes {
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
      })
    ];
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./mute.py}
    muted(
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
