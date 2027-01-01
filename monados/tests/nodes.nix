# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib }:
let
  trueKeys = {
    disks = [ "monados" ];
    disks-cleared = [ "monados" ];
    disks-true-keys = [ "monados" ];
  };

  makesTrueKeys =
    node:
    node ? disko
    && lib.any (
      line: lib.hasInfix "luksFormat" line && !lib.hasInfix "--pbkdf pbkdf2" line
    ) (lib.splitString "\n" node.disko.devices._create);

  rules = {
    "builds an image of its system" =
      { virtualisation, ... }:
      virtualisation.useBootLoader && virtualisation.useDefaultFilesystems
      || virtualisation.useEFIBoot && virtualisation.efi.keepVariables;

    "deletes at its start the store of the PC" =
      { systemd, virtualisation, ... }:
      virtualisation.mountHostNixStore && systemd.services ? nix-leftovers;

    "installs documentation" =
      { environment, ... }: environment.extraOutputsToInstall != [ ];

    "names a card of a server by its order" =
      { boot, virtualisation, ... }:
      lib.elem "module.async_probe=1" boot.kernelParams
      && lib.any (card: lib.match "eth[0-9]+" card.name != null) (
        lib.attrValues virtualisation.allInterfaces
      );

    "names a disk of a server by its letter" =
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
          );
  };
in
{
  inherit trueKeys;

  faults =
    name: test:
    let
      kept = trueKeys.${name} or [ ];
      makers = lib.attrNames (lib.filterAttrs (_: makesTrueKeys) test.nodes);
      told = rule: map (machine: "its machine ${machine} ${rule}");
    in
    lib.concatLists (
      lib.mapAttrsToList (
        rule: breaks: told rule (lib.attrNames (lib.filterAttrs (_: breaks) test.nodes))
      ) rules
    )
    ++ told "makes the true keys of a disk" (lib.subtractLists kept makers)
    ++ told "no longer makes the true keys of a disk" (
      lib.subtractLists makers kept
    );
}
