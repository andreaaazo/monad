# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

''
  foreign() {
    told | sed --quiet 's/, which .*//p'
  }

  mkdir away split
  disks
  touch server/1.unmounted
  mirror 3
  mv server/0 roots away
  mkdir server/0
  cp --recursive mirrored/roots .
  mv server/1.unmounted server/0.unmounted
  mirror 4
  equal "each disk updated while the other was out" "$(starts 1)$(ls -A server/0)" "3:4"
  rm --recursive roots server/0 server/0.unmounted
  mv away/0 server/0
  mv away/roots .
  cp --recursive server roots split
  mirror 3
  equal "one serial for two versions, then the first" "$(slots 0)$(slots 1)" "4:3 2:2 4:3 3:4 "

  disks split
  runs version in_sync faulty 900
  align 0
  says kept 0
  says kept 1 70
  echo in_sync >blocks/md_system/md/dev-dm-1/state
  says kept 1 70
  equal "the disk that was erased, with a version that is gone" "$(turns)$(foreign)" "turn=1000 none disk 1 is left alone: server/1 holds v4"
  mirror 1
  align 1
  equal "the disk that was erased, after a switch" "$(starts 0) $(starts 1) $(turns)" "4:1 4:1 turn=1000 turn=1000 "

  disks split
  runs menu faulty in_sync
  align 1 70
  equal "a disk of the menu that holds an unknown version" "$(turns)$(foreign)" "none turn=-1 disk 1 is left alone: server/1 holds v4"

  disks split
  align 1 70
  equal "a version of the other half, of the same serial" "$(slots 1) $(told)" \
    "3:4 2:2  disk 1 is left alone: server/1 holds v4, which this system did not write, so that disk has worked without the others."$'\n'"before any restart, choose. To look for its data, restart and choose the last line of the menu, Files missing or old? Start from one disk: if it does not start, they are already gone. To give them up, type nh os switch --continue-on-activation-failure."
  mirror 1
  align 1
  equal "a version of the other half, then a switch" "$(starts 0) $(starts 1)" "4:1 4:1"

  apart="disk 1 is left alone: server/1 holds v4, which this system did not write, so that disk has worked without the others."$'\n'
  look="To look for its data, restart and choose the last line of the menu, Files missing or old? Start from one disk: if it does not start, they are already gone."
  restart="a restart starts the other disks, if their monad-boot-align services ended well. Nothing more to do until that disk is back in the mirror, or replaced. $look"
  while read -r state slot what; do
    disks split
    member "$state" "$slot" 1
    align 1 70
    equal "a version of the other half, $what" "$(slots 1) $(told)" "3:4 2:2  $apart$restart"
    mirror 1
    equal "a version of the other half, $what, then a switch" "$(starts 0) $(slots 1)" "4:1 3:4 2:2 "
    mv "$store/v4" "$store/away"
    align 1 70
    equal "a version of the other half, $what, after a switch" "$(slots 1) $(told)" "3:4 2:2  $apart$restart"
    member in_sync 1
    align 1 70
    mv "$store/away" "$store/v4"
    equal "a version of the other half, $what, a switch, then in" "$(slots 1) $(told)" \
      "3:4 2:2  ''${apart}before any restart, choose. $look To give them up, type nh os switch --continue-on-activation-failure."
  done <<'END'
  faulty none out of the mirror
  spare 1 copied onto
  END

  disks split
  rm blocks/md_system/md/dev-dm-1/state
  align 1 70
  equal "a version of the other half, when md cannot be read" "$(slots 1) $(told | sed '/^line /d')" "3:4 2:2  disk 1 is left alone: server/1 holds v4, which this system did not write, so that disk has worked without the others."

  disks split
  "$server_seal" --esp server/1 --serial 5 --bootspec "$store/v2/boot.json" slot
  align 1 70
  equal "a known version of the other half, of a higher serial" "$(slots 1) $(foreign)" \
    "5:2 3:4  disk 1 is left alone: server/1 holds v2"

  disks split
  mirror 1
  rm --recursive server/1
  cp --recursive split/server/1 server/1
  mv "$store/v4" "$store/away"
  align 1 70
  mv "$store/away" "$store/v4"
  equal "a version this store lacks, of a lower serial" "$(slots 1) $(foreign)" \
    "3:4 2:2  disk 1 is left alone: server/1 holds v4"

  disks split
  mv server/1/monados/a/grub.cfg.sig server/1.missed
  align 1 70
  equal "a version of the other half that is missed once" "$(slots 1) $(foreign)" \
    "3:4 2:2  disk 1 is left alone: server/1 holds v4"
  rm server/1/monados/b/grub.cfg.sig
  touch server/1.unread
  align 1 70
  equal "a version of the other half beside a slot that does not read" "$(slots 1) $(foreign)" \
    "3:4  disk 1 is left alone: server/1 holds v4"
  rm server/1.unread
''
