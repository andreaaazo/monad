# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";

  wires = [
    "eth1"
    "eth3"
  ];

  addresses = {
    router = [
      "192.0.2.1"
      "2001:db8:1::1"
    ];
    near = [
      "192.0.2.2"
      "2001:db8:1::2"
    ];
    holder = "192.0.2.3";
    stranger = "192.0.2.4";
    card = [
      "198.51.100.1"
      "2001:db8:4::1"
    ];
    visitor = [
      "198.51.100.2"
      "2001:db8:4::2"
    ];
    far = [
      "203.0.113.5"
      "2001:db8:2::5"
    ];
    beyond = [
      "203.0.113.9"
      "2001:db8:2::9"
    ];
    crowd = map (network: "2001:db8:3:${toString network}::5") (lib.range 1 8);
  };

  prefixed =
    ipv4: ipv6:
    map (address: address + (if lib.hasInfix ":" address then ipv6 else ipv4));

  machine = {
    networking = {
      interfaces = lib.mkForce { };
      useDHCP = lib.mkForce false;
      useNetworkd = true;
    };
    virtualisation = {
      graphics = false;
      vlans = [
        1
        2
      ];
    };
  };

  keys = pkgs: import (pkgs.path + "/nixos/tests/ssh-keys.nix") pkgs;
in
{
  name = "ssh";

  globalTimeout = 7 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [
      ../../../tests/typed.py
      ../../awake/vm-test/awake.py
    ])
  ];

  nodes = {
    server =
      { pkgs, ... }:
      let
        key = lib.removeSuffix " snakeoil" (keys pkgs).snakeOilEd25519PublicKey;
      in
      {
        imports = [
          machine
          slices
        ];

        monad = {
          awake.enable = true;
          headless.enable = true;
          journal.enable = true;
          network = {
            enable = true;
            clients = lib.mkDefault "wired";
            wifi = "saving";
          };
          persistence.enable = true;
          ssh = {
            enable = true;
            keys.trial = key;
          };
          users = {
            enable = true;
            name = person;
          };
        };

        boot.kernelModules = [ "uinput" ];
        environment.systemPackages = [ pkgs.python3 ];
        networking.wireless.iwd.enable = lib.mkForce false;
        services = {
          chrony.enable = lib.mkForce false;
          logind.settings.Login.HoldoffTimeoutSec = 0;
          userborn.enable = true;
        };
        specialisation = {
          before.configuration.systemd = {
            services = lib.genAttrs [
              "dbus-broker"
              "sshd"
              "systemd-journald"
              "systemd-logind"
            ] (_: {
              serviceConfig = {
                MemoryMin = lib.mkForce 0;
                Slice = lib.mkForce "system.slice";
              };
            });
            slices.user.sliceConfig.MemoryMin = lib.mkForce 0;
          };
          cloud.configuration.monad.network.clients = "anywhere";
          port.configuration.networking.firewall.allowedTCPPorts = [ 80 ];
        };
        system.switch.enable = true;
        systemd.network.networks = {
          "20-another-card" = {
            address = prefixed "/24" "/64" addresses.card;
            matchConfig.Name = "eth2";
          };
          "99-ethernet-default-dhcp" = {
            matchConfig = lib.mkForce { Name = lib.concatStringsSep " " wires; };
            networkConfig.DHCP = "yes";
          };
        };
        time.timeZone = "UTC";
        users.users = {
          ${person}.linger = true;
          bob = {
            isNormalUser = true;
            openssh.authorizedKeys.keys = [ key ];
          };
          root = {
            hashedPassword = lib.mkForce null;
            openssh.authorizedKeys.keys = [ key ];
          };
        };

        virtualisation = {
          diskImage = null;
          emptyDiskImages = [ 2048 ];
          fileSystems."/persist" = {
            autoFormat = true;
            device = "/dev/vda";
            fsType = "ext4";
            neededForBoot = true;
          };
          qemu.options = [
            "-device virtio-net-pci,id=second,netdev=second,mac=52:54:00:12:03:01"
            ''-netdev vde,id=second,sock="$QEMU_VDE_SOCKET_1"''
          ];
        };
      };

    other = { pkgs, ... }: {
      imports = [ machine ];

      environment = {
        etc.key = {
          mode = "0400";
          source = (keys pkgs).snakeOilEd25519PrivateKey;
        };
        systemPackages = [
          pkgs.nmap
          pkgs.python3
        ];
      };
      networking.firewall.enable = false;
      systemd.network = {
        netdevs.far.netdevConfig = {
          Kind = "dummy";
          Name = "far";
        };
        networks = {
          another-card = {
            address = prefixed "/24" "/64" addresses.visitor;
            matchConfig.Name = "eth2";
          };
          far = {
            address = prefixed "/32" "/128" (addresses.far ++ addresses.crowd);
            matchConfig.Name = "far";
          };
          near = {
            address = prefixed "/24" "/64" (
              addresses.router
              ++ addresses.near
              ++ [
                addresses.holder
                addresses.stranger
              ]
            );
            dhcpServerConfig = {
              PoolOffset = 100;
              PoolSize = 2;
              SendOption = "121:string:\\x20\\xcb\\x00\\x71\\x05\\xc0\\x00\\x02\\x01\\x00\\xc0\\x00\\x02\\x01";
            };
            ipv6Prefixes = [ { Prefix = "2001:db8:1::/64"; } ];
            ipv6RoutePrefixes = [ { Route = "2001:db8:2::/64"; } ];
            matchConfig.Name = "eth1";
            networkConfig = {
              DHCPServer = true;
              IPv6AcceptRA = false;
              IPv6SendRA = true;
            };
          };
        };
      };
    };
  };

  testScript = ''
    ${builtins.readFile ./steps.py}
    main(
        server,
        Clients(other, "${person}", **${builtins.toJSON addresses}),
        "${
          builtins.path {
            path = ../../../installer/README.md;
            name = "README.md";
          }
        }",
    )
  '';
}
