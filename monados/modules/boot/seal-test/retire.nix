# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

''
  retire() {
    run_mirror "''${1:-0}" --retire
  }
  out() {
    disks
    touch server/1.unmounted
    "$@"
    rm server/1.unmounted
  }
  turn() {
    grub-editenv "server/$1/monados/turn" list | sed 's/^turn=//'
  }

  disks
  mirror 3
  retire
  equal "the versions before the last, retired" "$(slots 0)$(slots 1)$(roots)" "3:3 3:3 0-a:v3 1-a:v3 newest-3:v3 "
  equal "what a mirror with no floor finds among its roots" "$(find roots -mindepth 1 ! -type l)" ""
  equal "the turn of a disk of the last version" "$(($(turn 0) > $(date +%s) - 60)) $(($(turn 0) - $(turn 1)))" "1 0"

  disks
  mirror 3
  mirror 4
  retire
  equal "the last version in the second slot" "$(slots 0)$(slots 1)" "4:4 4:4 "

  renew() {
    mirror 3
    retire
  }
  out renew
  equal "the versions of a disk that is out" "$(slots 0)$(slots 1)$(roots)" "3:3 2:2 1:1 0-a:v3 1-a:v1 1-b:v2 newest-3:v3 "
  align 1
  equal "a disk back with versions retired without it" "$(slots 1)$(roots)" "3:3 0-a:v3 1-a:v3 newest-3:v3 "

  out renew
  touch server/1.unmounted
  mirror 4
  rm server/1.unmounted
  align 1
  equal "that disk, back after one more version" "$(slots 1)$(roots)" "4:4 3:3 0-a:v3 0-b:v4 1-a:v4 1-b:v3 newest-4:v4 "

  disks
  mirror 3
  echo 3 >roots-floor
  align 0
  equal "a power cut before the versions leave a disk" "$(slots 0)$(roots)" "3:3 0-a:v3 1-a:v3 1-b:v2 newest-3:v3 "

  disks
  mirror 3
  grub-editenv server/0/monados/turn create
  grub-editenv server/0/monados/turn set turn=4000000000
  retire
  equal "a turn past what the clock says" "$(turn 0) $(turn 1)" "4000000001 4000000001"

  out mirror 3
  retire 70
  equal "a disk here that lacks the last version" "$(slots 0)$(slots 1)$(ls | grep --count roots-floor) $(said)" \
    "3:3 2:2 2:2 1:1 0 nothing was retired: disk 1 does not hold v3, the last version written, yet"

  out mirror 3
  member spare 0 1
  grub-editenv server/1/monados/turn create
  grub-editenv server/1/monados/turn set turn=4000000000
  retire
  member in_sync 1
  equal "a disk here that md still fills" "$(slots 0)$(slots 1)$(turn 0)" "3:3 2:2 1:1 4000000001"

  disks
  mirror 3
  flip server/0/monados/a/kernel 216
  retire 70
  equal "the last version, damaged on a disk" "$(slots 0)" "3:none 2:2 "

  disks
  rm roots/newest-*
  retire 70
  equal "no last version" "$(slots 0)$(said)" "2:2 1:1 roots does not say which version was written last: switch to one"

  disks
  touch server/{0,1}.unmounted
  retire 70
  equal "no disk to retire from" "$(said)" "no disk here holds v2, the last version written: nothing was retired"
  rm server/{0,1}.unmounted
''
