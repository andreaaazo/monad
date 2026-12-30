# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  mirror,
  threeDisks,
}:
''
  disks
  runs version in_sync in_sync
  align 1
  equal "a start of both disks" "$(turns)$(<notes)" "none none "

  runs menu faulty in_sync
  chmod a-w server/1/monados
  align 1 70
  chmod u+w server/1/monados
  equal "a disk of the menu that cannot be written" "$(turns)$(<notes)" "none none "
  mkdir --parents server/2/monados
  touch server/2.unmounted
  ${lib.getExe threeDisks} --roots roots --align server/1
  equal "a disk of the menu, beside one that is not mounted" "$(turns)$(<notes)" "none turn=-1 "
  rm --recursive server/2
  ${lib.getExe threeDisks} --roots roots --align server/1
  equal "a disk of the menu, beside one that is missing" "$(turns)$(<notes)" "none turn=-1 noted"
  rm notes
  align 1
  cp --recursive roots theirs
  equal "a disk of the menu" "$(turns)$(<notes)" "none turn=-1 noted"
  mirror 3
  align 1
  equal "a switch on a disk of the menu" "$(turns)$(slots 0)$(slots 1)" "none turn=-1 2:2 1:1 3:3 2:2 "

  mv roots ours
  mv theirs roots
  runs version in_sync faulty
  align 0
  equal "the other disk, on the start after" "$(turns)$(<notes)$(slots 0)" "turn=1000 turn=-1 2:2 1:1 "
  mv "$store/v3" "$store/away"
  align 1 70
  mv "$store/away" "$store/v3"
  equal "the disk of the menu, on the start after" "$(slots 1)$(told)" \
    "3:3 2:2 disk 1 is left alone: server/1 holds v3, which this system did not write, so that disk has worked without the others."$'\n'"a restart starts the other disks, if their monad-boot-align services ended well. Nothing more to do until that disk is back in the mirror, or replaced. To look for its data, restart and choose the last line of the menu, Files missing or old? Start from one disk: if it does not start, they are already gone."
  mv roots theirs
  mv ours roots
  touch server/0.unmounted
  runs version faulty in_sync 2000
  align 1
  rm server/0.unmounted
  equal "a disk of the menu, once the other died" "$(turns)$(<notes)" "turn=1000 turn=2000 "
  runs menu in_sync faulty 3000
  align 0
  equal "the disk that died, chosen in the menu" "$(turns)" "turn=-2001 turn=2000 "

  number() {
    grub-editenv "server/$1/monados/turn" create
    grub-editenv "server/$1/monados/turn" set "turn=$2"
  }
  disks
  cp --recursive roots ours
  touch server/1.unmounted
  mirror 3
  rm --recursive roots server/1.unmounted
  mv ours roots
  runs menu faulty in_sync
  align 1
  timeout 60 ${lib.getExe mirror} --roots roots --align server/0 >"$TMPDIR/mirror.log" 2>&1 &
  polls
  equal "the disk that the menu left out" "$(turns)$(<notes)$(<"$TMPDIR/mirror.log")" \
    "none turn=-1 notedmonad-boot-mirror: disk 0 waits until md holds the store whole on it: /proc/mdstat says how far it is"
  kill $!
  disks
  runs menu faulty in_sync
  align 1
  timeout 60 ${lib.getExe mirror} --roots roots --align server/0 >"$TMPDIR/mirror.log" 2>&1 &
  polls
  echo in_sync >blocks/md_system/md/dev-dm-0/state
  ends "a disk that joins the one of the menu"
  equal "a disk that joins the one of the menu" "$(turns)" "turn=-1 turn=-1 "
  rm server/0/monados/turn
  runs version in_sync in_sync
  align 1
  equal "a disk of the menu, back in the mirror of the other" "$(turns)" "none turn=0 "
  echo broken >server/1/monados/turn
  align 1
  equal "a number that does not read" "$(<server/1/monados/turn)" broken
  for number in junk - 99999999999; do
    number 1 "$number"
    runs version in_sync in_sync
    align 1
    equal "a number that is none" "$(turns)" "none turn=$number "
  done

  disks
  number 0 -3
  runs menu faulty in_sync
  align 1
  equal "a disk of the menu, beside one that was too" "$(turns)" "turn=-3 turn=-4 "
  for number in 0 1; do
    number 0 "$number"
    runs menu in_sync in_sync
    align 1
    equal "two disks of the menu, one not yet below zero" "$(turns)$(<notes)" "turn=$number turn=-1 "
  done
  align 0
  equal "two disks of the menu" "$(turns)$(<notes)" "turn=-1 turn=-1 noted"
  number 0 0
  number 1 2
  runs version in_sync in_sync
  align 0
  equal "a disk back in the mirror of one that went on alone" "$(turns)" "turn=2 turn=2 "

  disks
  runs version in_sync faulty 2000
  align 0
  rm --recursive server/1/*
  echo in_sync >blocks/md_system/md/dev-dm-1/state
  align 1
  equal "a blank disk in the place of one that died" "$(turns)$(slots 1)" "turn=2000 turn=2000 2:2 1:1 "

  disks
  runs version in_sync faulty 2000
  align 0
  equal "a disk that starts alone" "$(turns)$(cat notes 2>&1)" "turn=2000 none "
  touch server/0.unmounted
  runs version faulty in_sync 3000
  align 1
  mv server/0.unmounted server/1.unmounted
  equal "the other disk, alone after it" "$(turns)$(<notes)" "turn=2000 turn=3000 "
  runs version in_sync faulty 4000
  align 0
  rm server/1.unmounted
  equal "the first disk, alone again" "$(turns)$(<notes)" "turn=4000 turn=3000 "
  runs version faulty in_sync 0
  echo "faked-system-time 20000101T000000" >"$keys/gnupg/gpg.conf"
  align 1
  rm "$keys/gnupg/gpg.conf"
  equal "a clock at zero, beside a disk that started later" "$(turns)$(<notes)" "turn=4000 turn=4001 clock=lost clock 4000"
  align 1
  equal "a second look at the same start" "$(turns)" "turn=4000 turn=4001 clock=lost "
  echo in_sync >blocks/md_system/md/dev-dm-0/state
  align 0
  equal "a clock at zero, once each disk is in" "$(turns)$(<notes)" "turn=4001 clock=lost turn=4001 clock=lost clock 4000"
  cp --recursive server lost
  runs version in_sync in_sync 4000
  align 0
  equal "the start after, with each disk in" "$(turns)$(<notes)" "turn=4001 turn=4001 clock=lost "
  align 1
  equal "the start after, on each disk" "$(turns)$(<notes)" "turn=4001 turn=4001 "
  rm --recursive server
  mv lost server
  runs version in_sync faulty 5000
  align 0
  equal "a disk whose last start had no clock, out of this one" "$(turns)$(<notes)" "turn=5000 turn=4001 clock=lost undated server/1"
  runs version faulty in_sync 6000
  align 1
  equal "the same disk, alone with its clock right" "$(turns)$(<notes)" "turn=5000 turn=6000 "
  runs menu in_sync faulty 0
  align 0
  equal "a disk of the menu, with a clock at zero" "$(turns)$(<notes)" "turn=-6001 clock=lost turn=6000 clock 6000"$'\n'noted
  number 0 5000
  number 0 4001
  grub-editenv server/1/monados/turn set turn=4001 clock=lost
  touch server/1.unmounted
  runs "" in_sync faulty 4000
  align 0
  equal "a clock that went back, on a start that says no reason" "$(turns)$(<notes)" "turn=4002 clock=lost turn=4001 clock=lost clock 4001"
  number 0 0
  runs version in_sync faulty 499
  align 0
  rm server/1.unmounted
  equal "a clock before the last version" "$(turns)$(<notes)" "turn=499 clock=lost turn=4001 clock=lost clock 500"
  number 1 -500
  touch server/0.unmounted
  runs version faulty in_sync 0
  align 1
  rm server/0.unmounted
  equal "a disk of the menu, alone with a clock at zero" "$(turns)$(<notes)" "turn=499 clock=lost turn=501 clock=lost clock 500"

  disks
  for n in 0 1; do
    touch "server/$((1 - n)).unmounted"
    if ((n)); then runs version faulty in_sync 0; else runs version in_sync faulty 0; fi
    align "$n"
    rm "server/$((1 - n)).unmounted"
  done
  equal "two disks that started alone in turn with a clock at zero" "$(turns)" "turn=1 clock=lost turn=1 clock=lost "
  runs version in_sync faulty 7000
  align 0
  equal "both of them, with the clock right" "$(turns)$(<notes)" "turn=7000 turn=1 clock=lost undated server/1"
  runs version in_sync faulty 0
  align 0
  equal "both of them, with a clock at zero" "$(<notes)" "undated server/1"$'\n'"clock 7000"

  disks
  runs version in_sync in_sync 0
  align 0
  align 1
  equal "a clock at zero, with each disk in" "$(turns)$(<notes)" "none none "

  disks
  number 0 5
  runs menu faulty in_sync
  align 1
  equal "a disk of the menu, before it is kept" "$(turns)$(<notes)" "turn=5 turn=-6 noted"
  says kept 1
  equal "a disk of the menu, once it is kept" "$(turns)$(<notes)" "turn=5 turn=1000 kept"
  says menu 1
  equal "a disk of the menu, whose keep was undone" "$(turns)$(<notes)" "turn=5 turn=-6 noted"
  says kept 1
  echo in_sync >blocks/md_system/md/dev-dm-0/state
  align 0
  equal "the disk that was erased, once it is a copy" "$(turns)" "turn=1000 turn=1000 "
  number 0 2
  number 1 3
  runs kept in_sync in_sync
  align 1
  equal "two disks kept, one with no turn yet" "$(turns)$(<notes)" "turn=2 turn=3 "
  align 0
  equal "two disks kept" "$(turns)$(<notes)" "turn=3 turn=3 kept"
''
