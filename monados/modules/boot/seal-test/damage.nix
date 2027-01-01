# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

''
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

  while read -r n step; do
    full=$(copy "full-$step")
    rm -- "$full/EFI/monados/inputs"
    status=0
    CUTS_SIGNED=yes seal "$first_seal" "$full" "$n" "$step" 2>/dev/null || status=$?
    if ((status != 70)); then
      echo "$step, with a full disk that cuts what sbsign writes: exited $status, not 70" >&2
      exit 1
    fi
    expect "$full" 1 "$step, with a full disk that cuts what sbsign writes"
    for file in EFI/monados/grubx64.efi EFI/BOOT/BOOTX64.EFI kernels/k1x-linux-bzImage; do
      if ! pe "$full/$file"; then
        echo "$step, with a full disk that cuts what sbsign writes, left $file with no signature" >&2
        exit 1
      fi
    done
    if [[ -e $full/monados/b/initrd ]]; then
      echo "$step, with a full disk that cuts what sbsign writes, went on after the kernel" >&2
      exit 1
    fi
    if [[ -e $full/monados/b/kernel || -n $(find "$full" -name '*.new') ]]; then
      echo "$step, with a full disk that cuts what sbsign writes, left the cut file on it" >&2
      exit 1
    fi
  done <<'END'
  1 files
  2 slot
  1 image
  END

  cp --archive "$keys" "$TMPDIR/bad-keys"
  truncate --size=100 "$TMPDIR"/bad-keys/gnupg/private-keys-v1.d/*.key
  unsigned=$(copy unsigned)
  install_grub "$unsigned" 2 remove
  status=0
  "$first_seal" --esp "$unsigned" --keys "$TMPDIR/bad-keys" --store "$store" \
    --bootspec "$store/v2.json" files commit slot 2>/dev/null || status=$?
  if ((status != 70)); then
    echo "a damaged key of GnuPG: exited $status, not 70" >&2
    exit 1
  fi
  expect "$unsigned" 1 "a damaged key of GnuPG"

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
    "$first_seal" --esp "$halfway" clear 2>/dev/null
    after=$(started "$halfway") || after=0
    left=$(find "$halfway/kernels" "$halfway/EFI" -name '*.efi.new' -o -name '*.EFI.new' -o -path '*/kernels/*.new')
    if ((after != got)) || [[ -n $left ]]; then
      echo "once cleared, the seal cut before its rename $renames starts v$after after v$got, and keeps $left" >&2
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
''
