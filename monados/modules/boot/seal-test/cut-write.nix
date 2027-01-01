# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

''
  cut() {
    (
      trap "" XFSZ
      ulimit -f 4096
      "$@"
    )
  }
  cuts() {
    grep --count --line-regexp --fixed-strings "cat: write error: File too large" "$TMPDIR/mirror.log"
  }
  first() {
    "$first_seal" --esp pc --slots | sort --reverse --numeric-sort --key=2 | head --lines=1 | sed 's|/nix/store/||'
  }
  head --bytes=6M /dev/urandom >"$store/i3x-initrd/initrd"

  disks
  cut try 3 2 70
  equal "the disks where the write of a trial was cut" "$(cuts)" "2"
  equal "the versions of a server, once the write of a trial was cut" "$(slots 0)$(slots 1)$(trials)" "2:2 1:1 2:2 1:1 "
  cut mirror 3 70
  equal "the disks where the write of a version was cut" "$(cuts)" "2"
  equal "what a server starts, once the write of a version was cut: the older one is lost, a known fault" "$(starts 0) $(starts 1)" "2:2 2:2"
  mirror 3
  equal "the same version, written whole" "$(slots 0)$(slots 1)" "3:3 2:2 3:3 2:2 "

  mkdir pc
  for n in 1 2; do exits 0 --esp pc --bootspec "$store/v$n.json" slot; done
  cut exits 70 --esp pc --bootspec "$store/v3.json" slot
  equal "the newest slot of a PC, once the write of a version was cut: the older one is lost, a known fault" "$(first)" "b 2 v2"
''
