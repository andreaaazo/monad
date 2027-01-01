# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  wire = address: {
    networking = {
      interfaces = lib.mkForce { };
      useDHCP = lib.mkForce false;
      useNetworkd = true;
    };
    systemd.network.networks."10-wire" = {
      address = [ "${address}/24" ];
      matchConfig.Name = "eth1";
    };
    virtualisation = {
      graphics = false;
      restrictNetwork = true;
      vlans = [ 1 ];
    };
  };

  clock = "10.9.0.1";
in
{
  name = "health";

  globalTimeout = 6 * 60;

  qemu.forceAccel = true;

  nodes = {
    other = {
      imports = [ (wire clock) ];

      networking.firewall.enable = false;

      services.chrony = {
        enable = true;
        extraConfig = ''
          allow all
          local stratum 1
        '';
        servers = [ ];
      };
    };

    server = {
      imports = [
        slices
        (wire "10.9.0.2")
      ];

      boot.kernelParams = [ "no-kvmclock" ];

      monad = {
        health.enable = true;
        network = {
          enable = true;
          clients = "anywhere";
        };
      };

      security.sudo.wheelNeedsPassword = false;

      services.chrony = {
        enableNTS = lib.mkForce false;
        extraConfig = lib.mkForce "rtcsync";
        servers = lib.mkForce [ clock ];
      };

      systemd.services = {
        "far\\x2daway" = {
          serviceConfig = {
            Restart = "on-failure";
            RestartSec = "1h";
          };
          script = "exit 7";
        };
        web = {
          description = "The web";
          serviceConfig.Type = "oneshot";
          script = ''
            echo "port 80 is taken"
            exit 1
          '';
        };
      };

      users.users.alice = {
        extraGroups = [ "wheel" ];
        isNormalUser = true;
      };

      virtualisation = {
        emptyDiskImages = [ 512 ];
        fileSystems."/data" = {
          autoFormat = true;
          device = "/dev/vdb";
          fsType = "btrfs";
        };
        qemu.options = [ "-rtc base=2001-01-01T00:00:00" ];
      };
    };
  };

  testScript = ''
    ${builtins.readFile ./steps.py}
    main(server, other, "${clock}")
  '';
}
