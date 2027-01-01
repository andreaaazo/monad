# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  ruler,
  slices,
  ...
}:
let
  accessPoint =
    {
      pkgs,
      interface,
      channel,
      name,
    }:
    "${lib.getExe pkgs.hostapd} ${pkgs.writeText "access-point.conf" ''
      interface=${interface}
      bridge=network
      driver=nl80211
      ssid=${name}
      hw_mode=g
      channel=${toString channel}
      ieee80211n=1
      wmm_enabled=1
      wpa=2
      wpa_key_mgmt=SAE
      rsn_pairwise=CCMP
      ieee80211w=2
      sae_password=correct-horse
    ''}";

  far = import ../vm-test/internet.nix {
    inherit lib;
    server = "cable-monados";
    plainClocks = nodes: nodes.cable-nixos.networking.timeServers;
  };

  internet = { pkgs, ... }: {
    imports = [ far.node ];

    boot.kernelModules = [
      "ifb"
      "sch_netem"
    ];

    environment.systemPackages = [ pkgs.iperf3 ];

    services.iperf3.enable = true;

    systemd.services.impostor = {
      conflicts = [ "chronyd.service" ];
      serviceConfig.ExecStart = "${lib.getExe' pkgs.chrony "chronyd"} -d -f ${pkgs.writeText "impostor.conf" far.clock}";
    };
  };

  cable = number: { nodes, pkgs, ... }: {
    environment.systemPackages = [
      pkgs.iperf3
      pkgs.python3
    ];

    networking = {
      interfaces.eth1.ipv4.addresses = lib.mkForce [ ];
      useNetworkd = true;
    };

    security.pki.certificateFiles = [
      "${far.certificates { inherit nodes pkgs; }}/authority.pem"
    ];

    systemd.network.networks = {
      "10-eth0" = {
        matchConfig.Name = "eth0";
        linkConfig.Unmanaged = true;
      };

      "10-eth1" = {
        address = [ "10.9.0.${toString number}/24" ];
        dns = [ "10.9.0.1" ];
        gateway = [ "10.9.0.1" ];
        matchConfig.Name = "eth1";
      };
    };

    virtualisation = {
      cores = 2;
      graphics = false;
      restrictNetwork = true;
      vlans = [ 1 ];
    };
  };

  tcpSettings =
    config:
    lib.filterAttrs (
      name: _: lib.hasPrefix "net.ipv4.tcp_" name
    ) config.boot.kernel.sysctl;

  radio =
    { config, pkgs, ... }:
    let
      inNetwork = command: {
        serviceConfig = {
          ExecStart = command;
          NetworkNamespacePath = "/run/netns/ap";
        };
      };
    in
    {
      environment = {
        etc."benchmark.json".text = builtins.toJSON {
          settings = {
            dhcp = {
              inherit (config.systemd.network.networks."99-wireless-client-dhcp")
                dhcpV4Config
                dhcpV6Config
                ;
            };
            ipv6 = {
              inherit (config.systemd.network.networks."99-wireless-client-dhcp")
                ipv6AcceptRAConfig
                networkConfig
                ;
            };
            iwd = config.networking.wireless.iwd.settings;
            resolved = config.services.resolved.settings.Resolve;
            sysctl = tcpSettings config;
          };
          versions = {
            NixOS = lib.version;
            Linux = config.boot.kernelPackages.kernel.version;
            iwd = config.networking.wireless.iwd.package.version;
          }
          // ruler ./machines.nix;
        };
        systemPackages = [
          pkgs.iperf3
          pkgs.iw
        ];
      };

      networking.wireless.iwd.settings.DriverQuirks.DefaultInterface =
        "mac80211_hwsim";

      systemd.services = {
        cafe = inNetwork (accessPoint {
          inherit pkgs;
          interface = "wlan2";
          channel = 6;
          name = "cafe";
        });

        dhcp = inNetwork "${lib.getExe pkgs.dnsmasq} --conf-file=${pkgs.writeText "dhcp.conf" ''
          address=/example.org/10.2.0.2
          bind-dynamic
          dhcp-range=10.1.0.10,10.1.0.99
          dhcp-range=fd01::10,fd01::99,64
          dhcp-rapid-commit
          enable-ra
          interface=network
          keep-in-foreground
          leasefile-ro
          log-dhcp
          log-facility=-
          log-queries
          no-resolv
          user=root
        ''}";

        home = inNetwork (accessPoint {
          inherit pkgs;
          interface = "wlan1";
          channel = 1;
          name = "home";
        });

        home-upstairs = inNetwork (accessPoint {
          inherit pkgs;
          interface = "wlan2";
          channel = 6;
          name = "home";
        });

        iwd.wantedBy = lib.mkForce [ ];

        searches.serviceConfig = {
          ExecStart = "${lib.getExe pkgs.iw} event -t";
          StandardOutput = "truncate:/tmp/searches";
        };

        server.serviceConfig = {
          ExecStart = "${lib.getExe pkgs.iperf3} --server";
          NetworkNamespacePath = "/run/netns/server";
        };
      };

      virtualisation = {
        graphics = false;
        vlans = [ ];
      };
    };

  monados = wifi: {
    imports = [
      radio
      slices
    ];

    monad.network = {
      enable = true;
      clients = "anywhere";
      inherit wifi;
    };
  };
in
{
  name = "network";

  globalTimeout = 60 * 60;

  qemu.forceAccel = true;

  nodes = {
    inherit internet;

    cable-nixos = {
      imports = [ (cable 2) ];

      services.timesyncd.enable = lib.mkForce true;
    };

    cable-monados = { config, ... }: {
      imports = [
        (cable 3)
        slices
      ];

      environment.etc."benchmark.json".text = builtins.toJSON {
        settings = {
          chrony = { inherit (config.services.chrony) enableNTS extraConfig servers; };
          resolved = config.services.resolved.settings.Resolve;
          sysctl = tcpSettings config;
        };
        versions.chrony = config.services.chrony.package.version;
      };

      monad.network = {
        enable = true;
        clients = "anywhere";
        wifi = "saving";
      };
    };

    nixos = {
      imports = [ radio ];

      networking = {
        useNetworkd = true;
        wireless.iwd.enable = true;
      };
    };

    saving = monados "saving";

    fast = monados "fast";
  };

  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [
      ./cable.py
      ./radios.py
    ])
  ];

  testScript = ''
    ${builtins.readFile ./measures.py}
    main(driver, [internet, cable_nixos, cable_monados], [nixos, saving, fast])
  '';
}
