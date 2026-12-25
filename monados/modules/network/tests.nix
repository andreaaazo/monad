# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  machine,
  onEachRole,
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
in
{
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
      inherit (config.networking.firewall)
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
          allowedTCPPortRanges = [ ];
          allowedTCPPorts = [ ];
          allowedUDPPortRanges = [ ];
          allowedUDPPorts = [ ];
          checkReversePath = "loose";
          enable = true;
          extraInputRules = "";
          interfaces = { };
          trustedInterfaces = [ "lo" ];
        };
      in
      {
        server = closed // {
          allowedTCPPorts = [ 22 ];
        };
        workstation = closed;
      };
  };
}
