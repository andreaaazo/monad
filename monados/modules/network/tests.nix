# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  example,
  lib,
  machine,
  onEachRole,
  serverHost,
  workstation,
  ...
}:
let
  tuning =
    wifi:
    removeAttrs
      (machine { host = workstation { inherit wifi; }; })
      .config.networking.wireless.iwd.settings
      [ "General" ];

  server = serverHost { };

  answers =
    host:
    let
      inherit ((machine { inherit host; }).config) networking systemd;
      inherit (systemd.network) networks;
      wired = networks."99-ethernet-default-dhcp";
    in
    {
      announced = wired.ipv6AcceptRAConfig;
      asked = networking.nftables.tables.clients or null;
      groups = lib.mapAttrs (_: network: network.linkConfig.Group) (
        lib.filterAttrs (_: network: network.linkConfig ? Group) networks
      );
      inherit (wired)
        dhcpV4Config
        dhcpV6Config
        routes
        routingPolicyRules
        ;
    };
in
{
  testFollowsTwoServersThatProveWhoTheyAreWhateverTheDate = {
    expr = onEachRole (
      { services, ... }: {
        inherit (services.chrony)
          enable
          enableNTS
          extraFlags
          servers
          ;
        lines = lib.splitString "\n" (lib.trim services.chrony.extraConfig);
        steps = services.chrony.initstepslew.enabled;
        timesyncd = services.timesyncd.enable;
      }
    );
    expected =
      let
        clock = {
          enable = true;
          enableNTS = true;
          extraFlags = [ ];
          lines = [
            "pool any.time.nl iburst maxdelay 1 maxntsretry 10 maxsources 1 maxunreach 1 nts"
            "pool nts.netnod.se iburst maxdelay 1 maxntsretry 10 maxsources 1 maxunreach 1 nts"
            "pool ptbtime1.ptb.de iburst maxdelay 1 maxntsretry 10 maxsources 1 maxunreach 1 nts"
            "pool time.cloudflare.com iburst maxdelay 1 maxntsretry 10 maxsources 1 maxunreach 1 nts"
            "maxdrift 500"
            "minsources 2"
            "nocerttimecheck 1"
            "nosystemcert"
            "ntstrustedcerts /etc/ssl/certs/ca-certificates.crt"
            "rtcsync"
          ];
          servers = [ ];
          steps = false;
          timesyncd = false;
        };
      in
      {
        cloud = clock;
        server = clock;
        workstation = clock;
      };
  };

  testStepsTheClockOfARunningMachineInTheCloudAlone = {
    expr = onEachRole (config: {
      inherit (config.services.chrony.makestep) enable limit threshold;
    });
    expected =
      let
        atAStart = {
          enable = true;
          limit = 3;
          threshold = 0.1;
        };
      in
      {
        cloud = {
          enable = true;
          limit = -1;
          threshold = 30;
        };
        server = atAStart;
        workstation = atAStart;
      };
  };

  testFindsThreeTimeServersWithNoDnsByIPv4AndByIPv6 = {
    expr = onEachRole (config: config.networking.hosts);
    expected =
      let
        found = {
          "127.0.0.2" = [ "example" ];
          "162.159.200.1" = [ "time.cloudflare.com" ];
          "192.53.103.108" = [ "ptbtime1.ptb.de" ];
          "194.0.5.123" = [ "any.time.nl" ];
          "2001:638:610:be01::108" = [ "ptbtime1.ptb.de" ];
          "2001:678:8::123" = [ "any.time.nl" ];
          "2606:4700:f1::1" = [ "time.cloudflare.com" ];
        };
      in
      {
        cloud = found;
        server = found;
        workstation = found;
      };
  };

  testSendsEveryNameToQuad9OverTls = {
    expr = onEachRole (
      { services, ... }: { inherit (services.resolved) enable settings; }
    );
    expected =
      let
        resolver = {
          enable = true;
          settings.Resolve = {
            DNS = [
              "9.9.9.9#dns.quad9.net"
              "149.112.112.112#dns.quad9.net"
              "2620:fe::fe#dns.quad9.net"
              "2620:fe::9#dns.quad9.net"
            ];
            DNSOverTLS = true;
            DNSSEC = false;
            Domains = [ "~." ];
            LLMNR = false;
            MulticastDNS = false;
          };
        };
      in
      {
        cloud = resolver;
        server = resolver;
        workstation = resolver;
      };
  };

  testLeavesOutTheRegistryOfMachines = {
    expr = onEachRole (
      config:
      lib.unique (
        lib.filter
          (
            name:
            lib.elem name [
              "dbus-org.freedesktop.machine1.service"
              "systemd-journald.socket"
              "systemd-machined.service"
              "systemd-machined.socket"
            ]
          )
          (
            lib.splitString " " config.environment.etc."systemd/system".source.buildCommand
          )
      )
    );
    expected =
      let
        withoutIt = [ "systemd-journald.socket" ];
      in
      {
        cloud = withoutIt;
        server = withoutIt;
        workstation = withoutIt;
      };
  };

  testLeavesTheMemoryOfTheClockToTheKernel = {
    expr = onEachRole (
      config:
      lib.filter (word: !lib.hasPrefix "/" word) (
        lib.splitString " " config.systemd.services.chronyd.serviceConfig.ExecStart
      )
    );
    expected =
      let
        words = [
          "-n"
          "-u"
          "chrony"
          "-f"
        ];
      in
      {
        cloud = words;
        server = words;
        workstation = words;
      };
  };

  testReadsAnAddressFromTheDiskInTheCloudAlone = {
    expr = onEachRole (
      config:
      lib.mapAttrs (_: file: file.source) (
        lib.filterAttrs (
          name: file:
          lib.hasPrefix "systemd/network/" name
          && !lib.hasPrefix builtins.storeDir "${file.source}"
        ) config.environment.etc
      )
    );
    expected = {
      cloud."systemd/network/50-provider.network" =
        "/persist/etc/systemd/network/50-provider.network";
      server = { };
      workstation = { };
    };
  };

  testLetsNoRedirectInOrOutOnAnyRole = {
    expr = onEachRole (
      config:
      let
        inherit (config.networking) nftables;
        table = nftables.tables.redirects;
      in
      {
        inherit (table) enable family;
        content = lib.splitString "\n" (lib.trim table.content);
        loaded = nftables.enable;
      }
    );
    expected =
      let
        refused = {
          content = [
            "chain input {"
            "  type filter hook input priority filter; policy accept;"
            "  icmp type redirect drop"
            "  icmpv6 type nd-redirect drop"
            "}"
            "chain output {"
            "  type filter hook output priority filter; policy accept;"
            "  icmp type redirect drop"
            "  icmpv6 type nd-redirect drop"
            "}"
          ];
          enable = true;
          family = "inet";
          loaded = true;
        };
      in
      {
        cloud = refused;
        server = refused;
        workstation = refused;
      };
  };

  testAnswersOnlyTheWire = {
    expr =
      let
        found = answers server;
      in
      found
      // {
        asked = {
          inherit (found.asked) family;
          content = lib.splitString "\n" (lib.trim found.asked.content);
        };
      };
    expected = {
      announced = {
        Token = "prefixstable";
        UseGateway = false;
        UseRedirect = false;
        UseRoutePrefix = false;
      };
      asked = {
        content = [
          "chain input {"
          "  type filter hook input priority filter - 1; policy accept;"
          "  iifname \"lo\" accept"
          "  ct state != new accept"
          "  iifgroup != 1 drop"
          "  meta mark set 1 fib saddr . mark oif missing drop"
          "}"
        ];
        family = "inet";
      };
      dhcpV4Config = {
        RoutesToDNS = false;
        RoutesToNTP = false;
        SendHostname = false;
        UseGateway = false;
        UseRoutes = false;
      };
      dhcpV6Config.SendHostname = false;
      groups."99-ethernet-default-dhcp" = 1;
      routes = [
        {
          Gateway = "_dhcp4";
          Table = 100;
        }
        {
          Gateway = "_ipv6ra";
          Table = 100;
        }
      ];
      routingPolicyRules = [
        {
          Family = "both";
          FirewallMark = 1;
          InvertRule = true;
          Priority = 32767;
          Table = 100;
        }
      ];
    };
  };

  testAnswersAnywhere = {
    expr = answers example;
    expected = {
      announced.Token = "prefixstable";
      asked = null;
      dhcpV4Config.SendHostname = false;
      dhcpV6Config.SendHostname = false;
      groups = { };
      routes = [ ];
      routingPolicyRules = [ ];
    };
  };

  testShowsSitesAnAddressThatDiesOnAWorkstationAlone = {
    expr = onEachRole (
      config:
      lib.mapAttrs (
        _: network:
        network.networkConfig // { Token = network.ipv6AcceptRAConfig.Token or null; }
      ) config.systemd.network.networks
    );
    expected =
      let
        stays = {
          "99-ethernet-default-dhcp" = {
            DHCP = "yes";
            IPv6PrivacyExtensions = false;
            Token = "prefixstable";
          };
          "99-wireless-client-dhcp" = {
            DHCP = "yes";
            IPv6PrivacyExtensions = "kernel";
            Token = null;
          };
        };
      in
      {
        cloud = stays;
        server = stays;
        workstation = {
          "99-ethernet-default-dhcp" = {
            DHCP = "yes";
            IPv6PrivacyExtensions = true;
            Token = "prefixstable";
          };
          "99-wireless-client-dhcp" = {
            DHCP = "yes";
            IPv6LinkLocalAddressGenerationMode = "random";
            IPv6PrivacyExtensions = true;
            Token = "prefixstable";
          };
        };
      };
  };

  testKeepsTheWifiToAWorkstation = {
    expr = onEachRole (config: {
      inherit (config.networking.wireless.iwd) enable;
      kept = lib.elem "/var/lib/iwd" config.monad.persistence.directories;
    });
    expected =
      let
        off = {
          enable = false;
          kept = false;
        };
      in
      {
        cloud = off;
        server = off;
        workstation = {
          enable = true;
          kept = true;
        };
      };
  };

  testTurnsTheWifiOffWhenOnlyTheWireAnswers = {
    expr =
      (machine { settings.monad.network.clients = lib.mkForce "wired"; })
      .config.networking.wireless.iwd.enable;
    expected = false;
  };

  testKeepsTheWifiAwakeAndSearchingWhenFast = {
    expr = tuning "fast";
    expected = {
      DriverQuirks.PowerSaveDisable = "*";
      Scan.MaximumPeriodicScanInterval = 60;
    };
  };

  testLeavesTheWifiToItsDefaultsWhenSaving = {
    expr = tuning "saving";
    expected = { };
  };

  testOpensNoPortButTheOneOfSshOnAServer = {
    expr = onEachRole (config: {
      inherit (config.networking) enableIPv6;
      inherit (config.networking.firewall)
        allowPing
        allowedTCPPortRanges
        allowedTCPPorts
        allowedUDPPortRanges
        allowedUDPPorts
        checkReversePath
        enable
        extraInputRules
        interfaces
        trustedInterfaces
        ;
    });
    expected =
      let
        closed = {
          allowPing = true;
          allowedTCPPortRanges = [ ];
          allowedTCPPorts = [ ];
          allowedUDPPortRanges = [ ];
          allowedUDPPorts = [ ];
          checkReversePath = "loose";
          enable = true;
          enableIPv6 = true;
          extraInputRules = "";
          interfaces = { };
          trustedInterfaces = [ "lo" ];
        };
      in
      {
        cloud = closed // {
          allowedTCPPorts = [ 22 ];
        };
        server = closed // {
          allowedTCPPorts = [ 22 ];
        };
        workstation = closed // {
          extraInputRules = "ip6 saddr fe80::/10 udp dport @monad-folder-door udp length 100 @th,64,32 0x02000000 socket wildcard 1 accept";
        };
      };
  };
}
