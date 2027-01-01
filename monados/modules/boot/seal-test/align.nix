# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  mirror,
  oneDisk,
  threeDisks,
}:
''
  mkdir late
  disks
  touch server/1.unmounted
  mirror 3
  mirror 4
  rm server/1.unmounted server/1/EFI/monados/inputs
  cp --recursive server roots late
  behind() { disks late; }
  files() {
    (cd "server/$1" && find . -type f -exec sha256sum {} + | sed 's|monados/[ab]/|monados/|' | sort)
  }
  same() {
    equal "$1: what differs from the disk in line" "$(diff <(files 0) <(files 1))" ""
  }

  waits() {
    timeout 60 ${lib.getExe mirror} --roots roots --align server/1 >"$TMPDIR/mirror.log" 2>&1 &
    polls
    flock run/lock true
    equal "$1: what the disk holds" "$(slots 1) $(<"$TMPDIR/mirror.log")" \
      "2:2 1:1  monad-boot-mirror: disk 1 waits until md holds the store whole on it: /proc/mdstat says how far it is"
  }

  behind
  private=(keys/gnupg/private-keys-v1.d keys/keys/{PK/PK,KEK/KEK,db/db}.key)
  for file in "''${private[@]}"; do mv "$file" "$file.away"; done
  align 1
  for file in "''${private[@]}"; do mv "$file.away" "$file"; done
  same "an old disk back"
  equal "an old disk back" "$(slots 1)" "4:4 3:3 "
  equal "the entry of an old disk back" "$(<"$CALLS")" "--create --disk /dev/disk-1 --part 1 --label monadOS 1 --loader \EFI\monados\grubx64.efi"
  equal "the roots of an old disk back" "$(roots)" "0-a:v3 0-b:v4 1-a:v4 1-b:v3 newest-4:v4 "

  find server -exec touch --date=@1 {} +
  rm roots/1-a
  : >"$CALLS"
  align 1
  equal "a disk in line, the files written" "$(find server -newermt @1)" ""
  equal "a disk in line, its entry" "$(<"$CALLS")" "--create --disk /dev/disk-1 --part 1 --label monadOS 1 --loader \EFI\monados\grubx64.efi"
  equal "a disk in line, its roots" "$(roots)" "0-a:v3 0-b:v4 1-a:v4 1-b:v3 newest-4:v4 "

  while read -r state slot degraded then what; do
    behind
    member "$state" "$slot" "$degraded"
    waits "$what"
    member "$then" none
    ends "$what, then $then"
    equal "$what, then $then" "$(slots 1) $(grep --count "waits until" "$TMPDIR/mirror.log")" "4:4 3:3  1"
  done <<'END'
  write_mostly,spare 1 1 in_sync,write_mostly a disk its mirror still writes
  spare none 1 spare a disk its mirror has not begun to write
  spare 1 0 spare a disk its mirror copies another onto
  faulty none 0 spare a disk its mirror left
  END

  behind
  rm --recursive blocks/md_system/md/dev-dm-1
  waits "a disk out of the mirror"
  member in_sync 1
  ends "a disk out of the mirror, then in"
  equal "a disk out of the mirror, then in" "$(slots 1)" "4:4 3:3 "

  behind
  rm blocks/md_system/md/dev-dm-1/state
  align 1 70
  rm --recursive blocks/md_system
  align 1 70
  equal "a store that md does not hold" "$(slots 1) $(said | head --lines=1)" \
    "2:2 1:1  no md array holds roots, so nothing says which disks hold the store whole"
  align 0 70

  ENTRIES=$windows
  : >"$CALLS"
  SYNCED=$TMPDIR/synced ${lib.getExe oneDisk} --roots roots --align server/0
  equal "a cut once the only disk is in line" "$(in_memory)" ""
  equal "how often a disk in line has the roots written" "$(grep --count --line-regexp --regexp='--file-system -- roots' "$TMPDIR/synced")" 1
  equal "the only disk, with no md" "$(slots 0) $(<"$CALLS")" \
    "4:4 3:3  --create --disk /dev/disk-0 --part 1 --label monadOS 0 --loader \EFI\monados\grubx64.efi"

  behind
  echo spare >blocks/md_system/md/dev-dm-0/state
  timeout 60 ${lib.getExe oneDisk} --roots roots --align server/0 >"$TMPDIR/mirror.log" 2>&1 &
  polls
  equal "the only disk declared, on a mirror that still writes it" "$(<"$TMPDIR/mirror.log")" \
    "monad-boot-mirror: disk 0 waits until md holds the store whole on it: /proc/mdstat says how far it is"
  echo in_sync >blocks/md_system/md/dev-dm-0/state
  ends "the only disk declared, once its mirror wrote it"

  behind
  touch roots.unmounted
  align 1 70
  rm roots.unmounted
  equal "a store on no device" "$(slots 1)" "2:2 1:1 "

  disks
  touch server/1.unmounted
  mirror 3
  rm server/1.unmounted
  find server/1 -exec touch --date=@1 {} +
  align 1
  equal "a disk back after one switch, the slot it held" "$(slots 1) $(find server/1/monados/b -newermt @1)" "3:3 2:2  "
  touch server/1.unmounted
  mirror 4
  rm server/1.unmounted
  flip server/1/monados/a/kernel 216
  align 1
  equal "a disk back with a damaged slot" "$(slots 1)" "4:4 3:3 "

  flip server/1/monados/a/kernel 216
  rm --recursive server/1/EFI
  touch server/0.unmounted
  align 1 70
  rm server/0.unmounted
  equal "a damaged disk alone" "$(starts 1)" "3:3"
  align 1
  same "a damaged disk in line"
  touch server/0.unmounted
  align 1
  flip server/1/monados/b/kernel 216
  align 1 70
  rm server/0.unmounted
  equal "a damaged version on the only disk" "$(said)" \
    "disk 1 lacks a whole copy of v4, the last version written, or of the one before, and no mounted partition gave one: switch to a new version, by nh os switch --continue-on-activation-failure"

  disks
  touch server/0.unmounted
  mirror 3
  rm server/0.unmounted
  mirror 4
  align 1
  equal "a version before that the other disk missed" "$(slots 0)$(slots 1)" "4:4 2:2 4:4 3:3 "
  cp --recursive server/1 whole-disk
  flip server/1/monados/a/kernel 216
  align 1
  equal "a damaged version before that the other disk missed" "$(slots 1)" "4:4 2:2 "
  rm --recursive server/1
  mv whole-disk server/1
  align 0
  equal "a version before, missed" "$(slots 0)" "4:4 3:3 "

  behind
  if { CUT_AT=server/0/monados/a/kernel.sig setsid --wait ${lib.getExe mirror} --roots roots "$store/v1"; } </dev/null 2>"$TMPDIR/mirror.log"; then
    echo "the switch never wrote a slot" >&2
    exit 1
  fi
  equal "the version a cut switch was writing" "$(roots)" "0-a:v3 0-b:v4 1-a:v1 1-b:v2 newest-4:v4 newest-5:v1 "
  chmod --recursive u+w server/0
  align 1 70
  equal "a switch cut before its first slot" "$(said)" \
    "disk 1 lacks a whole copy of v1, the last version written, or of the one before, and no mounted partition gave one: switch to a new version, by nh os switch --continue-on-activation-failure"
  equal "the records of a version that no disk took, in the older slot of one" "$(roots)" "0-a:v3 0-b:v4 1-a:v1 1-b:v2 newest-4:v4 newest-5:v1 "

  disks
  if { CUT_AT=server/1/monados/a/grub.cfg.sig setsid --wait ${lib.getExe mirror} --roots roots "$store/v3"; } </dev/null 2>"$TMPDIR/mirror.log"; then
    echo "the switch never wrote the second disk" >&2
    exit 1
  fi
  equal "a switch cut at its second disk" "$(slots 0)$(slots 1)$(roots)" "3:3 2:2 2:2 0-a:v1 0-b:v2 1-a:v1 1-b:v2 newest-2:v2 newest-3:v3 "
  chmod --recursive u+w server/1
  mkdir half
  cp --recursive server roots half
  while read -r n wanted; do
    disks half
    UNLINKED=roots/$n-a align "$n" 70
    equal "the records, when disk $n has no root yet" "$(roots | grep --only-matching 'newest.*')" "newest-2:v2 newest-3:v3 "
    align "$n"
    equal "a switch cut at its second disk, then the start of disk $n" "$(slots "$n")$(roots)" "3:3 2:2 $wanted "
  done <<'END'
  0 0-a:v3 0-b:v2 1-a:v1 1-b:v2 newest-3:v3
  1 0-a:v1 0-b:v2 1-a:v3 1-b:v2 newest-3:v3
  END

  behind
  touch server/{0,1}.unmounted
  mirror 1 70
  rm server/0.unmounted
  mirror 2
  equal "a serial no disk took" "$(slots 0)" "6:2 4:4 "
  rm server/1.unmounted

  for file in kernel initrd.sig; do
    behind
    flip server/0/monados/a/$file 216
    align 1
    equal "the version before with a wrong $file at the source" "$(slots 1)" "4:4 2:2 "
  done

  behind
  flip server/0/EFI/monados/grubx64.efi 100
  cp server/1/EFI/monados/grubx64.efi kept-file
  align 1 70
  equal "a wrong GRUB at the source" "$(starts 1) $(cmp server/1/EFI/monados/grubx64.efi kept-file)" "2:2 "

  behind
  rm --recursive server/1/*
  align 1
  same "a blank disk"

  rm --recursive server roots
  mkdir --parents server/0 server/1
  touch server/1.unmounted
  mirror 1
  rm server/1.unmounted
  align 1
  equal "a blank disk beside a single version" "$(slots 1)" "1:1 "

  behind
  for file in kernel initrd.sig; do
    cp server/0/monados/b/$file kept-file
    flip server/0/monados/b/$file 216
    align 1 70
    equal "a source with a wrong $file" "$(slots 1)" "2:2 1:1 "
    cp kept-file server/0/monados/b/$file
  done

  behind
  cp --recursive server/0 server/2
  flip server/0/monados/b/kernel 216
  ${lib.getExe threeDisks} --roots roots --align server/1 2>"$TMPDIR/mirror.log"
  equal "a third disk, whole, after a source with a wrong kernel" "$(starts 1)" "4:4"

  behind
  BAD=server/1/monados/new/initrd align 1 70
  equal "a wrong byte on the disk that is back" "$(slots 1)" "2:2 1:1 "

  behind
  rm --recursive server/0
  cp --recursive server/1 server/0
  align 1 70
  equal "no disk in line" "$(slots 1) $(said)" \
    "2:2 1:1  disk 1 lacks a whole copy of v4, the last version written, or of the one before, and no mounted partition gave one: switch to a new version, by nh os switch --continue-on-activation-failure"
  rm roots/newest-*
  align 1 70
  equal "no version written" "$(said)" "roots does not say which version was written last: switch to one"

  unread="disk 1 is left alone: server/1 cannot be read, and nothing was written to it. It may hold a version that this system did not write, and a switch may write over it. Check its cable and its port, then restart. If it still does not read, replace the disk."
  behind
  touch server/1.unread
  align 1
  equal "a disk whose two versions read" "$(slots 1)" "4:4 3:3 "
  rm server/1/monados/b/grub.cfg.sig
  files 1 >kept-files
  align 1 70
  equal "a disk in line, whose other slot does not read" "$(said) $(files 1 | diff kept-files -)" "$unread "
  rm server/1.unread
  align 1
  equal "a disk in line, whose other slot is damaged" "$(slots 1)" "4:4 3:3 "

  behind
  touch server/1.unread
  rm server/1/monados/?/grub.cfg.sig
  align 1 70
  equal "an old disk that does not read" "$(slots 1) $(said)" " $unread"
  rm server/1.unread

  behind
  member "spare" none 1
  waits "a disk that reads, before its mirror writes it"
  rm server/1/monados/b/grub.cfg.sig
  touch server/1.unread
  polls
  equal "a disk that no longer reads while it waits" "$(slots 1) $(grep --count "cannot be read" "$TMPDIR/mirror.log")" "1:1  0"
  member in_sync 1
  wait $! || true
  equal "a disk that no longer reads once its mirror wrote it" "$(slots 1) $(grep --count "cannot be read" "$TMPDIR/mirror.log")" "1:1  1"
  rm server/1.unread

  behind
  chmod 0 server/1/monados/b
  align 1 70
  chmod 700 server/1/monados/b
  equal "an old disk with a folder that does not open" "$(slots 1) $(said)" "2:2 1:1  $unread"

  behind
  touch server/1.unmounted
  align 1 70
  equal "a partition not mounted" "$(slots 1) $(said)" "2:2 1:1  server/1 is not mounted"
  align 2 64

  behind
  ln --symbolic "$store/v1" roots/newest-3
  touch server/0.unmounted
  align 1 70
  rm server/0.unmounted
  "$server_seal" --esp server/0 --serial 10 --bootspec "$store/v4/boot.json" slot
  ln --symbolic "$store/v4" roots/newest-10
  align 1
  equal "the highest of three records" "$(slots 1)" "10:4 3:3 "

  behind
  flock run/lock bash -c 'touch held; sleep 2; touch released' &
  until [[ -e held ]]; do sleep 0.1; done
  align 1
  equal "another run at work" "$(ls released)" "released"
  wait

  while read -r file wanted; do
    behind
    if { CUT_AT=$file setsid --wait ${lib.getExe mirror} --roots roots --align server/1; } </dev/null 2>"$TMPDIR/mirror.log"; then
      echo "the alignment never wrote $file" >&2
      exit 1
    fi
    equal "the alignment cut before $file" "$(starts 1)" "$wanted"
    chmod --recursive u+w server/1
    align 1
    same "a cut before $file"
  done <<'END'
  server/1/monados/boot.cfg 2:2
  server/1/EFI/monados/grubx64.efi 2:2
  server/1/EFI/monados/inputs 2:2
  server/1/monados/a 2:2
  server/1/monados/b 4:4
  END
''
