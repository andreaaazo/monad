# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  steps = builtins.toFile "steps.py" ''
    import signal
    import subprocess
    import sys
    import threading

    machine = subprocess.Popen(["sleep", "infinity"])
    print(machine.pid, flush=True)
    print("the last step", file=sys.stderr)
    if sys.argv[1] == "ends":
        sys.exit(3)
    if sys.argv[1] == "deaf":
        signal.signal(signal.SIGINT, signal.SIG_IGN)
    threading.Thread(target=machine.wait).start()
    sys.exit("a red")
  '';

  limited = import ./limited.nix { inherit lib pkgs; } {
    config.globalTimeout = 15;
    driver = pkgs.writeShellScriptBin "driver" ''exec ${lib.getExe pkgs.python3} ${steps} "$@"'';
  };
in
pkgs.runCommand "test-limited" { } ''
  lives() {
    grep --quiet --no-messages '^State:.[^Z]' "/proc/$1/status"
  }

  check() {
    local ended=0 machine tries=0
    timeout --signal=KILL 40 ${lib.getExe limited} "$1" >machine 2>said || ended=$?
    machine=$(<machine)
    while lives "$machine" && ((tries++ < 50)); do
      sleep 0.1
    done
    if [[ $ended != "$2" ]] || lives "$machine" || ! grep --quiet "$3" said \
      || ! grep --quiet 'the last step' said; then
      echo "$1: ended with $ended, not $2, or its machine lives, or it does not say $3:" >&2
      cat said >&2
      exit 1
    fi
  }

  check ends 3 'the last step'
  check stands 124 'sending signal INT'
  check deaf 137 'sending signal KILL'
  touch "$out"
''
