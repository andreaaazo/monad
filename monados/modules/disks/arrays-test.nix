# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  leg = set: n: "\"$TMPDIR/${set}-${toString n}\"";

  log =
    name: file: body:
    pkgs.writeShellScriptBin name ''
      echo "${name} $*" >>"$TMPDIR/${file}"
      ${body}
    '';

  mdadm = log "mdadm" "ran" ''
    if [[ $1 == --examine ]]; then
      exec grep Role "$2"
    fi
    [[ ! -e $TMPDIR/refuses || $2 != --run || $* == *" /dev/md/system $(<"$TMPDIR/refuses")" ]]
  '';

  answers = pkgs.callPackage ./answers.nix {
    inherit mdadm;
    coreutils = log "dd" "read" ''
      if grep --quiet mute "''${1#if=}"; then
        trap "" TERM
        ${pkgs.coreutils}/bin/sleep 60
      fi
      ! grep --quiet broken "''${1#if=}"
    '';
    util-linux = pkgs.writeShellScriptBin "blockdev" ''
      [[ $1 == --getsize64 && -f $2 ]] && echo 1000202273280
    '';
  };

  start =
    amount: fast:
    lib.getExe (
      pkgs.writeShellApplication {
        name = "start";
        inheritPath = false;
        runtimeInputs = [
          answers
          mdadm
          (log "timeout" "asked" ''exec ${pkgs.coreutils}/bin/timeout "$1" 5 "''${@:3}"'')
          (log "udevadm" "asked" "[[ -e \${*: -1} ]]")
          (log "sleep" "asked" "exec ${pkgs.coreutils}/bin/sleep 2")
          pkgs.coreutils
          pkgs.gnugrep
        ];
        text = import ./arrays.nix {
          inherit lib;
          disks = lib.genList (n: {
            device = "by-id/disk-${toString n}";
            legs = [
              (leg "fast" n)
              (leg "system" n)
            ];
          }) amount;
          inherit fast;
          screen = "\"$TMPDIR/screen\"";
          silent = "\"$TMPDIR/silent\"";
          system = lib.genList (leg "system") amount;
        };
      }
    );

  five = start 5 (lib.genList (leg "fast") 5);

  pair = start 2 (lib.genList (leg "fast") 2);

  alone = start 1 [ (leg "fast" 0) ];

  step = ": this start leaves it out, and changes nothing on it. Once it answers, sudo systemctl restart monad-disks-return.service brings it back, or its journal says why not.";

  used = "gave no answer in 90 seconds on a part of it: this start uses the rest, which no other disk holds, so leave it in.";
in
pkgs.runCommand "test-disks-arrays" { } ''
  set -o errexit -o nounset -o pipefail
  export RUNTIME_DIRECTORY=$TMPDIR/run
  mkdir "$RUNTIME_DIRECTORY"
  touch "$TMPDIR/screen"

  says() { printf '    Device Role : %s\n' "$2" >"$TMPDIR/$1"; }

  begin() {
    rm --recursive --force "$TMPDIR"/{fast,system}-* "$TMPDIR"/{asked,ran,read,refuses,said,silent}
    : >"$TMPDIR/screen"
  }

  expect() {
    if ! diff <(sed "s|$TMPDIR/||g; /--examine/d" "$TMPDIR/$1") - >&2; then
      echo "$2" >&2
      exit 1
    fi
  }

  named() {
    grep --quiet --fixed-strings -- "$1" "$TMPDIR/said" || {
      printf 'the start does not say: %s\n' "$1" >&2
      exit 1
    }
  }

  why="the start gives mdadm a disk that says no place in its array: md takes a spare that was away as a whole disk, and its old blocks are read as data"

  for set in system fast; do
    begin
    for each in system fast; do says "$each-0" "Active device 1"; done
    says "$set-1" spare
    mkdir "$TMPDIR/$set-2"
    touch "$TMPDIR/$set-3"
    ${five} 2>"$TMPDIR/said"
    named "$set-1 says no place in its array"
    for unread in 2 3 4; do
      named "$set-$unread is not here, or gives no answer, or its superblock does not read"
    done
    expect ran "$set: $why" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0
  mdadm --assemble --name=fast /dev/md/fast fast-0
  END
  done
  expect screen "a disk that answers with an error is called mute" </dev/null
  if [[ -e $TMPDIR/silent ]]; then
    echo "a disk that answers with an error is left to the status as mute" >&2
    exit 1
  fi

  begin
  for each in system fast; do
    says "$each-0" "Active device 0"
    says "$each-1" "Active device 1"
    echo mute >>"$TMPDIR/$each-3"
    says "$each-4" "Replacement device 1"
    echo broken >>"$TMPDIR/$each-4"
  done
  echo mute >>"$TMPDIR/system-1"
  says fast-2 spare
  ${five} 2>"$TMPDIR/said"
  expect ran "the start waits for a mute disk, uses a part of it, or leaves out a disk that has a place" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0 system-4
  mdadm --assemble --name=fast /dev/md/fast fast-0 fast-4
  END
  expect screen "the screen does not name each mute disk once, or its step" <<END
  <3>monad-disks: waiting up to 90 seconds for by-id/disk-1 by-id/disk-3. Leave the server on: it then starts without.
  <3>monad-disks: by-id/disk-1 gave no answer in 90 seconds${step}
  <3>monad-disks: by-id/disk-3 gave no answer in 90 seconds${step}
  END
  expect silent "the status does not know which disks gave no answer" <<<$'by-id/disk-1 out\nby-id/disk-3 out'
  sort --output="$TMPDIR/asked" "$TMPDIR/asked"
  expect asked "a disk is not asked, or has another time" <<END
  sleep 5
  $(for each in {fast,system}-{0..4}; do echo "timeout --signal=KILL 90 $BASH -o errexit -c ask"; done)
  $(for each in {fast,system}-{0..4}; do echo "udevadm wait --timeout=60 $each"; done)
  END
  sed --in-place '/fast-0/!d' "$TMPDIR/read"
  expect read "a disk is asked in other places, or not to write" <<END
  dd if=fast-0 of=/dev/null bs=8388608 count=1 iflag=direct skip=0B status=none
  dd if=fast-0 of=/dev/null bs=8388608 count=1 iflag=direct skip=1000193884672B status=none
  $(for each in {1..63}; do echo "dd if=fast-0 of=/dev/null bs=4096 count=1 iflag=direct skip=$((each * 15628156928))B status=none"; done)
  dd if=fast-0 of=fast-0 bs=4096 count=1 iflag=direct oflag=direct conv=notrunc,fsync status=none
  END

  begin
  for each in system fast; do
    for n in 0 1; do says "$each-$n" "Active device $n"; done
  done
  echo mute >>"$TMPDIR/fast-0"
  echo mute >>"$TMPDIR/system-1"
  ${pair} 2>"$TMPDIR/said"
  expect ran "the only disk that holds an array is left out" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0
  mdadm --assemble --name=fast /dev/md/fast fast-1
  END
  expect screen "a disk that the start uses is said out" <<END
  <3>monad-disks: waiting up to 90 seconds for by-id/disk-0 by-id/disk-1. Leave the server on: it then starts without.
  <3>monad-disks: by-id/disk-0 ${used}
  <3>monad-disks: by-id/disk-1 ${used}
  END
  expect silent "the status does not know that a disk that gave no answer is in use" <<<$'by-id/disk-0 used\nby-id/disk-1 used'

  begin
  for each in system fast; do
    for n in 0 1; do says "$each-$n" "Active device $n"; done
  done
  echo mute >>"$TMPDIR/fast-1"
  ${pair} 2>"$TMPDIR/said"
  expect ran "of two disks, the one with a mute part is used, or the good one is not" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0
  mdadm --assemble --name=fast /dev/md/fast fast-0
  END
  expect screen "a server of two disks does not say the step" <<END
  <3>monad-disks: waiting up to 90 seconds for by-id/disk-1. Leave the server on: it then starts without.
  <3>monad-disks: by-id/disk-1 gave no answer in 90 seconds${step}
  END

  begin
  for n in 1 2; do says "system-$n" "Active device $((n - 1))"; done
  says system-0 spare
  says fast-0 "Active device 0"
  echo "$TMPDIR/system-2" >"$TMPDIR/refuses"
  ${five}
  expect ran "apart, the disks do not start one by one, or a spare does: $why" <<END
  mdadm --assemble --run --name=system /dev/md/system system-1 system-2
  mdadm --assemble --run --name=system /dev/md/system system-1
  mdadm --assemble --run --name=system /dev/md/system system-2
  mdadm --assemble --name=fast /dev/md/fast fast-0
  END

  none="<3>monad-disks: no disk that answers holds the system: the server does not start, and tries again by itself."
  begin
  says system-0 spare
  if ${five}; then
    echo "a start with no disk to name should fail" >&2
    exit 1
  fi
  expect ran "with no disk to name, mdadm looks for its own: $why" </dev/null
  expect screen "the screen does not say why the server does not start" <<<"$none"

  begin
  says system-0 "Active device 0"
  echo mute >"$TMPDIR/fast-0"
  ! ${alone} || exit 1
  expect ran "a server of one disk does not start from the part that answers" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0
  END
  expect screen "a server of one disk gets a step that it does not have" <<END
  <3>monad-disks: waiting up to 90 seconds for by-id/disk-0. Leave the server on.
  <3>monad-disks: by-id/disk-0 ${used}
  END
  echo mute >>"$TMPDIR/system-0"
  : >"$TMPDIR/screen"
  ! ${alone} || exit 1
  expect screen "a server of one disk gets a step that it does not have" <<END
  <3>monad-disks: waiting up to 90 seconds for by-id/disk-0. Leave the server on.
  <3>monad-disks: by-id/disk-0 gave no answer in 90 seconds.
  $none
  END

  begin
  says system-0 "Active device 0"
  touch "$TMPDIR/refuses"
  if ${start 5 [ ]}; then
    echo "a start whose disks md refuses should fail" >&2
    exit 1
  fi
  rm "$TMPDIR/refuses" "$TMPDIR/screen"
  mkdir "$TMPDIR/screen"
  echo mute >"$TMPDIR/system-3"
  ${start 5 [ ]}
  touch "$out"
''
