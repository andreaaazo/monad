<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# roles: exactly one per host

- `monad.host.role` is a `lib.types.attrTag`: it must hold exactly one key,
  and that key must be a declared role. Zero roles, two roles, an unknown
  role and an unknown setting are all rejected. A role without settings is
  selected as `role.server = { };`. No setting of the workstation has a
  default (the user decided), so every one is stated, even when it is
  `null`, `false` or `[ ]`.
- The contract declares `role` as `attrTag { }`. Each file in `roles/` adds
  its own variant by declaring `options.monad.host` again: declarations
  merge, and so do the `attrTag` variants. `roles/workstation.nix`:

  ```nix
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
              description = "Workstation. Every setting but `audio`, `bluetooth`, `desktop`, `keyboardLayout`, `user` and `wifi` shapes the disks at install: changing one later needs a reinstall.";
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
                  keyboardLayout = lib.mkOption {
                    inherit (options.monad.keyboard.layout) type description;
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
        home.enable = true;
        keyboard = {
          enable = true;
          layout = cfg.keyboardLayout;
        };
        memory.enable = true;
        network = {
          enable = true;
          inherit (cfg) wifi;
        };
        nix.enable = true;
        persistence.enable = true;
        power = {
          enable = true;
          inherit (cfg) battery;
        };
        users = {
          enable = true;
          name = cfg.user;
        };
      };
    };
  }
  ```

- Role settings are plain data (bool, enum, string, or a submodule of
  them). The `deepSeq` of the contract reads them, so a wrong setting fails even before a role
  uses it. A role maps its settings to the options of the modules; a module
  never reads a role.
- Every setting of the workstation is passed to a module as it is, so the
  role takes the type and the description from the option of that module:
  `inherit (options.monad.disks.main) type description;`. The type is
  written once, in the slice that uses it. nixpkgs does the same, for
  example `inherit (options.services.ntp.servers) description;` in
  `openntpd.nix` and `type = options.nixpkgs.pkgs.type;` in `qemu-vm.nix`.
- `disks` in the role is a group of options, not a submodule: a missing
  `disks` then fails with its full path, "The option
  `monad.host.role.workstation.disks.main' was accessed but has no value
  defined".
- A setting that shapes the disk, such as `hibernation` or `holds`, is
  read when disko formats. Changing it later does not change the disk, so
  the description of the role says so; it stays in `host.nix` with every
  other choice.
- Exactly one role matters because the disko layout depends on the role.
  Only the workstation turns `monad.disks` on. The server has no disks and
  no layout yet, so a server host does not evaluate ("The ‘fileSystems’
  option does not specify your root file system").
