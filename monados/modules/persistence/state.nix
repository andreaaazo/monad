# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.persistence;

  unbindable = lib.filter (
    bound:
    lib.any (parent: lib.hasPrefix "${parent}/" "${bound}/") [
      "/etc"
      "/nix"
      cfg.root
    ]
  ) (cfg.directories ++ cfg.files);
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = unbindable == [ ];
        message = "monad.persistence cannot bind ${lib.concatStringsSep ", " unbindable}: /etc is read-only, so a mount point cannot be created there, and /nix and ${cfg.root} already survive a reboot.";
      }
    ];

    fileSystems.${cfg.root} = {
      fsType = lib.mkOptionDefault (
        throw "monad.persistence keeps the state in ${cfg.root}, where no file system is mounted: mount one there."
      );
      neededForBoot = true;
    };

    monad.persistence = {
      directories = [
        "/var/lib/nixos"
        "/var/lib/systemd"
        "/var/log"
      ];
    };

    environment.persistence.${cfg.root} = {
      hideMounts = true;
      inherit (cfg) directories files;
      users = lib.mapAttrs (_: user: {
        directories = user.directories ++ user.private;
      }) cfg.users;
    };
  };
}
