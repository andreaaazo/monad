# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, packages, ... }:
let
  tests =
    packages.test-slice.entries
    // lib.filterAttrs (name: _: lib.hasPrefix "benchmark-" name) packages;

  nodesThat =
    holds:
    lib.filterAttrs (_: nodes: nodes != [ ]) (
      lib.mapAttrs (
        _: test: lib.attrNames (lib.filterAttrs (_: holds) test.nodes)
      ) tests
    );
in
{
  testNoMachineOfATestInstallsDocumentation = {
    expr = nodesThat (node: node.environment.extraOutputsToInstall != [ ]);
    expected = { };
  };

  testNoServerOfATestNamesADiskByItsLetter = {
    expr = nodesThat (
      {
        boot,
        services,
        virtualisation,
        ...
      }:
      lib.elem "module.async_probe=1" boot.kernelParams
      &&
        lib.any
          (
            text:
            lib.match ".*(/dev/|KERNEL==\"[^\"]*)([sv]d[[a-z]|nvme[0-9[]).*" text != null
          )
          (
            lib.mapAttrsToList (_: held: toString held.device) virtualisation.fileSystems
            ++ lib.concatMap (lib.splitString "\n") [
              boot.initrd.services.udev.rules
              services.udev.extraRules
            ]
          )
    );
    expected = { };
  };

  testNoServerOfATestNamesACardByItsOrder = {
    expr = nodesThat (
      { boot, virtualisation, ... }:
      lib.elem "module.async_probe=1" boot.kernelParams
      && lib.any (card: lib.match "eth[0-9]+" card.name != null) (
        lib.attrValues virtualisation.allInterfaces
      )
    );
    expected = { };
  };

  testNoMachineOfATestBuildsAnImageOfItsSystem = {
    expr = nodesThat (
      { virtualisation, ... }:
      virtualisation.useBootLoader && virtualisation.useDefaultFilesystems
      || virtualisation.useEFIBoot && virtualisation.efi.keepVariables
    );
    expected = { };
  };

  testOnlyTheseTestsMakeTheTrueKeysOfADisk = {
    expr = nodesThat (
      node:
      node ? disko
      && lib.any (
        line: lib.hasInfix "luksFormat" line && !lib.hasInfix "--pbkdf pbkdf2" line
      ) (lib.splitString "\n" node.disko.devices._create)
    );
    expected = {
      disks = [ "monados" ];
      disks-true-keys = [ "monados" ];
    };
  };
}
