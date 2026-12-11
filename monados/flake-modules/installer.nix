# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ inputs, ... }: {
  perSystem = { system, ... }: {
    packages.iso =
      (inputs.nixpkgs.lib.nixosSystem {
        modules = [
          ../installer
          {
            _file = toString ./installer.nix;
            nixpkgs.hostPlatform = system;
          }
        ];
      }).config.system.build.isoImage;
  };
}
