# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  inherit (lib) types;

  path = types.pathWith {
    absolute = true;
    inStore = false;
  };

  subpaths = types.listOf (
    types.addCheck (types.pathWith { absolute = false; }) lib.path.subpath.isValid
  );
in
{
  options.monad.persistence = {
    enable = lib.mkEnableOption "the state that survives a reboot, with `/` empty at every boot and `/etc` read-only";
    root = lib.mkOption {
      type = path;
      readOnly = true;
      default = "/persist";
      description = "Where the persistent file system is mounted, in the initrd. The disk layout mounts it here.";
    };
    directories = lib.mkOption {
      type = types.listOf path;
      default = [ ];
      description = "Directories that survive a reboot, bound from the same path under `monad.persistence.root`, which is `noexec`, `nosuid` and `nodev`: a directory that holds programs needs a file system of its own.";
      example = [ "/var/lib/iwd" ];
    };
    files = lib.mkOption {
      type = types.listOf path;
      default = [ ];
      description = "Files that survive a reboot, bound from the same path under `monad.persistence.root`.";
    };
    users = lib.mkOption {
      type = types.attrsOf (
        types.submodule {
          options = {
            directories = lib.mkOption {
              type = subpaths;
              default = [ ];
              description = "Directories of the home that survive a reboot, relative to it.";
              example = [ "Documents" ];
            };
            private = lib.mkOption {
              type = subpaths;
              default = [ ];
              description = "Directories of the home that survive a reboot as `directories` do, and that only the user opens: their mode is `0700`, set again at every boot.";
              example = [ ".ssh" ];
            };
          };
        }
      );
      default = { };
      description = "By login name, what survives a reboot in the home of each user, bound from the same path under `monad.persistence.root` and owned by the user. The rest of the home is lost at every reboot.";
      example = {
        alice.directories = [ "Documents" ];
      };
    };
  };
}
