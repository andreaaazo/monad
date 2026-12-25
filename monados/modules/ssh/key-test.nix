# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  check = pkgs.writeShellApplication {
    name = "check";
    text = import ./key.nix {
      file = "/build/persist/keys/ssh_host_ed25519_key";
      inherit (pkgs) openssh;
      inherit lib pkgs;
    };
  };

  sudo = pkgs.writeShellScriptBin "sudo" ''exec "$@"'';

  person = pkgs.writeShellScript "person" "echo 'a passphrase'";

  refusal = pkgs.writeText "refusal" ''
    monad-ssh: error: no key of this machine in /build/persist/keys/ssh_host_ed25519_key: SSH needs an Ed25519 key with no passphrase that only root owns and reads, or nobody enters from another machine after this switch.
    If the file is there, give it to root alone, and switch again:
      sudo chown root:root /build/persist/keys/ssh_host_ed25519_key && sudo chmod 600 /build/persist/keys/ssh_host_ed25519_key
    If that is not enough, make another key; the one there is kept beside it:
      sudo sh -c 'umask 077 && mkdir -p /build/persist/keys && if [ -e /build/persist/keys/ssh_host_ed25519_key ]; then mv --backup=numbered /build/persist/keys/ssh_host_ed25519_key /build/persist/keys/ssh_host_ed25519_key.old; fi && ssh-keygen -q -t ed25519 -N "" -C "" -f /build/persist/keys/ssh_host_ed25519_key'
    Each device that enters then says that the key of this machine changed: compare what it shows with what this prints here:
      sudo ssh-keygen -l -f /build/persist/keys/ssh_host_ed25519_key
  '';

  steps = pkgs.writeShellScript "steps" ''
    set -o errexit -o nounset -o pipefail
    file=/build/persist/keys/ssh_host_ed25519_key
    said=/build/said

    fail() {
      printf 'monad-ssh: %s; it said:\n%s\n' "$1" "$(<"$said")" >&2
      exit 1
    }
    accepts() {
      PATH="" ${lib.getExe check} >"$said" 2>&1 || fail "it refuses $1"
      [[ ! -s $said ]] || fail "it is not silent with $1"
    }
    refuses() {
      ! ${lib.getExe check} >"$said" 2>&1 || fail "it accepts $1"
      cmp --silent ${refusal} "$said" || fail "it says something else of $1"
    }
    remedy() {
      sed --quiet "s/^  sudo $1/sudo $1/p" ${refusal} >/build/remedy
      [[ $(wc --lines </build/remedy) == 1 ]] || fail "it gives no one command: $1"
      bash /build/remedy
    }

    refuses 'no key'
    remedy 'sh -c'
    accepts 'the key made by the command'
    : >/build/nobody
    LD_PRELOAD=$LD_PRELOAD:${pkgs.nss_wrapper}/lib/libnss_wrapper.so \
      NSS_WRAPPER_PASSWD=/build/nobody NSS_WRAPPER_GROUP=/build/nobody \
      accepts 'the key on a machine with no users yet'
    [[ $(remedy 'ssh-keygen -l') == *' SHA256:'*' (ED25519)' ]] || fail 'the key is of another type'
    [[ $(stat --format=%a "$file" "''${file%/*}" | paste --serial) == $'600\t700' ]] \
      || fail 'the command leaves the key open'
    cp "$file" /build/first

    chmod 640 "$file"
    refuses 'a key its group can read'
    remedy 'chown'
    accepts 'the key closed again'

    chown 1000:100 "$file"
    refuses 'a key of the person'
    chmod 644 "$file"
    refuses 'a key of the person that everyone can read'
    remedy 'chown'
    accepts 'the key given back to root'

    ssh-keygen -q -p -P "" -N 'a passphrase' -f "$file"
    export SSH_ASKPASS=${person} SSH_ASKPASS_REQUIRE=force
    refuses 'a key with a passphrase, which it could ask'

    head --lines=2 /build/first >"$file"
    refuses 'a key cut short'

    : >"$file"
    refuses 'an empty file'

    rm "$file"
    ssh-keygen -q -t ecdsa -N "" -f "$file"
    refuses 'a key of another type'

    printf 'kept' >"$file"
    remedy 'sh -c'
    accepts 'the key made again'
    [[ $(<"$file.old") == kept ]] || fail 'the command loses the file that was there'
    ! cmp --silent /build/first "$file" || fail 'the command makes the same key again'
    remedy 'sh -c'
    [[ $(<"$file.old.~1~") == kept ]] || fail 'the command, run again, loses the first file'
    touch "$out"
  '';
in
pkgs.runCommand "test-ssh-key" {
  nativeBuildInputs = [
    pkgs.fakeroot
    pkgs.openssh
    sudo
  ];
} "fakeroot ${steps}"
