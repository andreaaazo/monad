# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, mirror }: ''
  try() {
    run_mirror "''${3:-0}" --trial "$store/v$1" "$store/v$2"
  }
  trials() {
    local folder
    for folder in server/?/monados/trial; do
      if signed "$folder/grub.cfg"; then
        echo -n "$(serial "''${folder%/monados/*}" trial):$(slot_version "$folder"):$([[ ! -f $folder/tried ]] && echo none || grub-editenv "$folder/tried" list) "
      fi
    done
  }
  starting() {
    local n
    for n in 0 1; do
      grub-editenv "server/$n/monados/trial/tried" set tried=1
    done
  }

  disks
  rm state/kept
  try 3 2
  equal "a trial" "$(slots 0)$(slots 1)$(trials)" "2:2 1:1 2:2 1:1 3:3: 3:3: "
  equal "the roots of a trial" "$(roots)" "0-a:v1 0-b:v2 0-trial:v3 1-a:v1 1-b:v2 1-trial:v3 newest-2:v2 "
  equal "a trial, for the guard" "$(kept)$(sed "s|$store/||" state/waits)" "v2 v3"
  equal "the next command" "$(tail --lines=2 "$TMPDIR/mirror.log" | sed "s|$store/||g")" \
    "monad-boot-mirror: v3 starts once at the next restart, on trial: after that v2 starts again, unless you confirm it. When the server can restart, type:
    sudo systemctl reboot"
  equal "the start of a trial" "$(grub-editenv server/1/monados/trial/parameters list | grep '^parameters=' | sed "s|$store/||")" \
    "parameters=init=/nix/store/v3/init quiet monad.minutes=3 rdinit=/monad-guard monad.minutes=2 monad.back=switch monad.base=v2"
  cat "$store/i3x-initrd/initrd" "$store/guard-2" | cmp - server/1/monados/trial/initrd
  cmp server/1/monados/trial/grub.cfg server/1/monados/a/grub.cfg
  starting
  align 1
  equal "a trial that started" "$(trials)$(roots)" "3:3:tried=1 3:3:tried=1 0-a:v1 0-b:v2 0-trial:v3 1-a:v1 1-b:v2 1-trial:v3 newest-2:v2 "
  try 4 2
  equal "a trial after another" "$(slots 0)$(slots 1)$(trials)" "4:2 1:1 4:2 1:1 5:4: 5:4: "
  starting
  mirror 4
  equal "a trial confirmed" "$(slots 0)$(slots 1)$(trials)$(ls state)" "5:4 4:2 5:4 4:2 kept"
  equal "the roots of a trial confirmed" "$(roots)" "0-a:v4 0-b:v2 1-a:v4 1-b:v2 newest-5:v4 "
  equal "the last word of a version for good" "$(tail --lines=1 "$TMPDIR/mirror.log" | sed "s|$store/||g")" \
    "monad-boot-mirror: v4 is written for good: each restart starts it from now on."
  run_mirror 64 --trial "$store/v3" --align server/1

  disks
  try 3 2
  touch server/1.unmounted
  mirror 3
  rm server/1.unmounted
  equal "the roots of a trial confirmed, with a disk out" "$(roots)" "0-a:v3 0-b:v2 1-a:v1 1-b:v2 newest-3:v3 "

  disks
  UNENDED=server/1/monados/trial/grub.cfg.sig ${lib.getExe mirror} --roots roots --trial "$store/v3" "$store/v2" 2>"$TMPDIR/mirror.log"
  equal "the roots of a trial whose last sync failed on a disk" "$(trials)$(roots)" \
    "3:3: 3:3:none 0-a:v1 0-b:v2 0-trial:v3 1-a:v1 1-b:v2 1-trial:v3 newest-2:v2 "
  chmod --recursive a-w server/1
  try 4 2
  chmod --recursive u+w server/1
  equal "the roots of a trial, with an older one on a disk left out" "$(roots)" "0-a:v1 0-b:v2 0-trial:v4 1-a:v1 1-b:v2 newest-4:v2 "

  disks
  try 3 1
  equal "a trial over the version before the newest" "$(slots 0)$(slots 1)$(trials)" "3:1 2:2 3:1 2:2 4:3: 4:3: "
  equal "the start of a trial over one that says no way back" "$(grub-editenv server/0/monados/trial/parameters list | grep '^parameters=' | sed "s|$store/||")" \
    "parameters=init=/nix/store/v3/init quiet monad.minutes=3 rdinit=/monad-guard monad.minutes=1 monad.base=v1"

  disks
  mirror 4
  try 3 4
  equal "the start of a trial over one that restarts" "$(grub-editenv server/0/monados/trial/parameters list | grep '^parameters=' | sed "s|$store/||")" \
    "parameters=init=/nix/store/v3/init quiet monad.minutes=3 rdinit=/monad-guard monad.minutes=4 monad.back=restart monad.base=v4"

  disks
  try 3 2
  touch server/1.unmounted
  mirror 1
  rm server/1.unmounted
  equal "an old trial on a disk that was out" "$(starts 0) $(trials)" "4:1 3:3: "
  align 1
  equal "an old trial on a disk back" "$(starts 1) $(roots)" "4:1 0-a:v1 0-b:v2 1-a:v1 1-b:v2 newest-4:v1 "
  try 4 1
  equal "a trial over an old one" "$(starts 0) $(starts 1) $(trials)" "4:1 4:1 5:4: 5:4: "

  disks
  touch server/1.unmounted
  try 3 2
  rm server/1.unmounted
  equal "a trial with a disk out" "$(trials)$(roots)" "3:3: 0-a:v1 0-b:v2 0-trial:v3 1-a:v1 1-b:v2 newest-2:v2 "

  disks
  BAD=server/0/monados/trial/initrd try 3 2
  equal "a wrong byte in the trial of a disk" "$(trials)$(grep warning "$TMPDIR/mirror.log" | sed "s|$store/||g")" \
    "3:3: monad-boot-mirror: warning: disk 0 holds no trial of v3: when it alone is left, v2 starts."
  disks
  touch server/1.unmounted
  BAD=server/0/monados/trial/initrd try 3 2 70
  equal "a trial no disk took" "$(slots 0)$(trials)$(ls state) $(said)" "2:2 1:1 kept no disk took v3: the server starts v2"

  disks
  mkdir "$store/v9"
  jq --compact-output '."org.nixos.bootspec.v1" |= (.toplevel = $version | .kernelParams += [$word])' \
    --arg version "$store/v9" --arg word "$(printf %0770d 0)" "$store/v3.json" >"$store/v9/boot.json"
  try 9 2 70
  equal "a trial whose words do not fit" "$(slots 0)$(slots 1)$(trials) $(said)" "2:2 1:1 2:2 1:1  no disk took v9: the server starts v2"
  mirror 9
  equal "the same words in a slot" "$(slots 0)$(slots 1)" "3:9 2:2 3:9 2:2 "
  rm --recursive "$store/v9"

  disks
  jq --compact-output 'del(."org.monados.boot.v1".guard)' "$store/v3/boot.json" >"$TMPDIR/unguarded.json"
  exits 65 --esp server/0 --keys keys --bootspec "$TMPDIR/unguarded.json" --base "$store/v2/boot.json" trial
  exits 65 --esp server/0 --keys keys --bootspec "$store/v3/boot.json" --base "$TMPDIR/unguarded.json" trial
  exits 65 --esp server/0 --keys keys --bootspec "$store/v3/boot.json" --base "$store/v2.json" trial
  equal "a trial with no guard, or no minutes" "$(slots 0)$(trials)" "2:2 1:1 "

  while read -r file slot trial wanted; do
    disks
    if { CUT_AT=$file setsid --wait ${lib.getExe mirror} --roots roots --trial "$store/v3" "$store/v2"; } </dev/null 2>"$TMPDIR/mirror.log"; then
      echo "the mirror never wrote $file" >&2
      exit 1
    fi
    equal "a trial cut before $file" "$(starts) $(trials)" "2:2 ''${wanted:+$wanted }"
    try 3 2
    equal "a trial cut before $file, then again" "$(starts 0) $(starts 1) $(trials)" "$slot:2 $slot:2 $trial:3: $trial:3: "
  done <<'END'
  server/0/monados/trial/initrd.sig 2 3
  server/0/monados/trial/grub.cfg.sig 2 3
  server/1/monados/trial/kernel.sig 4 5 3:3:
  server/1/monados/trial/grub.cfg.sig 4 5 3:3:
  END

  disks
  try 3 2
  starting
  if { CUT_AT=server/0/monados/a/grub.cfg.sig setsid --wait ${lib.getExe mirror} --roots roots "$store/v3"; } </dev/null 2>"$TMPDIR/mirror.log"; then
    echo "the confirmation never wrote a slot" >&2
    exit 1
  fi
  equal "a confirmation cut" "$(starts) $(trials)" "2:2 3:3:tried=1 "
  mirror 3
  equal "a confirmation cut, then again" "$(starts 0) $(starts 1) $(trials)" "3:3 3:3 "

  disks
  try 3 2
  touch server/1.unmounted
  mirror 4
  run_mirror 0 --retire
  rm server/1.unmounted
  align 1
  equal "a trial that a disk kept while it was out" "$(slots 1)$(trials)$(roots)" "4:4 0-a:v4 1-a:v4 newest-4:v4 "
''
