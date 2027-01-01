# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  installer,
  lib,
  reference,
  server,
  sources,
  ...
}:
let
  node = import ./node.nix {
    inherit
      hostPkgs
      installer
      lib
      reference
      server
      sources
      ;
  };

  host = lib.recursiveUpdate (import ../../tests/host.nix) {
    role.workstation.disks.main = {
      device = "/dev/disk/by-id/virtio-main";
      type = "ssd";
    };
    user = "tester";
  };
in
{
  name = "installer-workstation";

  globalTimeout = 25 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../tests/python.nix { } [
      ../../tests/keyboard.py
      ./steps.py
    ])
  ];

  nodes.installer = {
    imports = [
      (node {
        "hosts/trial/host.nix" = builtins.toFile "host.nix" (
          lib.generators.toPretty { } host
        );
        "people/tester/person.nix" = ../../tests/person.nix;
      })
    ];

    virtualisation = {
      cores = 4;
      efi.keepVariables = false;
      emptyDiskImages = [
        {
          size = 16384;
          driveConfig.deviceExtraOpts.serial = "main";
        }
      ];
      qemu.networkingOptions = lib.mkForce [ "-nic none" ];
      useEFIBoot = true;
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./workstation.py}
    cut_and_install(
        installer,
        create_machine,
        "${hostPkgs.qemu_test}/bin/qemu-system-x86_64",
        "${nodes.installer.virtualisation.efi.firmware}",
    )
  '';
}
