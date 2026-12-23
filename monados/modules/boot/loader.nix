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
  cfg = config.monad.boot;
  esp = config.boot.loader.efi.efiSysMountPoint;

  seal = import ./seal.nix {
    inherit esp lib pkgs;
    inherit (cfg) keys;
    entry = config.boot.loader.efi.canTouchEfiVariables;
    inherit (config.boot.loader) timeout;
  };

  menus = map (boot: boot.path) config.boot.loader.grub.mirroredBoots;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.fileSystems ? ${esp};
        message = "monad.boot installs GRUB in ${esp}, where no file system is mounted: mount the EFI system partition there.";
      }
      {
        assertion = menus == [ esp ];
        message = "monad.boot signs GRUB's files in ${esp}, where NixOS does not write them (${lib.concatStringsSep ", " menus}): set boot.loader.efi.efiSysMountPoint to the one folder NixOS writes in.";
      }
      {
        assertion = config.monad.persistence.enable;
        message = "monad.boot keeps its keys under monad.persistence.root: enable monad.persistence.";
      }
      {
        assertion = config.boot.initrd.secrets == { };
        message = "monad.boot refuses boot.initrd.secrets: a fallback slot starts the initrd of bootspec, which holds none.";
      }
    ];

    environment = {
      etc."sbctl/sbctl.conf".text = builtins.toJSON {
        bundles_db = "${cfg.keys}/bundles.json";
        files_db = "${cfg.keys}/files.json";
        guid = "${cfg.keys}/GUID";
        keydir = "${cfg.keys}/keys";
      };
      systemPackages = [ pkgs.sbctl ];
    };

    boot.loader = {
      timeout = 2;
      efi.canTouchEfiVariables = true;
      grub = {
        enable = true;
        device = "nodev";
        efiSupport = false;
        configurationLimit = 3;
        extraPrepareConfig = "${pkgs.coreutils}/bin/rm --force -- @bootPath@/grub/grub.cfg.sig";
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
