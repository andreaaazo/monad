# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  ...
}:
let
  inherit ((machine { }).config) boot environment monad;
in
{
  testRefusesABootPartitionThatIsNotMounted = {
    expr = evaluate {
      settings.boot.loader.efi.efiSysMountPoint = lib.mkForce "/efi";
    };
    expectedError.msg = "monad.boot installs GRUB in /efi, where no file system is mounted";
  };

  testRefusesSecretsInTheInitrd = {
    expr = evaluate { settings.boot.initrd.secrets."/etc/secret" = null; };
    expectedError.msg = "monad.boot refuses boot.initrd.secrets";
  };

  testInstallsNoGrubOfItsOwn = {
    expr = { inherit (boot.loader.grub) device efiSupport; };
    expected = {
      device = "nodev";
      efiSupport = false;
    };
  };

  testRemovesTheSignatureOfTheMenuBeforeNixOSWritesIt = {
    expr = lib.any (lib.hasSuffix "/bin/rm --force -- @bootPath@/grub/grub.cfg.sig") (
      lib.splitString "\n" boot.loader.grub.extraPrepareConfig
    );
    expected = true;
  };

  testSealsTheVersionNixOSMakesTheDefault = {
    expr = lib.hasSuffix "/bin/monad-boot-seal --bootspec \"$1/boot.json\"" boot.loader.grub.extraInstallCommands;
    expected = true;
  };

  testGivesTheCoreParserOnlyCommandsItRuns = {
    expr = lib.filter (line: lib.hasPrefix "#" line || lib.hasPrefix "if " line) (
      lib.splitString "\n" (builtins.readFile ./grub/early.cfg)
    );
    expected = [ ];
  };

  testLeavesRootOnTheDiskGRUBStartedFrom = {
    expr = lib.filter (lib.hasInfix "--set=root") (
      lib.splitString "\n" (builtins.readFile ./grub/early.cfg)
    );
    expected = [ ];
  };

  testShowsWindowsOnlyWithoutLockdown = {
    expr =
      let
        before =
          needle:
          lib.stringLength (
            lib.head (lib.splitString needle boot.loader.grub.extraEntries)
          );
      in
      before ''if [ "x$lockdown" != "xy" ]; then'' < before "bootmgfw.efi";
    expected = true;
  };

  testRefusesAMachineWithoutPersistence = {
    expr = evaluate { settings.monad.persistence.enable = lib.mkForce false; };
    expectedError.msg = "monad.boot keeps its keys under monad.persistence.root: enable monad.persistence";
  };

  testRefusesAnESPWhereNixOSDoesNotWriteGRUB = {
    expr = evaluate {
      settings = {
        boot.loader.efi.efiSysMountPoint = lib.mkForce "/efi";
        fileSystems."/efi" = {
          device = "/dev/disk/by-label/ESP";
          fsType = "vfat";
        };
      };
    };
    expectedError.msg = "monad.boot signs GRUB's files in /efi, where NixOS does not write them";
  };

  testRefusesToMoveTheKeys = {
    expr =
      (machine { settings.monad.boot.keys = "/elsewhere"; }).config.monad.boot.keys;
    expectedError.msg = "monad.boot.keys' is read-only";
  };

  testKeepsTheKeysUnderThePersistenceRoot = {
    expr = monad.boot.keys;
    expected = "/persist/keys/sbctl";
  };

  testGivesSbctlTheKeysOfTheMachine = {
    expr = builtins.fromJSON environment.etc."sbctl/sbctl.conf".text;
    expected = {
      bundles_db = "/persist/keys/sbctl/bundles.json";
      files_db = "/persist/keys/sbctl/files.json";
      guid = "/persist/keys/sbctl/GUID";
      keydir = "/persist/keys/sbctl/keys";
    };
  };

  testLetsThePersonRunSbctl = {
    expr = lib.any (
      package: lib.getName package == "sbctl"
    ) environment.systemPackages;
    expected = true;
  };
}
