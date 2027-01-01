# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  coreutils,
  lvm2,
  mdadm,
  systemd,
  util-linux,
  writeShellApplication,
}:
writeShellApplication {
  name = "monad-disk-clear";
  runtimeInputs = [
    coreutils
    lvm2
    mdadm
    systemd
    util-linux
  ];
  text = ''
    refuse() {
      printf 'monad-disk-clear: %s. Nothing was erased. %s, then start again.\n' \
        "$1" "''${2-Restart the machine that has these disks}" >&2
      exit 117
    }

    list() {
      lsblk --noheadings --raw --output PATH,TYPE,MOUNTPOINTS "$@" || refuse "lsblk does not read $*"
    }

    release() {
      local target
      case $3 in
        *'[SWAP]'*) swapoff -- "$1" || return ;;
      esac
      while target=$(findmnt --first-only --noheadings --output TARGET --source "$1"); do
        umount --recursive -- "$target" || return
      done
    }

    close() {
      [[ -b $1 ]] || return 0
      case $2:$1 in
        *:/dev/mapper/*) dmsetup remove --retry "$1" ;;
        disk:* | part:*) ;;
        *:/dev/md*) mdadm --stop "$1" ;;
      esac
    }

    claims() {
      local ended=0
      dmsetup create --notable monad-disk-clear || return
      dmsetup load --readonly monad-disk-clear --table "0 8 linear $1 0" || ended=$?
      dmsetup remove --retry monad-disk-clear && return "$ended"
    }

    disks=()
    names=()
    for each in "$@"; do
      case $each in
        /dev/mapper/* | /dev/md/*) names+=("$each") ;;
        *)
          disk=$(realpath --canonicalize-existing -- "$each") || refuse "$each is not here" "Connect it"
          disks+=("$disk")
          ;;
      esac
    done
    ((''${#disks[@]} > 0)) || exit 64

    udevadm settle || refuse 'udev still works'
    lsblk --all --fs >&2 || :
    found=$(list "''${disks[@]}")
    declare -A erased=()
    while read -r path _; do
      erased[$path]=1
    done <<<"$found"
    for path in "''${!erased[@]}"; do
      ancestors=$(list --inverse -- "$path")
      while read -r ancestor _; do
        [[ -v erased[$ancestor] ]] || refuse "$path is on $ancestor too, which stays" "Erase that disk too, or detach it"
      done <<<"$ancestors"
    done

    for step in release close; do
      declare -A met=()
      while read -r path kind uses; do
        [[ ! -v met[$path] ]] || continue
        met[$path]=1
        "$step" "$path" "$kind" "$uses" || refuse "$path is still in use"
      done < <(tac <<<"$found")
    done
    udevadm settle || refuse 'udev still works'

    left=$(list "''${disks[@]}")
    parts=()
    while read -r path kind uses; do
      [[ -z $uses ]] || refuse "$path is still in use"
      if [[ " ''${disks[*]} " != *" $path "* ]]; then
        [[ $kind == part ]] || refuse "$path is still open"
        parts=("$path" "''${parts[@]}")
      fi
    done <<<"$left"
    for name in "''${names[@]}"; do
      [[ ! -e $name ]] || refuse "$name is of a disk that stays" "Close it, or detach that disk"
    done
    for disk in "''${disks[@]}"; do
      claims "$disk" || refuse "a part of $disk is still in use"
    done

    ((''${#parts[@]} == 0)) || wipefs --all -- "''${parts[@]}"
    wipefs --all --force -- "''${parts[@]}" "''${disks[@]}"
    for disk in "''${disks[@]}"; do
      dd if=/dev/zero of="$disk" bs=440 count=1 conv=fsync status=none
    done
    udevadm settle
    lsblk --all --fs >&2 || :
  '';
}
