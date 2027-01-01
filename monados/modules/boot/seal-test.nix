# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  inherit (import ./seal-test/stand-ins.nix { inherit lib pkgs; })
    cutSigner
    faultyDisk
    firmware
    flip
    largeCore
    movingStore
    otherGrub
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
          findutils = movingStore;
          sbsigntool = cutSigner;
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
      lock = "run/lock";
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
      uefi = "/";
    };

  partitions = [
    "server/0"
    "server/1"
  ];

  mirror = mirrorOf partitions;

  oneDisk = mirrorOf [ "server/0" ];

  threeDisks = mirrorOf (partitions ++ [ "server/2" ]);

  onBios = pkgs // {
    coreutils = faultyDisk;
    efibootmgr = firmware;
    util-linux = twoPartitions;
  };

  bios =
    changes:
    lib.getExe (
      import ./bios.nix {
        inherit lib;
        keys = "keys";
        pkgs = onBios // changes;
        uefi = "firmware";
      }
    );

  moved = file: at: { grub2 = otherGrub "moved" "flip ${file} ${toString at}"; };

  later.grub2 = otherGrub "second" "flip boot.img 300";

  biosMirror =
    where:
    import ./mirror.nix (
      {
        inherit lib partitions;
        blocks = "blocks";
        choice = "choice";
        devices = map (partition: "${partition}/monados") partitions;
        lock = "run/lock";
        notes = "notes";
        keys = "keys";
        pkgs = onBios;
        state = "state";
        timeout = 2;
        turn = "turn";
      }
      // where
    );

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
    bios =
      server
      + import ./seal-test/bios.nix {
        inherit lib;
        biosMirror = biosMirror { uefi = "firmware"; };
        bootSector = "${pkgs.grub2}/lib/grub/i386-pc/boot.img";
        coreIsLarge = bios { grub2_efi = largeCore; };
        coreMoved = bios (moved "boot.img" 92);
        driveMoved = bios (moved "boot.img" 102);
        farMirror = biosMirror { };
        first = bios { };
        nextMoved = bios (moved "diskboot.img" 500);
        laterMirror = biosMirror {
          pkgs = onBios // later;
          uefi = "firmware";
        };
        second = bios later;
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
    retire = server + import ./seal-test/retire.nix;
    seal =
      import ./seal-test/seal.nix { inherit lib nullSeal; }
      + import ./seal-test/image.nix { inherit lib otherSeal; }
      + import ./seal-test/damage.nix
      + import ./seal-test/keys.nix
      + import ./seal-test/entry.nix { inherit entrySeal lib; };
    tools = import ./seal-test/tools.nix {
      bios = import ./bios.nix {
        inherit lib pkgs;
        keys = "keys";
        uefi = "firmware";
      };
      inherit pkgs;
      seal = seal { timeout = 7; };
    };
    trial =
      server
      + import ./seal-test/trial.nix { inherit lib mirror; }
      + import ./seal-test/cut-write.nix
      + import ./seal-test/room.nix;
    turn = server + import ./seal-test/turn.nix { inherit lib mirror threeDisks; };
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
