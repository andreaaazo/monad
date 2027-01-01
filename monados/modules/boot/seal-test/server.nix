# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, mirror }: ''
  equal() {
    if [[ $2 != "$3" ]]; then
      cat "$TMPDIR/mirror.log" >&2
      printf '%s: got\n%s\nnot\n%s\n' "$1" "$2" "$3" >&2
      exit 1
    fi
  }
  member() {
    local -r array=blocks/md_system/md
    local field
    rm --recursive --force blocks/new
    mkdir --parents blocks/dm-9 blocks/new "$array/dev-dm-0"
    echo in_sync >"$array/dev-dm-0/state"
    echo 0 >"$array/dev-dm-0/slot"
    echo "''${3:-0}" >"$array/degraded"
    echo "$1" >blocks/new/state
    echo "$2" >blocks/new/slot
    if [[ -d $array/dev-dm-1 ]]; then
      for field in slot state; do mv "blocks/new/$field" "$array/dev-dm-1/$field"; done
    else
      mv blocks/new "$array/dev-dm-1"
    fi
  }
  disks() {
    rm --recursive --force -- server roots roots-floor blocks choice notes turn
    cp --recursive "''${1:-mirrored}"/. .
    member in_sync 1
    ENTRIES=$windows
    : >"$CALLS"
  }
  run_mirror() {
    local -r wanted=$1
    local status=0
    shift
    rm --force "$TMPDIR/.named" "$TMPDIR/.gone"
    timeout 60 ${lib.getExe mirror} --roots roots "$@" 2>"$TMPDIR/mirror.log" || status=$?
    equal "the exit status of the mirror for $*" "$status" "$wanted"
    if ((status == 0)); then
      equal "what a power cut after the mirror for $* would undo" "$(cat "$TMPDIR/.named" 2>/dev/null)" ""
      equal "the roots that a power cut after the mirror for $* would bring back" "$(sed --quiet '/^roots[/]/p' "$TMPDIR/.gone")" ""
    fi
  }
  mirror() {
    run_mirror "''${2:-0}" "$store/v$1"
  }
  align() {
    run_mirror "''${2:-0}" --align "server/$1"
  }
  said() {
    sed --quiet 's/^monad-boot-mirror: error: //p' "$TMPDIR/mirror.log" | sed "s|$store/||g"
  }
  told() {
    sed --quiet --regexp-extended 's/^monad-boot-mirror: (error: )?//p' "$TMPDIR/mirror.log" | sed "s|$store/||g"
  }
  by_serial() {
    local slot
    for slot in server/''${1:-?}/monados/?; do
      if [[ -f $slot/grub.cfg.sig ]] && signed "$slot/parameters"; then
        echo "$(grub-editenv "$slot/parameters" list | sed --quiet 's/^serial=//p') $slot"
      fi
    done | sort --reverse --numeric-sort
  }
  slots() {
    by_serial "$1" | while read -r serial slot; do
      echo -n "$serial:$(slot_version "$slot" || echo none) "
    done
  }
  roots() {
    find roots -type l -printf '%f:%l ' | sed "s|$store/||g" | tr ' ' '\n' | sort | xargs printf '%s '
  }
  in_memory() {
    find roots -type l -newer "$TMPDIR/synced" -printf '%f '
  }
  kept() {
    sed "s|$store/||" state/kept | tr '\n' ' '
  }
  starts() {
    local serial slot version
    while read -r serial slot; do
      if version=$(slot_version "$slot"); then
        echo "$serial:$version"
        return
      fi
    done < <(by_serial "$@")
  }

  polls() {
    : >"$TMPDIR/polls"
    while kill -0 $! 2>/dev/null && (($(wc --lines <"$TMPDIR/polls") < 3)); do sleep 0.1; done
  }
  ends() {
    wait $! || equal "$1: the exit status" "$?" 0
  }

  runs() {
    echo "$1" >choice
    echo "$2" >blocks/md_system/md/dev-dm-0/state
    echo "$3" >blocks/md_system/md/dev-dm-1/state
    touch --date="@''${4:-1000}" choice
    touch --no-dereference --date=@500 roots/newest-*
    rm --force notes turn
  }
  turns() {
    local n
    for n in 0 1; do
      if [[ -e server/$n/monados/turn ]]; then grub-editenv "server/$n/monados/turn" list; else echo none; fi
    done | tr '\n' ' '
  }
  says() {
    echo "$1" >choice
    touch --date=@1000 choice
    align "''${@:2}"
  }

  for n in 1 2 3 4; do
    mkdir "$store/v$n"
    sed "s|/nix/store/v$n\"|$store/v$n\"|; s|i4x|i2x|; s|\"quiet\"|&,\"monad.minutes=$n\"|" "$store/v$n.json" >"$store/v$n/boot.json"
  done
  sed --in-place 's|"monad.minutes=2"|&,"monad.back=switch"|' "$store/v2/boot.json"
  sed --in-place 's|"monad.minutes=4"|&,"monad.back=restart"|' "$store/v4/boot.json"
  mkdir --parents server/0 server/1 mirrored
  member in_sync 1
  ENTRIES=$windows
  : >"$CALLS"
  mirror 1
  mirror 2
  cp --recursive server roots mirrored
  chmod --recursive a-w "$store"/v?
  server_seal=$(grep --only-matching --extended-regexp '/nix/store/[^ "]+/bin/monad-boot-seal' ${lib.getExe mirror})
''
