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

  sizes = lib.genAttrs [ "a" "b" "c" ] (_: 6144);
in
{
  name = "disks-read";
  passthru.pieces = {
    disks-closed = "read_closed(installer, monados, scripts, stick)";
    disks-read = "read_first(installer, monados, scripts, stick)";
  };

  globalTimeout = 15 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = servers.steps;

  nodes = {
    installer = servers.installer sizes;

    monados = {
      imports = [
        (servers.server sizes {
          disks =
            map
              (serial: {
                device = "/dev/disk/by-id/virtio-${serial}";
                type = "nvme";
                set = "fast";
              })
              [
                "a"
                "b"
              ];
          systemSize = 1536;
          partner = null;
          partnerSize = null;
          fastStack = "md";
          alone = false;
        })
      ];

      systemd.services.uses-the-fast-data = {
        wantedBy = [ "multi-user.target" ];
        unitConfig = {
          DefaultDependencies = false;
          RequiresMountsFor = "/persist/fast";
        };
        script = "sleep infinity";
      };
    };
  };

  testScript = { nodes, ... }: ''
    from steps import read_closed, read_first
    scripts = (
        "${nodes.monados.system.build.diskoScript}",
        "${nodes.monados.system.build.formatScript}",
    )
    stick = "${servers.stick}"
    ${choose config}
  '';
}
