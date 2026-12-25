# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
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

  inherit (reference.config) disko fileSystems monad;

  inherit (disko.devices.disk.main.content.partitions) system;

  mount = path: {
    inherit (fileSystems.${path}) device;
    inherit path;
    options = lib.concatStringsSep "," fileSystems.${path}.options;
  };
in
{
  environment = {
    etc."installer.md".source = ../README.md;
    etc."installer.json".text = builtins.toJSON {
      inherit (config.console) keyMap;
      inherit repository revision;
      installed = {
        inherit (monad.boot) keys;
        inherit (system) label;
        inherit (system.content) name;
        mounts = map mount [
          "/nix"
          monad.persistence.root
        ];
      };
      microsoftKek = import ./microsoft-kek.nix { inherit pkgs; };
      folders = {
        layout = "${pkgs.xkeyboard_config}/share/X11/xkb/symbols";
        timeZone = "${pkgs.tzdata}/share/zoneinfo";
      };
      nixpkgs = toString pkgs.path;
      person = schema reference.options.monad.people.type.nestedTypes.elemType;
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
    To add its keys to the firmware, once installed: installer enroll <name of the host>
    To repair a machine that does not start: less /etc/installer.md
  '';
}
