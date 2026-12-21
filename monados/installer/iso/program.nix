# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  installer,
  lib,
  pkgs,
  reference,
  repository,
  revision,
  ...
}:
let
  schema = import ../program/schema.nix { inherit lib; };
in
{
  environment = {
    etc."installer.json".text = builtins.toJSON {
      inherit repository revision;
      folders = {
        keyboardLayout = "${pkgs.xkeyboard_config}/share/X11/xkb/symbols";
        timeZone = "${pkgs.tzdata}/share/zoneinfo";
      };
      nixpkgs = toString pkgs.path;
      origin = "https://github.com/andreaaazo/monad.git";
      release = lib.trivial.release;
      schema = schema reference.options.monad.host.type;
    };
    systemPackages = [
      installer
      pkgs.age
      pkgs.gnupg
      pkgs.mkpasswd
      pkgs.nixfmt
      pkgs.nixos-facter
      pkgs.sbctl
    ];
  };

  services.getty.helpLine = lib.mkForce ''
    To install this machine: installer install <name of the host>
    To prepare its files only: installer prepare <name of the host>
  '';
}
