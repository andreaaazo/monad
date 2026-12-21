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
  root = "@root";

  inherit
    ((import ./system.nix {
      persist = config.monad.persistence.root;
      inherit (config.monad.nix) repository;
    }).${root}
    )
    mountpoint
    ;

  inherit (config.fileSystems.${mountpoint}) device;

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
        root=$top/${root}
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
