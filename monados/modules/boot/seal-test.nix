# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  inherit (import ./seal-test/stand-ins.nix { inherit lib pkgs; })
    faultyDisk
    firmware
    flip
    partitionWithoutUdev
    twoPartitions
    ;

  seal =
    settings:
    import ./seal.nix (
      {
        dispatcher = "boot.cfg";
        esp = "/boot";
        keys = "keys";
        steps = [
          "files"
          "commit"
          "slot"
          "image"
        ];
        inherit lib;
        pkgs = pkgs // {
          coreutils = faultyDisk;
        };
      }
      // settings
    );

  otherSeal = seal { timeout = 8; };

  nullSeal = seal { timeout = null; };

  entrySeal = seal {
    steps = [ "entry" ];
    timeout = 2;
    pkgs = pkgs // {
      efibootmgr = firmware;
      util-linux = partitionWithoutUdev;
    };
  };

  mirrorOf =
    partitions:
    import ./mirror.nix {
      inherit lib partitions;
      blocks = "blocks";
      choice = "choice";
      devices = map (partition: "${partition}/monados") partitions;
      notes = "notes";
      keys = "keys";
      pkgs = pkgs // {
        coreutils = faultyDisk;
        efibootmgr = firmware;
        util-linux = twoPartitions;
      };
      state = "state";
      timeout = 2;
      turn = "turn";
    };

  partitions = [
    "server/0"
    "server/1"
  ];

  mirror = mirrorOf partitions;

  oneDisk = mirrorOf [ "server/0" ];

  threeDisks = mirrorOf (partitions ++ [ "server/2" ]);

  hook = import ./hook.nix {
    inherit lib pkgs;
    booted = "booted";
    state = "state";
    mirror = pkgs.writeShellScriptBin "mirror" ''echo "$@ is written"'';
  };

  begin = ''
    set -o errexit -o nounset -o pipefail
    TMPDIR=$(mktemp --directory --tmpdir=/dev/shm)
    export TMPDIR HOME=$TMPDIR
    cd "$TMPDIR"
    first_seal=${seal { timeout = 7; }}/bin/monad-boot-seal
    keys=$TMPDIR/keys
    store=$TMPDIR/store
    mkdir --mode=0700 --parents "$keys/gnupg" "$store"
    printf 'keydir: %s\nguid: %s\nfiles_db: %s\nbundles_db: %s\n' \
      "$keys/keys" "$keys/GUID" "$keys/files.json" "$keys/bundles.json" >"$TMPDIR/sbctl.conf"
    sbctl --config "$TMPDIR/sbctl.conf" create-keys >/dev/null
    gpg --homedir "$keys/gnupg" --batch --passphrase "" \
      --quick-gen-key "monadOS boot" rsa4096 sign never 2>/dev/null
    gpg --homedir "$keys/gnupg" --batch --export --output "$keys/grub.pub"

    signed() {
      [[ -f $1.sig ]] && gpg --homedir "$keys/gnupg" --batch --ignore-time-conflict --verify -- "$1.sig" "$1" >/dev/null 2>&1
    }
    pe() {
      sbverify --cert "$keys/keys/db/db.pem" "$1" >/dev/null 2>&1
    }

    version() {
      local -r n=$1
      mkdir --parents "$store/k''${n}x-linux" "$store/i''${n}x-initrd"
      grub-mkimage --format=x86_64-efi --output="$store/k''${n}x-linux/bzImage" --prefix="/v$n" normal
      head --bytes=4096 /dev/urandom >"$store/i''${n}x-initrd/initrd"
      printf '{"org.nixos.bootspec.v1":{"toplevel":"/nix/store/v%s","kernel":"%s","initrd":"%s","init":"/nix/store/v%s/init","kernelParams":["quiet"]},"org.monados.boot.v1":{"guard":"%s","disks":[{"partition":"server/0","device":"/dev/esp-0"},{"partition":"server/1","device":"/dev/esp-1"}]}}' \
        "$n" "$store/k''${n}x-linux/bzImage" "$store/i''${n}x-initrd/initrd" "$n" "$store/guard-$n" >"$store/v$n.json"
      echo "guard $n" >"$store/guard-$n"
    }

    slot_version() {
      signed "$1/kernel" && pe "$1/kernel" && signed "$1/initrd" && signed "$1/parameters" || return 1
      grub-editenv "$1/parameters" list | grep --only-matching --extended-regexp 'toplevel=.*/v[0-9]+$' |
        grep --only-matching --extended-regexp '[0-9]+$'
    }
    serial() {
      if signed "$1/monados/$2/parameters"; then
        grub-editenv "$1/monados/$2/parameters" list | grep --only-matching --extended-regexp '^serial=[0-9]+$' |
          grep --only-matching --extended-regexp '[0-9]+$' || echo 0
      else
        echo 0
      fi
    }
    exits() {
      local -r wanted=$1
      local status=0
      shift
      "$first_seal" "$@" 2>/dev/null || status=$?
      if ((status != wanted)); then
        echo "monad-boot-seal $* exited $status, not $wanted" >&2
        exit 1
      fi
    }

    for n in 1 2 3 4 5; do
      version "$n"
    done

    export CALLS=$TMPDIR/calls ENTRIES
    windows=$'Boot0000* Windows Boot Manager\tHD(2,GPT,aaaa-02,0x800,0x32000)/bootmgfw.efi'
  '';

  trialSteps = ''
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
  '';

  retireSteps = ''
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
  '';

  turnSteps = ''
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
  '';

  server = import ./seal-test/server.nix { inherit lib mirror; };

  parts = {
    align =
      server
      + import ./seal-test/align.nix {
        inherit
          lib
          mirror
          oneDisk
          threeDisks
          ;
      };
    halves = server + import ./seal-test/halves.nix;
    mirror =
      server
      + import ./seal-test/mirror.nix {
        inherit
          hook
          lib
          mirror
          pkgs
          ;
      };
    retire = server + retireSteps;
    seal =
      import ./seal-test/seal.nix { inherit lib nullSeal; }
      + import ./seal-test/image.nix { inherit lib otherSeal; }
      + import ./seal-test/damage.nix
      + import ./seal-test/keys.nix
      + import ./seal-test/entry.nix { inherit entrySeal lib; };
    trial = server + trialSteps;
    turn = server + turnSteps;
  };
in
pkgs.linkFarmFromDrvs "test-seal" (
  lib.mapAttrsToList (
    name: steps:
    pkgs.runCommand "test-seal-${name}"
      {
        nativeBuildInputs = [
          flip
          pkgs.coreutils
          pkgs.cpio
          pkgs.diffutils
          pkgs.gnugrep
          pkgs.gnupg
          pkgs.grub2_efi
          pkgs.jq
          pkgs.sbctl
          pkgs.sbsigntool
          pkgs.util-linux
          pkgs.zstd
        ];
      }
      ''
        ${begin}
        ${steps}
        gpgconf --homedir "$keys/gnupg" --kill all
        touch "$out"
      ''
  ) parts
)
