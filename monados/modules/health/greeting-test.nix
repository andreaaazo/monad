# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  program =
    name: state:
    pkgs.writeShellScriptBin name ''
      echo "${name} $*" >>"asked-${name}"
      code=''${${state}%%|*}
      printf '%s' "''${${state}#*|}"
      [[ $code != stuck ]] || trap "" TERM
      [[ $code != hangs && $code != stuck ]] || exec ${lib.getExe' pkgs.coreutils "sleep"} 20
      exit "$code"
    '';

  greeting = pkgs.callPackage ./greeting.nix {
    mounts = "./mountinfo";
    systemd = pkgs.symlinkJoin {
      name = "systemd";
      paths = [
        (program "systemctl" "SERVICES")
        (program "timedatectl" "CLOCK")
      ];
    };
    util-linux = pkgs.symlinkJoin {
      name = "util-linux";
      paths = [
        (program "findmnt" "SPACE")
        (pkgs.writeShellScriptBin "setpriv" ''
          echo "$1 $2 $3" >>"asked-$4"
          shift 3
          exec "$@"
        '')
      ];
    };
    volumes = "./btrfs";
  };
in
pkgs.runCommand "test-health-greeting" { nativeBuildInputs = [ pkgs.procps ]; }
  ''
    well=$'services, clock, space: no fault\n'
    read="To read why, run systemctl status"
    fills="To see what fills it, run sudo du --human-readable --max-depth=1 --one-file-system"
    services=$'services: not known, for systemd did not answer. To look, run systemctl --failed\n'
    clock=$'clock: not known, for systemd did not answer. To look, run timedatectl\n'
    space=$'space: not known, for a file system did not answer. To look, run df --human-readable\n'
    disks=()
    wrong="clock: NOW CET, which too few time servers confirm. To see them, run chronyc -N sources -a -v"$'\n'
    export SERVICES CLOCK SPACE TZ=CET-1

    given() {
      SERVICES=$1 CLOCK=$2 SPACE=$3
    }
    sound() {
      given "0|" "0|yes" $'0|/dev/system 1000 500 /\n/dev/system 1000 500 /nix\n/dev/esp 1000 100 /boot'
    }
    says() {
      local -r name=$1 expected=$2
      local -r began=$SECONDS
      local after before said
      rm --force asked-*
      before=$(date '+%F %R')
      said=$(timeout 7 ${lib.getExe greeting} btrfs,vfat "''${disks[@]}" 2>&1 && echo ended) || said+=" and it exits $?"
      after=$(date '+%F %R')
      said=''${said//clock: $before /clock: NOW }
      said=''${said//clock: $after /clock: NOW }
      if [[ $said != "$expected"ended ]]; then
        printf 'with %s it says:\n%s\nnot:\n%s\n' "$name" "$said" "$expected" >&2
        exit 1
      fi
      if ((SECONDS - began > 7)); then
        echo "with $name it keeps the login after its end" >&2
        exit 1
      fi
    }

    sound
    says "no fault, and a tenth of a disk left" "$well"
    printf '%s\n' >wanted \
      "--reuid=nobody --regid=nogroup --clear-groups" \
      "findmnt --bytes --nofsroot --noheadings --output=SOURCE,SIZE,AVAIL,TARGET --raw --types=btrfs,vfat" \
      "--reuid=nobody --regid=nogroup --clear-groups" \
      "systemctl list-units --state=failed,auto-restart --full --no-legend --plain" \
      "--reuid=nobody --regid=nogroup --clear-groups" \
      "timedatectl show --property=NTPSynchronized --value"
    diff wanted <(cat asked-findmnt asked-systemctl asked-timedatectl)

    SERVICES=$'0|web.service loaded failed failed The web\n'
    web="services: 1 failed. $read -- web.service"$'\n  web.service: The web\n'
    says "a failed service" "$web"
    SERVICES=$'0|boot-esp\\x2d1.mount loaded failed failed /boot/esp-1\n-.mount loaded failed failed /\n'
    says "two failed units with the names systemd writes" \
      "services: 2 failed. $read -- boot-esp\\\\x2d1.mount -.mount"$'\n  boot-esp\\x2d1.mount: /boot/esp-1\n  -.mount: /\n'

    sound
    CLOCK="0|no"
    says "a clock that no server confirms" "$wrong"

    sound
    SPACE=$'0|/dev/system 10000 999 /\n/dev/system 10000 999 /nix\n/dev/fast 1000 100 /persist/fast'
    says "a disk just past nine tenths" "space: / has 9% left. $fills / /nix"$'\n'
    SPACE=$'0|/dev/system 1000 500 /\n/dev/fast 1000 0 /persist/fast\n/dev/esp 1000 10 /boot'
    says "two disks nearly full" \
      "space: /persist/fast has 0% left. $fills /persist/fast"$'\n'"space: /boot has 1% left. $fills /boot"$'\n'
    SPACE=$'0|/dev/system 1000 50 /my\\x20disk\\x5c\\x24a'
    says "a disk whose folder has a space" "space: /my\\ disk\\\\\\\$a has 5% left. $fills /my\\ disk\\\\\\\$a"$'\n'
    SPACE=$'0|/dev/system   /var/lib/private/web\n/dev/system 1000 50 /'
    says "a folder that nobody may enter, of a disk that is read elsewhere" "space: / has 5% left. $fills /"$'\n'
    SPACE=$'0|/dev/system 1000 50 /\n/dev/fast   /persist/fast'
    says "a disk that does not read" "space: / has 5% left. $fills /"$'\n'"$space"
    SPACE=$'0|/dev/system 0 0 /'
    says "a disk with no size" "$space"

    given $'0|web.service loaded failed failed The web' "0|no" "0|/dev/system 1000 50 /"
    says "the three at once" "$web''${wrong}space: / has 5% left. $fills /"$'\n'

    for state in "1|" "1|web.service loaded failed failed The web" "127|"; do
      sound
      SERVICES=$state
      says "services that end with '$state'" "$services"
    done
    for state in "0|" "0|perhaps" "1|yes" "1|no"; do
      sound
      CLOCK=$state
      says "a clock that ends with '$state'" "$clock"
    done
    for state in "0|" "1|" "1|/dev/system 1000 50 /"; do
      sound
      SPACE=$state
      says "a room that ends with '$state'" "$space"
    done
    given "hangs|" "hangs|" "hangs|"
    says "all of them silent" "$services$clock$space"
    if pgrep --full 'sleep 20'; then
      echo "a program that hangs outlives the greeting" >&2
      exit 1
    fi

    errors() {
      mkdir --parents "btrfs/$1/devices/$2" "btrfs/$1/devinfo/1"
      printf '%s\n' "write_errs 0" "read_errs $3" "flush_errs 0" "corruption_errs $4" "generation_errs 0" \
        >"btrfs/$1/devinfo/1/error_stats"
    }
    mounted() {
      printf '%s\n' >mountinfo \
        "21 1 0:20 / $1 rw - tmpfs tmpfs rw" \
        "30 21 0:28 /@root $1 rw,noatime shared:2 master:1 - btrfs $PWD/mapper/system $2" \
        "31 30 0:28 /@nix /nix ro,noatime shared:3 - btrfs $PWD/mapper/system $2" \
        "32 30 0:40 / /mnt/stick ro - btrfs $PWD/stick ro,ssd" \
        "33 30 0:41 / /data rw - btrfs $PWD/data rw,ssd"
    }
    mends() {
      echo "disk: $1 had errors. To mend it, run sudo btrfs scrub start -B $1 && sudo btrfs device stats --reset $1; when it ends in an error, sudo journalctl --grep=BTRFS names the files that are lost: do \"The Disk of a Server in the Cloud Had Errors\" of installer/README.md"
    }
    closed=$'disk: / is read-only, so nothing new is kept and no command above ends well. To read why, run sudo dmesg --level=emerg,alert,crit,err; then restart the server, at its console\n'
    unread=$'disk: not known, for the kernel counts no errors of /. To look, run sudo btrfs device stats /\n'
    sound
    mkdir mapper
    ln --symbolic ../dm-0 mapper/system
    mounted / rw,ssd
    disks=(/)
    errors stick stick 7 7
    says "a disk of which the kernel counts nothing" "$unread"
    errors system dm-0 0 0
    says "a disk with no error, beside one that nobody declared" "$well"
    errors system dm-0 0 10
    says "a disk that gave blocks that do not match" "$(mends /)"$'\n'
    disks=()
    says "a disk with errors that another slice tells" "$well"
    disks=(/)
    errors system dm-0 2 0
    SPACE="hangs|"
    says "a disk that did not read, and no answer on the room" "$space$(mends /)"$'\n'
    sound
    echo invalid >btrfs/system/devinfo/1/error_stats
    says "a disk whose errors the kernel cannot count" "$(mends /)"$'\n'
    for options in ro ro,ssd; do
      mounted / "$options"
      says "a disk that went read-only after an error, by $options" "$closed"
    done
    mounted /other rw,ssd
    says "a disk that is not mounted" "$unread"
    mounted / rw,ssd
    errors system dm-0 0 0
    errors data data 1 0
    disks=(/data /)
    says "two disks, the first alone with errors" "$(mends /data)"$'\n'
    disks=()

    given "stuck|" "0|no" "0|/dev/system 1000 50 /"
    says "services that are stuck, and the other two" "$services''${wrong}space: / has 5% left. $fills /"$'\n'
    given "stuck|" "stuck|" "stuck|"
    says "all of them stuck" "$services$clock$space"
    touch "$out"
  ''
