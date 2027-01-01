# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  servers = import ./server-nodes.nix { inherit lib slices; };

  sizes = lib.genAttrs [ "a" "b" "c" "d" ] (_: 256);

  disk = set: type: serial: {
    device = "/dev/disk/by-id/virtio-${serial}";
    inherit set type;
  };
in
{
  name = "disks-spares";

  globalTimeout = 10 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = servers.steps;

  nodes.machine =
    { modulesPath, pkgs, ... }:
    let
      server = pkgs.nixos {
        imports = [
          "${modulesPath}/virtualisation/guest-networking-options.nix"
          "${modulesPath}/virtualisation/qemu-vm.nix"
          (servers.server sizes {
            disks =
              map (disk "fast" "nvme") [
                "a"
                "b"
                "c"
              ]
              ++ [ (disk "none" "hdd" "d") ];
            systemSize = 512;
            partner = null;
            partnerSize = null;
            fastStack = "md";
            alone = false;
          })
        ];
      };

      inherit (server.config) boot environment systemd;
    in
    {
      imports = [ (servers.installer sizes) ];

      boot.swraid.mdadmConf = lib.mkForce boot.swraid.mdadmConf;

      environment = {
        etc."monad-disks/layout.json" = {
          inherit (environment.etc."monad-disks/layout.json") text;
        };
        systemPackages = [
          (pkgs.callPackage ../program { programs = [ "monad-disks" ]; })
        ];
      };

      systemd.mounts = [
        {
          where = "/persist/fast";
          what = "tmpfs";
          type = "tmpfs";
          wantedBy = [ "local-fs.target" ];
          unitConfig.ConditionPathExists = "/run/opens";
        }
        {
          where = "/boot/esp-1";
          what = "tmpfs";
          type = "tmpfs";
        }
      ];

      systemd.services = {
        monad-arrays = {
          inherit (boot.initrd.systemd.services.monad-arrays) script serviceConfig;
          enableStrictShellChecks = true;
          path = [
            pkgs.mdadm
            (pkgs.callPackage ../answers.nix { })
            "/run/judge"
          ];
        };
      }
      //
        lib.genAttrs
          [
            "monad-disks-md-check@"
            "monad-disks-read"
            "monad-disks-replace"
            "monad-disks-return"
          ]
          (name: {
            inherit (systemd.services.${name}) serviceConfig;
          });
    };

  testScript = ''
    ${builtins.readFile ./spares.py}
    returned(machine)
  '';
}
