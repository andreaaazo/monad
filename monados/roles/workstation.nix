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

  inherit (config.monad.host) user;

  person = config.monad.people.${user};
in
{
  options.monad.host = lib.mkOption {
    type = lib.types.submodule {
      options.role = lib.mkOption {
        type = lib.types.attrTag {
          workstation = lib.mkOption {
            description = "Workstation. Every setting but `audio`, `bluetooth`, `desktop`, `keyboard` and `wifi` shapes the disks at install: changing one later needs a reinstall. Of the files its person keeps in the home, only those in `~/.ssh` survive a reboot. The built-in camera of a laptop on Intel's IPU6, as in many from Tiger Lake to Meteor Lake, may not work: monadOS does not set it up.";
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
      desktop = {
        enable = true;
        compositor = cfg.desktop;
      };
      disks = {
        inherit (cfg.disks) main bulk;
        inherit (cfg) hibernation battery;
      };
      firmware.enable = true;
      folder.enable = true;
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
      network = {
        clients = "anywhere";
        inherit (cfg) wifi;
      };
      nix = {
        folder = true;
        leftovers = true;
        part.fields = null;
      };
      persistence.users = lib.mkIf config.monad.users.enable {
        ${user}.private = [ ".ssh" ];
      };
      power = {
        enable = true;
        inherit (cfg) battery;
      };
    };
  };
}
