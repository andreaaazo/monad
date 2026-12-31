# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  utils,
  ...
}:
let
  cfg = config.monad.nix;

  data = lib.attrValues config.monad.disks.data;

  once = "nix-leftovers";

  state = "/nix/var/nix";

  flushed = "${state}/flushed";

  recorded = "stat --format='%s %.Y %.Z' ${state}/db/db.sqlite ${state}/db/db.sqlite-wal";
in
{
  config = lib.mkIf (cfg.enable && !cfg.leftovers) {
    systemd.services.nix-leftovers = {
      description = "Delete what no version of the system uses, when the store may not be on the disk";
      after = [
        "sysinit.target"
      ]
      ++ map (place: "${utils.escapeSystemdPath place}.mount") data;
      before = [
        "nix-daemon.service"
        "shutdown.target"
      ];
      conflicts = [ "shutdown.target" ];
      environment.NIX_REMOTE = "local";
      path = [
        config.nix.package
        pkgs.util-linux
      ];
      preStop = ''
        recorded=$(${recorded})
        sync --file-system /nix/store
        echo "$recorded" >${flushed}
      '';
      restartIfChanged = false;
      script = ''
        set -o pipefail
        flushed=$(cat ${flushed} || true)
        rm --force ${flushed}
        sync ${state}
        if [[ -n $flushed && $flushed == "$(${recorded})" ]]; then
          exit 0
        fi
        for place in ${lib.escapeShellArgs data}; do
          mountpoint --quiet "$place" || {
            echo "nothing is deleted: $place is not mounted, and may hold what keeps a path" >&2
            rmdir /run/${once}
            nix-store --verify
            exit 1
          }
        done
        {
          echo /run/booted-system /run/current-system
          find ${state}/gcroots ${state}/profiles -type l -lname '/nix/store/*'
        } | xargs nix-store --query --requisites | sort --unique | xargs ls --directory >/dev/null || {
          echo "nothing is deleted: a version of the system is not whole, on the disk and in the database of Nix" >&2
          exit 1
        }
        nix-store --gc --quiet --option keep-derivations false
        nix-store --verify
      '';
      serviceConfig = {
        RemainAfterExit = true;
        RuntimeDirectory = once;
        RuntimeDirectoryPreserve = true;
        TimeoutStartSec = "10min";
        Type = "oneshot";
      };
      unitConfig = {
        ConditionPathExists = "!/run/${once}";
        DefaultDependencies = false;
      };
      wantedBy = [ "multi-user.target" ];
    };
  };
}
