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
  inherit (config.disko) checkScripts devices rootMountPoint;

  contents =
    lib.concatMap (
      disk:
      map (partition: partition.content) (lib.attrValues disk.content.partitions)
    ) (lib.attrValues devices.disk)
    ++ map (array: array.content) (lib.attrValues devices.mdadm);

  held = kind: lib.filter (content: content.type or null == kind) contents;

  clear = pkgs.callPackage ./clear.nix { };

  erased = lib.catAttrs "device" (
    lib.filter (disk: disk.destroy) (lib.attrValues devices.disk)
  );

  names =
    map (name: "/dev/md/${name}") (lib.attrNames devices.mdadm)
    ++ lib.catAttrs "device" (held "mdraid")
    ++ map (luks: "/dev/mapper/${luks.name}") (held "luks");

  enough = pkgs // {
    writers = pkgs.writers // {
      makeScriptWriter = pkgs.writers.makeScriptWriter.override {
        makeBinaryWrapper = pkgs.makeShellWrapper;
      };
    };
    zfs = pkgs.emptyDirectory;
  };
in
{
  config = lib.mkIf config.monad.disks.enable {
    disko.devices = {
      _destroy = ''
        if [ "''${1-}" != --yes-wipe-all-disks ]; then
          echo "To erase ${lib.concatStringsSep ", " erased}, give --yes-wipe-all-disks." >&2
          exit 64
        fi
        ${devices._legacyDestroy}
      '';
      _legacyDestroy = ''
        umount -Rv ${lib.escapeShellArg rootMountPoint} || :
        ${lib.getExe clear} ${lib.escapeShellArgs (erased ++ names)} || exit
      '';
    };

    system.build = {
      inherit
        (lib.mapAttrs (_: lib.mkForce) (
          devices._scripts {
            checked = checkScripts;
            pkgs = enough;
          }
        ))
        diskoScript
        ;
    };
  };
}
