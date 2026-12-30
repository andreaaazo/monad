# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloud-server,
  lib,
  runCommand,
  util-linux,
}:
runCommand "test-cloud-server" { nativeBuildInputs = [ util-linux ]; } ''
  run() {
    timeout 60 ${
      lib.getExe (cloud-server.override { folder = "/tmp"; })
    } 2>"$1" && status=0 || status=$?
    test "$status" = 64
    grep --quiet "^This runs on a cloud server" "$1"
  }

  run alone
  if grep "still works" alone; then
    echo "a run alone waits for another" >&2
    exit 1
  fi

  flock /tmp/lock sh -c 'touch held; sleep 5; touch ended' &
  until test -e held; do sleep 0.1; done
  run second
  test -e ended
  grep "still works" second
  touch "$out"
''
