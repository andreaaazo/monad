# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.monad.home;

  inherit (config.monad) desktop keyboard users;

  hyprland = config.programs.hyprland.package;

  layouts = [ keyboard.layout ] ++ lib.attrValues cfg.keyboards;
in
{
  config =
    lib.mkIf
      (
        cfg.enable && users.enable && desktop.enable && desktop.compositor == "hyprland"
      )
      {
        assertions = [
          {
            assertion = keyboard.enable;
            message = "monad.home gives the desktop the layout of the machine: enable monad.keyboard.";
          }
        ]
        ++ map (name: {
          assertion = builtins.match "[^A-Z ,\n]+" name != null;
          message = "monad.home.keyboards, the list of the person: Hyprland never gives a keyboard the name \"${name}\": it has no capital letter, and a hyphen for each space and comma. Copy the name that hyprctl devices lists.";
        }) (lib.attrNames cfg.keyboards);

        home-manager.users.${users.name} =
          { config, ... }:
          let
            files = config.xdg.configFile;
          in
          {
            home.checks = [
              (pkgs.runCommandLocal "hyprland-settings" { } ''
                for layout in ${lib.escapeShellArgs (lib.unique layouts)}; do
                  if ! ${lib.getExe pkgs.libxkbcommon} compile-keymap --test --layout "$layout"; then
                    echo "XKB has no layout $layout: correct it in the keyboards of the person, in people/, or in keyboard.layout of the host." >&2
                    exit 1
                  fi
                done

                export HOME=$PWD XDG_CONFIG_HOME=$PWD XDG_RUNTIME_DIR=$PWD
                mkdir hypr
                ln -s ${files."hypr/example.lua".source} hypr/example.lua
                ln -s ${files."hypr/hyprland.lua".source} hypr/hyprland.lua
                ${lib.getExe hyprland} --verify-config --config "$PWD/hypr/hyprland.lua"
                touch "$out"
              '')
            ];

            programs.bash.profileExtra = ''
              if [[ -z $WAYLAND_DISPLAY && $(${lib.getExe' pkgs.coreutils "tty"}) == /dev/tty1 ]]; then
                exec ${lib.getExe hyprland}
              fi
            '';

            wayland.windowManager.hyprland = {
              enable = true;
              configType = "lua";
              extraLuaFiles.example = "${hyprland}/share/hypr/hyprland.lua";
              package = null;
              portalPackage = null;
              settings = {
                config = {
                  ecosystem.no_update_news = true;
                  input.kb_layout = keyboard.layout;
                  misc.disable_watchdog_warning = true;
                };
                device = lib.mapAttrsToList (name: kb_layout: {
                  inherit kb_layout name;
                }) cfg.keyboards;
              };
              systemd.enable = false;
            };
          };
      };
}
