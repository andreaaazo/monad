# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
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

  flip = pkgs.writeShellApplication {
    name = "flip";
    runtimeInputs = [
      pkgs.coreutils
      pkgs.diffutils
    ];
    text = ''
      before=$(mktemp)
      cat -- "$1" >"$before"
      chmod u+w "$1"
      for byte in X Y; do
        printf %s "$byte" | dd of="$1" bs=1 seek="$2" conv=notrunc status=none
        cmp --silent -- "$before" "$1" || exit 0
      done
    '';
  };

  faultyDisk = pkgs.symlinkJoin {
    name = "faulty-disk";
    paths = [
      (pkgs.writeShellScriptBin "mv" ''
        if [[ ''${!#} == "''${CUT_AT:-}" ]]; then kill -KILL 0; fi
        if [[ -n ''${CUT:-} ]]; then
          left=$(<"$CUT")
          echo "$((left - 1))" >"$CUT"
          if ((left == 1)); then kill -KILL 0; fi
        fi
        exec ${pkgs.coreutils}/bin/mv "$@"
      '')
      (pkgs.writeShellScriptBin "sync" ''
        if [[ -f ''${BAD:-} ]]; then cp --no-preserve=mode -- "$BAD" "$TMPDIR/on-disk"; fi
        if [[ -n ''${SYNCED:-} ]]; then echo "$*" >>"$SYNCED"; fi
        exec ${pkgs.coreutils}/bin/sync "$@"
      '')
      (pkgs.writeShellScriptBin "dd" ''
        if [[ $* == "if=/dev/part-"?" of=/dev/null bs=1M iflag=direct status=none" ]]; then
          disk=server/''${1##*-}
          if [[ -e $disk.missed ]]; then mv "$disk.missed" "$disk.read"; fi
          [[ ! -e $disk.unread ]]
          exit
        fi
        if [[ -n ''${BAD:-} && $* == "if=$BAD iflag=nocache count=0 "* ]] && cmp --silent "$BAD" "$TMPDIR/on-disk"; then
          ${lib.getExe flip} "$BAD" 100
        fi
        exec ${pkgs.coreutils}/bin/dd "$@"
      '')
      (pkgs.writeShellScriptBin "ls" ''
        if [[ $* == "-l --recursive -- server/"? && -e ''${!#}.read ]]; then
          mv "''${!#}.read" "''${!#}/monados/a/grub.cfg.sig"
        fi
        exec ${pkgs.coreutils}/bin/ls "$@"
      '')
      (pkgs.writeShellScriptBin "sleep" ''
        echo >>"$TMPDIR/polls"
        exec ${pkgs.coreutils}/bin/sleep 0.1
      '')
      pkgs.coreutils
    ];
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

  twoPartitions = pkgs.symlinkJoin {
    name = "two-partitions";
    paths = [
      (pkgs.writeShellScriptBin "flock" ''exec ${lib.getExe' pkgs.util-linux "flock"} "$@"'')
      (pkgs.writeShellScriptBin "findmnt" ''
        esp=''${!#}
        [[ ! -e $esp.unmounted ]] && echo "/dev/part-''${esp##*/}"
      '')
      (pkgs.writeShellScriptBin "lsblk" ''
        part=''${!#}
        case "$*" in
          *" --inverse "*" /dev/part-roots") printf '%s\n' dm-9 md_system dm-0 disk-0 ;;
          *" --inverse "*" /dev/dm-"*) [[ ! -e unlisted-''${part##*/} ]] && printf '%s\n' "dm-''${part##*-}" "part-''${part##*-}" "disk-''${part##*-}" ;;
          *" --output PKNAME "*) [[ ! -e gone-''${part##*/} ]] && echo "disk-''${part##*-}" ;;
          *" --output PARTN "*) echo 1 ;;
          *) echo "uuid-''${part##*-}" ;;
        esac
      '')
    ];
  };

  partitionWithoutUdev = pkgs.symlinkJoin {
    name = "partition-without-udev";
    paths = [
      (pkgs.writeShellScriptBin "findmnt" ''[[ "$*" == *" --target /boot" ]] && echo /dev/vdb2'')
      (pkgs.writeShellScriptBin "lsblk" ''
        case "$*" in
          *" --output PKNAME -- /dev/vdb2") echo "$PKNAME" ;;
          "--properties-by blkid "*" --output PARTN -- /dev/vdb2") echo "$PARTN" ;;
          "--properties-by blkid "*" --output PARTUUID -- /dev/vdb2") echo "$PARTUUID" ;;
          *) echo ;;
        esac
      '')
    ];
  };

  firmware = pkgs.writeShellScriptBin "efibootmgr" ''
    if (($# == 0)); then
      echo "$ENTRIES"
    elif [[ $1 == --create && -n ''${FULL:-} ]]; then
      exit 1
    else
      echo "$*" >>"$CALLS"
    fi
  '';
in
pkgs.runCommand "test-seal"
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
    set -o errexit -o nounset -o pipefail
    TMPDIR=$(mktemp --directory --tmpdir=/dev/shm)
    export TMPDIR HOME=$TMPDIR
    cd "$TMPDIR"
    first_seal=${seal { timeout = 7; }}/bin/monad-boot-seal
    other_seal=${seal { timeout = 8; }}/bin/monad-boot-seal
    null_seal=${seal { timeout = null; }}/bin/monad-boot-seal
    entry_seal=${
      seal {
        steps = [ "entry" ];
        timeout = 2;
        pkgs = pkgs // {
          efibootmgr = firmware;
          util-linux = partitionWithoutUdev;
        };
      }
    }/bin/monad-boot-seal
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

    install_grub() {
      local -r esp=$1 n=$2 prepare=$3
      local -r kernel=k''${n}x-linux-bzImage initrd=i''${n}x-initrd-initrd
      local file
      if [[ $prepare == remove ]]; then
        rm --force -- "$esp/grub/grub.cfg.sig"
      fi
      mkdir --parents "$esp/grub" "$esp/kernels"
      [[ -f $esp/kernels/$kernel ]] || cp "$store/k''${n}x-linux/bzImage" "$esp/kernels/$kernel"
      [[ -f $esp/kernels/$initrd ]] || cp "$store/i''${n}x-initrd/initrd" "$esp/kernels/$initrd"
      printf 'menuentry "v%s" {\n  linux /kernels/%s\n  initrd /kernels/%s\n}\n' "$n" "$kernel" "$initrd" \
        >"$esp/grub/grub.cfg"
      for file in "$esp"/kernels/*; do
        case $file in
          "$esp/kernels/$kernel" | "$esp/kernels/$initrd") ;;
          *) rm --force -- "$file" ;;
        esac
      done
    }

    menu_version() {
      local file
      for file in $(grep --only-matching --extended-regexp '/kernels/[^ ]+' "$1/grub/grub.cfg"); do
        signed "$1$file" || return 1
        if [[ $file == *-bzImage ]]; then pe "$1$file" || return 1; fi
      done
      grep --only-matching --extended-regexp '"v[0-9]+"' "$1/grub/grub.cfg" | tr --delete '"v'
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
    first_slot() {
      if (($(serial "$1" b) > $(serial "$1" a))); then echo b; else echo a; fi
    }
    started() {
      local -r esp=$1
      local first=a second=b slot
      pe "$esp/EFI/monados/grubx64.efi" || return 1
      if signed "$esp/monados/boot.cfg"; then
        if signed "$esp/grub/grub.cfg"; then
          menu_version "$esp"
          return
        fi
        if [[ $(first_slot "$esp") == b ]]; then
          first=b
          second=a
        fi
      fi
      for slot in "$first" "$second"; do
        if signed "$esp/monados/$slot/grub.cfg"; then
          slot_version "$esp/monados/$slot"
          return
        fi
      done
      return 1
    }
    expect() {
      local -r esp=$1 wanted=$2 case=$3
      local got
      got=$(started "$esp") || got=none
      if [[ $got != "$wanted" ]]; then
        echo "$case: v$got starts, not v$wanted" >&2
        exit 1
      fi
    }

    seal() {
      local -r program=$1 esp=$2 n=$3
      shift 3
      "$program" --esp "$esp" --keys "$keys" --store "$store" --bootspec "$store/v$n.json" "$@" \
        2>"$TMPDIR/seal.log" || {
        local -r status=$?
        cat "$TMPDIR/seal.log" >&2
        return "$status"
      }
    }
    copy() {
      mkdir --parents "$TMPDIR/$1/esp"
      cp --recursive --no-preserve=mode "''${2:-$first}/." "$TMPDIR/$1/esp"
      printf '%s' "$TMPDIR/$1/esp"
    }

    for n in 1 2 3 4 5; do
      version "$n"
    done
    mapfile -t steps < <("$first_seal" --steps)
    for i in "''${!steps[@]}"; do
      if [[ ''${steps[i]} == commit ]]; then
        committed=$((i + 1))
      fi
    done

    first=$TMPDIR/first/esp
    mkdir --parents "$first"
    install_grub "$first" 1 remove
    SYNCED=$TMPDIR/sealed seal "$first_seal" "$first" 1
    if [[ $(head --lines=1 "$TMPDIR/sealed") != "--file-system -- $store" ]]; then
      echo "the seal runs sync $(head --lines=1 "$TMPDIR/sealed") before that of the store" >&2
      exit 1
    fi
    expect "$first" 1 "the first version, sealed whole"
    if ! grub-editenv "$first/monados/a/parameters" list | grep --quiet --line-regexp 'timeout=7'; then
      echo "the slot holds no timeout=7, the one of the seal" >&2
      exit 1
    fi

    for n in 2 1; do
      for ((k = 0; k <= ''${#steps[@]}; k++)); do
        cut=$(copy "cut-$n-$k")
        install_grub "$cut" "$n" remove
        if ((k > 0)); then
          seal "$first_seal" "$cut" "$n" "''${steps[@]:0:k}"
        fi
        wanted=1
        if ((k >= committed)); then
          wanted=$n
        fi
        expect "$cut" "$wanted" "toward v$n, cut after $k steps"
      done
    done

    rotation=$(copy rotation)
    for n in 2 3 4; do
      install_grub "$rotation" "$n" remove
      seal "$first_seal" "$rotation" "$n" "''${steps[@]}"
    done
    held=$(for slot in a b; do slot_version "$rotation/monados/$slot"; done | sort | tr '\n' ' ')
    if [[ $held != "3 4 " ]]; then
      echo "after four versions the slots hold $held, not the last two" >&2
      exit 1
    fi
    seal "$first_seal" "$rotation" 4 slot
    if [[ $(serial "$rotation" "$(first_slot "$rotation")") != 4 ]]; then
      echo "the version that starts, sealed again, took a new serial" >&2
      exit 1
    fi
    install_grub "$rotation" 5 remove
    seal "$first_seal" "$rotation" 5 files
    expect "$rotation" 4 "four versions sealed, then a cut toward the fifth"

    back=$(copy back)
    for n in 2 1; do
      install_grub "$back" "$n" remove
      seal "$first_seal" "$back" "$n" "''${steps[@]}"
    done
    install_grub "$back" 2 remove
    seal "$first_seal" "$back" 2 files
    expect "$back" 1 "back to the first version, then a cut toward the second"

    flip=$(copy flip)
    for n in 2 3 2; do
      install_grub "$flip" "$n" remove
      seal "$first_seal" "$flip" "$n" "''${steps[@]}"
    done
    install_grub "$flip" 3 remove
    seal "$first_seal" "$flip" 3 files
    expect "$flip" 2 "back to a version in slot b, then a cut toward the newer one"

    kept=$(copy kept)
    install_grub "$kept" 1 keep
    if started "$kept" >/dev/null; then
      echo "a rebuild that keeps the menu's signature should leave its kernels unsigned" >&2
      exit 1
    fi

    refused=$(copy refused)
    install_grub "$refused" 2 remove
    if seal "$first_seal" "$refused" 2 commit 2>/dev/null || signed "$refused/grub/grub.cfg"; then
      echo "commit signed a menu that names unsigned files" >&2
      exit 1
    fi

    unsigned=$(copy unsigned)
    install_grub "$unsigned" 1 remove
    if seal "$first_seal" "$unsigned" 1 commit 2>/dev/null || signed "$unsigned/grub/grub.cfg"; then
      echo "commit signed a menu that names an initrd without its signature" >&2
      exit 1
    fi

    restored=$(copy restored)
    printf 'changed' >>"$restored/kernels/i1x-initrd-initrd"
    printf 'changed' | dd of="$restored/kernels/k1x-linux-bzImage" bs=1 seek=4096 conv=notrunc status=none
    install_grub "$restored" 1 remove
    seal "$first_seal" "$restored" 1 files commit
    if ! cmp --silent "$store/i1x-initrd/initrd" "$restored/kernels/i1x-initrd-initrd"; then
      echo "files signed a changed initrd instead of the store's" >&2
      exit 1
    fi
    expect "$restored" 1 "a changed kernel and initrd, then a rebuild"

    for _ in {1..50}; do
      if [[ -S $keys/gnupg/S.gpg-agent ]]; then sleep 0.1; fi
    done
    if [[ -S $keys/gnupg/S.gpg-agent ]]; then
      echo "the seal left gpg-agent running after its steps" >&2
      exit 1
    fi

    stray=$(copy stray)
    install_grub "$stray" 1 remove
    printf 'stray' >"$stray/kernels/zz-stray"
    if seal "$first_seal" "$stray" 1 files 2>/dev/null; then
      echo "files signed a file of kernels/ that comes from no store path" >&2
      exit 1
    fi

    kept_image=$(copy kept-image)
    touch --date=@1 "$kept_image"/EFI/*/*
    seal "$other_seal" "$kept_image" 1 image
    if [[ -n $(find "$kept_image/EFI" -type f -newermt @1) ]]; then
      echo "another seal of the same GRUB wrote a whole image again" >&2
      exit 1
    fi

    for file in early.cfg boot.cfg; do
      cp --recursive --no-preserve=mode ${./grub} "$TMPDIR/new-$file"
      echo "# new $file" >>"$TMPDIR/new-$file/$file"
      sed "s|${./grub}|$TMPDIR/new-$file|" "$first_seal" >"$TMPDIR/seal-$file"
      chmod +x "$TMPDIR/seal-$file"
      renewed=$(copy "renewed-$file")
      seal "$TMPDIR/seal-$file" "$renewed" 1 image
    done
    for file in monados/grubx64.efi BOOT/BOOTX64.EFI; do
      if ! grep --quiet "# new early.cfg" "$TMPDIR/renewed-early.cfg/esp/EFI/$file"; then
        echo "a new early.cfg left the old GRUB at EFI/$file" >&2
        exit 1
      fi
    done
    if ! grep --quiet "# new boot.cfg" "$renewed/monados/boot.cfg"; then
      echo "a new boot.cfg left the old one" >&2
      exit 1
    fi

    returned=$(copy returned)
    echo 4 >"$TMPDIR/cut"
    { CUT=$TMPDIR/cut setsid --wait "$TMPDIR/seal-boot.cfg" --esp "$returned" --keys "$keys" image; } 2>/dev/null || true
    if ! signed "$returned/monados/boot.cfg" || cmp --silent "$first/monados/boot.cfg" "$returned/monados/boot.cfg" ||
      ! cmp --silent "$first/EFI/monados/grubx64.efi" "$returned/EFI/monados/grubx64.efi"; then
      echo "the cut is not between the new dispatcher and the new GRUB" >&2
      exit 1
    fi
    seal "$first_seal" "$returned" 1 image
    if ! cmp --silent "$first/monados/boot.cfg" "$returned/monados/boot.cfg"; then
      echo "the image step cut halfway, then run for the older GRUB, kept the newer dispatcher" >&2
      exit 1
    fi

    starts_whole() {
      local -r slot=$1/monados/$(first_slot "$1")
      pe "$1/EFI/monados/grubx64.efi" && cmp --silent "$1/EFI/monados/grubx64.efi" "$1/EFI/BOOT/BOOTX64.EFI" &&
        signed "$1/monados/boot.cfg" &&
        signed "$slot/grub.cfg" && [[ $(slot_version "$slot") == 1 ]]
    }
    for file in EFI/monados/grubx64.efi EFI/BOOT/BOOTX64.EFI monados/boot.cfg monados/a/{kernel,initrd}; do
      for fault in missing truncated changed; do
        damaged=$(copy "$fault-''${file##*/}")
        case $fault in
          missing) rm -- "$damaged/$file" ;;
          truncated) truncate --size=100 "$damaged/$file" ;;
          changed) flip "$damaged/$file" 216 ;;
        esac
        seal "$first_seal" "$damaged" 1 slot image
        if ! starts_whole "$damaged"; then
          echo "$file, $fault, was not written again" >&2
          exit 1
        fi
      done
    done

    two=$(copy two)
    install_grub "$two" 2 remove
    seal "$first_seal" "$two" 2
    while read -r n steps file code wanted; do
      unread=$(copy "unread-$n-''${file##*/}" "$two")
      install_grub "$unread" "$n" remove
      rm -- "$unread/EFI/monados/inputs"
      status=0
      BAD=$unread/$file seal "$first_seal" "$unread" "$n" ''${steps//,/ } 2>/dev/null || status=$?
      if ((status != code)); then
        echo "$steps toward v$n, a wrong byte kept in $file: exited $status, not $code" >&2
        exit 1
      fi
      expect "$unread" "$wanted" "$steps toward v$n, a wrong byte kept in $file"
      if ! pe "$unread/EFI/BOOT/BOOTX64.EFI"; then
        echo "$steps toward v$n, a wrong byte kept in $file: the removable path starts nothing" >&2
        exit 1
      fi
    done <<'END'
    3 files,commit kernels/k3x-linux-bzImage 1 2
    3 files,commit kernels/i3x-initrd-initrd.sig 1 2
    3 files,commit grub/grub.cfg 70 2
    3 slot monados/a/initrd 70 2
    3 slot monados/a/parameters 70 2
    3 slot monados/a/grub.cfg.sig 70 2
    1 slot monados/a/parameters 70 2
    3 image monados/boot.cfg.new 70 2
    3 image monados/boot.cfg.new.sig 70 2
    3 image EFI/monados/grubx64.efi.new 70 2
    3 image EFI/BOOT/BOOTX64.EFI.new 70 2
    END

    newest=$(copy newest "$two")
    truncate --size=100 "$newest/monados/b/initrd"
    seal "$first_seal" "$newest" 3 slot
    if [[ $(slot_version "$newest/monados/a") != 1 || $(slot_version "$newest/monados/b") != 3 ]]; then
      echo "with the newest slot damaged, the seal wrote over the one that starts" >&2
      exit 1
    fi

    whole=false
    reached=1
    for renames in {1..40}; do
      halfway=$(copy "renames-$renames")
      install_grub "$halfway" 2 remove
      echo "$renames" >"$TMPDIR/cut"
      if { CUT=$TMPDIR/cut setsid --wait "$TMPDIR/seal-boot.cfg" --esp "$halfway" --keys "$keys" \
        --store "$store" --bootspec "$store/v2.json"; } 2>/dev/null; then
        whole=true
        break
      fi
      got=$(started "$halfway") || got=0
      if signed "$halfway/monados/boot.cfg"; then least=$reached; else least=1; fi
      if (($(<"$TMPDIR/cut") != 0 || got < least)) || ! pe "$halfway/EFI/BOOT/BOOTX64.EFI"; then
        echo "the seal cut before its rename $renames starts v$got after v$reached, or failed with no cut" >&2
        exit 1
      fi
      if ((got > reached)); then reached=$got; fi
      if [[ -f $halfway/EFI/monados/inputs ]] && ! cmp --silent "$first/monados/boot.cfg" "$halfway/monados/boot.cfg"; then
        echo "the seal cut before its rename $renames holds a new dispatcher beside the hash of the old GRUB" >&2
        exit 1
      fi
    done
    if [[ $whole == false ]]; then
      echo "the seal was cut before each of 40 renames, and never ended" >&2
      exit 1
    fi

    unsealed=$(copy unsealed)
    rm --force -- "$unsealed/grub/grub.cfg.sig"
    cp "$store/k1x-linux/bzImage" "$unsealed/kernels/k1x-linux-bzImage"
    gpg --homedir "$keys/gnupg" --batch --yes --detach-sign --digest-algo SHA512 \
      --output "$unsealed/kernels/k1x-linux-bzImage.sig" "$unsealed/kernels/k1x-linux-bzImage"
    if seal "$first_seal" "$unsealed" 1 commit 2>/dev/null || signed "$unsealed/grub/grub.cfg"; then
      echo "commit signed a menu that names a kernel sbctl has not signed" >&2
      exit 1
    fi

    unfinished=$(copy unfinished)
    rm --force -- "$unfinished/grub/grub.cfg.sig"
    printf 'font' >"$unfinished/grub/font.pf2"
    if seal "$first_seal" "$unfinished" 1 commit 2>/dev/null || signed "$unfinished/grub/grub.cfg"; then
      echo "commit signed a menu while a file outside kernels/ had no signature" >&2
      exit 1
    fi

    swapped=$(copy swapped)
    sbctl --config "$TMPDIR/sbctl.conf" sign --output "$swapped/kernels/k1x-linux-bzImage" \
      "$store/k2x-linux/bzImage" >/dev/null
    cp "$swapped/kernels/k1x-linux-bzImage" "$TMPDIR/older-kernel"
    install_grub "$swapped" 1 remove
    seal "$first_seal" "$swapped" 1 files
    if cmp --silent "$TMPDIR/older-kernel" "$swapped/kernels/k1x-linux-bzImage" ||
      ! pe "$swapped/kernels/k1x-linux-bzImage"; then
      echo "files kept a signed kernel that is not the one of its store path" >&2
      exit 1
    fi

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
    codes=$(copy codes)
    printf 'stray' >"$codes/kernels/zz-stray"
    printf '{}' >"$TMPDIR/empty.json"
    exits 1 --esp "$codes" --keys "$keys" --store "$store" files
    exits 65 --esp "$codes" --keys "$keys" --bootspec "$TMPDIR/empty.json" slot
    for flag in --esp --from --keys --store --bootspec --base --serial --label; do
      exits 64 "$flag"
    done
    exits 64 --bootspec "$store/v1.json" trial
    exits 64 --base "$store/v1.json" trial
    exits 64 --serial 0

    grub-script-check ${./grub}/early.cfg
    grub-script-check ${./grub}/boot.cfg
    grub-script-check ${./grub}/slot.cfg
    grub-script-check ${./grub}/server.cfg

    export CALLS=$TMPDIR/calls ENTRIES PKNAME PARTN PARTUUID
    entry() {
      local -r case=$1 wanted=$2 message=$3 calls=$4
      local status=0
      : >"$CALLS"
      "$entry_seal" entry 2>"$TMPDIR/seal.log" || status=$?
      if ((status != wanted)) || [[ $(<"$CALLS") != "$calls" ]] ||
        ! grep --quiet --fixed-strings -- "$message" "$TMPDIR/seal.log"; then
        cat "$TMPDIR/seal.log" "$CALLS" >&2
        echo "$case: exited $status, not $wanted with \"$message\" and the calls \"$calls\"" >&2
        exit 1
      fi
    }
    windows=$'Boot0000* Windows Boot Manager\tHD(2,GPT,aaaa-02,0x800,0x32000)/bootmgfw.efi'
    stale=$'Boot000A* monadOS\tHD(2,GPT,bbbb-02,0x800,0x32000)/grubx64.efi'
    ours=$'Boot0004* monadOS\tHD(2,GPT,cccc-02,0x800,0x32000)/grubx64.efi'
    delete="--bootnum 000A --delete-bootnum"
    create="--create --disk /dev/vdb --part 2 --label monadOS --loader \EFI\monados\grubx64.efi"
    PKNAME=vdb PARTN=2 PARTUUID=cccc-02
    ENTRIES=$windows
    entry "a firmware with no entry of ours" 0 "monad-boot-seal: entry" "$create"
    ENTRIES=$windows$'\n'$stale
    entry "an entry of another partition" 0 "monad-boot-seal: entry" "$delete"$'\n'"$create"
    PARTUUID="" entry "an ESP with no PARTUUID" 1 "/dev/vdb2 has no PARTUUID" ""
    PKNAME="" entry "an ESP under no disk" 70 "lsblk finds no disk under /dev/vdb2" ""
    PARTN="" entry "an ESP with no partition number" 70 "lsblk finds no partition number for /dev/vdb2" ""
    ENTRIES=$windows$'\n'$ours$'\n'$stale
    entry "an entry of the ESP before another" 0 "monad-boot-seal: entry" "$delete"

    equal() {
      if [[ $2 != "$3" ]]; then
        cat "$TMPDIR/mirror.log" >&2
        printf '%s: got\n%s\nnot\n%s\n' "$1" "$2" "$3" >&2
        exit 1
      fi
    }
    member() {
      local -r array=blocks/md_system/md
      local field
      rm --recursive --force blocks/new
      mkdir --parents blocks/dm-9 blocks/new "$array/dev-dm-0"
      echo in_sync >"$array/dev-dm-0/state"
      echo 0 >"$array/dev-dm-0/slot"
      echo "''${3:-0}" >"$array/degraded"
      echo "$1" >blocks/new/state
      echo "$2" >blocks/new/slot
      if [[ -d $array/dev-dm-1 ]]; then
        for field in slot state; do mv "blocks/new/$field" "$array/dev-dm-1/$field"; done
      else
        mv blocks/new "$array/dev-dm-1"
      fi
    }
    disks() {
      rm --recursive --force -- server roots roots-floor blocks choice notes turn
      cp --recursive "''${1:-mirrored}"/. .
      member in_sync 1
      ENTRIES=$windows
      : >"$CALLS"
    }
    run_mirror() {
      local -r wanted=$1
      local status=0
      shift
      timeout 60 ${lib.getExe mirror} --roots roots "$@" 2>"$TMPDIR/mirror.log" || status=$?
      equal "the exit status of the mirror for $*" "$status" "$wanted"
    }
    mirror() {
      run_mirror "''${2:-0}" "$store/v$1"
    }
    align() {
      run_mirror "''${2:-0}" --align "server/$1"
    }
    said() {
      sed --quiet 's/^monad-boot-mirror: error: //p' "$TMPDIR/mirror.log" | sed "s|$store/||g"
    }
    told() {
      sed --quiet --regexp-extended 's/^monad-boot-mirror: (error: )?//p' "$TMPDIR/mirror.log" | sed "s|$store/||g"
    }
    foreign() {
      told | sed --quiet 's/, which .*//p'
    }
    by_serial() {
      local slot
      for slot in server/''${1:-?}/monados/?; do
        if [[ -f $slot/grub.cfg.sig ]] && signed "$slot/parameters"; then
          echo "$(grub-editenv "$slot/parameters" list | sed --quiet 's/^serial=//p') $slot"
        fi
      done | sort --reverse --numeric-sort
    }
    slots() {
      by_serial "$1" | while read -r serial slot; do
        echo -n "$serial:$(slot_version "$slot" || echo none) "
      done
    }
    roots() {
      find roots -type l -printf '%f:%l ' | sed "s|$store/||g" | tr ' ' '\n' | sort | xargs printf '%s '
    }
    kept() {
      sed "s|$store/||" state/kept | tr '\n' ' '
    }
    starts() {
      local serial slot version
      while read -r serial slot; do
        if version=$(slot_version "$slot"); then
          echo "$serial:$version"
          return
        fi
      done < <(by_serial "$@")
    }

    for n in 1 2 3 4; do
      mkdir "$store/v$n"
      sed "s|/nix/store/v$n\"|$store/v$n\"|; s|i4x|i2x|; s|\"quiet\"|&,\"monad.minutes=$n\"|" "$store/v$n.json" >"$store/v$n/boot.json"
    done
    sed --in-place 's|"monad.minutes=2"|&,"monad.back=switch"|' "$store/v2/boot.json"
    sed --in-place 's|"monad.minutes=4"|&,"monad.back=restart"|' "$store/v4/boot.json"
    mkdir --parents server/0 server/1 mirrored
    member in_sync 1
    ENTRIES=$windows
    : >"$CALLS"
    mirror 1
    mirror 2
    equal "two versions" "$(slots 0)$(slots 1)" "2:2 1:1 2:2 1:1 "
    equal "the entries" "$(sort --unique "$CALLS")" "$(for n in 0 1; do
      echo "--create --disk /dev/disk-$n --part 1 --label monadOS $n --loader \EFI\monados\grubx64.efi"
    done)"
    equal "the roots" "$(roots)" "0-a:v1 0-b:v2 1-a:v1 1-b:v2 newest-2:v2 "
    equal "the wait of the menu" "$(grub-editenv server/1/monados/b/parameters list | grep '^timeout=')" "timeout=2"
    equal "a machine that is no server" "$(grep --count rdinit "$first/monados/a/parameters")" "0"
    equal "the start of the guard" "$(grub-editenv server/1/monados/b/parameters list | grep '^parameters=')" "parameters=init=/nix/store/v2/init quiet monad.minutes=2 monad.back=switch rdinit=/monad-guard"
    cat "$store/i2x-initrd/initrd" "$store/guard-2" | cmp - server/1/monados/b/initrd
    equal "what the archive of the guard adds" "$(zstd --decompress --stdout ${
      pkgs.callPackage ./program/archive.nix { }
    }/initrd | cpio --list --quiet | grep --extended-regexp '^(dev/null|monad-guard)$' | xargs)" "dev/null monad-guard"
    equal "what the guard lets run" "$(kept)" "v1 v2 "
    equal "who reads what the guard lets run" "$(stat --format=%a state)" "700"
    equal "where the roots are" "$(${lib.getExe mirror} --help | grep --count 'default: /nix/var/nix/gcroots/monad-boot\.')" "1"
    cp --recursive server roots mirrored

    for arguments in "" "--roots" "--align" "--trial" "--trial /v2" "/v1 /v2" "/v1 --align server/0" "v1" "--retire /v1" "--retire --align server/0" "--retire --trial /v1"; do
      status=0
      ${lib.getExe mirror} $arguments 2>"$TMPDIR/mirror.log" || status=$?
      equal "the exit status of the mirror for '$arguments'" "$status" 64
    done

    chmod --recursive a-w "$store"/v?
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
    SYNCED=$TMPDIR/synced mirror 2
    equal "the same version again" "$(slots 0)$(slots 1)" "2:2 1:1 2:2 1:1 "
    equal "what a switch puts on the disk first" "$(head --lines=1 "$TMPDIR/synced")" "--file-system -- roots"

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
    equal "a disk out, its warning" "$(grep --invert-match monad-boot-seal "$TMPDIR/mirror.log")" "monad-boot-mirror: warning: disk 1 is left out: /dev/esp-1, for server/1, is missing or failed. Once it is mounted there again, it takes this version.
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

    mkdir away split late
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

    lacks="monad-boot-mirror: warning: disk 1 is left out: md does not hold the store whole on it, so alone it could not start this version. sudo monad-disks status says how it is. Once md does, monad-boot-align-1 writes this version there, or says why not."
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

    for n in 0 1; do
      disks
      rm "blocks/md_system/md/dev-dm-$n/state"
      mirror 3
      equal "a switch that cannot read what md holds of disk $n" "$(slots $((1 - n)))$(slots "$n") $(grep --only-matching "warning: disk . is left out: /dev/esp-." "$TMPDIR/mirror.log")" \
        "3:3 2:2 2:2 1:1  warning: disk $n is left out: /dev/esp-$n"
    done

    disks
    touch gone-part-1
    find server/1 -exec touch --date=@1 {} +
    mirror 3
    rm gone-part-1
    equal "a switch with a disk that died: what it wrote there" "$(find server/1 -newermt @1)" ""
    equal "a switch with a disk that died" "$(slots 0)$(slots 1) $(grep --only-matching "warning: disk 1 is left out: /dev/esp-1" "$TMPDIR/mirror.log")" \
      "3:3 2:2 2:2 1:1  warning: disk 1 is left out: /dev/esp-1"

    disks
    touch roots.unmounted
    mirror 3 70
    rm roots.unmounted
    equal "a switch with a store on no device" "$(slots 0)$(slots 1) $(said | tail --lines=1)" \
      "2:2 1:1 2:2 1:1  no disk took v3: the server starts what it started before"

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
      "2:2 1:1 2:2 1:1  no disk took v3: the server starts what it started before "

    disks
    rm --recursive blocks/md_system
    mirror 3 70
    equal "a switch on a store that md does not hold" "$(slots 0)$(slots 1) $(said | sort --unique)" \
      "2:2 1:1 2:2 1:1  no disk took v3: the server starts what it started before"$'\n'"no md array holds roots, so nothing says which disks hold the store whole"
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

    disks
    grub-editenv server/0/monados/b/parameters set serial=9
    rm server/1/monados/b/grub.cfg.sig
    mirror 3
    equal "the serials of slots with no signature" "$(slots 0)$(slots 1)" "3:3 1:1 3:3 1:1 "

    disks
    server_seal=$(grep --only-matching --extended-regexp '/nix/store/[^ "]+/bin/monad-boot-seal' ${lib.getExe mirror})
    "$server_seal" --esp server/0 --serial 12 --bootspec "$store/v3/boot.json" slot
    mirror 4
    equal "a serial of two digits" "$(slots 0)$(slots 1)" "13:4 12:3 13:4 2:2 "

    disks
    rm --recursive roots
    touch roots
    mirror 3 70

    disks
    cp --recursive --no-preserve=mode ${./grub} new-grub
    echo "# new server.cfg" >>new-grub/server.cfg
    sed "s|${./grub}|$PWD/new-grub|" "$server_seal" >seal-server
    chmod +x seal-server
    ./seal-server --esp server/0 image
    equal "a new server.cfg" "$(tail --lines=1 server/0/monados/boot.cfg)" "# new server.cfg"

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
    polls() {
      : >"$TMPDIR/polls"
      while kill -0 $! 2>/dev/null && (($(wc --lines <"$TMPDIR/polls") < 3)); do sleep 0.1; done
    }

    waits() {
      timeout 60 ${lib.getExe mirror} --roots roots --align server/1 >"$TMPDIR/mirror.log" 2>&1 &
      polls
      flock roots true
      equal "$1: what the disk holds" "$(slots 1) $(<"$TMPDIR/mirror.log")" \
        "2:2 1:1  monad-boot-mirror: disk 1 waits until md holds the store whole on it: /proc/mdstat says how far it is"
    }
    ends() {
      wait $! || equal "$1: the exit status" "$?" 0
    }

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

    member in_sync 1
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
    ${lib.getExe oneDisk} --roots roots --align server/0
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
    try 3 2
    touch server/1.unmounted
    mirror 4
    retire
    rm server/1.unmounted
    align 1
    equal "a trial that a disk kept while it was out" "$(slots 1)$(trials)$(roots)" "4:4 0-a:v4 1-a:v4 newest-4:v4 "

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

    runs() {
      echo "$1" >choice
      echo "$2" >blocks/md_system/md/dev-dm-0/state
      echo "$3" >blocks/md_system/md/dev-dm-1/state
      touch --date="@''${4:-1000}" choice
      touch --no-dereference --date=@500 roots/newest-*
      rm --force notes turn
    }
    turns() {
      local n
      for n in 0 1; do
        if [[ -e server/$n/monados/turn ]]; then grub-editenv "server/$n/monados/turn" list; else echo none; fi
      done | tr '\n' ' '
    }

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

    says() {
      echo "$1" >choice
      touch --date=@1000 choice
      align "''${@:2}"
    }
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
    flock roots bash -c 'touch held; sleep 2; touch released' &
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

    nulled=$TMPDIR/nulled/esp
    mkdir --parents "$nulled"
    seal "$null_seal" "$nulled" 1 slot
    if ! grub-editenv "$nulled/monados/a/parameters" list | grep --quiet --line-regexp 'timeout=-1'; then
      echo "a null timeout of the boot gave the slot no timeout=-1" >&2
      exit 1
    fi

    rekeyed=$(copy rekeyed)
    mv "$keys/keys" "$TMPDIR/old-keys"
    rm --force -- "$keys/GUID"
    sbctl --config "$TMPDIR/sbctl.conf" create-keys >/dev/null
    seal "$first_seal" "$rekeyed" 1 image
    if ! pe "$rekeyed/EFI/monados/grubx64.efi"; then
      echo "new keys of sbctl kept the image signed by the old ones" >&2
      exit 1
    fi
    seal "$first_seal" "$rekeyed" 1 slot
    if ! pe "$rekeyed/monados/$(first_slot "$rekeyed")/kernel"; then
      echo "new keys of sbctl left the first slot with a kernel of the old ones" >&2
      exit 1
    fi

    rekeyed_gnupg=$(copy rekeyed-gnupg)
    gpgconf --homedir "$keys/gnupg" --kill all
    rm --recursive --force -- "$keys/gnupg"
    mkdir --mode=0700 "$keys/gnupg"
    gpg --homedir "$keys/gnupg" --batch --passphrase "" \
      --quick-gen-key "monadOS boot" rsa4096 sign never 2>/dev/null
    gpg --homedir "$keys/gnupg" --batch --yes --export --output "$keys/grub.pub"
    seal "$first_seal" "$rekeyed_gnupg" 1 image
    hex() {
      od --address-radix=n --format=x1 --output-duplicates "$1" | tr --delete ' \n'
    }
    for file in monados/grubx64.efi BOOT/BOOTX64.EFI; do
      if [[ $(hex "$rekeyed_gnupg/EFI/$file") != *"$(hex "$keys/grub.pub")"* ]]; then
        echo "a new key of GnuPG is not in the GRUB at EFI/$file" >&2
        exit 1
      fi
    done

    gpgconf --homedir "$keys/gnupg" --kill all
    touch "$out"
  ''
