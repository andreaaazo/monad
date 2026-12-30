# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloud,
  hostPkgs,
  inMemory,
  lib,
  ...
}:
let
  keys = import (hostPkgs.path + "/nixos/tests/ssh-keys.nix") hostPkgs;

  address = "192.0.2.2";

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

  tree =
    (inMemory "alice" {
      alice.monad.people.alice = import ../../tests/person.nix // {
        sshKeys.laptop = lib.removeSuffix " snakeoil" keys.snakeOilEd25519PublicKey;
      };
    }).config.system.build.memory;
in
{
  name = "cloud-uefi";

  globalTimeout = 15 * 60;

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
          networkingOptions = lib.mkForce [ ];
          options = [
            "-drive if=none,id=seed,format=raw,readonly=on,file=${seed}"
            "-device virtio-scsi-pci"
            "-device scsi-cd,drive=seed"
          ];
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
          cloud
          pkgs.cpio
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

      services.dnsmasq = {
        enable = true;
        settings = {
          dhcp-ignore-clid = true;
          dhcp-range = "${address},${address}";
          interface = "eth1";
          port = 0;
        };
      };
    };
  };

  testScript = ''
    ${builtins.readFile ./cloud.py}
    start_in_memory(provider, pc, "${address}", "${tree}")
  '';
}
