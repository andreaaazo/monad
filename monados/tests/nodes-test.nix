# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, packages, ... }:
let
  inherit (import ./nodes.nix { inherit lib; }) faults trueKeys;

  desktop = {
    boot = {
      initrd.services.udev.rules = "";
      kernelParams = [ "quiet" ];
    };
    environment.extraOutputsToInstall = [ ];
    services.udev.extraRules = "";
    systemd.services = { };
    virtualisation = {
      allInterfaces.card.name = "eth1";
      efi.keepVariables = true;
      fileSystems."/".device = "/dev/vda";
      mountHostNixStore = true;
      useBootLoader = false;
      useDefaultFilesystems = true;
      useEFIBoot = false;
    };
  };

  server = lib.recursiveUpdate desktop {
    boot.kernelParams = [ "module.async_probe=1" ];
    virtualisation = {
      allInterfaces.card.name = "lan";
      fileSystems."/".device = "/dev/disk/by-label/nixos";
    };
  };

  found =
    node: changes: faults "power" { nodes.one = lib.recursiveUpdate node changes; };

  formats = line: { disko.devices._create = "set -e\n${line}\n"; };

  quick = formats "cryptsetup luksFormat /dev/vdb --pbkdf pbkdf2";

  slow = formats "cryptsetup luksFormat /dev/vdb";

  letter = [ "its machine one names a disk of a server by its letter" ];

  image = [ "its machine one builds an image of its system" ];
in
{
  testAMachineThatKeepsTheRulesHasNoFault = {
    expr = map (node: found node { }) [
      desktop
      server
    ];
    expected = [
      [ ]
      [ ]
    ];
  };

  testAServerNamesNoDiskByItsLetter = {
    expr = map (found server) [
      { virtualisation.fileSystems."/data".device = "/dev/sdb"; }
      { virtualisation.fileSystems."/data".device = "/dev/nvme0n1"; }
      { boot.initrd.services.udev.rules = "ACTION==\"add\"\nKERNEL==\"vd[a-c]\""; }
      { services.udev.extraRules = "KERNEL==\"sd[a-z]\""; }
    ];
    expected = [
      letter
      letter
      letter
      letter
    ];
  };

  testAServerNamesNoCardByItsOrder = {
    expr = found server { virtualisation.allInterfaces.other.name = "eth0"; };
    expected = [ "its machine one names a card of a server by its order" ];
  };

  testNoMachineInstallsDocumentation = {
    expr = found desktop { environment.extraOutputsToInstall = [ "man" ]; };
    expected = [ "its machine one installs documentation" ];
  };

  testNoMachineDeletesTheStoreOfThePc = {
    expr =
      map
        (
          mountHostNixStore:
          found server {
            systemd.services.nix-leftovers = { };
            virtualisation = { inherit mountHostNixStore; };
          }
        )
        [
          true
          false
        ];
    expected = [
      [ "its machine one deletes at its start the store of the PC" ]
      [ ]
    ];
  };

  testNoMachineBuildsAnImageOfItsSystem = {
    expr = map (virtualisation: found desktop { inherit virtualisation; }) [
      { useBootLoader = true; }
      { useEFIBoot = true; }
      {
        useBootLoader = true;
        useDefaultFilesystems = false;
      }
      {
        efi.keepVariables = false;
        useEFIBoot = true;
      }
    ];
    expected = [
      image
      image
      [ ]
      [ ]
    ];
  };

  testEveryMachineIsRead = {
    expr = faults "power" {
      nodes = {
        inherit desktop server;
        loud = lib.recursiveUpdate desktop {
          environment.extraOutputsToInstall = [ "doc" ];
        };
      };
    };
    expected = [ "its machine loud installs documentation" ];
  };

  testOnlyTheMachinesNamedMakeTheTrueKeysOfADisk = {
    expr = lib.mapAttrs (_: nodes: faults "disks" { inherit nodes; }) {
      gone.other = desktop;
      moved = {
        monados = desktop // quick;
        other = desktop // slow;
      };
      named.monados = desktop // slow;
      second = {
        monados = desktop // slow;
        other = desktop // slow;
      };
    };
    expected = {
      gone = [ "its machine monados no longer makes the true keys of a disk" ];
      moved = [
        "its machine other makes the true keys of a disk"
        "its machine monados no longer makes the true keys of a disk"
      ];
      named = [ ];
      second = [ "its machine other makes the true keys of a disk" ];
    };
  };

  testAnotherTestFormatsWithQuickKeys = {
    expr = map (found desktop) [
      quick
      slow
    ];
    expected = [
      [ ]
      [ "its machine one makes the true keys of a disk" ]
    ];
  };

  testEachTestThatMakesTheTrueKeysIsInTheFlake = {
    expr = removeAttrs trueKeys (lib.attrNames packages.test-slice.entries);
    expected = { };
  };
}
