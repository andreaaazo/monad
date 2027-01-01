# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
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
      host = workstation { keyboard.layout = "ch"; };
      inherit settings;
    }).config.home-manager.users.alice;

  hyprlandSettings =
    settings: (homeOf settings).xdg.configFile."hypr/hyprland.lua".text;

  hyprlandSettingsWith =
    keyboards:
    (machine {
      host = workstation { keyboard.layout = "ch"; };
      person = alice // {
        inherit keyboards;
      };
    }).config.home-manager.users.alice.wayland.windowManager.hyprland.settings;

  refusesInGit = setting: value: {
    expr = evaluate {
      person = lib.recursiveUpdate alice { git.${setting} = value; };
    };
    expectedError.msg = "monad.people.alice.git.${setting}' is not of type";
  };

  takes =
    setting: values:
    lib.filter (machine { }).options.monad.home.git.${setting}.type.check values;

  accepts = setting: values: {
    expr = takes setting values;
    expected = values;
  };

  refuses = setting: values: {
    expr = takes setting values;
    expected = [ ];
  };

  needs = setting: person: {
    expr = (machine { inherit person; }).config.system.build.toplevel.drvPath;
    expectedError.msg = "monad.people.alice.${setting}' was accessed but has no value defined";
  };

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
                    git = {
                      author = "Alice Rossi";
                      email = "alice@example.org";
                    };
                    keyboards = { };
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
    wifi = "fast";
  };

  setsAHomeFromOutside =
    settings:
    let
      inherit ((machine settings).options) home-manager;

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

  testLeavesTheCompilerOfShadersOutOfKitty = {
    expr =
      let
        inherit ((homeOf { }).programs.kitty) enable package;
      in
      {
        inherit enable;
        leftOut = lib.filter (name: lib.hasInfix "-${name}-" package.buildCommand) [
          "imagemagick"
          "shader-slang"
        ];
      };
    expected = {
      enable = true;
      leftOut = [ "shader-slang" ];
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
        ["ecosystem"] = {
          ["no_update_news"] = true
        },
        ["input"] = {
          ["kb_layout"] = "ch"
        },
        ["misc"] = {
          ["disable_watchdog_warning"] = true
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

  testGivesALayoutOnlyToTheKeyboardsThatThePersonLists = {
    expr = lib.mapAttrs (_: hyprlandSettingsWith) {
      full."keychron-k3-keyboard" = "de";
      empty = { };
    };
    expected = {
      full = {
        config = {
          ecosystem.no_update_news = true;
          input.kb_layout = "ch";
          misc.disable_watchdog_warning = true;
        };
        device = [
          {
            kb_layout = "de";
            name = "keychron-k3-keyboard";
          }
        ];
      };
      empty = {
        config = {
          ecosystem.no_update_news = true;
          input.kb_layout = "ch";
          misc.disable_watchdog_warning = true;
        };
        device = [ ];
      };
    };
  };

  testAsksThePersonForTheirKeyboards = needs "keyboards" { inherit (alice) git; };

  testAsksThePersonForTheAuthorOfTheCommits = needs "git.author" {
    inherit (alice) keyboards;
    git = { inherit (alice.git) email; };
  };

  testAsksThePersonForTheEmailOfTheCommits = needs "git.email" {
    inherit (alice) keyboards;
    git = { inherit (alice.git) author; };
  };

  testGivesThePersonTheGitThatTheStepsType = {
    expr =
      lib.any (package: lib.getName package == "git-minimal")
        (homeOf { }).home.packages;
    expected = true;
  };

  testSignsTheCommitsAsThePersonSays = {
    expr = (homeOf { }).xdg.configFile."git/config".text;
    expected = ''
      [user]
      ''\temail = "alice@example.org"
      ''\tname = "Alice Rossi"
    '';
  };

  testTakesANameInAnyLanguage = accepts "author" [
    "Alice"
    "Zoë Łącka 王"
  ];

  testRefusesAnAuthorThatCannotBe = refuses "author" [
    ""
    " "
    "Alice "
    "Alice  Rossi"
    "Alice\nRossi"
    "Alice <alice@example.org>"
    (builtins.fromJSON ''"Alice\u001b[D"'')
  ];

  testTakesTheEmailThatHidesTheRealOne = accepts "email" [
    "1234567+alice@users.noreply.github.com"
  ];

  testRefusesAnEmailThatCannotBe = refuses "email" [
    ""
    "alice"
    "alice@"
    "@example.org"
    "alice@example@org"
    "alice @example.org"
    "<alice@example.org>"
    (builtins.fromJSON ''"alice@example.org\u001b[D"'')
  ];

  testNamesTheAuthorThatThePersonGetsWrong = refusesInGit "author" "";

  testNamesTheEmailThatThePersonGetsWrong = refusesInGit "email" "alice";

  testChecksTheSettingsOfHyprlandInTheBuild = {
    expr = map (check: check.name) (homeOf { }).home.checks;
    expected = [ "hyprland-settings" ];
  };

  testChecksEachLayoutInTheBuild = {
    expr = map (
      check:
      map (text: lib.hasInfix text check.buildCommand) [
        "for layout in ch de; do"
        "XKB has no layout $layout: correct it in the keyboards of the person, in people/, or in keyboard.layout of the host."
      ]
    ) (homeOf { monad.home.keyboards.keychron-k3-keyboard = "de"; }).home.checks;
    expected = [
      [
        true
        true
      ]
    ];
  };

  testSetsNoHyprlandWithoutTheDesktop = {
    expr =
      let
        home = homeOf { monad.desktop.enable = lib.mkForce false; };
      in
      {
        hyprland = home.wayland.windowManager.hyprland.enable;
        login = home.programs.bash.profileExtra;
      };
    expected = {
      hyprland = false;
      login = "";
    };
  };

  testMakesTheLoginOfTheFirstConsoleTheDesktop = {
    expr =
      let
        inherit
          (machine { settings.programs.hyprland.xwayland.enable = lib.mkForce false; })
          config
          pkgs
          ;
        home = config.home-manager.users.alice;
      in
      {
        login =
          lib.replaceStrings
            [ "${pkgs.coreutils}" "${config.programs.hyprland.package}" ]
            [ "<coreutils>" "<hyprland>" ]
            home.programs.bash.profileExtra;
        written =
          lib.hasInfix "== /dev/tty1 ]]; then"
            home.home.file.".profile".source.text;
      };
    expected = {
      login = ''
        if [[ -z $WAYLAND_DISPLAY && $(<coreutils>/bin/tty) == /dev/tty1 ]]; then
          exec <hyprland>/bin/Hyprland
        fi
      '';
      written = true;
    };
  };

  testNeedsTheLayoutOfTheMachine = {
    expr = evaluate { settings.monad.keyboard.enable = lib.mkForce false; };
    expectedError.msg = "monad.home gives the desktop the layout of the machine";
  };

  testRefusesAKeyboardLayoutThatCannotBeAName = {
    expr = evaluate {
      person = alice // {
        keyboards.keychron-k3 = "ch-de";
      };
    };
    expectedError.msg = "monad.people.alice.keyboards.keychron-k3' is not of type";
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
      { host = example; }
      {
        host = opposite;
        person = alice // {
          keyboards."keychron-k3-keyboard" = "de";
        };
      }
    ];
    expected = [ ];
  };
}
