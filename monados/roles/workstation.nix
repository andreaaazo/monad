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
            description = "Workstation. Every setting but `audio`, `bluetooth`, `desktop`, `git`, `keyboard`, `repository`, `user` and `wifi` shapes the disks at install: changing one later needs a reinstall.";
            type = lib.types.submodule {
              options = {
                audio = lib.mkOption { inherit (options.monad.audio.mode) type description; };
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
                bluetooth = lib.mkOption {
                  inherit (options.monad.bluetooth.mode) type description;
                };
                desktop = lib.mkOption {
                  inherit (options.monad.desktop.compositor) type description;
                };
                git = {
                  author = lib.mkOption {
                    inherit (options.monad.home.git.author) type description;
                  };
                  email = lib.mkOption {
                    inherit (options.monad.home.git.email) type description;
                  };
                };
                keyboard = {
                  byName = lib.mkOption {
                    inherit (options.monad.home.keyboards) type description;
                  };
                  detection = lib.mkOption {
                    inherit (options.monad.home.keyboardDetection) type description;
                  };
                  layout = lib.mkOption {
                    inherit (options.monad.keyboard.layout) type description;
                  };
                };
                repository = lib.mkOption {
                  inherit (options.monad.nix.origin) type description;
                };
                user = lib.mkOption { inherit (options.monad.users.name) type description; };
                wifi = lib.mkOption { inherit (options.monad.network.wifi) type description; };
              };
            };
          };
        };
      };
    };
  };

  config = lib.mkIf (cfg != null) {
    monad = {
      audio = {
        enable = true;
        mode = cfg.audio;
      };
      bluetooth = {
        enable = true;
        mode = cfg.bluetooth;
      };
      boot.enable = true;
      desktop = {
        enable = true;
        compositor = cfg.desktop;
      };
      disks = {
        enable = true;
        inherit (cfg.disks) main bulk;
        inherit (cfg) hibernation battery;
      };
      firmware.enable = true;
      graphics = {
        enable = true;
        inherit (cfg) battery;
      };
      home = {
        enable = true;
        git = { inherit (cfg.git) author email; };
        keyboardDetection = cfg.keyboard.detection;
        keyboards = cfg.keyboard.byName;
      };
      keyboard = {
        enable = true;
        inherit (cfg.keyboard) layout;
      };
      memory.enable = true;
      network = {
        enable = true;
        inherit (cfg) wifi;
      };
      nix = {
        enable = true;
        origin = cfg.repository;
      };
      persistence.enable = true;
      power = {
        enable = true;
        inherit (cfg) battery;
      };
      secrets = {
        enable = true;
        inherit (config.monad.host) recipient;
      };
      users = {
        enable = true;
        name = cfg.user;
      };
    };
  };
}
