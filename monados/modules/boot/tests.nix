# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ evaluate, lib, ... }: {
  testRefusesABootPartitionThatIsNotMounted = {
    expr = evaluate {
      settings.boot.loader.efi.efiSysMountPoint = lib.mkForce "/efi";
    };
    expectedError.msg = "monad.boot installs GRUB in /efi, where no file system is mounted";
  };
}
