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
  cfg = config.monad.folder;

  inherit (config.monad) nix users;

  unit = "monad-folder-stick";

  cache = "monad-folder";

  place = "/run/media/${unit}-%i";

  sight = import ./sight.nix { inherit (config) monad; };

  steps = pkgs.writeShellApplication {
    name = unit;
    runtimeInputs = [
      pkgs.coreutils
      pkgs.gnugrep
      pkgs.util-linux
    ];
    text = ''
      copies="The folder of your machines"
      end=$RUNTIME_DIRECTORY/end
      line=$RUNTIME_DIRECTORY/line.txt

      case $1 in
        known)
          mapfile -t found < <(lsblk --noheadings --raw --output UUID "$2")
          [[ ''${#found[@]} == 1 && -n ''${found[0]} && -e devices/stick-''${found[0],,}.json ]]
          ;;
        copies)
          echo "$copies is being copied on the stick: leave it in." >"$line"
          ended=0
          said=$(timeout 5m ${cfg.copy} "$2" 2>&1) || ended=$?
          printf '%s\n' "$said"
          if ((ended == 0)); then
            why="$copies is whole on the stick: take it out, and keep it away from this PC."
            for file in "$2"/machines-*.age; do
              if ! grep --quiet --fixed-strings --line-regexp "  $file" <<<"$said"; then
                why+=$'\n'"It also holds a copy that this PC does not know, and that may be newer. Delete it only once your folder holds all that it does: ''${file##*/}"
              fi
            done
            if edit=$(grep '^This folder holds an edit' <<<"$said"); then
              why+=$'\n'$edit
            fi
          else
            why=''${said##*error: }
            if ((ended == 124)); then
              why="it took more than five minutes"
            fi
            why="$copies was not copied on the stick: ''${why:-it ended with $ended}"$'\n'"To see all that it said, type: journalctl --unit $3"
          fi
          printf '%s\n' "''${why//[^[:print:]$'\n']/?}" >"$end"
          ;;
        ends)
          if findmnt --source "$2"; then
            echo "The stick is still in use. Before you take it out, type: sudo umount $2" >"$line"
            grep --invert-match "$copies is whole" "$end" >>"$line" || true
          elif [[ -e $end ]]; then
            mv --no-target-directory "$end" "$line"
          else
            echo "$copies was not copied on the stick: it was stopped before its end." >"$line"
          fi
          ;;
      esac
    '';
  };

  step = "${lib.getExe steps}";

  mounter = name: lib.getExe' config.systemd.package "systemd-${name}";
in
{
  config = lib.mkIf cfg.enable {
    services.udev.extraRules = ''
      ACTION=="add", SUBSYSTEM=="block", ENV{ID_BUS}=="usb", ENV{ID_FS_TYPE}=="vfat|exfat", TAG+="systemd", ENV{SYSTEMD_WANTS}+="${unit}@%k.service"
    '';

    systemd.services."${unit}@" = {
      description = "Copy the owner's folder on the stick of its copy, %I";
      bindsTo = [ "dev-%i.device" ];
      after = [ "dev-%i.device" ];
      unitConfig.RequiresMountsFor = [
        cfg.state
        nix.repository
      ];
      environment.HOME = "/var/cache/${cache}";
      restartIfChanged = false;
      startLimitIntervalSec = 0;
      serviceConfig = sight // {
        BindPaths = [ nix.repository ];
        CacheDirectory = cache;
        CacheDirectoryMode = "0700";
        CapabilityBoundingSet = [ "" ];
        DeviceAllow = [ "/dev/%I rw" ];
        DevicePolicy = "closed";
        ExecCondition = "${step} known /dev/%I";
        ExecStart = "-${step} copies ${place} %n";
        ExecStartPost = [
          "-+${mounter "umount"} ${place}"
          "-${step} ends /dev/%I"
        ];
        ExecStartPre = "-+${mounter "mount"} --quiet --collect --fsck=no --owner=${users.name} --options=nosuid,nodev,noexec,umask=0077 /dev/%I ${place}";
        ExecStopPost = "-+${mounter "umount"} ${place}";
        InaccessiblePaths = lib.remove "-/run/media" sight.InaccessiblePaths;
        LockPersonality = true;
        MemoryMax = "2G";
        NoNewPrivileges = true;
        OOMPolicy = "continue";
        PrivateTmp = true;
        ProtectClock = true;
        ProtectControlGroups = true;
        ProtectHome = true;
        ProtectHostname = true;
        ProtectKernelLogs = true;
        ProtectKernelModules = true;
        ProtectKernelTunables = true;
        ProtectSystem = "strict";
        ReadWritePaths = [
          nix.repository
          "-${place}"
        ];
        RemainAfterExit = true;
        RestrictAddressFamilies = [
          "AF_INET"
          "AF_INET6"
          "AF_NETLINK"
          "AF_UNIX"
        ];
        RestrictNamespaces = true;
        RestrictRealtime = true;
        RestrictSUIDSGID = true;
        RuntimeDirectory = "${unit}/%i";
        RuntimeDirectoryMode = "0700";
        SystemCallArchitectures = "native";
        SystemCallFilter = [ "@system-service" ];
        Type = "oneshot";
        User = users.name;
        WorkingDirectory = nix.repository;
      };
    };
  };
}
