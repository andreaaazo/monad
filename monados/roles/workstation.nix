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

  inherit (options.monad.users) name;

  person = config.monad.people.${cfg.user};
in
{
  options.monad.host = lib.mkOption {
    type = lib.types.submodule {
      options.role = lib.mkOption {
        type = lib.types.attrTag {
          workstation = lib.mkOption {
            description = "Workstation. Every setting but `audio`, `bluetooth`, `desktop`, `keyboard`, `repository`, `user` and `wifi` shapes the disks at install: changing one later needs a reinstall.";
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
                keyboard.layout = lib.mkOption {
                  inherit (options.monad.keyboard.layout) type description;
                };
                repository = lib.mkOption {
                  inherit (options.monad.nix.origin) type description;
                };
                user = lib.mkOption {
                  type =
                    lib.types.addCheck name.type (person: config.monad.people ? ${person})
                    // {
                      description = "name of a folder of people/, a ${name.type.description}";
                    };
                  description = "Person who uses the machine, by the name of their folder in `people/`, which is their login name. Before the first install, change it by renaming the folder too. An installed machine refuses to switch to another name, with which nobody could log in.";
                };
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
        git = { inherit (person.git) author email; };
        inherit (person) keyboards;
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
