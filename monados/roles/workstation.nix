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
            description = "Workstation machine.";
            type = lib.types.submodule {
              options = {
                disks = {
                  main = lib.mkOption { inherit (options.monad.disks.main) type description; };
                  bulk = lib.mkOption { inherit (options.monad.disks.bulk) type description; };
                };
                hibernation = lib.mkOption {
                  type = lib.types.bool;
                  description = "Whether the workstation can hibernate, to a swap file as large as the RAM. It shapes the disk at install, so changing it later needs a reinstall.";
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
