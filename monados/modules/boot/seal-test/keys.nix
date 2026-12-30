# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

''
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
''
