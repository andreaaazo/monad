# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  choose,
  config,
  hostPkgs,
  lib,
  slices,
  sources,
  ...
}:
let
  servers = import ../../disks/vm-test/server-nodes.nix { inherit lib slices; };

  faults = import ./faults.nix {
    inherit lib;
    pkgs = hostPkgs;
  };

  reached = import ./reached.nix { inherit lib; };

  secrets = ../../secrets/vm-test;

  size = 6144;

  next = "legacyPackages.x86_64-linux.test-slice.entries.update-cloud.nodes.monados.system.build.next";
in
{
  name = "update-cloud";
  passthru.pieces = {
    update-cloud = "cloud(installer, monados, client, server, build)";
    update-cloud-faults = ''faulty(installer, monados, client, server, "${secrets}/key.txt")'';
  };

  globalTimeout = 30 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [
      ../../../tests/typed.py
      ./steps.py
    ])
  ];

  nodes = {
    installer = { pkgs, ... }: {
      imports = [ (servers.installer { virtual = size; }) ];

      environment.systemPackages = [
        pkgs.gnupg
        pkgs.mkpasswd
        pkgs.python3Packages.virt-firmware
        pkgs.sbctl
      ];

      systemd.tmpfiles.settings.passphrase."/tmp/recovery".f.argument =
        lib.strings.replicate 8 "bdfghijk";

      virtualisation = {
        cores = 4;
        useEFIBoot = true;
      };
    };

    monados = { config, options, ... }: {
      imports = [
        (servers.cloud size)
        ./compiled.nix
        reached.server
      ];

      boot = {
        kernel.sysctl."vm.panic_on_oom" = 0;
        kernelParams = [ "no-kvmclock" ];
      };

      monad = {
        boot = {
          enable = true;
          server = {
            menu = 30;
            minutes = 1;
            disksProgram = null;
            partitions = config.monad.disks.startPartitions;
            wayBack = "switch";
          };
        };
        journal.enable = true;
        memory.enable = true;
        nix = {
          enable = true;
          folder = false;
          leftovers = true;
        };
      };

      specialisation = faults.shutOut // {
        hangs.configuration.systemd.services.hangs = {
          wantedBy = [ "multi-user.target" ];
          serviceConfig = {
            ExecStart = "${lib.getExe' hostPkgs.coreutils "sleep"} infinity";
            TimeoutStartSec = "infinity";
            Type = "oneshot";
          };
        };
        panics.configuration.boot = {
          kernelParams = lib.mkForce (faults.ownWords options);
          initrd.systemd.services.panics = {
            before = [ "systemd-cryptsetup@system.service" ];
            onFailure = [ "emergency.target" ];
            requiredBy = [ "systemd-cryptsetup@system.service" ];
            script = "exit 1";
            serviceConfig.Type = "oneshot";
            unitConfig.DefaultDependencies = false;
          };
        };
        second.configuration.boot.initrd.kernelModules = [ "loop" ];
        service.configuration = {
          imports = [
            faults.inPart
            (import ./service.nix "fast")
          ];
          monad.secrets = {
            enable = true;
            recipient = secrets + "/key.pub";
          };
        };
      };

      virtualisation = {
        bootPartition = null;
        cores = 2;
        efi.keepVariables = false;
        fileSystems."/nix" = {
          inherit (config.virtualisation.fileSystems."/") device fsType;
          neededForBoot = true;
          options = [ "subvol=@nix" ];
        };
        installBootLoader = false;
        interfaces.cable.vlan = 1;
        memorySize = 2048;
        mountHostNixStore = true;
        useBootLoader = true;
        useEFIBoot = true;
        writableStoreUseTmpfs = false;
      };
    };

    client = {
      imports = [ reached.client ];

      nix.settings = {
        experimental-features = [
          "flakes"
          "nix-command"
        ];
        flake-registry = "";
        substituters = lib.mkForce [ ];
      };

      virtualisation = {
        additionalPaths = sources;
        cores = 2;
        memorySize = 2048;
        writableStoreUseTmpfs = false;
      };
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./cloud.py}
    ${import ./server-script.nix {
      inherit hostPkgs lib;
      inherit (nodes) monados;
      inherit (servers) stick;
    }}
    build = Build(
        flake="path:${import ./source.nix { inherit lib; }}#${next}",
        tools="${nodes.monados.system.build.tools}",
    )
    ${choose config}
  '';
}
