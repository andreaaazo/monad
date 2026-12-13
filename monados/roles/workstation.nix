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
  cfg = config.monad.host.role.workstation or null;
in
{
  options.monad.host = lib.mkOption {
    type = lib.types.submodule {
      options.role = lib.mkOption {
        type = lib.types.attrTag {
          workstation = lib.mkOption {
            description = "Workstation. Every setting but `user` shapes the disks at install: changing one later needs a reinstall.";
            type = lib.types.submodule {
              options = {
                disks = {
                  main = lib.mkOption { inherit (options.monad.disks.main) type description; };
                  bulk = lib.mkOption { inherit (options.monad.disks.bulk) type description; };
                };
                hibernation = lib.mkOption {
                  inherit (options.monad.disks.hibernation) type description;
                };
                battery = lib.mkOption {
                  inherit (options.monad.disks.battery) type description;
                };
                user = lib.mkOption { inherit (options.monad.users.name) type description; };
              };
            };
          };
        };
      };
    };
  };

  config = lib.mkIf (cfg != null) {
    monad = {
      boot.enable = true;
      disks = {
        enable = true;
        inherit (cfg.disks) main bulk;
        inherit (cfg) hibernation battery;
      };
      network.enable = true;
      persistence.enable = true;
      users = {
        enable = true;
        name = cfg.user;
      };
    };
  };
}
