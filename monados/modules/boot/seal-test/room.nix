# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

''
  full() {
    (
      trap "" XFSZ
      ulimit -f 1024
      "$@"
    )
  }
  held() {
    "$first_seal" --esp pc --slots | sed 's|/nix/store/||' | xargs
  }
  head --bytes=2M /dev/urandom >"$store/i3x-initrd/initrd"

  disks
  full try 3 2 70
  equal "a trial with no room" "$(slots 0)$(slots 1)$(trials)" "2:2 1:1 2:2 1:1 "
  full mirror 3 70
  equal "what a server starts after a version with no room" "$(starts 0) $(starts 1)" "2:2 2:2"
  mirror 3
  equal "the same version, once there is room" "$(slots 0)$(slots 1)" "3:3 2:2 3:3 2:2 "

  mkdir pc
  for n in 1 2; do exits 0 --esp pc --bootspec "$store/v$n.json" slot; done
  full exits 70 --esp pc --bootspec "$store/v3.json" slot
  equal "the slot of a PC after a version with no room" "$(held)" "b 2 v2"
  exits 0 --esp pc --bootspec "$store/v3.json" slot
  equal "the slots of a PC, once there is room" "$(held)" "a 3 v3 b 2 v2"
''
