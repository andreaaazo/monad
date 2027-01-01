# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  closureInfo,
  cloud-server,
  lib,
  nix,
  runCommand,
  util-linux,
  writeText,
}:
let
  here = lib.getExe (cloud-server.override { folder = "/tmp"; });

  both = writeText "both" "The system in memory holds this, and a cache offers it signed.\n";

  signed = writeText "signed" "Only a cache has this, signed.\n";

  unsigned = writeText "unsigned" "Only a cache has this, and nobody signed it.\n";

  spoiled = writeText "spoiled" "This is not what the system in memory was given.\n";
in
runCommand "test-cloud-server"
  {
    nativeBuildInputs = [
      nix
      util-linux
    ];
  }
  ''
    run() {
      timeout 60 ${here} 2>"$1" && status=0 || status=$?
      test "$status" = 64
      grep --quiet "^This runs on a cloud server" "$1"
    }

    run alone
    if grep "still works" alone; then
      echo "a run alone waits for another" >&2
      exit 1
    fi

    hold() {
      rm --force held ended
      flock /tmp/lock sh -c 'touch held; sleep 5; touch ended' &
      until test -e held; do sleep 0.1; done
    }

    hold
    run second
    test -e ended
    grep "still works" second

    export HOME=$PWD NIX_CONF_DIR=$PWD NIX_STATE_DIR=$PWD/pc
    export NIX_CONFIG="experimental-features = nix-command"
    nix-store --load-db <${
      closureInfo {
        rootPaths = [
          both
          signed
          unsigned
        ];
      }
    }/registration
    nix key generate-secret --key-name cache >secret
    nix store sign --key-file secret ${both} ${signed}
    nix copy --no-check-sigs --to "file://$PWD/cache" ${both} ${signed} ${unsigned}
    echo "Priority: 40" >>cache/nix-cache-info

    export NIX_STATE_DIR=$PWD/memory NIX_DAEMON_SOCKET_PATH=$PWD/socket
    nix-store --load-db <${closureInfo { rootPaths = [ both ]; }}/registration
    sed '2s/.*/${lib.fakeSha256}/' ${
      closureInfo { rootPaths = [ spoiled ]; }
    }/registration \
      | nix-store --load-db
    hold
    NIX_CONFIG="substituters = file://$PWD/cache
    trusted-public-keys = $(nix key convert-secret-to-public <secret)" \
      ${here} store --store "local?root=$PWD/disk" &
    until test -S socket; do
      kill -0 "$!"
      sleep 0.1
    done
    if ! test -e ended; then
      echo "The store of the disk opens while an earlier run still writes there." >&2
      exit 1
    fi

    take() {
      timeout 60 nix-store --store "unix://$PWD/socket" --realise "$1" >said 2>&1 \
        && taken=yes || taken=no
      cat said
      if [[ $taken != "$2" ]] || ! grep --quiet "$3" said; then
        echo "The disk takes $1: $taken, not $2, or Nix does not say: $3" >&2
        exit 1
      fi
    }

    take ${both} yes "copying path '${both}' to 'local://'"
    take ${signed} yes "copying path '${signed}' from 'file://"
    cmp ${both} disk${both}
    cmp ${signed} disk${signed}
    take ${unsigned} no "not signed by any of the keys"
    take ${spoiled} no "hash mismatch importing path '${spoiled}'"
    test ! -e disk${unsigned}
    test ! -e disk${spoiled}

    touch "$out"
  ''
