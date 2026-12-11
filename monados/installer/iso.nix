# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, modulesPath, ... }: {
  imports = [
    (modulesPath + "/installer/cd-dvd/iso-image.nix")
    (modulesPath + "/profiles/minimal.nix")
    (modulesPath + "/profiles/perlless.nix")
  ];

  isoImage = {
    edition = "monados";
    makeBiosBootable = false;
    makeEfiBootable = true;
    makeUsbBootable = true;
  };

  nixpkgs.flake = {
    setFlakeRegistry = false;
    setNixPath = false;
  };

  system.tools = {
    nixos-build-vms.enable = false;
    nixos-option.enable = false;
    nixos-rebuild.enable = false;
  };

  services.getty.autologinUser = "root";
  users.users.root.initialHashedPassword = "";

  system.stateVersion = lib.trivial.release;
}
