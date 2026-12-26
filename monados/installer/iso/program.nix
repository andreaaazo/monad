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
  schema,
  ...
}:
let
  inherit (reference.config) disko fileSystems monad;

  inherit (disko.devices.disk.main.content.partitions) system;

  mount = path: {
    inherit (fileSystems.${path}) device;
    inherit path;
    options = lib.concatStringsSep "," fileSystems.${path}.options;
  };
in
{
  _module.args.schema = lib.mkDefault (
    import ../program/schema.nix { inherit lib; }
  );

  environment = {
    etc."installer.json".text = builtins.toJSON {
      inherit (config.console) keyMap;
      inherit repository revision;
      installed = {
        inherit (monad.boot) keys;
        inherit (system) device;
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
      volume = config.isoImage.volumeID;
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
  '';
}
