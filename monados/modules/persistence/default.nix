# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  inherit (lib) types;

  cfg = config.monad.persistence;

  path = types.pathWith {
    absolute = true;
    inStore = false;
  };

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
  imports = [
    ./etc.nix
    ./home.nix
    ./state.nix
  ];

  options.monad.persistence = {
    enable = lib.mkEnableOption "the state that survives a reboot, with `/` on a tmpfs and `/etc` read-only";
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
          options.directories = lib.mkOption {
            type = types.listOf (
              types.addCheck (types.pathWith { absolute = false; }) lib.path.subpath.isValid
            );
            default = [ ];
            description = "Directories of the home that survive a reboot, relative to it.";
            example = [ "Documents" ];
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

  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = !config.networking.resolvconf.enable;
        message = "monad.persistence makes /etc read-only, where resolvconf writes resolv.conf: use systemd-resolved.";
      }
      {
        assertion = config.time.timeZone != null;
        message = "monad.persistence makes /etc read-only, where timedated writes localtime: set time.timeZone.";
      }
      {
        assertion = !config.users.mutableUsers;
        message = "monad.persistence makes /etc read-only, where passwd and the other shadow tools create their lock files: set users.mutableUsers to false.";
      }
      {
        assertion = unbindable == [ ];
        message = "monad.persistence cannot bind ${lib.concatStringsSep ", " unbindable}: /etc is read-only, so a mount point cannot be created there, and /nix and ${cfg.root} already survive a reboot.";
      }
    ];
  };
}
