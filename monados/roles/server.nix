# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  ...
}:
let
  cfg = config.monad.host.role.server or null;

  person = config.monad.people.${cfg.user};
in
{
  options.monad.host = lib.mkOption {
    type = lib.types.submodule {
      options.role = lib.mkOption {
        type = lib.types.attrTag {
          server = lib.mkOption {
            description = "Server at home, whole with these settings alone, whatever its hardware. A service is a slice of `modules/`, which this role turns on in `roles/server.nix`; its data go in `monad.disks.data`. The example to copy is `hosts/r2d2/host.nix`, without its `placeholder`.";
            type = lib.types.submodule {
              options = {
                disks = lib.mkOption { inherit (options.monad.disks.server) type description; };
                repository = lib.mkOption {
                  inherit (options.monad.nix.origin) type description;
                };
                user = import ./user.nix { inherit config lib options; };
              };
            };
          };
        };
      };
    };
  };

  config = lib.mkIf (cfg != null) {
    monad = {
      awake.enable = true;
      boot = {
        enable = true;
        server = {
          menu = 2;
          partitions = config.monad.disks.startPartitions;
        };
      };
      disks = {
        enable = true;
        server = cfg.disks;
      };
      firmware.enable = true;
      journal.enable = true;
      memory.enable = true;
      network = {
        enable = true;
        clients = "wired";
      };
      nix = {
        enable = true;
        origin = cfg.repository;
      };
      persistence.enable = true;
      power.server.enable = true;
      secrets = {
        enable = true;
        inherit (config.monad.host) recipient;
      };
      ssh = {
        enable = true;
        keys = person.sshKeys;
      };
      users = {
        enable = true;
        name = cfg.user;
      };
    };
  };
}
