# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  slices,
  hostPkgs,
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

  isIPv4 = address: !lib.hasInfix ":" address;

  services =
    nodes:
    let
      resolvers = map (lib.splitString "#") nodes.cable-monados.services.resolved.settings.Resolve.DNS;
    in
    {
      resolverAddresses = lib.filter isIPv4 (map lib.head resolvers);
      resolverNames = lib.unique (map lib.last resolvers);
      trustedClocks = nodes.cable-monados.services.chrony.servers;
      plainClocks = nodes.cable-nixos.networking.timeServers;
    };

  certificates =
    { nodes, pkgs }:
    let
      inherit (services nodes) resolverNames trustedClocks;
      names = map (name: "DNS:${name}") (resolverNames ++ trustedClocks);
      dates = "-not_before 20200101000000Z -not_after 21000101000000Z";
    in
    pkgs.runCommand "certificates" { nativeBuildInputs = [ pkgs.openssl ]; } ''
      mkdir "$out"
      cd "$out"
      openssl ecparam -name prime256v1 -genkey -noout -out authority.key
      openssl ecparam -name prime256v1 -genkey -noout -out server.key
      openssl req -x509 ${dates} -key authority.key -subj /CN=authority \
        -addext basicConstraints=critical,CA:TRUE -out authority.pem
      openssl req -x509 ${dates} -key server.key -subj /CN=server \
        -CA authority.pem -CAkey authority.key \
        -addext basicConstraints=critical,CA:FALSE \
        -addext subjectAltName=${lib.concatStringsSep "," names} -out server.pem
      chmod a+r server.key
    '';

  internet =
    { nodes, pkgs, ... }:
    let
      keys = certificates { inherit nodes pkgs; };
      inherit (services nodes) plainClocks resolverAddresses trustedClocks;
      clockAddress = number: "10.9.1.${toString number}";
      clock = ''
        allow all
        local stratum 1
      '';
    in
    {
      boot.kernelModules = [
        "ifb"
        "sch_netem"
      ];

      environment.systemPackages = [ pkgs.iperf3 ];

      networking = {
        firewall.enable = false;
        interfaces.eth1.ipv4.addresses = lib.mkForce (
          [
            {
              address = "10.9.0.1";
              prefixLength = 24;
            }
          ]
          ++ map (address: {
            inherit address;
            prefixLength = 32;
          }) (resolverAddresses ++ lib.genList (index: clockAddress (index + 1)) 4)
        );
        useDHCP = false;
      };

      services = {
        chrony = {
          enable = true;
          enableNTS = false;
          extraConfig = ''
            ${clock}
            ntsservercert ${keys}/server.pem
            ntsserverkey ${keys}/server.key
          '';
          servers = [ ];
        };

        iperf3.enable = true;

        timesyncd.enable = false;

        unbound = {
          enable = true;
          resolveLocalQueries = false;
          settings.server = {
            access-control = "0.0.0.0/0 allow";
            interface = [
              "0.0.0.0@53"
              "0.0.0.0@853"
            ];
            local-data = [
              ''"example. 5 A 10.9.0.1"''
            ]
            ++
              lib.concatMap
                (lib.imap1 (number: name: ''"${name}. 300 A ${clockAddress number}"''))
                [
                  plainClocks
                  trustedClocks
                ];
            local-zone = [ "example. redirect" ];
            module-config = "iterator";
            tls-service-key = "${keys}/server.key";
            tls-service-pem = "${keys}/server.pem";
          };
        };
      };

      systemd.services.impostor = {
        conflicts = [ "chronyd.service" ];
        serviceConfig.ExecStart = "${lib.getExe' pkgs.chrony "chronyd"} -d -f ${pkgs.writeText "impostor.conf" clock}";
      };

      virtualisation = {
        graphics = false;
        restrictNetwork = true;
        vlans = [ 1 ];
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
      "${certificates { inherit nodes pkgs; }}/authority.pem"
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
            iwd = config.networking.wireless.iwd.settings;
            resolved = config.services.resolved.settings.Resolve;
            sysctl = tcpSettings config;
          };
          versions = {
            NixOS = lib.version;
            Linux = config.boot.kernelPackages.kernel.version;
            iwd = config.networking.wireless.iwd.package.version;
          };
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

  extraPythonPackages =
    python:
    map
      (
        name:
        python.toPythonModule (
          hostPkgs.writeTextDir "${python.python.sitePackages}/${name}.py" (
            builtins.readFile (./. + "/${name}.py")
          )
        )
      )
      [
        "cable"
        "radios"
      ];

  testScript = ''
    ${builtins.readFile ./measures.py}
    main(driver, [internet, cable_nixos, cable_monados], [nixos, saving, fast])
  '';
}
