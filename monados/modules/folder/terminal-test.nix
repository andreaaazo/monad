# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  terminal = import ./terminal.nix {
    inherit lib;
    config.monad.folder = {
      enable = true;
      state = "state";
    };
  };

  settings = pkgs.writeText "bashrc" (
    lib.replaceStrings [ "/run/" ] [ "run/" ]
      terminal.config.content.programs.bash.interactiveShellInit
  );
in
pkgs.runCommand "test-folder-terminal" { } ''
  says() {
    local -r name=$1 expected=$2
    local said
    said=$(PATH= ${lib.getExe pkgs.bashInteractive} --norc --noprofile -c \
      'source ${settings}; printf "ended %s" "$?''${monad_line+ and it leaves a name}"' 2>&1)
    if [[ $said != "$expected"'ended 0' ]]; then
      printf 'with %s a new terminal says:\n%s\nnot:\n%s\n' "$name" "$said" "$expected" >&2
      exit 1
    fi
  }

  says "no look yet" ""
  mkdir state
  says "a look that wrote nothing yet" ""
  touch state/notices.txt
  says "nothing that waits" ""
  lines=$'It waits: 100% \\n of $HOME. Type: nh os switch\n  bed was not heard for a week.\n'
  printf '%s' "$lines" > state/notices.txt
  says "two things that wait" "$lines"
  chmod 000 state
  says "the folder of another person" ""
  chmod 700 state
  mkdir --parents run/monad-folder-stick/{sda1,sdb1,sdc1}
  touch run/monad-folder-stick/sdb1/line.txt
  echo "Leave it in." > run/monad-folder-stick/sda1/line.txt
  echo "Take it out." > run/monad-folder-stick/sdc1/line.txt
  says "three sticks" "$lines"$'Leave it in.\nTake it out.\n'
  touch "$out"
''
