# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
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
        etc."versions.json".text = builtins.toJSON {
          NixOS = lib.version;
          Linux = config.boot.kernelPackages.kernel.version;
          iwd = config.networking.wireless.iwd.package.version;
        };
        systemPackages = [ pkgs.iw ];
      };

      networking.wireless.iwd.settings.DriverQuirks.DefaultInterface =
        "mac80211_hwsim";

      systemd.services = {
        access-point = inNetwork "${lib.getExe pkgs.hostapd} ${pkgs.writeText "access-point.conf" ''
          interface=wlan1
          driver=nl80211
          ssid=home
          hw_mode=g
          channel=1
          ieee80211n=1
          wmm_enabled=1
          wpa=2
          wpa_key_mgmt=SAE
          rsn_pairwise=CCMP
          ieee80211w=2
          sae_password=correct-horse
        ''}";

        dhcp = inNetwork "${lib.getExe pkgs.dnsmasq} --conf-file=${pkgs.writeText "dhcp.conf" ''
          bind-dynamic
          dhcp-range=10.1.0.10,10.1.0.99
          dhcp-range=fd01::10,fd01::99,64
          dhcp-rapid-commit
          enable-ra
          interface=wlan1
          keep-in-foreground
          leasefile-ro
          log-dhcp
          log-facility=-
          port=0
          user=root
        ''}";

        iwd.wantedBy = lib.mkForce [ ];

        searches.serviceConfig = {
          ExecStart = "${lib.getExe pkgs.iw} event -t";
          StandardOutput = "file:/tmp/searches";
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
      inherit wifi;
    };
  };
in
{
  name = "wifi";

  globalTimeout = 40 * 60;

  qemu.forceAccel = true;

  nodes = {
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

  testScript = ''
    ${builtins.readFile ./measures.py}
    main(driver, [nixos, saving, fast])
  '';
}
