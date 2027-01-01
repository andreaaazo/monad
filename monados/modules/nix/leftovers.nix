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

  mends = ''"What mends it:" https://github.com/andreaaazo/monad/blob/stable/monados/README.md#a-version-that-is-not-whole'';

  recorded = "stat --format='%s %.Y %.Z' ${state}/db/db.sqlite ${state}/db/db.sqlite-wal";
in
{
  config = lib.mkIf (cfg.enable && !cfg.leftovers) {
    systemd.services.nix-leftovers = {
      description = "Clean the store after a power cut: until it ends well, no cleanup runs and the disk fills";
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
        stop() {
          printf '%s\n' "nothing is deleted: $1" "''${@:2}" >&2
          exit 1
        }
        nix-store --dump-db >/dev/null \
          || stop "the database of Nix does not read" ${mends}
        nix-store --verify || true
        for place in ${lib.escapeShellArgs data}; do
          mountpoint --quiet "$place" || {
            rmdir /run/${once}
            stop "$place is not mounted, and may keep a path"
          }
        done
        kept=$(find ${state}/profiles ${state}/gcroots -name auto -prune -o -name per-user -prune -o -type l -lname '/nix/store/*' -print) \
          || stop "what keeps a version cannot be read"
        lost=()
        declare -A seen=()
        for link in $kept /run/booted-system /run/current-system; do
          version=$(readlink --canonicalize "$link")
          [[ -z ''${seen[$version]-} ]] || continue
          seen[$version]=$link
          nix-store --query --requisites "$version" | xargs ls --directory >/dev/null \
            || lost+=("$link")
        done
        ((''${#lost[@]} == 0)) \
          || stop "not whole on the disk, or unknown to Nix" "''${lost[@]}" ${mends}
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
