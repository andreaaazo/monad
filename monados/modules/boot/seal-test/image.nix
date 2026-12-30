# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, otherSeal }: ''
  other_seal=${lib.getExe otherSeal}

  kept_image=$(copy kept-image)
  touch --date=@1 "$kept_image"/EFI/*/*
  seal "$other_seal" "$kept_image" 1 image
  if [[ -n $(find "$kept_image/EFI" -type f -newermt @1) ]]; then
    echo "another seal of the same GRUB wrote a whole image again" >&2
    exit 1
  fi

  for file in early.cfg boot.cfg; do
    cp --recursive --no-preserve=mode ${../grub} "$TMPDIR/new-$file"
    echo "# new $file" >>"$TMPDIR/new-$file/$file"
    sed "s|${../grub}|$TMPDIR/new-$file|" "$first_seal" >"$TMPDIR/seal-$file"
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
''
