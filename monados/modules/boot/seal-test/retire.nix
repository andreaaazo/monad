# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

''
  retire() {
    rm --force "$TMPDIR/.gone"
    run_mirror "''${1:-0}" --retire
    if ((''${1:-0} == 0)); then
      equal "what a power cut after it would bring back" "$(sed --quiet --regexp-extended '/^(server|roots)[/]/p' "$TMPDIR/.gone")" ""
    fi
  }
  only_from() {
    echo "from now on only v3 starts from $1. Any other disk that was ever in this server may still start an older version: never start the server from it."
  }
  left_out() {
    echo "warning: disk 1 is left out: $1. $2, monad-boot-align-1 takes the older versions from it, or systemctl --failed names it. If the disk is lost for good, put a new one in its place: monad-disks --help says how."
    only_from "disk 0"
  }
  refused() {
    echo "nothing was retired: disk $1 does not hold v3, the last version written, whole. Type sudo systemctl restart monad-boot-align-$1, which mends it, or fails and sudo systemctl status monad-boot-align-$1 says why: then type this again"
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
  equal "what it says once each disk starts the last version alone" "$(told)" "$(only_from "disk 0 and disk 1")"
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
  equal "what it says of a disk that is out" "$(told)" "$(left_out "server/1/monados, for server/1, is not mounted" "Once it is connected and the server restarts")"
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
    "3:3 2:2 2:2 1:1 0 $(refused 1)"

  out mirror 3
  member spare 0 1
  grub-editenv server/1/monados/turn create
  grub-editenv server/1/monados/turn set turn=4000000000
  retire
  member in_sync 1
  equal "a disk here that md still fills" "$(slots 0)$(slots 1)$(turn 0)" "3:3 2:2 1:1 4000000001"
  equal "what it says of a disk that md still fills" "$(told)" "$(left_out "md does not hold the store whole on it, as sudo monad-disks status says" "Once md does, at the next start if not before")"
  align 1
  equal "that disk, once md filled it" "$(slots 1)" "3:3 "

  for lost in server/1/monados/turn.new server/1/monados/b roots/1-b; do
    disks
    mirror 3
    [[ $lost != *.new ]] || mkdir "$lost"
    LOST=$lost retire 70
    equal "a disk whose $lost stays" "$(slots 0) $(told | sed '/^line [0-9]*: /d')" "3:3  disk 1 is not done, and the error above says why: type this again. The next start does it too, or systemctl --failed names monad-boot-align-1.
  $(only_from "disk 0")"
    rm --recursive --force server/1/monados/turn.new
    retire
    equal "a disk whose $lost stayed, once typed again" "$(slots 0)$(slots 1)$(roots)" "3:3 3:3 0-a:v3 1-a:v3 newest-3:v3 "
  done

  disks
  mirror 3
  flip server/1/monados/a/kernel 216
  retire 70
  equal "the last version, damaged on a disk" "$(slots 0)$(slots 1)$(ls | grep --count roots-floor) $(said)" "3:3 2:2 3:none 2:2 0 $(refused 1)"
  status=0
  "$server_seal" --esp server/1 --serial 3 retire 2>"$TMPDIR/mirror.log" || status=$?
  equal "the last version, damaged, with nobody who looked before" "$status $(slots 1)" "70 3:none 2:2 "
  align 1
  retire
  equal "the last version, mended on that disk" "$(slots 0)$(slots 1)" "3:3 3:3 "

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
