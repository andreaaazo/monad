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

  reached = import ../../modules/boot/vm-test/reached.nix { inherit lib; };

  plainAddress = "192.0.2.250";

  measured = { config, ... }: {
    boot.kernelParams = lib.mkAfter [ "clocksource=tsc" ];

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

      boot.initrd.systemd.services.late-card.script =
        lib.mkForce "modprobe megaraid_sas";

      specialisation = lib.mkForce { };
    };

    client.systemd.network.networks."10-cable".dhcpServerConfig = {
      PoolOffset = 10;
      PoolSize = 100;
    };

    nixos = { pkgs, ... }: {
      imports = [ measured ];

      networking.interfaces.eth1.ipv4.addresses = lib.mkForce [
        {
          address = plainAddress;
          prefixLength = 24;
        }
      ];

      services.openssh.enable = true;

      users.users.alice = {
        isNormalUser = true;
        openssh.authorizedKeys.keys = lib.attrValues (reached.keys pkgs);
      };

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
      ours, *_ = start_whole(
          installer,
          monados,
          client,
          server,
          "${../../modules/secrets/vm-test}/key.txt",
      )
      nixos.start(allow_reboot=True)
      nixos.wait_for_unit("multi-user.target")
      at_rest(
          driver,
          {PLAIN: nixos, OURS: monados},
          client,
          SSH,
          {PLAIN: f"{PERSON}@${plainAddress}", OURS: f"{PERSON}@{ours}"},
      )
    ''
  );
}
