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
      exec grep "Role\|Events\|State\|Time\|UUID" "$2"
    fi
    [[ ! -e $TMPDIR/refuses || $* != *" /dev/md/system "* || $* == *" /dev/md/system $(<"$TMPDIR/refuses")" ]]
  '';

  hangs = pkgs.writeShellScript "hangs" ''
    trap "" TERM
    if [[ -n ''${leg:-} ]]; then
      touch "$TMPDIR/hangs/''${leg##*/}"
      until [[ -s $TMPDIR/reminder ]] && ! kill -0 "$(<"$TMPDIR/reminder")"; do
        ${pkgs.coreutils}/bin/sleep 0.1
      done
    fi
    kill -ALRM "$timer"
    exec ${pkgs.coreutils}/bin/sleep 60
  '';

  timeout = ''
    if [[ -n ''${leg:-} ]]; then echo $$ >"$TMPDIR/timers/''${leg##*/}"; fi
    export timer=$$
    exec ${pkgs.coreutils}/bin/timeout "$1" 300 "''${@:3}"
  '';

  sleep = questions: ''
    while kill -0 "$PPID"; do
      hung=0 over=0
      for timer in "$TMPDIR"/timers/*; do
        if [[ -e $TMPDIR/hangs/''${timer##*/} ]]; then
          hung=$((hung + 1))
        elif [[ -s $timer ]] && ! kill -0 "$(<"$timer")"; then
          over=$((over + 1))
        fi
      done
      if ((hung + over == ${toString questions})); then
        echo "$PPID" >"$TMPDIR/reminder"
        exit "$((hung == 0))"
      fi
      ${pkgs.coreutils}/bin/sleep 0.1
    done
  '';

  dd = ''
    if grep --quiet mute "''${1#if=}"; then exec ${hangs}; fi
    if [[ $2 == */run/* ]]; then
      if grep --quiet uncopied "''${1#if=}"; then exit 1; fi
      if grep --quiet stuck "''${1#if=}"; then exec ${hangs}; fi
      exec ${pkgs.coreutils}/bin/cp "''${1#if=}" "''${2#of=}"
    fi
    ! grep --quiet broken "''${1#if=}"
  '';

  udevadm = ''
    leg=''${*: -1} limit=90
    if [[ $* =~ --timeout=([0-9]+) ]]; then limit=''${BASH_REMATCH[1]}; fi
    if [[ -e $leg.late ]] && ((limit >= 70)); then mv "$leg.late" "$leg"; fi
    if [[ ! -e $leg ]] && ((limit < 90)); then exit 1; fi
    if [[ ! -e $leg ]]; then exec ${hangs}; fi
  '';

  answers = pkgs.callPackage ./answers.nix {
    inherit mdadm;
    coreutils = log "dd" "read" dd;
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
          (log "dd" "read" dd)
          (log "monad-arrays" "judged"
            ''exec ${pkgs.runtimeShell} "$TMPDIR/program" "$@"''
          )
          (log "timeout" "asked" timeout)
          (log "udevadm" "asked" udevadm)
          (log "sleep" "asked" (sleep (if fast == [ ] then amount else 2 * amount)))
          pkgs.coreutils
          pkgs.gnugrep
        ];
        text = import ./arrays.nix {
          inherit lib;
          behind = "\"$TMPDIR/behind\"";
          chosen = "\"$TMPDIR/chosen\"";
          disks = lib.genList (n: {
            device = "by-id/disk-${toString n}";
            legs = lib.optional (fast != [ ]) (leg "fast" n) ++ [ (leg "system" n) ];
          }) amount;
          inherit fast;
          ids = "ids";
          ran = "\"$TMPDIR/wrote\"";
          screen = "\"$TMPDIR/screen\"";
          silent = "\"$TMPDIR/silent\"";
          system = lib.genList (leg "system") amount;
          words = "\"$TMPDIR/words\"";
        };
      }
    );

  five = start 5 (lib.genList (leg "fast") 5);

  trio = start 3 (lib.genList (leg "fast") 3);

  pair = start 2 (lib.genList (leg "fast") 2);

  bare = start 2 [ ];

  alone = start 1 [ (leg "fast" 0) ];

  step = ": this start leaves it out, and changes nothing on it. Once it answers, sudo systemctl restart monad-disks-return.service brings it back, or its journal says why not.";

  used = "gave no answer in 90 seconds on a part of it: this start uses the rest, which no other disk holds, so leave it in.";
in
pkgs.runCommand "test-disks-arrays" { } ''
  set -o errexit -o nounset -o pipefail
  export RUNTIME_DIRECTORY=$TMPDIR/run
  mkdir "$RUNTIME_DIRECTORY"
  touch "$TMPDIR/screen"

  failureHook() {
    printf 'this failed: %s. The start said:\n' "$tried" >&2
    cat "$TMPDIR/said" >&2
  }

  says() {
    local array=5
    if [[ $1 == fast-* ]]; then array=fa; fi
    printf '    Device Role : %s\n     Array UUID : %s:%s\n' "$2" "$array" "''${3:-0}" >"$TMPDIR/$1"
  }

  begin() {
    tried=$1
    rm --recursive --force "$TMPDIR"/{fast,system}-* "$TMPDIR"/{asked,behind,chosen,judged,program,ran,read,refuses,said,silent,wrote}
    : >"$TMPDIR/behind"
    : >"$TMPDIR/screen"
    echo quiet >"$TMPDIR/words"
  }

  starts() {
    local code=0
    rm --recursive --force "$TMPDIR"/{hangs,reminder,timers}
    mkdir "$TMPDIR"/{hangs,timers}
    "$2" 2>"$TMPDIR/said" || code=$?
    if ((code != $1)); then
      echo "the start ends with $code, not with $1" >&2
      exit 1
    fi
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

  for late in fast system; do
    begin "a $late leg that opens late"
    for each in system fast; do
      for n in 0 1; do says "$each-$n" "Active device $n"; done
    done
    mv "$TMPDIR/$late-1" "$TMPDIR/$late-1.late"
    starts 0 ${pair}
    expect ran "a $late leg that opens after 70 of the 90 seconds is left out" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0 system-1
  mdadm --assemble --run --name=fast /dev/md/fast fast-0 fast-1
  END
  done

  insists="the start insists on fast disks that are not all here, or waits for one that is"
  while IFS='|' read -r what file edit fast; do
    begin "$what"
    for each in system fast; do
      for n in 0 1; do says "$each-$n" "Active device $n"; done
    done
    sed --in-place "$edit" "$TMPDIR/$file"
    starts 0 ${pair}
    expect ran "$what: $insists" < <(
      echo "mdadm --assemble --run --name=system /dev/md/system system-0''${fast##*,}"
      echo "mdadm --assemble ''${fast%,*}"
    )
  done <<'END'
  a cut as a disk enters the fast data|fast-1|s/Active device 1/spare/|--run --name=fast /dev/md/fast fast-0, system-1
  a fast disk with no word on its array|fast-1|/UUID/d|--name=fast /dev/md/fast fast-0 fast-1, system-1
  a fast disk of another array|fast-1|s/fa:0/fa:1/|--name=fast /dev/md/fast fast-0 fast-1, system-1
  a disk that is mute on its other part|system-1|$ a mute|--name=fast /dev/md/fast fast-0,
  END

  why="the start gives mdadm a disk that says no place in its array: md takes a spare that was away as a whole disk, and its old blocks are read as data"

  for set in system fast; do
    begin "a spare of $set, and disks that do not read"
    for each in system fast; do says "$each-0" "Active device 1"; done
    says "$set-1" spare
    mkdir "$TMPDIR/$set-2"
    touch "$TMPDIR/$set-3"
    starts 0 ${five}
    named "$set-1 says no place in its array"
    for unread in 2 3 4; do
      named "$set-$unread is not here, or gives no answer, or its superblock does not read"
    done
    expect ran "$set: $why" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0
  mdadm --assemble --name=fast /dev/md/fast fast-0
  END
  done
  expect screen "a disk that answers with an error, or that does not open, is called mute" <<END
  <3>monad-disks: waiting up to 90 seconds for by-id/disk-1 by-id/disk-2 by-id/disk-3 by-id/disk-4. Leave the server on: it then starts without.
  END
  if [[ -e $TMPDIR/silent ]]; then
    echo "a disk that answers with an error is left to the status as mute" >&2
    exit 1
  fi

  begin "mute disks, one with a part that answers"
  for each in system fast; do
    says "$each-0" "Active device 0"
    says "$each-1" "Active device 1"
    echo mute >>"$TMPDIR/$each-3"
    says "$each-4" "Replacement device 1"
    echo broken >>"$TMPDIR/$each-4"
  done
  echo mute >>"$TMPDIR/system-1"
  says fast-2 spare
  starts 0 ${five}
  expect ran "the start waits for a mute disk, uses a part of it, or leaves out a disk that has a place" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0 system-4
  mdadm --assemble --name=fast /dev/md/fast fast-0 fast-4
  END
  expect screen "the screen does not name each mute disk once, or its step" <<END
  <3>monad-disks: waiting up to 90 seconds for by-id/disk-1 by-id/disk-2 by-id/disk-3. Leave the server on: it then starts without.
  <3>monad-disks: by-id/disk-1 gave no answer in 90 seconds${step}
  <3>monad-disks: by-id/disk-3 gave no answer in 90 seconds${step}
  END
  expect silent "the status does not know which disks gave no answer" <<<$'by-id/disk-1 out\nby-id/disk-3 out'
  sort --output="$TMPDIR/asked" "$TMPDIR/asked"
  expect asked "a disk is not asked, or has another time" <<END
  sleep 5
  timeout --signal=KILL 5 monad-arrays fast-0.md fast-4.md --
  $(for each in {fast,system}-{0..4}; do echo "timeout --signal=KILL 90 $BASH -o errexit -c ask"; done)
  $(for each in {fast,system}-{0..4}; do echo "udevadm wait $each"; done)
  END
  sed --in-place '/fast-0/!d' "$TMPDIR/read"
  expect read "a disk is asked in other places, or not to write" <<END
  dd if=fast-0 of=/dev/null bs=8388608 count=1 iflag=direct skip=0B status=none
  dd if=fast-0 of=/dev/null bs=8388608 count=1 iflag=direct skip=1000193884672B status=none
  $(for each in {1..63}; do echo "dd if=fast-0 of=/dev/null bs=4096 count=1 iflag=direct skip=$((each * 15628156928))B status=none"; done)
  dd if=fast-0 of=fast-0 bs=4096 count=1 iflag=direct oflag=direct conv=notrunc,fsync status=none
  dd if=fast-0 of=run/fast-0.md bs=4096 skip=1 count=1 iflag=direct status=none
  END

  begin "two disks, each with a mute part"
  for each in system fast; do
    for n in 0 1; do says "$each-$n" "Active device $n"; done
  done
  echo mute >>"$TMPDIR/fast-0"
  echo mute >>"$TMPDIR/system-1"
  starts 0 ${pair}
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

  for opens in early late; do
    begin "a mute part that opens $opens"
    for each in system fast; do
      for n in 0 1; do says "$each-$n" "Active device $n"; done
    done
    echo mute >>"$TMPDIR/fast-1"
    if [[ $opens == late ]]; then mv "$TMPDIR/fast-1" "$TMPDIR/fast-1.late"; fi
    starts 0 ${pair}
    expect ran "of two disks, the one with a mute part, open $opens, is used, or the good one is not" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0
  mdadm --assemble --name=fast /dev/md/fast fast-0
  END
    expect screen "a server of two disks does not say the step" <<END
  <3>monad-disks: waiting up to 90 seconds for by-id/disk-1. Leave the server on: it then starts without.
  <3>monad-disks: by-id/disk-1 gave no answer in 90 seconds${step}
  END
  done

  begin "a leg that never opens"
  for n in 0 1; do says "system-$n" "Active device $n"; done
  says fast-0 "Active device 0"
  starts 0 ${pair}
  expect ran "a disk with one leg that never opens is left out whole" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0 system-1
  mdadm --assemble --name=fast /dev/md/fast fast-0
  END

  begin "disks that start only one by one"
  for n in 1 2; do says "system-$n" "Active device $((n - 1))"; done
  says system-0 spare
  says fast-0 "Active device 0"
  echo "$TMPDIR/system-2" >"$TMPDIR/refuses"
  starts 0 ${five}
  expect ran "apart, the disks do not start one by one, or a spare does: $why" <<END
  mdadm --assemble --run --name=system /dev/md/system system-1 system-2
  mdadm --assemble --run --name=system /dev/md/system system-1
  mdadm --assemble --run --name=system /dev/md/system system-2
  mdadm --assemble --name=fast /dev/md/fast fast-0
  END

  none="<3>monad-disks: no disk that answers holds the system: the server does not start, and tries again by itself. If it never does, check the cables of its disks. Then turn Secure Boot off, start it from the USB stick of the installer and run installer open, to read what the disks still hold."
  begin "no disk to name"
  says system-0 spare
  says fast-0 "Active device 0"
  starts 1 ${five}
  expect ran "with no disk to name, mdadm looks for its own: $why" </dev/null
  expect screen "the screen does not say why the server does not start" <<END
  <3>monad-disks: waiting up to 90 seconds for by-id/disk-1 by-id/disk-2 by-id/disk-3 by-id/disk-4. Leave the server on: it then starts without.
  $none
  END

  begin "a disk that gives no answer once it said its place"
  says system-0 "Active device 0"
  echo stuck >>"$TMPDIR/system-0"
  starts 1 ${alone}
  expect ran "a disk that says its place, then gives no answer, is used" </dev/null

  begin "a server of one disk"
  says system-0 "Active device 0"
  echo mute >"$TMPDIR/fast-0"
  starts 1 ${alone}
  expect ran "a server of one disk does not start from the part that answers" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0
  END
  expect screen "a server of one disk gets a step that it does not have" <<END
  <3>monad-disks: waiting up to 90 seconds for by-id/disk-0. Leave the server on.
  <3>monad-disks: by-id/disk-0 ${used}
  END
  echo mute >>"$TMPDIR/system-0"
  : >"$TMPDIR/screen"
  starts 1 ${alone}
  expect screen "a server of one disk gets a step that it does not have" <<END
  <3>monad-disks: waiting up to 90 seconds for by-id/disk-0. Leave the server on.
  <3>monad-disks: by-id/disk-0 gave no answer in 90 seconds.
  $none
  END

  mkdir by-id ids
  for n in 0 1 2; do
    touch "by-id/disk-$n-part1"
    ln "by-id/disk-$n-part1" "ids/$n"
  done
  while IFS='|' read -r what states words program judged chosen used; do
    begin "$what"
    read -r -a states <<<"$states"
    for n in 0 1; do
      says "system-$n" "Active device $n"
      printf '    Array State : %s (\n         Events : %s\n' "''${states[2 * n]}" "''${states[2 * n + 1]}" >>"$TMPDIR/system-$n"
    done
    echo "quiet $words rdinit=/monad-guard" >"$TMPDIR/words"
    echo "$program" >"$TMPDIR/program"
    if [[ $what == "md refuses "* ]]; then echo "$TMPDIR/''${used##*;}" >"$TMPDIR/refuses"; fi
    starts 0 ${bare}
    expect judged "$what: the program is asked of other disks" < <(tr ';' '\n' <<<"$judged" | sed "s/^/monad-arrays /")
    expect ran "$what: the server starts from other disks" < <(tr ';' '\n' <<<"$used" | sed "s|^|mdadm --assemble --run --name=system /dev/md/system |")
    expect chosen "$what: the start says another reason" <<<"$chosen"
    expect screen "$what: the screen does not say whether the menu was heard" < <(
      if [[ $what == *"disk of the menu" ]]; then
        echo "<3>monad-disks: the disk chosen in the menu did not start alone: it gives no answer, another disk went on from it, or its data could not be judged. This start chose its disks by itself: if it stops, restart the server."
      fi
    )
  done <<'END'
  no word|A. 7 .A 9||echo system-1.md|system-0.md system-1.md --|latest|system-1
  the disks of the version|A. 7 .A 9|monad.disks=0|echo system-0.md|system-0.md -- system-1.md|version|system-0
  both hold the version|AA 9 AA 8|monad.disks=1,0|printf '%s\n' system-0.md system-1.md|system-0.md system-1.md --|version|system-0 system-1
  one in line that lacks the version|AA 8 AA 9|monad.disks=0|printf '%s\n' system-0.md system-1.md|system-0.md -- system-1.md|version|system-0 system-1
  another disk, chosen in the menu|A. 7 .A 9|monad.disks=1 monad.disk=0|echo "$1"|system-1.md -- system-0.md;system-0.md -- system-1.md|menu|system-0
  the usual disk, chosen in the menu|A. 7 .A 9|monad.disks=1 monad.disk=1|echo "$1"|system-1.md -- system-0.md;system-1.md -- system-0.md|version|system-1
  no answer from the disk of the menu|A. 7 .A 9|monad.disks=1 monad.disk=5|[[ $1 != -- ]] && echo "$1"|system-1.md -- system-0.md;-- system-0.md system-1.md|version|system-1
  md refuses the disk of the menu|A. 7 .A 9|monad.disks=1 monad.disk=0|echo "$1"|system-1.md -- system-0.md;system-0.md -- system-1.md|mdadm|system-0;system-1
  the disk of the version is not here|A. 7 .A 9|monad.disks=5|[[ $1 != -- ]] && echo system-1.md|-- system-0.md system-1.md;system-0.md system-1.md --|latest|system-1
  the program breaks|A. 7 .A 9|monad.disks=0|echo system-0.md; exit 1|system-0.md -- system-1.md;system-0.md system-1.md --|mdadm|system-1
  the program hangs|A. 7 .A 9||echo system-0.md; ${hangs}|system-0.md system-1.md --|mdadm|system-1
  the program says nothing|A. 7 .A 9||true|system-0.md system-1.md --|mdadm|system-1
  the program names a stranger|A. 7 .A 9||echo system-10.md|system-0.md system-1.md --|mdadm|system-1
  the program names the other half|A. 7 .A 9|monad.disks=0|echo system-1.md|system-0.md -- system-1.md;system-0.md system-1.md --|latest|system-1
  the program names the one that wrote first|A. 7 .A 9||echo system-0.md|system-0.md system-1.md --|mdadm|system-1
  the program names a disk that is only old|AA 7 AA 9|monad.disks=0|echo system-0.md|system-0.md -- system-1.md;system-0.md system-1.md --|mdadm|system-1
  the program names a disk that is only old, beside one that comes back|AR 7 AA 9|monad.disks=0|echo system-0.md|system-0.md -- system-1.md;system-0.md system-1.md --|mdadm|system-1
  md refuses it|A. 7 .A 9||echo system-1.md|system-0.md system-1.md --|alone|system-1;system-1;system-0
  END

  while IFS='|' read -r what older words program refuses judged chosen used; do
    begin "$what"
    for each in system fast; do
      for n in 0 1; do says "$each-$n" "Active device $n"; done
      says "$each-2" "Active device 0" 1
    done
    printf '    Array State : %s (\n         Events : 7\n' "$older" >>"$TMPDIR/system-0"
    printf '    Array State : AA (\n         Events : 8\n' >>"$TMPDIR/system-1"
    printf '    Array State : A. (\n         Events : 90\n' >>"$TMPDIR/system-2"
    echo "quiet $words" >"$TMPDIR/words"
    echo "$program" >"$TMPDIR/program"
    if [[ -n $refuses ]]; then echo "$TMPDIR/$refuses" >"$TMPDIR/refuses"; fi
    starts 0 ${trio}
    if [[ $used == *,*\ * ]]; then judged+=";fast-0.md fast-1.md --"; fi
    expect judged "$what: the program is asked of other disks" < <(tr ';' '\n' <<<"$judged" | sed "s/^/monad-arrays /")
    expect ran "$what: the server starts from the disk of another one, or mixes their arrays" < <(
      tr ';' '\n' <<<"''${used%,*}" | sed "s|^|mdadm --assemble --run --name=system /dev/md/system |"
      echo "mdadm --assemble --name=fast /dev/md/fast ''${used##*,}"
    )
    expect chosen "$what: the start says another reason" <<<"$chosen"
    for n in 0 1 2; do
      if [[ ''${used##*,} != *"fast-$n"* ]]; then
        named "fast-$n is on a disk whose system is of another array: this start leaves it out"
      fi
    done
  done <<'END'
  the disk of another server, written more|AA|monad.disks=0,1|printf '%s\n' system-0.md system-1.md||system-0.md system-1.md -- system-2.md|version|system-0 system-1,fast-0 fast-1
  the same, beside a disk of the version that is old|A.|monad.disks=0|[[ $2 != -- ]] && echo system-1.md||system-0.md -- system-1.md system-2.md;system-0.md system-1.md -- system-2.md|latest|system-1,fast-0 fast-1
  the same, and the program breaks|AA|monad.disks=1|exit 1|system-1|system-1.md -- system-0.md system-2.md;system-0.md system-1.md -- system-2.md|mdadm|system-1,fast-0 fast-1
  the same, with no word of the menu|AA||echo system-2.md||system-0.md system-1.md system-2.md --|latest|system-2,fast-2
  the same, with no word, and the program breaks|AA||exit 1|system-2|system-0.md system-1.md system-2.md --|mdadm|system-2,fast-2
  the disk of another server, chosen in the menu|AA|monad.disks=0,1 monad.disk=2|if [[ $2 == -- ]]; then echo system-2.md; else printf '%s\n' system-0.md system-1.md; fi||system-0.md system-1.md -- system-2.md;system-2.md -- system-0.md system-1.md|menu|system-2,fast-2
  END

  while IFS='|' read -r what first second used late; do
    begin "$what, and the program breaks"
    for each in system fast; do
      says "$each-0" "Active device 0"
      says "$each-1" "Active device 1"
      printf '    Update Time : Sat Dec 19 09:30:%s 2026\n         Events : %s\n    Array State : %s (\n' $first >>"$TMPDIR/$each-0"
      printf '    Update Time : Sat Dec 19 09:30:%s 2026\n         Events : %s\n    Array State : %s (\n' $second >>"$TMPDIR/$each-1"
    done
    echo "exit 1" >"$TMPDIR/program"
    starts 0 ${pair}
    expect ran "$what: without the program, the start joins disks that no update wrote together, or parts two that one did" <<END
  mdadm --assemble --run --name=system /dev/md/system ''${used//disk/system}
  mdadm --assemble --run --name=fast /dev/md/fast ''${used//disk/fast}
  END
    expect behind "$what: the status does not know the disk that a cut may have left behind" < <(
      if [[ -n $late ]]; then printf '%s\n' "''${late/disk/system} by-id/$late" "''${late/disk/fast} by-id/$late"; fi
    )
  done <<'END'
  one update|00 9 AA|00 9 AA|disk-0 disk-1|
  one count, another second|00 9 AA|01 9 AA|disk-0|
  one second, another count|00 9 AA|00 10 AA|disk-1|disk-0
  the same, the first ahead|00 10 AA|00 9 AA|disk-0|disk-1
  one second and count, another state|00 9 AA|00 9 .A|disk-0|
  two counts apart|00 9 AA|00 11 AA|disk-1|
  a disk that md threw out|00 9 AA|00 10 .A|disk-1|
  END

  for count in 9 10; do
    begin "the disk of another server, that counts $count in the same second, and the program breaks"
    for each in system fast; do
      for n in 0 1; do
        says "$each-$n" "Active device $n" "$n"
        printf '    Update Time : Sat Dec 19 09:30:00 2026\n         Events : %s\n    Array State : AA (\n' "$((n ? count : 9))" >>"$TMPDIR/$each-$n"
      done
    done
    echo "exit 1" >"$TMPDIR/program"
    starts 0 ${pair}
    expect ran "$tried: it is joined to ours" <<END
  mdadm --assemble --run --name=system /dev/md/system system-$((count - 9))
  mdadm --assemble --name=fast /dev/md/fast fast-$((count - 9))
  END
    expect behind "$tried: it is said one write apart from ours" </dev/null
  done

  while IFS='|' read -r what counts used late; do
    begin "$what"
    read -r -a counts <<<"$counts"
    for n in 0 1 2; do
      says "system-$n" "Active device $n"
      printf '         Events : %s\n    Array State : AAA (\n' "''${counts[n]}" >>"$TMPDIR/system-$n"
    done
    if [[ $what == *breaks ]]; then
      echo "exit 1" >"$TMPDIR/program"
    else
      echo "printf '%s\n' system-0.md system-1.md" >"$TMPDIR/program"
    fi
    starts 0 ${start 3 [ ]}
    expect ran "$what: it starts with the others, or one of these is left out" <<<"mdadm --assemble --run --name=system /dev/md/system $used"
    expect behind "$what: the status does not know it, or knows one that is no such disk" < <(
      if [[ -n $late ]]; then echo "system-2 by-id/disk-2"; fi
    )
  done <<'END'
  a third disk that a cut left behind, and the program breaks|10 10 9|system-0 system-1|yes
  a third disk behind the second of two that a cut parted|10 11 10|system-0 system-1|yes
  a third disk ahead of the second of two that a cut parted|11 10 11|system-0 system-1|yes
  a third disk two counts behind the second|10 11 9|system-0 system-1|
  a third disk that counts as the two in use|10 10 10|system-0 system-1|
  END

  begin "md refuses the first of two that one update wrote"
  for n in 0 1; do
    says "system-$n" "Active device $n"
    printf '         Events : 10\n    Array State : AA (\n' >>"$TMPDIR/system-$n"
  done
  echo "exit 1" >"$TMPDIR/program"
  echo "$TMPDIR/system-1" >"$TMPDIR/refuses"
  starts 0 ${bare}
  expect chosen "$tried: the start calls the other one older" <<<mdadm

  begin "md refuses the disk one count ahead"
  for n in 0 1; do
    says "system-$n" "Active device $n"
    printf '         Events : %s\n    Array State : AA (\n' "$((n + 9))" >>"$TMPDIR/system-$n"
  done
  echo "exit 1" >"$TMPDIR/program"
  echo "$TMPDIR/system-0" >"$TMPDIR/refuses"
  starts 0 ${bare}
  expect behind "$tried: the status does not know it" <<<"system-1 by-id/disk-1"
  expect chosen "$tried: the start calls the older one the one written last" <<<alone

  while IFS='|' read -r what edits program judged run used left; do
    begin "$what"
    for each in system fast; do
      for n in 0 1 2; do says "$each-$n" "Active device $n"; done
    done
    for edit in $edits; do sed --in-place "''${edit#*:}" "$TMPDIR/''${edit%%:*}"; done
    echo "$program" >"$TMPDIR/program"
    touch "$TMPDIR/judged"
    starts 0 ${trio}
    sed --in-place '/system/d' "$TMPDIR/ran"
    expect judged "$what: the program is not asked of the fast disks, or of others" < <(
      if [[ -n $judged ]]; then echo "monad-arrays $judged --"; fi
    )
    expect ran "$what: the fast data start from disks that did not run together" <<<"mdadm --assemble $run--name=fast /dev/md/fast $used"
    if [[ $left == mdadm ]]; then
      named "the fast disks that ran together could not be judged: this start takes those that mdadm shows written last by one update"
    elif [[ -n $left ]]; then
      named "$left: nothing shows that it ran to the end with the fast disks that this start uses, so it is left out"
    elif grep "nothing shows\|fast disks that ran together could not" "$TMPDIR/said"; then
      echo "$what: the start says a fault that is not there" >&2
      exit 1
    fi
  done <<'END'
  fast disks that ran together||printf '%s\n' "$1" "$2" "$3"|fast-0.md fast-1.md fast-2.md|--run |fast-0 fast-1 fast-2|
  two halves of the fast data||printf '%s\n' "$1" "$3"|fast-0.md fast-1.md fast-2.md|--run |fast-0 fast-2|fast-1
  the same, a disk away|fast-0:d|echo "$1"|fast-1.md fast-2.md||fast-1|fast-2
  the program breaks on the fast data||echo "$1"; exit 1|fast-0.md fast-1.md fast-2.md|--run |fast-0 fast-1 fast-2|mdadm
  the program hangs on the fast data||echo "$1"; ${hangs}|fast-0.md fast-1.md fast-2.md|--run |fast-0 fast-1 fast-2|mdadm
  the program says nothing of the fast data||true|fast-0.md fast-1.md fast-2.md|--run |fast-0 fast-1 fast-2|mdadm
  the program names a stranger to the fast data||echo fast-10.md|fast-0.md fast-1.md fast-2.md|--run |fast-0 fast-1 fast-2|mdadm
  a fast disk of another array, beside two halves|fast-2:s/fa:0/fa:1/|echo "$1"|||fast-0 fast-1 fast-2|
  one fast disk alone|fast-0:d fast-1:d|exit 1|||fast-2|
  END

  begin "when each disk was written"
  for n in 0 1 2 3; do says "system-$n" "Active device $n"; done
  says system-4 spare
  for n in 1 2 3 4; do echo "         Events : $((n + 7))" >>"$TMPDIR/system-$n"; done
  for n in 0 3 4; do echo "    Update Time : Sat Dec 19 09:3$n:00 2026" >>"$TMPDIR/system-$n"; done
  echo "    Update Time : no time" >>"$TMPDIR/system-1"
  echo mute >>"$TMPDIR/system-0"
  says fast-2 "Active device 0"
  printf '    Update Time : Sat Dec 19 09:32:00 2026\n         Events : 7\n' >>"$TMPDIR/fast-2"
  starts 0 ${five}
  expect wrote "the start does not name each disk, says when one was written that did not say it, or not of the one that did" <<END
  fast-0 by-id/disk-0
  system-0 by-id/disk-0
  fast-1 by-id/disk-1
  system-1 by-id/disk-1
  fast-2 by-id/disk-2
  system-2 by-id/disk-2
  fast-3 by-id/disk-3
  system-3 by-id/disk-3
  fast-4 by-id/disk-4
  system-4 by-id/disk-4
  system-3 by-id/disk-3 1797672780 10
  fast-2 by-id/disk-2 1797672720 7
  END

  begin "the disk of the menu, beside one that comes back to it"
  while read -r n state events; do
    says "system-$n" "Active device $n"
    printf '    Array State : %s (\n         Events : %s\n' "$state" "$events" >>"$TMPDIR/system-$n"
  done <<'END'
  0 AAA 8
  1 AA. 9
  2 ..A 12
  END
  echo monad.disk=1 >"$TMPDIR/words"
  echo "printf '%s\n' system-0.md system-1.md" >"$TMPDIR/program"
  starts 0 ${start 3 [ ]}
  expect chosen "the disk of the menu is taken for an old one, by what a disk behind it says" <<<menu
  expect ran "the disk of the menu starts without the one that comes back to it" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0 system-1
  END

  begin "fast disks that do not open"
  for n in 0 1; do says "system-$n" "Active device $n"; done
  starts 1 ${pair}
  expect chosen "a start whose fast disks do not open does not say why it runs from these disks" <<<mdadm
  named "could not be judged, or did not start: this start takes those that mdadm shows written last by one update, then each alone"

  begin "the time of the program"
  says system-0 "Active device 0"
  says system-1 "Active device 1"
  printf '    Array State : A. (\n         Events : 7\n' >>"$TMPDIR/system-0"
  printf '    Array State : .A (\n         Events : 9\n' >>"$TMPDIR/system-1"
  echo "echo system-1.md" >"$TMPDIR/program"
  starts 0 ${bare}
  if ! grep --quiet --line-regexp "timeout --signal=KILL 5 monad-arrays system-0.md system-1.md --" "$TMPDIR/asked"; then
    echo "the program has no time to end in" >&2
    exit 1
  fi

  begin "a superblock that is not copied"
  says system-0 "Active device 0"
  says system-1 "Active device 1"
  echo uncopied >>"$TMPDIR/system-1"
  echo "echo system-0.md" >"$TMPDIR/program"
  starts 0 ${bare}
  expect ran "a disk that does not say how far it wrote is judged, or one whose superblock is not copied is left out" <<END
  mdadm --assemble --run --name=system /dev/md/system system-0 system-1
  END

  begin "disks that md refuses"
  says system-0 "Active device 0"
  printf '    Update Time : Sat Dec 19 09:30:00 2026\n         Events : 7\n' >>"$TMPDIR/system-0"
  touch "$TMPDIR/refuses"
  starts 1 ${start 5 [ ]}
  tried="a screen and a note that cannot be written"
  rm "$TMPDIR/refuses" "$TMPDIR/screen" "$TMPDIR/wrote"
  mkdir "$TMPDIR/screen" "$TMPDIR/wrote"
  echo mute >"$TMPDIR/system-3"
  starts 0 ${start 5 [ ]}
  touch "$out"
''
