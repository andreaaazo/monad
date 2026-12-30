# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  nix = {
    channel.enable = false;
    settings = {
      experimental-features = [
        "flakes"
        "nix-command"
      ];
      flake-registry = "";
    };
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
}
