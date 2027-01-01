# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hook,
  lib,
  mirror,
  pkgs,
}:
''
  equal "two versions" "$(slots 0)$(slots 1)" "2:2 1:1 2:2 1:1 "
  equal "the entries" "$(sort --unique "$CALLS")" "$(for n in 0 1; do
    echo "--create --disk /dev/disk-$n --part 1 --label monadOS $n --loader \EFI\monados\grubx64.efi"
  done)"
  equal "the roots" "$(roots)" "0-a:v1 0-b:v2 1-a:v1 1-b:v2 newest-2:v2 "
  equal "the wait of the menu" "$(grub-editenv server/1/monados/b/parameters list | grep '^timeout=')" "timeout=2"
  equal "the start of the guard" "$(grub-editenv server/1/monados/b/parameters list | grep '^parameters=')" "parameters=init=/nix/store/v2/init quiet monad.minutes=2 monad.back=switch rdinit=/monad-guard"
  cat "$store/i2x-initrd/initrd" "$store/guard-2" | cmp - server/1/monados/b/initrd
  equal "what the archive of the guard adds" "$(zstd --decompress --stdout ${
    pkgs.callPackage ../program/archive.nix { }
  }/initrd | cpio --list --quiet | grep --extended-regexp '^(dev/null|monad-guard)$' | xargs)" "dev/null monad-guard"
  equal "what the guard lets run" "$(kept)" "v1 v2 "
  equal "who reads what the guard lets run" "$(stat --format=%a state)" "700"
  equal "where the roots are" "$(${lib.getExe mirror} --help | grep --count 'default: /nix/var/nix/gcroots/monad-boot\.')" "1"

  for arguments in "" "--roots" "--align" "--trial" "--trial /v2" "/v1 /v2" "/v1 --align server/0" "v1" "--retire /v1" "--retire --align server/0" "--retire --trial /v1"; do
    status=0
    ${lib.getExe mirror} $arguments 2>"$TMPDIR/mirror.log" || status=$?
    equal "the exit status of the mirror for '$arguments'" "$status" 64
  done

  hooked() {
    local status=0
    NIXOS_INSTALL_BOOTLOADER=$1 ${lib.getExe hook} "$store/v3" >"$TMPDIR/hook.log" 2>&1 || status=$?
    echo "$status $(sed "s|$store/||g" "$TMPDIR/hook.log")"
  }
  disks
  for check in "" 0; do
    equal "a version with nobody to ask, NIXOS_INSTALL_BOOTLOADER='$check'" "$(hooked "$check")" "65 monad-boot-hook: error: nothing was written: the version that started has no monad-boot, which says what the disks may take. To write v3 with no check, type nh os boot --install-bootloader."
  done
  mkdir --parents booted/sw/bin
  printf '#!%s\necho "$@"\nexit 7\n' "$SHELL" >booted/sw/bin/monad-boot
  chmod u+x booted/sw/bin/monad-boot
  equal "a version, asked to the one that started" "$(hooked "")" "7 confirm v3"
  mkdir --parents back/sw/bin
  sed 's|echo|& back|' booted/sw/bin/monad-boot >back/sw/bin/monad-boot
  chmod u+x back/sw/bin/monad-boot
  echo -n back >state/returned
  equal "a version, asked to the one the guard brought back" "$(hooked "")" "7 back confirm v3"
  rm state/returned
  equal "a version nobody may refuse" "$(hooked 1)" "0 v3 is written"

  disks
  flock --no-fork roots sleep infinity &
  while flock --nonblock roots true; do sleep 0.1; done
  mirror 3
  align 1
  kill $!
  equal "a switch while another account holds the folder of the roots" "$(slots 0)$(slots 1)" "3:3 2:2 3:3 2:2 "
  equal "who holds the lock of the mirror" "$(stat --format=%a run/lock)" "600"

  left() {
    mkdir --parents "$1"/{FSCK0001.REC,kernels/folder.tmp,monados/new,EFI/{monados,BOOT}}
    touch "$1"/{FSCK0000.REC{,.sig},FSCK0031.REC,FSCK000.REC,FSCKABCD.REC,monados/{FSCK0000.REC,new/kernel},EFI/{monados/grubx64,BOOT/BOOTX64}.efi.new,kernels/{a-initrd,b-initrd.tmp,c.tmp.sig,d-bzImage.new,d-bzImage.sig.new}}
    mv "$1/EFI/BOOT/BOOTX64.efi.new" "$1/EFI/BOOT/BOOTX64.EFI.new"
  }
  remains() {
    (cd "$1" && find . '(' -name 'FSCK*' -o -path './kernels/*' -o -name '*.new' -o -path './monados/new*' ')' -printf '%P\n' | LC_ALL=C sort | xargs)
  }
  stays="FSCK000.REC FSCK0001.REC FSCKABCD.REC kernels/a-initrd kernels/c.tmp.sig kernels/folder.tmp monados/FSCK0000.REC"
  disks
  for n in 0 1; do left "server/$n"; done
  mirror 3
  equal "what a power cut left, after a switch" "$(remains server/0), $(remains server/1)" "$stays, $stays"
  equal "the first step of a disk" "$(grep --max-count=1 '^monad-boot-seal: ' "$TMPDIR/mirror.log")" "monad-boot-seal: clear"
  disks
  left server/1
  align 1
  equal "what a power cut left, after a start" "$(remains server/1)" "$stays"
  mkdir pc
  left pc
  exits 0 --esp pc clear
  equal "what a power cut left on a PC, before a switch" "$(remains pc)" "$stays"
  mkdir bare
  exits 0 --esp bare clear
  exits 70 --esp none clear

  disks
  SYNCED=$TMPDIR/synced mirror 2
  equal "the same version again" "$(slots 0)$(slots 1)" "2:2 1:1 2:2 1:1 "
  equal "what a switch puts on the disk first" "$(head --lines=1 "$TMPDIR/synced")" "--file-system -- roots"
  says_last() {
    [[ ! $TMPDIR/mirror.log -nt $TMPDIR/synced ]] || tail --lines=2 "$TMPDIR/mirror.log" | grep --only-matching "$1"
  }
  SYNCED=$TMPDIR/synced mirror 3
  equal "a cut once a version is written for good" "$(in_memory)$(says_last "written for good")" "written for good"
  SYNCED=$TMPDIR/synced run_mirror 0 --trial "$store/v4" "$store/v3"
  equal "a cut once a trial waits" "$(in_memory)$(says_last "starts once")" "starts once"
  unended="the new version is on the disks, but this did not end, as the error above says: type the same command again"
  UNSYNCED=v4 mirror 4 70
  equal "roots that do not reach the disk" "$(roots)$(told)" "0-a:v3 0-b:v4 1-a:v3 1-b:v2 newest-3:v3 newest-4:v4 $unended"

  disks
  UNLINKED=roots/0-trial run_mirror 70 --trial "$store/v3" "$store/v2"
  equal "a root of a trial that cannot be made" "$(told)" "$unended"

  disks
  ln --symbolic "$store/v1" roots/CuAbCdEf
  ln --symbolic "$store/v1" roots/2-a
  mirror 3
  equal "the roots, once one was cut as it was made" "$(roots)" "0-a:v3 0-b:v2 1-a:v3 1-b:v2 newest-3:v3 "

  disks
  UNENDED=server/1/monados/a/grub.cfg.sig ${lib.getExe mirror} --roots roots "$store/v3" 2>"$TMPDIR/mirror.log"
  equal "a disk signed, whose last sync failed" "$(slots 1)$(roots)" "3:3 2:2 0-a:v3 0-b:v2 1-a:v3 1-b:v2 newest-3:v3 "

  disks
  rm roots/1-b
  touch server/1.unmounted
  mirror 3
  rm server/1.unmounted
  equal "the roots of a disk that is not mounted" "$(roots)" "0-a:v3 0-b:v2 1-a:v1 newest-3:v3 "

  disks
  run_mirror 0 --trial "$store/v3" "$store/v2"
  chmod --recursive a-w server/1
  mirror 4
  chmod --recursive u+w server/1
  equal "the roots of an old trial on a disk that takes no writes" "$(roots)" "0-a:v4 0-b:v2 1-a:v1 1-b:v2 newest-4:v4 "

  disks
  chmod 0 server/1/monados
  mirror 3
  chmod 700 server/1/monados
  equal "a disk that does not read, beside one that does" "$(slots 0)$(roots)" "3:3 2:2 0-a:v3 0-b:v2 1-a:v1 1-b:v2 newest-3:v3 "

  disks
  echo "faked-system-time 20000101T000000" >"$keys/gnupg/gpg.conf"
  mirror 3
  rm "$keys/gnupg/gpg.conf"
  align 0
  equal "a switch with a clock at zero" "$(slots 0)$(slots 1)" "3:3 2:2 3:3 2:2 "

  disks
  touch server/1.unmounted
  ln --symbolic "$store/v1" roots/2-a
  ENTRIES+=$'\nBoot0001* monadOS 0\tuuid-0\nBoot0002* monadOS 1\tuuid-1\nBoot0003  monadOS 7\tuuid-7'
  mirror 3
  equal "a disk out, its warning" "$(grep --invert-match monad-boot-seal "$TMPDIR/mirror.log")" "monad-boot-mirror: warning: disk 1 is left out: /dev/esp-1, for server/1, is not mounted.
  monad-boot-mirror: warning: disk 1: once it is mounted there again, monad-boot-align-1 writes this version there, or says why not.
  monad-boot-mirror: $store/v3 is written for good: each restart starts it from now on."
  equal "a disk out" "$(slots 0)$(slots 1)" "3:3 2:2 2:2 1:1 "
  equal "the entries of a disk out" "$(<"$CALLS")" "--bootnum 0002 --delete-bootnum"$'\n'"--bootnum 0003 --delete-bootnum"
  equal "the roots of a disk out" "$(roots)" "0-a:v3 0-b:v2 1-a:v1 1-b:v2 newest-3:v3 "
  equal "a disk out, for the guard" "$(tail --lines=1 state/kept)" "$store/v3"
  rm server/1.unmounted
  mirror 4
  equal "the disk back, then a version" "$(slots 0)$(slots 1)" "4:4 3:3 4:4 2:2 "

  disks
  mkdir server/2 "$store/v5"
  jq --compact-output '."org.nixos.bootspec.v1".toplevel = $version | ."org.monados.boot.v1".disks += [{partition: "server/2", device: "/dev/esp-2"}]' \
    --arg version "$store/v5" "$store/v5.json" >"$store/v5/boot.json"
  cp --recursive blocks/md_system/md/dev-dm-{1,2}
  mirror 5
  equal "a disk that the version declares and the writer does not" "$(slots 1)$(slots 2)$(roots)" "3:5 2:2 3:5 0-a:v5 0-b:v2 1-a:v5 1-b:v2 2-a:v5 newest-3:v5 "
  jq --compact-output 'del(."org.monados.boot.v1".disks)' "$store/v5.json" >"$store/v5/boot.json"
  mirror 5 70
  equal "a version that names no disks" "$(said)" "v5/boot.json names no disks"
  rm --recursive "$store/v5"

  lacks="monad-boot-mirror: warning: disk 1 is left out: md does not hold the store whole on it, so alone it could not start this version. sudo monad-disks status says how it is.
  monad-boot-mirror: warning: disk 1: once md does, monad-boot-align-1 writes this version there, or says why not."
  while read -r state slot degraded what; do
    disks
    ENTRIES+=$'\nBoot0001* monadOS 0\tuuid-0\nBoot0002* monadOS 1\tuuid-1'
    if [[ $state == out ]]; then
      rm --recursive blocks/md_system/md/dev-dm-1
    else
      member "$state" "$slot" "$degraded"
    fi
    find server/1 -exec touch --date=@1 {} +
    mirror 3
    equal "a switch, $what" "$(slots 0)$(slots 1) $(grep warning "$TMPDIR/mirror.log")" "3:3 2:2 2:2 1:1  $lacks"
    equal "a switch, $what: what it wrote there" "$(find server/1 -newermt @1)$(<"$CALLS")" "--bootnum 0002 --delete-bootnum"
    equal "a switch, $what: the roots" "$(roots)" "0-a:v3 0-b:v2 1-a:v1 1-b:v2 newest-3:v3 "
    member in_sync 1
    align 1
    equal "a switch, $what, then in" "$(slots 1)" "3:3 2:2 "
  done <<'END'
  write_mostly,spare 1 1 a disk its mirror still writes
  spare none 1 a disk its mirror has not begun to write
  spare 1 0 a disk its mirror copies another onto
  faulty none 1 a disk its mirror left
  out - - a disk out of the mirror
  END

  disks
  member spare none 0
  mirror 3
  equal "a switch, a spare of a whole mirror" "$(slots 0)$(slots 1)" "3:3 2:2 3:3 2:2 "

  failed() {
    echo "monad-boot-mirror: warning: disk $1 is left out: /dev/esp-$1, for server/$1, failed, and the error above says why."
  }
  mended() {
    failed "$1"
    echo "monad-boot-mirror: warning: disk $1: once that is mended, at the next start, monad-boot-align-$1 writes this version there, or says why not."
  }
  for n in 0 1; do
    disks
    rm "blocks/md_system/md/dev-dm-$n/state"
    mirror 3
    equal "a switch that cannot read what md holds of disk $n" "$(slots $((1 - n)))$(slots "$n") $(grep --only-matching "warning: disk . is left out: /dev/esp-." "$TMPDIR/mirror.log")" \
      "3:3 2:2 2:2 1:1  warning: disk $n is left out: /dev/esp-$n"
    equal "a switch that cannot read what md holds of disk $n, its warning" "$(grep warning "$TMPDIR/mirror.log")" "$(mended "$n")"
  done

  disks
  touch gone-part-1
  find server/1 -exec touch --date=@1 {} +
  mirror 3
  rm gone-part-1
  equal "a switch with a disk that died: what it wrote there" "$(find server/1 -newermt @1)" ""
  equal "a switch with a disk that died" "$(slots 0)$(slots 1) $(grep --only-matching "warning: disk 1 is left out: /dev/esp-1" "$TMPDIR/mirror.log")" \
    "3:3 2:2 2:2 1:1  warning: disk 1 is left out: /dev/esp-1"
  equal "a switch with a disk that died, its warning" "$(grep warning "$TMPDIR/mirror.log")" "$(mended 1)"

  disks
  touch roots.unmounted
  mirror 3 70
  rm roots.unmounted
  equal "a switch with a store on no device" "$(slots 0)$(slots 1) $(said | tail --lines=1)" \
    "2:2 1:1 2:2 1:1  no disk took v3: the server starts what it started before. Mend what is named above, then switch again"

  disks
  touch unlisted-dm-1
  mirror 3
  rm unlisted-dm-1
  equal "a switch with the disk of a member gone" "$(slots 0)$(slots 1) $(grep warning "$TMPDIR/mirror.log")" "3:3 2:2 2:2 1:1  $lacks"

  disks
  rm state/kept
  member spare 1 1
  echo faulty >blocks/md_system/md/dev-dm-0/state
  mirror 3 70
  equal "a switch with the store whole on no disk" "$(slots 0)$(slots 1) $(said) $(ls state)" \
    "2:2 1:1 2:2 1:1  no disk took v3: the server starts what it started before. Mend what is named above, then switch again "

  disks
  rm --recursive blocks/md_system
  mirror 3 70
  equal "a switch on a store that md does not hold" "$(slots 0)$(slots 1) $(said | sort --unique)" \
    "2:2 1:1 2:2 1:1  no disk took v3: the server starts what it started before. Mend what is named above, then switch again"$'\n'"no md array holds roots, so nothing says which disks hold the store whole"
  mkdir "$store/v6"
  jq --compact-output '."org.monados.boot.v1".disks |= .[:1]' "$store/v3/boot.json" >"$store/v6/boot.json"
  mirror 6
  equal "a switch of the only disk, with no md" "$(slots 0)" "4:3 2:2 "
  rm --recursive "$store/v6"

  disks
  ENTRIES+=$'\nBoot0001* monadOS 0\tuuid-0\nBoot0002* monadOS 1\tuuid-1'
  echo spare >blocks/md_system/md/dev-dm-0/state
  mirror 3
  equal "a switch that leaves the first disk out" "$(slots 0)$(slots 1) $(<"$CALLS")" "2:2 1:1 3:3 2:2  --bootnum 0001 --delete-bootnum"

  disks
  mkdir server/10 "$store/v7"
  jq --compact-output '."org.monados.boot.v1".disks += [{partition: "server/10", device: "/dev/esp-10"}]' "$store/v3/boot.json" >"$store/v7/boot.json"
  cp --recursive blocks/md_system/md/dev-dm-{1,10}
  member spare 1 1
  mirror 7
  equal "a disk whose name begins the name of another" "$(slots 1)" "2:2 1:1 "
  rm --recursive "$store/v7"

  disks
  BAD=server/0/monados/a/initrd mirror 3
  equal "a wrong byte on the first disk" "$(grep --only-matching 'disk [0-9] is left out: /dev/esp-[0-9]' "$TMPDIR/mirror.log") $(slots 1)" \
    "disk 0 is left out: /dev/esp-0 3:3 2:2 "
  equal "a wrong byte on the first disk, its warning" "$(grep warning "$TMPDIR/mirror.log")" "$(mended 0)"

  disks
  grub-editenv server/0/monados/b/parameters set serial=9
  rm server/1/monados/b/grub.cfg.sig
  mirror 3
  equal "the serials of slots with no signature" "$(slots 0)$(slots 1)" "3:3 1:1 3:3 1:1 "

  disks
  "$server_seal" --esp server/0 --serial 12 --bootspec "$store/v3/boot.json" slot
  mirror 4
  equal "a serial of two digits" "$(slots 0)$(slots 1)" "13:4 12:3 13:4 2:2 "

  disks
  rm --recursive roots
  touch roots
  mirror 3 70

  disks
  cp --recursive --no-preserve=mode ${../grub} new-grub
  echo "# new server.cfg" >>new-grub/server.cfg
  sed "s|${../grub}|$PWD/new-grub|" "$server_seal" >seal-server
  chmod +x seal-server
  ./seal-server --esp server/0 image
  equal "a new server.cfg" "$(tail --lines=1 server/0/monados/boot.cfg)" "# new server.cfg"

  disks
  mkdir "$store/v8"
  words() {
    jq --compact-output '."org.nixos.bootspec.v1" |= (.toplevel = $version | .kernelParams += [$word])' \
      --arg version "$store/v8" --arg word "$(printf "%0$1d" 0)" "$store/v3.json" >"$store/v8/boot.json"
  }
  most=0
  for length in 512 256 128 64 32 16 8 4 2 1; do
    grub-editenv block create
    if grub-editenv block set "parameters=init=/nix/store/v3/init quiet $(printf "%0$((most + length))d" 0) rdinit=/monad-guard" \
      serial=3 timeout=2 "toplevel=$store/v8" 2>"$TMPDIR/block.log"; then
      most=$((most + length))
    fi
  done
  words "$((most + 1))"
  mirror 8 70
  equal "a kernel's line one letter too long" "$(slots 0)$(slots 1)" "2:2 1:1 2:2 1:1 "
  equal "a kernel's line one letter too long, its warnings" "$(grep warning "$TMPDIR/mirror.log")" "$(failed 0; failed 1)"
  equal "a kernel's line one letter too long, its errors" "$(grep --count "monad-boot-seal: error: the start of $store/v8 does not fit in a block of GRUB, " "$TMPDIR/mirror.log") $(said)" \
    "2 no disk took v8: the server starts what it started before. Mend what is named above, then switch again"
  words "$most"
  mirror 8
  equal "the longest kernel's line" "$(slots 0)$(slots 1)" "3:8 2:2 3:8 2:2 "
  rm --recursive "$store/v8"

  disks
  FULL=yes mirror 3 70
  equal "a firmware with no room for an entry" "$(slots 0)$(slots 1)" "2:2 1:1 2:2 1:1 "

  disks
  touch server/0.unmounted server/1.unmounted
  rm state/kept
  mirror 3 70
  equal "no disk" "$(slots 0)$(slots 1)" "2:2 1:1 2:2 1:1 "
  equal "no disk, for the guard" "$(ls state)" ""
  disks
  jq --compact-output 'del(."org.monados.boot.v1")' "$store/v3/boot.json" >"$TMPDIR/unguarded.json"
  status=0
  "$server_seal" --esp server/0 --bootspec "$TMPDIR/unguarded.json" slot 2>"$TMPDIR/mirror.log" || status=$?
  equal "a version with no guard" "$status $(slots 0)" "65 2:2 1:1 "

  while read -r file wanted; do
    disks
    rm server/?/EFI/monados/inputs
    if { CUT_AT=$file setsid --wait ${lib.getExe mirror} --roots roots "$store/v3"; } </dev/null 2>"$TMPDIR/mirror.log"; then
      echo "the mirror never wrote $file" >&2
      exit 1
    fi
    equal "the mirror cut before $file" "$(starts)" "$wanted"
    mirror 4
    begins=$(starts 0)
    equal "a cut before $file, then a version" "''${begins#*:} $(starts 1)" "4 $begins"
  done <<'END'
  server/0/EFI/monados/grubx64.efi 2:2
  server/0/monados/a/initrd.sig 2:2
  server/0/monados/a/grub.cfg.sig 2:2
  server/1/EFI/monados/inputs 3:3
  server/1/monados/a/kernel.sig 3:3
  server/1/monados/a/grub.cfg.sig 3:3
  END
''
