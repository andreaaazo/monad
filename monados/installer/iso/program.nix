# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  choices,
  config,
  data,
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

  questions = import ../program/questions.nix {
    inherit lib pkgs schema;
    inherit (reference) options;
    nixpkgs = toString pkgs.path;
  };

  code =
    "path:${repository}?dir=monados"
    + lib.optionalString (revision != null) "&rev=${revision}";

  mount = path: {
    inherit (fileSystems.${path}) device;
    inherit path;
    options = lib.concatStringsSep "," fileSystems.${path}.options;
  };
in
{
  _module.args.schema = import ../program/schema.nix {
    inherit lib;
    elsewhere = [ "cloud" ];
  };

  environment = {
    etc."installer.md".source = ../README.md;
    etc."installer.json".text = builtins.toJSON (
      questions
      // {
        inherit (config.console) keyMap;
        inherit (monad.disks) arrays;
        inherit choices code data;
        revision = lib.defaultTo "" revision;
        installed = {
          inherit (monad.boot) keys;
          inherit (monad.nix) repository;
          inherit (system) label;
          inherit (system.content) name;
          mounts = map mount [
            "/nix"
            monad.persistence.root
            monad.nix.repository
          ];
        };
        microsoftKek = import ./microsoft-kek.nix { inherit pkgs; };
        volume = config.isoImage.volumeID;
      }
    );
    systemPackages = [
      installer
      installer.age
      pkgs.gnupg
      pkgs.mkpasswd
      pkgs.nixfmt
      pkgs.nixos-facter
      pkgs.sbctl
    ];
  };

  services.getty.helpLine = lib.mkForce ''
    This USB stick types as a "${config.console.keyMap}" keyboard. For yours: loadkeys it, or de, fr, es

    To install this machine: installer install <name of the host>
    To prepare its files only: installer prepare <name of the host>
    To add its keys to the firmware, once installed: installer enroll <name of the host>
    To repair a machine that does not start: less /etc/installer.md
    To let a new SSH key in, or mend a server that does not start: installer repair <its name>
    To read the files of a server that does not start: installer open

    If an installation was cut short, as by a power cut, take this USB stick out and start the
    machine. If the new monadOS starts, it is whole. If the system from before starts, its disks
    were not erased yet: an old server then asks for its old recovery passphrase. If nothing
    starts, what the disks held is lost. To install, start from this USB stick again and run the
    same command: it begins from the first question.

    On a PC that starts by BIOS, first put its disks before any USB stick in its start order. If
    nothing starts then, run first: installer repair <its name>, which erases nothing.
  '';
}
