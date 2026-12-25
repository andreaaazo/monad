# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  check = pkgs.writeShellApplication {
    name = "check";
    text = import ./password.nix {
      file = "/build/persist/passwords/bob";
      name = "bob";
      inherit lib;
    };
  };

  getent = pkgs.writeShellScriptBin "getent" ''
    [[ $* == "shadow bob" ]] && cat /build/shadow
  '';

  sudo = pkgs.writeShellScriptBin "sudo" ''exec "$@"'';

  refusal = pkgs.writeText "refusal" ''
    monad-users: error: /build/persist/passwords/bob is missing or holds no password: bob could be locked out of this system, and root is locked.
    If the name of the person changed, put the old one back, as user of the host and as their folder in people/: only a new install takes a new name. Made with nh os boot or nixos-rebuild, this version still enters the boot menu: if it starts, nobody can log in until you restart into another.
    If it did not change, write the file again, with the password this machine has now:
      sudo sh -c 'umask 077 && mkdir -p /build/persist/passwords && getent shadow bob | cut -d: -f2 >/build/persist/passwords/bob'
  '';
in
pkgs.runCommand "test-users-password"
  {
    nativeBuildInputs = [
      getent
      sudo
    ];
  }
  ''
    set -o errexit -o nounset -o pipefail
    file=/build/persist/passwords/bob
    said=/build/said

    fail() {
      printf 'monad-users: %s; it said:\n%s\n' "$1" "$(<"$said")" >&2
      exit 1
    }
    accepts() {
      ${lib.getExe check} 2>"$said" || fail "it refuses $1"
      [[ ! -s $said ]] || fail "it is not silent with $1"
    }
    refuses() {
      ! ${lib.getExe check} 2>"$said" || fail "it accepts $1"
      cmp --silent ${refusal} "$said" || fail "it says something else of $1"
    }
    write_again() {
      sed --quiet 's/^  sudo /sudo /p' "$said" >/build/remedy
      bash /build/remedy
    }

    : >/build/shadow
    refuses 'a name with no password'
    write_again
    refuses 'a name this machine does not know'

    echo 'bob:$y$hash:1::::::' >/build/shadow
    rm --recursive /build/persist
    refuses 'a lost folder'
    write_again
    accepts 'the password written again'
    [[ $(<"$file") == '$y$hash' ]] || fail 'the command writes another password'
    [[ $(stat --format=%a "$file" /build/persist/passwords | paste --serial) == $'600\t700' ]] \
      || fail 'the command leaves the password open'

    : >"$file"
    refuses 'an empty file'

    echo 'bob::1::::::' >/build/shadow
    write_again
    refuses 'an empty password written again'

    echo 'bob:!*:1::::::' >/build/shadow
    write_again
    refuses 'a locked account written again'
    touch "$out"
  ''
