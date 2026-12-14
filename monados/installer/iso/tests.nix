# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ nixosSystem, ... }: {
  testStartsFromAUsbStick = {
    expr =
      (nixosSystem {
        modules = [
          ./.
          {
            _file = toString ./tests.nix;
            nixpkgs.hostPlatform = "x86_64-linux";
          }
        ];
      }).config.system.build.image.usbBootable;
    expected = true;
  };
}
