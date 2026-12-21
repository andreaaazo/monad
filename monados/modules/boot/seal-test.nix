# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  seal =
    settings:
    import ./seal.nix (
      {
        entry = false;
        esp = "/boot";
        keys = "/persist/keys/sbctl";
        inherit lib pkgs;
      }
      // settings
    );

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
    else
      echo "$*" >>"$CALLS"
    fi
  '';
in
pkgs.runCommand "test-seal"
  {
    nativeBuildInputs = [
      pkgs.coreutils
      pkgs.diffutils
      pkgs.gnugrep
      pkgs.gnupg
      pkgs.grub2_efi
      pkgs.sbctl
      pkgs.sbsigntool
    ];
  }
  ''
    set -o errexit -o nounset -o pipefail
    export HOME=$TMPDIR
    first_seal=${seal { timeout = 7; }}/bin/monad-boot-seal
    other_seal=${seal { timeout = 8; }}/bin/monad-boot-seal
    null_seal=${seal { timeout = null; }}/bin/monad-boot-seal
    entry_seal=${
      seal {
        entry = true;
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
      [[ -f $1.sig ]] && gpg --homedir "$keys/gnupg" --batch --verify -- "$1.sig" "$1" >/dev/null 2>&1
    }
    pe() {
      sbverify --cert "$keys/keys/db/db.pem" "$1" >/dev/null 2>&1
    }

    version() {
      local -r n=$1
      mkdir --parents "$store/k''${n}x-linux" "$store/i''${n}x-initrd"
      grub-mkimage --format=x86_64-efi --output="$store/k''${n}x-linux/bzImage" --prefix=/grub normal
      head --bytes=4096 /dev/urandom >"$store/i''${n}x-initrd/initrd"
      printf '{"org.nixos.bootspec.v1":{"toplevel":"/nix/store/v%s","kernel":"%s","initrd":"%s","init":"/nix/store/v%s/init","kernelParams":["quiet"]}}' \
        "$n" "$store/k''${n}x-linux/bzImage" "$store/i''${n}x-initrd/initrd" "$n" >"$store/v$n.json"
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
      grub-editenv "$1/parameters" list | grep --only-matching --extended-regexp 'toplevel=/nix/store/v[0-9]+' |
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
        cat "$TMPDIR/seal.log" >&2
        return 1
      }
    }
    copy() {
      mkdir --parents "$TMPDIR/$1/esp"
      cp --recursive "$first/." "$TMPDIR/$1/esp"
      printf '%s' "$TMPDIR/$1/esp"
    }

    for n in 1 2 3 4 5; do
      version "$n"
    done
    mapfile -t steps < <("$first_seal" --steps | grep --invert-match --line-regexp entry)
    for i in "''${!steps[@]}"; do
      if [[ ''${steps[i]} == commit ]]; then
        committed=$((i + 1))
      fi
    done

    first=$TMPDIR/first/esp
    mkdir --parents "$first"
    install_grub "$first" 1 remove
    seal "$first_seal" "$first" 1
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

    stamped=$(copy stamped)
    seal "$other_seal" "$stamped" 1 image
    if ! grep --quiet --fixed-strings -- "$other_seal" "$stamped/EFI/monados/inputs"; then
      echo "another seal kept the image of the first" >&2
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
    for flag in --esp --keys --store --bootspec; do
      exits 64 "$flag"
    done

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
    if ! grep --quiet --fixed-strings -- "$(sha256sum "$keys/grub.pub" | cut --delimiter=' ' --fields=1)" \
      "$rekeyed_gnupg/EFI/monados/inputs"; then
      echo "a new key of GnuPG kept the image of the old one" >&2
      exit 1
    fi

    gpgconf --homedir "$keys/gnupg" --kill all
    touch "$out"
  ''
