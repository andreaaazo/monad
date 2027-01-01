# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  pkgs,
  ...
}:
let
  cfg = config.monad.boot;
  esp = config.boot.loader.efi.efiSysMountPoint;

  seal = import ./seal.nix {
    inherit esp lib pkgs;
    inherit (cfg) keys;
    dispatcher = "boot.cfg";
    steps = [
      "files"
      "commit"
      "slot"
      "image"
    ]
    ++ lib.optional config.boot.loader.efi.canTouchEfiVariables "entry";
    inherit (config.boot.loader) timeout;
  };

  menus = map (boot: boot.path) config.boot.loader.grub.mirroredBoots;
in
{
  config = lib.mkIf (cfg.enable && !options.monad.boot.server.isDefined) {
    assertions = [
      {
        assertion = config.fileSystems ? ${esp};
        message = "monad.boot installs GRUB in ${esp}, where no file system is mounted: mount the EFI system partition there.";
      }
      {
        assertion = menus == [ esp ];
        message = "monad.boot signs GRUB's files in ${esp}, where NixOS does not write them (${lib.concatStringsSep ", " menus}): set boot.loader.efi.efiSysMountPoint to the one folder NixOS writes in.";
      }
    ];

    system.preSwitchChecks.monad-boot-clear = ''
      if [[ $2 == switch || $2 == boot ]]; then
        ${lib.getExe seal} clear
      fi
    '';

    boot.loader = {
      timeout = 2;
      grub = {
        enable = true;
        device = "nodev";
        efiSupport = false;
        configurationLimit = 3;
        font = "${seal.grub}/share/grub/unicode.pf2";
        extraPrepareConfig = ''
          ${pkgs.coreutils}/bin/sync --file-system -- ${builtins.storeDir}
          ${pkgs.coreutils}/bin/rm --force -- @bootPath@/grub/grub.cfg.sig
        '';
        extraInstallCommands = "${lib.getExe seal} --bootspec \"$1/boot.json\"";
        extraEntries = ''
          if [ "x$lockdown" != "xy" ]; then
            if search --no-floppy --file --set=windows /EFI/Microsoft/Boot/bootmgfw.efi; then
              menuentry "Windows" --class windows {
                chainloader ($windows)/EFI/Microsoft/Boot/bootmgfw.efi
              }
            fi
          fi
          menuentry "Firmware" --class efi {
            fwsetup
          }
        '';
      };
    };
  };
}
