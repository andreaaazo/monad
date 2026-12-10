# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  virtualisation.vmVariant = {
    virtualisation = {
      memorySize = 4096;
      cores = 4;
      diskImage = null; # root on tmpfs: every boot starts clean
    };

    # Log straight in, no password stored anywhere.
    services.getty.autologinUser = "root";
  };
}
