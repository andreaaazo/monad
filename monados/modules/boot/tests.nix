# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  ...
}:
{
  testRefusesABootPartitionThatIsNotMounted = {
    expr = evaluate {
      settings.boot.loader.efi.efiSysMountPoint = lib.mkForce "/efi";
    };
    expectedError.msg = "monad.boot installs GRUB in /efi, where no file system is mounted";
  };

  testStartsTheVmWithoutABootPartition = {
    expr = (machine { }).config.virtualisation.vmVariant.system.build.toplevel.type;
    expected = "derivation";
  };
}
