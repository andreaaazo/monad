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
            description = "Workstation. Its settings shape the disks at install: changing one later needs a reinstall.";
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
              };
            };
          };
        };
      };
    };
  };

  config = lib.mkIf (cfg != null) {
    monad.disks = {
      enable = true;
      inherit (cfg.disks) main bulk;
      inherit (cfg) hibernation battery;
    };
  };
}
