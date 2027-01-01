# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  sizes.a = 5120;
in
{
  name = "disks-stick";

  globalTimeout = 20 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [
      ../../../tests/typed.py
      ./steps.py
    ])
  ];

  nodes = {
    installer = servers.installer sizes;

    monados = {
      imports = [
        (servers.server sizes {
          disks = [
            {
              device = "/dev/disk/by-id/virtio-a";
              type = "nvme";
              set = "fast";
            }
          ];
          systemSize = 512;
          partner = null;
          partnerSize = null;
          fastStack = "md";
          alone = true;
        })
      ];

      hardware.facter.report = lib.mkForce {
        version = 1;
        system = "x86_64-linux";
        hardware = {
          cpu = [ { features = [ ]; } ];
          memory = [ ];
        };
      };

      virtualisation.qemu.options = [
        "-drive if=none,id=shop,format=raw,file=shop"
        "-device qemu-xhci"
        "-device usb-storage,drive=shop,serial=shop"
      ];
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./stick.py}
    made_again(
        installer,
        monados,
        (
            "${nodes.monados.system.build.diskoScript}",
            "${nodes.monados.system.build.formatScript}",
        ),
        "${servers.stick}",
        "${
          builtins.path {
            path = ../../../README.md;
            name = "README.md";
          }
        }",
    )
  '';
}
