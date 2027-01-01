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
      said=$(timeout 7 ${lib.getExe greeting} btrfs,vfat 2>&1 && echo ended) || said+=" and it exits $?"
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

    given "stuck|" "0|no" "0|/dev/system 1000 50 /"
    says "services that are stuck, and the other two" "$services''${wrong}space: / has 5% left. $fills /"$'\n'
    given "stuck|" "stuck|" "stuck|"
    says "all of them stuck" "$services$clock$space"
    touch "$out"
  ''
