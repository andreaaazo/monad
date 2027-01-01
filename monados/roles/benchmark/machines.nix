# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  lib,
  module,
  ruler,
  ...
}:
let
  servers = import ../../modules/disks/vm-test/server-nodes.nix {
    inherit lib;
    slices = module;
  };

  measured = { config, ... }: {
    environment.etc."benchmark.json".text = builtins.toJSON {
      settings.zramSwap = {
        inherit (config.zramSwap) enable memoryMax memoryPercent;
      };
      versions = {
        NixOS = lib.version;
        Linux = config.boot.kernelPackages.kernel.version;
      }
      // ruler ./machines.nix;
    };
  };
in
{
  imports = [ ../../modules/boot/vm-test/wide.nix ];

  name = lib.mkForce "server";

  extraPythonPackages = python: [
    (python.callPackage ../../tests/python.nix { } [ ../../benchmarks/clock.py ])
  ];

  nodes = {
    monados = {
      imports = [ measured ];

      specialisation = lib.mkForce { };
    };

    nixos = {
      imports = [ measured ];

      services.openssh.enable = true;

      virtualisation = {
        cores = 4;
        graphics = false;
        memorySize = 2048;
        vlans = [
          1
          2
        ];
      };
    };
  };

  testScript = lib.mkForce (
    { nodes, ... }: ''
      ${builtins.readFile ../../modules/boot/vm-test/wide.py}
      ${import ../../modules/boot/vm-test/server-script.nix {
        inherit hostPkgs lib;
        inherit (nodes) monados;
        second = nodes.monados;
        inherit (servers) stick;
      }}
      ${builtins.readFile ./measures.py}
      start_whole(
          installer,
          monados,
          client,
          server,
          "${../../modules/secrets/vm-test}/key.txt",
      )
      nixos.start()
      nixos.wait_for_unit("multi-user.target")
      at_rest(driver, nixos, monados)
    ''
  );
}
