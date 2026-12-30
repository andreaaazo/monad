# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloud,
  hostPkgs,
  inMemory,
  lib,
  reference,
  sources,
  ...
}:
let
  opened = cloud.override {
    schema = import ../program/schema.nix {
      inherit lib;
      notYet = [ "server" ];
    };
  };

  closure = import ../iso/closure.nix {
    inherit lib sources;
    inherit (reference) pkgs;
  };

  keys = import (hostPkgs.path + "/nixos/tests/ssh-keys.nix") hostPkgs;

  address = "192.0.2.2";

  disks = [
    "-drive if=none,id=seed,format=raw,readonly=on,file=${seed}"
    "-device virtio-scsi-pci,addr=5"
    "-device scsi-hd,drive=main,bootindex=1"
    "-device scsi-cd,drive=seed"
  ];

  seed =
    hostPkgs.runCommand "seed.iso" { nativeBuildInputs = [ hostPkgs.cdrkit ]; }
      ''
        cp ${builtins.toFile "meta-data" "instance-id: provider"} meta-data
        cp ${hostPkgs.writeText "user-data" ''
          #cloud-config
          ${builtins.toJSON {
            chpasswd = {
              expire = false;
              users = [
                {
                  name = "root";
                  password = "panel";
                  type = "text";
                }
              ];
            };
            runcmd = [ "touch /root/ran-by-the-panel" ];
            ssh_deletekeys = false;
            ssh_pwauth = true;
            users = [
              {
                name = "root";
                ssh_authorized_keys = [
                  keys.snakeOilEd25519PublicKey
                  keys.snakeOilPublicKey
                ];
              }
            ];
          }}
        ''} user-data
        genisoimage -joliet -rock -volid cidata -output "$out" meta-data user-data
      '';

  alice = import ../../tests/person.nix // {
    sshKeys.laptop = lib.removeSuffix " snakeoil" keys.snakeOilEd25519PublicKey;
  };

  tree =
    (inMemory "alice" { alice.monad.people = { inherit alice; }; })
    .config.system.build.memory;

  repository = hostPkgs.runCommand "repository" { } ''
    cp --recursive --no-preserve=mode ${
      lib.fileset.toSource {
        root = ../../.;
        fileset = lib.fileset.unions [
          ../../contracts
          ../../core
          ../../flake-modules
          ../../flake.lock
          ../../flake.nix
          ../../installer/iso
          ../../installer/memory
          ../../installer/program
          ../../modules
          ../../roles
        ];
      }
    } "$out"
    substituteInPlace "$out/installer/program/schema.nix" \
      --replace-fail ${lib.escapeShellArg "    \"cloud\"\n"} ""
    install -D ${
      hostPkgs.writeText "person.nix" (lib.generators.toPretty { } alice)
    } "$out/people/alice/person.nix"
  '';
in
{
  name = "cloud-uefi";

  extraPythonPackages = python: [
    (python.callPackage ../../tests/python.nix { } [ ./steps.py ])
  ];

  globalTimeout = 30 * 60;

  qemu.forceAccel = true;

  nodes = {
    provider = {
      networking = {
        interfaces = lib.mkForce { };
        useNetworkd = true;
      };

      services = {
        cloud-init = {
          enable = true;
          network.enable = true;
        };
        openssh = {
          enable = true;
          settings.PermitRootLogin = "yes";
        };
      };

      virtualisation = {
        cores = 2;
        diskSize = 40960;
        efi.keepVariables = false;
        memorySize = 2048;
        qemu = {
          drives = lib.mkForce [ ];
          networkingOptions = lib.mkForce [ ];
          options = [
            ''-drive if=none,id=main,format=qcow2,discard=unmap,file="$NIX_DISK_IMAGE"''
          ]
          ++ disks;
        };
        useEFIBoot = true;
      };
    };

    pc = { pkgs, ... }: {
      environment = {
        etc = {
          owner = {
            mode = "0400";
            source = keys.snakeOilEd25519PrivateKey;
          };
          panel = {
            mode = "0400";
            source = keys.snakeOilPrivateKey;
          };
        };
        systemPackages = [
          pkgs.gitMinimal
          pkgs.netcat
        ];
      };

      networking = {
        firewall.enable = false;
        interfaces = lib.mkForce {
          eth1.ipv4.addresses = [
            {
              address = "192.0.2.1";
              prefixLength = 24;
            }
          ];
        };
      };

      nix.settings = {
        experimental-features = [
          "flakes"
          "nix-command"
        ];
        flake-registry = "";
        substituters = lib.mkForce [ ];
      };

      services = {
        dnsmasq = {
          enable = true;
          settings = {
            dhcp-ignore-clid = true;
            dhcp-option = "option:dns-server,192.0.2.1";
            dhcp-range = "${address},${address}";
            interface = "eth1";
            port = 0;
          };
        };
        getty.autologinUser = "root";
      };

      systemd.services."serial-getty@ttyS0".enable = lib.mkForce true;

      virtualisation = {
        additionalPaths = [
          opened
          repository
          tree
        ]
        ++ closure [ reference ];
        cores = 2;
        memorySize = 3072;
      };
    };
  };

  testScript =
    { nodes, ... }:
    let
      inherit (nodes.provider.virtualisation) efi;
      paths = {
        inherit (efi) firmware;
        inherit repository;
        cloud = lib.getExe opened;
        disks = toString disks;
        emulator = "${hostPkgs.qemu_test}/bin/qemu-system-x86_64";
        steps = "${../README.md}";
      };
    in
    ''
      ${builtins.readFile ./cloud.py}
      from_the_pc(create_machine, provider, pc, "${address}", ${builtins.toJSON paths})
    '';
}
