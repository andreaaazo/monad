# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  coreutils,
  mounts ? "/proc/self/mountinfo",
  systemd,
  util-linux,
  volumes ? "/sys/fs/btrfs",
  writeShellApplication,
}:
writeShellApplication {
  name = "monad-health-greeting";
  inheritPath = false;
  runtimeInputs = [
    coreutils
    systemd
    util-linux
  ];
  text = ''
    readonly types=$1

    ask() {
      local said
      said=$(timeout 2 setpriv --reuid=nobody --regid=nogroup --clear-groups "$@")
      printf '%s\0' "$said"
    }

    exec {services}< <(exec 2>/dev/null; ask systemctl list-units --state=failed,auto-restart --full --no-legend --plain)
    exec {clock}< <(exec 2>/dev/null; ask timedatectl show --property=NTPSynchronized --value)
    exec {space}< <(exec 2>/dev/null; ask findmnt --bytes --nofsroot --noheadings --output=SOURCE,SIZE,AVAIL,TARGET --raw --types="$types")

    said="" told=""
    hear() {
      IFS= read -r -d "" -t "$((SECONDS < 3 ? 3 - SECONDS : 1))" -u "$1" said
    }
    tell() {
      told+=$1$'\n'
    }

    if hear "$services"; then
      count=0 units="" means=""
      while read -r unit _ _ _ meaning; do
        [[ -n $unit ]] || continue
        count=$((count + 1))
        printf -v units '%s %q' "$units" "$unit"
        printf -v means '%s\n  %s: %s' "$means" "$unit" "$meaning"
      done <<<"$said"
      ((count == 0)) || tell "services: $count failed. To read why, run systemctl status --$units$means"
    else
      tell "services: not known, for systemd did not answer. To look, run systemctl --failed"
    fi

    hear "$clock" || said=""
    case $said in
      yes) ;;
      no) tell "clock: $(date '+%F %R %Z'), which too few time servers confirm. To see them, run chronyc -N sources -a -v" ;;
      *) tell "clock: not known, for systemd did not answer. To look, run timedatectl" ;;
    esac

    declare -A first=() left=() paths=()
    sources=() unread=yes
    if hear "$space" && [[ -n $said ]]; then
      unread=""
      while read -r source size room path; do
        if [[ -z ''${left[$source]+seen} ]]; then
          sources+=("$source")
          left[$source]=""
        fi
        [[ $size/$room =~ ^[1-9][0-9]*/[0-9]+$ ]] || continue
        left[$source]=$((room * 100 / size))
        printf -v path '%q' "$(printf '%b' "$path")"
        [[ -n ''${first[$source]-} ]] || first[$source]=$path
        paths[$source]+=" $path"
      done <<<"$said"
    fi
    for source in "''${sources[@]}"; do
      case ''${left[$source]} in
        "") unread=yes ;;
        [0-9]) tell "space: ''${first[$source]} has ''${left[$source]}% left. To see what fills it, run sudo du --human-readable --max-depth=1 --one-file-system''${paths[$source]}" ;;
      esac
    done
    [[ -z $unread ]] || tell "space: not known, for a file system did not answer. To look, run df --human-readable"

    for mount in "''${@:2}"; do
      disk="" options="" counted="" damaged=""
      while read -r _ _ _ _ at _ rest; do
        [[ $at != "$mount" ]] || read -r _ disk options <<<"''${rest#*- }"
      done <${mounts}
      [[ -z $disk ]] || disk=$(basename -- "$(realpath --canonicalize-missing -- "$disk")")
      for held in ''${disk:+${volumes}/*/devices/"$disk"}; do
        for counters in "''${held%/devices/*}"/devinfo/*/error_stats; do
          [[ -e $held && -r $counters ]] || continue
          while read -r _ count; do
            counted=yes
            [[ $count == 0 ]] || damaged=yes
          done <"$counters"
        done
      done
      if [[ $options == ro || $options == ro,* ]]; then
        tell "disk: $mount is read-only, so nothing new is kept and no command above ends well. To read why, run sudo dmesg --level=emerg,alert,crit,err; then restart the server, at its console"
      elif [[ -n $damaged ]]; then
        tell "disk: $mount had errors. To mend it, run sudo btrfs scrub start -B $mount && sudo btrfs device stats --reset $mount; when it ends in an error, sudo journalctl --grep=BTRFS names the files that are lost: do \"The Disk of a Server in the Cloud Had Errors\" of installer/README.md"
      elif [[ -z $counted ]]; then
        tell "disk: not known, for the kernel counts no errors of $mount. To look, run sudo btrfs device stats $mount"
      fi
    done

    printf '%s' "''${told:-services, clock, space: no fault$'\n'}"
  '';
}
