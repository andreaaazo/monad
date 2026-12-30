# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  services.resolved.settings.Resolve.FallbackDNS = [
    "9.9.9.9"
    "2620:fe::fe"
  ];

  systemd = {
    additionalUpstreamSystemUnits = [ "systemd-network-generator.service" ];
    services.systemd-network-generator.wantedBy = [ "sysinit.target" ];
  };
}
