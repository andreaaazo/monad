# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  utils,
  ...
}:
let
  root =
    config.disko.devices.disk.main.content.partitions.system.content.content.subvolumes."@root";

  inherit (config.fileSystems.${root.mountpoint}) device;

  unlocked = "${utils.escapeSystemdPath device}.device";
in
{
  config = lib.mkIf config.monad.disks.enable {
    boot.initrd.systemd.services.reset-root = {
      description = "Start from an empty root and keep the one of the last boot";
      wantedBy = [ "initrd.target" ];
      before = [ "sysroot.mount" ];
      requires = [ unlocked ];
      after = [
        unlocked
        "local-fs-pre.target"
      ];
      unitConfig.DefaultDependencies = false;
      enableStrictShellChecks = true;
      serviceConfig = {
        Type = "oneshot";
        RemainAfterExit = true;
      };
      script = ''
        top=/run/reset-root
        root=$top/${root.name}
        previous=$top/@previous

        mount --mkdir --options subvolid=5 -- ${device} "$top"
        trap 'umount -- "$top" && rmdir -- "$top"' EXIT

        if [[ -e $previous ]]; then
          btrfs subvolume delete --recursive "$previous"
        fi

        btrfs subvolume create "$previous"
        mv --exchange --no-target-directory -- "$root" "$previous"
      '';
    };
  };
}
