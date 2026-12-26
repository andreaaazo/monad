# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  leg = set: n: "\"$TMPDIR/${set}-${toString n}\"";

  start =
    fast:
    lib.getExe (
      pkgs.writeShellApplication {
        name = "start";
        inheritPath = false;
        runtimeInputs = [
          pkgs.coreutils
          (pkgs.writeShellScriptBin "udevadm" ''
            echo "udevadm $*" >>"$TMPDIR/ran"
            [[ ! -e $TMPDIR/slow ]]
          '')
          (pkgs.writeShellScriptBin "mdadm" ''
            if [[ $1 == --examine ]]; then
              exec cat "$2"
            fi
            echo "mdadm $*" >>"$TMPDIR/ran"
            [[ ! -e $TMPDIR/refuses || $2 != --run || $* == *" /dev/md/system $(<"$TMPDIR/refuses")" ]]
          '')
        ];
        text = import ./arrays.nix {
          inherit lib;
          disks = lib.genList (n: {
            device = "disk-${toString n}";
            legs = [
              (leg "fast" n)
              (leg "system" n)
            ];
          }) 5;
          inherit fast;
          screen = "\"$TMPDIR/screen\"";
          system = lib.genList (leg "system") 5;
        };
      }
    );

  both = start (lib.genList (leg "fast") 5);
in
pkgs.runCommand "test-disks-arrays" { } ''
  set -o errexit -o nounset -o pipefail

  says() { printf '    Device Role : %s\n' "$2" >"$TMPDIR/$1"; }

  begin() {
    rm --recursive --force "$TMPDIR"/{fast,system}-* "$TMPDIR"/{ran,refuses,screen,slow}
  }

  expect() {
    if ! diff <(sed "s|$TMPDIR/||g" "$TMPDIR/$1") - >&2; then
      echo "$2" >&2
      exit 1
    fi
  }

  why="the start gives mdadm a disk that says no place in its array: md takes a spare that was away as a whole disk, and its old blocks are read as data"

  for set in system fast; do
    begin
    for each in system fast; do says "$each-0" "Active device 1"; done
    says "$set-1" spare
    mkdir "$TMPDIR/$set-2"
    touch "$TMPDIR/$set-3"
    ${both} 2>"$TMPDIR/said"
    for said in "1 says no place in its array" "2 is not here, or its superblock does not read"; do
      grep --quiet --fixed-strings "$set-$said" "$TMPDIR/said" || {
        echo "the start calls a disk that does not read a spare, or does not name it" >&2
        exit 1
      }
    done
    expect ran "$set: $why" <<END
  udevadm wait --timeout=5 fast-0 system-0 fast-1 system-1 fast-2 system-2 fast-3 system-3 fast-4 system-4
  mdadm --assemble --run --name=system /dev/md/system system-0
  mdadm --assemble --name=fast /dev/md/fast fast-0
  END
  done

  begin
  for each in system fast; do
    says "$each-1" "Active device 0"
    says "$each-3" "Replacement device 1"
  done
  says fast-2 spare
  touch "$TMPDIR/slow"
  ${both}
  expect ran "the start leaves out a disk that has a place" <<END
  udevadm wait --timeout=5 fast-0 system-0 fast-1 system-1 fast-2 system-2 fast-3 system-3 fast-4 system-4
  udevadm wait --timeout=55 fast-0 system-0 fast-1 system-1 fast-2 system-2 fast-3 system-3 fast-4 system-4
  mdadm --assemble --run --name=system /dev/md/system system-1 system-3
  mdadm --assemble --name=fast /dev/md/fast fast-1 fast-3
  END
  expect screen "the screen does not name the disks that are missing" <<END
  <3>monad-disks: waiting up to a minute for disk-0 disk-2 disk-4. Leave the server on: it then starts without.
  END

  begin
  says system-0 spare
  says system-1 "Active device 0"
  says system-2 "Active device 1"
  says fast-0 "Active device 0"
  echo "$TMPDIR/system-2" >"$TMPDIR/refuses"
  touch "$TMPDIR/slow"
  mkdir "$TMPDIR/screen"
  ${both}
  expect ran "apart, the disks do not start one by one, or a spare does: $why" <<END
  udevadm wait --timeout=5 fast-0 system-0 fast-1 system-1 fast-2 system-2 fast-3 system-3 fast-4 system-4
  udevadm wait --timeout=55 fast-0 system-0 fast-1 system-1 fast-2 system-2 fast-3 system-3 fast-4 system-4
  mdadm --assemble --run --name=system /dev/md/system system-1 system-2
  mdadm --assemble --run --name=system /dev/md/system system-1
  mdadm --assemble --run --name=system /dev/md/system system-2
  mdadm --assemble --name=fast /dev/md/fast fast-0
  END

  begin
  says system-0 spare
  if ${both}; then
    echo "a start with no disk to name should fail" >&2
    exit 1
  fi
  expect ran "with no disk to name, mdadm looks for its own: $why" <<END
  udevadm wait --timeout=5 fast-0 system-0 fast-1 system-1 fast-2 system-2 fast-3 system-3 fast-4 system-4
  END

  begin
  says system-0 "Active device 0"
  touch "$TMPDIR/refuses"
  if ${start [ ]}; then
    echo "a start whose disks md refuses should fail" >&2
    exit 1
  fi
  rm "$TMPDIR/refuses"
  ${start [ ]}
  touch "$out"
''
