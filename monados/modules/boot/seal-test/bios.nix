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
  type=21686148-6449-6e6f-744e-656564454649
  esp=c12a7328-f81f-11d2-ba4b-00a0c93ec93b
  active="80 00 00 00 00 00 00 00 00 00 00 00 01 00 00 00"
  export SYNCED=$TMPDIR/synced

  piece() {
    dd if="$1" bs=512 skip="$2" count="$3" status=none
  }
  sum() {
    sha256sum | cut --delimiter=' ' --fields=1
  }
  half() {
    piece "disk-$1" "$((34 + $2 * 1007))" 1007 | sum
  }
  held() {
    sum <"disk-$1"
    cat "server/$1/EFI/monados/bios" 2>/dev/null || echo unstamped
  }
  number() {
    od --address-radix=n --endian=little --format="u$3" --skip-bytes="$2" --read-bytes="$3" "$1" | tr --delete ' '
  }
  bytes() {
    od --address-radix=n --format=x1 --skip-bytes="$2" --read-bytes="$3" "$1" | tr --squeeze-repeats ' \n' ' ' | sed 's/^ //; s/ $//'
  }
  outside() {
    bytes "$1" 440 22
    bytes "$1" 478 34
    piece "$1" 1 33 | sum
    piece "$1" 2048 2048 | sum
  }
  fresh() {
    local n
    for n in "$@"; do
      cp disk.new "disk-$n"
      rm --force "server/$n/EFI/monados/bios"
      printf '%s\n' "disk-$n" "part-$n-1 2048 $esp" "part-$n-2 1050624 $esp" >"disk-$n.partitions"
    done
  }
  said() {
    sed --quiet 's/^monad-boot-bios: error: //p' "$TMPDIR/mirror.log"
  }
  bios() {
    local -r wanted=$1 program=$2
    local status=0
    shift 2
    : >"$SYNCED"
    rm --force on-disk
    if [[ -n ''${WHOLE:-} ]]; then cp "$BAD" on-disk; fi
    "$program" "$@" 2>"$TMPDIR/mirror.log" || status=$?
    equal "the exit status of $program $*" "$status" "$wanted"
  }
  stamp() {
    local -r disk=$1 sector=$2 size=$3
    dd if="$disk" of=code bs=440 count=1 status=none
    dd if="$disk" of=core bs=1M iflag=fullblock skip="$((sector * 512))B" count="''${size}B" status=none
    dd if=/dev/zero of=code bs=1 seek=92 count=8 conv=notrunc status=none
    dd if=/dev/zero of=core bs=1 seek=500 count=8 conv=notrunc status=none
    echo "$size $(cat code core | sum)"
  }
  starts_from() {
    local -r disk=disk-$2 sector=$((34 + $3 * 1007)) stamp=server/$2/EFI/monados/bios
    equal "$1: the half that starts" "$(number "$disk" 92 8) $(number "$disk" 102 2) $(number "$disk" "$((sector * 512 + 500))" 8)" \
      "$sector 37008 $((sector + 1))"
    equal "$1: the disk outside the start" "$(outside "$disk")" "$(outside disk.new)"
    equal "$1: its stamp" "$(<"$stamp")" "$(stamp "$disk" "$sector" "$(cut --delimiter=' ' --fields=1 "$stamp")")"
  }

  head --bytes=2097152 /dev/urandom >disk.new

  fresh 0
  bios 0 ${first} --esp server/0
  starts_from "a new disk" 0 0
  equal "a new disk, the order" "$(tr '\n' ' ' <"$SYNCED")" \
    "--file-system -- server/0 -- disk-0 -- disk-0 -- server/0/EFI/monados/bios.new --file-system -- server/0 -- disk-0 "
  equal "a new disk, the other half" "$(half 0 1)" "$(piece disk.new 1041 1007 | sum)"
  equal "a new disk, its active entry" "$(bytes disk-0 462 16)" "$active"
  equal "a new disk, the rest of the code of GRUB" "$(
    cmp --verbose --bytes=440 disk-0 ${bootSector} | while read -r at _; do
      ((at > 92 && at < 101 || at == 103 || at == 104)) || echo "$at"
    done
  )" ""

  written=$(held 0)
  bios 0 ${first} --esp server/0
  equal "the same GRUB again" "$(<"$SYNCED")$(held 0)" "$written"
  for program in od sha256sum stat; do
    touch "$program.fails"
    bios 70 ${first} --esp server/0
    equal "a whole core that $program fails to read" "$(<"$SYNCED")$(held 0) $(find "$program.fails" 2>/dev/null)" "$written "
  done
  dd if=/dev/zero of=disk-0 bs=1 seek=462 count=16 conv=notrunc status=none
  BAD=disk-0 BAD_AT=470 bios 70 ${first} --esp server/0
  equal "an active entry that does not read back" "$(said)" "disk-0 does not read back as written"
  bios 0 ${first} --esp server/0
  equal "an active entry lost" "$(<"$SYNCED") $(held 0)" "-- disk-0 $written"

  old=$(half 0 0)
  bios 0 ${second} --esp server/0
  starts_from "another GRUB" 0 1
  equal "another GRUB, the half that started before" "$(half 0 0)" "$old"
  old=$(half 0 1)
  bios 0 ${first} --esp server/0
  starts_from "the first GRUB back" 0 0
  equal "the first GRUB back, the half that started before" "$(half 0 1)" "$old"

  next=1
  while read -r file at what; do
    flip "$file" "$at"
    bios 0 ${first} --esp server/0
    starts_from "$what" 0 "$next"
    next=$((1 - next))
  done <<END
  disk-0 $((34 * 512 + 4096)) a damaged half
  disk-0 $((1041 * 512 + 4096)) the other half damaged
  disk-0 300 a damaged first sector
  disk-0 $((1041 * 512 + 500)) a core that looks for its rest elsewhere
  server/0/EFI/monados/bios 20 a damaged stamp
  END
  echo 'half[$(touch ran)] 0' >server/0/EFI/monados/bios
  bios 0 ${first} --esp server/0
  starts_from "a stamp that is no stamp" 0 0
  equal "a stamp that is no stamp, what it runs" "$(find ran 2>/dev/null)" ""
  WHOLE=true BAD=disk-0 BAD_AT=$((34 * 512 + 4096)) bios 0 ${first} --esp server/0
  starts_from "a half that is damaged on the disk alone, past the cache" 0 1
  bios 0 ${first} --esp server/0

  flip disk-0 95
  bios 0 ${first} --esp server/0
  starts_from "a first sector that names one past the end of the disk" 0 0
  flip disk-0 300
  bios 0 ${first} --esp server/0

  old="$(half 0 1) $(piece disk-0 0 1 | sum)"
  BAD=disk-0 BAD_AT=$((34 * 512 + 4096)) bios 70 ${second} --esp server/0
  equal "a half that does not read back" "$(said) $(half 0 1) $(piece disk-0 0 1 | sum) $(held 0 | tail --lines=1)" \
    "disk-0 does not read back as written $old unstamped"
  BAD=disk-0 bios 70 ${second} --esp server/0
  equal "a first sector that does not read back" "$(said) $(held 0 | tail --lines=1)" "disk-0 does not read back as written unstamped"

  mkdir firmware
  fresh 0
  bios 0 ${first} --esp server/0
  starts_from "a machine that UEFI started" 0 0
  equal "a machine that UEFI started, the second entry" "$(bytes disk-0 462 16)" "$(bytes disk.new 462 16)"
  rmdir firmware

  refuses() {
    local -r why=$1 program=$2 words=$3
    fresh 0
    if [[ -n ''${4:-} ]]; then printf '%s\n' disk-0 "$4" >disk-0.partitions; fi
    before=$(held 0)
    bios 1 "$program" --esp server/0
    equal "$why" "$(said) $(held 0)" "$words $before"
  }
  taken() {
    echo "part-0-1 begins at sector $1 of disk-0, where the core of GRUB goes, and is not of type EF02. Mounting it again does not help: only a new installation of that disk makes the room."
  }
  older="Mounting the disk again does not help: restart, choose the older version in the menu, and update from there with the flake.lock of that version."
  fields="GRUB keeps where its core is in other bytes than this program knows. $older"
  refuses "a partition at the start of the gap" ${first} "$(taken 34)" "part-0-1 34 $esp"
  refuses "a partition in its last sector" ${first} "$(taken 2047)" "part-0-1 2047 $esp"
  refuses "a partition there of no type" ${first} "$(taken 34)" "part-0-1 34"
  refuses "a partition there of a type that does not read" ${first} "$(taken 34)" "part-0-1 34 unread"
  refuses "a GRUB that finds its core elsewhere" ${coreMoved} "$fields"
  refuses "a GRUB that picks its drive elsewhere" ${driveMoved} "$fields"
  refuses "a GRUB whose core finds its rest elsewhere" ${nextMoved} "$fields"
  refuses "a core larger than a half" ${coreIsLarge} "the core of GRUB takes 515585 bytes, and a half holds 515584. $older"

  fresh 0
  echo "part-0-3 34 $type" >>disk-0.partitions
  bios 0 ${first} --esp server/0
  starts_from "the disk of a cloud, with a partition for the core" 0 0

  fresh 0
  before=$(held 0)
  rm disk-0.partitions
  bios 70 ${first} --esp server/0
  equal "a disk that cannot be listed" "$(said) $(held 0)" "lsblk cannot list the partitions of disk-0 $before"
  echo 4096 >disk-0.sectors
  bios 0 ${first} --esp server/0
  equal "a disk that no BIOS starts" "$(<"$TMPDIR/mirror.log")$(held 0)" "$before"
  echo >disk-0.sectors
  bios 70 ${first} --esp server/0
  equal "a disk that hides its sectors" "$(said) $(held 0)" "lsblk does not say how large the sectors of disk-0 are $before"
  rm disk-0.sectors
  bios 64 ${first}
  bios 64 ${first} --esp
  bios 64 ${first} --esp server/0 --from
  bios 64 ${first} --esp server/0 more
  touch server/0.unmounted
  bios 70 ${first} --esp server/0
  equal "an ESP that is not mounted" "$(said)" "no file system is mounted at server/0"
  rm server/0.unmounted

  fresh 0 1
  bios 0 ${first} --esp server/0
  source=$(held 0)
  before=$(held 1)
  touch od.fails
  bios 70 ${second} --esp server/1 --from server/0
  equal "the core of another disk that fails to read" "$(<"$SYNCED")$(held 1)" "$before"
  bios 0 ${second} --esp server/1 --from server/0
  starts_from "the core of another disk" 1 0
  equal "the core of another disk" "$(<server/1/EFI/monados/bios) $(held 0)" "$(<server/0/EFI/monados/bios) $source"
  written=$(held 1)
  bios 0 ${second} --esp server/1 --from server/0
  equal "the core of another disk again" "$(<"$SYNCED")$(held 1)" "$written"
  bios 0 ${second} --esp server/0
  bios 0 ${first} --esp server/1 --from server/0
  starts_from "a whole core gives way to that of the source, in its other half" 1 1
  equal "a whole core gives way to that of the source, in its other half" \
    "$(<server/1/EFI/monados/bios)" "$(<server/0/EFI/monados/bios)"

  bios 0 ${first} --esp server/1
  written=$(held 1)
  damaged() { flip disk-0 $((34 * 512 + 4096)); }
  unstamped() { rm server/0/EFI/monados/bios; }
  gone() { rm disk-0; }
  larger() {
    piece disk.new 34 1008 | dd of=disk-0 bs=512 seek=34 conv=notrunc status=none
    printf '\x23\0\0\0\0\0\0\0' | dd of=disk-0 bs=1 seek=$((34 * 512 + 500)) conv=notrunc status=none
    stamp disk-0 34 515585 >server/0/EFI/monados/bios
  }
  for source in damaged unstamped gone larger; do
    fresh 0
    bios 0 ${second} --esp server/0
    $source
    bios 0 ${second} --esp server/1 --from server/0
    equal "a source that is $source: a whole core stays" "$(<"$SYNCED")$(held 1)" "$written"
  done
  flip disk-1 300
  bios 0 ${second} --esp server/1 --from server/0
  starts_from "no whole core on either disk" 1 1
  written=$(held 1)
  bios 0 ${second} --esp server/1
  equal "no whole core on either disk: it is built" "$(<"$SYNCED")$(held 1)" "$written"

  server() {
    local -r wanted=$1
    local status=0
    shift
    rm --force on-disk
    "''${mirror:-${lib.getExe biosMirror}}" --roots roots "$@" 2>"$TMPDIR/mirror.log" || status=$?
    equal "the exit status of the server for $*" "$status" "$wanted"
  }
  warned() {
    sed --quiet 's/^monad-boot-seal: warning: //p' "$TMPDIR/mirror.log"
  }
  alone="what BIOS loads from disk-0 is not whole, and no other disk gives it: the next switch writes it"
  full="part-1-1 34 $esp"
  passed="the disk of server/1 may not start by BIOS, for the error above. There is nothing to do while UEFI starts this server."
  disks
  fresh 0 1
  server 0 "$store/v3"
  flip disk-1 300
  BAD=disk-1 server 70 --align server/1
  equal "a disk in line whose core cannot be written" "$(slots 1) $(said | head --lines=1)" "3:3 2:2  disk-1 does not read back as written"
  server 0 --align server/1
  starts_from "a disk in line with a damaged core takes that of the other" 1 0
  disks
  fresh 0 1
  server 0 "$store/v3"
  starts_from "a server written" 0 0
  starts_from "a server written, its second disk" 1 0
  equal "a server written, by BIOS" "$(slots 0) $(slots 1) $(<"$CALLS")" "3:3 2:2  3:3 2:2  "
  echo "$full" >>disk-1.partitions
  server 0 "$store/v4"
  equal "a disk that BIOS would not start is left out by BIOS" "$(slots 0) $(slots 1)" "4:4 3:3  3:3 2:2 "
  mv server/0 server/0.away
  server 70 --align server/1
  equal "nor does it come back in line" "$(slots 1)" "3:3 2:2 "
  mv server/0.away server/0
  asks=$(grep --only-matching --extended-regexp '/nix/store/[^:"]+-efibootmgr/bin' ${lib.getExe farMirror} | head --lines=1)
  equal "where a machine shows that UEFI started it" \
    "$(grep --only-matching --extended-regexp -- '-d [^ ]+' "$asks/efibootmgr")" "-d /sys/firmware/efi"
  far_seal=$(grep --only-matching --extended-regexp '/nix/store/[^ "]+/bin/monad-boot-seal' ${lib.getExe farMirror})
  equal "where the seal reads it" "$(grep --only-matching --extended-regexp -- '-d /sys[^ ]+' "$far_seal")" "-d /sys/firmware/efi"
  far_bios=$(grep --only-matching --extended-regexp '/nix/store/[^ "]+/bin/monad-boot-bios' "$far_seal")
  equal "where the step reads it" "$(grep '^export MONAD_UEFI' "$far_bios"; grep '^MONAD_UEFI' "$far_bios")" "$(
    printf '%s\n' "export MONAD_UEFI" "MONAD_UEFI=/sys/firmware/efi"
  )"

  equal "where its core looks for its files" "$(grep --only-matching -- "--prefix='[^']*'" "$far_bios")" "--prefix='(,gpt1)/grub'"
  equal "what its core reads first" "$(cat "$(sed --quiet 's/^MONAD_EARLY=//p' "$far_bios")")" "$(
    printf 'configfile ($root)/monados/%s\n' boot.cfg a/grub.cfg b/grub.cfg
    echo "set root=hd1,gpt1"
    printf 'configfile ($root)/monados/%s\n' boot.cfg a/grub.cfg b/grub.cfg
    echo exit
  )"

  mkdir firmware
  before=$(sum <disk-1)
  server 0 "$store/v4"
  equal "the same disk by UEFI takes the version, and its core is no source" "$(slots 1) $(warned) $(held 1 | tr '\n' ' ')" \
    "4:4 3:3  $passed $before unstamped "
  equal "a server written, by UEFI" "$(sort "$CALLS")" "$(
    for n in 0 1; do echo "--create --disk /dev/disk-$n --part 1 --label monadOS $n --loader \EFI\monados\grubx64.efi"; done
  )"
  rm --recursive server/1/monados
  server 0 --align server/1
  equal "the same disk by UEFI comes back in line" "$(slots 1) $(warned) $(sum <disk-1)" "4:4 3:3  $passed $before"
  rmdir firmware

  disks
  fresh 0 1
  server 0 "$store/v3"
  old=$(half 0 0)
  mirror=${lib.getExe laterMirror} server 0 --trial "$store/v4" "$store/v3"
  starts_from "a trial with another GRUB" 0 1
  equal "a trial with another GRUB, the half that started before" "$(half 0 0)" "$old"
  equal "a trial with another GRUB, its versions" "$(slots 0) $(slot_version server/0/monados/trial)" "3:3 2:2  4"
  written=$(held 0)
  server 0 --align server/0
  equal "the way back from a trial, its disk" "$(held 0) $(slots 0)" "$written 3:3 2:2 "
  fresh 1
  server 0 --align server/1
  equal "a disk that joins takes the core beside its menu" "$(<server/1/EFI/monados/bios)" "$(<server/0/EFI/monados/bios)"
  starts_from "a disk that joins" 1 0
  touch server/1.unmounted
  written=$(held 0)
  server 0 --align server/0
  equal "a whole disk with no other beside it" "$(held 0)" "$written"
  flip disk-0 300
  written=$(held 0)
  server 70 --align server/0
  equal "a damaged disk with no other beside it is named, and left as it is" "$(said) $(held 0)" "$alone $written"
  mkdir firmware
  server 0 --align server/0
  equal "a damaged disk with no other beside it, by UEFI" "$(said) $(warned | grep --count server/0) $(sum <disk-0)" \
    "$alone 1 $(head --lines=1 <<<"$written")"
  rmdir firmware
  rm server/1.unmounted
  server 0 "$store/v3"
  starts_from "the next switch, by the GRUB of before" 0 0

  fresh 0
  bios_seal=$(grep --only-matching --extended-regexp '/nix/store/[^ "]+/bin/monad-boot-seal' ${lib.getExe biosMirror})
  mv keys kept
  "$bios_seal" --esp server/0 --keys "$TMPDIR/kept" --serial 5 --bootspec "$store/v4/boot.json" 2>"$TMPDIR/mirror.log" ||
    equal "a server whose keys are elsewhere" "$?" 0
  starts_from "a server whose keys are elsewhere" 0 0
  echo another >kept/grub.pub
  bios 0 ${first} --esp server/0 --keys kept
  starts_from "another public key" 0 1
''
