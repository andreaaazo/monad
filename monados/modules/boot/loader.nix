# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.boot;

  esp = config.boot.loader.efi.efiSysMountPoint;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.fileSystems ? ${esp};
        message = "monad.boot installs GRUB in ${esp}, where no file system is mounted: mount the EFI system partition there.";
      }
    ];

    boot.loader = {
      timeout = 2;
      efi.canTouchEfiVariables = true;
      grub = {
        enable = true;
        device = "nodev";
        efiSupport = true;
        configurationLimit = 3;
        extraEntries = ''
          if search --no-floppy --file --set=windows /EFI/Microsoft/Boot/bootmgfw.efi; then
            menuentry "Windows" --class windows {
              chainloader ($windows)/EFI/Microsoft/Boot/bootmgfw.efi
            }
          fi
          menuentry "Firmware" --class efi {
            fwsetup
          }
        '';
      };
    };
  };
}
