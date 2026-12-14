# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  networking = {
    hostName = "installer";
    nftables.enable = true;
    useNetworkd = true;
  };
}
