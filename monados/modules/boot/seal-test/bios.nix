# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  biosMirror,
  bootSector,
  coreIsLarge,
  coreMoved,
  driveMoved,
  farMirror,
  first,
  laterMirror,
  lib,
  nextMoved,
  second,
}:
''
  half=$((1007 * 512))
  type=21686148-6449-6e6f-744e-656564454649
  untouched() {
    tail --bytes=+441 disk | cmp - <(tail --bytes=+441 disk.new) || equal "$1: the disk past its first 440 bytes" changed same
  }
  number() {
    od --address-radix=n --endian=little --format="u$3" --skip-bytes="$2" --read-bytes="$3" "$1" | tr --delete ' '
  }
  sums() {
    sha256sum <(head --bytes="$half" part) <(tail --bytes="$half" part) disk | cut --delimiter=' ' --fields=1
  }
  fresh() {
    cp disk.new disk
    cp part.new part
    printf '%s\n' "disk  2097152 " "disk1 2048 1048576 c12a7328-f81f-11d2-ba4b-00a0c93ec93b" "part 34 $((2 * half)) $type" >partitions
  }
  said() {
    sed --quiet 's/^monad-boot-bios: error: //p' "$TMPDIR/mirror.log"
  }
  bios() {
    local -r wanted=$1 program=$2
    local status=0
    shift 2
    "$program" "$@" 2>"$TMPDIR/mirror.log" || status=$?
    equal "the exit status of $program $*" "$status" "$wanted"
  }
  starts_from() {
    equal "$1: the half that starts" "$(number disk 92 8) $(number disk 102 2) $(number part "$(($2 * half + 500))" 8)" \
      "$((34 + $2 * 1007)) 37008 $((35 + $2 * 1007))"
    untouched "$1"
  }

  head --bytes=2097152 /dev/urandom >disk.new
  head --bytes="$((2 * half))" /dev/urandom >part.new
  export SYNCED=$TMPDIR/synced

  fresh
  : >"$SYNCED"
  bios 0 ${first} --esp server/0
  starts_from "a new disk" 0
  equal "a new disk, the order" "$(tr '\n' ' ' <"$SYNCED")" "-- part -- disk "
  equal "a new disk, the other half" "$(sums | sed --quiet 2p)" "$(tail --bytes="$half" part.new | sha256sum | cut --delimiter=' ' --fields=1)"

  equal "a new disk, the rest of the code of GRUB" "$(
    cmp --verbose --bytes=440 disk ${bootSector} | while read -r at _; do
      ((at > 92 && at < 101 || at == 103 || at == 104)) || echo "$at"
    done
  )" ""

  written=$(sums)
  : >"$SYNCED"
  bios 0 ${first} --esp server/0
  equal "the same GRUB again" "$(<"$SYNCED")$(sums)" "$written"

  bios 0 ${second} --esp server/0
  starts_from "another GRUB" 1
  equal "another GRUB, the half that started before" "$(sums | sed --quiet 1p)" "$(sed --quiet 1p <<<"$written")"
  other=$(sums)
  bios 0 ${first} --esp server/0
  starts_from "the first GRUB back" 0
  equal "the first GRUB back, the half that started before" "$(sums | sed --quiet 2p)" "$(sed --quiet 2p <<<"$other")"

  flip part 4096
  bios 0 ${first} --esp server/0
  starts_from "a damaged half" 1
  flip part "$((half + 4096))"
  bios 0 ${first} --esp server/0
  starts_from "the other half damaged" 0
  flip disk 300
  bios 0 ${first} --esp server/0
  starts_from "a damaged first sector" 1

  written=$(sums | sed --quiet '2,3p')
  BAD=part bios 70 ${second} --esp server/0
  equal "a half that does not read back" "$(said) $(sums | sed --quiet '2,3p')" "part does not read back as written $written"
  BAD=disk bios 70 ${second} --esp server/0
  equal "a first sector that does not read back" "$(said)" "disk does not read back as written"

  refuses() {
    fresh
    if [[ -n ''${4:-} ]]; then printf '%s\n' "$4" >partitions; fi
    before=$(sums)
    bios 1 "$2" --esp server/0
    equal "$1" "$(said) $(sums)" "$3 $before"
  }
  none="disk has no partition of type EF02 and 1031168 bytes, where the core of GRUB goes. Mounting it again does not help: only a new installation makes that partition."
  older="Mounting the disk again does not help: restart, choose the older version in the menu, and update from there with the flake.lock of that version."
  fields="GRUB keeps where its core is in other bytes than this program knows. $older"
  refuses "a disk with no such partition" ${first} "$none" "disk1 2048 1048576 c12a7328-f81f-11d2-ba4b-00a0c93ec93b"
  refuses "a smaller one" ${first} "$none" "part 34 $half $type"
  refuses "a GRUB that finds its core elsewhere" ${coreMoved} "$fields"
  refuses "a GRUB that picks its drive elsewhere" ${driveMoved} "$fields"
  refuses "a GRUB whose core finds its rest elsewhere" ${nextMoved} "$fields"
  refuses "a core larger than a half" ${coreIsLarge} "the core of GRUB takes 515585 bytes, and a half holds 515584. $older"
  rm partitions
  bios 70 ${first} --esp server/0
  equal "a disk that cannot be listed" "$(said)" "lsblk cannot list the partitions of disk"
  bios 64 ${first}
  bios 64 ${first} --esp
  bios 64 ${first} --esp server/0 more
  touch server/0.unmounted
  bios 70 ${first} --esp server/0
  equal "an ESP that is not mounted" "$(said)" "no file system is mounted at server/0"
  rm server/0.unmounted

  server() {
    local status=0
    "''${mirror:-${lib.getExe biosMirror}}" --roots roots "$@" 2>"$TMPDIR/mirror.log" || status=$?
    equal "the exit status of the server for $*" "$status" "$wanted"
  }
  disks
  fresh
  wanted=0 server "$store/v3"
  starts_from "a server written" 0
  equal "a server written, by BIOS" "$(slots 0) $(<"$CALLS")" "3:3 2:2  "
  asks=$(grep --only-matching --extended-regexp '/nix/store/[^:"]+-efibootmgr/bin' ${lib.getExe farMirror} | head --lines=1)
  equal "where a machine shows that UEFI started it" \
    "$(grep --only-matching --extended-regexp -- '-d [^ ]+' "$asks/efibootmgr")" "-d /sys/firmware/efi"
  mkdir firmware
  wanted=0 server "$store/v4"
  equal "a server written, by UEFI" "$(slots 0) $(<"$CALLS")" \
    "4:4 3:3  --create --disk /dev/disk-0 --part 1 --label monadOS 0 --loader \EFI\monados\grubx64.efi"
  fresh
  before=$(sums)
  wanted=0 server --align server/0
  equal "a server that starts, its disk" "$(sums)" "$before"
  : >partitions
  wanted=70 server "$store/v3"
  equal "a server with no such partition keeps its versions" "$(slots 0)" "4:4 3:3 "
  disks
  fresh
  wanted=0 server "$store/v3"
  written=$(sums)
  mirror=${lib.getExe laterMirror} wanted=0 server --trial "$store/v4" "$store/v3"
  starts_from "a trial with another GRUB" 1
  equal "a trial with another GRUB, the half that started before" "$(sums | sed --quiet 1p)" "$(sed --quiet 1p <<<"$written")"
  equal "a trial with another GRUB, its versions" "$(slots 0) $(slot_version server/0/monados/trial)" "3:3 2:2  4"
  written=$(sums)
  mirror=${lib.getExe laterMirror} wanted=0 server --align server/0
  equal "the way back from a trial, its disk" "$(sums) $(slots 0)" "$written 3:3 2:2 "
  wanted=0 server "$store/v3"
  starts_from "the way back, written by the GRUB of before" 0
  fresh
  bios_seal=$(grep --only-matching --extended-regexp '/nix/store/[^ "]+/bin/monad-boot-seal' ${lib.getExe biosMirror})
  mv keys kept
  "$bios_seal" --esp server/0 --keys "$TMPDIR/kept" --serial 5 --bootspec "$store/v4/boot.json" 2>"$TMPDIR/mirror.log" ||
    equal "a server whose keys are elsewhere" "$?" 0
  starts_from "a server whose keys are elsewhere" 0
  echo another >kept/grub.pub
  bios 0 ${first} --esp server/0 --keys kept
  starts_from "another public key" 1
''
