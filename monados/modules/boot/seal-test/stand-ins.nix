# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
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
        if ${lib.getExe' pkgs.findutils "find"} "''${@: -2:1}" -type f -printf '%i %T@\n' |
          ${lib.getExe pkgs.gnugrep} --quiet --invert-match --line-regexp --fixed-strings --file=<(cat "$TMPDIR/.kept"); then
          echo "mv: ''${*: -2:1} takes its name before it is on the disk" >&2
          exit 1
        fi
        last=''${!#}
        if [[ $last == */monados/*/grub.cfg.sig ]] &&
          ${lib.getExe' pkgs.findutils "find"} "''${last%/*}" -type f ! -name 'grub.cfg.sig*' -printf '%i %T@\n' |
          ${lib.getExe pkgs.gnugrep} --quiet --invert-match --line-regexp --fixed-strings --file=<(cat "$TMPDIR/.kept"); then
          echo "mv: $last signs a slot before its files are on the disk" >&2
          exit 1
        fi
        if [[ $last == "''${CUT_AT:-}" ]]; then kill -KILL 0; fi
        if [[ -n ''${CUT:-} ]]; then
          left=$(<"$CUT")
          echo "$((left - 1))" >"$CUT"
          if ((left == 1)); then kill -KILL 0; fi
        fi
        echo "$last" >>"$TMPDIR/.named"
        exec ${pkgs.coreutils}/bin/mv "$@"
      '')
      (pkgs.writeShellScriptBin "ln" ''
        if [[ ''${!#} == "''${UNLINKED:-}" ]]; then
          echo "ln: ''${!#}: Input/output error" >&2
          exit 1
        fi
        exec ${pkgs.coreutils}/bin/ln "$@"
      '')
      (pkgs.writeShellScriptBin "rm" ''
        ${pkgs.coreutils}/bin/rm "$@" || exit
        echo "''${!#}" >>"$TMPDIR/.gone"
      '')
      (pkgs.writeShellScriptBin "sync" ''
        if [[ $1 == --file-system && -n ''${LOST:-} && $LOST == "''${!#}"/* ]] &&
          ${lib.getExe pkgs.gnugrep} --quiet --no-messages --line-regexp --fixed-strings -- "$LOST" "$TMPDIR/.gone"; then
          echo "sync: ''${!#}: Input/output error" >&2
          exit 1
        fi
        if [[ $1 == --file-system && -n ''${UNENDED:-} && $UNENDED == "''${!#}"/* ]] &&
          ${lib.getExe pkgs.gnugrep} --quiet --no-messages --line-regexp --fixed-strings -- "$UNENDED" "$TMPDIR/.named"; then
          exit 1
        fi
        for changed in "$TMPDIR/.named" "$TMPDIR/.gone"; do
          if [[ $1 == --file-system && -e $changed ]]; then
            ${lib.getExe pkgs.gnused} --in-place "\|^''${!#}[/-]|d" "$changed"
          fi
        done
        if [[ -f ''${BAD:-} ]]; then cp --no-preserve=mode -- "$BAD" "$TMPDIR/on-disk"; fi
        if [[ -n ''${SYNCED:-} ]]; then echo "$*" >>"$SYNCED"; fi
        if [[ -n ''${UNSYNCED:-} && -n $(${lib.getExe' pkgs.findutils "find"} roots -name '?-?' -lname "*/$UNSYNCED") ]]; then exit 1; fi
        ${lib.getExe' pkgs.findutils "find"} "''${@:2}" -type f -printf '%i %T@\n' >>"$TMPDIR/.kept"
        exec ${pkgs.coreutils}/bin/sync "$@"
      '')
      (pkgs.writeShellScriptBin "dd" ''
        if [[ $* == "if=/dev/part-"?" of=/dev/null bs=1M iflag=direct status=none" ]]; then
          disk=server/''${1##*-}
          if [[ -e $disk.missed ]]; then ${pkgs.coreutils}/bin/mv "$disk.missed" "$disk.read"; fi
          [[ ! -e $disk.unread ]]
          exit
        fi
        if [[ -n ''${BAD:-} && $* == "if=$BAD iflag=nocache count=0 "* ]] && cmp --silent "$BAD" "$TMPDIR/on-disk"; then
          ${lib.getExe flip} "$BAD" "''${BAD_AT:-100}"
        fi
        exec ${pkgs.coreutils}/bin/dd "$@"
      '')
    ]
    ++
      map
        (
          program:
          pkgs.writeShellScriptBin program ''
            if ${pkgs.coreutils}/bin/rm "$TMPDIR/${program}.fails" 2>/dev/null; then exit 1; fi
            exec ${pkgs.coreutils}/bin/${program} "$@"
          ''
        )
        [
          "od"
          "sha256sum"
          "stat"
        ]
    ++ [
      (pkgs.writeShellScriptBin "ls" ''
        if [[ $* == "-l --recursive -- server/"? && -e ''${!#}.read ]]; then
          ${pkgs.coreutils}/bin/mv "''${!#}.read" "''${!#}/monados/a/grub.cfg.sig"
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

  cutSigner = pkgs.symlinkJoin {
    name = "cut-signer";
    paths = [
      (pkgs.writeShellScriptBin "sbsign" ''
        ${lib.getExe' pkgs.sbsigntool "sbsign"} "$@"
        if [[ -n ''${CUTS_SIGNED:-} ]]; then
          for argument; do
            if [[ ''${before:-} == --output ]]; then truncate --size=-4096 "$argument"; fi
            before=$argument
          done
        fi
      '')
      pkgs.sbsigntool
    ];
  };

  movingStore = pkgs.symlinkJoin {
    name = "moving-store";
    paths = [
      (pkgs.writeShellScriptBin "find" ''
        status=0
        ${lib.getExe' pkgs.findutils "find"} "$@" || status=$?
        for argument; do
          if [[ $argument == */store ]]; then
            echo "find: '$argument/0x-system-units.drv.chroot': No such file or directory" >&2
            exit 1
          fi
        done
        exit "$status"
      '')
      pkgs.findutils
    ];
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
          "--noheadings --nodeps --output LOG-SEC -- disk-"?)
            if [[ -e $part.sectors ]]; then
              cat "$part.sectors"
            elif [[ -e $part ]]; then
              echo "    512"
            else
              echo "   4096"
            fi
            ;;
          "--noheadings --list --paths --output PATH,START -- disk-"?) cut --delimiter=' ' --fields=1,2 "$part.partitions" ;;
          "--properties-by blkid --noheadings --nodeps --output PARTTYPE -- part-"*)
            while read -r path _ type; do
              if [[ $path != "$part" ]]; then continue; fi
              if [[ $type == unread ]]; then exit 1; fi
              echo "$type"
            done <"disk-''${part:5:1}.partitions"
            ;;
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

  otherGrub =
    name: change:
    pkgs.runCommand "grub-${name}"
      {
        inherit (pkgs.grub2) version;
        nativeBuildInputs = [ flip ];
      }
      ''
        mkdir --parents "$out/lib/grub"
        cp --recursive --no-preserve=mode ${pkgs.grub2}/lib/grub/i386-pc "$out/lib/grub"
        cd "$out/lib/grub/i386-pc"
        ${change}
      '';

  largeCore = pkgs.symlinkJoin {
    name = "large-core";
    inherit (pkgs.grub2_efi) version;
    paths = [
      (pkgs.writeShellScriptBin "grub-mkimage" ''
        ${lib.getExe' pkgs.grub2_efi "grub-mkimage"} "$@"
        for argument; do
          if [[ $argument == --output=* ]]; then truncate --size=515585 "''${argument#*=}"; fi
        done
      '')
      pkgs.grub2_efi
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
{
  inherit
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
}
