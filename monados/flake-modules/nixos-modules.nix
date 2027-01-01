# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  copyOn,
  inputs,
  ...
}:
{
  flake.nixosModules = {
    slices.imports = [
      inputs.disko.nixosModules.disko
      inputs.home-manager.nixosModules.home-manager
      inputs.impermanence.nixosModules.impermanence
      inputs.sops-nix.nixosModules.sops
      ../modules
      (
        {
          config,
          lib,
          pkgs,
          ...
        }:
        {
          _file = toString ./nixos-modules.nix;
          _module.args.lighter = import ../modules/lighter.nix { inherit lib pkgs; };
          monad.folder.copy = copyOn pkgs config.nix.package;
        }
      )
    ];

    default.imports = [
      config.flake.nixosModules.slices
      ../contracts/host
      ../contracts/person
      ../core
      ../roles
      {
        _file = toString ./nixos-modules.nix;
        monad.nix.nixpkgs = { inherit (inputs.nixpkgs) narHash rev; };
      }
    ];
  };
}
