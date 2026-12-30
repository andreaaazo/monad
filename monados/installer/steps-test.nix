# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  reads = lib.findFirst (lib.hasInfix "cpuidle") null (
    lib.splitString "```" (builtins.readFile ./README.md)
  );

  sudo = pkgs.writeShellScriptBin "sudo" ''root=yes exec "$@"'';

  awk = pkgs.writeShellScriptBin "awk" ''[[ ''${root:-} ]] && exec ${lib.getExe pkgs.gawk} "$@"'';

  nproc = pkgs.writeShellScriptBin "nproc" "echo 2";

  timeout = pkgs.writeShellScriptBin "timeout" ''echo "$*" >>loads'';

  sleep = pkgs.writeShellScriptBin "sleep" ''
    shopt -s nullglob
    grow() {
      echo "$(($(<"$1") + $2))" >"$1"
    }
    [[ $* == 20 ]] || exit 1
    light=(400000 1600000) deep=(18000000 19600000) watts=10
    if [[ -e rested ]]; then
      tries=100
      until [[ $(sort --unique loads 2>/dev/null) == '25 sha256sum /dev/zero' && $(wc --lines <loads) == 2 ]]; do
        if ((tries-- == 0)); then
          echo 'the load does not run once on each thread' >&2
          exit 1
        fi
        ${lib.getExe' pkgs.coreutils "sleep"} 0.1
      done
      light=(3000000 1000000) deep=(0 0) watts=65
      sed --in-place 's/: 800/: 3000/; s/: 900/: 3800/' cpuinfo
    fi
    [[ -e rested || ! -e loads ]] || exit 1
    threads=(sys/devices/system/cpu/cpu{0,10}/cpuidle)
    for i in 0 1; do
      grow "''${threads[i]}/state1/time" "''${light[i]}"
      grow "''${threads[i]}/state2/time" "''${deep[i]}"
    done
    for each in sys/class/powercap/intel-rapl:*; do
      grow "$each/energy_uj" "$((watts * 20000000))"
    done
    : >rested
  '';

  said = pkgs.writeText "said" ''
    At rest:
      POLL 0%
      C1 5%
      C10 94%
      850 MHz
      20 W
    Under load:
      POLL 0%
      C1 10%
      C10 0%
      3400 MHz
      130 W
  '';
in
pkgs.runCommand "test-installer-steps"
  {
    inherit reads;
    nativeBuildInputs = [
      awk
      sleep
      nproc
      sudo
      timeout
    ];
  }
  ''
    state() {
      mkdir --parents "$1"
      echo "$2" >"$1/name"
      echo "$4" >"$1/$3"
    }
    for thread in sys/devices/system/cpu/cpu{0,10}/cpuidle; do
      state "$thread/state0" POLL time 7
      state "$thread/state1" C1 time 5000000
      state "$thread/state2" C10 time 900000000
    done
    state sys/class/powercap/intel-rapl:0 package-0 energy_uj 3000000
    state sys/class/powercap/intel-rapl:1 package-1 energy_uj 5000000
    state sys/class/powercap/intel-rapl:2 psys energy_uj 5000000
    printf 'processor\t: %s\ncpu MHz\t\t: %s.000\n' 0 800 1 900 >cpuinfo
    printf '%s' "''${reads#bash}" | sed "s|/sys/|$PWD/sys/|; s|/proc/|$PWD/|" >reads.sh

    bash -o errexit -o nounset reads.sh >heard
    diff ${said} heard

    rm --recursive loads rested sys/class/powercap/*
    printf 'cpu MHz\t\t: %s.000\n' 800 900 >cpuinfo
    bash -o errexit -o nounset reads.sh >heard
    grep --invert-match ' W$' ${said} | diff - heard
    touch "$out"
  ''
