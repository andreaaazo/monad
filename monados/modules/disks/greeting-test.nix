# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  hang = pkgs.writeShellScript "hang" ''
    [[ $1 != stuck ]] || trap "" TERM
    exec ${lib.getExe' pkgs.coreutils "sleep"} 20
  '';

  greeting = pkgs.callPackage ./greeting.nix {
    monad-boot = "./monad-boot";
    monad-disks = pkgs.writeShellScriptBin "monad-disks" ''
      echo "$*" >> asked
      printf '%s' "$DISKS"
      [[ $CODE != hangs && $CODE != stuck ]] || exec ${hang} "$CODE"
      exit "$CODE"
    '';
    util-linux = pkgs.writeShellScriptBin "setpriv" ''
      echo "$1 $2 $3" >> asked
      shift 3
      exec "$@"
    '';
  };

  boot = pkgs.writeShellScript "monad-boot" ''
    [[ $* == stays ]] || exit 1
    printf '%s' "$BOOT" >&2
    [[ $LEFT != hangs && $LEFT != stuck ]] || exec ${hang} "$LEFT"
    exit "$LEFT"
  '';
in
pkgs.runCommand "test-disks-greeting" { nativeBuildInputs = [ pkgs.procps ]; }
  ''
    whole=$'fast: whole\nlarge: whole\n  the last scrub ended 3 days ago\nsystem: whole\n'
    faults=$'fast: whole\n  the last scrub ended 3 days ago\nlarge: not whole\n  /disk/b: the disk is missing\nsystem: whole\n'
    shown=$'large: not whole\n  /disk/b: the disk is missing\n'
    shut=$'fast: not whole\n  connect each disk that is missing, then run sudo systemctl reboot\nsystem: whole\n'
    unknown=$'disks: not known, for their state did not read. To look, run monad-disks status\n'
    late=$'disks: whole, but a read or the try of the key stick is late: run monad-disks status to see which\n'
    type=$'monad-boot: type:\n  sudo monad-boot confirm it\n'
    restart=$'monad-boot: when the server can restart, type:\n  sudo systemctl reboot\n'
    export BOOT CODE DISKS LEFT

    says() {
      local -r name=$1 expected=$2
      local said
      rm --force asked
      said=$(timeout 8 ${lib.getExe greeting} 2>&1 && echo ended) || said+=" and it exits $?"
      if [[ $said != "$expected"ended ]]; then
        printf 'with %s it says:\n%s\nnot:\n%s\n' "$name" "$said" "$expected" >&2
        exit 1
      fi
    }
    given() {
      LEFT=$1 BOOT=$2 CODE=$3 DISKS=$4
    }
    asks() {
      says "a disk that is missing, and monad-boot at $LEFT" \
        $'fast: not whole\n  connect each disk that is missing, then '"$1"$'\n'
    }

    given 127 "" 0 "$whole"
    says "no monad-boot" $'disks: whole\n'
    CODE=1 DISKS=$shut
    asks "run sudo systemctl reboot"

    cp ${boot} monad-boot
    given 0 "" 0 "$whole"
    says "whole disks" $'disks: whole\n'
    [[ $(<asked) == $'--reuid=nobody --regid=nogroup --clear-groups\nstatus' ]] || {
      echo "it asked: $(<asked)" >&2
      exit 1
    }
    given 65 "$type" 0 "$whole"
    says "whole disks and a command left to type" $'disks: whole\n'
    given 0 "" 1 "$faults"
    says "a set that is not whole" "$shown"
    given 0 "" 3 "$whole"
    says "a scrub or a try that is late" "$late"
    stick=$'stick: not whole\n  it is not plugged in\n'
    given 0 "" 1 "$whole$stick"
    says "a key stick that is gone" "$stick"
    given 0 "" 0 "$whole"$'stick: whole\n  it opened the system\n'
    says "a key stick that opens the system" $'disks: whole\n'

    gave='fast: whole, but /disk/a gave blocks that did not read: run sudo systemctl start the-check'
    given 0 "" 0 "$gave"$'\n  the last check ended 3 days ago\n'"$whole"
    says "a disk that gave bad blocks" "$gave"$'\n'
    CODE=3
    says "a disk that gave bad blocks, and a scrub that is late" "$gave"$'\n'"$late"
    given 0 "" 1 "$gave"$'\n  the last check ended 3 days ago\n'"$faults"
    says "a disk that gave bad blocks, and a set that is not whole" "$gave"$'\n'"$shown"

    given 0 "" 1 "$shut"
    asks "run sudo systemctl reboot"
    given 0 "$type" 1 "$shut"
    asks "run sudo systemctl reboot"
    given 64 "Usage" 1 "$shut"
    asks "run sudo systemctl reboot"
    given 65 "$type" 1 "$shut"
    asks "after the command above, run sudo systemctl reboot"
    DISKS=''${shut%system*}''${shut%system*}
    says "two sets that ask for a restart" "''${DISKS//run sudo/after the command above, run sudo}"
    given 65 "$restart" 1 "$shut"
    asks "the restart above is enough"
    given 70 "monad-boot: an error" 1 "$shut"
    asks "once sudo monad-boot status says that this version stays, run sudo systemctl reboot"

    for state in "0|" "0|Usage: monad-disks status" "0|$faults" "1|" "1|$whole" "1|$gave" "2|$whole" "2|$gave" \
      "3|$faults" "70|monad-disks: read the kernel" "70|$whole" "78|monad-disks: read the layout" "127|" \
      "hangs|" "hangs|$whole"; do
      given 0 "" "''${state%%|*}" "''${state#*|}"
      says "a state that ends $CODE with '$DISKS'" "$unknown"
    done
    given hangs "$type" 0 "$whole"
    says "whole disks and a monad-boot that hangs" $'disks: whole\n'
    if pgrep --full 'sleep 20'; then
      echo "a program that hangs outlives the greeting" >&2
      exit 1
    fi

    given 0 "" stuck "$whole"
    says "disks that cannot be stopped" "$unknown"
    given stuck "$type" 1 "$shut"
    asks "once sudo monad-boot status says that this version stays, run sudo systemctl reboot"

    cd ${./program/internal/sets}
    if grep --no-filename --only-matching '"[^"]*"' check.go health.go restart.go return.go scrub.go start.go stick.go |
      grep --ignore-case 'reboot\|restart the' | grep --invert-match 'run sudo systemctl reboot'; then
      echo "the status asks for a restart in other words than those the greeting completes" >&2
      exit 1
    fi
    touch "$out"
  ''
