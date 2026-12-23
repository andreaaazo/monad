# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  example,
  lib,
  machine,
  workstation,
  ...
}:
let
  inherit (lib.types)
    anything
    lazyAttrsOf
    listOf
    nullOr
    ;

  makesTheFileTypes =
    nixos:
    (machine { settings.xdg.mime.enable = lib.mkForce nixos; })
    .config.home-manager.users.alice.xdg.mime.enable;

  homeOf =
    settings:
    (machine {
      host = workstation {
        keyboard = {
          detection = true;
          layout = "ch";
        };
      };
      inherit settings;
    }).config.home-manager.users.alice;

  hyprlandSettings =
    settings: (homeOf settings).xdg.configFile."hypr/hyprland.lua".text;

  hyprlandSettingsWith =
    detection:
    (machine {
      host = workstation {
        keyboard = {
          inherit detection;
          layout = "ch";
        };
      };
      settings.monad.home.keyboards = lib.mkForce { "keychron-k3-keyboard" = "de"; };
    }).config.home-manager.users.alice.wayland.windowManager.hyprland.settings;

  refusesTheName = name: {
    expr = evaluate { settings.monad.home.keyboards.${name} = "ch"; };
    expectedError.msg = "never gives a keyboard the name \"${name}\"";
  };

  fixtureFile = toString ./tests.nix;

  fixture = {
    monad = {
      desktop = {
        enable = true;
        compositor = "hyprland";
      };
      keyboard = {
        enable = true;
        layout = "ch";
      };
      persistence = { };
      users = {
        enable = true;
        name = "alice";
      };
    };
    system.stateVersion = "26.11";
    xdg.mime.enable = true;
  };

  otherSlices =
    removeAttrs
      (lib.evalModules {
        modules = [
          ../.
          { _module.check = false; }
        ];
      }).options.monad
      [
        "home"
        "keyboard"
      ];

  declare = lib.mapAttrs (_: _: lib.mkOption { type = anything; });

  setByTheHome =
    options:
    lib.attrNames (
      lib.filterAttrs (
        _: option: lib.any (file: file != fixtureFile) option.files
      ) options
    );

  setsAlone =
    enable:
    let
      inherit
        (lib.evalModules {
          modules = [
            ./.
            ../keyboard/options.nix
            {
              _file = fixtureFile;
              options = declare (removeAttrs fixture [ "monad" ]) // {
                assertions = lib.mkOption {
                  type = listOf anything;
                  default = [ ];
                };
                monad = declare otherSlices;
              };
              config = lib.mkMerge [
                fixture
                {
                  _module.freeformType = lazyAttrsOf (nullOr anything);
                  monad.home = {
                    inherit enable;
                    keyboardDetection = true;
                  };
                }
              ];
            }
          ];
        })
        config
        options
        ;

      undeclared = lib.filterAttrs (_: setting: setting != null) (
        removeAttrs config (lib.attrNames options)
      );
    in
    {
      machine =
        lib.attrNames undeclared
        ++ setByTheHome (
          removeAttrs options [
            "_module"
            "monad"
          ]
        );
      monad =
        setByTheHome (
          removeAttrs options.monad [
            "home"
            "keyboard"
          ]
        )
        ++ map (name: "keyboard.${name}") (setByTheHome options.monad.keyboard);
      persistence = lib.attrNames config.monad.persistence;
    };

  opposite = workstation {
    audio = "fast";
    battery = true;
    bluetooth = "fast";
    disks.bulk = {
      device = "/dev/disk/by-id/ata-example";
      holds = [ "data" ];
      type = "hdd";
    };
    hibernation = true;
    keyboard.detection = true;
    wifi = "fast";
  };

  setsAHomeFromOutside =
    host:
    let
      inherit ((machine { inherit host; }).options) home-manager;

      outside =
        folders:
        lib.filter (
          file: !lib.any (folder: lib.hasPrefix "${toString folder}/" file) folders
        );
    in
    outside [ ./. ] home-manager.users.files
    ++ outside [ ./. ../../flake-modules ] home-manager.sharedModules.files;
in
{
  testNeedsTheUsers = {
    expr = evaluate { settings.monad.users.enable = lib.mkForce false; };
    expectedError.msg = "monad.home sets up the home";
  };

  testLeavesTheFileTypesToNixos = {
    expr = makesTheFileTypes true;
    expected = false;
  };

  testMakesTheFileTypesThatNixosDoesNot = {
    expr = makesTheFileTypes false;
    expected = true;
  };

  testShowsOnlyTheFontOfTheHome = {
    expr =
      let
        inherit ((machine { }).config.home-manager.users.alice) fonts home;
        inherit (fonts.fontconfig) configFile defaultFonts enable;
      in
      {
        inherit defaultFonts enable;
        hidesDejavu =
          configFile.no-dejavu.enable
          &&
            lib.match "/nix/store/[^/]+-dejavu-fonts-minimal-[^/]+/[*]" configFile.no-dejavu.settings.selectfont.rejectfont.glob
            != null;
        installsTheFont = lib.any (
          package: lib.getName package == "nerd-fonts-jetbrains-mono"
        ) home.packages;
      };
    expected = {
      defaultFonts = {
        emoji = [ ];
        monospace = [ "JetBrainsMono Nerd Font" ];
        sansSerif = [ "JetBrainsMono Nerd Font" ];
        serif = [ "JetBrainsMono Nerd Font" ];
      };
      enable = true;
      hidesDejavu = true;
      installsTheFont = true;
    };
  };

  testGivesEachKeyboardItsLayout = {
    expr = hyprlandSettings {
      monad.home.keyboards = lib.mkForce {
        "ite-tech.-inc.-ite-device(8910)" = "us";
        "keychron-k3-keyboard" = "de";
      };
    };
    expected = ''
      -- Generated by Home Manager.
      -- See https://wiki.hypr.land/Configuring/Start/

      -- extraLuaFiles
      local hm_xdg_config_home = os.getenv("XDG_CONFIG_HOME") or "/home/alice/.config"
      package.path = hm_xdg_config_home .. "/hypr/?.lua;" .. hm_xdg_config_home .. "/hypr/?/init.lua;" .. package.path
      require("example")
      -- settings.config
      hl.config({
        ["input"] = {
          ["kb_layout"] = "ch"
        }
      })

      -- settings.device
      hl.device({
        ["kb_layout"] = "us",
        ["name"] = "ite-tech.-inc.-ite-device(8910)"
      })
      hl.device({
        ["kb_layout"] = "de",
        ["name"] = "keychron-k3-keyboard"
      })

    '';
  };

  testRecognizesTheKeyboardsWhereTheHostSaysSo = {
    expr = lib.genAttrs [ "on" "off" ] (
      choice: hyprlandSettingsWith (choice == "on")
    );
    expected = {
      on = {
        config.input.kb_layout = "ch";
        device = [
          {
            kb_layout = "de";
            name = "keychron-k3-keyboard";
          }
        ];
      };
      off = {
        config.input.kb_layout = "ch";
        device = [ ];
      };
    };
  };

  testAsksTheHostWhetherToRecognizeTheKeyboards = {
    expr = evaluate {
      host = example // {
        role.workstation = example.role.workstation // {
          keyboard = removeAttrs example.role.workstation.keyboard [ "detection" ];
        };
      };
    };
    expectedError.msg = "monad.host.role.workstation.keyboard.detection' was accessed but has no value defined";
  };

  testChecksTheSettingsOfHyprlandInTheBuild = {
    expr = map (check: check.name) (homeOf { }).home.checks;
    expected = [ "hyprland-settings" ];
  };

  testSetsNoHyprlandWithoutTheDesktop = {
    expr =
      (homeOf { monad.desktop.enable = lib.mkForce false; })
      .wayland.windowManager.hyprland.enable;
    expected = false;
  };

  testNeedsTheLayoutOfTheMachine = {
    expr = evaluate { settings.monad.keyboard.enable = lib.mkForce false; };
    expectedError.msg = "monad.home gives the desktop the layout of the machine";
  };

  testRefusesAKeyboardLayoutThatCannotBeAName = {
    expr = hyprlandSettings { monad.home.keyboards.keychron-k3 = "ch-de"; };
    expectedError.msg = "monad.home.keyboards.keychron-k3' is not of type";
  };

  testRefusesAKeyboardWithACapitalLetter = refusesTheName "keychron-K3";

  testRefusesAKeyboardWithASpace = refusesTheName "keychron k3";

  testRefusesAKeyboardWithAComma = refusesTheName "keychron,k3";

  testSetsNothingOfTheMachine = {
    expr = setsAlone true;
    expected = {
      machine = [
        "home-manager"
        "assertions"
      ];
      monad = [ "persistence" ];
      persistence = [ "users" ];
    };
  };

  testSetsNothingWhenOff = {
    expr = setsAlone false;
    expected = {
      machine = [ ];
      monad = [ ];
      persistence = [ ];
    };
  };

  testOnlyTheHomeSetsAHome = {
    expr = lib.concatMap setsAHomeFromOutside [
      example
      opposite
    ];
    expected = [ ];
  };
}
